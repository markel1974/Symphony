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
// enabled (iff1) and not deferred: after EI, iff1/iff2 are set immediately but
// eiDelay blocks IRQ acceptance for the instruction following EI.
func (cpu *Z80) compute() bool {
	// NMI: edge-triggered, highest priority, preempts unconditionally.
	if cpu.nmiPending {
		cpu.eiDelay = false
		cpu.serviceNMI()
		return true
	}

	// IRQ: level-triggered, only when globally enabled. The deferred-EI flop
	// blocks acceptance for one instruction after EI; it is cleared here so
	// the instruction after the EI-adjacent one can see interrupts.
	if cpu.eiDelay {
		cpu.eiDelay = false
	} else if cpu.irqPending && cpu.iff1 {
		cpu.serviceIRQ()
		return true
	}

	return false
}

// NOTE (invariant 4): clearing eiDelay is a clock-semantic operation that
// must happen exactly once per instruction, at the interrupt-sampling point
// (this function, called from the INI micro-op only). It is deliberately
// NOT done inside InstOpEI — a micro-op must not mutate the timing contract
// as a side effect of its instruction's semantics.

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
	cpu.next = cpu.cu.InstOpNMI
	cpu.nextName = "irq"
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
		cpu.next = cpu.cu.InstOpIRQ0
	case 1:
		cpu.next = cpu.cu.InstOpIRQ1
	default:
		cpu.next = cpu.cu.InstOpIRQ2
	}
	cpu.nextName = "irq"
}

// InstOpNMI is the NMI acknowledge micro-op. It pushes the current PC and jumps
// to the fixed NMI vector 0x0066, then returns to the decoder.
//
//go:nosplit
func (er *ControlUnit) InstOpNMI(cpu *Z80) {
	cpu.pushStack(cpu.pc)
	cpu.pc = 0x0066
	cpu.r = (cpu.r + 1) & 0x7f
	er.ReturnToDispatcher(cpu)
}

// InstOpIRQ0 is the IM0 acknowledge micro-op: an interrupt acknowledge cycle
// reads the opcode byte the peripheral places on the data bus, which is then
// executed as an instruction (typically an RST).
//
//go:nosplit
func (er *ControlUnit) InstOpIRQ0(cpu *Z80) {
	cpu.pushStack(cpu.pc)
	cpu.pc = uint16(cpu.acknowledge()) // set PC to the opcode from bus
	cpu.r = (cpu.r + 1) & 0x7f
	er.ReturnToDispatcher(cpu)
}

// InstOpIRQ1 is the IM1 acknowledge micro-op: a fixed jump to 0x0038.
//
//go:nosplit
func (er *ControlUnit) InstOpIRQ1(cpu *Z80) {
	cpu.pushStack(cpu.pc)
	cpu.pc = 0x0038
	cpu.r = (cpu.r + 1) & 0x7f
	er.ReturnToDispatcher(cpu)
}

// InstOpIRQ2 is the IM2 acknowledge micro-op: the peripheral supplies the low
// byte of the vector on the data bus during the acknowledge cycle; the full
// 16-bit address is read from the vector table at (I:lowbyte).
//
//go:nosplit
func (er *ControlUnit) InstOpIRQ2(cpu *Z80) {
	cpu.pushStack(cpu.pc)
	low := cpu.acknowledge()
	vec := uint16(cpu.i)<<8 | uint16(low)
	lo := cpu.bus.Read(vec)
	hi := cpu.bus.Read(vec + 1)
	cpu.pc = uint16(hi)<<8 | uint16(lo)
	cpu.r = (cpu.r + 1) & 0x7f
	er.ReturnToDispatcher(cpu)
}

// acknowledge performs a single interrupt-acknowledge read, returning the byte
// presented by the peripheral. If the bus provides an InterruptAcknowledge hook
// it is used so the peripheral can distinguish a real IORQ/M1 acknowledge from
// an ordinary memory read; otherwise it falls back to a plain read from the
// current PC.
func (cpu *Z80) acknowledge() uint8 {
	if cpu.bus.InterruptAcknowledge != nil {
		return cpu.bus.InterruptAcknowledge(cpu.pc)
	}
	return cpu.bus.Read(cpu.pc)
}
