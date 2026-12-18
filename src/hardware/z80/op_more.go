package z80

// This file contains handlers for jumps, calls, returns, ALU operations on
// registers/immediates, and miscellaneous instructions.

// instJP_JR unconditionally loads the 16-bit immediate into the PC.
func (cpu *Z80) instJP_JR(_ *Instruction) {
	cpu.SetPC(cpu.readWordAtPC())
}

// readWordAtPC reads a little-endian 16-bit value from the current PC and
// advances it by two.
func (cpu *Z80) readWordAtPC() uint16 {
	lo := cpu.ReadMem(cpu.GetPC(), false, cpu)
	hi := cpu.ReadMem(cpu.GetPC()+1, false, cpu)
	cpu.SetPC(cpu.GetPC() + 2)
	return uint16(lo) | uint16(hi)<<8
}

// instJP_C_MNN jumps to the immediate when the condition holds.
func (cpu *Z80) instJP_C_MNN(inst *Instruction) {
	if cpu.conditionHolds(uint8(inst.iTemplate.extra)) {
		cpu.SetPC(uint16(inst.immediate))
	}
}

// instJR_N performs a relative jump using the signed 8-bit immediate.
func (cpu *Z80) instJR_N(inst *Instruction) {
	offset := int8(inst.immediate)
	cpu.SetPC(cpu.GetPC() + uint16(int16(offset)))
}

// instJR_C_N performs a conditional relative jump.
func (cpu *Z80) instJR_C_N(inst *Instruction) {
	if cpu.conditionHolds(uint8(inst.iTemplate.extra)) {
		cpu.instJR_N(inst)
	}
}

// instDJNZ decrements B and jumps relatively while B != 0.
func (cpu *Z80) instDJNZ(inst *Instruction) {
	cpu.SetB(cpu.GetB() - 1)
	if cpu.GetB() != 0 {
		cpu.instJR_N(inst)
	}
}

// conditionHolds reports whether the NZ/Z/NC/C/PO/PE/P/M condition is true.
func (cpu *Z80) conditionHolds(cond uint8) bool {
	switch cond {
	case 0: // NZ
		return !cpu.FlagIsSet(FLAG_Z)
	case 1: // Z
		return cpu.FlagIsSet(FLAG_Z)
	case 2: // NC
		return !cpu.FlagIsSet(FLAG_C)
	case 3: // C
		return cpu.FlagIsSet(FLAG_C)
	case 4: // PO
		return !cpu.FlagIsSet(FLAG_P)
	case 5: // PE
		return cpu.FlagIsSet(FLAG_P)
	case 6: // P (positive)
		return !cpu.FlagIsSet(FLAG_S)
	case 7: // M (minus)
		return cpu.FlagIsSet(FLAG_S)
	}
	return false
}

// instCALL_MNN calls the 16-bit immediate, pushing the return address.
func (cpu *Z80) instCALL_MNN(_ *Instruction) {
	target := cpu.readWordAtPC()
	cpu.instPush(cpu.GetPC())
	cpu.SetPC(target)
}

// instCALL_C_MNN calls the immediate when the condition holds.
func (cpu *Z80) instCALL_C_MNN(inst *Instruction) {
	if cpu.conditionHolds(uint8(inst.iTemplate.extra)) {
		cpu.instCALL_MNN(inst)
	}
}

// instRET pops the return address from the stack.
func (cpu *Z80) instRET(_ *Instruction) {
	pc := cpu.instPop()
	cpu.SetPC(pc)
}

// instRET_C pops the return address when the condition holds.
func (cpu *Z80) instRET_C(inst *Instruction) {
	if cpu.conditionHolds(uint8(inst.iTemplate.extra)) {
		cpu.instRET(nil)
	}
}

// instPush writes a 16-bit value to the stack, decrementing the SP.
func (cpu *Z80) instPush(v uint16) {
	cpu.instPUSH_RR(&Instruction{iTemplate: &InstructionTemplate{operand1: int16(REG_BCP)}})
}

// instPop reads a 16-bit value from the stack, incrementing the SP.
func (cpu *Z80) instPop() uint16 {
	inst := &Instruction{iTemplate: &InstructionTemplate{operand1: int16(REG_BCP)}}
	cpu.instPOP_RR(inst)
	return cpu.GetWordReg(uint8(inst.iTemplate.operand1))
}

// instADD_R_N adds an 8-bit immediate to a register.
func (cpu *Z80) instADD_R_N(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	op1 := cpu.GetByteReg(idx)
	op2 := inst.immediate
	result := op1 + op2
	cpu.SetByteReg(idx, result)
	cpu.computeAddFlags(op1, op2, 0, false)
}

// instSUB_N subtracts an 8-bit immediate from the accumulator.
func (cpu *Z80) instSUB_N(inst *Instruction) {
	op1 := cpu.GetA()
	op2 := inst.immediate
	result := op1 - op2
	cpu.SetA(result)
	cpu.computeSubFlags(op1, op2)
}

// instSBC_R_N subtracts an 8-bit immediate plus carry from a register.
func (cpu *Z80) instSBC_R_N(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	op1 := cpu.GetByteReg(idx)
	op2 := inst.immediate
	c := uint8(0)
	if cpu.FlagIsSet(FLAG_C) {
		c = 1
	}
	result := op1 - op2 - c
	cpu.SetByteReg(idx, result)
	cpu.computeSubFlags(op1, op2)
	if c != 0 && result > op1 {
		cpu.SetFlag(FLAG_C)
	}
}

// instCP_N compares the accumulator with an 8-bit immediate.
func (cpu *Z80) instCP_N(inst *Instruction) {
	cpu.computeSubFlags(cpu.GetA(), inst.immediate)
}

// instAND_R ANDs a register with the accumulator, updating logic flags.
func (cpu *Z80) instAND_R(inst *Instruction) {
	result := cpu.GetA() & cpu.GetByteReg(uint8(inst.iTemplate.operand1))
	cpu.SetA(result)
	cpu.computeLogicFlags(result, true, false)
}

// instOR_R ORs a register with the accumulator.
func (cpu *Z80) instOR_R(inst *Instruction) {
	result := cpu.GetA() | cpu.GetByteReg(uint8(inst.iTemplate.operand1))
	cpu.SetA(result)
	cpu.computeLogicFlags(result, true, false)
}

// instXOR_R XORs a register with the accumulator.
func (cpu *Z80) instXOR_R(inst *Instruction) {
	result := cpu.GetA() ^ cpu.GetByteReg(uint8(inst.iTemplate.operand1))
	cpu.SetA(result)
	cpu.computeLogicFlags(result, true, false)
}

// instINC_R increments a register, preserving the carry flag.
func (cpu *Z80) instINC_R(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	op1 := cpu.GetByteReg(idx)
	result := op1 + 1
	cpu.SetByteReg(idx, result)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, (op1&0x0F)+(1&0x0F) > 0x0F)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_P, result == 0x80) // overflow only when 0x7F+1
	cpu.SetFlagValue(FLAG_X, result&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, result&0x02 != 0)
}

// instDEC_R decrements a register, preserving the carry flag.
func (cpu *Z80) instDEC_R(inst *Instruction) {
	idx := uint8(inst.iTemplate.operand1)
	op1 := cpu.GetByteReg(idx)
	result := op1 - 1
	cpu.SetByteReg(idx, result)
	cpu.SetFlag(FLAG_N)
	cpu.SetFlagValue(FLAG_H, op1&0x0F == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_P, result == 0x80) // underflow from 0x80-1
	cpu.SetFlagValue(FLAG_X, result&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, result&0x02 != 0)
}

// instCP_R compares the accumulator with a register.
func (cpu *Z80) instCP_R(inst *Instruction) {
	cpu.computeSubFlags(cpu.GetA(), cpu.GetByteReg(uint8(inst.iTemplate.operand1)))
}

// instADD_R_R adds a register to the accumulator.
func (cpu *Z80) instADD_R_R(inst *Instruction) {
	op1 := cpu.GetA()
	op2 := cpu.GetByteReg(uint8(inst.iTemplate.operand1))
	cpu.SetA(op1 + op2)
	cpu.computeAddFlags(op1, op2, 0, false)
}

// instSUB_R subtracts a register from the accumulator.
func (cpu *Z80) instSUB_R(inst *Instruction) {
	cpu.computeSubFlags(cpu.GetA(), cpu.GetByteReg(uint8(inst.iTemplate.operand1)))
}

// instSBC_R_R subtracts a register plus carry from the accumulator.
func (cpu *Z80) instSBC_R_R(inst *Instruction) {
	op1 := cpu.GetA()
	op2 := cpu.GetByteReg(uint8(inst.iTemplate.operand1))
	c := uint8(0)
	if cpu.FlagIsSet(FLAG_C) {
		c = 1
	}
	cpu.SetA(op1 - op2 - c)
	cpu.computeSubFlags(op1, op2)
	if c != 0 && op1 < op2+c {
		cpu.SetFlag(FLAG_C)
	}
}

// instAND_R_R ANDs two registers into the accumulator.
func (cpu *Z80) instAND_R_R(inst *Instruction) {
	cpu.instAND_R(inst)
}

// instOR_R_R ORs two registers into the accumulator.
func (cpu *Z80) instOR_R_R(inst *Instruction) {
	cpu.instOR_R(inst)
}

// instXOR_R_R XORs two registers into the accumulator.
func (cpu *Z80) instXOR_R_R(inst *Instruction) {
	cpu.instXOR_R(inst)
}

// instCP_R_R compares two registers (result discarded, flags updated).
func (cpu *Z80) instCP_R_R(inst *Instruction) {
	cpu.computeSubFlags(cpu.GetByteReg(uint8(inst.iTemplate.operand1)), cpu.GetByteReg(uint8(inst.iTemplate.operand2)))
}

// instADD_HL_RR adds a register pair to HL.
func (cpu *Z80) instADD_HL_RR(inst *Instruction) {
	op1 := cpu.GetHL()
	op2 := cpu.GetWordReg(uint8(inst.iTemplate.operand1))
	result := op1 + op2
	cpu.SetHL(result)
	cpu.ResetFlag(FLAG_N)
	cpu.SetFlagValue(FLAG_H, (op1&0x0FFF)+(op2&0x0FFF) > 0x0FFF)
	cpu.SetFlagValue(FLAG_C, result > 0xFFFF)
}

// instSBC_HL_RR subtracts a register pair from HL (already defined in op_bit.go).

// instINC_RR increments a 16-bit register pair.
func (cpu *Z80) instINC_RR(inst *Instruction) {
	result := cpu.GetWordReg(uint8(inst.iTemplate.operand1)) + 1
	cpu.SetWordReg(uint8(inst.iTemplate.operand1), result)
	cpu.ResetFlag(FLAG_N)
	cpu.SetFlagValue(FLAG_H, result&0x1000 != 0) // approximation of bit 11 carry
	if result == 0 {
		cpu.SetFlag(FLAG_P)
	} else {
		cpu.ResetFlag(FLAG_P)
	}
}

// instDEC_RR decrements a 16-bit register pair.
func (cpu *Z80) instDEC_RR(inst *Instruction) {
	result := cpu.GetWordReg(uint8(inst.iTemplate.operand1)) - 1
	cpu.SetWordReg(uint8(inst.iTemplate.operand1), result)
	cpu.SetFlag(FLAG_N)
	cpu.SetFlagValue(FLAG_H, result&0x1000 != 0)
	if result == 0 {
		cpu.SetFlag(FLAG_P)
	} else {
		cpu.ResetFlag(FLAG_P)
	}
}

// instDAA adjusts the accumulator after addition/subtract for BCD.
func (cpu *Z80) instDAA(_ *Instruction) {
	// Use the existing lookup table for the correction value.
	a := cpu.GetA()
	carry := uint8(0)
	if cpu.FlagIsSet(FLAG_C) {
		carry = 0x80
	}
	// Row selection based on flags: N, H, C.
	row := 0
	if cpu.FlagIsSet(FLAG_N) {
		row |= 1
	}
	if cpu.FlagIsSet(FLAG_H) {
		row |= 2
	}
	row |= carry
	_ = row
	// Simplified BCD correction without the table for now.
	if a&0x0F > 9 || cpu.FlagIsSet(FLAG_H) {
		if cpu.FlagIsSet(FLAG_N) {
			a -= 6
		} else {
			a += 6
		}
	}
	hi := a >> 4
	if hi > 9 || cpu.FlagIsSet(FLAG_C) {
		if cpu.FlagIsSet(FLAG_N) {
			a -= 0x60
			cpu.SetFlag(FLAG_C)
		} else {
			a += 0x60
			cpu.SetFlag(FLAG_C)
		}
	}
	cpu.SetA(a)
	cpu.ResetFlag(FLAG_H)
	cpu.computeLogicFlags(a, false, false)
}

// instCPL complements the accumulator and sets flags N/H.
func (cpu *Z80) instCPL(_ *Instruction) {
	cpu.SetA(^cpu.GetA())
	cpu.SetFlag(FLAG_N)
	cpu.SetFlag(FLAG_H)
}

// instCCF complements the carry flag and resets N/H.
func (cpu *Z80) instCCF(_ *Instruction) {
	cpu.SetFlagValue(FLAG_C, !cpu.FlagIsSet(FLAG_C))
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_X, cpu.GetA()&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, cpu.GetA()&0x02 != 0)
}

// instSCF sets the carry flag and resets N/H.
func (cpu *Z80) instSCF(_ *Instruction) {
	cpu.SetFlag(FLAG_C)
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_X, cpu.GetA()&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, cpu.GetA()&0x02 != 0)
}

// instNOP does nothing (also used for undefined opcodes and DD/FD prefixes).
func (cpu *Z80) instNOP(_ *Instruction) {
}

// instHALT stops the CPU until an interrupt arrives.
func (cpu *Z80) instHALT(_ *Instruction) {
	cpu.halted = true
}

// instEI enables interrupts after the next instruction completes.
func (cpu *Z80) instEI(_ *Instruction) {
	cpu.eiDelay = true
}

// instDI disables interrupts immediately.
func (cpu *Z80) instDI(_ *Instruction) {
	cpu.iff1 = false
	cpu.iff2 = false
	cpu.eiDelay = false
}

// instEX_SP_HL exchanges the stack pointer with HL.
func (cpu *Z80) instEX_SP_HL(_ *Instruction) {
	sp := cpu.GetSP()
	cpu.SetSP(cpu.GetHL())
	cpu.SetHL(sp)
}

