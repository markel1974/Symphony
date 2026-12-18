package z80

import "fmt"

// This file implements the interrupt subsystem: NMI/IRQ request lines,
// interrupt modes 0/1/2, the EI delayed-enable flop and HALT wake-up.
//
// The model follows the faithful approach used by the mos6510_rev1
// Interrupts component:
//
//   - Interrupt requests are sampled only at instruction boundaries (in the
//     fetch phase), never in the middle of an instruction.
//   - NMI is edge-triggered and has top priority; it ignores iff1/iff2 and
//     wakes a halted CPU.
//   - IRQ is level-triggered and gated by iff1; it wakes a halted CPU.
//   - A minimum T-state distance is enforced between a request and its
//     service, and an irqBreaker prevents the CPU from immediately
//     re-entering an interrupt service while the request line is still
//     asserted (the device is expected to deassert it on acknowledge).
//   - EI uses a delayed-enable flop: iff1/iff2 are raised only after the
//     instruction following EI completes, and interrupt sampling during that
//     window still sees the old (disabled) iff1.
//
// Interrupt acknowledge sequences (hardware accurate):
//
//   - NMI: always pushes PC to stack and jumps to 0x0066. It clears iff1
//     but stores the previous iff1 into iff2, so a later RETN restores it.
//     Costs 7 T-states.
//   - IM0: the acknowledge cycle puts an instruction opcode on the data bus
//     (read via ReadInterruptAcknowledge, not a plain memory read at the
//     PC). The returned byte is executed as that instruction. Costs 13
//     T-states.
//   - IM1: pushes PC and jumps to 0x0038, like a RST 38H. Costs 13
//     T-states.
//   - IM2: two interrupt acknowledge cycles put the low byte of the vector
//     on the data bus; the vector is (I<<8)|lowByte read from the bus, and
//     the CPU jumps to that address. Costs 19 T-states.
//
// On every acknowledge iff1 is cleared and iff2 is set to the previous iff1,
// and the CPU resumes executing from the new PC when the acknowledge
// sequence finishes.

const (
	// nmiVector is the fixed NMI service address.
	nmiVector = 0x0066
	// im1Vector is the fixed IM1 service address.
	im1Vector = 0x0038
	// im0FallbackInstruction is used when the IM0 acknowledge returns an
	// opcode of 0x00 (no device responding on the data bus).
	im0FallbackInstruction = 0xFF // RST 38H.
)

// T-state costs of the interrupt acknowledge sequences.
const (
	nmiAcknowledgeTStates = 7
	im0AcknowledgeTStates = 13
	im1AcknowledgeTStates = 13
	im2AcknowledgeTStates = 19
)

// minNMIDistance is the minimum T-state distance between an NMI request and
// its acknowledgement.
const minNMIDistance = 2

// minIrqDistance is the minimum T-state distance between an IRQ request and
// its acknowledgement.
const minIrqDistance = 2

// TriggerNMI raises the NMI line.
func (cpu *Z80) TriggerNMI() {
	cpu.nmiActive = true
	cpu.nmiPending = true
	cpu.firstNMITStates = cpu.tStates
}

// TriggerIRQ raises the IRQ line.
func (cpu *Z80) TriggerIRQ() {
	cpu.irqActive = true
	cpu.irqPending = true
	cpu.firstIrqTStates = cpu.tStates
}

// ClearIRQ deasserts the IRQ line.
func (cpu *Z80) ClearIRQ() {
	cpu.irqActive = false
	cpu.irqPending = false
}

// ClearNMI deasserts the NMI line.
func (cpu *Z80) ClearNMI() {
	cpu.nmiActive = false
	cpu.nmiPending = false
}

// computeDistance reports how many T-states have elapsed since the given
// request instant.
func computeDistance(tStates, requestTState uint64) uint64 {
	if requestTState > tStates {
		return 0
	}
	return tStates - requestTState
}

// serviceInterrupts samples the interrupt lines at the instruction boundary
// and, if an interrupt is due, performs its acknowledge sequence and jumps
// to the service routine. It returns true when an interrupt was taken.
func (cpu *Z80) serviceInterrupts() bool {
	if cpu.nmiActive && !cpu.nmiAckPending {
		// NMI has top priority: edge triggered, ignores iff1/iff2. It
		// wakes a halted CPU.
		if computeDistance(cpu.tStates, cpu.firstNMITStates) >= minNMIDistance {
			cpu.nmiAckPending = true
			cpu.halted = false
		}
	}

	if cpu.irqActive && !cpu.irqAckPending && cpu.iff1 && !cpu.irqBreaker && !cpu.nmiAckPending {
		// IRQ is level triggered and gated by iff1. It wakes a halted
		// CPU.
		if computeDistance(cpu.tStates, cpu.firstIrqTStates) >= minIrqDistance {
			cpu.irqAckPending = true
			cpu.halted = false
		}
	}

	if cpu.nmiAckPending {
		cpu.acknowledgeNMI()
		return true
	}

	if cpu.irqAckPending {
		cpu.acknowledgeIRQ()
		return true
	}

	return false
}

// acknowledgeNMI performs the NMI acknowledge sequence: it pushes the PC,
// clears iff1 (storing the previous iff1 in iff2 so RETN can restore it)
// and jumps to 0x0066.
func (cpu *Z80) acknowledgeNMI() {
	cpu.nmiAckPending = false
	cpu.nmiPending = false

	// Push the current PC to the stack.
	cpu.Push(cpu.pc)

	// NMI disables maskable interrupts: iff2 receives the previous iff1.
	cpu.iff2 = cpu.iff1
	cpu.iff1 = false

	// Jump to the NMI service routine.
	cpu.pc = nmiVector

	cpu.tStates += nmiAcknowledgeTStates
	cpu.instructionCount++

	if cpu.verbose {
		fmt.Printf("%s NMI -> PC=%04X (t=%d)\n", cpu.label, cpu.pc, cpu.tStates)
	}
}

// acknowledgeIRQ performs the interrupt acknowledge for the current mode.
func (cpu *Z80) acknowledgeIRQ() {
	cpu.irqAckPending = false

	switch cpu.im {
	case 0:
		cpu.acknowledgeIM0()
	case 1:
		cpu.acknowledgeIM1()
	default:
		cpu.acknowledgeIM2()
	}
}

// acknowledgeIM0 performs the IM0 acknowledge: the data bus carries an
// instruction opcode which is executed as the next instruction.
func (cpu *Z80) acknowledgeIM0() {
	opcode := cpu.ReadInterruptAcknowledge()
	if opcode == 0x00 {
		// No device responded; fall back to RST 38H, matching the
		// convention used by the mos6510 model.
		opcode = im0FallbackInstruction
	}

	// Interrupt acknowledge clears iff1 and stores the previous iff1 in
	// iff2 for RETN.
	cpu.iff2 = cpu.iff1
	cpu.iff1 = false

	// Execute the acknowledged instruction. The opcode came from the data
	// bus during the acknowledge cycle, not from a plain memory read at the
	// PC.
	inst := cpu.fetchInstructionFromOpcode(opcode)
	cpu.executeInstruction(inst)

	cpu.tStates += im0AcknowledgeTStates
	cpu.instructionCount++

	if cpu.verbose {
		fmt.Printf("%s IRQ IM0: executed opcode %02X (t=%d)\n", cpu.label, opcode, cpu.tStates)
	}
}

// acknowledgeIM1 performs the IM1 acknowledge: it pushes the PC and jumps to
// the 0x0038 service routine, like a RST 38H.
func (cpu *Z80) acknowledgeIM1() {
	cpu.Push(cpu.pc)

	// Interrupt acknowledge clears iff1 and stores the previous iff1 in
	// iff2 for RETN.
	cpu.iff2 = cpu.iff1
	cpu.iff1 = false

	cpu.pc = im1Vector

	cpu.tStates += im1AcknowledgeTStates
	cpu.instructionCount++

	if cpu.verbose {
		fmt.Printf("%s IRQ IM1 -> PC=%04X (t=%d)\n", cpu.label, cpu.pc, cpu.tStates)
	}
}

// acknowledgeIM2 performs the IM2 acknowledge: two interrupt acknowledge
// cycles put the low byte of the vector on the data bus; the vector is
// (I<<8)|lowByte read from the bus, and the CPU jumps to that address.
func (cpu *Z80) acknowledgeIM2() {
	lowByte := cpu.ReadInterruptAcknowledge()
	vector := uint16(cpu.i)<<8 | uint16(lowByte)

	cpu.Push(cpu.pc)

	// Interrupt acknowledge clears iff1 and stores the previous iff1 in
	// iff2 for RETN.
	cpu.iff2 = cpu.iff1
	cpu.iff1 = false

	cpu.pc = vector

	cpu.tStates += im2AcknowledgeTStates
	cpu.instructionCount++

	if cpu.verbose {
		fmt.Printf("%s IRQ IM2: vector=%04X -> PC=%04X (t=%d)\n", cpu.label, vector, cpu.pc, cpu.tStates)
	}
}

// eiDelayFlop applies the EI deferred-enable flop. EI schedules iff1/iff2
// for the next instruction boundary; during that window interrupt sampling
// must still see the old (disabled) iff1. The flop runs at the top of each
// Emulate() call, before interrupt sampling.
func (cpu *Z80) eiDelayFlop() {
	if cpu.eiDelay {
		cpu.iff1 = true
		cpu.iff2 = true
		cpu.eiDelay = false
	}
}
