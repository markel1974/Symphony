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

// OpAddA implements ADD A,r (add operand to accumulator).
// Public entry point: decode stage only — selects the datapath for this
// opcode and starts ADD's private numbered chain.
func (er *OpsALU) OpAddA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: ADD A,nn
		cpu.next = er.microOpAddImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.microOpAddHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.microOpAddHLD1 // 7T total
		}
	default: // register form: ADD A,r
		cpu.next = er.microOpAddRegD1 // 4T total
	}
}

// microOpAddRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) microOpAddRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.microOpAddRegD2
}

// microOpAddRegD2: D2 (T4, end of M1) — execute ADD A,r + flags, return.
func (er *OpsALU) microOpAddRegD2(cpu *Z80) {
	er.aluAdd(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// microOpAddImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) microOpAddImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpAddImmD2
}

// microOpAddImmD2: D2 (T5) — internal settle.
func (er *OpsALU) microOpAddImmD2(cpu *Z80) { cpu.next = er.microOpAddImmD3 }

// microOpAddImmD3: D3 (T5, M3) — execute ADD A,nn + flags.
func (er *OpsALU) microOpAddImmD3(cpu *Z80) {
	er.aluAdd(cpu, cpu.opVal)
	cpu.next = er.microOpAddImmD4
}

// microOpAddImmD4: D4 (T6) — internal settle.
func (er *OpsALU) microOpAddImmD4(cpu *Z80) { cpu.next = er.microOpAddImmD5 }

// microOpAddImmD5: D5 — return to dispatcher.
func (er *OpsALU) microOpAddImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpAddHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) microOpAddHLD1(cpu *Z80) {
	cpu.next = er.microOpAddHLD2
}

// microOpAddHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) microOpAddHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.microOpAddHLD3
}

// microOpAddHLD3: D3 (T7, end of M5) — execute ADD (HL) + flags.
func (er *OpsALU) microOpAddHLD3(cpu *Z80) {
	er.aluAdd(cpu, cpu.opVal)
	cpu.next = er.microOpAddHLD4
}

// microOpAddHLD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpAddHLD4(cpu *Z80) { cpu.next = er.microOpAddHLD5 }

// microOpAddHLD5: D5 — return to dispatcher.
func (er *OpsALU) microOpAddHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpAddHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) microOpAddHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpAddHLIdxD2
}

// microOpAddHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) microOpAddHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.microOpAddHLIdxD3
}

// microOpAddHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) microOpAddHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.microOpAddHLIdxD4
}

// microOpAddHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpAddHLIdxD4(cpu *Z80) { cpu.next = er.microOpAddHLIdxD5 }

// microOpAddHLIdxD5: D5 (T9) — execute ADD (IX+d)/(IY+d) + flags.
func (er *OpsALU) microOpAddHLIdxD5(cpu *Z80) {
	er.aluAdd(cpu, cpu.opVal)
	cpu.next = er.microOpAddHLIdxD6
}

// microOpAddHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) microOpAddHLIdxD6(cpu *Z80) { cpu.next = er.microOpAddHLIdxD7 }

// microOpAddHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) microOpAddHLIdxD7(cpu *Z80) { cpu.next = er.microOpAddHLIdxD8 }

// microOpAddHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) microOpAddHLIdxD8(cpu *Z80) { cpu.next = er.microOpAddHLIdxD9 }

// microOpAddHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) microOpAddHLIdxD9(cpu *Z80) { cpu.next = er.microOpAddHLIdxD10 }

// microOpAddHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) microOpAddHLIdxD10(cpu *Z80) { cpu.next = er.microOpAddHLIdxD11 }

// microOpAddHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) microOpAddHLIdxD11(cpu *Z80) { cpu.next = er.microOpAddHLIdxD12 }

// microOpAddHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) microOpAddHLIdxD12(cpu *Z80) { cpu.next = er.microOpAddHLIdxD13 }

// microOpAddHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) microOpAddHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// ADC A,r — private micro-chain (independent lifecycle)
// ===========================================================================

// OpAdcA implements ADC A,r (add operand and carry to accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// ADC's private numbered chain.
func (er *OpsALU) OpAdcA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: ADC A,nn
		cpu.next = er.microOpAdcImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.microOpAdcHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.microOpAdcHLD1 // 7T total
		}
	default: // register form: ADC A,r
		cpu.next = er.microOpAdcRegD1 // 4T total
	}
}

// microOpAdcRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) microOpAdcRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.microOpAdcRegD2
}

// microOpAdcRegD2: D2 (T4, end of M1) — execute ADC A,r + flags, return.
func (er *OpsALU) microOpAdcRegD2(cpu *Z80) {
	er.aluAdc(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// microOpAdcImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) microOpAdcImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpAdcImmD2
}

// microOpAdcImmD2: D2 (T5) — internal settle.
func (er *OpsALU) microOpAdcImmD2(cpu *Z80) { cpu.next = er.microOpAdcImmD3 }

// microOpAdcImmD3: D3 (T5, M3) — execute ADC A,nn + flags.
func (er *OpsALU) microOpAdcImmD3(cpu *Z80) {
	er.aluAdc(cpu, cpu.opVal)
	cpu.next = er.microOpAdcImmD4
}

// microOpAdcImmD4: D4 (T6) — internal settle.
func (er *OpsALU) microOpAdcImmD4(cpu *Z80) { cpu.next = er.microOpAdcImmD5 }

// microOpAdcImmD5: D5 — return to dispatcher.
func (er *OpsALU) microOpAdcImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpAdcHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) microOpAdcHLD1(cpu *Z80) {
	cpu.next = er.microOpAdcHLD2
}

// microOpAdcHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) microOpAdcHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.microOpAdcHLD3
}

// microOpAdcHLD3: D3 (T7, end of M5) — execute ADC (HL) + flags.
func (er *OpsALU) microOpAdcHLD3(cpu *Z80) {
	er.aluAdc(cpu, cpu.opVal)
	cpu.next = er.microOpAdcHLD4
}

// microOpAdcHLD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpAdcHLD4(cpu *Z80) { cpu.next = er.microOpAdcHLD5 }

// microOpAdcHLD5: D5 — return to dispatcher.
func (er *OpsALU) microOpAdcHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpAdcHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) microOpAdcHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpAdcHLIdxD2
}

// microOpAdcHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) microOpAdcHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.microOpAdcHLIdxD3
}

// microOpAdcHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) microOpAdcHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.microOpAdcHLIdxD4
}

// microOpAdcHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpAdcHLIdxD4(cpu *Z80) { cpu.next = er.microOpAdcHLIdxD5 }

// microOpAdcHLIdxD5: D5 (T9) — execute ADC (IX+d)/(IY+d) + flags.
func (er *OpsALU) microOpAdcHLIdxD5(cpu *Z80) {
	er.aluAdc(cpu, cpu.opVal)
	cpu.next = er.microOpAdcHLIdxD6
}

// microOpAdcHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) microOpAdcHLIdxD6(cpu *Z80) { cpu.next = er.microOpAdcHLIdxD7 }

// microOpAdcHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) microOpAdcHLIdxD7(cpu *Z80) { cpu.next = er.microOpAdcHLIdxD8 }

// microOpAdcHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) microOpAdcHLIdxD8(cpu *Z80) { cpu.next = er.microOpAdcHLIdxD9 }

// microOpAdcHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) microOpAdcHLIdxD9(cpu *Z80) { cpu.next = er.microOpAdcHLIdxD10 }

// microOpAdcHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) microOpAdcHLIdxD10(cpu *Z80) { cpu.next = er.microOpAdcHLIdxD11 }

// microOpAdcHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) microOpAdcHLIdxD11(cpu *Z80) { cpu.next = er.microOpAdcHLIdxD12 }

// microOpAdcHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) microOpAdcHLIdxD12(cpu *Z80) { cpu.next = er.microOpAdcHLIdxD13 }

// microOpAdcHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) microOpAdcHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// SUB A,r — private micro-chain (independent lifecycle)
// ===========================================================================

// OpSubA implements SUB A,r (subtract operand from accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// SUB's private numbered chain.
func (er *OpsALU) OpSubA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: SUB A,nn
		cpu.next = er.microOpSubImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.microOpSubHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.microOpSubHLD1 // 7T total
		}
	default: // register form: SUB A,r
		cpu.next = er.microOpSubRegD1 // 4T total
	}
}

// microOpSubRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) microOpSubRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.microOpSubRegD2
}

// microOpSubRegD2: D2 (T4, end of M1) — execute SUB A,r + flags, return.
func (er *OpsALU) microOpSubRegD2(cpu *Z80) {
	er.aluSub(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// microOpSubImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) microOpSubImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpSubImmD2
}

// microOpSubImmD2: D2 (T5) — internal settle.
func (er *OpsALU) microOpSubImmD2(cpu *Z80) { cpu.next = er.microOpSubImmD3 }

// microOpSubImmD3: D3 (T5, M3) — execute SUB A,nn + flags.
func (er *OpsALU) microOpSubImmD3(cpu *Z80) {
	er.aluSub(cpu, cpu.opVal)
	cpu.next = er.microOpSubImmD4
}

// microOpSubImmD4: D4 (T6) — internal settle.
func (er *OpsALU) microOpSubImmD4(cpu *Z80) { cpu.next = er.microOpSubImmD5 }

// microOpSubImmD5: D5 — return to dispatcher.
func (er *OpsALU) microOpSubImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpSubHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) microOpSubHLD1(cpu *Z80) {
	cpu.next = er.microOpSubHLD2
}

// microOpSubHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) microOpSubHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.microOpSubHLD3
}

// microOpSubHLD3: D3 (T7, end of M5) — execute SUB (HL) + flags.
func (er *OpsALU) microOpSubHLD3(cpu *Z80) {
	er.aluSub(cpu, cpu.opVal)
	cpu.next = er.microOpSubHLD4
}

// microOpSubHLD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpSubHLD4(cpu *Z80) { cpu.next = er.microOpSubHLD5 }

// microOpSubHLD5: D5 — return to dispatcher.
func (er *OpsALU) microOpSubHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpSubHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) microOpSubHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpSubHLIdxD2
}

// microOpSubHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) microOpSubHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.microOpSubHLIdxD3
}

// microOpSubHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) microOpSubHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.microOpSubHLIdxD4
}

// microOpSubHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpSubHLIdxD4(cpu *Z80) { cpu.next = er.microOpSubHLIdxD5 }

// microOpSubHLIdxD5: D5 (T9) — execute SUB (IX+d)/(IY+d) + flags.
func (er *OpsALU) microOpSubHLIdxD5(cpu *Z80) {
	er.aluSub(cpu, cpu.opVal)
	cpu.next = er.microOpSubHLIdxD6
}

// microOpSubHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) microOpSubHLIdxD6(cpu *Z80) { cpu.next = er.microOpSubHLIdxD7 }

// microOpSubHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) microOpSubHLIdxD7(cpu *Z80) { cpu.next = er.microOpSubHLIdxD8 }

// microOpSubHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) microOpSubHLIdxD8(cpu *Z80) { cpu.next = er.microOpSubHLIdxD9 }

// microOpSubHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) microOpSubHLIdxD9(cpu *Z80) { cpu.next = er.microOpSubHLIdxD10 }

// microOpSubHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) microOpSubHLIdxD10(cpu *Z80) { cpu.next = er.microOpSubHLIdxD11 }

// microOpSubHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) microOpSubHLIdxD11(cpu *Z80) { cpu.next = er.microOpSubHLIdxD12 }

// microOpSubHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) microOpSubHLIdxD12(cpu *Z80) { cpu.next = er.microOpSubHLIdxD13 }

// microOpSubHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) microOpSubHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// SBC A,r — private micro-chain (independent lifecycle)
// ===========================================================================

// OpSbcA implements SBC A,r (subtract operand and carry from accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// SBC's private numbered chain.
func (er *OpsALU) OpSbcA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: SBC A,nn
		cpu.next = er.microOpSbcImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.microOpSbcHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.microOpSbcHLD1 // 7T total
		}
	default: // register form: SBC A,r
		cpu.next = er.microOpSbcRegD1 // 4T total
	}
}

// microOpSbcRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) microOpSbcRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.microOpSbcRegD2
}

// microOpSbcRegD2: D2 (T4, end of M1) — execute SBC A,r + flags, return.
func (er *OpsALU) microOpSbcRegD2(cpu *Z80) {
	er.aluSbc(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// microOpSbcImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) microOpSbcImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpSbcImmD2
}

// microOpSbcImmD2: D2 (T5) — internal settle.
func (er *OpsALU) microOpSbcImmD2(cpu *Z80) { cpu.next = er.microOpSbcImmD3 }

// microOpSbcImmD3: D3 (T5, M3) — execute SBC A,nn + flags.
func (er *OpsALU) microOpSbcImmD3(cpu *Z80) {
	er.aluSbc(cpu, cpu.opVal)
	cpu.next = er.microOpSbcImmD4
}

// microOpSbcImmD4: D4 (T6) — internal settle.
func (er *OpsALU) microOpSbcImmD4(cpu *Z80) { cpu.next = er.microOpSbcImmD5 }

// microOpSbcImmD5: D5 — return to dispatcher.
func (er *OpsALU) microOpSbcImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpSbcHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) microOpSbcHLD1(cpu *Z80) {
	cpu.next = er.microOpSbcHLD2
}

// microOpSbcHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) microOpSbcHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.microOpSbcHLD3
}

// microOpSbcHLD3: D3 (T7, end of M5) — execute SBC (HL) + flags.
func (er *OpsALU) microOpSbcHLD3(cpu *Z80) {
	er.aluSbc(cpu, cpu.opVal)
	cpu.next = er.microOpSbcHLD4
}

// microOpSbcHLD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpSbcHLD4(cpu *Z80) { cpu.next = er.microOpSbcHLD5 }

// microOpSbcHLD5: D5 — return to dispatcher.
func (er *OpsALU) microOpSbcHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpSbcHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) microOpSbcHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpSbcHLIdxD2
}

// microOpSbcHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) microOpSbcHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.microOpSbcHLIdxD3
}

// microOpSbcHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) microOpSbcHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.microOpSbcHLIdxD4
}

// microOpSbcHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpSbcHLIdxD4(cpu *Z80) { cpu.next = er.microOpSbcHLIdxD5 }

// microOpSbcHLIdxD5: D5 (T9) — execute SBC (IX+d)/(IY+d) + flags.
func (er *OpsALU) microOpSbcHLIdxD5(cpu *Z80) {
	er.aluSbc(cpu, cpu.opVal)
	cpu.next = er.microOpSbcHLIdxD6
}

// microOpSbcHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) microOpSbcHLIdxD6(cpu *Z80) { cpu.next = er.microOpSbcHLIdxD7 }

// microOpSbcHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) microOpSbcHLIdxD7(cpu *Z80) { cpu.next = er.microOpSbcHLIdxD8 }

// microOpSbcHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) microOpSbcHLIdxD8(cpu *Z80) { cpu.next = er.microOpSbcHLIdxD9 }

// microOpSbcHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) microOpSbcHLIdxD9(cpu *Z80) { cpu.next = er.microOpSbcHLIdxD10 }

// microOpSbcHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) microOpSbcHLIdxD10(cpu *Z80) { cpu.next = er.microOpSbcHLIdxD11 }

// microOpSbcHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) microOpSbcHLIdxD11(cpu *Z80) { cpu.next = er.microOpSbcHLIdxD12 }

// microOpSbcHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) microOpSbcHLIdxD12(cpu *Z80) { cpu.next = er.microOpSbcHLIdxD13 }

// microOpSbcHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) microOpSbcHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// ===========================================================================
// AND A,r — private micro-chain (independent lifecycle)
// ===========================================================================

// OpAndA implements AND A,r (AND operand with accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// AND's private numbered chain.
func (er *OpsALU) OpAndA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: AND A,nn
		cpu.next = er.microOpAndImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.microOpAndHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.microOpAndHLD1 // 7T total
		}
	default: // register form: AND A,r
		cpu.next = er.microOpAndRegD1 // 4T total
	}
}

// microOpAndRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) microOpAndRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.microOpAndRegD2
}

// microOpAndRegD2: D2 (T4, end of M1) — execute AND A,r + flags, return.
func (er *OpsALU) microOpAndRegD2(cpu *Z80) {
	er.aluAnd(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// microOpAndImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) microOpAndImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpAndImmD2
}

// microOpAndImmD2: D2 (T5) — internal settle.
func (er *OpsALU) microOpAndImmD2(cpu *Z80) { cpu.next = er.microOpAndImmD3 }

// microOpAndImmD3: D3 (T5, M3) — execute AND A,nn + flags.
func (er *OpsALU) microOpAndImmD3(cpu *Z80) {
	er.aluAnd(cpu, cpu.opVal)
	cpu.next = er.microOpAndImmD4
}

// microOpAndImmD4: D4 (T6) — internal settle.
func (er *OpsALU) microOpAndImmD4(cpu *Z80) { cpu.next = er.microOpAndImmD5 }

// microOpAndImmD5: D5 — return to dispatcher.
func (er *OpsALU) microOpAndImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpAndHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) microOpAndHLD1(cpu *Z80) {
	cpu.next = er.microOpAndHLD2
}

// microOpAndHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) microOpAndHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.microOpAndHLD3
}

// microOpAndHLD3: D3 (T7, end of M5) — execute AND (HL) + flags.
func (er *OpsALU) microOpAndHLD3(cpu *Z80) {
	er.aluAnd(cpu, cpu.opVal)
	cpu.next = er.microOpAndHLD4
}

// microOpAndHLD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpAndHLD4(cpu *Z80) { cpu.next = er.microOpAndHLD5 }

// microOpAndHLD5: D5 — return to dispatcher.
func (er *OpsALU) microOpAndHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpAndHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) microOpAndHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpAndHLIdxD2
}

// microOpAndHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) microOpAndHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.microOpAndHLIdxD3
}

// microOpAndHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) microOpAndHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.microOpAndHLIdxD4
}

// microOpAndHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpAndHLIdxD4(cpu *Z80) { cpu.next = er.microOpAndHLIdxD5 }

// microOpAndHLIdxD5: D5 (T9) — execute AND (IX+d)/(IY+d) + flags.
func (er *OpsALU) microOpAndHLIdxD5(cpu *Z80) {
	er.aluAnd(cpu, cpu.opVal)
	cpu.next = er.microOpAndHLIdxD6
}

// microOpAndHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) microOpAndHLIdxD6(cpu *Z80) { cpu.next = er.microOpAndHLIdxD7 }

// microOpAndHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) microOpAndHLIdxD7(cpu *Z80) { cpu.next = er.microOpAndHLIdxD8 }

// microOpAndHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) microOpAndHLIdxD8(cpu *Z80) { cpu.next = er.microOpAndHLIdxD9 }

// microOpAndHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) microOpAndHLIdxD9(cpu *Z80) { cpu.next = er.microOpAndHLIdxD10 }

// microOpAndHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) microOpAndHLIdxD10(cpu *Z80) { cpu.next = er.microOpAndHLIdxD11 }

// microOpAndHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) microOpAndHLIdxD11(cpu *Z80) { cpu.next = er.microOpAndHLIdxD12 }

// microOpAndHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) microOpAndHLIdxD12(cpu *Z80) { cpu.next = er.microOpAndHLIdxD13 }

// microOpAndHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) microOpAndHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// OpXorA implements XOR A,r (XOR operand with accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// XOR's private numbered chain.
func (er *OpsALU) OpXorA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: XOR A,nn
		cpu.next = er.microOpXorImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.microOpXorHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.microOpXorHLD1 // 7T total
		}
	default: // register form: XOR A,r
		cpu.next = er.microOpXorRegD1 // 4T total
	}
}

// microOpXorRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) microOpXorRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.microOpXorRegD2
}

// microOpXorRegD2: D2 (T4, end of M1) — execute XOR A,r + flags, return.
func (er *OpsALU) microOpXorRegD2(cpu *Z80) {
	er.aluXor(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// microOpXorImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) microOpXorImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpXorImmD2
}

// microOpXorImmD2: D2 (T5) — internal settle.
func (er *OpsALU) microOpXorImmD2(cpu *Z80) { cpu.next = er.microOpXorImmD3 }

// microOpXorImmD3: D3 (T5, M3) — execute XOR A,nn + flags.
func (er *OpsALU) microOpXorImmD3(cpu *Z80) {
	er.aluXor(cpu, cpu.opVal)
	cpu.next = er.microOpXorImmD4
}

// microOpXorImmD4: D4 (T6) — internal settle.
func (er *OpsALU) microOpXorImmD4(cpu *Z80) { cpu.next = er.microOpXorImmD5 }

// microOpXorImmD5: D5 — return to dispatcher.
func (er *OpsALU) microOpXorImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpXorHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) microOpXorHLD1(cpu *Z80) {
	cpu.next = er.microOpXorHLD2
}

// microOpXorHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) microOpXorHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.microOpXorHLD3
}

// microOpXorHLD3: D3 (T7, end of M5) — execute XOR (HL) + flags.
func (er *OpsALU) microOpXorHLD3(cpu *Z80) {
	er.aluXor(cpu, cpu.opVal)
	cpu.next = er.microOpXorHLD4
}

// microOpXorHLD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpXorHLD4(cpu *Z80) { cpu.next = er.microOpXorHLD5 }

// microOpXorHLD5: D5 — return to dispatcher.
func (er *OpsALU) microOpXorHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpXorHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) microOpXorHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpXorHLIdxD2
}

// microOpXorHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) microOpXorHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.microOpXorHLIdxD3
}

// microOpXorHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) microOpXorHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.microOpXorHLIdxD4
}

// microOpXorHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpXorHLIdxD4(cpu *Z80) { cpu.next = er.microOpXorHLIdxD5 }

// microOpXorHLIdxD5: D5 (T9) — execute XOR (IX+d)/(IY+d) + flags.
func (er *OpsALU) microOpXorHLIdxD5(cpu *Z80) {
	er.aluXor(cpu, cpu.opVal)
	cpu.next = er.microOpXorHLIdxD6
}

// microOpXorHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) microOpXorHLIdxD6(cpu *Z80) { cpu.next = er.microOpXorHLIdxD7 }

// microOpXorHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) microOpXorHLIdxD7(cpu *Z80) { cpu.next = er.microOpXorHLIdxD8 }

// microOpXorHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) microOpXorHLIdxD8(cpu *Z80) { cpu.next = er.microOpXorHLIdxD9 }

// microOpXorHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) microOpXorHLIdxD9(cpu *Z80) { cpu.next = er.microOpXorHLIdxD10 }

// microOpXorHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) microOpXorHLIdxD10(cpu *Z80) { cpu.next = er.microOpXorHLIdxD11 }

// microOpXorHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) microOpXorHLIdxD11(cpu *Z80) { cpu.next = er.microOpXorHLIdxD12 }

// microOpXorHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) microOpXorHLIdxD12(cpu *Z80) { cpu.next = er.microOpXorHLIdxD13 }

// microOpXorHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) microOpXorHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// OpOrA implements OR A,r (OR operand with accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// OR's private numbered chain.
func (er *OpsALU) OpOrA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case op&0xC0 == 0xC0: // immediate form: OR A,nn
		cpu.next = er.microOpOrImmD1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.microOpOrHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.microOpOrHLD1 // 7T total
		}
	default: // register form: OR A,r
		cpu.next = er.microOpOrRegD1 // 4T total
	}
}

// microOpOrRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) microOpOrRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.microOpOrRegD2
}

// microOpOrRegD2: D2 (T4, end of M1) — execute OR A,r + flags, return.
func (er *OpsALU) microOpOrRegD2(cpu *Z80) {
	er.aluOr(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// microOpOrImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) microOpOrImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpOrImmD2
}

// microOpOrImmD2: D2 (T5) — internal settle.
func (er *OpsALU) microOpOrImmD2(cpu *Z80) { cpu.next = er.microOpOrImmD3 }

// microOpOrImmD3: D3 (T5, M3) — execute OR A,nn + flags.
func (er *OpsALU) microOpOrImmD3(cpu *Z80) {
	er.aluOr(cpu, cpu.opVal)
	cpu.next = er.microOpOrImmD4
}

// microOpOrImmD4: D4 (T6) — internal settle.
func (er *OpsALU) microOpOrImmD4(cpu *Z80) { cpu.next = er.microOpOrImmD5 }

// microOpOrImmD5: D5 — return to dispatcher.
func (er *OpsALU) microOpOrImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpOrHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) microOpOrHLD1(cpu *Z80) {
	cpu.next = er.microOpOrHLD2
}

// microOpOrHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) microOpOrHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.microOpOrHLD3
}

// microOpOrHLD3: D3 (T7, end of M5) — execute OR (HL) + flags.
func (er *OpsALU) microOpOrHLD3(cpu *Z80) {
	er.aluOr(cpu, cpu.opVal)
	cpu.next = er.microOpOrHLD4
}

// microOpOrHLD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpOrHLD4(cpu *Z80) { cpu.next = er.microOpOrHLD5 }

// microOpOrHLD5: D5 — return to dispatcher.
func (er *OpsALU) microOpOrHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpOrHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) microOpOrHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpOrHLIdxD2
}

// microOpOrHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) microOpOrHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.microOpOrHLIdxD3
}

// microOpOrHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) microOpOrHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.microOpOrHLIdxD4
}

// microOpOrHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpOrHLIdxD4(cpu *Z80) { cpu.next = er.microOpOrHLIdxD5 }

// microOpOrHLIdxD5: D5 (T9) — execute OR (IX+d)/(IY+d) + flags.
func (er *OpsALU) microOpOrHLIdxD5(cpu *Z80) {
	er.aluOr(cpu, cpu.opVal)
	cpu.next = er.microOpOrHLIdxD6
}

// microOpOrHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) microOpOrHLIdxD6(cpu *Z80) { cpu.next = er.microOpOrHLIdxD7 }

// microOpOrHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) microOpOrHLIdxD7(cpu *Z80) { cpu.next = er.microOpOrHLIdxD8 }

// microOpOrHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) microOpOrHLIdxD8(cpu *Z80) { cpu.next = er.microOpOrHLIdxD9 }

// microOpOrHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) microOpOrHLIdxD9(cpu *Z80) { cpu.next = er.microOpOrHLIdxD10 }

// microOpOrHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) microOpOrHLIdxD10(cpu *Z80) { cpu.next = er.microOpOrHLIdxD11 }

// microOpOrHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) microOpOrHLIdxD11(cpu *Z80) { cpu.next = er.microOpOrHLIdxD12 }

// microOpOrHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) microOpOrHLIdxD12(cpu *Z80) { cpu.next = er.microOpOrHLIdxD13 }

// microOpOrHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) microOpOrHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// OpCpA implements CP r (compare operand with accumulator).
// Public entry point: decode stage only — selects the datapath and starts
// CP's private numbered chain.
func (er *OpsALU) OpCpA(cpu *Z80) {
	op := cpu.GetOpReg()
	switch {
	case (op & 0xC0) == 0xC0: // immediate form: CP nn
		cpu.next = er.microOpCpImmD1
	case (op & 0x07) == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.microOpCpHLIdxD1 // prefixed: 19T total
		} else {
			cpu.next = er.microOpCpHLD1 // 7T total
		}
	default: // register form: CP r
		cpu.next = er.microOpCpRegD1 // 4T total
	}
}

// microOpCpRegD1: D1 (T3, M1) — latch the source register into opVal.
func (er *OpsALU) microOpCpRegD1(cpu *Z80) {
	cpu.opVal = cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	cpu.next = er.microOpCpRegD2
}

// microOpCpRegD2: D2 (T4, end of M1) — execute CP r + flags, return.
func (er *OpsALU) microOpCpRegD2(cpu *Z80) {
	er.aluCp(cpu, cpu.opVal)
	er.cu.ReturnToDispatcher(cpu)
}

// microOpCpImmD1: D1 (T4, M2) — fetch the immediate operand into opVal.
func (er *OpsALU) microOpCpImmD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpCpImmD2
}

// microOpCpImmD2: D2 (T5) — internal settle.
func (er *OpsALU) microOpCpImmD2(cpu *Z80) { cpu.next = er.microOpCpImmD3 }

// microOpCpImmD3: D3 (T5, M3) — execute CP A,nn + flags.
func (er *OpsALU) microOpCpImmD3(cpu *Z80) {
	er.aluCp(cpu, cpu.opVal)
	cpu.next = er.microOpCpImmD4
}

// microOpCpImmD4: D4 (T6) — internal settle.
func (er *OpsALU) microOpCpImmD4(cpu *Z80) { cpu.next = er.microOpCpImmD5 }

// microOpCpImmD5: D5 — return to dispatcher.
func (er *OpsALU) microOpCpImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpCpHLD1: D1 (T5, M3) — settle the (HL) address phase.
func (er *OpsALU) microOpCpHLD1(cpu *Z80) {
	cpu.next = er.microOpCpHLD2
}

// microOpCpHLD2: D2 (T6, M4) — read memory at (HL) into opVal.
func (er *OpsALU) microOpCpHLD2(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.hl)
	cpu.next = er.microOpCpHLD3
}

// microOpCpHLD3: D3 (T7, end of M5) — execute CP (HL) + flags.
func (er *OpsALU) microOpCpHLD3(cpu *Z80) {
	er.aluCp(cpu, cpu.opVal)
	cpu.next = er.microOpCpHLD4
}

// microOpCpHLD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpCpHLD4(cpu *Z80) { cpu.next = er.microOpCpHLD5 }

// microOpCpHLD5: D5 — return to dispatcher.
func (er *OpsALU) microOpCpHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// microOpCpHLIdxD1: D1 (T5, M3) — fetch the displacement byte.
func (er *OpsALU) microOpCpHLIdxD1(cpu *Z80) {
	cpu.opVal = cpu.FetchByte()
	cpu.next = er.microOpCpHLIdxD2
}

// microOpCpHLIdxD2: D2 (T6, M4) — form the (IX+d)/(IY+d) effective address.
func (er *OpsALU) microOpCpHLIdxD2(cpu *Z80) {
	cpu.effAddr = cpu.IndexReg() + uint16(int8(cpu.opVal))
	cpu.wz = cpu.effAddr
	cpu.next = er.microOpCpHLIdxD3
}

// microOpCpHLIdxD3: D3 (T7) — read memory at the effective address.
func (er *OpsALU) microOpCpHLIdxD3(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.microOpCpHLIdxD4
}

// microOpCpHLIdxD4: D4 (T8) — internal settle.
func (er *OpsALU) microOpCpHLIdxD4(cpu *Z80) { cpu.next = er.microOpCpHLIdxD5 }

// microOpCpHLIdxD5: D5 (T9) — execute CP (IX+d)/(IY+d) + flags.
func (er *OpsALU) microOpCpHLIdxD5(cpu *Z80) {
	er.aluCp(cpu, cpu.opVal)
	cpu.next = er.microOpCpHLIdxD6
}

// microOpCpHLIdxD6: D6 (T10) — internal settle.
func (er *OpsALU) microOpCpHLIdxD6(cpu *Z80) { cpu.next = er.microOpCpHLIdxD7 }

// microOpCpHLIdxD7: D7 (T11) — internal settle.
func (er *OpsALU) microOpCpHLIdxD7(cpu *Z80) { cpu.next = er.microOpCpHLIdxD8 }

// microOpCpHLIdxD8: D8 (T12) — internal settle.
func (er *OpsALU) microOpCpHLIdxD8(cpu *Z80) { cpu.next = er.microOpCpHLIdxD9 }

// microOpCpHLIdxD9: D9 (T13) — internal settle.
func (er *OpsALU) microOpCpHLIdxD9(cpu *Z80) { cpu.next = er.microOpCpHLIdxD10 }

// microOpCpHLIdxD10: D10 (T14) — internal settle.
func (er *OpsALU) microOpCpHLIdxD10(cpu *Z80) { cpu.next = er.microOpCpHLIdxD11 }

// microOpCpHLIdxD11: D11 (T15) — internal settle.
func (er *OpsALU) microOpCpHLIdxD11(cpu *Z80) { cpu.next = er.microOpCpHLIdxD12 }

// microOpCpHLIdxD12: D12 (T16) — internal settle.
func (er *OpsALU) microOpCpHLIdxD12(cpu *Z80) { cpu.next = er.microOpCpHLIdxD13 }

// microOpCpHLIdxD13: D13 — return to dispatcher.
func (er *OpsALU) microOpCpHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }
