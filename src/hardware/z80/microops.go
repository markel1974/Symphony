package z80

// microops.go — the cycle-accurate micro-op instruction set.
//
// Every instruction is a chain of micro-ops stored in cpu.next. Emulate() runs
// exactly one micro-op per call; each micro-op performs one machine cycle (a bus
// read/write, or an internal operation costing T-states) and then assigns
// cpu.next to the following micro-op, or back to the decoder instOpINI when the
// instruction completes. Interrupts are sampled once per instruction at the
// boundary, inside instOpINI.

// ---------------------------------------------------------------------------
// Flag bit indexes (F: 7=S 6=Z 5=Y 4=H 3=X 2=PV 1=N 0=C)
// ---------------------------------------------------------------------------

const (
	FLAG_C = iota // Carry             (bit 0)
	FLAG_N        // Add/Subtract      (bit 1)
	FLAG_P        // Parity/Overflow   (bit 2)
	FLAG_X        // Bit 3 copy        (bit 3)
	FLAG_H        // Half carry        (bit 4)
	FLAG_Y        // Bit 5 copy        (bit 5)
	FLAG_Z        // Zero              (bit 6)
	FLAG_S        // Sign              (bit 7)
)

// ---------------------------------------------------------------------------
// Bus primitives
// ---------------------------------------------------------------------------

// fetchByte reads a byte from PC, advancing PC and refreshing R.
func (cpu *Z80) fetchByte() uint8 {
	v := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.r = (cpu.r + 1) & 0x7f
	return v
}

// fetchWord reads a 16-bit immediate (low byte first) from PC.
func (cpu *Z80) fetchWord() uint16 {
	lo := uint16(cpu.fetchByte())
	hi := uint16(cpu.fetchByte())
	return hi<<8 | lo
}

// fetchByteHL reads the byte addressed by HL without changing PC or R.
func (cpu *Z80) fetchByteHL() uint8 {
	return cpu.bus.Read(cpu.hl)
}

// fetchWordHL reads a 16-bit word at HL (low byte first).
func (cpu *Z80) fetchWordHL() uint16 {
	lo := uint16(cpu.bus.Read(cpu.hl))
	hi := uint16(cpu.bus.Read(cpu.hl + 1))
	return hi<<8 | lo
}

// storeByteHL writes v to the address in HL.
func (cpu *Z80) storeByteHL(v uint8) {
	cpu.bus.Write(cpu.hl, v)
}

// storeWordHL writes a 16-bit value (low byte first) to the address in HL.
func (cpu *Z80) storeWordHL(v uint16) {
	cpu.bus.Write(cpu.hl, uint8(v))
	cpu.bus.Write(cpu.hl+1, uint8(v>>8))
}

// ---------------------------------------------------------------------------
// Parity lookup: even number of set bits.
// ---------------------------------------------------------------------------

var parityEven = func() [256]bool {
	var t [256]bool
	for i := 0; i < 256; i++ {
		p := true
		v := i
		for v != 0 {
			p = !p
			v &= v - 1
		}
		t[i] = p
	}
	return t
}()

// ---------------------------------------------------------------------------
// Flag computation helpers
//
// All helpers operate on 8-bit values and update cpu.f through SetFlagValue.
// The sub-flag helpers below are written to match the Z80 flag truth table
// exactly.
// ---------------------------------------------------------------------------

// setX/Y copies bits 3 and 5 of v into the X and Y flag positions.
func (cpu *Z80) setXY(v uint8) {
	cpu.SetFlagValue(FLAG_X, v&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, v&0x20 != 0)
}

// logicFlags sets flags after a logical operation (AND, OR, XOR, IN). C and N
// are cleared; H is cleared (kept for logic). Z, S, P (parity), X and Y are
// computed from the result.
func (cpu *Z80) logicFlags(v uint8) {
	cpu.SetFlagValue(FLAG_C, false)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_Z, v == 0)
	cpu.SetFlagValue(FLAG_S, v&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[v])
	cpu.setXY(v)
}

// addFlags sets flags for ADD/ADC (add=true) or SUB/SBC (add=false) of op1 with
// op2 and input carry c. It does NOT modify any register; callers apply the
// result separately.
func (cpu *Z80) addFlags(op1, op2, c uint8, add bool) {
	var result uint8
	var carry, half bool

	if add {
		sum := uint16(op1) + uint16(op2) + uint16(c)
		result = uint8(sum)
		carry = sum > 0xFF
		half = (op1&0x0F)+(op2&0x0F)+c > 0x0F
		// Overflow: operands share a sign but the result differs.
		ovf := ^(op1 ^ op2) & (op1 ^ result) & 0x80 != 0
		cpu.SetFlagValue(FLAG_P, ovf)
	} else {
		diff := int(op1) - int(op2) - int(c)
		result = uint8(diff)
		carry = diff < 0 // borrow
		half = (op1&0x0F) < (op2&0x0F)+c
		ovf := (op1^op2)&(op1^result)&0x80 != 0
		cpu.SetFlagValue(FLAG_P, ovf)
	}

	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, !add)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.setXY(result)
}

// subFlags computes the CP (compare) flags: A - op2, leaving A unchanged.
func (cpu *Z80) subFlags(a, op2 uint8) {
	diff := int(a) - int(op2)
	result := uint8(diff)
	carry := diff < 0
	half := (a&0x0F) < (op2&0x0F)
	ovf := (a^op2)&(a^result)&0x80 != 0
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, ovf)
	cpu.setXY(result)
}

// incDecFlags computes flags for INC/DEC (8-bit). C is left unchanged; H and
// the overflow flag follow the Z80 INC/DEC rules. Returns the new value.
func (cpu *Z80) incDecFlags(v uint8, inc bool) uint8 {
	var result uint8
	var half, ovf bool
	if inc {
		result = v + 1
		half = (v & 0x0F) == 0x0F
		ovf = v == 0x7F
	} else {
		result = v - 1
		half = (v & 0x0F) == 0x00
		ovf = v == 0x80
	}
	cpu.SetFlagValue(FLAG_N, !inc)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, ovf)
	cpu.setXY(result)
	// C is preserved.
	return result
}

// ---------------------------------------------------------------------------
// Condition evaluation (JP/JR/CALL/RET condition codes 0..7)
// ---------------------------------------------------------------------------

func (cpu *Z80) condTrue(cond uint8) bool {
	switch cond {
	case 0:
		return !cpu.GetFlag(FLAG_Z) // NZ
	case 1:
		return cpu.GetFlag(FLAG_Z) // Z
	case 2:
		return !cpu.GetFlag(FLAG_C) // NC
	case 3:
		return cpu.GetFlag(FLAG_C) // C
	case 4:
		return !cpu.GetFlag(FLAG_P) // PO
	case 5:
		return cpu.GetFlag(FLAG_P) // PE
	case 6:
		return !cpu.GetFlag(FLAG_S) // P
	default:
		return cpu.GetFlag(FLAG_S) // M
	}
}

// ---------------------------------------------------------------------------
// ALU dispatch: op 0x80..0xBF (op = (code>>3)&7) operates on A and v.
// ---------------------------------------------------------------------------

// aluOp applies the arithmetic/logic operation selected by op (0=ADD,1=ADC,
// 2=SUB,3=SBC,4=AND,5=XOR,6=OR,7=CP) to cpu.a and v. Flags are updated; A is
// modified except for CP.
func (cpu *Z80) aluOp(op uint8, v uint8) {
	var c uint8
	if cpu.GetFlag(FLAG_C) {
		c = 1
	}
	switch op {
	case 0: // ADD A,v
		cpu.addFlags(cpu.a, v, 0, true)
		cpu.a = cpu.a + v
	case 1: // ADC A,v
		cpu.addFlags(cpu.a, v, c, true)
		cpu.a = cpu.a + v + c
	case 2: // SUB v
		cpu.addFlags(cpu.a, v, 0, false)
		cpu.a = cpu.a - v
	case 3: // SBC A,v
		cpu.addFlags(cpu.a, v, c, false)
		cpu.a = cpu.a - v - c
	case 4: // AND v
		cpu.a &= v
		cpu.logicFlags(cpu.a)
	case 5: // XOR v
		cpu.a ^= v
		cpu.logicFlags(cpu.a)
	case 6: // OR v
		cpu.a |= v
		cpu.logicFlags(cpu.a)
	case 7: // CP v
		cpu.subFlags(cpu.a, v)
	}
}

// ---------------------------------------------------------------------------
// Decoder — the instruction boundary
// ---------------------------------------------------------------------------

// instOpINI is the instruction-boundary decoder. It applies the deferred EI
// enable, samples interrupts, parks a halted CPU, then fetches and dispatches
// the next opcode.
func (cpu *Z80) instOpINI() {
	// Apply the deferred EI enable: interrupts become visible to the instruction
	// following the one that contained EI.
	if cpu.eiDelay {
		cpu.eiDelay = false
		cpu.iff1 = true
		cpu.iff2 = true
	}

	// Recognize interrupts at the boundary. compute() installs the appropriate
	// service micro-op chain and returns true when an interrupt was taken.
	if cpu.compute() {
		return
	}

	// Halted: wait for an NMI (handled by compute() above).
	if cpu.halted {
		cpu.charge(4)
		cpu.next = cpu.instOpHalt
		return
	}

	op := cpu.fetchByte()
	switch op {
	case 0xCB:
		cpu.execCB()
	case 0xED:
		cpu.execED()
	case 0xDD, 0xFD:
		cpu.execIndexPrefix()
	default:
		cpu.execMain(op)
	}
}

// execIndexPrefix consumes a DD/FD index prefix byte and dispatches the
// following opcode through the main table. The prefix itself costs no extra
// machine cycles here (IX/IY arithmetic is not emulated in this core).
func (cpu *Z80) execIndexPrefix() {
	op := cpu.fetchByte()
	cpu.execMain(op)
}

// instOpHalt parks the CPU until an interrupt arrives, consuming 4 T-states per
// poll cycle.
func (cpu *Z80) instOpHalt() {
	cpu.charge(4)
	if cpu.cycleCost > 0 {
		cpu.next = cpu.instOpHalt
		return
	}
	cpu.next = cpu.instOpINI
}

// charge consumes n T-states from the running budget.
func (cpu *Z80) charge(n int) { cpu.cycleCost -= n }

// ---------------------------------------------------------------------------
// execMain — dispatch and execute a main-set opcode (table 0).
//
// The opcode has already been fetched by instOpINI. opTables[0][op] gives the
// base T-state cost and operand byte count. This executor charges the T-states
// for the instruction, consumes any operand bytes, performs the operation, and
// chains back to the decoder.
// ---------------------------------------------------------------------------

func (cpu *Z80) execMain(op uint8) {
	mo := opTables[0][op]

	// Fetch immediate operand bytes (if any) before executing.
	var operand uint16
	if mo.bytes >= 1 {
		operand = uint16(cpu.fetchByte())
	}
	if mo.bytes >= 2 {
		operand |= uint16(cpu.fetchByte()) << 8
	}

	switch {
	case op == 0x76: // HALT
		cpu.halted = true
		cpu.charge(mo.tstates)
		cpu.next = cpu.instOpHalt
		return

	case op >= 0x40 && op <= 0x7F: // LD r,r' (excluding HALT at 0x76)
		cpu.execLDRR(op)
		return

	case op >= 0x80 && op <= 0xBF: // ALU op A,(r)
		cpu.execALU(op)
		return
	}

	// Everything else: a switch on the specific opcode.
	switch op {
	case 0x00: // NOP
		cpu.charge(mo.tstates)
	case 0x01: // LD BC,nn
		cpu.bc = operand
		cpu.charge(mo.tstates)
	case 0x02: // LD (BC),A
		cpu.bus.Write(cpu.bc, cpu.a)
		cpu.charge(mo.tstates)
	case 0x03: // INC BC
		cpu.bc++
		cpu.charge(mo.tstates)
	case 0x04: // INC B
		cpu.bc = uint16(cpu.incReg(0, true))<<8 | cpu.bc&0xff
		cpu.charge(mo.tstates)
	case 0x05: // DEC B
		cpu.bc = uint16(cpu.incReg(0, false))<<8 | cpu.bc&0xff
		cpu.charge(mo.tstates)
	case 0x06: // LD B,n
		cpu.bc = operand<<8 | cpu.bc&0xff
		cpu.charge(mo.tstates)
	case 0x07: // RLCA
		cpu.execRLCA()
		cpu.charge(mo.tstates)
	case 0x08: // EX AF,AF'
		cpu.a, cpu.aP = cpu.aP, cpu.a
		cpu.f, cpu.fP = cpu.fP, cpu.f
		cpu.charge(mo.tstates)
	case 0x09: // ADD HL,BC
		cpu.addHL(cpu.bc)
		cpu.charge(mo.tstates)
	case 0x0A: // LD A,(BC)
		cpu.a = cpu.bus.Read(cpu.bc)
		cpu.charge(mo.tstates)
	case 0x0B: // DEC BC
		cpu.bc--
		cpu.charge(mo.tstates)
	case 0x0C: // INC C
		cpu.bc = cpu.bc&0xff00 | uint16(cpu.incReg(1, true))
		cpu.charge(mo.tstates)
	case 0x0D: // DEC C
		cpu.bc = cpu.bc&0xff00 | uint16(cpu.incReg(1, false))
		cpu.charge(mo.tstates)
	case 0x0E: // LD C,n
		cpu.bc = cpu.bc&0xff00 | operand
		cpu.charge(mo.tstates)
	case 0x0F: // RRCA
		cpu.execRRCA()
		cpu.charge(mo.tstates)

	case 0x10: // DJNZ e
		cpu.execDJNZ(operand)
		return

	case 0x11: // LD DE,nn
		cpu.de = operand
		cpu.charge(mo.tstates)
	case 0x12: // LD (DE),A
		cpu.bus.Write(cpu.de, cpu.a)
		cpu.charge(mo.tstates)
	case 0x13: // INC DE
		cpu.de++
		cpu.charge(mo.tstates)
	case 0x14: // INC D
		cpu.de = uint16(cpu.incReg(2, true))<<8 | cpu.de&0xff
		cpu.charge(mo.tstates)
	case 0x15: // DEC D
		cpu.de = uint16(cpu.incReg(2, false))<<8 | cpu.de&0xff
		cpu.charge(mo.tstates)
	case 0x16: // LD D,n
		cpu.de = operand<<8 | cpu.de&0xff
		cpu.charge(mo.tstates)
	case 0x17: // RLA
		cpu.execRLA()
		cpu.charge(mo.tstates)
	case 0x18: // JR e (unconditional)
		cpu.pc = uint16(int16(int16(cpu.pc) + int16(int8(operand))))
		cpu.charge(mo.tstates)
	case 0x19: // ADD HL,DE
		cpu.addHL(cpu.de)
		cpu.charge(mo.tstates)
	case 0x1A: // LD A,(DE)
		cpu.a = cpu.bus.Read(cpu.de)
		cpu.charge(mo.tstates)
	case 0x1B: // DEC DE
		cpu.de--
		cpu.charge(mo.tstates)
	case 0x1C: // INC E
		cpu.de = cpu.de&0xff00 | uint16(cpu.incReg(3, true))
		cpu.charge(mo.tstates)
	case 0x1D: // DEC E
		cpu.de = cpu.de&0xff00 | uint16(cpu.incReg(3, false))
		cpu.charge(mo.tstates)
	case 0x1E: // LD E,n
		cpu.de = cpu.de&0xff00 | operand
		cpu.charge(mo.tstates)
	case 0x1F: // RRA
		cpu.execRRA()
		cpu.charge(mo.tstates)

	case 0x20: // JR NZ,e
		cpu.execJRCond(0, operand)
		return
	case 0x21: // LD HL,nn
		cpu.hl = operand
		cpu.charge(mo.tstates)
	case 0x22: // LD (nn),HL
		cpu.bus.Write(operand, uint8(cpu.hl))
		cpu.bus.Write(operand+1, uint8(cpu.hl>>8))
		cpu.charge(mo.tstates)
	case 0x23: // INC HL
		cpu.hl++
		cpu.charge(mo.tstates)
	case 0x24: // INC H
		cpu.hl = uint16(cpu.incReg(4, true))<<8 | cpu.hl&0xff
		cpu.charge(mo.tstates)
	case 0x25: // DEC H
		cpu.hl = uint16(cpu.incReg(4, false))<<8 | cpu.hl&0xff
		cpu.charge(mo.tstates)
	case 0x26: // LD H,n
		cpu.hl = operand<<8 | cpu.hl&0xff
		cpu.charge(mo.tstates)
	case 0x27: // DAA
		cpu.execDAA()
		cpu.charge(mo.tstates)
	case 0x28: // JR Z,e
		cpu.execJRCond(1, operand)
		return
	case 0x29: // ADD HL,HL
		cpu.addHL(cpu.hl)
		cpu.charge(mo.tstates)
	case 0x2A: // LD HL,(nn)
		cpu.hl = cpu.fetchWordAt(operand)
		cpu.charge(mo.tstates)
	case 0x2B: // DEC HL
		cpu.hl--
		cpu.charge(mo.tstates)
	case 0x2C: // INC L
		cpu.hl = cpu.hl&0xff00 | uint16(cpu.incReg(5, true))
		cpu.charge(mo.tstates)
	case 0x2D: // DEC L
		cpu.hl = cpu.hl&0xff00 | uint16(cpu.incReg(5, false))
		cpu.charge(mo.tstates)
	case 0x2E: // LD L,n
		cpu.hl = cpu.hl&0xff00 | operand
		cpu.charge(mo.tstates)
	case 0x2F: // CPL
		cpu.a = ^cpu.a
		cpu.SetFlagValue(FLAG_N, true)
		cpu.SetFlagValue(FLAG_H, true)
		cpu.setXY(cpu.a)
		cpu.charge(mo.tstates)

	case 0x30: // JR NC,e
		cpu.execJRCond(2, operand)
		return
	case 0x31: // LD SP,nn
		cpu.sp = operand
		cpu.charge(mo.tstates)
	case 0x32: // LD (nn),A
		cpu.bus.Write(operand, cpu.a)
		cpu.charge(mo.tstates)
	case 0x33: // INC SP
		cpu.sp++
		cpu.charge(mo.tstates)
	case 0x34: // INC (HL)
		cpu.execInchHL(true)
		return
	case 0x35: // DEC (HL)
		cpu.execInchHL(false)
		return
	case 0x36: // LD (HL),n
		cpu.bus.Write(cpu.hl, uint8(operand))
		cpu.charge(mo.tstates)
	case 0x37: // SCF
		cpu.SetFlagValue(FLAG_C, true)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, false)
		cpu.setXY(cpu.a)
		cpu.charge(mo.tstates)
	case 0x38: // JR C,e
		cpu.execJRCond(3, operand)
		return
	case 0x39: // ADD HL,SP
		cpu.addHL(cpu.sp)
		cpu.charge(mo.tstates)
	case 0x3A: // LD A,(nn)
		cpu.a = cpu.bus.Read(operand)
		cpu.charge(mo.tstates)
	case 0x3B: // DEC SP
		cpu.sp--
		cpu.charge(mo.tstates)
	case 0x3C: // INC A
		cpu.a = cpu.incDecFlags(cpu.a, true)
		cpu.charge(mo.tstates)
	case 0x3D: // DEC A
		cpu.a = cpu.incDecFlags(cpu.a, false)
		cpu.charge(mo.tstates)
	case 0x3E: // LD A,n
		cpu.a = uint8(operand)
		cpu.charge(mo.tstates)
	case 0x3F: // CCF
		c := cpu.GetFlag(FLAG_C)
		cpu.SetFlagValue(FLAG_C, !c)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, !c)
		cpu.setXY(cpu.a)
		cpu.charge(mo.tstates)

	case 0xC0: // RET NZ
		if cpu.execRetCond(0) {
			return
		}
		cpu.charge(mo.tstates)
	case 0xC1: // POP BC
		cpu.bc = cpu.popWord()
		cpu.charge(mo.tstates)
	case 0xC2: // JP NZ,nn
		if cpu.GetFlag(FLAG_Z) == false {
			cpu.pc = operand
			cpu.charge(mo.tstates)
		} else {
			cpu.charge(mo.tstates)
		}
	case 0xC3: // JP nn
		cpu.pc = operand
		cpu.charge(mo.tstates)
	case 0xC4: // CALL NZ,nn
		if !cpu.GetFlag(FLAG_Z) {
			cpu.execCall(operand)
			return
		}
		cpu.charge(mo.tstates)
	case 0xC5: // PUSH BC
		cpu.pushWord(cpu.bc)
		cpu.charge(mo.tstates)
	case 0xC6: // ADD A,n
		cpu.addFlags(cpu.a, uint8(operand), 0, true)
		cpu.a += uint8(operand)
		cpu.charge(mo.tstates)
	case 0xC7, 0xCF, 0xD7, 0xDF, 0xE7, 0xEF, 0xF7, 0xFF: // RST
		cpu.execRST(op)
		return

	case 0xC8: // RET Z
		if cpu.execRetCond(1) {
			return
		}
		cpu.charge(mo.tstates)
	case 0xC9: // RET
		cpu.execRet()
		return
	case 0xCA: // JP Z,nn
		if cpu.GetFlag(FLAG_Z) {
			cpu.pc = operand
		}
		cpu.charge(mo.tstates)
	case 0xCC: // CALL Z,nn
		if cpu.GetFlag(FLAG_Z) {
			cpu.execCall(operand)
			return
		}
		cpu.charge(mo.tstates)
	case 0xCD: // CALL nn
		cpu.execCall(operand)
		return
	case 0xCE: // ADC A,n
		var c uint8
		if cpu.GetFlag(FLAG_C) {
			c = 1
		}
		cpu.addFlags(cpu.a, uint8(operand), c, true)
		cpu.a += uint8(operand) + c
		cpu.charge(mo.tstates)

	case 0xD0: // RET NC
		if cpu.execRetCond(2) {
			return
		}
		cpu.charge(mo.tstates)
	case 0xD1: // POP DE
		cpu.de = cpu.popWord()
		cpu.charge(mo.tstates)
	case 0xD2: // JP NC,nn
		if !cpu.GetFlag(FLAG_C) {
			cpu.pc = operand
		}
		cpu.charge(mo.tstates)
	case 0xD3: // OUT (n),A
		cpu.bus.Out(operand, cpu.a)
		cpu.charge(mo.tstates)
	case 0xD4: // CALL NC,nn
		if !cpu.GetFlag(FLAG_C) {
			cpu.execCall(operand)
			return
		}
		cpu.charge(mo.tstates)
	case 0xD5: // PUSH DE
		cpu.pushWord(cpu.de)
		cpu.charge(mo.tstates)
	case 0xD6: // SUB A,n
		cpu.addFlags(cpu.a, uint8(operand), 0, false)
		cpu.a -= uint8(operand)
		cpu.charge(mo.tstates)
	case 0xD8: // RET C
		if cpu.execRetCond(3) {
			return
		}
		cpu.charge(mo.tstates)
	case 0xD9: // EXX
		cpu.bc, cpu.bcP = cpu.bcP, cpu.bc
		cpu.de, cpu.deP = cpu.deP, cpu.de
		cpu.hl, cpu.hlP = cpu.hlP, cpu.hl
		cpu.charge(mo.tstates)
	case 0xDA: // JP C,nn
		if cpu.GetFlag(FLAG_C) {
			cpu.pc = operand
		}
		cpu.charge(mo.tstates)
	case 0xDB: // IN A,(n)
		cpu.a = cpu.bus.In(operand)
		cpu.logicFlags(cpu.a)
		cpu.charge(mo.tstates)
	case 0xDC: // CALL C,nn
		if cpu.GetFlag(FLAG_C) {
			cpu.execCall(operand)
			return
		}
		cpu.charge(mo.tstates)
	case 0xDE: // SBC A,n
		var c uint8
		if cpu.GetFlag(FLAG_C) {
			c = 1
		}
		cpu.addFlags(cpu.a, uint8(operand), c, false)
		cpu.a -= uint8(operand) + c
		cpu.charge(mo.tstates)

	case 0xE0: // RET PO
		if cpu.execRetCond(4) {
			return
		}
		cpu.charge(mo.tstates)
	case 0xE1: // POP HL
		cpu.hl = cpu.popWord()
		cpu.charge(mo.tstates)
	case 0xE2: // JP PO,nn
		if !cpu.GetFlag(FLAG_P) {
			cpu.pc = operand
		}
		cpu.charge(mo.tstates)
	case 0xE3: // EX (SP),HL
		cpu.execExSPHL()
		return
	case 0xE4: // CALL PO,nn
		if !cpu.GetFlag(FLAG_P) {
			cpu.execCall(operand)
			return
		}
		cpu.charge(mo.tstates)
	case 0xE5: // PUSH HL
		cpu.pushWord(cpu.hl)
		cpu.charge(mo.tstates)
	case 0xE6: // AND A,n
		cpu.a &= uint8(operand)
		cpu.logicFlags(cpu.a)
		cpu.charge(mo.tstates)
	case 0xE8: // RET PE
		if cpu.execRetCond(5) {
			return
		}
		cpu.charge(mo.tstates)
	case 0xE9: // JP (HL)
		cpu.pc = cpu.hl
		cpu.charge(mo.tstates)
	case 0xEA: // JP PE,nn
		if cpu.GetFlag(FLAG_P) {
			cpu.pc = operand
		}
		cpu.charge(mo.tstates)
	case 0xEB: // EX DE,HL
		cpu.de, cpu.hl = cpu.hl, cpu.de
		cpu.charge(mo.tstates)
	case 0xEC: // CALL PE,nn
		if cpu.GetFlag(FLAG_P) {
			cpu.execCall(operand)
			return
		}
		cpu.charge(mo.tstates)
	case 0xEE: // XOR A,n
		cpu.a ^= uint8(operand)
		cpu.logicFlags(cpu.a)
		cpu.charge(mo.tstates)

	case 0xF0: // RET P
		if cpu.execRetCond(6) {
			return
		}
		cpu.charge(mo.tstates)
	case 0xF1: // POP AF
		af := cpu.popWord()
		cpu.a = uint8(af >> 8)
		cpu.f = uint8(af)
		cpu.charge(mo.tstates)
	case 0xF2: // JP P,nn
		if !cpu.GetFlag(FLAG_S) {
			cpu.pc = operand
		}
		cpu.charge(mo.tstates)
	case 0xF3: // DI
		cpu.iff1 = false
		cpu.iff2 = false
		cpu.eiDelay = false
		cpu.charge(mo.tstates)
	case 0xF4: // CALL P,nn
		if !cpu.GetFlag(FLAG_S) {
			cpu.execCall(operand)
			return
		}
		cpu.charge(mo.tstates)
	case 0xF5: // PUSH AF
		cpu.pushWord(uint16(cpu.a)<<8 | uint16(cpu.f))
		cpu.charge(mo.tstates)
	case 0xF6: // OR A,n
		cpu.a |= uint8(operand)
		cpu.logicFlags(cpu.a)
		cpu.charge(mo.tstates)
	case 0xF8: // RET M
		if cpu.execRetCond(7) {
			return
		}
		cpu.charge(mo.tstates)
	case 0xF9: // LD SP,HL
		cpu.sp = cpu.hl
		cpu.charge(mo.tstates)
	case 0xFA: // JP M,nn (signed)
		if cpu.GetFlag(FLAG_S) {
			cpu.pc = operand
		}
		cpu.charge(mo.tstates)
	case 0xFB: // EI
		cpu.eiDelay = true
		cpu.charge(mo.tstates)
	case 0xFC: // CALL M,nn
		if cpu.GetFlag(FLAG_S) {
			cpu.execCall(operand)
			return
		}
		cpu.charge(mo.tstates)
	case 0xFE: // CP n
		cpu.subFlags(cpu.a, uint8(operand))
		cpu.charge(mo.tstates)

	default:
		// Undefined / unhandled main opcodes: NOP, 4 T.
		cpu.charge(mo.tstates)
	}

	cpu.next = cpu.instOpINI
}
// ---------------------------------------------------------------------------
// Helper methods for execMain
// ---------------------------------------------------------------------------

// incReg increments or decrements an 8-bit register (0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=A)
// and returns the new value with flags updated.
func (cpu *Z80) incReg(reg uint8, isInc bool) uint8 {
	var val uint8
	switch reg {
	case 0:
		val = uint8(cpu.bc >> 8)
	case 1:
		val = uint8(cpu.bc)
	case 2:
		val = uint8(cpu.de >> 8)
	case 3:
		val = uint8(cpu.de)
	case 4:
		val = uint8(cpu.hl >> 8)
	case 5:
		val = uint8(cpu.hl)
	case 6:
		val = cpu.a
	}
	return cpu.incDecFlags(val, isInc)
}

// addHL adds a 16-bit value to HL and updates flags.
func (cpu *Z80) addHL(v uint16) {
	result := uint32(cpu.hl) + uint32(v)
	carry := result > 0xFFFF
	half := (cpu.hl&0x0FFF)+(v&0x0FFF) > 0x0FFF

	cpu.hl = uint16(result)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_H, half)
}

// fetchWordAt reads a 16-bit word from an absolute address (low byte first).
func (cpu *Z80) fetchWordAt(addr uint16) uint16 {
	lo := cpu.bus.Read(addr)
	hi := cpu.bus.Read(addr + 1)
	return uint16(hi)<<8 | uint16(lo)
}

// execLDRR executes LD r,r' instructions (0x40-0x7F, excluding 0x76 HALT).
func (cpu *Z80) execLDRR(op uint8) {
	srcReg := (op >> 3) & 0x07
	dstReg := op & 0x07

	// Get source value
	var src uint8
	switch srcReg {
	case 0:
		src = uint8(cpu.bc >> 8)
	case 1:
		src = uint8(cpu.bc)
	case 2:
		src = uint8(cpu.de >> 8)
	case 3:
		src = uint8(cpu.de)
	case 4:
		src = uint8(cpu.hl >> 8)
	case 5:
		src = uint8(cpu.hl)
	case 6:
		src = cpu.a
	case 7:
		src = cpu.fetchByteHL() // LD r,(HL)
	}

	// Set destination value
	switch dstReg {
	case 0:
		cpu.bc = uint16(src)<<8 | cpu.bc&0xff
	case 1:
		cpu.bc = cpu.bc&0xff00 | uint16(src)
	case 2:
		cpu.de = uint16(src)<<8 | cpu.de&0xff
	case 3:
		cpu.de = cpu.de&0xff00 | uint16(src)
	case 4:
		cpu.hl = uint16(src)<<8 | cpu.hl&0xff
	case 5:
		cpu.hl = cpu.hl&0xff00 | uint16(src)
	case 6:
		cpu.a = src
	case 7:
		cpu.storeByteHL(src)
	}

	cpu.charge(opTables[0][op].tstates)
}

// execALU executes ALU operations (0x80-0xBF): ADD/ADC/SUB/SBC/AND/XOR/OR/CP with registers.
func (cpu *Z80) execALU(op uint8) {
	opCode := (op >> 3) & 0x07
	reg := op & 0x07

	// Get operand value
	var val uint8
	switch reg {
	case 0:
		val = uint8(cpu.bc >> 8)
	case 1:
		val = uint8(cpu.bc)
	case 2:
		val = uint8(cpu.de >> 8)
	case 3:
		val = uint8(cpu.de)
	case 4:
		val = uint8(cpu.hl >> 8)
	case 5:
		val = uint8(cpu.hl)
	case 6:
		val = cpu.a
	case 7:
		val = cpu.fetchByteHL()
	}

	cpu.aluOp(opCode, val)
	cpu.charge(opTables[0][op].tstates)
}

// execRLCA rotates A left circular, copying bit 7 to carry.
func (cpu *Z80) execRLCA() {
	carry := cpu.a&0x80 != 0
	cpu.a = (cpu.a << 1) | (cpu.a >> 7)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.setXY(cpu.a)
}

// execRRCA rotates A right circular, copying bit 0 to carry.
func (cpu *Z80) execRRCA() {
	carry := cpu.a&0x01 != 0
	cpu.a = (cpu.a >> 1) | (cpu.a << 7)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.setXY(cpu.a)
}

// execRLA rotates A left through carry.
func (cpu *Z80) execRLA() {
	oldCarry := cpu.GetFlag(FLAG_C)
	newCarry := cpu.a&0x80 != 0
	cpu.a = (cpu.a << 1)
	if oldCarry {
		cpu.a |= 1
	}
	cpu.SetFlagValue(FLAG_C, newCarry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.setXY(cpu.a)
}

// execRRA rotates A right through carry.
func (cpu *Z80) execRRA() {
	oldCarry := cpu.GetFlag(FLAG_C)
	newCarry := cpu.a&0x01 != 0
	cpu.a = (cpu.a >> 1)
	if oldCarry {
		cpu.a |= 0x80
	}
	cpu.SetFlagValue(FLAG_C, newCarry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.setXY(cpu.a)
}

// execDAA performs decimal adjust accumulator.
func (cpu *Z80) execDAA() {
	a := cpu.a
	carry := cpu.GetFlag(FLAG_C)
	half := cpu.GetFlag(FLAG_H)
	nFlag := cpu.GetFlag(FLAG_N)

	// Adjust lower nibble
	if half || (!nFlag && (a&0x0F) > 0x09) {
		a += 6
	}

	// Adjust upper nibble
	newCarry := carry
	if !nFlag && a > 0x9F {
		a += 0x60
		newCarry = true
	}

	cpu.a = a
	cpu.SetFlagValue(FLAG_C, newCarry)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
	cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[cpu.a])
	cpu.setXY(cpu.a)
}

// execJRCond executes conditional relative jump.
func (cpu *Z80) execJRCond(cond uint8, operand uint16) {
	if cpu.condTrue(cond) {
		cpu.pc = uint16(int16(int16(cpu.pc) + int16(int8(operand))))
		cpu.charge(opTables[0][0x20+int(cond*8)].tstates + 1)
	} else {
		cpu.charge(opTables[0][0x20+int(cond*8)].tstates)
	}
}

// execDJNZ decrements B and jumps if B != 0.
func (cpu *Z80) execDJNZ(operand uint16) {
	cpu.bc = uint16(cpu.incReg(0, false))<<8 | cpu.bc&0xff

	if uint8(cpu.bc>>8) != 0 {
		cpu.pc = uint16(int16(int16(cpu.pc) + int16(int8(operand))))
		cpu.charge(13)
	} else {
		cpu.charge(8)
	}
}

// execInchHL increments or decrements the byte at HL and updates flags.
func (cpu *Z80) execInchHL(isInc bool) {
	val := cpu.fetchByteHL()
	newVal := cpu.incDecFlags(val, isInc)
	cpu.storeByteHL(newVal)
	cpu.charge(15) // INC/DEC (HL) is 15 T-states (11 for memory + 4 for flags)
}

// execRet executes unconditional RET.
func (cpu *Z80) execRet() {
	cpu.pc = cpu.popStack()
	cpu.charge(10)
}

// execRetCond executes conditional RET. Returns true if the return was taken.
func (cpu *Z80) execRetCond(cond uint8) bool {
	if cpu.condTrue(cond) {
		cpu.pc = cpu.popStack()
		cpu.charge(11) // RET taken is 11 T-states
		return true
	}
	cpu.charge(5) // RET not taken is 5 T-states
	return false
}

// execCall executes a CALL instruction.
func (cpu *Z80) execCall(target uint16) {
	cpu.pushStack(cpu.pc)
	cpu.pc = target
	cpu.charge(17)
}

// execRST executes a RST instruction.
func (cpu *Z80) execRST(op uint8) {
	vector := uint16(op & 0x38) // RST vectors are 0x00, 0x08, 0x10, 0x18, 0x20, 0x28, 0x30, 0x38
	cpu.pushStack(cpu.pc)
	cpu.pc = vector
	cpu.charge(11)
}

// execExSPHL exchanges HL with (SP).
func (cpu *Z80) execExSPHL() {
	tmp := cpu.fetchWordAt(cpu.sp)
	cpu.storeWordHL(cpu.hl)
	cpu.hl = tmp
	cpu.charge(19)
}

// pushWord pushes a 16-bit value onto the stack.
func (cpu *Z80) pushWord(v uint16) {
	cpu.pushStack(v)
}

// popWord pops a 16-bit value from the stack.
func (cpu *Z80) popWord() uint16 {
	return cpu.popStack()
}

// execCB handles CB-prefixed opcodes.
func (cpu *Z80) execCB() {
	op := cpu.fetchByte()

	// CB instructions: rotates, shifts, BIT, RES, SET
	reg := op & 0x07
	bit := (op >> 3) & 0x07
	opType := op >> 6

	// Get the operand
	var val uint8
	if reg < 6 {
		// B, C, D, E, H, L
		switch reg {
		case 0:
			val = uint8(cpu.bc >> 8)
		case 1:
			val = uint8(cpu.bc)
		case 2:
			val = uint8(cpu.de >> 8)
		case 3:
			val = uint8(cpu.de)
		case 4:
			val = uint8(cpu.hl >> 8)
		case 5:
			val = uint8(cpu.hl)
		}
	} else if reg == 6 {
		val = cpu.a
	} else {
		val = cpu.fetchByteHL()
	}

	switch opType {
	case 0: // RLC/RL/RR/RRC/SLA/SRA/SRL
		switch bit {
		case 0: // RLC
			carry := val&0x80 != 0
			val = (val << 1) | (val >> 7)
			cpu.SetFlagValue(FLAG_C, carry)
			cpu.SetFlagValue(FLAG_N, false)
			cpu.SetFlagValue(FLAG_H, false)
			cpu.SetFlagValue(FLAG_Z, val == 0)
			cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
			cpu.SetFlagValue(FLAG_P, parityEven[val])
			cpu.setXY(val)
		case 1: // RL
			oldCarry := cpu.GetFlag(FLAG_C)
			newCarry := val&0x80 != 0
			val = (val << 1)
			if oldCarry {
				val |= 1
			}
			cpu.SetFlagValue(FLAG_C, newCarry)
			cpu.SetFlagValue(FLAG_N, false)
			cpu.SetFlagValue(FLAG_H, false)
			cpu.SetFlagValue(FLAG_Z, val == 0)
			cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
			cpu.SetFlagValue(FLAG_P, parityEven[val])
			cpu.setXY(val)
		case 2: // RR
			oldCarry := cpu.GetFlag(FLAG_C)
			newCarry := val&0x01 != 0
			val = (val >> 1)
			if oldCarry {
				val |= 0x80
			}
			cpu.SetFlagValue(FLAG_C, newCarry)
			cpu.SetFlagValue(FLAG_N, false)
			cpu.SetFlagValue(FLAG_H, false)
			cpu.SetFlagValue(FLAG_Z, val == 0)
			cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
			cpu.SetFlagValue(FLAG_P, parityEven[val])
			cpu.setXY(val)
		case 3: // RRC
			carry := val&0x01 != 0
			val = (val >> 1) | (val << 7)
			cpu.SetFlagValue(FLAG_C, carry)
			cpu.SetFlagValue(FLAG_N, false)
			cpu.SetFlagValue(FLAG_H, false)
			cpu.SetFlagValue(FLAG_Z, val == 0)
			cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
			cpu.SetFlagValue(FLAG_P, parityEven[val])
			cpu.setXY(val)
		case 4: // SLA
			carry := val&0x80 != 0
			val <<= 1
			cpu.SetFlagValue(FLAG_C, carry)
			cpu.SetFlagValue(FLAG_N, false)
			cpu.SetFlagValue(FLAG_H, false)
			cpu.SetFlagValue(FLAG_Z, val == 0)
			cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
			cpu.SetFlagValue(FLAG_P, parityEven[val])
			cpu.setXY(val)
		case 5: // SRA
			carry := val&0x01 != 0
			sign := val&0x80
			val = (val >> 1) | sign
			cpu.SetFlagValue(FLAG_C, carry)
			cpu.SetFlagValue(FLAG_N, false)
			cpu.SetFlagValue(FLAG_H, false)
			cpu.SetFlagValue(FLAG_Z, val == 0)
			cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
			cpu.SetFlagValue(FLAG_P, parityEven[val])
			cpu.setXY(val)
		case 6: // SRL
			carry := val&0x01 != 0
			val >>= 1
			cpu.SetFlagValue(FLAG_C, carry)
			cpu.SetFlagValue(FLAG_N, false)
			cpu.SetFlagValue(FLAG_H, false)
			cpu.SetFlagValue(FLAG_Z, val == 0)
			cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
			cpu.SetFlagValue(FLAG_P, parityEven[val])
			cpu.setXY(val)
		}
	case 1: // BIT
		result := val&(1<<bit) != 0
		cpu.SetFlagValue(FLAG_Z, !result)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, true)
		if !result {
			cpu.SetFlagValue(FLAG_P, true)
		}
		cpu.setXY(val)
	case 2: // RES
		val &^= 1 << bit
		if reg < 6 {
			switch reg {
			case 0:
				cpu.bc = uint16(val)<<8 | cpu.bc&0xff
			case 1:
				cpu.bc = cpu.bc&0xff00 | uint16(val)
			case 2:
				cpu.de = uint16(val)<<8 | cpu.de&0xff
			case 3:
				cpu.de = cpu.de&0xff00 | uint16(val)
			case 4:
				cpu.hl = uint16(val)<<8 | cpu.hl&0xff
			case 5:
				cpu.hl = cpu.hl&0xff00 | uint16(val)
			}
		} else if reg == 6 {
			cpu.a = val
		} else {
			cpu.storeByteHL(val)
		}
	case 3: // SET
		val |= 1 << bit
		if reg < 6 {
			switch reg {
			case 0:
				cpu.bc = uint16(val)<<8 | cpu.bc&0xff
			case 1:
				cpu.bc = cpu.bc&0xff00 | uint16(val)
			case 2:
				cpu.de = uint16(val)<<8 | cpu.de&0xff
			case 3:
				cpu.de = cpu.de&0xff00 | uint16(val)
			case 4:
				cpu.hl = uint16(val)<<8 | cpu.hl&0xff
			case 5:
				cpu.hl = cpu.hl&0xff00 | uint16(val)
			}
		} else if reg == 6 {
			cpu.a = val
		} else {
			cpu.storeByteHL(val)
		}
	}

	cpu.charge(opTables[1][op].tstates)
}

// execED handles ED-prefixed opcodes.
func (cpu *Z80) execED() {
	op := cpu.fetchByte()

	switch op {
	case 0x40, 0x48, 0x50, 0x58, 0x60, 0x68, 0x78: // IN r,(C)
		var val uint8
		switch op {
		case 0x40:
			val = cpu.bus.In(cpu.bc)
			cpu.bc = uint16(val)<<8 | cpu.bc&0xff
		case 0x48:
			val = cpu.bus.In(cpu.bc)
			cpu.bc = cpu.bc&0xff00 | uint16(val)
		case 0x50:
			val = cpu.bus.In(cpu.bc)
			cpu.de = uint16(val)<<8 | cpu.de&0xff
		case 0x58:
			val = cpu.bus.In(cpu.bc)
			cpu.de = cpu.de&0xff00 | uint16(val)
		case 0x60:
			val = cpu.bus.In(cpu.bc)
			cpu.hl = uint16(val)<<8 | cpu.hl&0xff
		case 0x68:
			val = cpu.bus.In(cpu.bc)
			cpu.hl = cpu.hl&0xff00 | uint16(val)
		case 0x78:
			val = cpu.bus.In(cpu.bc)
			cpu.a = val
		}
		cpu.logicFlags(val)

	case 0x41, 0x49, 0x51, 0x59, 0x61, 0x69, 0x79: // OUT (C),r
		switch op {
		case 0x41:
			cpu.bus.Out(cpu.bc, uint8(cpu.bc>>8))
		case 0x49:
			cpu.bus.Out(cpu.bc, uint8(cpu.bc))
		case 0x51:
			cpu.bus.Out(cpu.bc, uint8(cpu.de>>8))
		case 0x59:
			cpu.bus.Out(cpu.bc, uint8(cpu.de))
		case 0x61:
			cpu.bus.Out(cpu.bc, uint8(cpu.hl>>8))
		case 0x69:
			cpu.bus.Out(cpu.bc, uint8(cpu.hl))
		case 0x79:
			cpu.bus.Out(cpu.bc, cpu.a)
		}

	case 0x42, 0x4A, 0x52, 0x5A, 0x62, 0x6A, 0x72, 0x7A: // SBC HL,r
		var v uint16
		switch op {
		case 0x42:
			v = cpu.bc
		case 0x4A:
			v = cpu.de
		case 0x52:
			v = cpu.hl
		case 0x62:
			v = cpu.sp
		}
		carry := uint16(0)
		if cpu.GetFlag(FLAG_C) {
			carry = 1
		}
		result := uint32(cpu.hl) - uint32(v) - uint32(carry)
		half := (cpu.hl&0x0FFF) < (v&0x0FFF)+carry
		ovf := (cpu.hl^v)&(cpu.hl^uint16(result))&0x8000 != 0

		cpu.hl = uint16(result)
		cpu.SetFlagValue(FLAG_C, result > 0xFFFFFFFF)
		cpu.SetFlagValue(FLAG_N, true)
		cpu.SetFlagValue(FLAG_H, half)
		cpu.SetFlagValue(FLAG_Z, cpu.hl == 0)
		cpu.SetFlagValue(FLAG_S, cpu.hl&0x8000 != 0)
		cpu.SetFlagValue(FLAG_P, ovf)

	case 0x43, 0x4B, 0x53, 0x5B, 0x6B: // LD (nn),rr / LD rr,(nn)
		if op == 0x43 || op == 0x53 {
			// LD (nn),rr - store
			addr := cpu.fetchWordAt(cpu.pc - 2) // PC was already incremented by fetchByte
			val := uint16(0)
			switch op {
			case 0x43:
				val = cpu.bc
			case 0x53:
				val = cpu.hl
			}
			cpu.bus.Write(addr, uint8(val))
			cpu.bus.Write(addr+1, uint8(val>>8))
		} else {
			// LD rr,(nn) - load
			addr := cpu.fetchWordAt(cpu.pc - 2)
			val := cpu.fetchWordAt(addr)
			switch op {
			case 0x4B:
				cpu.bc = val
			case 0x5B:
				cpu.de = val
			case 0x6B:
				cpu.hl = val
			}
		}

	case 0x44, 0x4C, 0x54, 0x5C, 0x64, 0x6C, 0x74, 0x7C: // NEG
		var val uint8
		switch op {
		case 0x44:
			val = uint8(cpu.bc >> 8)
		case 0x4C:
			val = uint8(cpu.bc)
		case 0x54:
			val = uint8(cpu.de >> 8)
		case 0x5C:
			val = uint8(cpu.de)
		case 0x64:
			val = uint8(cpu.hl >> 8)
		case 0x6C:
			val = uint8(cpu.hl)
		case 0x74:
			val = cpu.a
		case 0x7C:
			val = cpu.fetchByteHL()
		}
		// NEG is A = -A, which is 0 - A
		cpu.addFlags(0, val, 0, false)
		if op == 0x74 || op == 0x7C {
			if op == 0x74 {
				cpu.a = uint8(0 - val)
			} else {
				cpu.storeByteHL(uint8(0 - val))
			}
		}

	case 0x45, 0x4D, 0x55, 0x5D, 0x65, 0x6D, 0x75, 0x7D: // RETN/RETI
		cpu.pc = cpu.popStack()
		if op == 0x45 || op == 0x55 || op == 0x65 || op == 0x75 {
			// RETN - pop I from stack (simplified)
		}
		// RETI - just return

	case 0x46, 0x4E, 0x56, 0x5E, 0x66, 0x6E, 0x76, 0x7E: // NOP or IM
		if op == 0x46 || op == 0x66 || op == 0x6E || op == 0x76 || op == 0x7E {
			// IM instructions
			switch op {
			case 0x46:
				cpu.im = 0
			case 0x56:
				cpu.im = 0
			case 0x66:
				cpu.im = 0
			case 0x6E:
				cpu.im = 1
			case 0x7E:
				cpu.im = 2
			}
		}
		// Otherwise NOP

	case 0x47: // LD I,A
		cpu.i = cpu.a
	case 0x4F: // LD R,A
		cpu.r = cpu.a & 0x7f
	case 0x57: // LD A,I
		cpu.a = cpu.i
		cpu.SetFlagValue(FLAG_P, cpu.iff2)
		cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
		cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, false)
		cpu.setXY(cpu.a)
	case 0x5F: // LD A,R
		cpu.a = cpu.r
		cpu.SetFlagValue(FLAG_P, cpu.iff2)
		cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
		cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, false)
		cpu.setXY(cpu.a)
	case 0x67: // RRD
		val := cpu.fetchByteHL()
		newVal := (cpu.a << 4) | (val >> 4)
		cpu.a = (cpu.a & 0xF0) | (val & 0x0F)
		cpu.storeByteHL(newVal)
		cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
		cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
		cpu.SetFlagValue(FLAG_P, parityEven[cpu.a])
		cpu.setXY(cpu.a)
	case 0x6F: // RLD
		val := cpu.fetchByteHL()
		newVal := (val << 4) | (cpu.a & 0x0F)
		cpu.a = (cpu.a & 0xF0) | (val >> 4)
		cpu.storeByteHL(newVal)
		cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
		cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
		cpu.SetFlagValue(FLAG_P, parityEven[cpu.a])
		cpu.setXY(cpu.a)

	default:
		// Undefined ED opcode: NOP
	}

	cpu.charge(opTables[2][op].tstates)
}
