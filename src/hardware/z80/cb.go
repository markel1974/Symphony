package z80

// cb.go — 0xCB-prefixed instruction chains (cycle-accurate).

func (er *ControlUnit) InstOpCBPrefix(cpu *Z80) {
	op := cpu.fetchByteR()
	// op < 0x40: op is the CB opcode itself; it is already in opReg from the
	// dispatcher fetch. op >= 0x40: op encodes the register/bit/type directly
	// and the operand must be fetched.
	cpu.cbPrefixOp = op
	cpu.cbPrefixBit = (op >> 3) & 7
	cpu.cbPrefixReg = op & 7
	cpu.cbPrefixType = op >> 6
	// For register operations, read the register value into opVal.
	if cpu.cbPrefixType == 0 {
		if cpu.cbPrefixReg == 6 {
			// (HL) — read the byte at the effective address.
			cpu.effAddr = cpu.readEffAddr16()
			cpu.opVal = cpu.bus.Read(cpu.effAddr)
		} else {
			cpu.opVal = cpu.getCBReg(int(cpu.cbPrefixReg))
		}
	} else if cpu.cbPrefixReg == 6 {
		// BIT/RES/SET (HL) — compute the effective address.
		cpu.effAddr = cpu.readEffAddr16()
	}
	cpu.next = er.GetCB1()
}

func (er *ControlUnit) CB1(cpu *Z80) {
	reg := int(cpu.cbPrefixReg)
	switch cpu.cbPrefixType {
	case 0:
		val := cpu.opVal
		switch cpu.cbPrefixBit {
		case 0: // RLC
			carry := val&0x80 != 0
			val = (val << 1) | (val >> 7)
			cpu.setRotFlags(val, carry)
		case 1: // RRC
			carry := val&0x01 != 0
			val = (val >> 1) | (val << 7)
			cpu.setRotFlags(val, carry)
		case 2: // RL
			oldCarry := cpu.GetFlag(FLAG_C)
			newCarry := val&0x80 != 0
			val <<= 1
			if oldCarry {
				val |= 1
			}
			cpu.setRotFlags(val, newCarry)
		case 3: // RR
			oldCarry := cpu.GetFlag(FLAG_C)
			newCarry := val&0x01 != 0
			val >>= 1
			if oldCarry {
				val |= 0x80
			}
			cpu.setRotFlags(val, newCarry)
		case 4: // SLA
			carry := val&0x80 != 0
			val <<= 1
			cpu.setRotFlags(val, carry)
		case 5: // SRA
			carry := val&0x01 != 0
			sign := val & 0x80
			val = (val >> 1) | sign
			cpu.setRotFlags(val, carry)
		case 6: // SLL
			carry := val&0x80 != 0
			val = (val << 1) | 1
			cpu.setRotFlags(val, carry)
		case 7: // SRL
			carry := val&0x01 != 0
			val >>= 1
			cpu.setRotFlags(val, carry)
		}
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			cpu.next = er.GetCB2Mem()
		} else if cpu.cbPrefixReg < 6 {
			cpu.next = er.GetCB2Reg()
		} else {
			cpu.a = val
			// RLC A etc. = 8 T-states. INI(1)+CBPrefix(1)+CB1(1) = 3,
			// need 5 more padding T-states.
			cpu.next = er.GetT5Chain0()
		}
	case 1:
		var val uint8
		if cpu.cbPrefixReg < 6 {
			val = cpu.getCBReg(reg)
		} else if cpu.cbPrefixReg == 6 {
			val = cpu.bus.Read(cpu.effAddr)
		} else {
			val = cpu.a
		}
		masked := val & (1 << cpu.cbPrefixBit)
		result := masked != 0
		cpu.SetFlagValue(FLAG_Z, !result)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, true)
		cpu.SetFlagValue(FLAG_S, masked&0x80 != 0) // S = bit7 of masked result
		cpu.SetFlagValue(FLAG_P, !result)          // P/V = Z for BIT
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			// BIT b,(HL): X/Y come from the high byte of WZ, not the operand.
			cpu.setXY(uint8(cpu.wz >> 8))
			// BIT b,(HL) = 12 T-states total. INI(1)+CBPrefix(1)+CB1(1) = 3,
			// need 9 more padding T-states.
			cpu.next = er.GetT9Chain0()
		} else {
			cpu.setXY(val) // BIT b,r: X/Y from the original operand
			// BIT b,r = 8 T-states total. INI(1)+CBPrefix(1)+CB1(1) = 3,
			// need 5 more padding T-states.
			cpu.next = er.GetT5Chain0()
		}
	case 2:
		var val uint8
		if cpu.cbPrefixReg < 6 {
			val = cpu.getCBReg(reg)
		} else if cpu.cbPrefixReg == 6 {
			val = cpu.bus.Read(cpu.effAddr)
		} else {
			val = cpu.a
		}
		val &^= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			cpu.next = er.GetCB2Mem()
		} else {
			cpu.next = er.GetCB2Reg()
		}
	case 3:
		var val uint8
		if cpu.cbPrefixReg < 6 {
			val = cpu.getCBReg(reg)
		} else if cpu.cbPrefixReg == 6 {
			val = cpu.bus.Read(cpu.effAddr)
		} else {
			val = cpu.a
		}
		val |= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			cpu.next = er.GetCB2Mem()
		} else {
			cpu.next = er.GetCB2Reg()
		}
	}
}

func (er *ControlUnit) CB2Mem(cpu *Z80) {
	cpu.bus.Write(cpu.effAddr, cpu.opVal)
	// Memory ops (RLC (HL), RES b,(HL), SET b,(HL)) = 15 T-states total.
	// INI(1)+CBPrefix(1)+CB1(1)+CB2Mem(1) = 4, need 11 more padding.
	cpu.next = er.GetT11Chain0()
}

func (er *ControlUnit) CB2Reg(cpu *Z80) {
	cpu.storeCBReg(cpu.opReg, cpu.opVal)
	cpu.next = er.GetT4Chain0()
}

func (cpu *Z80) getCBReg(reg int) uint8 {
	switch reg {
	case 0:
		return uint8(cpu.bc >> 8)
	case 1:
		return uint8(cpu.bc)
	case 2:
		return uint8(cpu.de >> 8)
	case 3:
		return uint8(cpu.de)
	case 4:
		return uint8(cpu.hl >> 8)
	case 5:
		return uint8(cpu.hl)
	default:
		return cpu.a
	}
}

func (cpu *Z80) setRotFlags(val uint8, carry bool) {
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_Z, val == 0)
	cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[val])
	cpu.setXY(val)
}

func (cpu *Z80) readEffAddr16() uint16 {
	if cpu.indexPrefix != 0 {
		return cpu.effAddr
	}
	return cpu.hl
}
