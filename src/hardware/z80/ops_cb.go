package z80

// ops_cb.go — 0xCB-prefixed instruction chains (cycle-accurate).

// OpsCB executes Z80 CB-prefixed rotate, shift, bit test, reset, and set operations.
type OpsCB struct {
	cu *ControlUnit
}

// NewOpsCB creates an OpsCB bound to the provided control unit.
func NewOpsCB(cu *ControlUnit) *OpsCB {
	return &OpsCB{
		cu: cu,
	}
}

// InstOpCBPrefix fetches and decodes a CB-prefixed opcode, prepares operands or effective address,
// and advances execution to the next CB micro-operation.
func (er *OpsCB) InstOpCBPrefix(cpu *Z80) {
	op := cpu.FetchByteR()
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
			cpu.effAddr = cpu.ReadEffAddr16()
			cpu.opVal = cpu.bus.Read(cpu.effAddr)
		} else {
			cpu.opVal = cpu.GetCBReg(int(cpu.cbPrefixReg))
		}
	} else if cpu.cbPrefixReg == 6 {
		// BIT/RES/SET (HL) — Compute the effective address.
		cpu.effAddr = cpu.ReadEffAddr16()
	}
	cpu.next = er.cu.GetCB1()
}

// CB1 executes the decoded CB-prefixed rotate, shift, BIT, RES, or SET operation and schedules follow-up cycles.
func (er *OpsCB) CB1(cpu *Z80) {
	reg := int(cpu.cbPrefixReg)
	switch cpu.cbPrefixType {
	case 0:
		val := cpu.opVal
		switch cpu.cbPrefixBit {
		case 0: // RLC
			carry := val&0x80 != 0
			val = (val << 1) | (val >> 7)
			cpu.SetRotFlags(val, carry)
		case 1: // RRC
			carry := val&0x01 != 0
			val = (val >> 1) | (val << 7)
			cpu.SetRotFlags(val, carry)
		case 2: // RL
			oldCarry := cpu.GetFlag(FLAG_C)
			newCarry := val&0x80 != 0
			val <<= 1
			if oldCarry {
				val |= 1
			}
			cpu.SetRotFlags(val, newCarry)
		case 3: // RR
			oldCarry := cpu.GetFlag(FLAG_C)
			newCarry := val&0x01 != 0
			val >>= 1
			if oldCarry {
				val |= 0x80
			}
			cpu.SetRotFlags(val, newCarry)
		case 4: // SLA
			carry := val&0x80 != 0
			val <<= 1
			cpu.SetRotFlags(val, carry)
		case 5: // SRA
			carry := val&0x01 != 0
			sign := val & 0x80
			val = (val >> 1) | sign
			cpu.SetRotFlags(val, carry)
		case 6: // SLL
			carry := val&0x80 != 0
			val = (val << 1) | 1
			cpu.SetRotFlags(val, carry)
		case 7: // SRL
			carry := val&0x01 != 0
			val >>= 1
			cpu.SetRotFlags(val, carry)
		}
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			cpu.next = er.cu.GetCB2Mem()
		} else if cpu.cbPrefixReg < 6 {
			cpu.next = er.cu.GetCB2Reg()
		} else {
			cpu.a = val
			// RLC A etc. = 8 T-states. INI(1)+CBPrefix(1)+CB1(1) = 3,
			// need 5 more padding T-states.
			cpu.next = er.cu.GetT5Chain0()
		}
	case 1:
		var val uint8
		if cpu.cbPrefixReg < 6 {
			val = cpu.GetCBReg(reg)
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
			cpu.SetXY(uint8(cpu.wz >> 8))
			// BIT b,(HL) = 12 T-states total. INI(1)+CBPrefix(1)+CB1(1) = 3,
			// need 9 more padding T-states.
			cpu.next = er.cu.GetT9Chain0()
		} else {
			cpu.SetXY(val) // BIT b,r: X/Y from the original operand
			// BIT b,r = 8 T-states total. INI(1)+CBPrefix(1)+CB1(1) = 3,
			// need 5 more padding T-states.
			cpu.next = er.cu.GetT5Chain0()
		}
	case 2:
		var val uint8
		if cpu.cbPrefixReg < 6 {
			val = cpu.GetCBReg(reg)
		} else if cpu.cbPrefixReg == 6 {
			val = cpu.bus.Read(cpu.effAddr)
		} else {
			val = cpu.a
		}
		val &^= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			cpu.next = er.cu.GetCB2Mem()
		} else {
			cpu.next = er.cu.GetCB2Reg()
		}
	case 3:
		var val uint8
		if cpu.cbPrefixReg < 6 {
			val = cpu.GetCBReg(reg)
		} else if cpu.cbPrefixReg == 6 {
			val = cpu.bus.Read(cpu.effAddr)
		} else {
			val = cpu.a
		}
		val |= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			cpu.next = er.cu.GetCB2Mem()
		} else {
			cpu.next = er.cu.GetCB2Reg()
		}
	}
}

// CB2Mem writes opVal to the effective address for CB (HL) operations and schedules the remaining timing.
func (er *OpsCB) CB2Mem(cpu *Z80) {
	cpu.bus.Write(cpu.effAddr, cpu.opVal)
	// Memory ops (RLC (HL), RES b,(HL), SET b,(HL)) = 15 T-states total.
	// INI(1)+CBPrefix(1)+CB1(1)+CB2Mem(1) = 4, need 11 more padding.
	cpu.next = er.cu.GetT11Chain0()
}

// CB2Reg stores the completed CB operation result in its target register and schedules final timing padding.
func (er *OpsCB) CB2Reg(cpu *Z80) {
	cpu.StoreCBReg(cpu.opReg, cpu.opVal)
	cpu.next = er.cu.GetT4Chain0()
}
