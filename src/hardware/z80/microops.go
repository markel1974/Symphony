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

// fetchByte reads a byte from PC, advancing PC. R is NOT incremented here;
// only M1 cycles (opcode fetches) increment R.
func (cpu *Z80) fetchByte() uint8 {
	v := cpu.bus.Read(cpu.pc)
	cpu.pc++
	return v
}

// fetchByteR reads a byte from PC, advancing PC, and increments R.
// Used for M1 cycles (opcode fetches).
func (cpu *Z80) fetchByteR() uint8 {
	v := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.r = (cpu.r + 1) & 0x7F
	return v
}

// fetchByteNoR reads a byte from PC without incrementing R.
// Alias for fetchByte (which also doesn't increment R).
func (cpu *Z80) fetchByteNoR() uint8 {
	return cpu.fetchByte()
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
	// X/Y come from the operand in CP, not the subtraction result.
	cpu.setXY(op2)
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
		cpu.SetFlagValue(FLAG_H, true)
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
// effHL returns the effective HL register: IX when DD prefix is active,
// IY when FD prefix is active, HL otherwise. Used for H/L register access
// in instructions that don't involve (HL) memory.
func (cpu *Z80) effHL() uint16 {
	switch cpu.indexPrefix {
	case 0xDD:
		return cpu.ix
	case 0xFD:
		return cpu.iy
	default:
		return cpu.hl
	}
}

// setEffHL sets the effective HL register (IX, IY, or HL depending on prefix).
func (cpu *Z80) setEffHL(v uint16) {
	switch cpu.indexPrefix {
	case 0xDD:
		cpu.ix = v
	case 0xFD:
		cpu.iy = v
	default:
		cpu.hl = v
	}
}

// incIndex increments the index register (IX or IY) selected by the last prefix.
func (cpu *Z80) incIndex() {
	switch cpu.indexPrefix {
	case 0xDD:
		cpu.ix++
	case 0xFD:
		cpu.iy++
	}
}

// decIndex decrements the index register (IX or IY) selected by the last prefix.
func (cpu *Z80) decIndex() {
	switch cpu.indexPrefix {
	case 0xDD:
		cpu.ix--
	case 0xFD:
		cpu.iy--
	}
}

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
		// MEMPTR rule: every computed (IX+d)/(IY+d) effective address feeds WZ.
		cpu.wz = cpu.effAddr
	}
	return b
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

// Operand bytes are fetched through a helper that, when a DD/FD index prefix is
// active, consumes the first byte via dispByte so the (IX+d)/(IY+d) effective
// address is formed into cpu.effAddr for opcodes that reference (HL). Opcodes
// that do not reference (HL) ignore the prefix entirely.

// ---------------------------------------------------------------------------
// Helper methods for the micro-op chains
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
	// MEMPTR rule: WZ = base + 1 (16-bit sum of HL/IX/IY before the add).
	cpu.wz = base + 1
	result := uint32(base) + uint32(v)
	carry := result > 0xFFFF
	half := (base&0x0FFF)+(v&0x0FFF) > 0x0FFF

	*dst = uint16(result)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_H, half)
	// ADD HL,rr clears the N flag. The undocumented X (bit 3) and Y (bit 5)
	// flags are loaded from bits 3 and 5 of the high byte of the RESULT.
	// S, Z and P/V are unaffected.
	cpu.ResetFlag(FLAG_N)
	cpu.setXY(uint8(result >> 8))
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

// execJRCond executes conditional relative jump and reports whether it was taken.
func (cpu *Z80) execJRCond(cond uint8, operand uint16) bool {
	if cpu.condTrue(cond) {
		cpu.pc = uint16(int16(int16(cpu.pc) + int16(int8(operand))))
		return true
	}
	return false
}

// execDJNZ decrements B and jumps if B != 0, reporting whether it was taken.
// DJNZ does NOT affect flags (unlike DEC B).
func (cpu *Z80) execDJNZ(operand uint16) bool {
	b := uint8(cpu.bc >> 8)
	b--
	cpu.bc = uint16(b)<<8 | cpu.bc&0xff

	if b != 0 {
		cpu.pc = uint16(int16(int16(cpu.pc) + int16(int8(operand))))
		return true
	}
	return false
}

// execInchHL increments or decrements the byte at the effective (HL)/(IX+d)
// address and updates flags. Under an index prefix the displacement has already
// been consumed and the effective address formed in cpu.effAddr by execMain.
func (cpu *Z80) execInchHL(isInc bool) {
	val := cpu.readEffHL()
	newVal := cpu.incDecFlags(val, isInc)
	cpu.writeEffHL(newVal)
}

// execRet executes unconditional RET.
func (cpu *Z80) execRet() {
	cpu.pc = cpu.popStack()
}

// execRetCond executes conditional RET. Returns true if the return was taken.
func (cpu *Z80) execRetCond(cond uint8) bool {
	if cpu.condTrue(cond) {
		cpu.pc = cpu.popStack()
		return true
	}
	return false
}

// execCall executes a CALL instruction.
func (cpu *Z80) execCall(target uint16) {
	cpu.pushStack(cpu.pc)
	cpu.pc = target
}

// execRST executes a RST instruction. The Z80 RST is a 5-cycle instruction:
// 1. Fetch opcode (PC++)
// 2-5. Push PC and jump to vector.
// Total: 11 T-states.
func (cpu *Z80) execRST(op uint8) {
	vector := uint16(op & 0x38) // RST vectors are 0x00, 0x08, 0x10, 0x18, 0x20, 0x28, 0x30, 0x38
	cpu.pushStack(cpu.pc)
	cpu.pc = vector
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
	// MEMPTR rule: WZ = the value loaded into the register.
	cpu.wz = *dst
}

// pushWord pushes a 16-bit value onto the stack.
func (cpu *Z80) pushWord(v uint16) {
	cpu.pushStack(v)
}

// popWord pops a 16-bit value from the stack.
func (cpu *Z80) popWord() uint16 {
	return cpu.popStack()
}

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
}

// execRETI implements RETI: pop PC and restore interrupt enable from IFF2.
// R is advanced once per instruction by the caller (instOpINI).
func (cpu *Z80) execRETI() {
	cpu.pc = cpu.popStack()
	cpu.iff1 = cpu.iff2
}

// execLDARI implements LD A,I: A = I, flags from I with P/V = IFF2.
func (cpu *Z80) execLDARI() {
	cpu.a = cpu.i
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
	cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, cpu.iff2)
	cpu.setXY(cpu.a)
}

// execLDARA implements LD A,R: A = R, flags from R with P/V = IFF2.
func (cpu *Z80) execLDARA() {
	cpu.a = cpu.r
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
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
	cpu.wz = cpu.hl + 1
	cpu.writeEffHL((cpu.a&0x0F)<<4 | v>>4)
	cpu.a = cpu.a&0xF0 | v&0x0F
	cpu.rotateFlags(cpu.a)
}

// execRLD rotates left through (HL) or (IX+d)/(IY+d):
// A(3:0) <- (HL)(7:4); (HL)(7:4) <- (HL)(3:0); (HL)(3:0) <- A(3:0)
func (cpu *Z80) execRLD() {
	v := cpu.readEffHL()
	cpu.wz = cpu.hl + 1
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

// execBlockTransfer executes a single LDI/LDD/LDIR/LDDR step.
// Returns true if the instruction should repeat (PC rewound by 2), false if done.
func (cpu *Z80) execBlockTransfer(repeat, decrement bool) bool {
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

	// Flags: N=0, H=0 (always cleared on real Z80 silicon for LDI/LDD/LDIR/LDDR);
	// P/V = BC != 0 after decrement.
	// X/Y from n = A + v: X = bit 3 of n, Y = bit 1 of n.
	n := cpu.a + v
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_P, cpu.bc != 0)
	cpu.SetFlagValue(FLAG_X, n&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, n&0x02 != 0)

	if repeat && cpu.bc != 0 {
		cpu.pc -= 2 // rewind PC so ED B0/B8 is fetched again
		cpu.wz = cpu.pc + 1
		// When repeating, X/Y come from the high byte of the new PC
		cpu.setXY(uint8(cpu.pc >> 8))
		return true
	}
	return false
}

// execBlockCompare executes a single CPI/CPD/CPIR/CPDR step.
// Returns true if the instruction should repeat (PC rewound by 2), false if done.
func (cpu *Z80) execBlockCompare(repeat, decrement bool) bool {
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
	// X/Y from n = A - V - halfCarry: X = bit 3 of n, Y = bit 1 of n
	n := diff
	if half {
		n--
	}
	cpu.SetFlagValue(FLAG_Y, n&0x02 != 0)
	cpu.SetFlagValue(FLAG_X, n&0x08 != 0)

	if repeat && diff != 0 && cpu.bc != 0 {
		cpu.pc -= 2 // rewind PC so ED B1/B9 is fetched again
		cpu.wz = cpu.pc + 1
		// When repeating, X/Y come from the high byte of the new PC
		cpu.setXY(uint8(cpu.pc >> 8))
		return true
	}
	if decrement {
		cpu.wz--
	} else {
		cpu.wz++
	}
	return false
}

// execBlockIn executes a single INI/IND/INIR/INDR step.
// Returns true if the instruction should repeat (PC rewound by 2), false if done.
func (cpu *Z80) execBlockIn(repeat, decrement bool) bool {
	// Port address is (B << 8) | C; read from port first
	val := cpu.bus.In(cpu.bc)
	// Write to memory at (HL), then increment/decrement HL
	cpu.bus.Write(cpu.hl, val)

	// MEMPTR rule: WZ = BC + 1 (INIR) or BC - 1 (INDR) computed on the BC
	// value before the B decrement.
	if decrement {
		cpu.wz = cpu.bc - 1
	} else {
		cpu.wz = cpu.bc + 1
	}

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)

	c := uint8(cpu.bc)
	var k uint16
	if decrement {
		cpu.hl--
		k = uint16(val) + uint16(uint8(c-1))
	} else {
		cpu.hl++
		k = uint16(val) + uint16(uint8(c+1))
	}

	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.setXY(b)

	if repeat && b != 0 {
		cpu.pc -= 2 // rewind PC so ED A2/AA is fetched again
		cpu.wz = cpu.pc + 1
		// When repeating, X/Y come from the high byte of the new PC
		cpu.setXY(uint8(cpu.pc >> 8))
		pv := cpu.GetFlag(FLAG_P)
		if k > 0xff {
			if val&0x80 != 0 {
				pv = pv == parityEven[(b-1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x00)
			} else {
				pv = pv == parityEven[(b+1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x0f)
			}
		} else {
			pv = pv == parityEven[b&0x07]
			cpu.SetFlagValue(FLAG_H, false)
		}
		cpu.SetFlagValue(FLAG_P, pv)
		return true
	}
	return false
}

// execBlockOut executes a single OUTI/OUTD/OTIR/OTDR step.
// Returns true if the instruction should repeat (PC rewound by 2), false if done.
func (cpu *Z80) execBlockOut(repeat, decrement bool) bool {
	val := cpu.bus.Read(cpu.hl)

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)
	// MEMPTR rule: WZ = BC ± 1 computed on the already-decremented BC used
	// for the I/O access (+1 for OTIR, -1 for OTDR).
	if decrement {
		cpu.wz = cpu.bc - 1
	} else {
		cpu.wz = cpu.bc + 1
	}
	cpu.bus.Out(cpu.bc, val)

	if decrement {
		cpu.hl--
	} else {
		cpu.hl++
	}

	k := uint16(val) + uint16(uint8(cpu.hl))
	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.setXY(b)

	if repeat && b != 0 {
		cpu.pc -= 2 // rewind PC so ED A3/AB is fetched again
		cpu.wz = cpu.pc + 1
		// When repeating, X/Y come from the high byte of the new PC
		cpu.setXY(uint8(cpu.pc >> 8))
		pv := cpu.GetFlag(FLAG_P)
		if k > 0xff {
			if val&0x80 != 0 {
				pv = pv == parityEven[(b-1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x00)
			} else {
				pv = pv == parityEven[(b+1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x0f)
			}
		} else {
			pv = pv == parityEven[b&0x07]
			cpu.SetFlagValue(FLAG_H, false)
		}
		cpu.SetFlagValue(FLAG_P, pv)
		return true
	}
	return false
}

func (cpu *Z80) execEDDeprecated(op uint8) {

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
		half := (cpu.hl & 0x0FFF) < (v&0x0FFF)+carry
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
}

// execADC16 performs 16-bit ADC or SBC with HL as destination.
// If subtract is false, performs ADC; if true, performs SBC.
func (cpu *Z80) execADC16(v uint16, subtract bool) {
	carryIn := uint32(0)
	if cpu.FlagIsSet(FLAG_C) {
		carryIn = 1
	}

	oldHL := cpu.hl
	// MEMPTR rule: WZ = HL + 1 (16-bit sum before the ADC/SBC).
	cpu.wz = oldHL + 1
	var res uint32
	var ovf, half, carry bool

	if subtract {
		res = uint32(oldHL) - uint32(v) - carryIn
		carry = res > 0xFFFF // borrow
		half = (oldHL & 0x0FFF) < (v&0x0FFF)+uint16(carryIn)
		ovf = ((oldHL ^ v) & (oldHL ^ uint16(res)) & 0x8000) != 0
	} else {
		res = uint32(oldHL) + uint32(v) + carryIn
		carry = res > 0xFFFF
		half = (oldHL&0x0FFF)+(v&0x0FFF)+uint16(carryIn) > 0x0FFF
		ovf = (^(oldHL ^ v) & (oldHL ^ uint16(res)) & 0x8000) != 0
	}

	cpu.hl = uint16(res)
	cpu.SetFlagValue(FLAG_N, subtract)
	cpu.SetFlagValue(FLAG_P, ovf)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_X, cpu.hl&0x0800 != 0)
	cpu.SetFlagValue(FLAG_Y, cpu.hl&0x2000 != 0)
	cpu.SetFlagValue(FLAG_Z, cpu.hl == 0)
	cpu.SetFlagValue(FLAG_S, cpu.hl&0x8000 != 0)
}
