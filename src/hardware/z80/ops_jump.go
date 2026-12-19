package z80

// ops_jump.go — ControlUnit micro-op implementations for jump, call, and return
// instructions.
//
// Z80 jump/call/return instructions are encoded in the low 3 bits of the
// opcode for conditional variants:
//   000 NZ, 001 Z, 010 NC, 011 C, 100 PO, 101 PE, 110 P, 111 M.
//
// The condition is derived from the opcode byte (stored in cpu.opReg at INI).
// Each instruction is a single work micro-op that performs all of its bus
// accesses and state changes, then chains to the reusable T<N>Chain0()
// padding chain so the total T-state count matches the documented timing:
//
//	JP nn       10    JR nn       12    JR cc taken 12 / not 8
//	JP cc       10    JP HL        6    CALL nn    17
//	CALL cc     17/10             RET        10    RET cc 11/6
//	RETN/RETI   14    RST n       11
//
// (All totals include the 1 T-state INI fetch/dispatch micro-op.)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// OpsJump groups Z80 jump and call operation handlers that update program flow through the control unit.
type OpsJump struct {
	cu *ControlUnit
}

// NewOpsJump creates an OpsJump instruction handler using the provided control unit.
func NewOpsJump(cu *ControlUnit) *OpsJump {
	return &OpsJump{
		cu: cu,
	}
}

// condBits returns the 3-bit condition code encoded in the opcode (bits 3-5).
func (er *OpsJump) condBits(cpu *Z80) uint8 {
	return (cpu.opReg >> 3) & 7
}

// condTest evaluates the condition encoded in the opcode against the flags.
// Returns true if the branch should be taken.
func (er *OpsJump) condTest(cpu *Z80, cc uint8) bool {
	switch cc {
	case 0:
		return !cpu.FlagIsSet(FLAG_Z)
	case 1:
		return cpu.FlagIsSet(FLAG_Z)
	case 2:
		return !cpu.FlagIsSet(FLAG_C)
	case 3:
		return cpu.FlagIsSet(FLAG_C)
	case 4:
		return !cpu.FlagIsSet(FLAG_P)
	case 5:
		return cpu.FlagIsSet(FLAG_P)
	case 6:
		return !cpu.FlagIsSet(FLAG_S)
	case 7:
		return cpu.FlagIsSet(FLAG_S)
	}
	return false
}

// fetchNN reads the 16-bit operand that follows the opcode (low byte first,
// high byte second) and advances PC past it.
func (er *OpsJump) fetchNN(cpu *Z80) uint16 {
	low := uint16(cpu.fetchByte())
	high := uint16(cpu.fetchByte())
	return high<<8 | low
}

// ---------------------------------------------------------------------------
// Jump micro-ops
// ---------------------------------------------------------------------------

// InstOpJP implements JP nn (opcode 0xC3).
// INI(1) + JP(1) + 8 padding = 10.
func (er *OpsJump) InstOpJP(cpu *Z80) {
	target := er.fetchNN(cpu)
	cpu.pc = target
	// MEMPTR rule: WZ = jump target.
	cpu.wz = target
	cpu.next = er.cu.GetT8Chain0()
}

// InstOpJR implements JR nn (opcode 0x18).
// INI(1) + JR(1) + 10 padding = 12.
func (er *OpsJump) InstOpJR(cpu *Z80) {
	offset := int8(cpu.fetchByte())
	cpu.pc = uint16(int32(cpu.pc) + int32(offset))
	// MEMPTR rule: WZ = jump destination (JR is always taken).
	cpu.wz = cpu.pc
	cpu.next = er.cu.GetT10Chain0()
}

// InstOpJRcc implements JR cc, nn (opcodes 0x20, 0x28, 0x30, 0x38).
// JR encodes its condition in only 2 bits (opcode bits 4-3): 0=NZ, 1=Z,
// 2=NC, 3=C — unlike JP/CALL/RET which use 3 bits. The displacement byte is
// fetched even when the branch is not taken (the real Z80 reads it in M2/M3
// regardless), and the final PC points past it.
// Taken:     INI(1) + JRcc(1) + 10 padding = 12.
// Not taken: INI(1) + JRcc(1) + 5 padding = 7.
func (er *OpsJump) InstOpJRcc(cpu *Z80) {
	offset := int8(cpu.fetchByte())
	taken := false
	switch (cpu.opReg >> 3) & 3 {
	case 0: // NZ
		taken = !cpu.FlagIsSet(FLAG_Z)
	case 1: // Z
		taken = cpu.FlagIsSet(FLAG_Z)
	case 2: // NC
		taken = !cpu.FlagIsSet(FLAG_C)
	case 3: // C
		taken = cpu.FlagIsSet(FLAG_C)
	}
	if taken {
		cpu.pc = uint16(int32(cpu.pc) + int32(offset))
		// MEMPTR rule: WZ = jump destination when the jump is taken.
		cpu.wz = cpu.pc
		cpu.next = er.cu.GetT10Chain0()
	} else {
		cpu.next = er.cu.GetT5Chain0()
	}
}

// InstOpJPcc implements JP cc, nn (opcodes 0xC2, 0xCA, 0xD2, 0xDA, 0xE2, 0xEA, 0xF2, 0xFA).
// Both taken and not-taken cost 10 T-states.
func (er *OpsJump) InstOpJPcc(cpu *Z80) {
	target := er.fetchNN(cpu)
	// MEMPTR rule: WZ = nn regardless of whether the jump is taken.
	cpu.wz = target
	if er.condTest(cpu, er.condBits(cpu)) {
		cpu.pc = target
	}
	cpu.next = er.cu.GetT8Chain0()
}

// InstOpJPHL implements JP HL (opcode 0xE9) and JP IX/IY (DD/FD E9).
// Real Z80: INI(1) + fetch(1) + JPHL(1) + 1 padding = 4 T-states.
// The dispatcher (INI) already performed the opcode fetch, so we just set PC
// and consume one more T-state for the JPHL operation itself.
// With DD/FD prefix, PC is set to IX/IY instead of HL.
func (er *OpsJump) InstOpJPHL(cpu *Z80) {
	switch cpu.indexPrefix {
	case 0xDD:
		cpu.pc = cpu.ix
	case 0xFD:
		cpu.pc = cpu.iy
	default:
		cpu.pc = cpu.hl
	}
	cpu.next = er.cu.GetT2Chain0() // JPHL(1) + 1 padding = 2 T-states
}

// ---------------------------------------------------------------------------
// Call micro-ops
// ---------------------------------------------------------------------------

// InstOpCALL implements CALL nn (opcode 0xCD).
// INI(1) + CALL(1) + 15 padding = 17.
func (er *OpsJump) InstOpCALL(cpu *Z80) {
	target := er.fetchNN(cpu)
	// MEMPTR rule: WZ = call target.
	cpu.wz = target
	cpu.execCall(target)
	cpu.next = er.cu.GetT15Chain0()
}

// InstOpCALLcc implements CALL cc, nn (opcodes 0xC4, 0xCC, 0xD4, 0xDC, 0xE4, 0xEC, 0xF4, 0xFC).
// Taken:  INI(1) + CALLcc(1) + 15 padding = 17.
// Not taken: INI(1) + CALLcc(1) + 8 padding = 10.
func (er *OpsJump) InstOpCALLcc(cpu *Z80) {
	target := er.fetchNN(cpu)
	// MEMPTR rule: WZ = nn regardless of whether the call is taken.
	cpu.wz = target
	if er.condTest(cpu, er.condBits(cpu)) {
		cpu.execCall(target)
		cpu.next = er.cu.GetT15Chain0()
	} else {
		cpu.next = er.cu.GetT8Chain0()
	}
}

// ---------------------------------------------------------------------------
// Return micro-ops
// ---------------------------------------------------------------------------

// InstOpRET implements RET (opcode 0xC9).
// INI(1) + RET(1) + 8 padding = 10.
func (er *OpsJump) InstOpRET(cpu *Z80) {
	cpu.execRet()
	// MEMPTR rule: WZ = new PC popped from the stack.
	cpu.wz = cpu.pc
	cpu.next = er.cu.GetT8Chain0()
}

// InstOpRETcc implements RET cc (opcodes 0xC0, 0xC8, 0xD0, 0xD8, 0xE0, 0xE8, 0xF0, 0xF8).
// Taken:  INI(1) + RETcc(1) + 9 padding = 11.
// Not taken: INI(1) + RETcc(1) + 3 padding = 5.
func (er *OpsJump) InstOpRETcc(cpu *Z80) {
	if er.condTest(cpu, er.condBits(cpu)) {
		cpu.execRet()
		// MEMPTR rule: WZ = new PC popped from the stack (when taken).
		cpu.wz = cpu.pc
		cpu.next = er.cu.GetT9Chain0()
	} else {
		cpu.next = er.cu.GetT3Chain0()
	}
}

// InstOpRETN implements RETN (opcode 0xED 0x45).
// INI(1) + RETN(1) + 12 padding = 14.
func (er *OpsJump) InstOpRETN(cpu *Z80) {
	cpu.execRETN()
	// MEMPTR rule: WZ = new PC popped from the stack.
	cpu.wz = cpu.pc
	cpu.next = er.cu.GetT12Chain0()
}

// InstOpRETI implements RETI (opcode 0xED 0x4D).
// INI(1) + RETI(1) + 12 padding = 14.
func (er *OpsJump) InstOpRETI(cpu *Z80) {
	cpu.execRETI()
	// MEMPTR rule: WZ = new PC popped from the stack.
	cpu.wz = cpu.pc
	cpu.next = er.cu.GetT12Chain0()
}

// InstOpRST implements RST n (opcodes 0xC7, 0xCF, 0xD7, 0xDF, 0xE7, 0xEF, 0xF7, 0xFF).
// INI(1) + RST(1) + 9 padding = 11.
func (er *OpsJump) InstOpRST(cpu *Z80) {
	vector := cpu.opReg & 0x38
	cpu.execRST(vector)
	// MEMPTR rule: WZ = RST destination vector.
	cpu.wz = uint16(vector)
	cpu.next = er.cu.GetT9Chain0()
}

// InstOpDJNZ decrements B and jumps if non-zero: DJNZ e (13 taken, 8 not taken).
func (er *OpsJump) InstOpDJNZ(cpu *Z80) {
	// DJNZ uses the displacement byte as operand. Use fetchByte, not dispByte:
	// DJNZ never honors DD/FD prefixes, so it must not form an IX+d/IY+d
	// effective address (and must not dirty WZ).
	operand := uint16(int8(cpu.fetchByte()))
	taken := cpu.execDJNZ(operand)
	if taken {
		// MEMPTR rule: WZ = jump destination when the jump is taken.
		cpu.wz = cpu.pc
		cpu.next = er.cu.GetT11Chain0() // 13 total
	} else {
		cpu.next = er.cu.GetT6Chain0() // 8 total
	}
}
