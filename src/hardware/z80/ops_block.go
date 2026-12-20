package z80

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

// OpsBlock groups Z80 block instruction handlers and related dispatch logic for a control unit.
type OpsBlock struct {
	cu *ControlUnit
}

// NewOpsBlock creates an OpsBlock bound to the provided control unit.
func NewOpsBlock(cu *ControlUnit) *OpsBlock {
	return &OpsBlock{
		cu: cu,
	}
}

// InstOpLDI implements the LDI instruction (16 T-states).
// INI(1) + LDI(1) + 14 padding = 16.
func (er *OpsBlock) InstOpLDI(cpu *Z80) {
	cpu.ExecBlockTransferInc()
	cpu.next = er.cu.GetT14Chain0()
}

// InstOpLDD implements the LDD instruction (16 T-states).
func (er *OpsBlock) InstOpLDD(cpu *Z80) {
	cpu.ExecBlockTransferDec()
	cpu.next = er.cu.GetT14Chain0()
}

// InstOpLDIR implements the LDIR instruction (21 T-states when repeating, 16 when done).
func (er *OpsBlock) InstOpLDIR(cpu *Z80) {
	if cpu.ExecBlockTransferIncRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// InstOpLDDR implements the LDDR instruction (21 T-states when repeating, 16 when done).
func (er *OpsBlock) InstOpLDDR(cpu *Z80) {
	if cpu.ExecBlockTransferDecRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// InstOpCPI implements the CPI instruction (16 T-states).
func (er *OpsBlock) InstOpCPI(cpu *Z80) {
	cpu.ExecBlockCompareInc()
	cpu.next = er.cu.GetT14Chain0()
}

// InstOpCPD implements the CPD instruction (16 T-states).
func (er *OpsBlock) InstOpCPD(cpu *Z80) {
	cpu.ExecBlockCompareDec()
	cpu.next = er.cu.GetT14Chain0()
}

// InstOpCPIR implements the CPIR instruction (21 T-states when repeating, 16 when done).
func (er *OpsBlock) InstOpCPIR(cpu *Z80) {
	if cpu.ExecBlockCompareIncRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// InstOpCPDR implements the CPDR instruction (21 T-states when repeating, 16 when done).
func (er *OpsBlock) InstOpCPDR(cpu *Z80) {
	if cpu.ExecBlockCompareDecRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// InstOpINI is the main opcode dispatcher. It applies deferred EI,
// checks for interrupts, handles halt, and fetches/dispatches the next opcode.
func (er *OpsBlock) InstOpINI(cpu *Z80) {
	// Check for interrupts and handle NMI/IRQ. Compute() also clears eiDelay.
	if cpu.Compute() {
		return
	}

	// Halted: wait for NMI
	if cpu.halted {
		cpu.next = er.cu.GetInstOpHalt()
		return
	}

	// Reset index prefix after previous instruction completed
	cpu.indexPrefix = 0

	// Snapshot F for Q latch computation
	cpu.prevF = cpu.f
	cpu.fModified = false

	// Fetch opcode and dispatch. M1 cycles increment R.
	op := cpu.FetchByteR()
	cpu.SetOpReg(op)

	// Handle ED prefix inline to avoid extra T-state.
	// In the real Z80, the ED prefix and following opcode are fetched in the
	// same machine cycle, so they should only count as 1 T-state in this model.
	if op == 0xED {
		op = cpu.FetchByteR()
		cpu.SetOpReg(op)
		if fn := er.cu.GetEdTable(op); fn != nil {
			cpu.next = fn
			return
		}
		cpu.ExecEDDeprecated(op)
		er.cu.ReturnToDispatcher(cpu)
		return
	}

	// Look up in mode table and dispatch
	if mt := er.cu.GetModeTable(op); mt != nil {
		cpu.next = mt
	} else {
		// Undefined opcode - treat as NOP
		cpu.next = er.cu.GetInstOpNOP()
	}
}

// InstOpEDINI implements the ED 0xA2 INI instruction (16 T-states).
func (er *OpsBlock) InstOpEDINI(cpu *Z80) {
	cpu.ExecBlockInInc()
	cpu.next = er.cu.GetT14Chain0()
}

// InstOpIND implements the IND instruction (16 T-states).
func (er *OpsBlock) InstOpIND(cpu *Z80) {
	cpu.ExecBlockInDec()
	cpu.next = er.cu.GetT14Chain0()
}

// InstOpINIR implements the INIR instruction (21 T-states when repeating, 16 when done).
func (er *OpsBlock) InstOpINIR(cpu *Z80) {
	if cpu.ExecBlockInIncRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// InstOpINDR implements the INDR instruction (21 T-states when repeating, 16 when done).
func (er *OpsBlock) InstOpINDR(cpu *Z80) {
	if cpu.ExecBlockInDecRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// InstOpOUTI implements the OUTI instruction (16 T-states).
func (er *OpsBlock) InstOpOUTI(cpu *Z80) {
	cpu.ExecBlockOutInc()
	cpu.next = er.cu.GetT14Chain0()
}

// InstOpOUTD implements the OUTD instruction (16 T-states).
func (er *OpsBlock) InstOpOUTD(cpu *Z80) {
	cpu.ExecBlockOutDec()
	cpu.next = er.cu.GetT14Chain0()
}

// InstOpOTIR implements the OTIR instruction (21 T-states when repeating, 16 when done).
func (er *OpsBlock) InstOpOTIR(cpu *Z80) {
	if cpu.ExecBlockOutIncRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// InstOpOTDR implements the OTDR instruction (21 T-states when repeating, 16 when done).
func (er *OpsBlock) InstOpOTDR(cpu *Z80) {
	if cpu.ExecBlockOutDecRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// InstOpLDDR1 performs one iteration of LDDR.
func (er *OpsBlock) InstOpLDDR1(cpu *Z80) {
	cpu.ExecBlockTransferDec()
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpCPIR1 performs one iteration of CPIR.
func (er *OpsBlock) InstOpCPIR1(cpu *Z80) {
	cpu.ExecBlockCompareIncRepeat()
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpCPDR1 performs one iteration of CPDR.
func (er *OpsBlock) InstOpCPDR1(cpu *Z80) {
	cpu.ExecBlockCompareDecRepeat()
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpINIR1 performs one iteration of INIR.
func (er *OpsBlock) InstOpINIR1(cpu *Z80) {
	cpu.ExecBlockInIncRepeat()
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpINDR1 performs one iteration of INDR.
func (er *OpsBlock) InstOpINDR1(cpu *Z80) {
	cpu.ExecBlockInDecRepeat()
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpOTIR1 performs one iteration of OTIR.
func (er *OpsBlock) InstOpOTIR1(cpu *Z80) {
	cpu.ExecBlockOutIncRepeat()
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpOTDR1 performs one iteration of OTDR.
func (er *OpsBlock) InstOpOTDR1(cpu *Z80) {
	cpu.ExecBlockOutDecRepeat()
	er.cu.ReturnToDispatcher(cpu)
}
