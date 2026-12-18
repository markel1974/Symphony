package z80

// This file implements the interrupt subsystem: NMI/IRQ request lines,
// interrupt modes 0/1/2, the EI delayed-enable flop and HALT wake-up.

// TriggerNMI raises the non-maskable interrupt request line. NMI is
// edge-triggered: it is serviced regardless of iff1/iff2 unless the CPU is
// already servicing an NMI (nmiActive prevents re-entry).
func (cpu *Z80) TriggerNMI() {
	cpu.nmiPending = true
}

// TriggerIRQ raises the maskable interrupt request line. IRQ is level
// triggered: it stays pending until the serving CPU acknowledges it via an
// IN/BUS read (IM0) or the line is deasserted.
func (cpu *Z80) TriggerIRQ() {
	cpu.irqPending = true
}

// ClearIRQ deasserts the IRQ line, cancelling any pending request.
func (cpu *Z80) ClearIRQ() {
	cpu.irqPending = false
}

// serviceInterrupts checks the interrupt lines after each instruction and
// performs the corresponding vector fetch. It returns true when an interrupt
// was taken, in which case the caller must skip the normal fetch/execute.
func (cpu *Z80) serviceInterrupts() bool {
	// NMI has top priority and ignores iff1/iff2; it also wakes a halted CPU.
	if cpu.nmiPending {
		cpu.nmiPending = false
		if cpu.nmiActive {
			// Already inside an NMI handler: keep the request pending so it
			// is retried after the current NMI completes? Real hardware does
			// not queue; simply drop it to avoid runaway loops.
			return false
		}
		cpu.nmiActive = true
		cpu.halted = false
		cpu.instPush(cpu.GetPC())
		cpu.SetPC(0x0066)
		return true
	}

	// IRQ requires iff1 to be set (interrupts enabled) and wakes a halted CPU.
	if cpu.irqPending && cpu.iff1 {
		cpu.halted = false
		cpu.instPush(cpu.GetPC())
		switch cpu.im {
		case 0:
			// IM0: execute the opcode on the data bus as an instruction.
			// Simplified: treat as RST 0x38 unless the bus supplies one.
			cpu.SetPC(0x0038)
		case 1:
			// IM1: jump to the fixed 0x0038 location.
			cpu.SetPC(0x0038)
		case 2:
			// IM2: read the vector from (I << 8 | A... actually from the
			// data bus low byte; we use the accumulator as the low byte.
			vector := uint16(cpu.GetI())<<8 | uint16(cpu.GetA())
			lo := cpu.ReadMem(vector, false, cpu)
			hi := cpu.ReadMem(vector+1, false, cpu)
			cpu.SetPC(uint16(lo) | uint16(hi)<<8)
		}
		return true
	}
	return false
}

// eiDelayFlop applies the deferred effect of EI: interrupts become enabled
// only after the instruction following EI completes.
func (cpu *Z80) eiDelayFlop() {
	if cpu.eiDelay {
		cpu.eiDelay = false
		cpu.iff1 = true
		cpu.iff2 = true
	}
}