// Additional micro-op wrappers for accumulator rotates and ALU operations.
//
// These provide the InstOp* methods needed by the mode table in control_unit.go.

package z80

// InstOpRLCA implements RLCA (rotate left circular accumulator).
func (er *ControlUnit) InstOpRLCA(cpu *Z80) {
	cpu.charge(4)
	cpu.execRLCA()
	cpu.next = er.GetInstOpINI()
}

// InstOpRRCA implements RRCA (rotate right circular accumulator).
func (er *ControlUnit) InstOpRRCA(cpu *Z80) {
	cpu.charge(4)
	cpu.execRRCA()
	cpu.next = er.GetInstOpINI()
}

// InstOpRLA implements RLA (rotate left accumulator).
func (er *ControlUnit) InstOpRLA(cpu *Z80) {
	cpu.charge(4)
	cpu.execRLA()
	cpu.next = er.GetInstOpINI()
}

// InstOpRRA implements RRA (rotate right accumulator).
func (er *ControlUnit) InstOpRRA(cpu *Z80) {
	cpu.charge(4)
	cpu.execRRA()
	cpu.next = er.GetInstOpINI()
}

// InstOpAddA implements ADD A,r (add register to accumulator).
func (er *ControlUnit) InstOpAddA(cpu *Z80) {
	cpu.charge(4)
	op := cpu.opReg
	r := op & 0x07
	var val uint8
	switch r {
	case 0: val = cpu.GetB()
	case 1: val = cpu.GetC()
	case 2: val = cpu.GetD()
	case 3: val = cpu.GetE()
	case 4: val = cpu.GetH()
	case 5: val = cpu.GetL()
	case 6: val = cpu.readEffHL()
	case 7: val = cpu.a
	}
	cpu.aluOp(0, val) // 0 = ADD
	cpu.next = er.GetInstOpINI()
}

// InstOpAdcA implements ADC A,r (add register to accumulator with carry).
func (er *ControlUnit) InstOpAdcA(cpu *Z80) {
	cpu.charge(4)
	op := cpu.opReg
	r := op & 0x07
	var val uint8
	switch r {
	case 0: val = cpu.GetB()
	case 1: val = cpu.GetC()
	case 2: val = cpu.GetD()
	case 3: val = cpu.GetE()
	case 4: val = cpu.GetH()
	case 5: val = cpu.GetL()
	case 6: val = cpu.readEffHL()
	case 7: val = cpu.a
	}
	cpu.aluOp(1, val) // 1 = ADC
	cpu.next = er.GetInstOpINI()
}

// InstOpSubA implements SUB A,r (subtract register from accumulator).
func (er *ControlUnit) InstOpSubA(cpu *Z80) {
	cpu.charge(4)
	op := cpu.opReg
	r := op & 0x07
	var val uint8
	switch r {
	case 0: val = cpu.GetB()
	case 1: val = cpu.GetC()
	case 2: val = cpu.GetD()
	case 3: val = cpu.GetE()
	case 4: val = cpu.GetH()
	case 5: val = cpu.GetL()
	case 6: val = cpu.readEffHL()
	case 7: val = cpu.a
	}
	cpu.aluOp(2, val) // 2 = SUB
	cpu.next = er.GetInstOpINI()
}

// InstOpSbcA implements SBC A,r (subtract register from accumulator with borrow).
func (er *ControlUnit) InstOpSbcA(cpu *Z80) {
	cpu.charge(4)
	op := cpu.opReg
	r := op & 0x07
	var val uint8
	switch r {
	case 0: val = cpu.GetB()
	case 1: val = cpu.GetC()
	case 2: val = cpu.GetD()
	case 3: val = cpu.GetE()
	case 4: val = cpu.GetH()
	case 5: val = cpu.GetL()
	case 6: val = cpu.readEffHL()
	case 7: val = cpu.a
	}
	cpu.aluOp(3, val) // 3 = SBC
	cpu.next = er.GetInstOpINI()
}

// InstOpAndA implements AND A,r (AND register with accumulator).
func (er *ControlUnit) InstOpAndA(cpu *Z80) {
	cpu.charge(4)
	op := cpu.opReg
	r := op & 0x07
	var val uint8
	switch r {
	case 0: val = cpu.GetB()
	case 1: val = cpu.GetC()
	case 2: val = cpu.GetD()
	case 3: val = cpu.GetE()
	case 4: val = cpu.GetH()
	case 5: val = cpu.GetL()
	case 6: val = cpu.readEffHL()
	case 7: val = cpu.a
	}
	cpu.aluOp(4, val) // 4 = AND
	cpu.next = er.GetInstOpINI()
}

// InstOpXorA implements XOR A,r (XOR register with accumulator).
func (er *ControlUnit) InstOpXorA(cpu *Z80) {
	cpu.charge(4)
	op := cpu.opReg
	r := op & 0x07
	var val uint8
	switch r {
	case 0: val = cpu.GetB()
	case 1: val = cpu.GetC()
	case 2: val = cpu.GetD()
	case 3: val = cpu.GetE()
	case 4: val = cpu.GetH()
	case 5: val = cpu.GetL()
	case 6: val = cpu.readEffHL()
	case 7: val = cpu.a
	}
	cpu.aluOp(5, val) // 5 = XOR
	cpu.next = er.GetInstOpINI()
}

// InstOpOrA implements OR A,r (OR register with accumulator).
func (er *ControlUnit) InstOpOrA(cpu *Z80) {
	cpu.charge(4)
	op := cpu.opReg
	r := op & 0x07
	var val uint8
	switch r {
	case 0: val = cpu.GetB()
	case 1: val = cpu.GetC()
	case 2: val = cpu.GetD()
	case 3: val = cpu.GetE()
	case 4: val = cpu.GetH()
	case 5: val = cpu.GetL()
	case 6: val = cpu.readEffHL()
	case 7: val = cpu.a
	}
	cpu.aluOp(6, val) // 6 = OR
	cpu.next = er.GetInstOpINI()
}

// InstOpCpA implements CP A,r (compare register with accumulator).
func (er *ControlUnit) InstOpCpA(cpu *Z80) {
	cpu.charge(4)
	op := cpu.opReg
	r := op & 0x07
	var val uint8
	switch r {
	case 0: val = cpu.GetB()
	case 1: val = cpu.GetC()
	case 2: val = cpu.GetD()
	case 3: val = cpu.GetE()
	case 4: val = cpu.GetH()
	case 5: val = cpu.GetL()
	case 6: val = cpu.readEffHL()
	case 7: val = cpu.a
	}
	cpu.aluOp(7, val) // 7 = CP
	cpu.next = er.GetInstOpINI()
}