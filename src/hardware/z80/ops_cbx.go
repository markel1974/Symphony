package z80

// ops_cbx.go — DD/FD-prefixed 0xCB instruction chains (cycle-accurate).

// OpsCBX implements indexed CB-prefixed Z80 operations using the associated control unit.
type OpsCBX struct {
	cu *ControlUnit
}

// NewOpsCBX creates an OpsCBX handler set bound to cu.
func NewOpsCBX(cu *ControlUnit) *OpsCBX {
	return &OpsCBX{
		cu: cu,
	}
}

// OpIndexedCBPrefix fetches the indexed CB displacement and opcode, reads the effective operand, and schedules execution.
func (er *OpsCBX) OpIndexedCBPrefix(cpu *Z80) {
	// The DD/FD prefix op already consumed the CB opcode byte; here we fetch
	// the displacement byte (which forms the effective address) and then the
	// CB operation byte.
	db := cpu.DispByte()
	// MEMPTR rule: WZ = (IX+d)/(IY+d) effective address.
	cpu.wz = cpu.effAddr
	op := cpu.FetchByte()

	cpu.cbPrefixOp = op
	cpu.cbPrefixBit = (op >> 3) & 7
	cpu.cbPrefixReg = op & 7
	cpu.cbPrefixType = op >> 6

	// Read the operand at the effective address. For register-form ops the
	// value is unused but the memory access still happens (fixture-verified).
	_ = db
	cpu.opVal = cpu.bus.Read(cpu.effAddr)

	// Keep the index prefix active so ReadEffHL/WriteEffHL resolve correctly.
	// Dispatch to the first indexed CB phase.
	cpu.next = er.microOpIndexedCBPrefixD1
}

// microOpIndexedCBPrefixD1 executes the indexed CB operation core and schedules write-back or padding.
func (er *OpsCBX) microOpIndexedCBPrefixD1(cpu *Z80) {
	switch cpu.cbPrefixType {
	case 0: // rotate / shift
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
		cpu.next = er.microOpIndexedCBPrefixD2
	case 1: // BIT
		// BIT always operates on (IX+d), never on a register.
		val := cpu.opVal
		masked := val & (1 << cpu.cbPrefixBit)
		result := masked != 0
		cpu.SetFlagValue(FLAG_Z, !result)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, true)
		cpu.SetFlagValue(FLAG_S, masked&0x80 != 0)
		cpu.SetFlagValue(FLAG_P, !result)
		// BIT b,(IX/IY+d): X/Y come from the high byte of WZ (= IX+d).
		cpu.SetXY(uint8(cpu.wz >> 8))
		// BIT never writes back; jump straight to padding.
		cpu.next = er.microOpIndexedCBPrefixD4
	case 2: // RES
		// RES always operates on (IX+d).
		val := cpu.opVal
		val &^= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		cpu.next = er.microOpIndexedCBPrefixD2
	case 3: // SET
		// SET always operates on (IX+d).
		val := cpu.opVal
		val |= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		cpu.next = er.microOpIndexedCBPrefixD2
	}
}

// microOpIndexedCBPrefixD2 writes the indexed CB result to memory and optional register.
// It mirrors undocumented DD/FD CB writeback behavior, then advances to the final timing phase.
func (er *OpsCBX) microOpIndexedCBPrefixD2(cpu *Z80) {
	// Always write to memory for DD CB ops (undocumented behavior)
	cpu.bus.Write(cpu.effAddr, cpu.opVal)

	// For register form, also write to the register
	if cpu.cbPrefixReg != 6 {
		if cpu.cbPrefixReg == 7 {
			cpu.a = cpu.opVal
		} else {
			cpu.StoreCBReg(cpu.cbPrefixReg, cpu.opVal)
		}
	}

	// All non-BIT ops go directly to microOpIndexedCBPrefixD4 (skip microOpIndexedCBPrefixD3 entirely)
	cpu.next = er.microOpIndexedCBPrefixD4
}

// microOpIndexedCBPrefixD3 advances indexed CB prefix execution to the final timing phase.
func (er *OpsCBX) microOpIndexedCBPrefixD3(cpu *Z80) {
	cpu.next = er.microOpIndexedCBPrefixD4
}

// microOpIndexedCBPrefixD4 selects the final timing chain for indexed CB operations.
// It uses the shorter BIT padding path and the longer path for rotate/shift, RES, and SET.
func (er *OpsCBX) microOpIndexedCBPrefixD4(cpu *Z80) {
	if cpu.cbPrefixType == 1 {
		// BIT: 20 T-states total (INI + IXPrefix + IndexedCBPrefix + microOpIndexedCBPrefixD1 + microOpIndexedCBPrefixD4 + T15Chain0 = 5 + 15 = 20)
		cpu.next = er.cu.GetT15Chain0()
		return
	}
	// All other ops (rotate/shift, RES, SET): 23 T-states total
	cpu.next = er.cu.GetT17Chain0()
}
