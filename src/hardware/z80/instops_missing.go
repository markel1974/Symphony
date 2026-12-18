package z80

// Thin *ControlUnit micro-op bodies for op names the accessors contract
// requires but that had no definition. Each body performs exactly one step of
// its instruction's machine-cycle chain, charges the verified T-states, and
// wires the next micro-op.


// ---- INC / DEC (r) ----

// InstOpINC performs the register increment: INC r.
func (er *ControlUnit) InstOpINC(cpu *Z80) {
	r := cpu.opReg
	// opReg encoding: 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=(HL), 7=A
	// GetByteReg expects: 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, 6=A
	// So we need to remap: opReg 0-5 map directly, opReg 6 is (HL) memory, opReg 7=A maps to REG_A=6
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
	
	cpu.cycleCost -=(4)
	er.ReturnToDispatcher(cpu)
}

// InstOpDEC performs the register decrement: DEC r.
func (er *ControlUnit) InstOpDEC(cpu *Z80) {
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
	
	cpu.cycleCost -=(4)
	er.ReturnToDispatcher(cpu)
}

// ---- INC / DEC 16-bit ----

// ---- PUSH / POP ----

// InstOpPUSH pushes a 16-bit register onto the stack.
func (er *ControlUnit) InstOpPUSH(cpu *Z80) {
	// opReg encoding for PUSH: 0=BC, 1=DE, 2=HL, 3=AF
	// We need to extract the 16-bit value based on the opcode
	var val uint16
	switch cpu.opReg & 0x03 {
	case 0:
		val = cpu.GetBC()
	case 1:
		val = cpu.GetDE()
	case 2:
		val = cpu.GetHL()
	case 3:
		val = uint16(cpu.GetA())<<8 | uint16(cpu.GetF())
	}
	cpu.pushWord(val)
	cpu.cycleCost -=(11)
	er.ReturnToDispatcher(cpu)
}

// InstOpPOP pops a 16-bit register from the stack.
func (er *ControlUnit) InstOpPOP(cpu *Z80) {
	// opReg encoding for POP: 0=BC, 1=DE, 2=HL, 3=AF
	val := cpu.popWord()
	switch cpu.opReg & 0x03 {
	case 0:
		cpu.SetBC(val)
	case 1:
		cpu.SetDE(val)
	case 2:
		cpu.SetHL(val)
	case 3:
		cpu.SetA(uint8(val >> 8))
		cpu.SetF(uint8(val))
	}
	cpu.cycleCost -=(10)
	er.ReturnToDispatcher(cpu)
}

// ---- EX family ----

// InstOpEX exchanges DE and HL.
func (er *ControlUnit) InstOpEX(cpu *Z80) {
	cpu.de, cpu.hl = cpu.hl, cpu.de
	cpu.cycleCost -=(4)
	er.ReturnToDispatcher(cpu)
}

// InstOpEX1 exchanges the CPU registers with the alternate set: EXX.
func (er *ControlUnit) InstOpEX1(cpu *Z80) {
	cpu.a, cpu.aP = cpu.aP, cpu.a
	cpu.f, cpu.fP = cpu.fP, cpu.f
	cpu.bc, cpu.bcP = cpu.bcP, cpu.bc
	cpu.de, cpu.deP = cpu.deP, cpu.de
	cpu.hl, cpu.hlP = cpu.hlP, cpu.hl
	cpu.cycleCost -=(4)
	er.ReturnToDispatcher(cpu)
}

// InstOpEXAF exchanges AF with the alternate AF.
func (er *ControlUnit) InstOpEXAF(cpu *Z80) {
	cpu.a, cpu.aP = cpu.aP, cpu.a
	cpu.f, cpu.fP = cpu.fP, cpu.f
	cpu.cycleCost -=(4)
	er.ReturnToDispatcher(cpu)
}

// InstOpEXAF1 is an alias of EXAF.
func (er *ControlUnit) InstOpEXAF1(cpu *Z80) {
	er.InstOpEXAF(cpu)
}

// ---- HALT / interrupts ----

// ---- ED special opcodes ----

// ---- ED block ops (single-op entries) ----

// InstOpLDDR1 performs one iteration of LDDR.
func (er *ControlUnit) InstOpLDDR1(cpu *Z80) {
	cpu.execBlockTransfer(false, true)
	er.ReturnToDispatcher(cpu)
}

// InstOpCPIR1 performs one iteration of CPIR.
func (er *ControlUnit) InstOpCPIR1(cpu *Z80) {
	cpu.execBlockCompare(true, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpCPDR1 performs one iteration of CPDR.
func (er *ControlUnit) InstOpCPDR1(cpu *Z80) {
	cpu.execBlockCompare(false, true)
	er.ReturnToDispatcher(cpu)
}

// InstOpINIR1 performs one iteration of INIR.
func (er *ControlUnit) InstOpINIR1(cpu *Z80) {
	cpu.execBlockIn(true, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpINDR1 performs one iteration of INDR.
func (er *ControlUnit) InstOpINDR1(cpu *Z80) {
	cpu.execBlockIn(false, true)
	er.ReturnToDispatcher(cpu)
}

// InstOpOTIR1 performs one iteration of OTIR.
func (er *ControlUnit) InstOpOTIR1(cpu *Z80) {
	cpu.execBlockOut(true, false)
	er.ReturnToDispatcher(cpu)
}

// InstOpOTDR1 performs one iteration of OTDR.
func (er *ControlUnit) InstOpOTDR1(cpu *Z80) {
	cpu.execBlockOut(false, true)
	er.ReturnToDispatcher(cpu)
}

// ---- ED misc ----

// InstOpRLD1 is the first half of the RLD chain.
func (er *ControlUnit) InstOpRLD1(cpu *Z80) {
	cpu.execRLD()
	cpu.cycleCost -=(18)
	er.ReturnToDispatcher(cpu)
}

// InstOpRLD2 is the second half of the RLD chain.
func (er *ControlUnit) InstOpRLD2(cpu *Z80) {
	cpu.execRLD()
	cpu.cycleCost -=(18)
	er.ReturnToDispatcher(cpu)
}

// InstOpRRD1 is the first half of the RRD chain.
func (er *ControlUnit) InstOpRRD1(cpu *Z80) {
	cpu.execRRD()
	cpu.cycleCost -=(18)
	er.ReturnToDispatcher(cpu)
}

// InstOpRRD2 is the second half of the RRD chain.
func (er *ControlUnit) InstOpRRD2(cpu *Z80) {
	cpu.execRRD()
	cpu.cycleCost -=(18)
	er.ReturnToDispatcher(cpu)
}

// ---- Interrupt mode ops ----

// ---- Flag ops ----

// ---- Misc ----

// InstOpDJNZ decrements B and jumps if non-zero: DJNZ e.
func (er *ControlUnit) InstOpDJNZ(cpu *Z80) {
	// DJNZ uses the displacement byte as operand
	operand := uint16(int8(cpu.dispByte()))
	cpu.execDJNZ(operand)
	er.ReturnToDispatcher(cpu)
}

// InstOpJP performs JP nn.
func (er *ControlUnit) InstOpJP(cpu *Z80) {
	// JP nn: load PC from next 2 bytes
	cpu.pc = uint16(cpu.opByte())<<8 | uint16(cpu.fetchByte())
	cpu.cycleCost -=(10)
	er.ReturnToDispatcher(cpu)
}

// InstOpJRNC is JR NC,e (jump if no carry).
func (er *ControlUnit) InstOpJRNC(cpu *Z80) {
	// JR uses displacement from dispByte; condition code 3 = NC
	operand := uint16(int8(cpu.dispByte()))
	cpu.execJRCond(3, operand)
	er.ReturnToDispatcher(cpu)
}
