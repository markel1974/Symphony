package z80

// Thin *ControlUnit micro-op bodies for op names the accessors contract
// requires but that had no definition. Each body performs exactly one step of
// its instruction's machine-cycle chain and wires the next micro-op.

// ---- INC / DEC (r) ----

type OpsMissing struct {
	cu *ControlUnit
}

func NewOpsMissing(cu *ControlUnit) *OpsMissing {
	return &OpsMissing{
		cu: cu,
	}
}

// InstOpINC performs the register increment: INC r (4 reg-reg, 11 with (HL)).
func (er *OpsMissing) InstOpINC(cpu *Z80) {
	r := cpu.opReg
	// opReg encoding: 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=(HL), 7=A
	var val uint8
	if r == 6 {
		val = cpu.readEffHL()
	} else if r == 7 {
		val = cpu.GetA()
	} else {
		val = cpu.GetByteReg(r)
	}

	result := cpu.incDecFlags(val, true)

	if r == 6 {
		cpu.writeEffHL(result)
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
func (er *OpsMissing) InstOpDEC(cpu *Z80) {
	r := cpu.opReg
	// opReg encoding: 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=(HL), 7=A
	var val uint8
	if r == 6 {
		val = cpu.readEffHL()
	} else if r == 7 {
		val = cpu.GetA()
	} else {
		val = cpu.GetByteReg(r)
	}

	result := cpu.incDecFlags(val, false)

	if r == 6 {
		cpu.writeEffHL(result)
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
func (er *OpsMissing) InstOpPUSH(cpu *Z80) {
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
			val = cpu.indexReg()
		} else {
			val = cpu.GetHL()
		}
	case 3:
		val = uint16(cpu.GetA())<<8 | uint16(cpu.GetF())
	}
	cpu.pushWord(val)
	cpu.next = er.cu.GetT9Chain0() // 11 total
}

// InstOpPOP pops a 16-bit register from the stack (10 T-states).
func (er *OpsMissing) InstOpPOP(cpu *Z80) {
	// The register pair is encoded in bits 4-5 of the opcode (see InstOpPUSH).
	// Under a DD/FD prefix the HL pair becomes IX/IY (DD E1 / FD E1).
	val := cpu.popWord()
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
func (er *ControlUnit) InstOpEX(cpu *Z80) {
	cpu.de, cpu.hl = cpu.hl, cpu.de
	cpu.next = er.GetT2Chain0() // 4 total
}

// InstOpEX1 exchanges the CPU registers with the alternate set: EXX (4 T-states).
func (er *OpsMissing) InstOpEX1(cpu *Z80) {
	cpu.a, cpu.aP = cpu.aP, cpu.a
	cpu.f, cpu.fP = cpu.fP, cpu.f
	cpu.bc, cpu.bcP = cpu.bcP, cpu.bc
	cpu.de, cpu.deP = cpu.deP, cpu.de
	cpu.hl, cpu.hlP = cpu.hlP, cpu.hl
	cpu.next = er.cu.GetT2Chain0() // 4 total
}

// InstOpEXAF exchanges AF with the alternate AF (4 T-states).
func (er *OpsMissing) InstOpEXAF(cpu *Z80) {
	cpu.a, cpu.aP = cpu.aP, cpu.a
	cpu.f, cpu.fP = cpu.fP, cpu.f
	cpu.next = er.cu.GetT2Chain0() // 4 total
}

// InstOpEXAF1 is an alias of EXAF.
func (er *OpsMissing) InstOpEXAF1(cpu *Z80) {
	er.InstOpEXAF(cpu)
}

// ---- HALT / interrupts ----

// ---- ED special opcodes ----

// ---- ED block ops (single-op entries) ----

// InstOpLDDR1 performs one iteration of LDDR.
func (er *OpsMissing) InstOpLDDR1(cpu *Z80) {
	cpu.execBlockTransfer(false, true)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpCPIR1 performs one iteration of CPIR.
func (er *OpsMissing) InstOpCPIR1(cpu *Z80) {
	cpu.execBlockCompare(true, false)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpCPDR1 performs one iteration of CPDR.
func (er *OpsMissing) InstOpCPDR1(cpu *Z80) {
	cpu.execBlockCompare(false, true)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpINIR1 performs one iteration of INIR.
func (er *ControlUnit) InstOpINIR1(cpu *Z80) {
	cpu.execBlockIn(true, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpINDR1 performs one iteration of INDR.
func (er *OpsMissing) InstOpINDR1(cpu *Z80) {
	cpu.execBlockIn(false, true)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpOTIR1 performs one iteration of OTIR.
func (er *OpsMissing) InstOpOTIR1(cpu *Z80) {
	cpu.execBlockOut(true, false)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpOTDR1 performs one iteration of OTDR.
func (er *ControlUnit) InstOpOTDR1(cpu *Z80) {
	cpu.execBlockOut(false, true)
	er.ReturnToDispatcher(cpu)
}

// ---- ED misc ----

// ---- Interrupt mode ops ----

// ---- Flag ops ----

// ---- Misc ----

// InstOpDJNZ decrements B and jumps if non-zero: DJNZ e (13 taken, 8 not taken).
func (er *OpsMissing) InstOpDJNZ(cpu *Z80) {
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
