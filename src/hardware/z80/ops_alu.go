// ALU micro-op wrappers for accumulator rotates and ALU operations.
//
// These provide the InstOp* methods needed by the mode table in control_unit.go.

package z80

// OpsALU groups Z80 arithmetic, logic, increment, decrement, and rotate instruction handlers.
type OpsALU struct {
	cu *ControlUnit
}

// NewOpsALU creates an ALU operation handler that uses the provided control unit.
func NewOpsALU(cu *ControlUnit) *OpsALU {
	return &OpsALU{
		cu: cu,
	}
}

// InstOpADCHL implements ADC HL,rr (16-bit add with carry).
// 15 T-states total: INI(1) + work(1) + 13 padding.
func (er *OpsALU) InstOpADCHL(cpu *Z80) {
	op := cpu.opReg

	// Select source register based on op bits
	var src uint16
	switch (op >> 4) & 0x03 {
	case 0: // BC
		src = cpu.bc
	case 1: // DE
		src = cpu.de
	case 2: // HL
		src = cpu.hl
	case 3: // SP
		src = cpu.sp
	}

	// Use verified helper
	cpu.execADC16(src, false) // false = ADC

	cpu.next = er.cu.GetT13Chain0()
}

// InstOpSBC16 implements SBC HL,rr (16-bit subtract with carry).
// 15 T-states total: INI(1) + work(1) + 13 padding.
func (er *OpsALU) InstOpSBC16(cpu *Z80) {
	op := cpu.opReg

	// Select source register based on op bits
	var src uint16
	switch (op >> 4) & 0x03 {
	case 0: // BC
		src = cpu.bc
	case 1: // DE
		src = cpu.de
	case 2: // HL
		src = cpu.hl
	case 3: // SP
		src = cpu.sp
	}

	// Use verified helper
	cpu.execADC16(src, true) // true = SBC

	cpu.next = er.cu.GetT13Chain0()
}

// InstOpINC16 implements INC rr (16-bit increment).
// 6 T-states total: INI(1) + work(1) + 4 padding. With DD/FD prefix the
// prefix handler already accounts for the extra 4 T-states (1 prefix fetch +
// 3 wait states), so no extra padding is added here: INC IX = 4 (prefix) +
// 6 (INC) = 10 T-states, matching real silicon.
func (er *OpsALU) InstOpINC16(cpu *Z80) {
	op := cpu.opReg

	// Determine which register pair based on opcode
	switch op {
	case 0x03: // INC BC
		cpu.bc++
	case 0x13: // INC DE
		cpu.de++
	case 0x23: // INC HL / INC IX / INC IY
		if cpu.indexPrefix != 0 {
			cpu.incIndex()
		} else {
			cpu.hl++
		}
	case 0x33: // INC SP
		cpu.sp++
	}

	cpu.next = er.cu.GetT4Chain0()
}

// InstOpDEC16 implements DEC rr (16-bit decrement).
// 6 T-states total: INI(1) + work(1) + 4 padding. With DD/FD prefix the
// prefix handler already accounts for the extra 4 T-states (1 prefix fetch +
// 3 wait states), so no extra padding is added here: DEC IY = 4 (prefix) +
// 6 (DEC) = 10 T-states, matching real silicon.
func (er *OpsALU) InstOpDEC16(cpu *Z80) {
	op := cpu.opReg

	// Determine which register pair based on opcode
	switch op {
	case 0x0B: // DEC BC
		cpu.bc--
	case 0x1B: // DEC DE
		cpu.de--
	case 0x2B: // DEC HL / DEC IX / DEC IY
		if cpu.indexPrefix != 0 {
			cpu.decIndex()
		} else {
			cpu.hl--
		}
	case 0x3B: // DEC SP
		cpu.sp--
	}

	cpu.next = er.cu.GetT4Chain0()
}

// InstOpRLCA implements RLCA (rotate left circular accumulator, 4 T-states).
func (er *OpsALU) InstOpRLCA(cpu *Z80) {
	cpu.execRLCA()
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpRRCA implements RRCA (rotate right circular accumulator, 4 T-states).
func (er *OpsALU) InstOpRRCA(cpu *Z80) {
	cpu.execRRCA()
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpRLA implements RLA (rotate left accumulator, 4 T-states).
func (er *OpsALU) InstOpRLA(cpu *Z80) {
	cpu.execRLA()
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpRRA implements RRA (rotate right accumulator, 4 T-states).
func (er *OpsALU) InstOpRRA(cpu *Z80) {
	cpu.execRRA()
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpAddA implements ADD A,r (add register to accumulator).
func (er *OpsALU) InstOpAddA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(0, src)
	er.aluTail(cpu, op)
}

// InstOpAdcA implements ADC A,r (add register to accumulator with carry).
func (er *OpsALU) InstOpAdcA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(1, src)
	er.aluTail(cpu, op)
}

// InstOpSubA implements SUB A,r (subtract register from accumulator).
func (er *OpsALU) InstOpSubA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(2, src)
	er.aluTail(cpu, op)
}

// InstOpSbcA implements SBC A,r (subtract register from accumulator with borrow).
func (er *OpsALU) InstOpSbcA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(3, src)
	er.aluTail(cpu, op)
}

// InstOpAndA implements AND A,r (AND register with accumulator).
func (er *OpsALU) InstOpAndA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(4, src)
	er.aluTail(cpu, op)
}

// InstOpXorA implements XOR A,r (XOR register with accumulator).
func (er *OpsALU) InstOpXorA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(5, src)
	er.aluTail(cpu, op)
}

// InstOpOrA implements OR A,r (OR register with accumulator).
func (er *OpsALU) InstOpOrA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(6, src)
	er.aluTail(cpu, op)
}

// InstOpCpA implements CP A,r (compare register with accumulator).
func (er *OpsALU) InstOpCpA(cpu *Z80) {
	op := cpu.opReg
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(7, src)
	er.aluTail(cpu, op)
}

// aluTail selects the padding chain for an ALU instruction. Immediate and
// (HL) forms take 7 T-states total (work + GetT5Chain0); register-register
// forms take 4 T-states total (work + GetT2Chain0).
func (er *OpsALU) aluTail(cpu *Z80, op uint8) {
	if op&0xC0 == 0xC0 {
		// Immediate form (0xC6, 0xCE, 0xD6, 0xDE, 0xE6, 0xEE, 0xF6, 0xFE): 7 T-states
		cpu.next = er.cu.GetT5Chain0()
	} else if op&0x07 == 6 {
		// (HL) form (0x86, 0x8E, 0x96, 0x9E, 0xA6, 0xAE, 0xB6, 0xBE): 7 T-states
		// With DD/FD prefix: 19 T-states total (4 prefix + 1 INI + 1 work + 13 padding)
		if cpu.indexPrefix != 0 {
			cpu.next = er.cu.GetT13Chain0()
		} else {
			cpu.next = er.cu.GetT5Chain0()
		}
	} else {
		// Register-register form: 4 T-states
		cpu.next = er.cu.GetT2Chain0()
	}
}
