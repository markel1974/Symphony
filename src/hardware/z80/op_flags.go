package z80

// computeLogicFlags sets flags for logic operations (AND, OR, XOR).
func (cpu *Z80) computeLogicFlags(v uint8, x bool, y bool) {
	cpu.ResetFlag(FLAG_C)
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_Z, v == 0)
	cpu.SetFlagValue(FLAG_S, v&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityTable[v])
	if x {
		cpu.SetFlagValue(FLAG_X, true)
	} else {
		cpu.ResetFlag(FLAG_X)
	}
	if y {
		cpu.SetFlagValue(FLAG_Y, true)
	} else {
		cpu.ResetFlag(FLAG_Y)
	}
}

// computeAddFlags sets flags for addition/subtraction with carry.
// add=true for ADD/ADC; add=false for SUB/SBC.
func (cpu *Z80) computeAddFlags(op1, op2, c uint8, add bool) {
	var result uint16
	if add {
		result = uint16(op1) + uint16(op2) + uint16(c)
	} else {
		result = uint16(op1) - uint16(op2) - uint16(c)
	}
	cpu.ResetFlag(FLAG_C)
	if add {
		if result > 0xFF {
			cpu.SetFlag(FLAG_C)
		}
		if (op1&0x0F)+(op2&0x0F)+c > 0x0F {
			cpu.SetFlag(FLAG_H)
		} else {
			cpu.ResetFlag(FLAG_H)
		}
	} else {
		if (op1&0x0F)-(op2&0x0F)-c < 0 {
			cpu.SetFlag(FLAG_C)
			cpu.SetFlag(FLAG_H)
		} else {
			cpu.SetFlag(FLAG_C)
			if (op1&0x0F) < (op2&0x0F)+c {
				cpu.SetFlag(FLAG_H)
			} else {
				cpu.ResetFlag(FLAG_H)
			}
		}
	}
	v := uint8(result)
	cpu.SetFlagValue(FLAG_Z, v == 0)
	cpu.SetFlagValue(FLAG_S, v&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityTable[v])
	if add {
		cpu.ResetFlag(FLAG_N)
	} else {
		cpu.SetFlag(FLAG_N)
	}
	// X/Y flags (undocumented): bits 3 and 0 of result.
	cpu.SetFlagValue(FLAG_X, v&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, v&0x01 != 0)
}