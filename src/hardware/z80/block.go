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

// InstOpLDIR implements the LDIR instruction (21 T-states when repeating, 16 when done).
func (er *ControlUnit) InstOpLDIR(cpu *Z80) {
	if cpu.execBlockTransfer(true, false) {
		cpu.next = er.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.GetT14Chain0() // 16 T-states total
	}
}

// InstOpLDDR implements the LDDR instruction (21 T-states when repeating, 16 when done).
func (er *ControlUnit) InstOpLDDR(cpu *Z80) {
	if cpu.execBlockTransfer(true, true) {
		cpu.next = er.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.GetT14Chain0() // 16 T-states total
	}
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

// InstOpCPIR implements the CPIR instruction (21 T-states when repeating, 16 when done).
func (er *ControlUnit) InstOpCPIR(cpu *Z80) {
	if cpu.execBlockCompare(true, false) {
		cpu.next = er.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.GetT14Chain0() // 16 T-states total
	}
}

// InstOpCPDR implements the CPDR instruction (21 T-states when repeating, 16 when done).
func (er *ControlUnit) InstOpCPDR(cpu *Z80) {
	if cpu.execBlockCompare(true, true) {
		cpu.next = er.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.GetT14Chain0() // 16 T-states total
	}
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

	// Snapshot F for Q latch computation
	cpu.prevF = cpu.f
	cpu.fModified = false

	// Fetch opcode and dispatch. M1 cycles increment R.
	op := cpu.fetchByteR()
	cpu.opReg = op

	// Handle ED prefix inline to avoid extra T-state.
	// In the real Z80, the ED prefix and following opcode are fetched in the
	// same machine cycle, so they should only count as 1 T-state in this model.
	if op == 0xED {
		op = cpu.fetchByteR()
		cpu.opReg = op
		if fn := er.edTable[op]; fn != nil {
			cpu.next = fn
			return
		}
		cpu.execEDDeprecated(op)
		er.ReturnToDispatcher(cpu)
		return
	}

	// Look up in mode table and dispatch
	if er.modeTable[op] != nil {
		cpu.next = er.modeTable[op]
	} else {
		// Undefined opcode - treat as NOP
		cpu.next = er.GetInstOpNOP()
	}
}

// InstOpEDINI implements the ED 0xA2 INI instruction (16 T-states).
func (er *ControlUnit) InstOpEDINI(cpu *Z80) {
	cpu.execBlockIn(false, false)
	cpu.next = er.GetT14Chain0()
}

// InstOpIND implements the IND instruction (16 T-states).
func (er *ControlUnit) InstOpIND(cpu *Z80) {
	cpu.execBlockIn(false, true)
	cpu.next = er.GetT14Chain0()
}

// InstOpINIR implements the INIR instruction (21 T-states when repeating, 16 when done).
func (er *ControlUnit) InstOpINIR(cpu *Z80) {
	if cpu.execBlockIn(true, false) {
		cpu.next = er.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.GetT14Chain0() // 16 T-states total
	}
}

// InstOpINDR implements the INDR instruction (21 T-states when repeating, 16 when done).
func (er *ControlUnit) InstOpINDR(cpu *Z80) {
	if cpu.execBlockIn(true, true) {
		cpu.next = er.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.GetT14Chain0() // 16 T-states total
	}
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

// InstOpOTIR implements the OTIR instruction (21 T-states when repeating, 16 when done).
func (er *ControlUnit) InstOpOTIR(cpu *Z80) {
	if cpu.execBlockOut(true, false) {
		cpu.next = er.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.GetT14Chain0() // 16 T-states total
	}
}

// InstOpOTDR implements the OTDR instruction (21 T-states when repeating, 16 when done).
func (er *ControlUnit) InstOpOTDR(cpu *Z80) {
	if cpu.execBlockOut(true, true) {
		cpu.next = er.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.GetT14Chain0() // 16 T-states total
	}
}
