package z80

// cbx.go — DD/FD-prefixed 0xCB instruction chains (cycle-accurate).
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

// InstOpIndexedCBPrefix is entered after DD/FD + CB have been fetched by the
// prefix dispatcher. It fetches the displacement and the CB opcode, decodes
// them, and dispatches to the indexed CB micro-op chain.
func (er *ControlUnit) InstOpIndexedCBPrefix(cpu *Z80) {
	// The DD/FD prefix op already consumed the CB opcode byte; here we fetch
	// the displacement byte (which forms the effective address) and then the
	// CB operation byte.
	disp := cpu.dispByte()
	op := cpu.fetchByte()

	cpu.cbPrefixOp = op
	cpu.cbPrefixBit = (op >> 3) & 7
	cpu.cbPrefixReg = op & 7
	cpu.cbPrefixType = op >> 6

	// Read the operand at the effective address. For register-form ops the
	// value is unused but the memory access still happens (fixture-verified).
	_ = disp
	cpu.opVal = cpu.bus.Read(cpu.effAddr)

	// Keep the index prefix active so readEffHL/writeEffHL resolve correctly.
	// Dispatch to the first indexed CB phase.
	cpu.next = er.GetCBX1()
}

// CBX1 performs the CB operation on the indexed operand, then chains to the
// write-back / padding phase.
func (er *ControlUnit) CBX1(cpu *Z80) {
	switch cpu.cbPrefixType {
	case 0: // rotate / shift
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
			cpu.next = er.GetCBX2()
		} else {
			// Register form: result goes to A (reg 7) or stays in opVal;
			// store happens in CBX2.
			cpu.next = er.GetCBX2()
		}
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
		cpu.setXY(val)
		// BIT never writes back; jump straight to padding.
		cpu.next = er.GetCBX4()
	case 2: // RES
		// RES always operates on (IX+d).
		val := cpu.opVal
		val &^= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		cpu.next = er.GetCBX2()
	case 3: // SET
		// SET always operates on (IX+d).
		val := cpu.opVal
		val |= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		cpu.next = er.GetCBX2()
	}
}

// CBX2 performs the write-back for memory-form ops, then dispatches to the
// appropriate padding chain.
//
// UNDOCUMENTED BEHAVIOR: For DD/FD CB instructions (except BIT), the result is
// written to BOTH (IX/IY+d) AND the target register. This is verified by SST
// fixtures which show both memory and register being updated.
func (er *ControlUnit) CBX2(cpu *Z80) {
	// Always write to memory for DD CB ops (undocumented behavior)
	cpu.bus.Write(cpu.effAddr, cpu.opVal)

	// For register form, also write to the register
	if cpu.cbPrefixReg != 6 {
		if cpu.cbPrefixReg == 7 {
			cpu.a = cpu.opVal
		} else {
			cpu.storeCBReg(cpu.cbPrefixReg, cpu.opVal)
		}
	}

	// Memory-form ops use CBX3 for an extra T-state; register form goes directly to CBX4
	if cpu.cbPrefixReg == 6 {
		cpu.next = er.GetCBX3()
	} else {
		cpu.next = er.GetCBX4()
	}
}

// CBX3 is a single idle T-state that separates the write-back from the padding
// for memory-form ops (keeps the access ordering clean).
func (er *ControlUnit) CBX3(cpu *Z80) {
	cpu.next = er.GetCBX4()
}

// CBX4 dispatches to the reusable padding chain that completes the T-state
// budget. It is reached either directly (BIT, no write-back) or via CBX2/CBX3.
//
// The padding amount is fixed per op form; since the chain structure above is
// identical for all indexed CB ops, we compute the remaining T-states here and
// dispatch to a chain of the right length.
//
// Count so far:
//
//	INI(1) + IndexedCBPrefix(1) + CBX1(1) = 3
//	reg form adds CBX2(1)  -> 4  => need 16 more  => T16Chain0
//	mem form adds CBX2(1)+CBX3(1) -> 5 => need 18 more => T18Chain0
func (er *ControlUnit) CBX4(cpu *Z80) {
	if cpu.cbPrefixReg == 6 {
		// memory form: 23 total, 5 used, 18 padding
		cpu.next = er.GetT18Chain0()
		return
	}
	// register form: 20 total, 4 used, 16 padding
	cpu.next = er.GetT16Chain0()
}
