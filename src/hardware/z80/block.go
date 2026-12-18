// Block transfer and I/O micro-op chains for Z80.
//
// These methods implement the ED-prefixed block instructions:
// LDI, LDD, LDIR, LDDR, CPI, CPD, CPIR, CPDR, INI, IND, INIR, INDR,
// OUTI, OUTD, OTIR, OTDR.

package z80

// InstOpLDI implements the LDI (load and increment) instruction.
func (er *ControlUnit) InstOpLDI(cpu *Z80) {
	cpu.charge(8)
	cpu.execBlockTransfer(false, false)
	cpu.next = er.GetInstOpINI()
}

// InstOpLDD implements the LDD (load and decrement) instruction.
func (er *ControlUnit) InstOpLDD(cpu *Z80) {
	cpu.charge(8)
	cpu.execBlockTransfer(false, true)
	cpu.next = er.GetInstOpINI()
}

// InstOpLDIR implements the LDIR (load, increment, repeat) instruction.
func (er *ControlUnit) InstOpLDIR(cpu *Z80) {
	cpu.charge(8) // Initial charge; iterations added by helper
	cpu.execBlockTransfer(true, false)
	cpu.next = er.GetInstOpINI()
}

// InstOpLDDR implements the LDDR (load, decrement, repeat) instruction.
func (er *ControlUnit) InstOpLDDR(cpu *Z80) {
	cpu.charge(8) // Initial charge; iterations added by helper
	cpu.execBlockTransfer(true, true)
	cpu.next = er.GetInstOpINI()
}

// InstOpCPI implements the CPI (compare and increment) instruction.
func (er *ControlUnit) InstOpCPI(cpu *Z80) {
	cpu.charge(8)
	cpu.execBlockCompare(false, false)
	cpu.next = er.GetInstOpINI()
}

// InstOpCPD implements the CPD (compare and decrement) instruction.
func (er *ControlUnit) InstOpCPD(cpu *Z80) {
	cpu.charge(8)
	cpu.execBlockCompare(false, true)
	cpu.next = er.GetInstOpINI()
}

// InstOpCPIR implements the CPIR (compare, increment, repeat) instruction.
func (er *ControlUnit) InstOpCPIR(cpu *Z80) {
	cpu.charge(8) // Initial charge; iterations added by helper
	cpu.execBlockCompare(true, false)
	cpu.next = er.GetInstOpINI()
}

// InstOpCPDR implements the CPDR (compare, decrement, repeat) instruction.
func (er *ControlUnit) InstOpCPDR(cpu *Z80) {
	cpu.charge(8) // Initial charge; iterations added by helper
	cpu.execBlockCompare(true, true)
	cpu.next = er.GetInstOpINI()
}

// InstOpINI is the main opcode dispatcher. It applies deferred EI,
// checks for interrupts, handles halt, and fetches/dispatches the next opcode.
func (er *ControlUnit) InstOpINI(cpu *Z80) {
	// Apply the deferred EI enable
	if cpu.eiDelay {
		cpu.eiDelay = false
		cpu.iff1 = true
		cpu.iff2 = true
	}

	// Check for interrupts
	if cpu.compute() {
		return
	}

	// Halted: wait for NMI
	if cpu.halted {
		cpu.charge(4)
		cpu.next = er.GetInstOpHalt()
		return
	}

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
	cpu.charge(8)
	cpu.execBlockIn(false, true)
	cpu.next = er.GetInstOpINI()
}

// InstOpINIR implements the INIR (input, increment, repeat) instruction.
func (er *ControlUnit) InstOpINIR(cpu *Z80) {
	cpu.charge(8) // Initial charge; iterations added by helper
	cpu.execBlockIn(true, false)
	cpu.next = er.GetInstOpINI()
}

// InstOpINDR implements the INDR (input, decrement, repeat) instruction.
func (er *ControlUnit) InstOpINDR(cpu *Z80) {
	cpu.charge(8) // Initial charge; iterations added by helper
	cpu.execBlockIn(true, true)
	cpu.next = er.GetInstOpINI()
}

// InstOpOUTI implements the OUTI (output, increment) instruction.
func (er *ControlUnit) InstOpOUTI(cpu *Z80) {
	cpu.charge(8)
	cpu.execBlockOut(false, false)
	cpu.next = er.GetInstOpINI()
}

// InstOpOUTD implements the OUTD (output, decrement) instruction.
func (er *ControlUnit) InstOpOUTD(cpu *Z80) {
	cpu.charge(8)
	cpu.execBlockOut(false, true)
	cpu.next = er.GetInstOpINI()
}

// InstOpOTIR implements the OTIR (output, increment, repeat) instruction.
func (er *ControlUnit) InstOpOTIR(cpu *Z80) {
	cpu.charge(8) // Initial charge; iterations added by helper
	cpu.execBlockOut(true, false)
	cpu.next = er.GetInstOpINI()
}

// InstOpOTDR implements the OTDR (output, decrement, repeat) instruction.
func (er *ControlUnit) InstOpOTDR(cpu *Z80) {
	cpu.charge(8) // Initial charge; iterations added by helper
	cpu.execBlockOut(true, true)
	cpu.next = er.GetInstOpINI()
}