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
		cpu.next = er.instOpAddImm1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpAddHLIdx1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpAddHL1 // 7T total
		}
	default: // register form: ADD A,r
		cpu.next = er.instOpAddReg1 // 4T total
	}
}

// instOpAddReg1: T2 — read the source register, execute ADD A,r (4T total).
func (er *OpsALU) instOpAddReg1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluAdd(cpu, src)
	cpu.next = er.instOpAddReg2
}

// instOpAddReg2: T3 — internal settle, end of the ADD reg-reg chain.
func (er *OpsALU) instOpAddReg2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAddImm1: T2 — fetch the immediate operand and execute ADD A,nn (7T total).
func (er *OpsALU) instOpAddImm1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluAdd(cpu, src)
	cpu.next = er.instOpAddImm2
}

// instOpAddImm2: T3 — internal settle.
func (er *OpsALU) instOpAddImm2(cpu *Z80) { cpu.next = er.instOpAddImm3 }

// instOpAddImm3: T4 — internal settle.
func (er *OpsALU) instOpAddImm3(cpu *Z80) { cpu.next = er.instOpAddImm4 }

// instOpAddImm4: T5 — internal settle.
func (er *OpsALU) instOpAddImm4(cpu *Z80) { cpu.next = er.instOpAddImm5 }

// instOpAddImm5: T6 — internal settle, end of the ADD immediate chain.
func (er *OpsALU) instOpAddImm5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAddHL1: T2 — read memory at (HL) and execute ADD A,(HL) (7T total).
func (er *OpsALU) instOpAddHL1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluAdd(cpu, src)
	cpu.next = er.instOpAddHL2
}

// instOpAddHL2: T3 — internal settle.
func (er *OpsALU) instOpAddHL2(cpu *Z80) { cpu.next = er.instOpAddHL3 }

// instOpAddHL3: T4 — internal settle.
func (er *OpsALU) instOpAddHL3(cpu *Z80) { cpu.next = er.instOpAddHL4 }

// instOpAddHL4: T5 — internal settle.
func (er *OpsALU) instOpAddHL4(cpu *Z80) { cpu.next = er.instOpAddHL5 }

// instOpAddHL5: T6 — internal settle, end of the ADD (HL) chain.
func (er *OpsALU) instOpAddHL5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAddHLIdx1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute ADD A,(IX+d) (19T total).
func (er *OpsALU) instOpAddHLIdx1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluAdd(cpu, src)
	cpu.next = er.instOpAddHLIdx2
}

// instOpAddHLIdx2: T3 — internal settle.
func (er *OpsALU) instOpAddHLIdx2(cpu *Z80) { cpu.next = er.instOpAddHLIdx3 }

// instOpAddHLIdx3: T4 — internal settle.
func (er *OpsALU) instOpAddHLIdx3(cpu *Z80) { cpu.next = er.instOpAddHLIdx4 }

// instOpAddHLIdx4: T5 — internal settle.
func (er *OpsALU) instOpAddHLIdx4(cpu *Z80) { cpu.next = er.instOpAddHLIdx5 }

// instOpAddHLIdx5: T6 — internal settle.
func (er *OpsALU) instOpAddHLIdx5(cpu *Z80) { cpu.next = er.instOpAddHLIdx6 }

// instOpAddHLIdx6: T7 — internal settle.
func (er *OpsALU) instOpAddHLIdx6(cpu *Z80) { cpu.next = er.instOpAddHLIdx7 }

// instOpAddHLIdx7: T8 — internal settle.
func (er *OpsALU) instOpAddHLIdx7(cpu *Z80) { cpu.next = er.instOpAddHLIdx8 }

// instOpAddHLIdx8: T9 — internal settle.
func (er *OpsALU) instOpAddHLIdx8(cpu *Z80) { cpu.next = er.instOpAddHLIdx9 }

// instOpAddHLIdx9: T10 — internal settle.
func (er *OpsALU) instOpAddHLIdx9(cpu *Z80) { cpu.next = er.instOpAddHLIdx10 }

// instOpAddHLIdx10: T11 — internal settle.
func (er *OpsALU) instOpAddHLIdx10(cpu *Z80) { cpu.next = er.instOpAddHLIdx11 }

// instOpAddHLIdx11: T12 — internal settle.
func (er *OpsALU) instOpAddHLIdx11(cpu *Z80) { cpu.next = er.instOpAddHLIdx12 }

// instOpAddHLIdx12: T13 — internal settle.
func (er *OpsALU) instOpAddHLIdx12(cpu *Z80) { cpu.next = er.instOpAddHLIdx13 }

// instOpAddHLIdx13: T14 — internal settle, end of the ADD indexed chain.
func (er *OpsALU) instOpAddHLIdx13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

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
		cpu.next = er.instOpAdcImm1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpAdcHLIdx1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpAdcHL1 // 7T total
		}
	default: // register form: ADC A,r
		cpu.next = er.instOpAdcReg1 // 4T total
	}
}

// instOpAdcReg1: T2 — read the source register, execute ADC A,r (4T total).
func (er *OpsALU) instOpAdcReg1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluAdc(cpu, src)
	cpu.next = er.instOpAdcReg2
}

// instOpAdcReg2: T3 — internal settle, end of the ADC reg-reg chain.
func (er *OpsALU) instOpAdcReg2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAdcImm1: T2 — fetch the immediate operand and execute ADC A,nn (7T total).
func (er *OpsALU) instOpAdcImm1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluAdc(cpu, src)
	cpu.next = er.instOpAdcImm2
}

// instOpAdcImm2: T3 — internal settle.
func (er *OpsALU) instOpAdcImm2(cpu *Z80) { cpu.next = er.instOpAdcImm3 }

// instOpAdcImm3: T4 — internal settle.
func (er *OpsALU) instOpAdcImm3(cpu *Z80) { cpu.next = er.instOpAdcImm4 }

// instOpAdcImm4: T5 — internal settle.
func (er *OpsALU) instOpAdcImm4(cpu *Z80) { cpu.next = er.instOpAdcImm5 }

// instOpAdcImm5: T6 — internal settle, end of the ADC immediate chain.
func (er *OpsALU) instOpAdcImm5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAdcHL1: T2 — read memory at (HL) and execute ADC A,(HL) (7T total).
func (er *OpsALU) instOpAdcHL1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluAdc(cpu, src)
	cpu.next = er.instOpAdcHL2
}

// instOpAdcHL2: T3 — internal settle.
func (er *OpsALU) instOpAdcHL2(cpu *Z80) { cpu.next = er.instOpAdcHL3 }

// instOpAdcHL3: T4 — internal settle.
func (er *OpsALU) instOpAdcHL3(cpu *Z80) { cpu.next = er.instOpAdcHL4 }

// instOpAdcHL4: T5 — internal settle.
func (er *OpsALU) instOpAdcHL4(cpu *Z80) { cpu.next = er.instOpAdcHL5 }

// instOpAdcHL5: T6 — internal settle, end of the ADC (HL) chain.
func (er *OpsALU) instOpAdcHL5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAdcHLIdx1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute ADC A,(IX+d) (19T total).
func (er *OpsALU) instOpAdcHLIdx1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluAdc(cpu, src)
	cpu.next = er.instOpAdcHLIdx2
}

// instOpAdcHLIdx2: T3 — internal settle.
func (er *OpsALU) instOpAdcHLIdx2(cpu *Z80) { cpu.next = er.instOpAdcHLIdx3 }

// instOpAdcHLIdx3: T4 — internal settle.
func (er *OpsALU) instOpAdcHLIdx3(cpu *Z80) { cpu.next = er.instOpAdcHLIdx4 }

// instOpAdcHLIdx4: T5 — internal settle.
func (er *OpsALU) instOpAdcHLIdx4(cpu *Z80) { cpu.next = er.instOpAdcHLIdx5 }

// instOpAdcHLIdx5: T6 — internal settle.
func (er *OpsALU) instOpAdcHLIdx5(cpu *Z80) { cpu.next = er.instOpAdcHLIdx6 }

// instOpAdcHLIdx6: T7 — internal settle.
func (er *OpsALU) instOpAdcHLIdx6(cpu *Z80) { cpu.next = er.instOpAdcHLIdx7 }

// instOpAdcHLIdx7: T8 — internal settle.
func (er *OpsALU) instOpAdcHLIdx7(cpu *Z80) { cpu.next = er.instOpAdcHLIdx8 }

// instOpAdcHLIdx8: T9 — internal settle.
func (er *OpsALU) instOpAdcHLIdx8(cpu *Z80) { cpu.next = er.instOpAdcHLIdx9 }

// instOpAdcHLIdx9: T10 — internal settle.
func (er *OpsALU) instOpAdcHLIdx9(cpu *Z80) { cpu.next = er.instOpAdcHLIdx10 }

// instOpAdcHLIdx10: T11 — internal settle.
func (er *OpsALU) instOpAdcHLIdx10(cpu *Z80) { cpu.next = er.instOpAdcHLIdx11 }

// instOpAdcHLIdx11: T12 — internal settle.
func (er *OpsALU) instOpAdcHLIdx11(cpu *Z80) { cpu.next = er.instOpAdcHLIdx12 }

// instOpAdcHLIdx12: T13 — internal settle.
func (er *OpsALU) instOpAdcHLIdx12(cpu *Z80) { cpu.next = er.instOpAdcHLIdx13 }

// instOpAdcHLIdx13: T14 — internal settle, end of the ADC indexed chain.
func (er *OpsALU) instOpAdcHLIdx13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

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
		cpu.next = er.instOpSubImm1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpSubHLIdx1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpSubHL1 // 7T total
		}
	default: // register form: SUB A,r
		cpu.next = er.instOpSubReg1 // 4T total
	}
}

// instOpSubReg1: T2 — read the source register, execute SUB A,r (4T total).
func (er *OpsALU) instOpSubReg1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluSub(cpu, src)
	cpu.next = er.instOpSubReg2
}

// instOpSubReg2: T3 — internal settle, end of the SUB reg-reg chain.
func (er *OpsALU) instOpSubReg2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSubImm1: T2 — fetch the immediate operand and execute SUB A,nn (7T total).
func (er *OpsALU) instOpSubImm1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluSub(cpu, src)
	cpu.next = er.instOpSubImm2
}

// instOpSubImm2: T3 — internal settle.
func (er *OpsALU) instOpSubImm2(cpu *Z80) { cpu.next = er.instOpSubImm3 }

// instOpSubImm3: T4 — internal settle.
func (er *OpsALU) instOpSubImm3(cpu *Z80) { cpu.next = er.instOpSubImm4 }

// instOpSubImm4: T5 — internal settle.
func (er *OpsALU) instOpSubImm4(cpu *Z80) { cpu.next = er.instOpSubImm5 }

// instOpSubImm5: T6 — internal settle, end of the SUB immediate chain.
func (er *OpsALU) instOpSubImm5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSubHL1: T2 — read memory at (HL) and execute SUB A,(HL) (7T total).
func (er *OpsALU) instOpSubHL1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluSub(cpu, src)
	cpu.next = er.instOpSubHL2
}

// instOpSubHL2: T3 — internal settle.
func (er *OpsALU) instOpSubHL2(cpu *Z80) { cpu.next = er.instOpSubHL3 }

// instOpSubHL3: T4 — internal settle.
func (er *OpsALU) instOpSubHL3(cpu *Z80) { cpu.next = er.instOpSubHL4 }

// instOpSubHL4: T5 — internal settle.
func (er *OpsALU) instOpSubHL4(cpu *Z80) { cpu.next = er.instOpSubHL5 }

// instOpSubHL5: T6 — internal settle, end of the SUB (HL) chain.
func (er *OpsALU) instOpSubHL5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSubHLIdx1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute SUB A,(IX+d) (19T total).
func (er *OpsALU) instOpSubHLIdx1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluSub(cpu, src)
	cpu.next = er.instOpSubHLIdx2
}

// instOpSubHLIdx2: T3 — internal settle.
func (er *OpsALU) instOpSubHLIdx2(cpu *Z80) { cpu.next = er.instOpSubHLIdx3 }

// instOpSubHLIdx3: T4 — internal settle.
func (er *OpsALU) instOpSubHLIdx3(cpu *Z80) { cpu.next = er.instOpSubHLIdx4 }

// instOpSubHLIdx4: T5 — internal settle.
func (er *OpsALU) instOpSubHLIdx4(cpu *Z80) { cpu.next = er.instOpSubHLIdx5 }

// instOpSubHLIdx5: T6 — internal settle.
func (er *OpsALU) instOpSubHLIdx5(cpu *Z80) { cpu.next = er.instOpSubHLIdx6 }

// instOpSubHLIdx6: T7 — internal settle.
func (er *OpsALU) instOpSubHLIdx6(cpu *Z80) { cpu.next = er.instOpSubHLIdx7 }

// instOpSubHLIdx7: T8 — internal settle.
func (er *OpsALU) instOpSubHLIdx7(cpu *Z80) { cpu.next = er.instOpSubHLIdx8 }

// instOpSubHLIdx8: T9 — internal settle.
func (er *OpsALU) instOpSubHLIdx8(cpu *Z80) { cpu.next = er.instOpSubHLIdx9 }

// instOpSubHLIdx9: T10 — internal settle.
func (er *OpsALU) instOpSubHLIdx9(cpu *Z80) { cpu.next = er.instOpSubHLIdx10 }

// instOpSubHLIdx10: T11 — internal settle.
func (er *OpsALU) instOpSubHLIdx10(cpu *Z80) { cpu.next = er.instOpSubHLIdx11 }

// instOpSubHLIdx11: T12 — internal settle.
func (er *OpsALU) instOpSubHLIdx11(cpu *Z80) { cpu.next = er.instOpSubHLIdx12 }

// instOpSubHLIdx12: T13 — internal settle.
func (er *OpsALU) instOpSubHLIdx12(cpu *Z80) { cpu.next = er.instOpSubHLIdx13 }

// instOpSubHLIdx13: T14 — internal settle, end of the SUB indexed chain.
func (er *OpsALU) instOpSubHLIdx13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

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
		cpu.next = er.instOpSbcImm1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpSbcHLIdx1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpSbcHL1 // 7T total
		}
	default: // register form: SBC A,r
		cpu.next = er.instOpSbcReg1 // 4T total
	}
}

// instOpSbcReg1: T2 — read the source register, execute SBC A,r (4T total).
func (er *OpsALU) instOpSbcReg1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluSbc(cpu, src)
	cpu.next = er.instOpSbcReg2
}

// instOpSbcReg2: T3 — internal settle, end of the SBC reg-reg chain.
func (er *OpsALU) instOpSbcReg2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSbcImm1: T2 — fetch the immediate operand and execute SBC A,nn (7T total).
func (er *OpsALU) instOpSbcImm1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluSbc(cpu, src)
	cpu.next = er.instOpSbcImm2
}

// instOpSbcImm2: T3 — internal settle.
func (er *OpsALU) instOpSbcImm2(cpu *Z80) { cpu.next = er.instOpSbcImm3 }

// instOpSbcImm3: T4 — internal settle.
func (er *OpsALU) instOpSbcImm3(cpu *Z80) { cpu.next = er.instOpSbcImm4 }

// instOpSbcImm4: T5 — internal settle.
func (er *OpsALU) instOpSbcImm4(cpu *Z80) { cpu.next = er.instOpSbcImm5 }

// instOpSbcImm5: T6 — internal settle, end of the SBC immediate chain.
func (er *OpsALU) instOpSbcImm5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSbcHL1: T2 — read memory at (HL) and execute SBC A,(HL) (7T total).
func (er *OpsALU) instOpSbcHL1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluSbc(cpu, src)
	cpu.next = er.instOpSbcHL2
}

// instOpSbcHL2: T3 — internal settle.
func (er *OpsALU) instOpSbcHL2(cpu *Z80) { cpu.next = er.instOpSbcHL3 }

// instOpSbcHL3: T4 — internal settle.
func (er *OpsALU) instOpSbcHL3(cpu *Z80) { cpu.next = er.instOpSbcHL4 }

// instOpSbcHL4: T5 — internal settle.
func (er *OpsALU) instOpSbcHL4(cpu *Z80) { cpu.next = er.instOpSbcHL5 }

// instOpSbcHL5: T6 — internal settle, end of the SBC (HL) chain.
func (er *OpsALU) instOpSbcHL5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpSbcHLIdx1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute SBC A,(IX+d) (19T total).
func (er *OpsALU) instOpSbcHLIdx1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluSbc(cpu, src)
	cpu.next = er.instOpSbcHLIdx2
}

// instOpSbcHLIdx2: T3 — internal settle.
func (er *OpsALU) instOpSbcHLIdx2(cpu *Z80) { cpu.next = er.instOpSbcHLIdx3 }

// instOpSbcHLIdx3: T4 — internal settle.
func (er *OpsALU) instOpSbcHLIdx3(cpu *Z80) { cpu.next = er.instOpSbcHLIdx4 }

// instOpSbcHLIdx4: T5 — internal settle.
func (er *OpsALU) instOpSbcHLIdx4(cpu *Z80) { cpu.next = er.instOpSbcHLIdx5 }

// instOpSbcHLIdx5: T6 — internal settle.
func (er *OpsALU) instOpSbcHLIdx5(cpu *Z80) { cpu.next = er.instOpSbcHLIdx6 }

// instOpSbcHLIdx6: T7 — internal settle.
func (er *OpsALU) instOpSbcHLIdx6(cpu *Z80) { cpu.next = er.instOpSbcHLIdx7 }

// instOpSbcHLIdx7: T8 — internal settle.
func (er *OpsALU) instOpSbcHLIdx7(cpu *Z80) { cpu.next = er.instOpSbcHLIdx8 }

// instOpSbcHLIdx8: T9 — internal settle.
func (er *OpsALU) instOpSbcHLIdx8(cpu *Z80) { cpu.next = er.instOpSbcHLIdx9 }

// instOpSbcHLIdx9: T10 — internal settle.
func (er *OpsALU) instOpSbcHLIdx9(cpu *Z80) { cpu.next = er.instOpSbcHLIdx10 }

// instOpSbcHLIdx10: T11 — internal settle.
func (er *OpsALU) instOpSbcHLIdx10(cpu *Z80) { cpu.next = er.instOpSbcHLIdx11 }

// instOpSbcHLIdx11: T12 — internal settle.
func (er *OpsALU) instOpSbcHLIdx11(cpu *Z80) { cpu.next = er.instOpSbcHLIdx12 }

// instOpSbcHLIdx12: T13 — internal settle.
func (er *OpsALU) instOpSbcHLIdx12(cpu *Z80) { cpu.next = er.instOpSbcHLIdx13 }

// instOpSbcHLIdx13: T14 — internal settle, end of the SBC indexed chain.
func (er *OpsALU) instOpSbcHLIdx13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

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
		cpu.next = er.instOpAndImm1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpAndHLIdx1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpAndHL1 // 7T total
		}
	default: // register form: AND A,r
		cpu.next = er.instOpAndReg1 // 4T total
	}
}

// instOpAndReg1: T2 — read the source register, execute AND A,r (4T total).
func (er *OpsALU) instOpAndReg1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluAnd(cpu, src)
	cpu.next = er.instOpAndReg2
}

// instOpAndReg2: T3 — internal settle, end of the AND reg-reg chain.
func (er *OpsALU) instOpAndReg2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAndImm1: T2 — fetch the immediate operand and execute AND A,nn (7T total).
func (er *OpsALU) instOpAndImm1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluAnd(cpu, src)
	cpu.next = er.instOpAndImm2
}

// instOpAndImm2: T3 — internal settle.
func (er *OpsALU) instOpAndImm2(cpu *Z80) { cpu.next = er.instOpAndImm3 }

// instOpAndImm3: T4 — internal settle.
func (er *OpsALU) instOpAndImm3(cpu *Z80) { cpu.next = er.instOpAndImm4 }

// instOpAndImm4: T5 — internal settle.
func (er *OpsALU) instOpAndImm4(cpu *Z80) { cpu.next = er.instOpAndImm5 }

// instOpAndImm5: T6 — internal settle, end of the AND immediate chain.
func (er *OpsALU) instOpAndImm5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAndHL1: T2 — read memory at (HL) and execute AND A,(HL) (7T total).
func (er *OpsALU) instOpAndHL1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluAnd(cpu, src)
	cpu.next = er.instOpAndHL2
}

// instOpAndHL2: T3 — internal settle.
func (er *OpsALU) instOpAndHL2(cpu *Z80) { cpu.next = er.instOpAndHL3 }

// instOpAndHL3: T4 — internal settle.
func (er *OpsALU) instOpAndHL3(cpu *Z80) { cpu.next = er.instOpAndHL4 }

// instOpAndHL4: T5 — internal settle.
func (er *OpsALU) instOpAndHL4(cpu *Z80) { cpu.next = er.instOpAndHL5 }

// instOpAndHL5: T6 — internal settle, end of the AND (HL) chain.
func (er *OpsALU) instOpAndHL5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpAndHLIdx1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute AND A,(IX+d) (19T total).
func (er *OpsALU) instOpAndHLIdx1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluAnd(cpu, src)
	cpu.next = er.instOpAndHLIdx2
}

// instOpAndHLIdx2: T3 — internal settle.
func (er *OpsALU) instOpAndHLIdx2(cpu *Z80) { cpu.next = er.instOpAndHLIdx3 }

// instOpAndHLIdx3: T4 — internal settle.
func (er *OpsALU) instOpAndHLIdx3(cpu *Z80) { cpu.next = er.instOpAndHLIdx4 }

// instOpAndHLIdx4: T5 — internal settle.
func (er *OpsALU) instOpAndHLIdx4(cpu *Z80) { cpu.next = er.instOpAndHLIdx5 }

// instOpAndHLIdx5: T6 — internal settle.
func (er *OpsALU) instOpAndHLIdx5(cpu *Z80) { cpu.next = er.instOpAndHLIdx6 }

// instOpAndHLIdx6: T7 — internal settle.
func (er *OpsALU) instOpAndHLIdx6(cpu *Z80) { cpu.next = er.instOpAndHLIdx7 }

// instOpAndHLIdx7: T8 — internal settle.
func (er *OpsALU) instOpAndHLIdx7(cpu *Z80) { cpu.next = er.instOpAndHLIdx8 }

// instOpAndHLIdx8: T9 — internal settle.
func (er *OpsALU) instOpAndHLIdx8(cpu *Z80) { cpu.next = er.instOpAndHLIdx9 }

// instOpAndHLIdx9: T10 — internal settle.
func (er *OpsALU) instOpAndHLIdx9(cpu *Z80) { cpu.next = er.instOpAndHLIdx10 }

// instOpAndHLIdx10: T11 — internal settle.
func (er *OpsALU) instOpAndHLIdx10(cpu *Z80) { cpu.next = er.instOpAndHLIdx11 }

// instOpAndHLIdx11: T12 — internal settle.
func (er *OpsALU) instOpAndHLIdx11(cpu *Z80) { cpu.next = er.instOpAndHLIdx12 }

// instOpAndHLIdx12: T13 — internal settle.
func (er *OpsALU) instOpAndHLIdx12(cpu *Z80) { cpu.next = er.instOpAndHLIdx13 }

// instOpAndHLIdx13: T14 — internal settle, end of the AND indexed chain.
func (er *OpsALU) instOpAndHLIdx13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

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
		cpu.next = er.instOpXorImm1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpXorHLIdx1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpXorHL1 // 7T total
		}
	default: // register form: XOR A,r
		cpu.next = er.instOpXorReg1 // 4T total
	}
}

// instOpXorReg1: T2 — read the source register, execute XOR A,r (4T total).
func (er *OpsALU) instOpXorReg1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluXor(cpu, src)
	cpu.next = er.instOpXorReg2
}

// instOpXorReg2: T3 — internal settle, end of the XOR reg-reg chain.
func (er *OpsALU) instOpXorReg2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpXorImm1: T2 — fetch the immediate operand and execute XOR A,nn (7T total).
func (er *OpsALU) instOpXorImm1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluXor(cpu, src)
	cpu.next = er.instOpXorImm2
}

// instOpXorImm2: T3 — internal settle.
func (er *OpsALU) instOpXorImm2(cpu *Z80) { cpu.next = er.instOpXorImm3 }

// instOpXorImm3: T4 — internal settle.
func (er *OpsALU) instOpXorImm3(cpu *Z80) { cpu.next = er.instOpXorImm4 }

// instOpXorImm4: T5 — internal settle.
func (er *OpsALU) instOpXorImm4(cpu *Z80) { cpu.next = er.instOpXorImm5 }

// instOpXorImm5: T6 — internal settle, end of the XOR immediate chain.
func (er *OpsALU) instOpXorImm5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpXorHL1: T2 — read memory at (HL) and execute XOR A,(HL) (7T total).
func (er *OpsALU) instOpXorHL1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluXor(cpu, src)
	cpu.next = er.instOpXorHL2
}

// instOpXorHL2: T3 — internal settle.
func (er *OpsALU) instOpXorHL2(cpu *Z80) { cpu.next = er.instOpXorHL3 }

// instOpXorHL3: T4 — internal settle.
func (er *OpsALU) instOpXorHL3(cpu *Z80) { cpu.next = er.instOpXorHL4 }

// instOpXorHL4: T5 — internal settle.
func (er *OpsALU) instOpXorHL4(cpu *Z80) { cpu.next = er.instOpXorHL5 }

// instOpXorHL5: T6 — internal settle, end of the XOR (HL) chain.
func (er *OpsALU) instOpXorHL5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpXorHLIdx1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute XOR A,(IX+d) (19T total).
func (er *OpsALU) instOpXorHLIdx1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluXor(cpu, src)
	cpu.next = er.instOpXorHLIdx2
}

// instOpXorHLIdx2: T3 — internal settle.
func (er *OpsALU) instOpXorHLIdx2(cpu *Z80) { cpu.next = er.instOpXorHLIdx3 }

// instOpXorHLIdx3: T4 — internal settle.
func (er *OpsALU) instOpXorHLIdx3(cpu *Z80) { cpu.next = er.instOpXorHLIdx4 }

// instOpXorHLIdx4: T5 — internal settle.
func (er *OpsALU) instOpXorHLIdx4(cpu *Z80) { cpu.next = er.instOpXorHLIdx5 }

// instOpXorHLIdx5: T6 — internal settle.
func (er *OpsALU) instOpXorHLIdx5(cpu *Z80) { cpu.next = er.instOpXorHLIdx6 }

// instOpXorHLIdx6: T7 — internal settle.
func (er *OpsALU) instOpXorHLIdx6(cpu *Z80) { cpu.next = er.instOpXorHLIdx7 }

// instOpXorHLIdx7: T8 — internal settle.
func (er *OpsALU) instOpXorHLIdx7(cpu *Z80) { cpu.next = er.instOpXorHLIdx8 }

// instOpXorHLIdx8: T9 — internal settle.
func (er *OpsALU) instOpXorHLIdx8(cpu *Z80) { cpu.next = er.instOpXorHLIdx9 }

// instOpXorHLIdx9: T10 — internal settle.
func (er *OpsALU) instOpXorHLIdx9(cpu *Z80) { cpu.next = er.instOpXorHLIdx10 }

// instOpXorHLIdx10: T11 — internal settle.
func (er *OpsALU) instOpXorHLIdx10(cpu *Z80) { cpu.next = er.instOpXorHLIdx11 }

// instOpXorHLIdx11: T12 — internal settle.
func (er *OpsALU) instOpXorHLIdx11(cpu *Z80) { cpu.next = er.instOpXorHLIdx12 }

// instOpXorHLIdx12: T13 — internal settle.
func (er *OpsALU) instOpXorHLIdx12(cpu *Z80) { cpu.next = er.instOpXorHLIdx13 }

// instOpXorHLIdx13: T14 — internal settle, end of the XOR indexed chain.
func (er *OpsALU) instOpXorHLIdx13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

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
		cpu.next = er.instOpOrImm1
	case op&0x07 == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpOrHLIdx1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpOrHL1 // 7T total
		}
	default: // register form: OR A,r
		cpu.next = er.instOpOrReg1 // 4T total
	}
}

// instOpOrReg1: T2 — read the source register, execute OR A,r (4T total).
func (er *OpsALU) instOpOrReg1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluOr(cpu, src)
	cpu.next = er.instOpOrReg2
}

// instOpOrReg2: T3 — internal settle, end of the OR reg-reg chain.
func (er *OpsALU) instOpOrReg2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpOrImm1: T2 — fetch the immediate operand and execute OR A,nn (7T total).
func (er *OpsALU) instOpOrImm1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluOr(cpu, src)
	cpu.next = er.instOpOrImm2
}

// instOpOrImm2: T3 — internal settle.
func (er *OpsALU) instOpOrImm2(cpu *Z80) { cpu.next = er.instOpOrImm3 }

// instOpOrImm3: T4 — internal settle.
func (er *OpsALU) instOpOrImm3(cpu *Z80) { cpu.next = er.instOpOrImm4 }

// instOpOrImm4: T5 — internal settle.
func (er *OpsALU) instOpOrImm4(cpu *Z80) { cpu.next = er.instOpOrImm5 }

// instOpOrImm5: T6 — internal settle, end of the OR immediate chain.
func (er *OpsALU) instOpOrImm5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpOrHL1: T2 — read memory at (HL) and execute OR A,(HL) (7T total).
func (er *OpsALU) instOpOrHL1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluOr(cpu, src)
	cpu.next = er.instOpOrHL2
}

// instOpOrHL2: T3 — internal settle.
func (er *OpsALU) instOpOrHL2(cpu *Z80) { cpu.next = er.instOpOrHL3 }

// instOpOrHL3: T4 — internal settle.
func (er *OpsALU) instOpOrHL3(cpu *Z80) { cpu.next = er.instOpOrHL4 }

// instOpOrHL4: T5 — internal settle.
func (er *OpsALU) instOpOrHL4(cpu *Z80) { cpu.next = er.instOpOrHL5 }

// instOpOrHL5: T6 — internal settle, end of the OR (HL) chain.
func (er *OpsALU) instOpOrHL5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpOrHLIdx1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute OR A,(IX+d) (19T total).
func (er *OpsALU) instOpOrHLIdx1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluOr(cpu, src)
	cpu.next = er.instOpOrHLIdx2
}

// instOpOrHLIdx2: T3 — internal settle.
func (er *OpsALU) instOpOrHLIdx2(cpu *Z80) { cpu.next = er.instOpOrHLIdx3 }

// instOpOrHLIdx3: T4 — internal settle.
func (er *OpsALU) instOpOrHLIdx3(cpu *Z80) { cpu.next = er.instOpOrHLIdx4 }

// instOpOrHLIdx4: T5 — internal settle.
func (er *OpsALU) instOpOrHLIdx4(cpu *Z80) { cpu.next = er.instOpOrHLIdx5 }

// instOpOrHLIdx5: T6 — internal settle.
func (er *OpsALU) instOpOrHLIdx5(cpu *Z80) { cpu.next = er.instOpOrHLIdx6 }

// instOpOrHLIdx6: T7 — internal settle.
func (er *OpsALU) instOpOrHLIdx6(cpu *Z80) { cpu.next = er.instOpOrHLIdx7 }

// instOpOrHLIdx7: T8 — internal settle.
func (er *OpsALU) instOpOrHLIdx7(cpu *Z80) { cpu.next = er.instOpOrHLIdx8 }

// instOpOrHLIdx8: T9 — internal settle.
func (er *OpsALU) instOpOrHLIdx8(cpu *Z80) { cpu.next = er.instOpOrHLIdx9 }

// instOpOrHLIdx9: T10 — internal settle.
func (er *OpsALU) instOpOrHLIdx9(cpu *Z80) { cpu.next = er.instOpOrHLIdx10 }

// instOpOrHLIdx10: T11 — internal settle.
func (er *OpsALU) instOpOrHLIdx10(cpu *Z80) { cpu.next = er.instOpOrHLIdx11 }

// instOpOrHLIdx11: T12 — internal settle.
func (er *OpsALU) instOpOrHLIdx11(cpu *Z80) { cpu.next = er.instOpOrHLIdx12 }

// instOpOrHLIdx12: T13 — internal settle.
func (er *OpsALU) instOpOrHLIdx12(cpu *Z80) { cpu.next = er.instOpOrHLIdx13 }

// instOpOrHLIdx13: T14 — internal settle, end of the OR indexed chain.
func (er *OpsALU) instOpOrHLIdx13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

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
		cpu.next = er.instOpCpImm1
	case (op & 0x07) == 6: // (HL) form
		if cpu.indexPrefix != 0 {
			cpu.next = er.instOpCpHLIdx1 // prefixed: 19T total
		} else {
			cpu.next = er.instOpCpHL1 // 7T total
		}
	default: // register form: CP r
		cpu.next = er.instOpCpReg1 // 4T total
	}
}

// instOpCpReg1: T2 — read the source register, execute CP r (4T total).
func (er *OpsALU) instOpCpReg1(cpu *Z80) {
	src := cpu.ALUSource(cpu.GetOpReg()&0x07, false)
	er.aluCp(cpu, src)
	cpu.next = er.instOpCpReg2
}

// instOpCpReg2: T3 — internal settle, end of the CP reg-reg chain.
func (er *OpsALU) instOpCpReg2(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpCpImm1: T2 — fetch the immediate operand and execute CP nn (7T total).
func (er *OpsALU) instOpCpImm1(cpu *Z80) {
	src := cpu.ALUSource(0, true)
	er.aluCp(cpu, src)
	cpu.next = er.instOpCpImm2
}

// instOpCpImm2: T3 — internal settle.
func (er *OpsALU) instOpCpImm2(cpu *Z80) { cpu.next = er.instOpCpImm3 }

// instOpCpImm3: T4 — internal settle.
func (er *OpsALU) instOpCpImm3(cpu *Z80) { cpu.next = er.instOpCpImm4 }

// instOpCpImm4: T5 — internal settle.
func (er *OpsALU) instOpCpImm4(cpu *Z80) { cpu.next = er.instOpCpImm5 }

// instOpCpImm5: T6 — internal settle, end of the CP immediate chain.
func (er *OpsALU) instOpCpImm5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpCpHL1: T2 — read memory at (HL) and execute CP (HL) (7T total).
func (er *OpsALU) instOpCpHL1(cpu *Z80) {
	src := cpu.ALUSource(6, false)
	er.aluCp(cpu, src)
	cpu.next = er.instOpCpHL2
}

// instOpCpHL2: T3 — internal settle.
func (er *OpsALU) instOpCpHL2(cpu *Z80) { cpu.next = er.instOpCpHL3 }

// instOpCpHL3: T4 — internal settle.
func (er *OpsALU) instOpCpHL3(cpu *Z80) { cpu.next = er.instOpCpHL4 }

// instOpCpHL4: T5 — internal settle.
func (er *OpsALU) instOpCpHL4(cpu *Z80) { cpu.next = er.instOpCpHL5 }

// instOpCpHL5: T6 — internal settle, end of the CP (HL) chain.
func (er *OpsALU) instOpCpHL5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// instOpCpHLIdx1: T2 — fetch the displacement, form the (IX+d)/(IY+d)
// effective address, read memory and execute CP (IX+d) (19T total).
func (er *OpsALU) instOpCpHLIdx1(cpu *Z80) {
	cpu.DispByte() // compute effAddr from displacement
	src := cpu.ReadEffHL()
	er.aluCp(cpu, src)
	cpu.next = er.instOpCpHLIdx2
}

// instOpCpHLIdx2: T3 — internal settle.
func (er *OpsALU) instOpCpHLIdx2(cpu *Z80) { cpu.next = er.instOpCpHLIdx3 }

// instOpCpHLIdx3: T4 — internal settle.
func (er *OpsALU) instOpCpHLIdx3(cpu *Z80) { cpu.next = er.instOpCpHLIdx4 }

// instOpCpHLIdx4: T5 — internal settle.
func (er *OpsALU) instOpCpHLIdx4(cpu *Z80) { cpu.next = er.instOpCpHLIdx5 }

// instOpCpHLIdx5: T6 — internal settle.
func (er *OpsALU) instOpCpHLIdx5(cpu *Z80) { cpu.next = er.instOpCpHLIdx6 }

// instOpCpHLIdx6: T7 — internal settle.
func (er *OpsALU) instOpCpHLIdx6(cpu *Z80) { cpu.next = er.instOpCpHLIdx7 }

// instOpCpHLIdx7: T8 — internal settle.
func (er *OpsALU) instOpCpHLIdx7(cpu *Z80) { cpu.next = er.instOpCpHLIdx8 }

// instOpCpHLIdx8: T9 — internal settle.
func (er *OpsALU) instOpCpHLIdx8(cpu *Z80) { cpu.next = er.instOpCpHLIdx9 }

// instOpCpHLIdx9: T10 — internal settle.
func (er *OpsALU) instOpCpHLIdx9(cpu *Z80) { cpu.next = er.instOpCpHLIdx10 }

// instOpCpHLIdx10: T11 — internal settle.
func (er *OpsALU) instOpCpHLIdx10(cpu *Z80) { cpu.next = er.instOpCpHLIdx11 }

// instOpCpHLIdx11: T12 — internal settle.
func (er *OpsALU) instOpCpHLIdx11(cpu *Z80) { cpu.next = er.instOpCpHLIdx12 }

// instOpCpHLIdx12: T13 — internal settle.
func (er *OpsALU) instOpCpHLIdx12(cpu *Z80) { cpu.next = er.instOpCpHLIdx13 }

// instOpCpHLIdx13: T14 — internal settle, end of the CP indexed chain.
func (er *OpsALU) instOpCpHLIdx13(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }
