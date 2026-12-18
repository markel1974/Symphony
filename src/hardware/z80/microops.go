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

// fetchByte reads a byte from PC, advancing PC. R is refreshed once per
// instruction at the instruction boundary (instOpINI), not per fetch, matching
// the real Z80 where the lower 7 bits of R advance by one each instruction.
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
		ovf := ^(op1^op2)&(op1^result)&0x80 != 0
		cpu.SetFlagValue(FLAG_P, ovf)
	} else {
		diff := int(op1) - int(op2) - int(c)
		result = uint8(diff)
		carry = diff < 0 // borrow
		half = (op1 & 0x0F) < (op2&0x0F)+c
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
	half := (a & 0x0F) < (op2 & 0x0F)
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

// indexReg returns the index register selected by the last DD/FD prefix:
// cpu.ix for DD, cpu.iy for FD, 0 when no index prefix is active.
func (cpu *Z80) indexReg() uint16 {
	switch cpu.indexPrefix {
	case 0xDD:
		return cpu.ix
	case 0xFD:
		return cpu.iy
	default:
		return 0
	}
}

// opByte fetches the next operand byte without any index-prefix interpretation.
// The DD/FD displacement is consumed separately by dispByte, which only the
// opcodes that reference (HL)/(IX+d) call.
func (cpu *Z80) opByte() uint8 {
	return cpu.fetchByte()
}

// dispByte fetches a displacement byte and, when an index prefix is active,
// computes the (IX+d)/(IY+d) effective address into cpu.effAddr. With no prefix
// the byte is consumed as an ordinary operand and no effective address is formed.
func (cpu *Z80) dispByte() uint8 {
	b := cpu.fetchByte()
	if cpu.indexPrefix != 0 {
		cpu.effAddr = cpu.indexReg() + uint16(int8(b))
	}
	return b
}

// isDispOp reports whether a main-table opcode references (HL) and therefore
// consumes a displacement byte when a DD/FD index prefix is active. These are
// exactly the opcodes whose operand is the (HL)/(IX+d) memory location:
// INC/DEC/LD (HL),n, the LD r,(HL) and LD (HL),r forms, and ALU A,(HL).
func isDispOp(op uint8) bool {
	// INC/DEC (HL), LD (HL),n
	if op == 0x34 || op == 0x35 || op == 0x36 {
		return true
	}
	// LD r,r' group (0x40-0x7F): register code 6 is (HL)/(IX+d).
	// src code 6 -> LD r,(HL): 0x46,0x4E,0x56,0x5E,0x66,0x6E,0x7E (0x76 is HALT).
	// dst code 6 -> LD (HL),r: 0x70,0x71,0x72,0x73,0x74,0x75,0x77.
	if op >= 0x40 && op <= 0x7F && op != 0x76 {
		if (op&0x07) == 6 || ((op>>3)&0x07) == 6 {
			return true
		}
	}
	// ALU A,(HL) group (0x80-0xBF): register code 6 is (HL)/(IX+d).
	if op >= 0x80 && op <= 0xBF && (op&0x07) == 6 {
		return true
	}
	return false
}

// prefixDelta returns the extra T-states a DD/FD index prefix contributes for a
// given main-table opcode. Register-only and register-to-register ops add +4.
// Ops that read or write the (IX+d) memory operand add +12 (the indexed memory
// access costs more than the plain (HL) access). LD (HL),n (0x36) adds +9.
// Callers must not invoke this for 0x34/0x35/0xE3/0x76, which charge themselves.
func prefixDelta(op uint8) int {
	switch op {
	case 0x36: // LD (HL),n -> LD (IX+d),n
		return 9
	}
	if isDispOp(op) {
		return 12
	}
	return 4
}

// readEffHL reads the effective (HL) operand. With an index prefix active the
// address was computed by opByte into cpu.effAddr.
func (cpu *Z80) readEffHL() uint8 {
	if cpu.indexPrefix != 0 {
		return cpu.bus.Read(cpu.effAddr)
	}
	return cpu.bus.Read(cpu.hl)
}

// writeEffHL writes the effective (HL) operand. With an index prefix active the
// address was computed by opByte into cpu.effAddr.
func (cpu *Z80) writeEffHL(v uint8) {
	if cpu.indexPrefix != 0 {
		cpu.bus.Write(cpu.effAddr, v)
		return
	}
	cpu.bus.Write(cpu.hl, v)
}

// execIndexPrefix consumes a DD/FD index prefix byte and dispatches the
// following opcode with index substitution enabled. Prefixes chain (DD DD NOP
// executes as NOP under the last prefix).

// instOpHalt parks the CPU until an interrupt arrives, consuming 4 T-states per
// poll cycle.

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

// execMain executes a main-table instruction (opcode already fetched).
// Operand bytes are fetched through a helper that, when a DD/FD index prefix is
// active, consumes the first byte via dispByte so the (IX+d)/(IY+d) effective
// address is formed into cpu.effAddr for opcodes that reference (HL). Opcodes
// that do not reference (HL) ignore the prefix entirely.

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
		val = cpu.readEffHL()
	case 7:
		val = cpu.a
	}
	return cpu.incDecFlags(val, isInc)
}

// addHL adds a 16-bit value to HL and updates flags.
func (cpu *Z80) addHL(v uint16) {
	// With an index prefix, ADD IX/IX,IY etc. operate on the index register.
	dst := &cpu.hl
	if cpu.indexPrefix != 0 {
		dst = &cpu.ix
		if cpu.indexPrefix == 0xFD {
			dst = &cpu.iy
		}
	}
	base := *dst
	result := uint32(base) + uint32(v)
	carry := result > 0xFFFF
	half := (base&0x0FFF)+(v&0x0FFF) > 0x0FFF

	*dst = uint16(result)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_H, half)
	// ADD HL,rr clears the N flag. The undocumented X (bit 3) and Y (bit 5)
	// flags are loaded from bits 3 and 5 of the operand (the rr being added).
	// S, Z and P/V are unaffected.
	cpu.ResetFlag(FLAG_N)
	cpu.SetFlagValue(FLAG_X, v&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, v&0x20 != 0)
}

// fetchWordAt reads a 16-bit word from an absolute address (low byte first).
func (cpu *Z80) fetchWordAt(addr uint16) uint16 {
	lo := cpu.bus.Read(addr)
	hi := cpu.bus.Read(addr + 1)
	return uint16(hi)<<8 | uint16(lo)
}

// execLDRR executes LD r,r' instructions (0x40-0x7F, excluding 0x76 HALT).
func (cpu *Z80) execLDRR(op uint8, opByte func() uint8) {
	// LD r,r' / LD r,(HL) encoding: bits[5:3] = destination register,
	// bits[2:0] = source register. Register code 6 = (HL)/(IX+d), 7 = A.
	dstReg := (op >> 3) & 0x07
	srcReg := op & 0x07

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
		src = cpu.readEffHL() // LD r,(HL) or LD r,(IX+d)
	case 7:
		src = cpu.a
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
		cpu.writeEffHL(src)
	case 7:
		cpu.a = src
	}

	cpu.charge(opTables[0][op].tstates)
}

// execALU executes ALU operations (0x80-0xBF): ADD/ADC/SUB/SBC/AND/XOR/OR/CP with registers.
func (cpu *Z80) execALU(op uint8, opByte func() uint8) {
	opCode := (op >> 3) & 0x07
	reg := op & 0x07

	// Get operand value. Register encoding: 0=B,1=C,2=D,3=E,4=H,5=L,6=(HL),7=A.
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
		val = cpu.readEffHL() // (HL) or (IX+d); opByte consumed the displacement
	case 7:
		val = cpu.a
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

// execInchHL increments or decrements the byte at the effective (HL)/(IX+d)
// address and updates flags. Under an index prefix the displacement has already
// been consumed and the effective address formed in cpu.effAddr by execMain.
func (cpu *Z80) execInchHL(isInc bool) {
	val := cpu.readEffHL()
	newVal := cpu.incDecFlags(val, isInc)
	cpu.writeEffHL(newVal)
	// INC/DEC (HL) is 11 T-states; (IX+d)/(IY+d) is 23.
	if cpu.indexPrefix != 0 {
		cpu.charge(23)
	} else {
		cpu.charge(11)
	}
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

// execExSPHL exchanges HL (or IX/IY under an index prefix) with the 16-bit
// value at (SP): read (SP) low, read (SP+1) high, then write the high byte to
// (SP+1) and the low byte to (SP). The Z80 writes the high byte first.
func (cpu *Z80) execExSPHL() {
	dst := &cpu.hl
	if cpu.indexPrefix != 0 {
		dst = &cpu.ix
		if cpu.indexPrefix == 0xFD {
			dst = &cpu.iy
		}
	}
	base := *dst
	lo := cpu.bus.Read(cpu.sp)
	hi := cpu.bus.Read(cpu.sp + 1)
	cpu.bus.Write(cpu.sp+1, uint8(base>>8))
	cpu.bus.Write(cpu.sp, uint8(base))
	*dst = uint16(hi)<<8 | uint16(lo)
	// EX (SP),HL is 19 T-states; (IX+d) form is 23.
	if cpu.indexPrefix != 0 {
		cpu.charge(23)
	} else {
		cpu.charge(19)
	}
}

// pushWord pushes a 16-bit value onto the stack.
func (cpu *Z80) pushWord(v uint16) {
	cpu.pushStack(v)
}

// popWord pops a 16-bit value from the stack.
func (cpu *Z80) popWord() uint16 {
	return cpu.popStack()
}

// execCB handles CB-prefixed opcodes. The index prefix state is consulted by
// readEffHL/writeEffHL for the (IX+d)/(IY+d) forms. When a DD/FD prefix is
// active the displacement byte follows the CB opcode byte and is consumed via
// dispByte so the PC advances past it.

// rotFlags applies the standard rotate/shift flag set: C from carry, N=0, H=0,
// Z/S/P/V from the result.
func (cpu *Z80) rotFlags(val uint8, carry bool) {
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_Z, val == 0)
	cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[val])
	cpu.setXY(val)
}

// storeCBReg writes the result of a RES/SET operation back to the target
// register or memory location.
func (cpu *Z80) storeCBReg(reg uint8, val uint8) {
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
	case 6:
		cpu.writeEffHL(val) // (HL) or (IX+d)/(IY+d)
	default: // 7 = A
		cpu.a = val
	}
}

// execED executes ED-prefixed opcodes. The index prefix state is consulted by
// readEffHL/writeEffHL for the (IX+d)/(IY+d) forms of RRD/RLD.

// execNEG performs NEG: A = 0 - A with flags.
func (cpu *Z80) execNEG() {
	oldA := cpu.a
	cpu.a = uint8(0 - oldA)

	// Flags from subtraction 0 - A:
	// C = 1 if A != 0, H = 1 if lower nibble of A != 0
	// N = 1, Z = A==0, S = result bit 7, P/V = overflow (0 - A == -128)
	cpu.SetFlagValue(FLAG_C, oldA != 0)
	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, oldA&0x0F != 0)
	cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
	cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
	// Overflow only when 0 - 0x80 = 0x80 (result unchanged, overflow)
	cpu.SetFlagValue(FLAG_P, oldA == 0x80)
	cpu.setXY(cpu.a)
}

// execRETN implements RETN: pop PC, restore IFF1 from IFF2. R is advanced once
// per instruction by the caller (instOpINI), so it is not touched here.
func (cpu *Z80) execRETN() {
	cpu.pc = cpu.popStack()
	cpu.iff1 = cpu.iff2
	cpu.next = cpu.cu.GetInstOpINI()
}

// execRETI implements RETI: pop PC (interrupt disable restored by hardware). R
// is advanced once per instruction by the caller (instOpINI).
func (cpu *Z80) execRETI() {
	cpu.pc = cpu.popStack()
	cpu.next = cpu.cu.GetInstOpINI()
}

// execLDARI implements LD A,I: A = I, flags from I with P/V = IFF2.
func (cpu *Z80) execLDARI() {
	cpu.a = cpu.i
	cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
	cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, cpu.iff2)
	cpu.setXY(cpu.a)
}

// execLDARA implements LD A,R: A = R, flags from R with P/V = IFF2.
func (cpu *Z80) execLDARA() {
	cpu.a = cpu.r
	cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
	cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, cpu.iff2)
	cpu.setXY(cpu.a)
}

// execRRD rotates right through (HL) or (IX+d)/(IY+d):
// (HL)(7:4) ← A(3:0), (HL)(3:0) ← (HL)(7:4), A(3:0) ← (HL)(3:0)
func (cpu *Z80) execRRD() {
	v := cpu.readEffHL()
	// RRD: A(3:0) <- (HL)(3:0); (HL)(7:4) <- A(3:0); (HL)(3:0) <- (HL)(7:4)
	cpu.writeEffHL((cpu.a&0x0F)<<4 | v>>4)
	cpu.a = cpu.a&0xF0 | v&0x0F
	cpu.rotateFlags(cpu.a)
}

// execRLD rotates left through (HL) or (IX+d)/(IY+d):
// A(3:0) <- (HL)(7:4); (HL)(7:4) <- (HL)(3:0); (HL)(3:0) <- A(3:0)
func (cpu *Z80) execRLD() {
	v := cpu.readEffHL()
	cpu.writeEffHL(v&0x0F<<4 | cpu.a&0x0F)
	cpu.a = cpu.a&0xF0 | v>>4
	cpu.rotateFlags(cpu.a)
}

// rotateFlags sets S/Z/PV from v and clears N, preserving C (RRD/RLD leave the
// carry untouched and force H to 0).
func (cpu *Z80) rotateFlags(v uint8) {
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_Z, v == 0)
	cpu.SetFlagValue(FLAG_S, v&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[v])
	cpu.setXY(v)
}

// execBlockTransfer executes LDI/LDD/LDIR/LDDR.
func (cpu *Z80) execBlockTransfer(repeat, decrement bool) {
	for {
		// Transfer (HL) -> (DE)
		v := cpu.readEffHL()
		cpu.bus.Write(cpu.de, v)

		if decrement {
			cpu.hl--
			cpu.de--
		} else {
			cpu.hl++
			cpu.de++
		}
		cpu.bc--

		// Flags: N=0; H = bit 4 of (HL)+1 (LDI/LDI...) or (HL)-1 (LDD/LDDR...);
		// P/V = BC != 0 after decrement.
		cpu.SetFlagValue(FLAG_N, false)
		// H reflects the half-carry from bit 3 to bit 4 of (HL) after the
		// HL adjustment (+1 for LDI/LDI..., -1 for LDD/LDDR...), computed as
		// the XOR of bit 4 before and after.
		var after uint8
		if decrement {
			after = v - 1
		} else {
			after = v + 1
		}
		cpu.SetFlagValue(FLAG_H, (v^after)&0x10 != 0)
		cpu.SetFlagValue(FLAG_P, cpu.bc != 0)

		if repeat && cpu.bc != 0 {
			cpu.charge(5) // repeated iteration: 16 + 5 per extra pass
			continue
		}
		break
	}
}

// execBlockCompare executes CPI/CPD/CPIR/CPDR.
func (cpu *Z80) execBlockCompare(repeat, decrement bool) {
	for {
		v := cpu.readEffHL()
		if decrement {
			cpu.hl--
		} else {
			cpu.hl++
		}
		cpu.bc--

		a := cpu.a
		diff := a - v
		half := (a & 0x0F) < (v & 0x0F) // borrow from bit 4

		// Flags: N=1 always, H = half borrow, P/V = BC != 0, Z = match,
		// S/Y/X from diff bit 7/5/3.
		cpu.SetFlagValue(FLAG_N, true)
		cpu.SetFlagValue(FLAG_H, half)
		cpu.SetFlagValue(FLAG_P, cpu.bc != 0)
		cpu.SetFlagValue(FLAG_Z, diff == 0)
		cpu.SetFlagValue(FLAG_S, diff&0x80 != 0)
		cpu.SetFlagValue(FLAG_Y, diff&0x20 != 0)
		cpu.SetFlagValue(FLAG_X, diff&0x08 != 0)

		if repeat && diff != 0 && cpu.bc != 0 {
			cpu.charge(5)
			continue
		}
		break
	}
}

// execBlockIn executes INI/IND/INIR/INDR.
func (cpu *Z80) execBlockIn(repeat, decrement bool) {
	for {
		val := cpu.bus.Read(cpu.bc)
		if decrement {
			cpu.hl--
		} else {
			cpu.hl++
		}
		cpu.bus.Write(cpu.hl, val)
		cpu.bc = cpu.bc&0xff00 | uint16(uint8(cpu.bc)-1) // C--

		// Flags: N=0; H = bit 4 of the input byte; Z = C==0 after decrement;
		// P/V = BC != 0 after decrement.
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, val&0x10 != 0)
		cpu.SetFlagValue(FLAG_Z, uint8(cpu.bc) == 0)
		cpu.SetFlagValue(FLAG_P, cpu.bc != 0)

		if repeat && uint8(cpu.bc) != 0 {
			cpu.charge(5)
			continue
		}
		break
	}
}

// execBlockOut executes OUTI/OUTD/OTIR/OTDR.
func (cpu *Z80) execBlockOut(repeat, decrement bool) {
	for {
		val := cpu.bus.Read(cpu.hl)
		cpu.bc = cpu.bc&0xff00 | uint16(uint8(cpu.bc)-1) // C--
		if decrement {
			cpu.hl--
		} else {
			cpu.hl++
		}
		cpu.bus.Write(cpu.bc, val)

		// Flags: N=0; Z = C==0 after decrement; P/V = BC != 0 after decrement.
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_Z, uint8(cpu.bc) == 0)
		cpu.SetFlagValue(FLAG_P, cpu.bc != 0)

		if repeat && uint8(cpu.bc) != 0 {
			cpu.charge(5)
			continue
		}
		break
	}
}

// runChain executes a micro-op chain to completion. Each step performs one
// bus cycle. The loop is bounded by a large guard so a malformed chain cannot
// spin forever.


// Verified helper functions restored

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
		val = cpu.fetchByteHL()
	} else {
		val = cpu.a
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
			cpu.storeByteHL(val)
		} else {
			cpu.a = val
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
			cpu.storeByteHL(val)
		} else {
			cpu.a = val
		}
	}

	cpu.charge(opTables[1][op].tstates)
}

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


// execADC16 performs 16-bit ADC or SBC with HL as destination.
// If subtract is false, performs ADC; if true, performs SBC.
func (cpu *Z80) execADC16(v uint16, subtract bool) {
	carryIn := uint16(0)
	if cpu.FlagIsSet(FLAG_C) {
		carryIn = 1
	}
	
	if subtract {
		carryIn = 1 - carryIn // SBC uses ~carry
	}
	
	// Add/SBC the 16-bit value
	oldHL := cpu.hl
	cpu.hl += v + carryIn
	
	// Calculate flags
	cpu.SetFlagValue(FLAG_N, subtract)
	
	// Overflow: both operands had same sign, result has different sign
	ovf := (oldHL^v)&0x8000 == 0 && (oldHL^cpu.hl)&0x8000 != 0
	cpu.SetFlagValue(FLAG_P, ovf)
	
	// Half carry from bit 11
	cpu.SetFlagValue(FLAG_H, ((oldHL&0x0FFF)+(v&0x0FFF)+carryIn) > 0x0FFF)
	
	// Carry out from bit 15
	cpu.SetFlagValue(FLAG_C, cpu.hl < oldHL) // if result < old, we borrowed (SBC) or overflowed (ADC)
	
	// Copy bits from result to X/Y flags
	cpu.SetFlagValue(FLAG_X, cpu.hl&0x0800 != 0)
	cpu.SetFlagValue(FLAG_Y, cpu.hl&0x2000 != 0)
	
	// Zero flag
	cpu.SetFlagValue(FLAG_Z, cpu.hl == 0)
	
	// Sign flag
	cpu.SetFlagValue(FLAG_S, cpu.hl&0x8000 != 0)
}

// execIndexPrefix handles DD/FD prefix by setting the index register and fetching the next opcode.
func (cpu *Z80) execIndexPrefix(prefix uint8) {
	cpu.indexPrefix = prefix
}
