// ALU micro-op wrappers for accumulator rotates and ALU operations.
//
// These provide the InstOp* methods needed by the mode table in control_unit.go.

package z80

// OpsALU groups Z80 arithmetic, logic, increment, decrement, and rotate instruction handlers.
type OpsALU struct {
	cu *ControlUnit
}

// NewOpsALU creates an ALU operation handler that uses the provided control unit.
func NewOpsALU(cu *ControlUnit) *OpsALU {
	return &OpsALU{
		cu: cu,
	}
}

// ---- Dedicated ALU operations ----
// Like the real hardware, each operation has its own dedicated logic instead
// of a shared switch: every op is a separate circuit path.

// aluAdd implements ADD A,v: add v (without carry) to A and set flags.
func (er *OpsALU) aluAdd(cpu *Z80, v uint8) {
	cpu.AddFlags(cpu.a, v, 0, true)
	cpu.a = cpu.a + v
}

// aluAdc implements ADC A,v: add v plus carry to A and set flags.
func (er *OpsALU) aluAdc(cpu *Z80, v uint8) {
	var c uint8
	if cpu.GetFlag(FLAG_C) {
		c = 1
	}
	cpu.AddFlags(cpu.a, v, c, true)
	cpu.a = cpu.a + v + c
}

// aluSub implements SUB v: subtract v from A and set flags.
func (er *OpsALU) aluSub(cpu *Z80, v uint8) {
	cpu.AddFlags(cpu.a, v, 0, false)
	cpu.a = cpu.a - v
}

// aluSbc implements SBC A,v: subtract v and carry from A and set flags.
func (er *OpsALU) aluSbc(cpu *Z80, v uint8) {
	var c uint8
	if cpu.GetFlag(FLAG_C) {
		c = 1
	}
	cpu.AddFlags(cpu.a, v, c, false)
	cpu.a = cpu.a - v - c
}

// aluAnd implements AND v: A &= v, logic flags with H set.
func (er *OpsALU) aluAnd(cpu *Z80, v uint8) {
	cpu.a &= v
	cpu.LogicFlags(cpu.a)
	cpu.SetFlagValue(FLAG_H, true)
}

// aluXor implements XOR v: A ^= v, logic flags.
func (er *OpsALU) aluXor(cpu *Z80, v uint8) {
	cpu.a ^= v
	cpu.LogicFlags(cpu.a)
}

// aluOr implements OR v: A |= v, logic flags.
func (er *OpsALU) aluOr(cpu *Z80, v uint8) {
	cpu.a |= v
	cpu.LogicFlags(cpu.a)
}

// aluCp implements CP v: compare A with v (A - v), flags only, A unchanged.
func (er *OpsALU) aluCp(cpu *Z80, v uint8) {
	cpu.SubFlags(cpu.a, v)
}

// ===========================================================================
// ADD A,r — private micro-chain (independent lifecycle, no shared tail)
// ===========================================================================

// InstOpAddA implements ADD A,r (add operand to accumulator).
// Public entry point: decode stage only — selects the datapath for this
// opcode and starts ADD's private numbered chain.
func (er *OpsALU) InstOpAddA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: ADD A,nn
		cpu.next = er.instOpAddImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpAddHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpAddHLD1 // 7T total
		}
	default: // register form: ADD A,r
		cpu.next = er.instOpAddRegD1 // 4T total
	}
}

// instOpAddRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) instOpAddRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.instOpAddRegD2
}

// instOpAddRegD2: D2 (T4, end of M1) — execute ADD A,r + flags, return.
func (er *OpsALU) instOpAddRegD2(cpu *Z80) {
	er.aluAdd(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// instOpAddImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) instOpAddImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpAddImmD2
}

// instOpAddImmD2: D2 (T5) — internal settle.
func (er *OpsALU) instOpAddImmD2(cpu *Z80) { cpu.next = er.instOpAddImmD3 }

// instOpAddImmD3: D3 (T5, M3) — execute ADD A,nn + flags.
func (er *OpsALU) instOpAddImmD3(cpu *Z80) {
	er.aluAdd(cpu, cpu.opVal)
	cpu.next = er.instOpAddImmD4
}

// instOpAddImmD4: D4 (T6) — internal settle.
func (er *OpsALU) instOpAddImmD4(cpu *Z80) { cpu.next = er.instOpAddImmD5 }

// instOpAddImmD5: D5 — return to dispatcher.
func (er *OpsALU) instOpAddImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAddHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) instOpAddHLD1(cpu *Z80) {
	cpu.next = er.instOpAddHLD2
}

// instOpAddHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) instOpAddHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.instOpAddHLD3
}

// instOpAddHLD3: D3 (T7, end of M5) — execute ADD (HL) + flags.
func (er *OpsALU) instOpAddHLD3(cpu *Z80) {
	er.aluAdd(cpu, cpu.opVal)
	cpu.next = er.instOpAddHLD4
}

// instOpAddHLD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpAddHLD4(cpu *Z80) { cpu.next = er.instOpAddHLD5 }

// instOpAddHLD5: D5 — return to dispatcher.
func (er *OpsALU) instOpAddHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAddHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) instOpAddHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpAddHLIdxD2
}

// instOpAddHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) instOpAddHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.instOpAddHLIdxD3
}

// instOpAddHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) instOpAddHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.instOpAddHLIdxD4
}

// instOpAddHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpAddHLIdxD4(cpu *Z80) { cpu.next = er.instOpAddHLIdxD5 }

// instOpAddHLIdxD5: D5 (T9) — execute ADD (IX+d)/(IY+d) + flags.
func (er *OpsALU) instOpAddHLIdxD5(cpu *Z80) {
	er.aluAdd(cpu, cpu.opVal)
	cpu.next = er.instOpAddHLIdxD6
}

// instOpAddHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) instOpAddHLIdxD6(cpu *Z80) { cpu.next = er.instOpAddHLIdxD7 }

// instOpAddHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) instOpAddHLIdxD7(cpu *Z80) { cpu.next = er.instOpAddHLIdxD8 }

// instOpAddHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) instOpAddHLIdxD8(cpu *Z80) { cpu.next = er.instOpAddHLIdxD9 }

// instOpAddHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) instOpAddHLIdxD9(cpu *Z80) { cpu.next = er.instOpAddHLIdxD10 }

// instOpAddHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) instOpAddHLIdxD10(cpu *Z80) { cpu.next = er.instOpAddHLIdxD11 }

// instOpAddHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) instOpAddHLIdxD11(cpu *Z80) { cpu.next = er.instOpAddHLIdxD12 }

// instOpAddHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) instOpAddHLIdxD12(cpu *Z80) { cpu.next = er.instOpAddHLIdxD13 }

// instOpAddHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) instOpAddHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// ADC A,r — private micro-chain (independent lifecycle)
// ===========================================================================

// InstOpAdcA implements ADC A,r (add operand and carry to accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// ADC's private numbered chain.
func (er *OpsALU) InstOpAdcA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: ADC A,nn
		cpu.next = er.instOpAdcImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpAdcHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpAdcHLD1 // 7T total
		}
	default: // register form: ADC A,r
		cpu.next = er.instOpAdcRegD1 // 4T total
	}
}

// instOpAdcRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) instOpAdcRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.instOpAdcRegD2
}

// instOpAdcRegD2: D2 (T4, end of M1) — execute ADC A,r + flags, return.
func (er *OpsALU) instOpAdcRegD2(cpu *Z80) {
	er.aluAdc(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// instOpAdcImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) instOpAdcImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpAdcImmD2
}

// instOpAdcImmD2: D2 (T5) — internal settle.
func (er *OpsALU) instOpAdcImmD2(cpu *Z80) { cpu.next = er.instOpAdcImmD3 }

// instOpAdcImmD3: D3 (T5, M3) — execute ADC A,nn + flags.
func (er *OpsALU) instOpAdcImmD3(cpu *Z80) {
	er.aluAdc(cpu, cpu.opVal)
	cpu.next = er.instOpAdcImmD4
}

// instOpAdcImmD4: D4 (T6) — internal settle.
func (er *OpsALU) instOpAdcImmD4(cpu *Z80) { cpu.next = er.instOpAdcImmD5 }

// instOpAdcImmD5: D5 — return to dispatcher.
func (er *OpsALU) instOpAdcImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAdcHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) instOpAdcHLD1(cpu *Z80) {
	cpu.next = er.instOpAdcHLD2
}

// instOpAdcHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) instOpAdcHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.instOpAdcHLD3
}

// instOpAdcHLD3: D3 (T7, end of M5) — execute ADC (HL) + flags.
func (er *OpsALU) instOpAdcHLD3(cpu *Z80) {
	er.aluAdc(cpu, cpu.opVal)
	cpu.next = er.instOpAdcHLD4
}

// instOpAdcHLD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpAdcHLD4(cpu *Z80) { cpu.next = er.instOpAdcHLD5 }

// instOpAdcHLD5: D5 — return to dispatcher.
func (er *OpsALU) instOpAdcHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAdcHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) instOpAdcHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpAdcHLIdxD2
}

// instOpAdcHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) instOpAdcHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.instOpAdcHLIdxD3
}

// instOpAdcHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) instOpAdcHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.instOpAdcHLIdxD4
}

// instOpAdcHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpAdcHLIdxD4(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD5 }

// instOpAdcHLIdxD5: D5 (T9) — execute ADC (IX+d)/(IY+d) + flags.
func (er *OpsALU) instOpAdcHLIdxD5(cpu *Z80) {
	er.aluAdc(cpu, cpu.opVal)
	cpu.next = er.instOpAdcHLIdxD6
}

// instOpAdcHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) instOpAdcHLIdxD6(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD7 }

// instOpAdcHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) instOpAdcHLIdxD7(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD8 }

// instOpAdcHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) instOpAdcHLIdxD8(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD9 }

// instOpAdcHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) instOpAdcHLIdxD9(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD10 }

// instOpAdcHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) instOpAdcHLIdxD10(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD11 }

// instOpAdcHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) instOpAdcHLIdxD11(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD12 }

// instOpAdcHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) instOpAdcHLIdxD12(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD13 }

// instOpAdcHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) instOpAdcHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// SUB A,r — private micro-chain (independent lifecycle)
// ===========================================================================

// InstOpSubA implements SUB A,r (subtract operand from accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// SUB's private numbered chain.
func (er *OpsALU) InstOpSubA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: SUB A,nn
		cpu.next = er.instOpSubImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpSubHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpSubHLD1 // 7T total
		}
	default: // register form: SUB A,r
		cpu.next = er.instOpSubRegD1 // 4T total
	}
}

// instOpSubRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) instOpSubRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.instOpSubRegD2
}

// instOpSubRegD2: D2 (T4, end of M1) — execute SUB A,r + flags, return.
func (er *OpsALU) instOpSubRegD2(cpu *Z80) {
	er.aluSub(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// instOpSubImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) instOpSubImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpSubImmD2
}

// instOpSubImmD2: D2 (T5) — internal settle.
func (er *OpsALU) instOpSubImmD2(cpu *Z80) { cpu.next = er.instOpSubImmD3 }

// instOpSubImmD3: D3 (T5, M3) — execute SUB A,nn + flags.
func (er *OpsALU) instOpSubImmD3(cpu *Z80) {
	er.aluSub(cpu, cpu.opVal)
	cpu.next = er.instOpSubImmD4
}

// instOpSubImmD4: D4 (T6) — internal settle.
func (er *OpsALU) instOpSubImmD4(cpu *Z80) { cpu.next = er.instOpSubImmD5 }

// instOpSubImmD5: D5 — return to dispatcher.
func (er *OpsALU) instOpSubImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSubHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) instOpSubHLD1(cpu *Z80) {
	cpu.next = er.instOpSubHLD2
}

// instOpSubHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) instOpSubHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.instOpSubHLD3
}

// instOpSubHLD3: D3 (T7, end of M5) — execute SUB (HL) + flags.
func (er *OpsALU) instOpSubHLD3(cpu *Z80) {
	er.aluSub(cpu, cpu.opVal)
	cpu.next = er.instOpSubHLD4
}

// instOpSubHLD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpSubHLD4(cpu *Z80) { cpu.next = er.instOpSubHLD5 }

// instOpSubHLD5: D5 — return to dispatcher.
func (er *OpsALU) instOpSubHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSubHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) instOpSubHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpSubHLIdxD2
}

// instOpSubHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) instOpSubHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.instOpSubHLIdxD3
}

// instOpSubHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) instOpSubHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.instOpSubHLIdxD4
}

// instOpSubHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpSubHLIdxD4(cpu *Z80) { cpu.next = er.instOpSubHLIdxD5 }

// instOpSubHLIdxD5: D5 (T9) — execute SUB (IX+d)/(IY+d) + flags.
func (er *OpsALU) instOpSubHLIdxD5(cpu *Z80) {
	er.aluSub(cpu, cpu.opVal)
	cpu.next = er.instOpSubHLIdxD6
}

// instOpSubHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) instOpSubHLIdxD6(cpu *Z80) { cpu.next = er.instOpSubHLIdxD7 }

// instOpSubHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) instOpSubHLIdxD7(cpu *Z80) { cpu.next = er.instOpSubHLIdxD8 }

// instOpSubHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) instOpSubHLIdxD8(cpu *Z80) { cpu.next = er.instOpSubHLIdxD9 }

// instOpSubHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) instOpSubHLIdxD9(cpu *Z80) { cpu.next = er.instOpSubHLIdxD10 }

// instOpSubHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) instOpSubHLIdxD10(cpu *Z80) { cpu.next = er.instOpSubHLIdxD11 }

// instOpSubHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) instOpSubHLIdxD11(cpu *Z80) { cpu.next = er.instOpSubHLIdxD12 }

// instOpSubHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) instOpSubHLIdxD12(cpu *Z80) { cpu.next = er.instOpSubHLIdxD13 }

// instOpSubHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) instOpSubHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// SBC A,r — private micro-chain (independent lifecycle)
// ===========================================================================

// InstOpSbcA implements SBC A,r (subtract operand and carry from accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// SBC's private numbered chain.
func (er *OpsALU) InstOpSbcA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: SBC A,nn
		cpu.next = er.instOpSbcImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpSbcHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpSbcHLD1 // 7T total
		}
	default: // register form: SBC A,r
		cpu.next = er.instOpSbcRegD1 // 4T total
	}
}

// instOpSbcRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) instOpSbcRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.instOpSbcRegD2
}

// instOpSbcRegD2: D2 (T4, end of M1) — execute SBC A,r + flags, return.
func (er *OpsALU) instOpSbcRegD2(cpu *Z80) {
	er.aluSbc(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// instOpSbcImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) instOpSbcImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpSbcImmD2
}

// instOpSbcImmD2: D2 (T5) — internal settle.
func (er *OpsALU) instOpSbcImmD2(cpu *Z80) { cpu.next = er.instOpSbcImmD3 }

// instOpSbcImmD3: D3 (T5, M3) — execute SBC A,nn + flags.
func (er *OpsALU) instOpSbcImmD3(cpu *Z80) {
	er.aluSbc(cpu, cpu.opVal)
	cpu.next = er.instOpSbcImmD4
}

// instOpSbcImmD4: D4 (T6) — internal settle.
func (er *OpsALU) instOpSbcImmD4(cpu *Z80) { cpu.next = er.instOpSbcImmD5 }

// instOpSbcImmD5: D5 — return to dispatcher.
func (er *OpsALU) instOpSbcImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSbcHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) instOpSbcHLD1(cpu *Z80) {
	cpu.next = er.instOpSbcHLD2
}

// instOpSbcHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) instOpSbcHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.instOpSbcHLD3
}

// instOpSbcHLD3: D3 (T7, end of M5) — execute SBC (HL) + flags.
func (er *OpsALU) instOpSbcHLD3(cpu *Z80) {
	er.aluSbc(cpu, cpu.opVal)
	cpu.next = er.instOpSbcHLD4
}

// instOpSbcHLD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpSbcHLD4(cpu *Z80) { cpu.next = er.instOpSbcHLD5 }

// instOpSbcHLD5: D5 — return to dispatcher.
func (er *OpsALU) instOpSbcHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSbcHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) instOpSbcHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpSbcHLIdxD2
}

// instOpSbcHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) instOpSbcHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.instOpSbcHLIdxD3
}

// instOpSbcHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) instOpSbcHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.instOpSbcHLIdxD4
}

// instOpSbcHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpSbcHLIdxD4(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD5 }

// instOpSbcHLIdxD5: D5 (T9) — execute SBC (IX+d)/(IY+d) + flags.
func (er *OpsALU) instOpSbcHLIdxD5(cpu *Z80) {
	er.aluSbc(cpu, cpu.opVal)
	cpu.next = er.instOpSbcHLIdxD6
}

// instOpSbcHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) instOpSbcHLIdxD6(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD7 }

// instOpSbcHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) instOpSbcHLIdxD7(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD8 }

// instOpSbcHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) instOpSbcHLIdxD8(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD9 }

// instOpSbcHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) instOpSbcHLIdxD9(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD10 }

// instOpSbcHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) instOpSbcHLIdxD10(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD11 }

// instOpSbcHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) instOpSbcHLIdxD11(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD12 }

// instOpSbcHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) instOpSbcHLIdxD12(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD13 }

// instOpSbcHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) instOpSbcHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// AND A,r — private micro-chain (independent lifecycle)
// ===========================================================================

// InstOpAndA implements AND A,r (AND operand with accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// AND's private numbered chain.
func (er *OpsALU) InstOpAndA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: AND A,nn
		cpu.next = er.instOpAndImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpAndHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpAndHLD1 // 7T total
		}
	default: // register form: AND A,r
		cpu.next = er.instOpAndRegD1 // 4T total
	}
}

// instOpAndRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) instOpAndRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.instOpAndRegD2
}

// instOpAndRegD2: D2 (T4, end of M1) — execute AND A,r + flags, return.
func (er *OpsALU) instOpAndRegD2(cpu *Z80) {
	er.aluAnd(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// instOpAndImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) instOpAndImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpAndImmD2
}

// instOpAndImmD2: D2 (T5) — internal settle.
func (er *OpsALU) instOpAndImmD2(cpu *Z80) { cpu.next = er.instOpAndImmD3 }

// instOpAndImmD3: D3 (T5, M3) — execute AND A,nn + flags.
func (er *OpsALU) instOpAndImmD3(cpu *Z80) {
	er.aluAnd(cpu, cpu.opVal)
	cpu.next = er.instOpAndImmD4
}

// instOpAndImmD4: D4 (T6) — internal settle.
func (er *OpsALU) instOpAndImmD4(cpu *Z80) { cpu.next = er.instOpAndImmD5 }

// instOpAndImmD5: D5 — return to dispatcher.
func (er *OpsALU) instOpAndImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAndHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) instOpAndHLD1(cpu *Z80) {
	cpu.next = er.instOpAndHLD2
}

// instOpAndHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) instOpAndHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.instOpAndHLD3
}

// instOpAndHLD3: D3 (T7, end of M5) — execute AND (HL) + flags.
func (er *OpsALU) instOpAndHLD3(cpu *Z80) {
	er.aluAnd(cpu, cpu.opVal)
	cpu.next = er.instOpAndHLD4
}

// instOpAndHLD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpAndHLD4(cpu *Z80) { cpu.next = er.instOpAndHLD5 }

// instOpAndHLD5: D5 — return to dispatcher.
func (er *OpsALU) instOpAndHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAndHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) instOpAndHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpAndHLIdxD2
}

// instOpAndHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) instOpAndHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.instOpAndHLIdxD3
}

// instOpAndHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) instOpAndHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.instOpAndHLIdxD4
}

// instOpAndHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpAndHLIdxD4(cpu *Z80) { cpu.next = er.instOpAndHLIdxD5 }

// instOpAndHLIdxD5: D5 (T9) — execute AND (IX+d)/(IY+d) + flags.
func (er *OpsALU) instOpAndHLIdxD5(cpu *Z80) {
	er.aluAnd(cpu, cpu.opVal)
	cpu.next = er.instOpAndHLIdxD6
}

// instOpAndHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) instOpAndHLIdxD6(cpu *Z80) { cpu.next = er.instOpAndHLIdxD7 }

// instOpAndHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) instOpAndHLIdxD7(cpu *Z80) { cpu.next = er.instOpAndHLIdxD8 }

// instOpAndHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) instOpAndHLIdxD8(cpu *Z80) { cpu.next = er.instOpAndHLIdxD9 }

// instOpAndHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) instOpAndHLIdxD9(cpu *Z80) { cpu.next = er.instOpAndHLIdxD10 }

// instOpAndHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) instOpAndHLIdxD10(cpu *Z80) { cpu.next = er.instOpAndHLIdxD11 }

// instOpAndHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) instOpAndHLIdxD11(cpu *Z80) { cpu.next = er.instOpAndHLIdxD12 }

// instOpAndHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) instOpAndHLIdxD12(cpu *Z80) { cpu.next = er.instOpAndHLIdxD13 }

// instOpAndHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) instOpAndHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// XOR A,r — private micro-chain (independent lifecycle)
// ===========================================================================

// InstOpXorA implements XOR A,r (XOR operand with accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// XOR's private numbered chain.
func (er *OpsALU) InstOpXorA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: XOR A,nn
		cpu.next = er.instOpXorImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpXorHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpXorHLD1 // 7T total
		}
	default: // register form: XOR A,r
		cpu.next = er.instOpXorRegD1 // 4T total
	}
}

// instOpXorRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) instOpXorRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.instOpXorRegD2
}

// instOpXorRegD2: D2 (T4, end of M1) — execute XOR A,r + flags, return.
func (er *OpsALU) instOpXorRegD2(cpu *Z80) {
	er.aluXor(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// instOpXorImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) instOpXorImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpXorImmD2
}

// instOpXorImmD2: D2 (T5) — internal settle.
func (er *OpsALU) instOpXorImmD2(cpu *Z80) { cpu.next = er.instOpXorImmD3 }

// instOpXorImmD3: D3 (T5, M3) — execute XOR A,nn + flags.
func (er *OpsALU) instOpXorImmD3(cpu *Z80) {
	er.aluXor(cpu, cpu.opVal)
	cpu.next = er.instOpXorImmD4
}

// instOpXorImmD4: D4 (T6) — internal settle.
func (er *OpsALU) instOpXorImmD4(cpu *Z80) { cpu.next = er.instOpXorImmD5 }

// instOpXorImmD5: D5 — return to dispatcher.
func (er *OpsALU) instOpXorImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpXorHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) instOpXorHLD1(cpu *Z80) {
	cpu.next = er.instOpXorHLD2
}

// instOpXorHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) instOpXorHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.instOpXorHLD3
}

// instOpXorHLD3: D3 (T7, end of M5) — execute XOR (HL) + flags.
func (er *OpsALU) instOpXorHLD3(cpu *Z80) {
	er.aluXor(cpu, cpu.opVal)
	cpu.next = er.instOpXorHLD4
}

// instOpXorHLD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpXorHLD4(cpu *Z80) { cpu.next = er.instOpXorHLD5 }

// instOpXorHLD5: D5 — return to dispatcher.
func (er *OpsALU) instOpXorHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpXorHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) instOpXorHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpXorHLIdxD2
}

// instOpXorHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) instOpXorHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.instOpXorHLIdxD3
}

// instOpXorHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) instOpXorHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.instOpXorHLIdxD4
}

// instOpXorHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpXorHLIdxD4(cpu *Z80) { cpu.next = er.instOpXorHLIdxD5 }

// instOpXorHLIdxD5: D5 (T9) — execute XOR (IX+d)/(IY+d) + flags.
func (er *OpsALU) instOpXorHLIdxD5(cpu *Z80) {
	er.aluXor(cpu, cpu.opVal)
	cpu.next = er.instOpXorHLIdxD6
}

// instOpXorHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) instOpXorHLIdxD6(cpu *Z80) { cpu.next = er.instOpXorHLIdxD7 }

// instOpXorHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) instOpXorHLIdxD7(cpu *Z80) { cpu.next = er.instOpXorHLIdxD8 }

// instOpXorHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) instOpXorHLIdxD8(cpu *Z80) { cpu.next = er.instOpXorHLIdxD9 }

// instOpXorHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) instOpXorHLIdxD9(cpu *Z80) { cpu.next = er.instOpXorHLIdxD10 }

// instOpXorHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) instOpXorHLIdxD10(cpu *Z80) { cpu.next = er.instOpXorHLIdxD11 }

// instOpXorHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) instOpXorHLIdxD11(cpu *Z80) { cpu.next = er.instOpXorHLIdxD12 }

// instOpXorHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) instOpXorHLIdxD12(cpu *Z80) { cpu.next = er.instOpXorHLIdxD13 }

// instOpXorHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) instOpXorHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// OR A,r — private micro-chain (independent lifecycle)
// ===========================================================================

// InstOpOrA implements OR A,r (OR operand with accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// OR's private numbered chain.
func (er *OpsALU) InstOpOrA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: OR A,nn
		cpu.next = er.instOpOrImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpOrHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpOrHLD1 // 7T total
		}
	default: // register form: OR A,r
		cpu.next = er.instOpOrRegD1 // 4T total
	}
}

// instOpOrRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) instOpOrRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.instOpOrRegD2
}

// instOpOrRegD2: D2 (T4, end of M1) — execute OR A,r + flags, return.
func (er *OpsALU) instOpOrRegD2(cpu *Z80) {
	er.aluOr(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// instOpOrImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) instOpOrImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpOrImmD2
}

// instOpOrImmD2: D2 (T5) — internal settle.
func (er *OpsALU) instOpOrImmD2(cpu *Z80) { cpu.next = er.instOpOrImmD3 }

// instOpOrImmD3: D3 (T5, M3) — execute OR A,nn + flags.
func (er *OpsALU) instOpOrImmD3(cpu *Z80) {
	er.aluOr(cpu, cpu.opVal)
	cpu.next = er.instOpOrImmD4
}

// instOpOrImmD4: D4 (T6) — internal settle.
func (er *OpsALU) instOpOrImmD4(cpu *Z80) { cpu.next = er.instOpOrImmD5 }

// instOpOrImmD5: D5 — return to dispatcher.
func (er *OpsALU) instOpOrImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpOrHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) instOpOrHLD1(cpu *Z80) {
	cpu.next = er.instOpOrHLD2
}

// instOpOrHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) instOpOrHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.instOpOrHLD3
}

// instOpOrHLD3: D3 (T7, end of M5) — execute OR (HL) + flags.
func (er *OpsALU) instOpOrHLD3(cpu *Z80) {
	er.aluOr(cpu, cpu.opVal)
	cpu.next = er.instOpOrHLD4
}

// instOpOrHLD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpOrHLD4(cpu *Z80) { cpu.next = er.instOpOrHLD5 }

// instOpOrHLD5: D5 — return to dispatcher.
func (er *OpsALU) instOpOrHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpOrHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) instOpOrHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpOrHLIdxD2
}

// instOpOrHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) instOpOrHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.instOpOrHLIdxD3
}

// instOpOrHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) instOpOrHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.instOpOrHLIdxD4
}

// instOpOrHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpOrHLIdxD4(cpu *Z80) { cpu.next = er.instOpOrHLIdxD5 }

// instOpOrHLIdxD5: D5 (T9) — execute OR (IX+d)/(IY+d) + flags.
func (er *OpsALU) instOpOrHLIdxD5(cpu *Z80) {
	er.aluOr(cpu, cpu.opVal)
	cpu.next = er.instOpOrHLIdxD6
}

// instOpOrHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) instOpOrHLIdxD6(cpu *Z80) { cpu.next = er.instOpOrHLIdxD7 }

// instOpOrHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) instOpOrHLIdxD7(cpu *Z80) { cpu.next = er.instOpOrHLIdxD8 }

// instOpOrHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) instOpOrHLIdxD8(cpu *Z80) { cpu.next = er.instOpOrHLIdxD9 }

// instOpOrHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) instOpOrHLIdxD9(cpu *Z80) { cpu.next = er.instOpOrHLIdxD10 }

// instOpOrHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) instOpOrHLIdxD10(cpu *Z80) { cpu.next = er.instOpOrHLIdxD11 }

// instOpOrHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) instOpOrHLIdxD11(cpu *Z80) { cpu.next = er.instOpOrHLIdxD12 }

// instOpOrHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) instOpOrHLIdxD12(cpu *Z80) { cpu.next = er.instOpOrHLIdxD13 }

// instOpOrHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) instOpOrHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// CP r — private micro-chain (independent lifecycle)
// ===========================================================================

// InstOpCpA implements CP r (compare operand with accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// CP's private numbered chain.
func (er *OpsALU) InstOpCpA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case (op & 0xC0) == 0xC0: // immediate form: CP nn
		cpu.next = er.instOpCpImmD1
	case (op & 0x07) == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpCpHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpCpHLD1 // 7T total
		}
	default: // register form: CP r
		cpu.next = er.instOpCpRegD1 // 4T total
	}
}

// instOpCpRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) instOpCpRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.instOpCpRegD2
}

// instOpCpRegD2: D2 (T4, end of M1) — execute CP r + flags, return.
func (er *OpsALU) instOpCpRegD2(cpu *Z80) {
	er.aluCp(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// instOpCpImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) instOpCpImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpCpImmD2
}

// instOpCpImmD2: D2 (T5) — internal settle.
func (er *OpsALU) instOpCpImmD2(cpu *Z80) { cpu.next = er.instOpCpImmD3 }

// instOpCpImmD3: D3 (T5, M3) — execute CP A,nn + flags.
func (er *OpsALU) instOpCpImmD3(cpu *Z80) {
	er.aluCp(cpu, cpu.opVal)
	cpu.next = er.instOpCpImmD4
}

// instOpCpImmD4: D4 (T6) — internal settle.
func (er *OpsALU) instOpCpImmD4(cpu *Z80) { cpu.next = er.instOpCpImmD5 }

// instOpCpImmD5: D5 — return to dispatcher.
func (er *OpsALU) instOpCpImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpCpHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) instOpCpHLD1(cpu *Z80) {
	cpu.next = er.instOpCpHLD2
}

// instOpCpHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) instOpCpHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.instOpCpHLD3
}

// instOpCpHLD3: D3 (T7, end of M5) — execute CP (HL) + flags.
func (er *OpsALU) instOpCpHLD3(cpu *Z80) {
	er.aluCp(cpu, cpu.opVal)
	cpu.next = er.instOpCpHLD4
}

// instOpCpHLD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpCpHLD4(cpu *Z80) { cpu.next = er.instOpCpHLD5 }

// instOpCpHLD5: D5 — return to dispatcher.
func (er *OpsALU) instOpCpHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpCpHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) instOpCpHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.instOpCpHLIdxD2
}

// instOpCpHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) instOpCpHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.instOpCpHLIdxD3
}

// instOpCpHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) instOpCpHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.instOpCpHLIdxD4
}

// instOpCpHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) instOpCpHLIdxD4(cpu *Z80) { cpu.next = er.instOpCpHLIdxD5 }

// instOpCpHLIdxD5: D5 (T9) — execute CP (IX+d)/(IY+d) + flags.
func (er *OpsALU) instOpCpHLIdxD5(cpu *Z80) {
	er.aluCp(cpu, cpu.opVal)
	cpu.next = er.instOpCpHLIdxD6
}

// instOpCpHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) instOpCpHLIdxD6(cpu *Z80) { cpu.next = er.instOpCpHLIdxD7 }

// instOpCpHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) instOpCpHLIdxD7(cpu *Z80) { cpu.next = er.instOpCpHLIdxD8 }

// instOpCpHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) instOpCpHLIdxD8(cpu *Z80) { cpu.next = er.instOpCpHLIdxD9 }

// instOpCpHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) instOpCpHLIdxD9(cpu *Z80) { cpu.next = er.instOpCpHLIdxD10 }

// instOpCpHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) instOpCpHLIdxD10(cpu *Z80) { cpu.next = er.instOpCpHLIdxD11 }

// instOpCpHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) instOpCpHLIdxD11(cpu *Z80) { cpu.next = er.instOpCpHLIdxD12 }

// instOpCpHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) instOpCpHLIdxD12(cpu *Z80) { cpu.next = er.instOpCpHLIdxD13 }

// instOpCpHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) instOpCpHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }
