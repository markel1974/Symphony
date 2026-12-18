package z80

// jump.go — ControlUnit micro-op implementations for jump, call, and return
// instructions.
//
// Z80 jump/call/return instructions are encoded in the low 3 bits of the
// opcode for conditional variants:
//   000 NZ, 001 Z, 010 NC, 011 C, 100 PO, 101 PE, 110 P, 111 M.
//
// The condition is derived from the opcode byte (stored in cpu.opReg at INI).
// Each micro-op performs exactly one bus operation and charges its T-states
// via charge() (negative accumulation), then chains to the next micro-op.

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// condBits returns the 3-bit condition code encoded in the opcode (bits 3-5).
func (er *ControlUnit) condBits(cpu *Z80) uint8 {
	return (cpu.opReg >> 3) & 7
}

// condTest evaluates the condition encoded in the opcode against the flags.
// Returns true if the branch should be taken.
func (er *ControlUnit) condTest(cpu *Z80, cc uint8) bool {
	switch cc {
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
	case 6: // P (plus / sign positive)
		return !cpu.FlagIsSet(FLAG_S)
	case 7: // M (minus / sign negative)
		return cpu.FlagIsSet(FLAG_S)
	}
	return false
}

// ---------------------------------------------------------------------------
// Jump instructions
// ---------------------------------------------------------------------------

// InstOpJMP is the first micro-op for unconditional jump (C3): fetch low byte.
//
//go:nosplit
func (er *ControlUnit) InstOpJMP(cpu *Z80) {
	lo := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.addrReg = uint16(lo)
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpJMP1
}

// InstOpJMP1 is the second micro-op for unconditional jump: fetch high byte,
// then set PC.
//
//go:nosplit
func (er *ControlUnit) InstOpJMP1(cpu *Z80) {
	hi := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.addrReg = uint16(hi)<<8 | uint16(cpu.addrReg&0xff)
	cpu.cycleCost -=(2)
	cpu.pc = cpu.addrReg
	cpu.next = er.InstOpINI
}

// InstOpJR is the micro-op for relative jump (18): fetch displacement and add.
//
//go:nosplit
func (er *ControlUnit) InstOpJR(cpu *Z80) {
	disp := int8(cpu.bus.Read(cpu.pc))
	cpu.pc++
	cpu.cycleCost -=(5)
	cpu.pc = uint16(int32(cpu.pc) + int32(disp))
	cpu.next = er.InstOpINI
}

// InstOpJRcc is the first micro-op for conditional relative jump.
// Condition false: skip displacement (3 T-states).
// Condition true: fetch displacement (4 T-states).
//
//go:nosplit
func (er *ControlUnit) InstOpJRcc(cpu *Z80) {
	if !er.condTest(cpu, er.condBits(cpu)) {
		cpu.pc++
		cpu.cycleCost -=(3)
		cpu.next = er.InstOpINI
		return
	}
	cpu.next = er.InstOpJRccFetch
}

// InstOpJRccFetch fetches the displacement for JRcc and applies it.
//
//go:nosplit
func (er *ControlUnit) InstOpJRccFetch(cpu *Z80) {
	disp := int8(cpu.bus.Read(cpu.pc))
	cpu.pc++
	cpu.cycleCost -=(4)
	cpu.pc = uint16(int32(cpu.pc) + int32(disp))
	cpu.next = er.InstOpINI
}

// InstOpJPcc is the first micro-op for conditional jump.
// Condition false: skip address bytes (3 T-states).
// Condition true: fetch low byte (3 T-states) then chain to fetch high byte.
//
//go:nosplit
func (er *ControlUnit) InstOpJPcc(cpu *Z80) {
	if !er.condTest(cpu, er.condBits(cpu)) {
		cpu.pc += 2
		cpu.cycleCost -=(3)
		cpu.next = er.InstOpINI
		return
	}
	lo := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.addrReg = uint16(lo)
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpJPccFetch
}

// InstOpJPccFetch fetches the high byte of the address for JPcc and jumps.
//
//go:nosplit
func (er *ControlUnit) InstOpJPccFetch(cpu *Z80) {
	hi := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.addrReg = uint16(hi)<<8 | uint16(cpu.addrReg&0xff)
	cpu.cycleCost -=(2)
	cpu.pc = cpu.addrReg
	cpu.next = er.InstOpINI
}

// InstOpJPHL is the micro-op for JP (HL) (E9): set PC from HL.
//
//go:nosplit
func (er *ControlUnit) InstOpJPHL(cpu *Z80) {
	cpu.pc = cpu.GetWordReg(REG_HL)
	cpu.cycleCost -=(1)
	cpu.next = er.InstOpINI
}

// ---------------------------------------------------------------------------
// Call instructions
// ---------------------------------------------------------------------------

// InstOpCALL is the first micro-op for unconditional call (CD): fetch low byte.
//
//go:nosplit
func (er *ControlUnit) InstOpCALL(cpu *Z80) {
	lo := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.addrReg = uint16(lo)
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpCALL1
}

// InstOpCALL1 is the second micro-op for unconditional call: fetch high byte,
// push return address, set PC.
//
//go:nosplit
func (er *ControlUnit) InstOpCALL1(cpu *Z80) {
	hi := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.addrReg = uint16(hi)<<8 | uint16(cpu.addrReg&0xff)
	cpu.cycleCost -=(2)
	// Push return address (PC now points past the 3-byte instruction).
	cpu.pushWord(cpu.pc)
	cpu.cycleCost -=(3)
	cpu.pc = cpu.addrReg
	cpu.next = er.InstOpINI
}

// InstOpCALLcc is the first micro-op for conditional call.
// Condition false: skip address bytes (3 T-states).
// Condition true: fetch low byte (3 T-states) then chain.
//
//go:nosplit
func (er *ControlUnit) InstOpCALLcc(cpu *Z80) {
	if !er.condTest(cpu, er.condBits(cpu)) {
		cpu.pc += 2
		cpu.cycleCost -=(3)
		cpu.next = er.InstOpINI
		return
	}
	lo := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.addrReg = uint16(lo)
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpCALLccFetch
}

// InstOpCALLccFetch fetches the high byte, pushes return address, and jumps.
//
//go:nosplit
func (er *ControlUnit) InstOpCALLccFetch(cpu *Z80) {
	hi := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.addrReg = uint16(hi)<<8 | uint16(cpu.addrReg&0xff)
	cpu.cycleCost -=(2)
	cpu.pushWord(cpu.pc)
	cpu.cycleCost -=(3)
	cpu.pc = cpu.addrReg
	cpu.next = er.InstOpINI
}

// ---------------------------------------------------------------------------
// Return instructions
// ---------------------------------------------------------------------------

// InstOpRET is the first micro-op for unconditional return (C9): pop PC.
//
//go:nosplit
func (er *ControlUnit) InstOpRET(cpu *Z80) {
	cpu.pc = cpu.popWord()
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpINI
}

// InstOpRETcc is the micro-op for conditional return.
// Condition false: 2 T-states. Condition true: pop PC (3 T-states).
//
//go:nosplit
func (er *ControlUnit) InstOpRETcc(cpu *Z80) {
	if !er.condTest(cpu, er.condBits(cpu)) {
		cpu.cycleCost -=(2)
		cpu.next = er.InstOpINI
		return
	}
	cpu.pc = cpu.popWord()
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpINI
}

// InstOpRETN is the micro-op for return from NMI (ED 4D): pop PC, charge 4.
//
//go:nosplit
func (er *ControlUnit) InstOpRETN(cpu *Z80) {
	cpu.pc = cpu.popWord()
	cpu.cycleCost -=(4)
	cpu.next = er.InstOpINI
}

// InstOpRETN1 is a placeholder second micro-op for RETN (unused in chain).
//
//go:nosplit
func (er *ControlUnit) InstOpRETN1(cpu *Z80) {
	cpu.next = er.InstOpINI
}

// InstOpRETRN is an alias for RETN (ED 45).
//
//go:nosplit
func (er *ControlUnit) InstOpRETRN(cpu *Z80) {
	cpu.pc = cpu.popWord()
	cpu.cycleCost -=(4)
	cpu.next = er.InstOpINI
}

// InstOpRETRN1 is a placeholder second micro-op for RETRN.
//
//go:nosplit
func (er *ControlUnit) InstOpRETRN1(cpu *Z80) {
	cpu.next = er.InstOpINI
}

// InstOpRETRNcc is the micro-op for conditional RETN (ED 5D/55/4D/45 variants).
//
//go:nosplit
func (er *ControlUnit) InstOpRETRNcc(cpu *Z80) {
	cpu.pc = cpu.popWord()
	cpu.cycleCost -=(4)
	cpu.next = er.InstOpINI
}

// ---------------------------------------------------------------------------
// Restart instructions
// ---------------------------------------------------------------------------

// InstOpRST is the micro-op for restart (C7, CF, D7, DF, E7, EF, F7, FF):
// push return address, set PC to the restart vector.
// The restart address is encoded in bits 3-5 of the opcode (addr = op & 0x38).
//
//go:nosplit
func (er *ControlUnit) InstOpRST(cpu *Z80) {
	cpu.pushWord(cpu.pc)
	cpu.cycleCost -=(3)
	cpu.pc = uint16(cpu.opReg & 0x38)
	cpu.cycleCost -=(2)
	cpu.next = er.InstOpINI
}

// InstOpRST1 is a placeholder second micro-op for RST (unused in chain).
//
//go:nosplit
func (er *ControlUnit) InstOpRST1(cpu *Z80) {
	cpu.next = er.InstOpINI
}