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
	cpu.next = er.microOpBlock16D1
}

// OpLDD executes the Z80 LDD block transfer, decrementing source and destination, then schedules completion timing.
func (er *OpsBlock) OpLDD(cpu *Z80) {
	cpu.ExecBlockTransferDec()
	cpu.next = er.microOpBlock16D1
}

// OpLDIR executes the LDIR block transfer, repeating with extended timing until the transfer completes.
func (er *OpsBlock) OpLDIR(cpu *Z80) {
	if cpu.ExecBlockTransferIncRepeat() {
		cpu.next = er.microOpBlock21D1 // 21 T-states total
	} else {
		cpu.next = er.microOpBlock16D1 // 16 T-states total
	}
}

// OpLDDR executes the repeated decrementing block transfer and schedules the next timing chain.
func (er *OpsBlock) OpLDDR(cpu *Z80) {
	if cpu.ExecBlockTransferDecRepeat() {
		cpu.next = er.microOpBlock21D1 // 21 T-states total
	} else {
		cpu.next = er.microOpBlock16D1 // 16 T-states total
	}
}

// OpCPI executes the Z80 CPI block compare-and-increment instruction and schedules the 14 T-state chain.
func (er *OpsBlock) OpCPI(cpu *Z80) {
	cpu.ExecBlockCompareInc()
	cpu.next = er.microOpBlock16D1
}

// OpCPD executes the Z80 CPD block compare-decrement instruction and schedules the 14 T-state chain.
func (er *OpsBlock) OpCPD(cpu *Z80) {
	cpu.ExecBlockCompareDec()
	cpu.next = er.microOpBlock16D1
}

// OpCPIR executes the Z80 CPIR block compare, increment, and repeat instruction.
// It schedules repeat or completion timing according to the compare result.
func (er *OpsBlock) OpCPIR(cpu *Z80) {
	if cpu.ExecBlockCompareIncRepeat() {
		cpu.next = er.microOpBlock21D1 // 21 T-states total
	} else {
		cpu.next = er.microOpBlock16D1 // 16 T-states total
	}
}

// OpCPDR executes the Z80 CPDR block compare, decrementing and repeating until a match or BC reaches zero.
func (er *OpsBlock) OpCPDR(cpu *Z80) {
	if cpu.ExecBlockCompareDecRepeat() {
		cpu.next = er.microOpBlock21D1 // 21 T-states total
	} else {
		cpu.next = er.microOpBlock16D1 // 16 T-states total
	}
}

// OpEDINI executes the ED-prefixed INI block input instruction and schedules the standard 14 T-state chain.
func (er *OpsBlock) OpEDINI(cpu *Z80) {
	cpu.ExecBlockInInc()
	cpu.next = er.microOpBlock16D1
}

// OpIND executes the Z80 IND block input instruction and schedules the 14 T-state chain.
func (er *OpsBlock) OpIND(cpu *Z80) {
	cpu.ExecBlockInDec()
	cpu.next = er.microOpBlock16D1
}

// OpINIR executes the Z80 INIR block input instruction, repeating until the block count reaches zero.
func (er *OpsBlock) OpINIR(cpu *Z80) {
	if cpu.ExecBlockInIncRepeat() {
		cpu.next = er.microOpBlock21D1 // 21 T-states total
	} else {
		cpu.next = er.microOpBlock16D1 // 16 T-states total
	}
}

// OpINDR executes the Z80 INDR block input instruction, repeating with decrement until the repeat condition ends.
func (er *OpsBlock) OpINDR(cpu *Z80) {
	if cpu.ExecBlockInDecRepeat() {
		cpu.next = er.microOpBlock21D1 // 21 T-states total
	} else {
		cpu.next = er.microOpBlock16D1 // 16 T-states total
	}
}

// OpOUTI executes the Z80 OUTI block output instruction and schedules the 14 T-state continuation.
func (er *OpsBlock) OpOUTI(cpu *Z80) {
	cpu.ExecBlockOutInc()
	cpu.next = er.microOpBlock16D1
}

// OpOUTD executes the Z80 OUTD block output instruction and schedules the standard 14 T-state chain.
func (er *OpsBlock) OpOUTD(cpu *Z80) {
	cpu.ExecBlockOutDec()
	cpu.next = er.microOpBlock16D1
}

// OpOTIR executes the Z80 OTIR block output instruction and schedules the repeat or completion timing.
func (er *OpsBlock) OpOTIR(cpu *Z80) {
	if cpu.ExecBlockOutIncRepeat() {
		cpu.next = er.microOpBlock21D1 // 21 T-states total
	} else {
		cpu.next = er.microOpBlock16D1 // 16 T-states total
	}
}

// OpOTDR executes the Z80 OTDR block output decrement-repeat instruction and schedules the next timing chain.
func (er *OpsBlock) OpOTDR(cpu *Z80) {
	if cpu.ExecBlockOutDecRepeat() {
		cpu.next = er.microOpBlock21D1 // 21 T-states total
	} else {
		cpu.next = er.microOpBlock16D1 // 16 T-states total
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

// ---------------------------------------------------------------------------
// Micro-catene private per block ops (16T e 21T)
// ---------------------------------------------------------------------------

// microOpBlock16D1: D1 (T3) — noop.
func (er *OpsBlock) microOpBlock16D1(cpu *Z80) {
	cpu.next = er.microOpBlock16D2
}

// microOpBlock16D2: D2 (T4) — noop.
func (er *OpsBlock) microOpBlock16D2(cpu *Z80) {
	cpu.next = er.microOpBlock16D3
}

// microOpBlock16D3: D3 (T5) — noop.
func (er *OpsBlock) microOpBlock16D3(cpu *Z80) {
	cpu.next = er.microOpBlock16D4
}

// microOpBlock16D4: D4 (T6) — noop.
func (er *OpsBlock) microOpBlock16D4(cpu *Z80) {
	cpu.next = er.microOpBlock16D5
}

// microOpBlock16D5: D5 (T7) — noop.
func (er *OpsBlock) microOpBlock16D5(cpu *Z80) {
	cpu.next = er.microOpBlock16D6
}

// microOpBlock16D6: D6 (T8) — noop.
func (er *OpsBlock) microOpBlock16D6(cpu *Z80) {
	cpu.next = er.microOpBlock16D7
}

// microOpBlock16D7: D7 (T9) — noop.
func (er *OpsBlock) microOpBlock16D7(cpu *Z80) {
	cpu.next = er.microOpBlock16D8
}

// microOpBlock16D8: D8 (T10) — noop.
func (er *OpsBlock) microOpBlock16D8(cpu *Z80) {
	cpu.next = er.microOpBlock16D9
}

// microOpBlock16D9: D9 (T11) — noop.
func (er *OpsBlock) microOpBlock16D9(cpu *Z80) {
	cpu.next = er.microOpBlock16D10
}

// microOpBlock16D10: D10 (T12) — noop.
func (er *OpsBlock) microOpBlock16D10(cpu *Z80) {
	cpu.next = er.microOpBlock16D11
}

// microOpBlock16D11: D11 (T13) — noop.
func (er *OpsBlock) microOpBlock16D11(cpu *Z80) {
	cpu.next = er.microOpBlock16D12
}

// microOpBlock16D12: D12 (T14) — noop.
func (er *OpsBlock) microOpBlock16D12(cpu *Z80) {
	cpu.next = er.microOpBlock16D13
}

// microOpBlock16D13: D13 (T15) — noop.
func (er *OpsBlock) microOpBlock16D13(cpu *Z80) {
	cpu.next = er.microOpBlock16D14
}

// microOpBlock16D14: D14 (T16) — return to dispatcher.
func (er *OpsBlock) microOpBlock16D14(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// microOpBlock21D1: D1 (T3) — noop.
func (er *OpsBlock) microOpBlock21D1(cpu *Z80) {
	cpu.next = er.microOpBlock21D2
}

// microOpBlock21D2: D2 (T4) — noop.
func (er *OpsBlock) microOpBlock21D2(cpu *Z80) {
	cpu.next = er.microOpBlock21D3
}

// microOpBlock21D3: D3 (T5) — noop.
func (er *OpsBlock) microOpBlock21D3(cpu *Z80) {
	cpu.next = er.microOpBlock21D4
}

// microOpBlock21D4: D4 (T6) — noop.
func (er *OpsBlock) microOpBlock21D4(cpu *Z80) {
	cpu.next = er.microOpBlock21D5
}

// microOpBlock21D5: D5 (T7) — noop.
func (er *OpsBlock) microOpBlock21D5(cpu *Z80) {
	cpu.next = er.microOpBlock21D6
}

// microOpBlock21D6: D6 (T8) — noop.
func (er *OpsBlock) microOpBlock21D6(cpu *Z80) {
	cpu.next = er.microOpBlock21D7
}

// microOpBlock21D7: D7 (T9) — noop.
func (er *OpsBlock) microOpBlock21D7(cpu *Z80) {
	cpu.next = er.microOpBlock21D8
}

// microOpBlock21D8: D8 (T10) — noop.
func (er *OpsBlock) microOpBlock21D8(cpu *Z80) {
	cpu.next = er.microOpBlock21D9
}

// microOpBlock21D9: D9 (T11) — noop.
func (er *OpsBlock) microOpBlock21D9(cpu *Z80) {
	cpu.next = er.microOpBlock21D10
}

// microOpBlock21D10: D10 (T12) — noop.
func (er *OpsBlock) microOpBlock21D10(cpu *Z80) {
	cpu.next = er.microOpBlock21D11
}

// microOpBlock21D11: D11 (T13) — noop.
func (er *OpsBlock) microOpBlock21D11(cpu *Z80) {
	cpu.next = er.microOpBlock21D12
}

// microOpBlock21D12: D12 (T14) — noop.
func (er *OpsBlock) microOpBlock21D12(cpu *Z80) {
	cpu.next = er.microOpBlock21D13
}

// microOpBlock21D13: D13 (T15) — noop.
func (er *OpsBlock) microOpBlock21D13(cpu *Z80) {
	cpu.next = er.microOpBlock21D14
}

// microOpBlock21D14: D14 (T16) — noop.
func (er *OpsBlock) microOpBlock21D14(cpu *Z80) {
	cpu.next = er.microOpBlock21D15
}

// microOpBlock21D15: D15 (T17) — noop.
func (er *OpsBlock) microOpBlock21D15(cpu *Z80) {
	cpu.next = er.microOpBlock21D16
}

// microOpBlock21D16: D16 (T18) — noop.
func (er *OpsBlock) microOpBlock21D16(cpu *Z80) {
	cpu.next = er.microOpBlock21D17
}

// microOpBlock21D17: D17 (T19) — noop.
func (er *OpsBlock) microOpBlock21D17(cpu *Z80) {
	cpu.next = er.microOpBlock21D18
}

// microOpBlock21D18: D18 (T20) — noop.
func (er *OpsBlock) microOpBlock21D18(cpu *Z80) {
	cpu.next = er.microOpBlock21D19
}

// microOpBlock21D19: D19 (T21) — return to dispatcher.
func (er *OpsBlock) microOpBlock21D19(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}
