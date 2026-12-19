// ALU micro-op wrappers for accumulator rotates and ALU operations.
//
// These provide the InstOp* methods needed by the mode table in control_unit.go.

package z80

// aluSource fetches the source operand for an ALU operation. For reg-reg forms
// (0x80-0xBF) the register code selects the operand; reg 6 reads (HL)/(IX+d).
// For immediate forms (0xC6 etc.) the next byte is the operand.
func (cpu *Z80) aluSource(reg uint8, isImm bool) uint8 {
	if isImm {
		return cpu.fetchByte()
	}
	switch reg {
	case 0: // B
		return uint8(cpu.bc >> 8)
	case 1: // C
		return uint8(cpu.bc & 0xff)
	case 2: // D
		return uint8(cpu.de >> 8)
	case 3: // E
		return uint8(cpu.de & 0xff)
	case 4: // H (or IXH/IYH with index prefix)
		return uint8(cpu.effHL() >> 8)
	case 5: // L (or IXL/IYL with index prefix)
		return uint8(cpu.effHL() & 0xff)
	case 6: // (HL) or (IX+d)
		if cpu.indexPrefix != 0 {
			cpu.dispByte() // compute effAddr from displacement
		}
		return cpu.readEffHL()
	case 7: // A
		return cpu.a
	}
	return 0
}

// aluTail selects the padding chain for an ALU instruction. Immediate and
// (HL) forms take 7 T-states total (work + GetT5Chain0); register-register
// forms take 4 T-states total (work + GetT2Chain0).
func (er *ControlUnit) aluTail(cpu *Z80, op uint8) {
	if op&0xC0 == 0xC0 {
		// Immediate form (0xC6, 0xCE, 0xD6, 0xDE, 0xE6, 0xEE, 0xF6, 0xFE): 7 T-states
		cpu.next = er.GetT5Chain0()
	} else if op&0x07 == 6 {
		// (HL) form (0x86, 0x8E, 0x96, 0x9E, 0xA6, 0xAE, 0xB6, 0xBE): 7 T-states
		// With DD/FD prefix: 19 T-states total (4 prefix + 1 INI + 1 work + 13 padding)
		if cpu.indexPrefix != 0 {
			cpu.next = er.GetT13Chain0()
		} else {
			cpu.next = er.GetT5Chain0()
		}
	} else {
		// Register-register form: 4 T-states
		cpu.next = er.GetT2Chain0()
	}
}

// InstOpRLCA implements RLCA (rotate left circular accumulator, 4 T-states).
func (er *ControlUnit) InstOpRLCA(cpu *Z80) {
	cpu.execRLCA()
	cpu.next = er.GetT2Chain0()
}

// InstOpRRCA implements RRCA (rotate right circular accumulator, 4 T-states).
func (er *ControlUnit) InstOpRRCA(cpu *Z80) {
	cpu.execRRCA()
	cpu.next = er.GetT2Chain0()
}

// InstOpRLA implements RLA (rotate left accumulator, 4 T-states).
func (er *ControlUnit) InstOpRLA(cpu *Z80) {
	cpu.execRLA()
	cpu.next = er.GetT2Chain0()
}

// InstOpRRA implements RRA (rotate right accumulator, 4 T-states).
func (er *ControlUnit) InstOpRRA(cpu *Z80) {
	cpu.execRRA()
	cpu.next = er.GetT2Chain0()
}

// InstOpAddA implements ADD A,r (add register to accumulator).
func (er *ControlUnit) InstOpAddA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.aluSource(op&0x07, op&0xC0 == 0xC0)
	cpu.aluOp(0, src)
	er.aluTail(cpu, op)
}

// InstOpAdcA implements ADC A,r (add register to accumulator with carry).
func (er *ControlUnit) InstOpAdcA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.aluSource(op&0x07, op&0xC0 == 0xC0)
	cpu.aluOp(1, src)
	er.aluTail(cpu, op)
}

// InstOpSubA implements SUB A,r (subtract register from accumulator).
func (er *ControlUnit) InstOpSubA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.aluSource(op&0x07, op&0xC0 == 0xC0)
	cpu.aluOp(2, src)
	er.aluTail(cpu, op)
}

// InstOpSbcA implements SBC A,r (subtract register from accumulator with borrow).
func (er *ControlUnit) InstOpSbcA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.aluSource(op&0x07, op&0xC0 == 0xC0)
	cpu.aluOp(3, src)
	er.aluTail(cpu, op)
}

// InstOpAndA implements AND A,r (AND register with accumulator).
func (er *ControlUnit) InstOpAndA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.aluSource(op&0x07, op&0xC0 == 0xC0)
	cpu.aluOp(4, src)
	er.aluTail(cpu, op)
}

// InstOpXorA implements XOR A,r (XOR register with accumulator).
func (er *ControlUnit) InstOpXorA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.aluSource(op&0x07, op&0xC0 == 0xC0)
	cpu.aluOp(5, src)
	er.aluTail(cpu, op)
}

// InstOpOrA implements OR A,r (OR register with accumulator).
func (er *ControlUnit) InstOpOrA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.aluSource(op&0x07, op&0xC0 == 0xC0)
	cpu.aluOp(6, src)
	er.aluTail(cpu, op)
}

// InstOpCpA implements CP A,r (compare register with accumulator).
func (er *ControlUnit) InstOpCpA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.aluSource(op&0x07, op&0xC0 == 0xC0)
	cpu.aluOp(7, src)
	er.aluTail(cpu, op)
}
