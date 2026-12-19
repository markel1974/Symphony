package z80

// ops_cbx.go — DD/FD-prefixed 0xCB instruction chains (cycle-accurate).
//
// These are the indexed variants of the CB ops: after the DD/FD prefix the
// opcode is 0xCB, then the displacement byte, then the CB operation itself.
//
// Timing model (from SST fixtures):
//   - register form: 20 T-states, 5 MREQ accesses (the operand byte at IX+d IS
//     read even though its value is unused)
//   - memory form:   23 T-states, 6 MREQ accesses
//
// The INI fetch is 1 T-state, so the chain below supplies 19 (reg) / 22 (mem)
// more micro-ops before returning to the dispatcher.

// OpsCBX implements indexed CB-prefixed Z80 instruction micro-operations for DD/FD CB opcode handling.
type OpsCBX struct {
	cu *ControlUnit
}

// NewOpsCBX creates an OpsCBX bound to the provided control unit.
func NewOpsCBX(cu *ControlUnit) *OpsCBX {
	return &OpsCBX{
		cu: cu,
	}
}

// InstOpIndexedCBPrefix is entered after DD/FD + CB have been fetched by the
// prefix dispatcher. It fetches the displacement and the CB opcode, decodes
// them, and dispatches to the indexed CB micro-op chain.
func (er *OpsCBX) InstOpIndexedCBPrefix(cpu *Z80) {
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
	cpu.next = er.cu.GetCBX1()
}

// CBX1 performs the CB operation on the indexed operand, then chains to the
// write-back / padding phase.
func (er *OpsCBX) CBX1(cpu *Z80) {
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
		cpu.next = er.cu.GetCBX2()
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
		cpu.next = er.cu.GetCBX4()
	case 2: // RES
		// RES always operates on (IX+d).
		val := cpu.opVal
		val &^= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		cpu.next = er.cu.GetCBX2()
	case 3: // SET
		// SET always operates on (IX+d).
		val := cpu.opVal
		val |= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		cpu.next = er.cu.GetCBX2()
	}
}

// CBX2 performs the write-back for memory-form ops, then dispatches to the
// appropriate padding chain.
//
// UNDOCUMENTED BEHAVIOR: For DD/FD CB instructions (except BIT), the result is
// written to BOTH (IX/IY+d) AND the target register. This is verified by SST
// fixtures which show both memory and register being updated.
func (er *OpsCBX) CBX2(cpu *Z80) {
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

	// All non-BIT ops go directly to CBX4 (skip CBX3 entirely)
	cpu.next = er.cu.GetCBX4()
}

// CBX3 is a single idle T-state that separates the write-back from the padding
// for memory-form ops (keeps the access ordering clean).
func (er *OpsCBX) CBX3(cpu *Z80) {
	cpu.next = er.cu.GetCBX4()
}

// CBX4 dispatches to the reusable padding chain that completes the T-state
// budget. It is reached either directly (BIT, no write-back) or via CBX2/CBX3.
//
// Timing:
//
//	BIT: INI(1) + IXPrefix(1) + IndexedCBPrefix(1) + CBX1(1) + CBX4(1) + T16Chain0(15) = 20 T-states
//	RLC/RES/SET: INI(1) + IXPrefix(1) + IndexedCBPrefix(1) + CBX1(1) + CBX2(1) + CBX3(1) + CBX4(1) + T17Chain0(17) = 23 T-states
func (er *OpsCBX) CBX4(cpu *Z80) {
	if cpu.cbPrefixType == 1 {
		// BIT: 20 T-states total (INI + IXPrefix + IndexedCBPrefix + CBX1 + CBX4 + T15Chain0 = 5 + 15 = 20)
		cpu.next = er.cu.GetT15Chain0()
		return
	}
	// All other ops (rotate/shift, RES, SET): 23 T-states total
	cpu.next = er.cu.GetT17Chain0()
}
