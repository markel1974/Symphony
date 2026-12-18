// Block transfer and I/O micro-op chains for Z80.
//
// These methods implement the ED-prefixed block instructions:
// LDI, LDD, LDIR, LDDR, CPI, CPD, CPIR, CPDR, INI, IND, INIR, INDR,
// OUTI, OUTD, OTIR, OTDR.

package z80

// InstOpLDI implements the LDI (load and increment) instruction.
func (er *ControlUnit) InstOpLDI(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.execBlockTransfer(false, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpLDD implements the LDD (load and decrement) instruction.
func (er *ControlUnit) InstOpLDD(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.execBlockTransfer(false, true)
	er.ReturnToDispatcher(cpu)
}

// InstOpLDIR implements the LDIR (load, increment, repeat) instruction.
func (er *ControlUnit) InstOpLDIR(cpu *Z80) {
	cpu.cycleCost -=(8) // Initial charge; iterations added by helper
	cpu.execBlockTransfer(true, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpLDDR implements the LDDR (load, decrement, repeat) instruction.
func (er *ControlUnit) InstOpLDDR(cpu *Z80) {
	cpu.cycleCost -=(8) // Initial charge; iterations added by helper
	cpu.execBlockTransfer(true, true)
	er.ReturnToDispatcher(cpu)
}

// InstOpCPI implements the CPI (compare and increment) instruction.
func (er *ControlUnit) InstOpCPI(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.execBlockCompare(false, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpCPD implements the CPD (compare and decrement) instruction.
func (er *ControlUnit) InstOpCPD(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.execBlockCompare(false, true)
	er.ReturnToDispatcher(cpu)
}

// InstOpCPIR implements the CPIR (compare, increment, repeat) instruction.
func (er *ControlUnit) InstOpCPIR(cpu *Z80) {
	cpu.cycleCost -=(8) // Initial charge; iterations added by helper
	cpu.execBlockCompare(true, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpCPDR implements the CPDR (compare, decrement, repeat) instruction.
func (er *ControlUnit) InstOpCPDR(cpu *Z80) {
	cpu.cycleCost -=(8) // Initial charge; iterations added by helper
	cpu.execBlockCompare(true, true)
	er.ReturnToDispatcher(cpu)
}

// InstOpINI is the main opcode dispatcher. It applies deferred EI,
// checks for interrupts, handles halt, and fetches/dispatches the next opcode.
func (er *ControlUnit) InstOpINI(cpu *Z80) {
	// Check for interrupts and handle NMI/IRQ. compute() also clears eiDelay.
	if cpu.compute() {
		return
	}

	// Halted: wait for NMI
	if cpu.halted {
		cpu.cycleCost -=(4)
		cpu.next = er.GetInstOpHalt()
		return
	}

	// Reset index prefix after previous instruction completed
	cpu.indexPrefix = 0

	// Fetch opcode and dispatch
	op := cpu.fetchByte()
	cpu.opReg = op

	// Look up in mode table and dispatch
	if er.modeTable[op] != nil {
		cpu.next = er.modeTable[op]
	} else {
		// Undefined opcode - treat as NOP
		cpu.next = er.GetInstOpNOP()
	}
}

// InstOpIND implements the IND (input, decrement) instruction.
func (er *ControlUnit) InstOpIND(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.execBlockIn(false, true)
	er.ReturnToDispatcher(cpu)
}

// InstOpINIR implements the INIR (input, increment, repeat) instruction.
func (er *ControlUnit) InstOpINIR(cpu *Z80) {
	cpu.cycleCost -=(8) // Initial charge; iterations added by helper
	cpu.execBlockIn(true, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpINDR implements the INDR (input, decrement, repeat) instruction.
func (er *ControlUnit) InstOpINDR(cpu *Z80) {
	cpu.cycleCost -=(8) // Initial charge; iterations added by helper
	cpu.execBlockIn(true, true)
	er.ReturnToDispatcher(cpu)
}

// InstOpOUTI implements the OUTI (output, increment) instruction.
func (er *ControlUnit) InstOpOUTI(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.execBlockOut(false, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpOUTD implements the OUTD (output, decrement) instruction.
func (er *ControlUnit) InstOpOUTD(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.execBlockOut(false, true)
	er.ReturnToDispatcher(cpu)
}

// InstOpOTIR implements the OTIR (output, increment, repeat) instruction.
func (er *ControlUnit) InstOpOTIR(cpu *Z80) {
	cpu.cycleCost -=(8) // Initial charge; iterations added by helper
	cpu.execBlockOut(true, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpOTDR implements the OTDR (output, decrement, repeat) instruction.
func (er *ControlUnit) InstOpOTDR(cpu *Z80) {
	cpu.cycleCost -=(8) // Initial charge; iterations added by helper
	cpu.execBlockOut(true, true)
	er.ReturnToDispatcher(cpu)
}