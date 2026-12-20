package z80

// OpsBlock implements Z80 block transfer, compare, input, and output instruction handlers.
type OpsBlock struct {
	cu *ControlUnit
}

// NewOpsBlock creates an OpsBlock that uses the provided control unit.
func NewOpsBlock(cu *ControlUnit) *OpsBlock {
	return &OpsBlock{
		cu: cu,
	}
}

// OpLDI executes the Z80 LDI block transfer, copying one byte and incrementing HL and DE.
func (er *OpsBlock) OpLDI(cpu *Z80) {
	cpu.ExecBlockTransferInc()
	cpu.next = er.cu.GetT14Chain0()
}

// OpLDD executes the Z80 LDD block transfer, decrementing source and destination, then schedules completion timing.
func (er *OpsBlock) OpLDD(cpu *Z80) {
	cpu.ExecBlockTransferDec()
	cpu.next = er.cu.GetT14Chain0()
}

// OpLDIR executes the LDIR block transfer, repeating with extended timing until the transfer completes.
func (er *OpsBlock) OpLDIR(cpu *Z80) {
	if cpu.ExecBlockTransferIncRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// OpLDDR executes the repeated decrementing block transfer and schedules the next timing chain.
func (er *OpsBlock) OpLDDR(cpu *Z80) {
	if cpu.ExecBlockTransferDecRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// OpCPI executes the Z80 CPI block compare-and-increment instruction and schedules the 14 T-state chain.
func (er *OpsBlock) OpCPI(cpu *Z80) {
	cpu.ExecBlockCompareInc()
	cpu.next = er.cu.GetT14Chain0()
}

// OpCPD executes the Z80 CPD block compare-decrement instruction and schedules the 14 T-state chain.
func (er *OpsBlock) OpCPD(cpu *Z80) {
	cpu.ExecBlockCompareDec()
	cpu.next = er.cu.GetT14Chain0()
}

// OpCPIR executes the Z80 CPIR block compare, increment, and repeat instruction.
// It schedules repeat or completion timing according to the compare result.
func (er *OpsBlock) OpCPIR(cpu *Z80) {
	if cpu.ExecBlockCompareIncRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// OpCPDR executes the Z80 CPDR block compare, decrementing and repeating until a match or BC reaches zero.
func (er *OpsBlock) OpCPDR(cpu *Z80) {
	if cpu.ExecBlockCompareDecRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// OpINI dispatches the next instruction, handling interrupts, halt state, ED-prefixed opcodes, and undefined NOPs.
func (er *OpsBlock) OpINI(cpu *Z80) {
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

// OpEDINI executes the ED-prefixed INI block input instruction and schedules the standard 14 T-state chain.
func (er *OpsBlock) OpEDINI(cpu *Z80) {
	cpu.ExecBlockInInc()
	cpu.next = er.cu.GetT14Chain0()
}

// OpIND executes the Z80 IND block input instruction and schedules the 14 T-state chain.
func (er *OpsBlock) OpIND(cpu *Z80) {
	cpu.ExecBlockInDec()
	cpu.next = er.cu.GetT14Chain0()
}

// OpINIR executes the Z80 INIR block input instruction, repeating until the block count reaches zero.
func (er *OpsBlock) OpINIR(cpu *Z80) {
	if cpu.ExecBlockInIncRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// OpINDR executes the Z80 INDR block input instruction, repeating with decrement until the repeat condition ends.
func (er *OpsBlock) OpINDR(cpu *Z80) {
	if cpu.ExecBlockInDecRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// OpOUTI executes the Z80 OUTI block output instruction and schedules the 14 T-state continuation.
func (er *OpsBlock) OpOUTI(cpu *Z80) {
	cpu.ExecBlockOutInc()
	cpu.next = er.cu.GetT14Chain0()
}

// OpOUTD executes the Z80 OUTD block output instruction and schedules the standard 14 T-state chain.
func (er *OpsBlock) OpOUTD(cpu *Z80) {
	cpu.ExecBlockOutDec()
	cpu.next = er.cu.GetT14Chain0()
}

// OpOTIR executes the Z80 OTIR block output instruction and schedules the repeat or completion timing.
func (er *OpsBlock) OpOTIR(cpu *Z80) {
	if cpu.ExecBlockOutIncRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// OpOTDR executes the Z80 OTDR block output decrement-repeat instruction and schedules the next timing chain.
func (er *OpsBlock) OpOTDR(cpu *Z80) {
	if cpu.ExecBlockOutDecRepeat() {
		cpu.next = er.cu.GetT19Chain0() // 21 T-states total
	} else {
		cpu.next = er.cu.GetT14Chain0() // 16 T-states total
	}
}

// OpLDDR1 executes a decrementing block transfer step and returns control to the instruction dispatcher.
func (er *OpsBlock) OpLDDR1(cpu *Z80) {
	cpu.ExecBlockTransferDec()
	er.cu.ReturnToDispatcher(cpu)
}

// OpCPIR1 executes the repeated incrementing block compare step and returns to the dispatcher.
func (er *OpsBlock) OpCPIR1(cpu *Z80) {
	cpu.ExecBlockCompareIncRepeat()
	er.cu.ReturnToDispatcher(cpu)
}

// OpCPDR1 executes the repeated decrementing block compare step and returns control to the dispatcher.
func (er *OpsBlock) OpCPDR1(cpu *Z80) {
	cpu.ExecBlockCompareDecRepeat()
	er.cu.ReturnToDispatcher(cpu)
}

// OpINIR1 executes the INIR repeat micro-op and returns control to the instruction dispatcher.
func (er *OpsBlock) OpINIR1(cpu *Z80) {
	cpu.ExecBlockInIncRepeat()
	er.cu.ReturnToDispatcher(cpu)
}

// OpINDR1 completes the INDR repeat operation by executing decrementing block input and returning to the dispatcher.
func (er *OpsBlock) OpINDR1(cpu *Z80) {
	cpu.ExecBlockInDecRepeat()
	er.cu.ReturnToDispatcher(cpu)
}

// OpOTIR1 executes one repeat step of the OTIR block output instruction and returns to the dispatcher.
func (er *OpsBlock) OpOTIR1(cpu *Z80) {
	cpu.ExecBlockOutIncRepeat()
	er.cu.ReturnToDispatcher(cpu)
}

// OpOTDR1 executes the repeated decrementing block output step and returns control to the dispatcher.
func (er *OpsBlock) OpOTDR1(cpu *Z80) {
	cpu.ExecBlockOutDecRepeat()
	er.cu.ReturnToDispatcher(cpu)
}
