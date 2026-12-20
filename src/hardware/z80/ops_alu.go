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

// instOpAddRegD1: T2 — read the source register, execute ADD A,r (4T total).
func (er *OpsALU) instOpAddRegD1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluAdd(cpu, src)
	cpu.next = er.instOpAddRegD2
}

// instOpAddRegD2: T3 — internal settle, end of the ADD reg-reg chain.
func (er *OpsALU) instOpAddRegD2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAddImmD1: T2 — fetch the immediate operand and execute ADD A,nn (7T total).
func (er *OpsALU) instOpAddImmD1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluAdd(cpu, src)
	cpu.next = er.instOpAddImmD2
}

// instOpAddImmD2: T3 — internal settle.
func (er *OpsALU) instOpAddImmD2(cpu *Z80) { cpu.next = er.instOpAddImmD3 }

// instOpAddImmD3: T4 — internal settle.
func (er *OpsALU) instOpAddImmD3(cpu *Z80) { cpu.next = er.instOpAddImmD4 }

// instOpAddImmD4: T5 — internal settle.
func (er *OpsALU) instOpAddImmD4(cpu *Z80) { cpu.next = er.instOpAddImmD5 }

// instOpAddImmD5: T6 — internal settle, end of the ADD immediate chain.
func (er *OpsALU) instOpAddImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAddHLD1: T2 — read memory at (HL) and execute ADD A,(HL) (7T total).
func (er *OpsALU) instOpAddHLD1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluAdd(cpu, src)
	cpu.next = er.instOpAddHLD2
}

// instOpAddHLD2: T3 — internal settle.
func (er *OpsALU) instOpAddHLD2(cpu *Z80) { cpu.next = er.instOpAddHLD3 }

// instOpAddHLD3: T4 — internal settle.
func (er *OpsALU) instOpAddHLD3(cpu *Z80) { cpu.next = er.instOpAddHLD4 }

// instOpAddHLD4: T5 — internal settle.
func (er *OpsALU) instOpAddHLD4(cpu *Z80) { cpu.next = er.instOpAddHLD5 }

// instOpAddHLD5: T6 — internal settle, end of the ADD (HL) chain.
func (er *OpsALU) instOpAddHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAddHLIdxD1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute ADD A,(IX+d) (19T total).
func (er *OpsALU) instOpAddHLIdxD1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluAdd(cpu, src)
	cpu.next = er.instOpAddHLIdxD2
}

// instOpAddHLIdxD2: T3 — internal settle.
func (er *OpsALU) instOpAddHLIdxD2(cpu *Z80) { cpu.next = er.instOpAddHLIdxD3 }

// instOpAddHLIdxD3: T4 — internal settle.
func (er *OpsALU) instOpAddHLIdxD3(cpu *Z80) { cpu.next = er.instOpAddHLIdxD4 }

// instOpAddHLIdxD4: T5 — internal settle.
func (er *OpsALU) instOpAddHLIdxD4(cpu *Z80) { cpu.next = er.instOpAddHLIdxD5 }

// instOpAddHLIdxD5: T6 — internal settle.
func (er *OpsALU) instOpAddHLIdxD5(cpu *Z80) { cpu.next = er.instOpAddHLIdxD6 }

// instOpAddHLIdxD6: T7 — internal settle.
func (er *OpsALU) instOpAddHLIdxD6(cpu *Z80) { cpu.next = er.instOpAddHLIdxD7 }

// instOpAddHLIdxD7: T8 — internal settle.
func (er *OpsALU) instOpAddHLIdxD7(cpu *Z80) { cpu.next = er.instOpAddHLIdxD8 }

// instOpAddHLIdxD8: T9 — internal settle.
func (er *OpsALU) instOpAddHLIdxD8(cpu *Z80) { cpu.next = er.instOpAddHLIdxD9 }

// instOpAddHLIdxD9: T10 — internal settle.
func (er *OpsALU) instOpAddHLIdxD9(cpu *Z80) { cpu.next = er.instOpAddHLIdxD10 }

// instOpAddHLIdxD10: T11 — internal settle.
func (er *OpsALU) instOpAddHLIdxD10(cpu *Z80) { cpu.next = er.instOpAddHLIdxD11 }

// instOpAddHLIdxD11: T12 — internal settle.
func (er *OpsALU) instOpAddHLIdxD11(cpu *Z80) { cpu.next = er.instOpAddHLIdxD12 }

// instOpAddHLIdxD12: T13 — internal settle.
func (er *OpsALU) instOpAddHLIdxD12(cpu *Z80) { cpu.next = er.instOpAddHLIdxD13 }

// instOpAddHLIdxD13: T14 — internal settle, end of the ADD indexed chain.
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

// instOpAdcRegD1: T2 — read the source register, execute ADC A,r (4T total).
func (er *OpsALU) instOpAdcRegD1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluAdc(cpu, src)
	cpu.next = er.instOpAdcRegD2
}

// instOpAdcRegD2: T3 — internal settle, end of the ADC reg-reg chain.
func (er *OpsALU) instOpAdcRegD2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAdcImmD1: T2 — fetch the immediate operand and execute ADC A,nn (7T total).
func (er *OpsALU) instOpAdcImmD1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluAdc(cpu, src)
	cpu.next = er.instOpAdcImmD2
}

// instOpAdcImmD2: T3 — internal settle.
func (er *OpsALU) instOpAdcImmD2(cpu *Z80) { cpu.next = er.instOpAdcImmD3 }

// instOpAdcImmD3: T4 — internal settle.
func (er *OpsALU) instOpAdcImmD3(cpu *Z80) { cpu.next = er.instOpAdcImmD4 }

// instOpAdcImmD4: T5 — internal settle.
func (er *OpsALU) instOpAdcImmD4(cpu *Z80) { cpu.next = er.instOpAdcImmD5 }

// instOpAdcImmD5: T6 — internal settle, end of the ADC immediate chain.
func (er *OpsALU) instOpAdcImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAdcHLD1: T2 — read memory at (HL) and execute ADC A,(HL) (7T total).
func (er *OpsALU) instOpAdcHLD1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluAdc(cpu, src)
	cpu.next = er.instOpAdcHLD2
}

// instOpAdcHLD2: T3 — internal settle.
func (er *OpsALU) instOpAdcHLD2(cpu *Z80) { cpu.next = er.instOpAdcHLD3 }

// instOpAdcHLD3: T4 — internal settle.
func (er *OpsALU) instOpAdcHLD3(cpu *Z80) { cpu.next = er.instOpAdcHLD4 }

// instOpAdcHLD4: T5 — internal settle.
func (er *OpsALU) instOpAdcHLD4(cpu *Z80) { cpu.next = er.instOpAdcHLD5 }

// instOpAdcHLD5: T6 — internal settle, end of the ADC (HL) chain.
func (er *OpsALU) instOpAdcHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAdcHLIdxD1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute ADC A,(IX+d) (19T total).
func (er *OpsALU) instOpAdcHLIdxD1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluAdc(cpu, src)
	cpu.next = er.instOpAdcHLIdxD2
}

// instOpAdcHLIdxD2: T3 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD2(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD3 }

// instOpAdcHLIdxD3: T4 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD3(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD4 }

// instOpAdcHLIdxD4: T5 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD4(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD5 }

// instOpAdcHLIdxD5: T6 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD5(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD6 }

// instOpAdcHLIdxD6: T7 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD6(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD7 }

// instOpAdcHLIdxD7: T8 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD7(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD8 }

// instOpAdcHLIdxD8: T9 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD8(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD9 }

// instOpAdcHLIdxD9: T10 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD9(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD10 }

// instOpAdcHLIdxD10: T11 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD10(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD11 }

// instOpAdcHLIdxD11: T12 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD11(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD12 }

// instOpAdcHLIdxD12: T13 — internal settle.
func (er *OpsALU) instOpAdcHLIdxD12(cpu *Z80) { cpu.next = er.instOpAdcHLIdxD13 }

// instOpAdcHLIdxD13: T14 — internal settle, end of the ADC indexed chain.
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

// instOpSubRegD1: T2 — read the source register, execute SUB A,r (4T total).
func (er *OpsALU) instOpSubRegD1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluSub(cpu, src)
	cpu.next = er.instOpSubRegD2
}

// instOpSubRegD2: T3 — internal settle, end of the SUB reg-reg chain.
func (er *OpsALU) instOpSubRegD2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSubImmD1: T2 — fetch the immediate operand and execute SUB A,nn (7T total).
func (er *OpsALU) instOpSubImmD1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluSub(cpu, src)
	cpu.next = er.instOpSubImmD2
}

// instOpSubImmD2: T3 — internal settle.
func (er *OpsALU) instOpSubImmD2(cpu *Z80) { cpu.next = er.instOpSubImmD3 }

// instOpSubImmD3: T4 — internal settle.
func (er *OpsALU) instOpSubImmD3(cpu *Z80) { cpu.next = er.instOpSubImmD4 }

// instOpSubImmD4: T5 — internal settle.
func (er *OpsALU) instOpSubImmD4(cpu *Z80) { cpu.next = er.instOpSubImmD5 }

// instOpSubImmD5: T6 — internal settle, end of the SUB immediate chain.
func (er *OpsALU) instOpSubImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSubHLD1: T2 — read memory at (HL) and execute SUB A,(HL) (7T total).
func (er *OpsALU) instOpSubHLD1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluSub(cpu, src)
	cpu.next = er.instOpSubHLD2
}

// instOpSubHLD2: T3 — internal settle.
func (er *OpsALU) instOpSubHLD2(cpu *Z80) { cpu.next = er.instOpSubHLD3 }

// instOpSubHLD3: T4 — internal settle.
func (er *OpsALU) instOpSubHLD3(cpu *Z80) { cpu.next = er.instOpSubHLD4 }

// instOpSubHLD4: T5 — internal settle.
func (er *OpsALU) instOpSubHLD4(cpu *Z80) { cpu.next = er.instOpSubHLD5 }

// instOpSubHLD5: T6 — internal settle, end of the SUB (HL) chain.
func (er *OpsALU) instOpSubHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSubHLIdxD1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute SUB A,(IX+d) (19T total).
func (er *OpsALU) instOpSubHLIdxD1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluSub(cpu, src)
	cpu.next = er.instOpSubHLIdxD2
}

// instOpSubHLIdxD2: T3 — internal settle.
func (er *OpsALU) instOpSubHLIdxD2(cpu *Z80) { cpu.next = er.instOpSubHLIdxD3 }

// instOpSubHLIdxD3: T4 — internal settle.
func (er *OpsALU) instOpSubHLIdxD3(cpu *Z80) { cpu.next = er.instOpSubHLIdxD4 }

// instOpSubHLIdxD4: T5 — internal settle.
func (er *OpsALU) instOpSubHLIdxD4(cpu *Z80) { cpu.next = er.instOpSubHLIdxD5 }

// instOpSubHLIdxD5: T6 — internal settle.
func (er *OpsALU) instOpSubHLIdxD5(cpu *Z80) { cpu.next = er.instOpSubHLIdxD6 }

// instOpSubHLIdxD6: T7 — internal settle.
func (er *OpsALU) instOpSubHLIdxD6(cpu *Z80) { cpu.next = er.instOpSubHLIdxD7 }

// instOpSubHLIdxD7: T8 — internal settle.
func (er *OpsALU) instOpSubHLIdxD7(cpu *Z80) { cpu.next = er.instOpSubHLIdxD8 }

// instOpSubHLIdxD8: T9 — internal settle.
func (er *OpsALU) instOpSubHLIdxD8(cpu *Z80) { cpu.next = er.instOpSubHLIdxD9 }

// instOpSubHLIdxD9: T10 — internal settle.
func (er *OpsALU) instOpSubHLIdxD9(cpu *Z80) { cpu.next = er.instOpSubHLIdxD10 }

// instOpSubHLIdxD10: T11 — internal settle.
func (er *OpsALU) instOpSubHLIdxD10(cpu *Z80) { cpu.next = er.instOpSubHLIdxD11 }

// instOpSubHLIdxD11: T12 — internal settle.
func (er *OpsALU) instOpSubHLIdxD11(cpu *Z80) { cpu.next = er.instOpSubHLIdxD12 }

// instOpSubHLIdxD12: T13 — internal settle.
func (er *OpsALU) instOpSubHLIdxD12(cpu *Z80) { cpu.next = er.instOpSubHLIdxD13 }

// instOpSubHLIdxD13: T14 — internal settle, end of the SUB indexed chain.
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

// instOpSbcRegD1: T2 — read the source register, execute SBC A,r (4T total).
func (er *OpsALU) instOpSbcRegD1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluSbc(cpu, src)
	cpu.next = er.instOpSbcRegD2
}

// instOpSbcRegD2: T3 — internal settle, end of the SBC reg-reg chain.
func (er *OpsALU) instOpSbcRegD2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSbcImmD1: T2 — fetch the immediate operand and execute SBC A,nn (7T total).
func (er *OpsALU) instOpSbcImmD1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluSbc(cpu, src)
	cpu.next = er.instOpSbcImmD2
}

// instOpSbcImmD2: T3 — internal settle.
func (er *OpsALU) instOpSbcImmD2(cpu *Z80) { cpu.next = er.instOpSbcImmD3 }

// instOpSbcImmD3: T4 — internal settle.
func (er *OpsALU) instOpSbcImmD3(cpu *Z80) { cpu.next = er.instOpSbcImmD4 }

// instOpSbcImmD4: T5 — internal settle.
func (er *OpsALU) instOpSbcImmD4(cpu *Z80) { cpu.next = er.instOpSbcImmD5 }

// instOpSbcImmD5: T6 — internal settle, end of the SBC immediate chain.
func (er *OpsALU) instOpSbcImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSbcHLD1: T2 — read memory at (HL) and execute SBC A,(HL) (7T total).
func (er *OpsALU) instOpSbcHLD1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluSbc(cpu, src)
	cpu.next = er.instOpSbcHLD2
}

// instOpSbcHLD2: T3 — internal settle.
func (er *OpsALU) instOpSbcHLD2(cpu *Z80) { cpu.next = er.instOpSbcHLD3 }

// instOpSbcHLD3: T4 — internal settle.
func (er *OpsALU) instOpSbcHLD3(cpu *Z80) { cpu.next = er.instOpSbcHLD4 }

// instOpSbcHLD4: T5 — internal settle.
func (er *OpsALU) instOpSbcHLD4(cpu *Z80) { cpu.next = er.instOpSbcHLD5 }

// instOpSbcHLD5: T6 — internal settle, end of the SBC (HL) chain.
func (er *OpsALU) instOpSbcHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSbcHLIdxD1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute SBC A,(IX+d) (19T total).
func (er *OpsALU) instOpSbcHLIdxD1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluSbc(cpu, src)
	cpu.next = er.instOpSbcHLIdxD2
}

// instOpSbcHLIdxD2: T3 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD2(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD3 }

// instOpSbcHLIdxD3: T4 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD3(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD4 }

// instOpSbcHLIdxD4: T5 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD4(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD5 }

// instOpSbcHLIdxD5: T6 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD5(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD6 }

// instOpSbcHLIdxD6: T7 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD6(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD7 }

// instOpSbcHLIdxD7: T8 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD7(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD8 }

// instOpSbcHLIdxD8: T9 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD8(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD9 }

// instOpSbcHLIdxD9: T10 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD9(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD10 }

// instOpSbcHLIdxD10: T11 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD10(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD11 }

// instOpSbcHLIdxD11: T12 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD11(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD12 }

// instOpSbcHLIdxD12: T13 — internal settle.
func (er *OpsALU) instOpSbcHLIdxD12(cpu *Z80) { cpu.next = er.instOpSbcHLIdxD13 }

// instOpSbcHLIdxD13: T14 — internal settle, end of the SBC indexed chain.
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

// instOpAndRegD1: T2 — read the source register, execute AND A,r (4T total).
func (er *OpsALU) instOpAndRegD1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluAnd(cpu, src)
	cpu.next = er.instOpAndRegD2
}

// instOpAndRegD2: T3 — internal settle, end of the AND reg-reg chain.
func (er *OpsALU) instOpAndRegD2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAndImmD1: T2 — fetch the immediate operand and execute AND A,nn (7T total).
func (er *OpsALU) instOpAndImmD1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluAnd(cpu, src)
	cpu.next = er.instOpAndImmD2
}

// instOpAndImmD2: T3 — internal settle.
func (er *OpsALU) instOpAndImmD2(cpu *Z80) { cpu.next = er.instOpAndImmD3 }

// instOpAndImmD3: T4 — internal settle.
func (er *OpsALU) instOpAndImmD3(cpu *Z80) { cpu.next = er.instOpAndImmD4 }

// instOpAndImmD4: T5 — internal settle.
func (er *OpsALU) instOpAndImmD4(cpu *Z80) { cpu.next = er.instOpAndImmD5 }

// instOpAndImmD5: T6 — internal settle, end of the AND immediate chain.
func (er *OpsALU) instOpAndImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAndHLD1: T2 — read memory at (HL) and execute AND A,(HL) (7T total).
func (er *OpsALU) instOpAndHLD1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluAnd(cpu, src)
	cpu.next = er.instOpAndHLD2
}

// instOpAndHLD2: T3 — internal settle.
func (er *OpsALU) instOpAndHLD2(cpu *Z80) { cpu.next = er.instOpAndHLD3 }

// instOpAndHLD3: T4 — internal settle.
func (er *OpsALU) instOpAndHLD3(cpu *Z80) { cpu.next = er.instOpAndHLD4 }

// instOpAndHLD4: T5 — internal settle.
func (er *OpsALU) instOpAndHLD4(cpu *Z80) { cpu.next = er.instOpAndHLD5 }

// instOpAndHLD5: T6 — internal settle, end of the AND (HL) chain.
func (er *OpsALU) instOpAndHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAndHLIdxD1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute AND A,(IX+d) (19T total).
func (er *OpsALU) instOpAndHLIdxD1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluAnd(cpu, src)
	cpu.next = er.instOpAndHLIdxD2
}

// instOpAndHLIdxD2: T3 — internal settle.
func (er *OpsALU) instOpAndHLIdxD2(cpu *Z80) { cpu.next = er.instOpAndHLIdxD3 }

// instOpAndHLIdxD3: T4 — internal settle.
func (er *OpsALU) instOpAndHLIdxD3(cpu *Z80) { cpu.next = er.instOpAndHLIdxD4 }

// instOpAndHLIdxD4: T5 — internal settle.
func (er *OpsALU) instOpAndHLIdxD4(cpu *Z80) { cpu.next = er.instOpAndHLIdxD5 }

// instOpAndHLIdxD5: T6 — internal settle.
func (er *OpsALU) instOpAndHLIdxD5(cpu *Z80) { cpu.next = er.instOpAndHLIdxD6 }

// instOpAndHLIdxD6: T7 — internal settle.
func (er *OpsALU) instOpAndHLIdxD6(cpu *Z80) { cpu.next = er.instOpAndHLIdxD7 }

// instOpAndHLIdxD7: T8 — internal settle.
func (er *OpsALU) instOpAndHLIdxD7(cpu *Z80) { cpu.next = er.instOpAndHLIdxD8 }

// instOpAndHLIdxD8: T9 — internal settle.
func (er *OpsALU) instOpAndHLIdxD8(cpu *Z80) { cpu.next = er.instOpAndHLIdxD9 }

// instOpAndHLIdxD9: T10 — internal settle.
func (er *OpsALU) instOpAndHLIdxD9(cpu *Z80) { cpu.next = er.instOpAndHLIdxD10 }

// instOpAndHLIdxD10: T11 — internal settle.
func (er *OpsALU) instOpAndHLIdxD10(cpu *Z80) { cpu.next = er.instOpAndHLIdxD11 }

// instOpAndHLIdxD11: T12 — internal settle.
func (er *OpsALU) instOpAndHLIdxD11(cpu *Z80) { cpu.next = er.instOpAndHLIdxD12 }

// instOpAndHLIdxD12: T13 — internal settle.
func (er *OpsALU) instOpAndHLIdxD12(cpu *Z80) { cpu.next = er.instOpAndHLIdxD13 }

// instOpAndHLIdxD13: T14 — internal settle, end of the AND indexed chain.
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

// instOpXorRegD1: T2 — read the source register, execute XOR A,r (4T total).
func (er *OpsALU) instOpXorRegD1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluXor(cpu, src)
	cpu.next = er.instOpXorRegD2
}

// instOpXorRegD2: T3 — internal settle, end of the XOR reg-reg chain.
func (er *OpsALU) instOpXorRegD2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpXorImmD1: T2 — fetch the immediate operand and execute XOR A,nn (7T total).
func (er *OpsALU) instOpXorImmD1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluXor(cpu, src)
	cpu.next = er.instOpXorImmD2
}

// instOpXorImmD2: T3 — internal settle.
func (er *OpsALU) instOpXorImmD2(cpu *Z80) { cpu.next = er.instOpXorImmD3 }

// instOpXorImmD3: T4 — internal settle.
func (er *OpsALU) instOpXorImmD3(cpu *Z80) { cpu.next = er.instOpXorImmD4 }

// instOpXorImmD4: T5 — internal settle.
func (er *OpsALU) instOpXorImmD4(cpu *Z80) { cpu.next = er.instOpXorImmD5 }

// instOpXorImmD5: T6 — internal settle, end of the XOR immediate chain.
func (er *OpsALU) instOpXorImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpXorHLD1: T2 — read memory at (HL) and execute XOR A,(HL) (7T total).
func (er *OpsALU) instOpXorHLD1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluXor(cpu, src)
	cpu.next = er.instOpXorHLD2
}

// instOpXorHLD2: T3 — internal settle.
func (er *OpsALU) instOpXorHLD2(cpu *Z80) { cpu.next = er.instOpXorHLD3 }

// instOpXorHLD3: T4 — internal settle.
func (er *OpsALU) instOpXorHLD3(cpu *Z80) { cpu.next = er.instOpXorHLD4 }

// instOpXorHLD4: T5 — internal settle.
func (er *OpsALU) instOpXorHLD4(cpu *Z80) { cpu.next = er.instOpXorHLD5 }

// instOpXorHLD5: T6 — internal settle, end of the XOR (HL) chain.
func (er *OpsALU) instOpXorHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpXorHLIdxD1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute XOR A,(IX+d) (19T total).
func (er *OpsALU) instOpXorHLIdxD1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluXor(cpu, src)
	cpu.next = er.instOpXorHLIdxD2
}

// instOpXorHLIdxD2: T3 — internal settle.
func (er *OpsALU) instOpXorHLIdxD2(cpu *Z80) { cpu.next = er.instOpXorHLIdxD3 }

// instOpXorHLIdxD3: T4 — internal settle.
func (er *OpsALU) instOpXorHLIdxD3(cpu *Z80) { cpu.next = er.instOpXorHLIdxD4 }

// instOpXorHLIdxD4: T5 — internal settle.
func (er *OpsALU) instOpXorHLIdxD4(cpu *Z80) { cpu.next = er.instOpXorHLIdxD5 }

// instOpXorHLIdxD5: T6 — internal settle.
func (er *OpsALU) instOpXorHLIdxD5(cpu *Z80) { cpu.next = er.instOpXorHLIdxD6 }

// instOpXorHLIdxD6: T7 — internal settle.
func (er *OpsALU) instOpXorHLIdxD6(cpu *Z80) { cpu.next = er.instOpXorHLIdxD7 }

// instOpXorHLIdxD7: T8 — internal settle.
func (er *OpsALU) instOpXorHLIdxD7(cpu *Z80) { cpu.next = er.instOpXorHLIdxD8 }

// instOpXorHLIdxD8: T9 — internal settle.
func (er *OpsALU) instOpXorHLIdxD8(cpu *Z80) { cpu.next = er.instOpXorHLIdxD9 }

// instOpXorHLIdxD9: T10 — internal settle.
func (er *OpsALU) instOpXorHLIdxD9(cpu *Z80) { cpu.next = er.instOpXorHLIdxD10 }

// instOpXorHLIdxD10: T11 — internal settle.
func (er *OpsALU) instOpXorHLIdxD10(cpu *Z80) { cpu.next = er.instOpXorHLIdxD11 }

// instOpXorHLIdxD11: T12 — internal settle.
func (er *OpsALU) instOpXorHLIdxD11(cpu *Z80) { cpu.next = er.instOpXorHLIdxD12 }

// instOpXorHLIdxD12: T13 — internal settle.
func (er *OpsALU) instOpXorHLIdxD12(cpu *Z80) { cpu.next = er.instOpXorHLIdxD13 }

// instOpXorHLIdxD13: T14 — internal settle, end of the XOR indexed chain.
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

// instOpOrRegD1: T2 — read the source register, execute OR A,r (4T total).
func (er *OpsALU) instOpOrRegD1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluOr(cpu, src)
	cpu.next = er.instOpOrRegD2
}

// instOpOrRegD2: T3 — internal settle, end of the OR reg-reg chain.
func (er *OpsALU) instOpOrRegD2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpOrImmD1: T2 — fetch the immediate operand and execute OR A,nn (7T total).
func (er *OpsALU) instOpOrImmD1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluOr(cpu, src)
	cpu.next = er.instOpOrImmD2
}

// instOpOrImmD2: T3 — internal settle.
func (er *OpsALU) instOpOrImmD2(cpu *Z80) { cpu.next = er.instOpOrImmD3 }

// instOpOrImmD3: T4 — internal settle.
func (er *OpsALU) instOpOrImmD3(cpu *Z80) { cpu.next = er.instOpOrImmD4 }

// instOpOrImmD4: T5 — internal settle.
func (er *OpsALU) instOpOrImmD4(cpu *Z80) { cpu.next = er.instOpOrImmD5 }

// instOpOrImmD5: T6 — internal settle, end of the OR immediate chain.
func (er *OpsALU) instOpOrImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpOrHLD1: T2 — read memory at (HL) and execute OR A,(HL) (7T total).
func (er *OpsALU) instOpOrHLD1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluOr(cpu, src)
	cpu.next = er.instOpOrHLD2
}

// instOpOrHLD2: T3 — internal settle.
func (er *OpsALU) instOpOrHLD2(cpu *Z80) { cpu.next = er.instOpOrHLD3 }

// instOpOrHLD3: T4 — internal settle.
func (er *OpsALU) instOpOrHLD3(cpu *Z80) { cpu.next = er.instOpOrHLD4 }

// instOpOrHLD4: T5 — internal settle.
func (er *OpsALU) instOpOrHLD4(cpu *Z80) { cpu.next = er.instOpOrHLD5 }

// instOpOrHLD5: T6 — internal settle, end of the OR (HL) chain.
func (er *OpsALU) instOpOrHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpOrHLIdxD1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute OR A,(IX+d) (19T total).
func (er *OpsALU) instOpOrHLIdxD1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluOr(cpu, src)
	cpu.next = er.instOpOrHLIdxD2
}

// instOpOrHLIdxD2: T3 — internal settle.
func (er *OpsALU) instOpOrHLIdxD2(cpu *Z80) { cpu.next = er.instOpOrHLIdxD3 }

// instOpOrHLIdxD3: T4 — internal settle.
func (er *OpsALU) instOpOrHLIdxD3(cpu *Z80) { cpu.next = er.instOpOrHLIdxD4 }

// instOpOrHLIdxD4: T5 — internal settle.
func (er *OpsALU) instOpOrHLIdxD4(cpu *Z80) { cpu.next = er.instOpOrHLIdxD5 }

// instOpOrHLIdxD5: T6 — internal settle.
func (er *OpsALU) instOpOrHLIdxD5(cpu *Z80) { cpu.next = er.instOpOrHLIdxD6 }

// instOpOrHLIdxD6: T7 — internal settle.
func (er *OpsALU) instOpOrHLIdxD6(cpu *Z80) { cpu.next = er.instOpOrHLIdxD7 }

// instOpOrHLIdxD7: T8 — internal settle.
func (er *OpsALU) instOpOrHLIdxD7(cpu *Z80) { cpu.next = er.instOpOrHLIdxD8 }

// instOpOrHLIdxD8: T9 — internal settle.
func (er *OpsALU) instOpOrHLIdxD8(cpu *Z80) { cpu.next = er.instOpOrHLIdxD9 }

// instOpOrHLIdxD9: T10 — internal settle.
func (er *OpsALU) instOpOrHLIdxD9(cpu *Z80) { cpu.next = er.instOpOrHLIdxD10 }

// instOpOrHLIdxD10: T11 — internal settle.
func (er *OpsALU) instOpOrHLIdxD10(cpu *Z80) { cpu.next = er.instOpOrHLIdxD11 }

// instOpOrHLIdxD11: T12 — internal settle.
func (er *OpsALU) instOpOrHLIdxD11(cpu *Z80) { cpu.next = er.instOpOrHLIdxD12 }

// instOpOrHLIdxD12: T13 — internal settle.
func (er *OpsALU) instOpOrHLIdxD12(cpu *Z80) { cpu.next = er.instOpOrHLIdxD13 }

// instOpOrHLIdxD13: T14 — internal settle, end of the OR indexed chain.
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

// instOpCpRegD1: T2 — read the source register, execute CP r (4T total).
func (er *OpsALU) instOpCpRegD1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluCp(cpu, src)
	cpu.next = er.instOpCpRegD2
}

// instOpCpRegD2: T3 — internal settle, end of the CP reg-reg chain.
func (er *OpsALU) instOpCpRegD2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpCpImmD1: T2 — fetch the immediate operand and execute CP nn (7T total).
func (er *OpsALU) instOpCpImmD1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluCp(cpu, src)
	cpu.next = er.instOpCpImmD2
}

// instOpCpImmD2: T3 — internal settle.
func (er *OpsALU) instOpCpImmD2(cpu *Z80) { cpu.next = er.instOpCpImmD3 }

// instOpCpImmD3: T4 — internal settle.
func (er *OpsALU) instOpCpImmD3(cpu *Z80) { cpu.next = er.instOpCpImmD4 }

// instOpCpImmD4: T5 — internal settle.
func (er *OpsALU) instOpCpImmD4(cpu *Z80) { cpu.next = er.instOpCpImmD5 }

// instOpCpImmD5: T6 — internal settle, end of the CP immediate chain.
func (er *OpsALU) instOpCpImmD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpCpHLD1: T2 — read memory at (HL) and execute CP (HL) (7T total).
func (er *OpsALU) instOpCpHLD1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluCp(cpu, src)
	cpu.next = er.instOpCpHLD2
}

// instOpCpHLD2: T3 — internal settle.
func (er *OpsALU) instOpCpHLD2(cpu *Z80) { cpu.next = er.instOpCpHLD3 }

// instOpCpHLD3: T4 — internal settle.
func (er *OpsALU) instOpCpHLD3(cpu *Z80) { cpu.next = er.instOpCpHLD4 }

// instOpCpHLD4: T5 — internal settle.
func (er *OpsALU) instOpCpHLD4(cpu *Z80) { cpu.next = er.instOpCpHLD5 }

// instOpCpHLD5: T6 — internal settle, end of the CP (HL) chain.
func (er *OpsALU) instOpCpHLD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpCpHLIdxD1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute CP (IX+d) (19T total).
func (er *OpsALU) instOpCpHLIdxD1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluCp(cpu, src)
	cpu.next = er.instOpCpHLIdxD2
}

// instOpCpHLIdxD2: T3 — internal settle.
func (er *OpsALU) instOpCpHLIdxD2(cpu *Z80) { cpu.next = er.instOpCpHLIdxD3 }

// instOpCpHLIdxD3: T4 — internal settle.
func (er *OpsALU) instOpCpHLIdxD3(cpu *Z80) { cpu.next = er.instOpCpHLIdxD4 }

// instOpCpHLIdxD4: T5 — internal settle.
func (er *OpsALU) instOpCpHLIdxD4(cpu *Z80) { cpu.next = er.instOpCpHLIdxD5 }

// instOpCpHLIdxD5: T6 — internal settle.
func (er *OpsALU) instOpCpHLIdxD5(cpu *Z80) { cpu.next = er.instOpCpHLIdxD6 }

// instOpCpHLIdxD6: T7 — internal settle.
func (er *OpsALU) instOpCpHLIdxD6(cpu *Z80) { cpu.next = er.instOpCpHLIdxD7 }

// instOpCpHLIdxD7: T8 — internal settle.
func (er *OpsALU) instOpCpHLIdxD7(cpu *Z80) { cpu.next = er.instOpCpHLIdxD8 }

// instOpCpHLIdxD8: T9 — internal settle.
func (er *OpsALU) instOpCpHLIdxD8(cpu *Z80) { cpu.next = er.instOpCpHLIdxD9 }

// instOpCpHLIdxD9: T10 — internal settle.
func (er *OpsALU) instOpCpHLIdxD9(cpu *Z80) { cpu.next = er.instOpCpHLIdxD10 }

// instOpCpHLIdxD10: T11 — internal settle.
func (er *OpsALU) instOpCpHLIdxD10(cpu *Z80) { cpu.next = er.instOpCpHLIdxD11 }

// instOpCpHLIdxD11: T12 — internal settle.
func (er *OpsALU) instOpCpHLIdxD11(cpu *Z80) { cpu.next = er.instOpCpHLIdxD12 }

// instOpCpHLIdxD12: T13 — internal settle.
func (er *OpsALU) instOpCpHLIdxD12(cpu *Z80) { cpu.next = er.instOpCpHLIdxD13 }

// instOpCpHLIdxD13: T14 — internal settle, end of the CP indexed chain.
func (er *OpsALU) instOpCpHLIdxD13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }
