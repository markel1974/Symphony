package z80

// This file contains handlers for rotate/shift instructions, CB-prefix bit
// operations (BIT/RES/SET), the ED-prefix special instructions and the
// accumulator shift/rotate group.

// instRLCA rotates the accumulator left one bit; carry takes the old bit 7.
func (cpu *Z80) instRLCA(_ *Instruction) {
	c := cpu.GetA() >> 7
	cpu.SetA(cpu.GetA()<<1 | c)
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_C, c != 0)
	// X/Y flags follow bits 3 and 1 of the result.
	cpu.SetFlagValue(FLAG_X, cpu.GetA()&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, cpu.GetA()&0x02 != 0)
}

// instRRCA rotates the accumulator right one bit.
func (cpu *Z80) instRRCA(_ *Instruction) {
	c := cpu.GetA() & 0x01
	cpu.SetA((cpu.GetA()>>1 | c<<7) & 0xFF)
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_C, c != 0)
	cpu.SetFlagValue(FLAG_X, cpu.GetA()&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, cpu.GetA()&0x02 != 0)
}

// instRLA rotates the accumulator left through the carry flag.
func (cpu *Z80) instRLA(_ *Instruction) {
	oldC := uint16(0)
	if cpu.FlagIsSet(FLAG_C) {
		oldC = 1
	}
	newC := cpu.GetA() >> 7
	cpu.SetA(cpu.GetA()<<1 | uint8(oldC))
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_C, newC != 0)
}

// instRRA rotates the accumulator right through the carry flag.
func (cpu *Z80) instRRA(_ *Instruction) {
	oldC := uint8(0)
	if cpu.FlagIsSet(FLAG_C) {
		oldC = 1
	}
	newC := cpu.GetA() & 0x01
	cpu.SetA(cpu.GetA()>>1 | oldC<<7)
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_C, newC != 0)
}

// instRLC_R rotates a register left; carry takes the old bit 7.
func (cpu *Z80) instRLC_R(inst *Instruction) {
	v := cpu.GetByteReg(uint8(inst.iTemplate.operand1))
	c := v >> 7
	v = v<<1 | c
	cpu.SetByteReg(uint8(inst.iTemplate.operand1), v)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// instRRC_R rotates a register right.
func (cpu *Z80) instRRC_R(inst *Instruction) {
	v := cpu.GetByteReg(uint8(inst.iTemplate.operand1))
	c := v & 0x01
	v = (v>>1 | c<<7) & 0xFF
	cpu.SetByteReg(uint8(inst.iTemplate.operand1), v)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// instRL_R rotates a register left through carry.
func (cpu *Z80) instRL_R(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	v := cpu.GetByteReg(idx)
	oldC := uint8(0)
	if cpu.FlagIsSet(FLAG_C) {
		oldC = 1
	}
	newC := v >> 7
	v = v<<1 | oldC
	cpu.SetByteReg(idx, v)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, newC != 0)
}

// instRR_R rotates a register right through carry.
func (cpu *Z80) instRR_R(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	v := cpu.GetByteReg(idx)
	oldC := uint8(0)
	if cpu.FlagIsSet(FLAG_C) {
		oldC = 0x80
	}
	newC := v & 0x01
	v = (v>>1 | oldC) & 0xFF
	cpu.SetByteReg(idx, v)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, newC != 0)
}

// instSLA_R shifts a register left; bit 0 is filled with zero.
func (cpu *Z80) instSLA_R(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	v := cpu.GetByteReg(idx)
	c := v >> 7
	v <<= 1
	cpu.SetByteReg(idx, v)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// instSRA_R shifts a register right; bit 7 is preserved.
func (cpu *Z80) instSRA_R(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	v := cpu.GetByteReg(idx)
	c := v & 0x01
	v = (v>>1 | v&0x80) & 0xFF
	cpu.SetByteReg(idx, v)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// instSRL_R shifts a register right; bit 7 is filled with zero.
func (cpu *Z80) instSRL_R(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	v := cpu.GetByteReg(idx)
	c := v & 0x01
	v >>= 1
	cpu.SetByteReg(idx, v)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// computeRotateFlags sets the standard logic flags after a rotate/shift.
func (cpu *Z80) computeRotateFlags(v uint8) {
	cpu.computeLogicFlags(v, false, false)
}

// instBIT_R tests bit operand2 of register operand1; Z is set when the bit is clear.
func (cpu *Z80) instBIT_R(inst *Instruction) {
	v := cpu.GetByteReg(uint8(inst.iTemplate.operand1))
	set := v&(uint8(1)<<uint8(inst.iTemplate.operand2)) != 0
	cpu.SetFlagValue(FLAG_Z, !set)
	cpu.SetFlag(FLAG_H)
	cpu.ResetFlag(FLAG_N)
	cpu.SetFlagValue(FLAG_P, !set)
}

// instBIT_MRR tests bit operand2 of the (HL) memory location.
func (cpu *Z80) instBIT_MRR(inst *Instruction) {
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	set := v&(uint8(1)<<uint8(inst.iTemplate.operand2)) != 0
	cpu.SetFlagValue(FLAG_Z, !set)
	cpu.SetFlag(FLAG_H)
	cpu.ResetFlag(FLAG_N)
	cpu.SetFlagValue(FLAG_P, !set)
	// Undocumented flags X/Y follow the source byte.
	cpu.SetFlagValue(FLAG_Y, v&0x02 != 0)
	cpu.SetFlagValue(FLAG_X, v&0x08 != 0)
}

// instRES_R clears bit operand2 of register operand1.
func (cpu *Z80) instRES_R(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	v := cpu.GetByteReg(idx) & ^(uint8(1) << uint8(inst.iTemplate.operand2))
	cpu.SetByteReg(idx, v)
}

// instSET_R sets bit operand2 of register operand1.
func (cpu *Z80) instSET_R(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	v := cpu.GetByteReg(idx) | (uint8(1) << uint8(inst.iTemplate.operand2))
	cpu.SetByteReg(idx, v)
}

// instRES_MRR clears bit operand2 at the (HL) memory location.
func (cpu *Z80) instRES_MRR(inst *Instruction) {
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	cpu.WriteMem(cpu.GetHL(), v&^(uint8(1)<<uint8(inst.iTemplate.operand2)), cpu)
}

// instSET_MRR sets bit operand2 at the (HL) memory location.
func (cpu *Z80) instSET_MRR(inst *Instruction) {
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	cpu.WriteMem(cpu.GetHL(), v|(uint8(1)<<uint8(inst.iTemplate.operand2)), cpu)
}

// The CB rotate/shift group applied to the (HL) memory location.  Each reads
// the byte, performs the operation, writes it back, and updates flags.

// instRLC_MRR rotates the (HL) byte left (through carry).
func (cpu *Z80) instRLC_MRR(inst *Instruction) {
	_ = inst
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	c := v >> 7
	v = v<<1 | c
	cpu.WriteMem(cpu.GetHL(), v, cpu)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// instRRC_MRR rotates the (HL) byte right (through carry).
func (cpu *Z80) instRRC_MRR(inst *Instruction) {
	_ = inst
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	c := v & 0x01
	v = (v>>1 | c<<7) & 0xFF
	cpu.WriteMem(cpu.GetHL(), v, cpu)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// instRL_MRR rotates the (HL) byte left through carry.
func (cpu *Z80) instRL_MRR(inst *Instruction) {
	_ = inst
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	oldC := uint8(0)
	if cpu.FlagIsSet(FLAG_C) {
		oldC = 1
	}
	c := v >> 7
	v = v<<1 | oldC
	cpu.WriteMem(cpu.GetHL(), v, cpu)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// instRR_MRR rotates the (HL) byte right through carry.
func (cpu *Z80) instRR_MRR(inst *Instruction) {
	_ = inst
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	oldC := uint8(0)
	if cpu.FlagIsSet(FLAG_C) {
		oldC = 0x80
	}
	c := v & 0x01
	v = (v>>1 | oldC) & 0xFF
	cpu.WriteMem(cpu.GetHL(), v, cpu)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// instSLA_MRR shifts the (HL) byte left arithmetically (LSB <- 0).
func (cpu *Z80) instSLA_MRR(inst *Instruction) {
	_ = inst
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	c := v >> 7
	v = v << 1
	cpu.WriteMem(cpu.GetHL(), v, cpu)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// instSRA_MRR shifts the (HL) byte right arithmetically (MSB preserved).
func (cpu *Z80) instSRA_MRR(inst *Instruction) {
	_ = inst
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	c := v & 0x01
	v = (v>>1 | v&0x80) & 0xFF
	cpu.WriteMem(cpu.GetHL(), v, cpu)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// instSRL_MRR shifts the (HL) byte right logically (MSB <- 0).
func (cpu *Z80) instSRL_MRR(inst *Instruction) {
	_ = inst
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	c := v & 0x01
	v = v >> 1
	cpu.WriteMem(cpu.GetHL(), v, cpu)
	cpu.computeLogicFlags(v, false, false)
	cpu.SetFlagValue(FLAG_C, c != 0)
}

// boolToByte converts a bool to 0/1.
func boolToByte(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

// instNEG negates the accumulator (two's complement) with subtraction flags.
func (cpu *Z80) instNEG(_ *Instruction) {
	a := cpu.GetA()
	result := uint8(0) - a
	cpu.SetA(result)
	// S/Z come from the result; H is a borrow from bit 4; C is set unless result==0.
	cpu.computeSubFlags(a, result)
	cpu.SetFlagValue(FLAG_C, result != 0)
}

// instRETI returns from an interrupt service routine and acknowledges the bus.
func (cpu *Z80) instRETI(_ *Instruction) {
	cpu.instRET(nil)
}

// instRETN returns from a nested interrupt and re-enables interrupt flops.
func (cpu *Z80) instRETN(_ *Instruction) {
	cpu.iff1 = cpu.iff2
	cpu.instRET(nil)
}

// instRLD rotates the low nibble of (HL) left through the low nibble of A.
func (cpu *Z80) instRLD(_ *Instruction) {
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	a := cpu.GetA()
	cpu.WriteMem(cpu.GetHL(), (v<<4|a>>4)&0xFF, cpu)
	cpu.SetA((a<<4 | v>>4) & 0xFF)
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.computeLogicFlags(cpu.GetA(), false, false)
}

// instRRD rotates the low nibble of (HL) right through the low nibble of A.
func (cpu *Z80) instRRD(_ *Instruction) {
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	a := cpu.GetA()
	cpu.WriteMem(cpu.GetHL(), (v>>4|a<<4)&0xFF, cpu)
	cpu.SetA((a>>4 | v<<4) & 0xFF)
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.computeLogicFlags(cpu.GetA(), false, false)
}

// ------------------- ED-prefix instructions -------------------

// instIN_R_N reads a byte from port C:(immediate) into register r.
func (cpu *Z80) instIN_R_N(inst *Instruction) {
	port := uint16(inst.immediate) | uint16(cpu.GetC())<<8
	v := cpu.bus.In(port)
	cpu.SetByteReg(uint8(inst.iTemplate.operand1), v)
	// IN r,(C) does not touch the accumulator.
	_ = v
}

// instIN_MRR reads a byte from port C into (HL) and updates flags from it.
func (cpu *Z80) instIN_MRR(inst *Instruction) {
	port := uint16(inst.immediate) | uint16(cpu.GetC())<<8
	v := cpu.bus.In(port)
	cpu.WriteMem(cpu.GetHL(), v, cpu)
	cpu.SetA(v)
	cpu.computeLogicFlags(v, false, false)
}

// instOUT_R_N writes register r to port C:(immediate).
func (cpu *Z80) instOUT_R_N(inst *Instruction) {
	port := uint16(inst.immediate) | uint16(cpu.GetC())<<8
	cpu.bus.Out(port, cpu.GetByteReg(uint8(inst.iTemplate.operand1)))
}

// instOUT_MRR writes (HL) to port C and updates flags from the value.
func (cpu *Z80) instOUT_MRR(inst *Instruction) {
	port := uint16(inst.immediate) | uint16(cpu.GetC())<<8
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	cpu.bus.Out(port, v)
	cpu.SetA(v)
	cpu.computeLogicFlags(v, false, false)
}

// instSBC_HL_RR subtracts a register pair from HL.
func (cpu *Z80) instSBC_HL_RR(inst *Instruction) {
	v := cpu.GetWordReg(uint8(inst.iTemplate.operand1))
	result, borrow := sub16WithBorrow(cpu.GetHL(), v, cpu.FlagIsSet(FLAG_C))
	cpu.SetHL(result)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlag(FLAG_N)
	cpu.SetFlagValue(FLAG_C, borrow)
	if result == 0 {
		cpu.SetFlag(FLAG_Z)
	} else {
		cpu.ResetFlag(FLAG_Z)
	}
	if result&0x8000 != 0 {
		cpu.SetFlag(FLAG_S)
	} else {
		cpu.ResetFlag(FLAG_S)
	}
}

// instADC_HL_RR adds a register pair (plus carry) to HL.
func (cpu *Z80) instADC_HL_RR(inst *Instruction) {
	v := cpu.GetWordReg(uint8(inst.iTemplate.operand1))
	c := uint16(0)
	if cpu.FlagIsSet(FLAG_C) {
		c = 1
	}
	result := cpu.GetHL() + v + c
	cpu.SetHL(result)
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_C, result > 0xFFFF)
	if uint16(result) == 0 {
		cpu.SetFlag(FLAG_Z)
	} else {
		cpu.ResetFlag(FLAG_Z)
	}
	if uint16(result)&0x8000 != 0 {
		cpu.SetFlag(FLAG_S)
	} else {
		cpu.ResetFlag(FLAG_S)
	}
}

// instLD_RR_RR_ED loads a register pair with another register pair (ED prefix version).
func (cpu *Z80) instLD_RR_RR_ED(inst *Instruction) {
	dst := uint8(inst.iTemplate.operand1)
	src := uint8(inst.iTemplate.operand2)
	cpu.SetWordReg(dst, cpu.GetWordReg(src))
}

// instLD_RR_NN_ED loads a register pair with a 16-bit immediate (ED prefix version).
func (cpu *Z80) instLD_RR_NN_ED(inst *Instruction) {
	cpu.SetWordReg(uint8(inst.iTemplate.operand1), uint16(inst.immediate))
}

// instLD_MRR_RR stores a register pair at (HL).
func (cpu *Z80) instLD_MRR_RR(inst *Instruction) {
	v := cpu.GetWordReg(uint8(inst.iTemplate.operand1))
	cpu.WriteMem(cpu.GetHL(), uint8(v), cpu)
	cpu.WriteMem(cpu.GetHL()+1, uint8(v>>8), cpu)
}

// instLD_RR_MRR loads a register pair from (HL).
func (cpu *Z80) instLD_RR_MRR(inst *Instruction) {
	lo := cpu.ReadMem(cpu.GetHL(), false, cpu)
	hi := cpu.ReadMem(cpu.GetHL()+1, false, cpu)
	cpu.SetWordReg(uint8(inst.iTemplate.operand1), uint16(lo)|uint16(hi)<<8)
}

// instINI reads port B into (HL), increments HL, decrements B.
func (cpu *Z80) instINI(_ *Instruction) {
	port := uint16(cpu.GetB())
	v := cpu.bus.In(port)
	cpu.WriteMem(cpu.GetHL(), v, cpu)
	cpu.SetHL(cpu.GetHL() + 1)
	cpu.SetB(cpu.GetB() - 1)
	cpu.ResetFlag(FLAG_N)
	if cpu.GetB() == 0 {
		cpu.SetFlag(FLAG_Z)
	} else {
		cpu.ResetFlag(FLAG_Z)
	}
}

// instIND reads port D into (HL), decrements HL and B.
func (cpu *Z80) instIND(_ *Instruction) {
	port := uint16(cpu.GetD())
	v := cpu.bus.In(port)
	cpu.WriteMem(cpu.GetHL(), v, cpu)
	cpu.SetHL(cpu.GetHL() - 1)
	cpu.SetB(cpu.GetB() - 1)
	cpu.ResetFlag(FLAG_N)
	if cpu.GetB() == 0 {
		cpu.SetFlag(FLAG_Z)
	} else {
		cpu.ResetFlag(FLAG_Z)
	}
}

// instOUTI writes (HL) to port C, increments HL, decrements B.
func (cpu *Z80) instOUTI(_ *Instruction) {
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	cpu.bus.Out(uint16(cpu.GetB()), v)
	cpu.SetHL(cpu.GetHL() + 1)
	cpu.SetB(cpu.GetB() - 1)
	cpu.ResetFlag(FLAG_N)
	if cpu.GetB() == 0 {
		cpu.SetFlag(FLAG_Z)
	} else {
		cpu.ResetFlag(FLAG_Z)
	}
}

// instOTIR writes (HL) to port B, decrements HL and B.
func (cpu *Z80) instOTIR(_ *Instruction) {
	v := cpu.ReadMem(cpu.GetHL(), false, cpu)
	cpu.bus.Out(uint16(cpu.GetC()), v)
	cpu.SetHL(cpu.GetHL() - 1)
	cpu.SetB(cpu.GetB() - 1)
	cpu.ResetFlag(FLAG_N)
	if cpu.GetB() == 0 {
		cpu.SetFlag(FLAG_Z)
	} else {
		cpu.ResetFlag(FLAG_Z)
	}
}

// instRSTn calls the fixed addresses 0x00/0x08/.../0x38; the target comes
// from the template extra field.
func (cpu *Z80) instRST(inst *Instruction) {
	target := uint16(0)
	if inst != nil && inst.iTemplate != nil {
		target = uint16(inst.iTemplate.extra)
	}
	cpu.instPush(cpu.GetPC())
	cpu.SetPC(target)
}

// sub16WithBorrow subtracts v (plus borrow) from a and reports the borrow.
func sub16WithBorrow(a, v uint16, borrow bool) (uint16, bool) {
	b := uint16(0)
	if borrow {
		b = 1
	}
	result := a - v - b
	return result, result > a // borrow iff unsigned underflow
}

// computeSubFlags sets S/Z/H/P/V/C after subtracting op2 from op1.
func (cpu *Z80) computeSubFlags(op1, op2 uint8) {
	result := op1 - op2
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_H, (op1&0x0F)-(op2&0x0F) < 0)
	cpu.SetFlagValue(FLAG_C, op1 < op2)
	cpu.SetFlagValue(FLAG_N, true)
	// Overflow: operands with different signs producing a same-sign result.
	cpu.SetFlagValue(FLAG_P, (op1^op2)&0x80 != 0 && (op1^result)&0x80 != 0)
	cpu.SetFlagValue(FLAG_X, result&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, result&0x02 != 0)
}
