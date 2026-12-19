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

// InstOpINC performs the register increment: INC r (4 reg-reg, 11 with (HL)).
func (er *OpsALU) InstOpINC(cpu *Z80) {
	r := cpu.opReg
	// opReg encoding: 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=(HL), 7=A
	var val uint8
	if r == 6 {
		val = cpu.ReadEffHL()
	} else if r == 7 {
		val = cpu.GetA()
	} else {
		val = cpu.GetByteReg(r)
	}

	result := cpu.IncDecFlags(val, true)

	if r == 6 {
		cpu.WriteEffHL(result)
	} else if r == 7 {
		cpu.SetA(result)
	} else {
		cpu.SetByteReg(r, result)
	}

	if r == 6 {
		cpu.next = er.cu.GetT9Chain0() // 11 total
	} else {
		cpu.next = er.cu.GetT2Chain0() // 4 total
	}
}

// InstOpDEC performs the register decrement: DEC r (4 reg-reg, 11 with (HL)).
func (er *OpsALU) InstOpDEC(cpu *Z80) {
	r := cpu.opReg
	// opReg encoding: 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=(HL), 7=A
	var val uint8
	if r == 6 {
		val = cpu.ReadEffHL()
	} else if r == 7 {
		val = cpu.GetA()
	} else {
		val = cpu.GetByteReg(r)
	}

	result := cpu.IncDecFlags(val, false)

	if r == 6 {
		cpu.WriteEffHL(result)
	} else if r == 7 {
		cpu.SetA(result)
	} else {
		cpu.SetByteReg(r, result)
	}

	if r == 6 {
		cpu.next = er.cu.GetT9Chain0() // 11 total
	} else {
		cpu.next = er.cu.GetT2Chain0() // 4 total
	}
}

// ---- INC / DEC 16-bit ----

// ---- PUSH / POP ----

// InstOpPUSH pushes a 16-bit register onto the stack (11 T-states).
func (er *OpsALU) InstOpPUSH(cpu *Z80) {
	// The register pair is encoded in bits 4-5 of the opcode:
	// 0xCx=BC, 0xDx=DE, 0Ex=HL, 0xFx=AF (opReg holds the full opcode).
	// Under a DD/FD prefix the HL pair becomes IX/IY (DD E5 / FD E5).
	var val uint16
	switch (cpu.opReg >> 4) & 0x03 {
	case 0:
		val = cpu.GetBC()
	case 1:
		val = cpu.GetDE()
	case 2:
		if cpu.indexPrefix != 0 {
			val = cpu.IndexReg()
		} else {
			val = cpu.GetHL()
		}
	case 3:
		val = uint16(cpu.GetA())<<8 | uint16(cpu.GetF())
	}
	cpu.PushWord(val)
	cpu.next = er.cu.GetT9Chain0() // 11 total
}

// InstOpPOP pops a 16-bit register from the stack (10 T-states).
func (er *OpsALU) InstOpPOP(cpu *Z80) {
	// The register pair is encoded in bits 4-5 of the opcode (see InstOpPUSH).
	// Under a DD/FD prefix the HL pair becomes IX/IY (DD E1 / FD E1).
	val := cpu.PopWord()
	switch (cpu.opReg >> 4) & 0x03 {
	case 0:
		cpu.SetBC(val)
	case 1:
		cpu.SetDE(val)
	case 2:
		if cpu.indexPrefix == 0xDD {
			cpu.ix = val
		} else if cpu.indexPrefix == 0xFD {
			cpu.iy = val
		} else {
			cpu.SetHL(val)
		}
	case 3:
		cpu.SetA(uint8(val >> 8))
		cpu.SetF(uint8(val))
	}
	cpu.next = er.cu.GetT8Chain0() // 10 total
}

// ---- EX family ----

// InstOpEX exchanges DE and HL (4 T-states).
func (er *OpsALU) InstOpEX(cpu *Z80) {
	cpu.de, cpu.hl = cpu.hl, cpu.de
	cpu.next = er.cu.GetT2Chain0() // 4 total
}

// InstOpEX1 exchanges the CPU registers with the alternate set: EXX (4 T-states).
func (er *OpsALU) InstOpEX1(cpu *Z80) {
	cpu.a, cpu.aP = cpu.aP, cpu.a
	cpu.f, cpu.fP = cpu.fP, cpu.f
	cpu.bc, cpu.bcP = cpu.bcP, cpu.bc
	cpu.de, cpu.deP = cpu.deP, cpu.de
	cpu.hl, cpu.hlP = cpu.hlP, cpu.hl
	cpu.next = er.cu.GetT2Chain0() // 4 total
}

// InstOpEXAF exchanges AF with the alternate AF (4 T-states).
func (er *OpsALU) InstOpEXAF(cpu *Z80) {
	cpu.a, cpu.aP = cpu.aP, cpu.a
	cpu.f, cpu.fP = cpu.fP, cpu.f
	cpu.next = er.cu.GetT2Chain0() // 4 total
}

// InstOpEXAF1 is an alias of EXAF.
func (er *OpsALU) InstOpEXAF1(cpu *Z80) {
	er.InstOpEXAF(cpu)
}

// InstOpADCHL implements ADC HL,rr (16-bit add with carry).
// 15 T-states total: INI(1) + work(1) + 13 padding.
func (er *OpsALU) InstOpADCHL(cpu *Z80) {
	op := cpu.GetOpReg()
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
	cpu.ExecADC16(src, false) // false = ADC

	cpu.next = er.cu.GetT13Chain0()
}

// InstOpSBC16 implements SBC HL,rr (16-bit subtract with carry).
// 15 T-states total: INI(1) + work(1) + 13 padding.
func (er *OpsALU) InstOpSBC16(cpu *Z80) {
	op := cpu.GetOpReg()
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
	cpu.ExecADC16(src, true) // true = SBC

	cpu.next = er.cu.GetT13Chain0()
}

// InstOpINC16 implements INC rr (16-bit increment).
// 6 T-states total: INI(1) + work(1) + 4 padding. With DD/FD prefix the
// prefix handler already accounts for the extra 4 T-states (1 prefix fetch +
// 3 wait states), so no extra padding is added here: INC IX = 4 (prefix) +
// 6 (INC) = 10 T-states, matching real silicon.
func (er *OpsALU) InstOpINC16(cpu *Z80) {
	op := cpu.GetOpReg()
	// Determine which register pair based on opcode
	switch op {
	case 0x03: // INC BC
		cpu.bc++
	case 0x13: // INC DE
		cpu.de++
	case 0x23: // INC HL / INC IX / INC IY
		if cpu.indexPrefix != 0 {
			cpu.IncIndex()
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
	op := cpu.GetOpReg()

	// Determine which register pair based on opcode
	switch op {
	case 0x0B: // DEC BC
		cpu.bc--
	case 0x1B: // DEC DE
		cpu.de--
	case 0x2B: // DEC HL / DEC IX / DEC IY
		if cpu.indexPrefix != 0 {
			cpu.DecIndex()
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
	cpu.ExecRLCA()
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpRRCA implements RRCA (rotate right circular accumulator, 4 T-states).
func (er *OpsALU) InstOpRRCA(cpu *Z80) {
	cpu.ExecRRCA()
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpRLA implements RLA (rotate left accumulator, 4 T-states).
func (er *OpsALU) InstOpRLA(cpu *Z80) {
	cpu.ExecRLA()
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpRRA implements RRA (rotate right accumulator, 4 T-states).
func (er *OpsALU) InstOpRRA(cpu *Z80) {
	cpu.ExecRRA()
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpAddA implements ADD A,r (add register to accumulator).
func (er *OpsALU) InstOpAddA(cpu *Z80) {
	op := cpu.GetOpReg()
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(0, src)
	er.aluTail(cpu, op)
}

// InstOpAdcA implements ADC A,r (add register to accumulator with carry).
func (er *OpsALU) InstOpAdcA(cpu *Z80) {
	op := cpu.GetOpReg()
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(1, src)
	er.aluTail(cpu, op)
}

// InstOpSubA implements SUB A,r (subtract register from accumulator).
func (er *OpsALU) InstOpSubA(cpu *Z80) {
	op := cpu.GetOpReg()
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(2, src)
	er.aluTail(cpu, op)
}

// InstOpSbcA implements SBC A,r (subtract register from accumulator with borrow).
func (er *OpsALU) InstOpSbcA(cpu *Z80) {
	op := cpu.GetOpReg()
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(3, src)
	er.aluTail(cpu, op)
}

// InstOpAndA implements AND A,r (AND register with accumulator).
func (er *OpsALU) InstOpAndA(cpu *Z80) {
	op := cpu.GetOpReg()
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(4, src)
	er.aluTail(cpu, op)
}

// InstOpXorA implements XOR A,r (XOR register with accumulator).
func (er *OpsALU) InstOpXorA(cpu *Z80) {
	op := cpu.GetOpReg()
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(5, src)
	er.aluTail(cpu, op)
}

// InstOpOrA implements OR A,r (OR register with accumulator).
func (er *OpsALU) InstOpOrA(cpu *Z80) {
	op := cpu.GetOpReg()
	src := cpu.ALUSource(op&0x07, op&0xC0 == 0xC0)
	cpu.ALUOp(6, src)
	er.aluTail(cpu, op)
}

// InstOpCpA implements CP A,r (compare register with accumulator).
func (er *OpsALU) InstOpCpA(cpu *Z80) {
	op := cpu.GetOpReg()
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
