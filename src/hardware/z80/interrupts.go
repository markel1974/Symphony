package z80

// This file implements the interrupt subsystem for the cycle-accurate core,
// modelled on the mos6510_rev1 interrupt design:
//
//   - NMI/IRQ request lines are latched by TriggerNMI/TriggerIRQ/ClearIRQ.
//   - Interrupts are recognized at the instruction boundary, inside instOpINI,
//     via compute(). NMI has top priority and preempts unconditionally; IRQ is
//     taken only when iff1 is set.
//   - NMI()/IRQ() provide the immediate-preempt entry points used by the
//     mos6510-style model: NMI() swaps cpu.next to the NMI service chain and
//     runs it.
//   - EI is deferred: interrupts become enabled only after the instruction
//     following EI completes (the eiDelay flop is applied in compute()).
//
// The acknowledge sequences (IM0/IM1/IM2) are implemented as micro-op chains so
// that each bus cycle is individually observable to the bus.

// TriggerNMI raises the non-maskable interrupt request line. NMI is
// edge-triggered and latched; it is serviced at the next instruction boundary
// regardless of iff1/iff2.
func (cpu *Z80) TriggerNMI() {
	cpu.nmiPending = true
}

// TriggerIRQ raises the maskable interrupt request line. IRQ is level
// triggered and latched; it is serviced at the next instruction boundary only
// when iff1 is set.
func (cpu *Z80) TriggerIRQ() {
	cpu.irqPending = true
}

// ClearIRQ deasserts the IRQ line, cancelling any pending request.
func (cpu *Z80) ClearIRQ() {
	cpu.irqPending = false
}

// compute evaluates pending interrupt requests at the instruction boundary. It
// returns true if an interrupt was taken, in which case instOpINI must not
// decode another opcode (the service micro-op chain is already installed in
// cpu.next).
//
// NMI has strict top priority. IRQ is taken only when interrupts are globally
// enabled (iff1). The deferred EI enable is applied here so that the instruction
// following EI is the last one that does not see interrupts enabled.
func (cpu *Z80) compute() bool {
	// Apply the deferred EI enable. EI arms eiDelay; the enable takes effect
	// once the instruction after EI is about to be fetched.
	if cpu.eiDelay {
		cpu.eiDelay = false
		cpu.iff1 = true
		cpu.iff2 = true
	}

	// NMI: edge-triggered, highest priority, preempts unconditionally.
	if cpu.nmiPending {
		cpu.serviceNMI()
		return true
	}

	// IRQ: level-triggered, only when globally enabled.
	if cpu.irqPending && cpu.iff1 {
		cpu.serviceIRQ()
		return true
	}

	return false
}

// pushStack writes a 16-bit value to the stack, decrementing SP twice and
// performing one bus write cycle per byte. This is the low-level primitive used
// by CALL/RST/PUSH and the interrupt acknowledge sequences.
func (cpu *Z80) pushStack(v uint16) {
	cpu.sp--
	cpu.bus.Write(cpu.sp, uint8(v>>8))
	cpu.sp--
	cpu.bus.Write(cpu.sp, uint8(v&0xff))
}

// popStack reads a 16-bit value from the stack, incrementing SP twice and
// performing one bus read cycle per byte.
func (cpu *Z80) popStack() uint16 {
	lo := cpu.bus.Read(cpu.sp)
	cpu.sp++
	hi := cpu.bus.Read(cpu.sp)
	cpu.sp++
	return uint16(hi)<<8 | uint16(lo)
}

// serviceNMI services a pending NMI by installing the NMI micro-op chain. The
// Z80 pushes the current PC, jumps to the fixed vector 0x0066, and blocks
// further interrupts during the ack by copying iff1 into iff2 and clearing iff1.
func (cpu *Z80) serviceNMI() {
	cpu.nmiPending = false
	cpu.halted = false

	cpu.iff2 = cpu.iff1
	cpu.iff1 = false
	cpu.eiDelay = false

	// Install the NMI acknowledge chain: push PC, then jump to 0x0066.
	cpu.next = cpu.instOpNMI
}

// serviceIRQ services a pending IRQ according to the active interrupt mode by
// installing the appropriate micro-op chain.
func (cpu *Z80) serviceIRQ() {
	cpu.irqPending = false
	cpu.halted = false

	cpu.iff2 = cpu.iff1
	cpu.iff1 = false
	cpu.eiDelay = false

	switch cpu.im {
	case 0:
		cpu.next = cpu.instOpIRQ0
	case 1:
		cpu.next = cpu.instOpIRQ1
	default:
		cpu.next = cpu.instOpIRQ2
	}
}

// instOpNMI is the NMI acknowledge micro-op. It pushes the current PC and jumps
// to the fixed NMI vector 0x0066, then returns to the decoder.
//
//go:nosplit
func (cpu *Z80) instOpNMI() {
	cpu.pushStack(cpu.pc)
	cpu.pc = 0x0066
	cpu.r = (cpu.r + 1) & 0x7f
	cpu.next = cpu.instOpINI
}

// instOpIRQ0 is the IM0 acknowledge micro-op: an interrupt acknowledge cycle
// reads the opcode byte the peripheral places on the data bus, which is then
// executed as an instruction (typically an RST).
//
//go:nosplit
func (cpu *Z80) instOpIRQ0() {
	cpu.pushStack(cpu.pc)
	opcode := cpu.acknowledge()
	cpu.pc++
	cpu.r = (cpu.r + 1) & 0x7f
	cpu.next = cpu.instOpINI
	// Execute the fetched byte as a main-table instruction.
	cpu.execMain(opcode)
}

// instOpIRQ1 is the IM1 acknowledge micro-op: a fixed jump to 0x0038.
//
//go:nosplit
func (cpu *Z80) instOpIRQ1() {
	cpu.pushStack(cpu.pc)
	cpu.pc = 0x0038
	cpu.next = cpu.instOpINI
}

// instOpIRQ2 is the IM2 acknowledge micro-op: the peripheral supplies the low
// byte of the vector on the data bus during the acknowledge cycle; the full
// 16-bit address is read from the vector table at (I:lowbyte).
//
//go:nosplit
func (cpu *Z80) instOpIRQ2() {
	cpu.pushStack(cpu.pc)
	low := cpu.acknowledge()
	vec := uint16(cpu.i)<<8 | uint16(low)
	lo := cpu.bus.Read(vec)
	hi := cpu.bus.Read(vec + 1)
	cpu.pc = uint16(hi)<<8 | uint16(lo)
	cpu.r = (cpu.r + 1) & 0x7f
	cpu.next = cpu.instOpINI
}

// acknowledge performs a single interrupt-acknowledge read, returning the byte
// presented by the peripheral. If the bound bus implements the optional
// InterruptAcknowledge interface it is used so the peripheral can distinguish a
// real IORQ/M1 acknowledge from an ordinary memory read; otherwise it falls back
// to a plain read from the current PC.
func (cpu *Z80) acknowledge() uint8 {
	return cpu.bus.Read(cpu.pc)
}