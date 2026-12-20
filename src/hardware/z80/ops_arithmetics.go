package z80

// OpsArithmetics groups arithmetic operation behavior for the emulator control flow.
type OpsArithmetics struct {
	cu *ControlUnit
}

// NewOpsArithmetics creates an OpsArithmetics instance bound to the provided control unit.
func NewOpsArithmetics(cu *ControlUnit) *OpsArithmetics {
	return &OpsArithmetics{
		cu: cu,
	}
}

// InstOpINC performs the register increment: INC r (4 reg-reg, 11 with (HL)).
func (er *OpsArithmetics) InstOpINC(cpu *Z80) {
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
	} else if r == 7 {
		cpu.SetA(result)
	} else {
		cpu.SetByteReg(r, result)
	}

	if r == 6 {
		cpu.next = er.cu.GetT9Chain0() // 11 total
	} else {
		cpu.next = er.cu.GetT2Chain0() // 4 total
	}
}

// InstOpDEC performs the register decrement: DEC r (4 reg-reg, 11 with (HL)).
func (er *OpsArithmetics) InstOpDEC(cpu *Z80) {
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
	} else if r == 7 {
		cpu.SetA(result)
	} else {
		cpu.SetByteReg(r, result)
	}

	if r == 6 {
		cpu.next = er.cu.GetT9Chain0() // 11 total
	} else {
		cpu.next = er.cu.GetT2Chain0() // 4 total
	}
}

// InstOpADCHL implements ADC HL,rr (16-bit add with carry).
// 15 T-states total: INI(1) + work(1) + 13 padding.
func (er *OpsArithmetics) InstOpADCHL(cpu *Z80) {
	op := cpu.GetOpReg()
	// Select source register based on op bits
	var src uint16
	switch (op >> 4) & 0x03 {
	case 0: // BC
		src = cpu.bc
	case 1: // DE
		src = cpu.de
	case 2: // HL
		src = cpu.hl
	case 3: // SP
		src = cpu.sp
	}

	// Use verified helper
	cpu.ExecADC16(src, false) // false = ADC

	cpu.next = er.cu.GetT13Chain0()
}

// InstOpSBC16 implements SBC HL,rr (16-bit subtract with carry).
// 15 T-states total: INI(1) + work(1) + 13 padding.
func (er *OpsArithmetics) InstOpSBC16(cpu *Z80) {
	op := cpu.GetOpReg()
	// Select source register based on op bits
	var src uint16
	switch (op >> 4) & 0x03 {
	case 0: // BC
		src = cpu.bc
	case 1: // DE
		src = cpu.de
	case 2: // HL
		src = cpu.hl
	case 3: // SP
		src = cpu.sp
	}

	// Use verified helper
	cpu.ExecADC16(src, true) // true = SBC

	cpu.next = er.cu.GetT13Chain0()
}

// InstOpINC16 implements INC rr (16-bit increment).
// 6 T-states total: INI(1) + work(1) + 4 padding. With DD/FD prefix the
// prefix handler already accounts for the extra 4 T-states (1 prefix fetch +
// 3 wait states), so no extra padding is added here: INC IX = 4 (prefix) +
// 6 (INC) = 10 T-states, matching real silicon.
func (er *OpsArithmetics) InstOpINC16(cpu *Z80) {
	op := cpu.GetOpReg()
	// Determine which register pair based on opcode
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

	cpu.next = er.cu.GetT4Chain0()
}

// InstOpDEC16 implements DEC rr (16-bit decrement).
// 6 T-states total: INI(1) + work(1) + 4 padding. With DD/FD prefix the
// prefix handler already accounts for the extra 4 T-states (1 prefix fetch +
// 3 wait states), so no extra padding is added here: DEC IY = 4 (prefix) +
// 6 (DEC) = 10 T-states, matching real silicon.
func (er *OpsArithmetics) InstOpDEC16(cpu *Z80) {
	op := cpu.GetOpReg()

	// Determine which register pair based on opcode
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

	cpu.next = er.cu.GetT4Chain0()
}

// InstOpINC8Reg implements INC r (4 T-states).
func (er *OpsArithmetics) InstOpINC8Reg(cpu *Z80) {
	reg := (cpu.opReg >> 3) & 0x07
	v := cpu.IncDecFlags(cpu.GetReg8Idx(reg), true)
	cpu.SetReg8Idx(reg, v)
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpDEC8Reg implements DEC r (4 T-states).
func (er *OpsArithmetics) InstOpDEC8Reg(cpu *Z80) {
	reg := (cpu.opReg >> 3) & 0x07
	v := cpu.IncDecFlags(cpu.GetReg8Idx(reg), false)
	cpu.SetReg8Idx(reg, v)
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpINC8HL implements INC (HL) (11 T-states; 23 with DD/FD prefix).
func (er *OpsArithmetics) InstOpINC8HL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.DispByte() // Compute effAddr from displacement
	}
	v := cpu.IncReg(6, true)
	_ = v
	cpu.WriteEffHL(v)
	if cpu.indexPrefix != 0 {
		cpu.next = er.cu.GetT17Chain0() // 4 prefix + 1 INI + 1 work + 17 padding = 23T
	} else {
		cpu.next = er.cu.GetT9Chain0() // 1 INI + 1 work + 9 padding = 11T
	}
}

// InstOpDEC8HL implements DEC (HL) (11 T-states; 23 with DD/FD prefix).
func (er *OpsArithmetics) InstOpDEC8HL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.DispByte() // Compute effAddr from displacement
	}
	v := cpu.IncReg(6, false)
	_ = v
	cpu.WriteEffHL(v)
	if cpu.indexPrefix != 0 {
		cpu.next = er.cu.GetT17Chain0() // 4 prefix + 1 INI + 1 work + 17 padding = 23T
	} else {
		cpu.next = er.cu.GetT9Chain0() // 1 INI + 1 work + 9 padding = 11T
	}
}

// InstOpADDHL implements ADD HL,rr (11 T-states).
func (er *OpsArithmetics) InstOpADDHL(cpu *Z80) {
	var src uint16
	switch (cpu.opReg >> 4) & 0x03 {
	case 0:
		src = cpu.bc
	case 1:
		src = cpu.de
	case 2:
		if cpu.indexPrefix == 0xDD {
			src = cpu.ix
		} else if cpu.indexPrefix == 0xFD {
			src = cpu.iy
		} else {
			src = cpu.hl
		}
	case 3:
		src = cpu.sp
	}
	cpu.AddHL(src)
	cpu.next = er.cu.GetT9Chain0()
}
