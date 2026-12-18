// Block transfer and I/O micro-op chains for Z80.
//
// These methods implement the ED-prefixed block instructions:
// LDI, LDD, LDIR, LDDR, CPI, CPD, CPIR, CPDR, INI, IND, INIR, INDR,
// OUTI, OUTD, OTIR, OTDR.
//
// Timing model: INI is the dispatcher fetch (1 T-state). Each block op
// contributes 1 work micro-op plus padding to reach the total T-states:
//   LDI/LDD/CPI/CPD/IND/INIR/INDR/OUTI/OUTD/OTIR/OTDR: 16 T-states
//   LDIR/LDDR/CPIR/CPDR: 21 T-states (1 work + 1 repeat + 19 padding)

package z80

// InstOpLDI implements the LDI instruction (16 T-states).
// INI(1) + LDI(1) + 14 padding = 16.
func (er *ControlUnit) InstOpLDI(cpu *Z80) {
	cpu.execBlockTransfer(false, false)
	cpu.next = er.GetT14Chain0()
}

// InstOpLDD implements the LDD instruction (16 T-states).
func (er *ControlUnit) InstOpLDD(cpu *Z80) {
	cpu.execBlockTransfer(false, true)
	cpu.next = er.GetT14Chain0()
}

// InstOpLDIR implements the LDIR instruction (21 T-states).
// INI(1) + LDIR(1) + repeat-check(1) + 18 padding = 21.
func (er *ControlUnit) InstOpLDIR(cpu *Z80) {
	cpu.execBlockTransfer(true, false)
	cpu.next = er.GetT18Chain0()
}

// InstOpLDDR implements the LDDR instruction (21 T-states).
func (er *ControlUnit) InstOpLDDR(cpu *Z80) {
	cpu.execBlockTransfer(true, true)
	cpu.next = er.GetT18Chain0()
}

// InstOpCPI implements the CPI instruction (16 T-states).
func (er *ControlUnit) InstOpCPI(cpu *Z80) {
	cpu.execBlockCompare(false, false)
	cpu.next = er.GetT14Chain0()
}

// InstOpCPD implements the CPD instruction (16 T-states).
func (er *ControlUnit) InstOpCPD(cpu *Z80) {
	cpu.execBlockCompare(false, true)
	cpu.next = er.GetT14Chain0()
}

// InstOpCPIR implements the CPIR instruction (21 T-states).
func (er *ControlUnit) InstOpCPIR(cpu *Z80) {
	cpu.execBlockCompare(true, false)
	cpu.next = er.GetT18Chain0()
}

// InstOpCPDR implements the CPDR instruction (21 T-states).
func (er *ControlUnit) InstOpCPDR(cpu *Z80) {
	cpu.execBlockCompare(true, true)
	cpu.next = er.GetT18Chain0()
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
		cpu.next = er.GetInstOpHalt()
		return
	}

	// Reset index prefix after previous instruction completed
	cpu.indexPrefix = 0

	// Increment R once per instruction (lower 7 bits only)
	cpu.r = (cpu.r + 1) & 0x7f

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

// InstOpIND implements the IND instruction (16 T-states).
func (er *ControlUnit) InstOpIND(cpu *Z80) {
	cpu.execBlockIn(false, true)
	cpu.next = er.GetT14Chain0()
}

// InstOpINIR implements the INIR instruction (21 T-states).
func (er *ControlUnit) InstOpINIR(cpu *Z80) {
	cpu.execBlockIn(true, false)
	cpu.next = er.GetT18Chain0()
}

// InstOpINDR implements the INDR instruction (21 T-states).
func (er *ControlUnit) InstOpINDR(cpu *Z80) {
	cpu.execBlockIn(true, true)
	cpu.next = er.GetT18Chain0()
}

// InstOpOUTI implements the OUTI instruction (16 T-states).
func (er *ControlUnit) InstOpOUTI(cpu *Z80) {
	cpu.execBlockOut(false, false)
	cpu.next = er.GetT14Chain0()
}

// InstOpOUTD implements the OUTD instruction (16 T-states).
func (er *ControlUnit) InstOpOUTD(cpu *Z80) {
	cpu.execBlockOut(false, true)
	cpu.next = er.GetT14Chain0()
}

// InstOpOTIR implements the OTIR instruction (21 T-states).
func (er *ControlUnit) InstOpOTIR(cpu *Z80) {
	cpu.execBlockOut(true, false)
	cpu.next = er.GetT18Chain0()
}

// InstOpOTDR implements the OTDR instruction (21 T-states).
func (er *ControlUnit) InstOpOTDR(cpu *Z80) {
	cpu.execBlockOut(true, true)
	cpu.next = er.GetT18Chain0()
}
