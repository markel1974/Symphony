package z80

// OpsArithmetics groups arithmetic operation behavior for the emulator control flow.
type OpsArithmetics struct {
	cu *ControlUnit

	// ADC/SBC HL,rr micro-op temporary state
	adcSrc     uint16 // source register value for ADC/SBC HL
	adcCarryIn uint32 // carry-in for ADC/SBC HL
	adcOldHL   uint16 // old HL value before ADC/SBC
	adcRes     uint16 // result of ADC/SBC operation
	adcCarry   bool   // carry flag from ADC/SBC
	adcHalf    bool   // half-carry flag from ADC/SBC
	adcOvf     bool   // overflow flag from ADC/SBC
}

// NewOpsArithmetics creates an OpsArithmetics instance bound to the provided control unit.
func NewOpsArithmetics(cu *ControlUnit) *OpsArithmetics {
	return &OpsArithmetics{
		cu: cu,
	}
}

// incReg performs an INC 8-bit register operation:
// reads the operand, increments, writes back, updates flags (N=0).
// reg: 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=(HL), 7=A.
// Returns the old value.
func (er *OpsArithmetics) incReg(cpu *Z80, reg uint8) uint8 {
	var val uint8
	switch reg {
	case 0: // B
		val = uint8(cpu.bc >> 8)
		cpu.bc = cpu.bc&0xFF | uint16(val+1)<<8
	case 1: // C
		val = uint8(cpu.bc)
		cpu.bc = cpu.bc&0xFF00 | uint16(val+1)
	case 2: // D
		val = uint8(cpu.de >> 8)
		cpu.de = cpu.de&0xFF | uint16(val+1)<<8
	case 3: // E
		val = uint8(cpu.de)
		cpu.de = cpu.de&0xFF00 | uint16(val+1)
	case 4: // H — with index prefix, access IX/IY high byte with writeback
		var base uint16
		if cpu.indexPrefix == 0xDD {
			base = cpu.ix
		} else if cpu.indexPrefix == 0xFD {
			base = cpu.iy
		} else {
			base = cpu.hl
		}
		val = uint8(base >> 8)
		if cpu.indexPrefix == 0xDD {
			cpu.ix = cpu.ix&0xFF | uint16(val+1)<<8
		} else if cpu.indexPrefix == 0xFD {
			cpu.iy = cpu.iy&0xFF | uint16(val+1)<<8
		} else {
			cpu.hl = cpu.hl&0xFF | uint16(val+1)<<8
		}
	case 5: // L — with index prefix, access IX/IY low byte with writeback
		var base uint16
		if cpu.indexPrefix == 0xDD {
			base = cpu.ix
		} else if cpu.indexPrefix == 0xFD {
			base = cpu.iy
		} else {
			base = cpu.hl
		}
		val = uint8(base)
		if cpu.indexPrefix == 0xDD {
			cpu.ix = cpu.ix&0xFF00 | uint16(val+1)
		} else if cpu.indexPrefix == 0xFD {
			cpu.iy = cpu.iy&0xFF00 | uint16(val+1)
		} else {
			cpu.hl = cpu.hl&0xFF00 | uint16(val+1)
		}
	case 6: // (HL) — use EffHL for index prefix support
		val = cpu.ReadEffHL()
		cpu.WriteEffHL(val + 1)
	case 7: // A
		val = cpu.a
		cpu.a = val + 1
	}

	// Flags for INC: N=0, H from bit4 carry, Z/S/P/V from result
	result := val + 1
	half := (val & 0x0F) == 0x0F
	ovf := val == 0x7F
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, ovf)
	cpu.SetXY(result)
	return val
}

// decReg performs a DEC 8-bit register operation:
// reads the operand, decrements, writes back, updates flags (N=1).
// reg: 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=(HL), 7=A.
// Returns the old value.
func (er *OpsArithmetics) decReg(cpu *Z80, reg uint8) uint8 {
	var val uint8
	switch reg {
	case 0: // B
		val = uint8(cpu.bc >> 8)
		cpu.bc = cpu.bc&0xFF | uint16(val-1)<<8
	case 1: // C
		val = uint8(cpu.bc)
		cpu.bc = cpu.bc&0xFF00 | uint16(val-1)
	case 2: // D
		val = uint8(cpu.de >> 8)
		cpu.de = cpu.de&0xFF | uint16(val-1)<<8
	case 3: // E
		val = uint8(cpu.de)
		cpu.de = cpu.de&0xFF00 | uint16(val-1)
	case 4: // H — with index prefix, access IX/IY high byte with writeback
		var base uint16
		if cpu.indexPrefix == 0xDD {
			base = cpu.ix
		} else if cpu.indexPrefix == 0xFD {
			base = cpu.iy
		} else {
			base = cpu.hl
		}
		val = uint8(base >> 8)
		if cpu.indexPrefix == 0xDD {
			cpu.ix = cpu.ix&0xFF | uint16(val-1)<<8
		} else if cpu.indexPrefix == 0xFD {
			cpu.iy = cpu.iy&0xFF | uint16(val-1)<<8
		} else {
			cpu.hl = cpu.hl&0xFF | uint16(val-1)<<8
		}
	case 5: // L — with index prefix, access IX/IY low byte with writeback
		var base uint16
		if cpu.indexPrefix == 0xDD {
			base = cpu.ix
		} else if cpu.indexPrefix == 0xFD {
			base = cpu.iy
		} else {
			base = cpu.hl
		}
		val = uint8(base)
		if cpu.indexPrefix == 0xDD {
			cpu.ix = cpu.ix&0xFF00 | uint16(val-1)
		} else if cpu.indexPrefix == 0xFD {
			cpu.iy = cpu.iy&0xFF00 | uint16(val-1)
		} else {
			cpu.hl = cpu.hl&0xFF00 | uint16(val-1)
		}
	case 6: // (HL) — use EffHL for index prefix support
		val = cpu.ReadEffHL()
		cpu.WriteEffHL(val - 1)
	case 7: // A
		val = cpu.a
		cpu.a = val - 1
	}

	// Flags for DEC: N=1, H from bit4 borrow, Z/S/P/V from result
	result := val - 1
	half := (val & 0x0F) == 0x00
	ovf := val == 0x80
	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, ovf)
	cpu.SetXY(result)
	return val
}

// ---- INC r (register increment) ----
// INC r (reg-reg) = 4T totali: INI(1) + entry(1) + T2Chain0(2 micro-op private)
// INC (HL) = 11T totali: INI(1) + entry(1) + T9Chain0(9 micro-op private)

// OpINC performs the register increment: INC r (4 reg-reg, 11 with (HL)).
// Public entry point: dispatches to the appropriate micro-chain.
func (er *OpsArithmetics) OpINC(cpu *Z80) {
	r := cpu.opReg
	// opReg encoding: 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=(HL), 7=A
	var val uint8
	if r == 6 {
		val = cpu.ReadEffHL()
	} else if r == 7 {
		val = cpu.GetA()
	} else {
		val = cpu.GetByteReg(r)
	}

	result := cpu.IncDecFlags(val, true)

	if r == 6 {
		cpu.WriteEffHL(result)
		cpu.next = er.microOpINCHLD1 // 11T total: 9 micro-op private
	} else if r == 7 {
		cpu.SetA(result)
		cpu.next = er.microOpINCRegD1 // 4T total: 2 micro-op private
	} else {
		cpu.SetByteReg(r, result)
		cpu.next = er.microOpINCRegD1 // 4T total: 2 micro-op private
	}
}

// microOpINCRegD1: D1 (T3) — first micro-op of T2 chain.
func (er *OpsArithmetics) microOpINCRegD1(cpu *Z80) {
	cpu.next = er.microOpINCRegD2
}

// microOpINCRegD2: D2 (T4) — second micro-op of T2 chain, return to dispatcher.
func (er *OpsArithmetics) microOpINCRegD2(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// microOpINCHLD1: D1 (T3) — first micro-op of T9 chain.
func (er *OpsArithmetics) microOpINCHLD1(cpu *Z80) {
	cpu.next = er.microOpINCHLD2
}

// microOpINCHLD2: D2 (T4) — second micro-op of T9 chain.
func (er *OpsArithmetics) microOpINCHLD2(cpu *Z80) {
	cpu.next = er.microOpINCHLD3
}

// microOpINCHLD3: D3 (T5) — third micro-op of T9 chain.
func (er *OpsArithmetics) microOpINCHLD3(cpu *Z80) {
	cpu.next = er.microOpINCHLD4
}

// microOpINCHLD4: D4 (T6) — fourth micro-op of T9 chain.
func (er *OpsArithmetics) microOpINCHLD4(cpu *Z80) {
	cpu.next = er.microOpINCHLD5
}

// microOpINCHLD5: D5 (T7) — fifth micro-op of T9 chain.
func (er *OpsArithmetics) microOpINCHLD5(cpu *Z80) {
	cpu.next = er.microOpINCHLD6
}

// microOpINCHLD6: D6 (T8) — sixth micro-op of T9 chain.
func (er *OpsArithmetics) microOpINCHLD6(cpu *Z80) {
	cpu.next = er.microOpINCHLD7
}

// microOpINCHLD7: D7 (T9) — seventh micro-op of T9 chain.
func (er *OpsArithmetics) microOpINCHLD7(cpu *Z80) {
	cpu.next = er.microOpINCHLD8
}

// microOpINCHLD8: D8 (T10) — eighth micro-op of T9 chain.
func (er *OpsArithmetics) microOpINCHLD8(cpu *Z80) {
	cpu.next = er.microOpINCHLD9
}

// microOpINCHLD9: D9 (T11) — ninth micro-op of T9 chain, return to dispatcher.
func (er *OpsArithmetics) microOpINCHLD9(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- DEC r (register decrement) ----
// DEC r (reg-reg) = 4T totali: INI(1) + entry(1) + T2Chain0(2 micro-op private)
// DEC (HL) = 11T totali: INI(1) + entry(1) + T9Chain0(9 micro-op private)

// OpDEC performs the register decrement: DEC r (4 reg-reg, 11 with (HL)).
// Public entry point: dispatches to the appropriate micro-chain.
func (er *OpsArithmetics) OpDEC(cpu *Z80) {
	r := cpu.opReg
	// opReg encoding: 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=(HL), 7=A
	var val uint8
	if r == 6 {
		val = cpu.ReadEffHL()
	} else if r == 7 {
		val = cpu.GetA()
	} else {
		val = cpu.GetByteReg(r)
	}

	result := cpu.IncDecFlags(val, false)

	if r == 6 {
		cpu.WriteEffHL(result)
		cpu.next = er.microOpDECLD1 // 11T total: 9 micro-op private
	} else if r == 7 {
		cpu.SetA(result)
		cpu.next = er.microOpDECRegD1 // 4T total: 2 micro-op private
	} else {
		cpu.SetByteReg(r, result)
		cpu.next = er.microOpDECRegD1 // 4T total: 2 micro-op private
	}
}

// microOpDECRegD1: D1 (T3) — first micro-op of T2 chain.
func (er *OpsArithmetics) microOpDECRegD1(cpu *Z80) {
	cpu.next = er.microOpDECRegD2
}

// microOpDECRegD2: D2 (T4) — second micro-op of T2 chain, return to dispatcher.
func (er *OpsArithmetics) microOpDECRegD2(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// microOpDECLD1: D1 (T3) — first micro-op of T9 chain.
func (er *OpsArithmetics) microOpDECLD1(cpu *Z80) {
	cpu.next = er.microOpDECLD2
}

// microOpDECLD2: D2 (T4) — second micro-op of T9 chain.
func (er *OpsArithmetics) microOpDECLD2(cpu *Z80) {
	cpu.next = er.microOpDECLD3
}

// microOpDECLD3: D3 (T5) — third micro-op of T9 chain.
func (er *OpsArithmetics) microOpDECLD3(cpu *Z80) {
	cpu.next = er.microOpDECLD4
}

// microOpDECLD4: D4 (T6) — fourth micro-op of T9 chain.
func (er *OpsArithmetics) microOpDECLD4(cpu *Z80) {
	cpu.next = er.microOpDECLD5
}

// microOpDECLD5: D5 (T7) — fifth micro-op of T9 chain.
func (er *OpsArithmetics) microOpDECLD5(cpu *Z80) {
	cpu.next = er.microOpDECLD6
}

// microOpDECLD6: D6 (T8) — sixth micro-op of T9 chain.
func (er *OpsArithmetics) microOpDECLD6(cpu *Z80) {
	cpu.next = er.microOpDECLD7
}

// microOpDECLD7: D7 (T9) — seventh micro-op of T9 chain.
func (er *OpsArithmetics) microOpDECLD7(cpu *Z80) {
	cpu.next = er.microOpDECLD8
}

// microOpDECLD8: D8 (T10) — eighth micro-op of T9 chain.
func (er *OpsArithmetics) microOpDECLD8(cpu *Z80) {
	cpu.next = er.microOpDECLD9
}

// microOpDECLD9: D9 (T11) — ninth micro-op of T9 chain, return to dispatcher.
func (er *OpsArithmetics) microOpDECLD9(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- INC/DEC 16-bit (register pair increment/decrement) ----
// INC/DEC 16-bit = 6T totali: INI(1) + entry(1) + 4 micro-op private

// OpINC16 implements INC rr (16-bit increment).
// 6 T-states total: INI(1) + entry(1) + 4 micro-op private.
func (er *OpsArithmetics) OpINC16(cpu *Z80) {
	op := cpu.GetOpReg()
	// Perform the increment immediately (like the original code)
	switch op {
	case 0x03: // INC BC
		cpu.bc++
	case 0x13: // INC DE
		cpu.de++
	case 0x23: // INC HL / INC IX / INC IY
		if cpu.indexPrefix != 0 {
			cpu.IncIndex()
		} else {
			cpu.hl++
		}
	case 0x33: // INC SP
		cpu.sp++
	}

	cpu.next = er.microOpINC16D1 // 6T total: 4 micro-op private
}

// microOpINC16D1: D1 (T3) — fetch phase (noop).
func (er *OpsArithmetics) microOpINC16D1(cpu *Z80) {
	cpu.next = er.microOpINC16D2
}

// microOpINC16D2: D2 (T4) — fetch phase (noop).
func (er *OpsArithmetics) microOpINC16D2(cpu *Z80) {
	cpu.next = er.microOpINC16D3
}

// microOpINC16D3: D3 (T5) — fetch phase (noop).
func (er *OpsArithmetics) microOpINC16D3(cpu *Z80) {
	cpu.next = er.microOpINC16D4
}

// microOpINC16D4: D4 (T6) — return to dispatcher.
func (er *OpsArithmetics) microOpINC16D4(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// OpDEC16 implements DEC rr (16-bit decrement).
// 6 T-states total: INI(1) + entry(1) + 4 micro-op private.
func (er *OpsArithmetics) OpDEC16(cpu *Z80) {
	op := cpu.GetOpReg()
	// Perform the decrement immediately (like the original code)
	switch op {
	case 0x0B: // DEC BC
		cpu.bc--
	case 0x1B: // DEC DE
		cpu.de--
	case 0x2B: // DEC HL / DEC IX / DEC IY
		if cpu.indexPrefix != 0 {
			cpu.DecIndex()
		} else {
			cpu.hl--
		}
	case 0x3B: // DEC SP
		cpu.sp--
	}

	cpu.next = er.microOpDEC16D1 // 6T total: 4 micro-op private
}

// microOpDEC16D1: D1 (T3) — fetch phase (noop).
func (er *OpsArithmetics) microOpDEC16D1(cpu *Z80) {
	cpu.next = er.microOpDEC16D2
}

// microOpDEC16D2: D2 (T4) — fetch phase (noop).
func (er *OpsArithmetics) microOpDEC16D2(cpu *Z80) {
	cpu.next = er.microOpDEC16D3
}

// microOpDEC16D3: D3 (T5) — fetch phase (noop).
func (er *OpsArithmetics) microOpDEC16D3(cpu *Z80) {
	cpu.next = er.microOpDEC16D4
}

// microOpDEC16D4: D4 (T6) — return to dispatcher.
func (er *OpsArithmetics) microOpDEC16D4(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- ADC HL,rr / SBC HL,rr (16-bit add/subtract with carry) ----
// ADC HL / SBC HL = 15T totali: INI(1) + entry(1) + 13 micro-op private

// OpADCHL implements ADC HL,rr (16-bit add with carry).
// 15 T-states total: INI(1) + entry(1) + 13 micro-op private.
func (er *OpsArithmetics) OpADCHL(cpu *Z80) {
	op := cpu.GetOpReg()
	// Select source register based on op bits
	var src uint16
	switch (op >> 4) & 0x03 {
	case 0: // BC
		src = cpu.bc
	case 1: // DE
		src = cpu.de
	case 2: // HL / IX / IY (with prefix)
		src = cpu.EffHL()
	case 3: // SP
		src = cpu.sp
	}
	er.adcSrc = src // Save for micro-op chain

	cpu.next = er.microOpADCHLD1 // 15T total: 13 micro-op private
}

// microOpADCHLD1: D1 (T3) — fetch phase (noop, simulate operand fetch).
func (er *OpsArithmetics) microOpADCHLD1(cpu *Z80) {
	cpu.next = er.microOpADCHLD2
}

// microOpADCHLD2: D2 (T4) — fetch phase (noop).
func (er *OpsArithmetics) microOpADCHLD2(cpu *Z80) {
	cpu.next = er.microOpADCHLD3
}

// microOpADCHLD3: D3 (T5) — fetch phase (noop).
func (er *OpsArithmetics) microOpADCHLD3(cpu *Z80) {
	cpu.next = er.microOpADCHLD4
}

// microOpADCHLD4: D4 (T6) — load carry-in and old HL, compute WZ.
func (er *OpsArithmetics) microOpADCHLD4(cpu *Z80) {
	carryIn := uint32(0)
	if cpu.FlagIsSet(FLAG_C) {
		carryIn = 1
	}
	er.adcCarryIn = carryIn
	er.adcOldHL = cpu.EffHL() // With DD/FD prefix operate on IX/IY
	cpu.wz = er.adcOldHL + 1  // MEMPTR rule: WZ = HL + 1
	cpu.next = er.microOpADCHLD5
}

// microOpADCHLD5: D5 (T7) — compute result, carry, half-carry, overflow.
func (er *OpsArithmetics) microOpADCHLD5(cpu *Z80) {
	v := er.adcSrc
	oldHL := er.adcOldHL
	carryIn := er.adcCarryIn
	res := uint32(oldHL) + uint32(v) + carryIn
	carry := res > 0xFFFF
	half := (oldHL&0x0FFF)+(v&0x0FFF)+uint16(carryIn) > 0x0FFF
	ovf := (^(oldHL ^ v) & (oldHL ^ uint16(res)) & 0x8000) != 0
	er.adcRes = uint16(res)
	er.adcCarry = carry
	er.adcHalf = half
	er.adcOvf = ovf
	cpu.next = er.microOpADCHLD6
}

// microOpADCHLD6: D6 (T8) — noop (execution completed).
func (er *OpsArithmetics) microOpADCHLD6(cpu *Z80) {
	cpu.next = er.microOpADCHLD7
}

// microOpADCHLD7: D7 (T9) — noop.
func (er *OpsArithmetics) microOpADCHLD7(cpu *Z80) {
	cpu.next = er.microOpADCHLD8
}

// microOpADCHLD8: D8 (T10) — noop.
func (er *OpsArithmetics) microOpADCHLD8(cpu *Z80) {
	cpu.next = er.microOpADCHLD9
}

// microOpADCHLD9: D9 (T11) — noop.
func (er *OpsArithmetics) microOpADCHLD9(cpu *Z80) {
	cpu.next = er.microOpADCHLD10
}

// microOpADCHLD10: D10 (T12) — write-back result to HL/IX/IY.
func (er *OpsArithmetics) microOpADCHLD10(cpu *Z80) {
	cpu.SetEffHL(er.adcRes)
	cpu.next = er.microOpADCHLD11
}

// microOpADCHLD11: D11 (T13) — set flags N, P/V, H, C.
func (er *OpsArithmetics) microOpADCHLD11(cpu *Z80) {
	cpu.SetFlagValue(FLAG_N, false) // ADC: N=0
	cpu.SetFlagValue(FLAG_P, er.adcOvf)
	cpu.SetFlagValue(FLAG_H, er.adcHalf)
	cpu.SetFlagValue(FLAG_C, er.adcCarry)
	cpu.next = er.microOpADCHLD12
}

// microOpADCHLD12: D12 (T14) — set flags X, Y.
func (er *OpsArithmetics) microOpADCHLD12(cpu *Z80) {
	hl := cpu.EffHL()
	cpu.SetFlagValue(FLAG_X, hl&0x0800 != 0)
	cpu.SetFlagValue(FLAG_Y, hl&0x2000 != 0)
	cpu.next = er.microOpADCHLD13
}

// microOpADCHLD13: D13 (T15) — set flags Z, S, return to dispatcher.
func (er *OpsArithmetics) microOpADCHLD13(cpu *Z80) {
	hl := cpu.EffHL()
	cpu.SetFlagValue(FLAG_Z, hl == 0)
	cpu.SetFlagValue(FLAG_S, hl&0x8000 != 0)
	er.cu.ReturnToDispatcher(cpu)
}

// OpSBC16 implements SBC HL,rr (16-bit subtract with carry).
// 15 T-states total: INI(1) + entry(1) + 13 micro-op private.
func (er *OpsArithmetics) OpSBC16(cpu *Z80) {
	op := cpu.GetOpReg()
	// Select source register based on op bits
	var src uint16
	switch (op >> 4) & 0x03 {
	case 0: // BC
		src = cpu.bc
	case 1: // DE
		src = cpu.de
	case 2: // HL / IX / IY (with prefix)
		src = cpu.EffHL()
	case 3: // SP
		src = cpu.sp
	}
	er.adcSrc = src // Save for micro-op chain

	cpu.next = er.microOpSBC16D1 // 15T total: 13 micro-op private
}

// microOpSBC16D1: D1 (T3) — fetch phase (noop, simulate operand fetch).
func (er *OpsArithmetics) microOpSBC16D1(cpu *Z80) {
	cpu.next = er.microOpSBC16D2
}

// microOpSBC16D2: D2 (T4) — fetch phase (noop).
func (er *OpsArithmetics) microOpSBC16D2(cpu *Z80) {
	cpu.next = er.microOpSBC16D3
}

// microOpSBC16D3: D3 (T5) — fetch phase (noop).
func (er *OpsArithmetics) microOpSBC16D3(cpu *Z80) {
	cpu.next = er.microOpSBC16D4
}

// microOpSBC16D4: D4 (T6) — load carry-in and old HL, compute WZ.
func (er *OpsArithmetics) microOpSBC16D4(cpu *Z80) {
	carryIn := uint32(0)
	if cpu.FlagIsSet(FLAG_C) {
		carryIn = 1
	}
	er.adcCarryIn = carryIn
	er.adcOldHL = cpu.EffHL() // With DD/FD prefix operate on IX/IY
	cpu.wz = er.adcOldHL + 1  // MEMPTR rule: WZ = HL + 1
	cpu.next = er.microOpSBC16D5
}

// microOpSBC16D5: D5 (T7) — compute result, carry, half-carry, overflow.
func (er *OpsArithmetics) microOpSBC16D5(cpu *Z80) {
	v := er.adcSrc
	oldHL := er.adcOldHL
	carryIn := er.adcCarryIn
	res := uint32(oldHL) - uint32(v) - carryIn
	carry := res > 0xFFFF // borrow
	half := (oldHL & 0x0FFF) < (v&0x0FFF)+uint16(carryIn)
	ovf := ((oldHL ^ v) & (oldHL ^ uint16(res)) & 0x8000) != 0
	er.adcRes = uint16(res)
	er.adcCarry = carry
	er.adcHalf = half
	er.adcOvf = ovf
	cpu.next = er.microOpSBC16D6
}

// microOpSBC16D6: D6 (T8) — noop (execution completed).
func (er *OpsArithmetics) microOpSBC16D6(cpu *Z80) {
	cpu.next = er.microOpSBC16D7
}

// microOpSBC16D7: D7 (T9) — noop.
func (er *OpsArithmetics) microOpSBC16D7(cpu *Z80) {
	cpu.next = er.microOpSBC16D8
}

// microOpSBC16D8: D8 (T10) — noop.
func (er *OpsArithmetics) microOpSBC16D8(cpu *Z80) {
	cpu.next = er.microOpSBC16D9
}

// microOpSBC16D9: D9 (T11) — noop.
func (er *OpsArithmetics) microOpSBC16D9(cpu *Z80) {
	cpu.next = er.microOpSBC16D10
}

// microOpSBC16D10: D10 (T12) — write-back result to HL/IX/IY.
func (er *OpsArithmetics) microOpSBC16D10(cpu *Z80) {
	cpu.SetEffHL(er.adcRes)
	cpu.next = er.microOpSBC16D11
}

// microOpSBC16D11: D11 (T13) — set flags N, P/V, H, C.
func (er *OpsArithmetics) microOpSBC16D11(cpu *Z80) {
	cpu.SetFlagValue(FLAG_N, true) // SBC: N=1
	cpu.SetFlagValue(FLAG_P, er.adcOvf)
	cpu.SetFlagValue(FLAG_H, er.adcHalf)
	cpu.SetFlagValue(FLAG_C, er.adcCarry)
	cpu.next = er.microOpSBC16D12
}

// microOpSBC16D12: D12 (T14) — set flags X, Y.
func (er *OpsArithmetics) microOpSBC16D12(cpu *Z80) {
	hl := cpu.EffHL()
	cpu.SetFlagValue(FLAG_X, hl&0x0800 != 0)
	cpu.SetFlagValue(FLAG_Y, hl&0x2000 != 0)
	cpu.next = er.microOpSBC16D13
}

// microOpSBC16D13: D13 (T15) — set flags Z, S, return to dispatcher.
func (er *OpsArithmetics) microOpSBC16D13(cpu *Z80) {
	hl := cpu.EffHL()
	cpu.SetFlagValue(FLAG_Z, hl == 0)
	cpu.SetFlagValue(FLAG_S, hl&0x8000 != 0)
	er.cu.ReturnToDispatcher(cpu)
}

// ---- ADD HL,rr (16-bit add without carry) ----
// ADD HL = 11T totali: INI(1) + entry(1) + 9 micro-op private

// OpADDHL implements ADD HL,rr (16-bit add without carry).
// 11 T-states total: INI(1) + entry(1) + 9 micro-op private.
func (er *OpsArithmetics) OpADDHL(cpu *Z80) {
	op := cpu.GetOpReg()
	// Select source register based on op bits
	var src uint16
	switch (op >> 4) & 0x03 {
	case 0: // BC
		src = cpu.bc
	case 1: // DE
		src = cpu.de
	case 2: // HL / IX / IY (with prefix)
		src = cpu.EffHL()
	case 3: // SP
		src = cpu.sp
	}
	er.adcSrc = src // Save for micro-op chain

	cpu.next = er.microOpADDHLD1 // 11T total: 9 micro-op private
}

// microOpADDHLD1: D1 (T3) — fetch phase (noop, simulate operand fetch).
func (er *OpsArithmetics) microOpADDHLD1(cpu *Z80) {
	cpu.next = er.microOpADDHLD2
}

// microOpADDHLD2: D2 (T4) — fetch phase (noop).
func (er *OpsArithmetics) microOpADDHLD2(cpu *Z80) {
	cpu.next = er.microOpADDHLD3
}

// microOpADDHLD3: D3 (T5) — load base, compute WZ.
func (er *OpsArithmetics) microOpADDHLD3(cpu *Z80) {
	// With index prefix, operate on IX/IY instead of HL
	dst := &cpu.hl
	if cpu.indexPrefix != 0 {
		if cpu.indexPrefix == 0xDD {
			dst = &cpu.ix
		} else if cpu.indexPrefix == 0xFD {
			dst = &cpu.iy
		}
	}
	base := *dst
	cpu.wz = base + 1 // MEMPTR rule: WZ = base + 1
	er.adcOldHL = base
	cpu.next = er.microOpADDHLD4
}

// microOpADDHLD4: D4 (T6) — compute result, carry, half-carry.
func (er *OpsArithmetics) microOpADDHLD4(cpu *Z80) {
	v := er.adcSrc
	base := er.adcOldHL
	result := uint32(base) + uint32(v)
	carry := result > 0xFFFF
	half := (base&0x0FFF)+(v&0x0FFF) > 0x0FFF
	er.adcRes = uint16(result)
	er.adcCarry = carry
	er.adcHalf = half
	cpu.next = er.microOpADDHLD5
}

// microOpADDHLD5: D5 (T7) — write-back result.
func (er *OpsArithmetics) microOpADDHLD5(cpu *Z80) {
	// With index prefix, write back to IX/IY
	dst := &cpu.hl
	if cpu.indexPrefix != 0 {
		if cpu.indexPrefix == 0xDD {
			dst = &cpu.ix
		} else if cpu.indexPrefix == 0xFD {
			dst = &cpu.iy
		}
	}
	*dst = er.adcRes
	cpu.next = er.microOpADDHLD6
}

// microOpADDHLD6: D6 (T8) — set flags C, H, reset N.
func (er *OpsArithmetics) microOpADDHLD6(cpu *Z80) {
	cpu.SetFlagValue(FLAG_C, er.adcCarry)
	cpu.SetFlagValue(FLAG_H, er.adcHalf)
	cpu.ResetFlag(FLAG_N) // ADD HL clears N flag
	cpu.next = er.microOpADDHLD7
}

// microOpADDHLD7: D7 (T9) — set flags X, Y from result high byte.
func (er *OpsArithmetics) microOpADDHLD7(cpu *Z80) {
	cpu.SetXY(uint8(er.adcRes >> 8))
	cpu.next = er.microOpADDHLD8
}

// microOpADDHLD8: D8 (T10) — noop (flags already set).
func (er *OpsArithmetics) microOpADDHLD8(cpu *Z80) {
	cpu.next = er.microOpADDHLD9
}

// microOpADDHLD9: D9 (T11) — return to dispatcher.
func (er *OpsArithmetics) microOpADDHLD9(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// OpINC8Reg implements INC r (4 T-states).
func (er *OpsArithmetics) OpINC8Reg(cpu *Z80) {
	cpu.next = er.microOpINC8RegD1 // 4T total: 2 micro-op private
}

// microOpINC8RegD1: D1 (T3) — first micro-op of T2 chain: read + inc + write + flags.
func (er *OpsArithmetics) microOpINC8RegD1(cpu *Z80) {
	reg := (cpu.opReg >> 3) & 0x07
	er.incReg(cpu, reg)
	cpu.next = er.microOpINC8RegD2
}

// microOpINC8RegD2: D2 (T4) — second micro-op of T2 chain, return to dispatcher.
func (er *OpsArithmetics) microOpINC8RegD2(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// OpDEC8Reg implements DEC r (4 T-states).
func (er *OpsArithmetics) OpDEC8Reg(cpu *Z80) {
	cpu.next = er.microOpDEC8RegD1 // 4T total: 2 micro-op private
}

// microOpDEC8RegD1: D1 (T3) — first micro-op of T2 chain: read + dec + write + flags.
func (er *OpsArithmetics) microOpDEC8RegD1(cpu *Z80) {
	reg := (cpu.opReg >> 3) & 0x07
	er.decReg(cpu, reg)
	cpu.next = er.microOpDEC8RegD2
}

// microOpDEC8RegD2: D2 (T4) — second micro-op of T2 chain, return to dispatcher.
func (er *OpsArithmetics) microOpDEC8RegD2(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// OpINC8HL implements INC (HL) (11 T-states; 23 with DD/FD prefix).
func (er *OpsArithmetics) OpINC8HL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.DispByte() // Compute effAddr from displacement
	}
	er.incReg(cpu, 6)
	if cpu.indexPrefix != 0 {
		cpu.next = er.microOpINC8HLPrefD1 // 23T total: 4 prefix + 1 INI + 1 entry + 17 micro-op private
	} else {
		cpu.next = er.microOpINC8HLD1 // 11T total: 9 micro-op private
	}
}

// microOpINC8HLD1: D1 (T3) — first micro-op of T9 chain.
func (er *OpsArithmetics) microOpINC8HLD1(cpu *Z80) {
	cpu.next = er.microOpINC8HLD2
}

// microOpINC8HLD2: D2 (T4) — second micro-op of T9 chain.
func (er *OpsArithmetics) microOpINC8HLD2(cpu *Z80) {
	cpu.next = er.microOpINC8HLD3
}

// microOpINC8HLD3: D3 (T5) — third micro-op of T9 chain.
func (er *OpsArithmetics) microOpINC8HLD3(cpu *Z80) {
	cpu.next = er.microOpINC8HLD4
}

// microOpINC8HLD4: D4 (T6) — fourth micro-op of T9 chain.
func (er *OpsArithmetics) microOpINC8HLD4(cpu *Z80) {
	cpu.next = er.microOpINC8HLD5
}

// microOpINC8HLD5: D5 (T7) — fifth micro-op of T9 chain.
func (er *OpsArithmetics) microOpINC8HLD5(cpu *Z80) {
	cpu.next = er.microOpINC8HLD6
}

// microOpINC8HLD6: D6 (T8) — sixth micro-op of T9 chain.
func (er *OpsArithmetics) microOpINC8HLD6(cpu *Z80) {
	cpu.next = er.microOpINC8HLD7
}

// microOpINC8HLD7: D7 (T9) — seventh micro-op of T9 chain.
func (er *OpsArithmetics) microOpINC8HLD7(cpu *Z80) {
	cpu.next = er.microOpINC8HLD8
}

// microOpINC8HLD8: D8 (T10) — eighth micro-op of T9 chain.
func (er *OpsArithmetics) microOpINC8HLD8(cpu *Z80) {
	cpu.next = er.microOpINC8HLD9
}

// microOpINC8HLD9: D9 (T11) — ninth micro-op of T9 chain, return to dispatcher.
func (er *OpsArithmetics) microOpINC8HLD9(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// microOpINC8HLPrefD1: D1 (T3) — first micro-op of T17 chain (with prefix).
func (er *OpsArithmetics) microOpINC8HLPrefD1(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD2
}

// microOpINC8HLPrefD2: D2 (T4) — second micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD2(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD3
}

// microOpINC8HLPrefD3: D3 (T5) — third micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD3(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD4
}

// microOpINC8HLPrefD4: D4 (T6) — fourth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD4(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD5
}

// microOpINC8HLPrefD5: D5 (T7) — fifth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD5(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD6
}

// microOpINC8HLPrefD6: D6 (T8) — sixth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD6(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD7
}

// microOpINC8HLPrefD7: D7 (T9) — seventh micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD7(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD8
}

// microOpINC8HLPrefD8: D8 (T10) — eighth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD8(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD9
}

// microOpINC8HLPrefD9: D9 (T11) — ninth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD9(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD10
}

// microOpINC8HLPrefD10: D10 (T12) — tenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD10(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD11
}

// microOpINC8HLPrefD11: D11 (T13) — eleventh micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD11(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD12
}

// microOpINC8HLPrefD12: D12 (T14) — twelfth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD12(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD13
}

// microOpINC8HLPrefD13: D13 (T15) — thirteenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD13(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD14
}

// microOpINC8HLPrefD14: D14 (T16) — fourteenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD14(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD15
}

// microOpINC8HLPrefD15: D15 (T17) — fifteenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD15(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD16
}

// microOpINC8HLPrefD16: D16 (T18) — sixteenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD16(cpu *Z80) {
	cpu.next = er.microOpINC8HLPrefD17
}

// microOpINC8HLPrefD17: D17 (T19) — seventeenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpINC8HLPrefD17(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// OpDEC8HL implements DEC (HL) (11 T-states; 23 with DD/FD prefix).
func (er *OpsArithmetics) OpDEC8HL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.DispByte() // Compute effAddr from displacement
	}
	er.decReg(cpu, 6)
	if cpu.indexPrefix != 0 {
		cpu.next = er.microOpDEC8HLPrefD1 // 23T total: 4 prefix + 1 INI + 1 entry + 17 micro-op private
	} else {
		cpu.next = er.microOpDEC8HLD1 // 11T total: 9 micro-op private
	}
}

// microOpDEC8HLD1: D1 (T3) — first micro-op of T9 chain.
func (er *OpsArithmetics) microOpDEC8HLD1(cpu *Z80) {
	cpu.next = er.microOpDEC8HLD2
}

// microOpDEC8HLD2: D2 (T4) — second micro-op of T9 chain.
func (er *OpsArithmetics) microOpDEC8HLD2(cpu *Z80) {
	cpu.next = er.microOpDEC8HLD3
}

// microOpDEC8HLD3: D3 (T5) — third micro-op of T9 chain.
func (er *OpsArithmetics) microOpDEC8HLD3(cpu *Z80) {
	cpu.next = er.microOpDEC8HLD4
}

// microOpDEC8HLD4: D4 (T6) — fourth micro-op of T9 chain.
func (er *OpsArithmetics) microOpDEC8HLD4(cpu *Z80) {
	cpu.next = er.microOpDEC8HLD5
}

// microOpDEC8HLD5: D5 (T7) — fifth micro-op of T9 chain.
func (er *OpsArithmetics) microOpDEC8HLD5(cpu *Z80) {
	cpu.next = er.microOpDEC8HLD6
}

// microOpDEC8HLD6: D6 (T8) — sixth micro-op of T9 chain.
func (er *OpsArithmetics) microOpDEC8HLD6(cpu *Z80) {
	cpu.next = er.microOpDEC8HLD7
}

// microOpDEC8HLD7: D7 (T9) — seventh micro-op of T9 chain.
func (er *OpsArithmetics) microOpDEC8HLD7(cpu *Z80) {
	cpu.next = er.microOpDEC8HLD8
}

// microOpDEC8HLD8: D8 (T10) — eighth micro-op of T9 chain.
func (er *OpsArithmetics) microOpDEC8HLD8(cpu *Z80) {
	cpu.next = er.microOpDEC8HLD9
}

// microOpDEC8HLD9: D9 (T11) — ninth micro-op of T9 chain, return to dispatcher.
func (er *OpsArithmetics) microOpDEC8HLD9(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// microOpDEC8HLPrefD1: D1 (T3) — first micro-op of T17 chain (with prefix).
func (er *OpsArithmetics) microOpDEC8HLPrefD1(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD2
}

// microOpDEC8HLPrefD2: D2 (T4) — second micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD2(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD3
}

// microOpDEC8HLPrefD3: D3 (T5) — third micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD3(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD4
}

// microOpDEC8HLPrefD4: D4 (T6) — fourth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD4(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD5
}

// microOpDEC8HLPrefD5: D5 (T7) — fifth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD5(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD6
}

// microOpDEC8HLPrefD6: D6 (T8) — sixth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD6(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD7
}

// microOpDEC8HLPrefD7: D7 (T9) — seventh micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD7(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD8
}

// microOpDEC8HLPrefD8: D8 (T10) — eighth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD8(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD9
}

// microOpDEC8HLPrefD9: D9 (T11) — ninth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD9(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD10
}

// microOpDEC8HLPrefD10: D10 (T12) — tenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD10(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD11
}

// microOpDEC8HLPrefD11: D11 (T13) — eleventh micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD11(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD12
}

// microOpDEC8HLPrefD12: D12 (T14) — twelfth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD12(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD13
}

// microOpDEC8HLPrefD13: D13 (T15) — thirteenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD13(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD14
}

// microOpDEC8HLPrefD14: D14 (T16) — fourteenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD14(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD15
}

// microOpDEC8HLPrefD15: D15 (T17) — fifteenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD15(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD16
}

// microOpDEC8HLPrefD16: D16 (T18) — sixteenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD16(cpu *Z80) {
	cpu.next = er.microOpDEC8HLPrefD17
}

// microOpDEC8HLPrefD17: D17 (T19) — seventeenth micro-op of T17 chain.
func (er *OpsArithmetics) microOpDEC8HLPrefD17(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}
