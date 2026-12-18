// ALU micro-op chains for Z80 arithmetic and logic operations.
//
// These methods implement the Z80 ALU instruction chains: ADD, ADC, SUB, SBC,
// AND, XOR, OR, CP. Each chain executes one micro-step and updates the CPU
// state accordingly, using verified helpers from microops.go.

package z80

// InstOpADD implements the ADD A,n and ADD A,r micro-op chains.
func (er *ControlUnit) InstOpADD(cpu *Z80) {
	cpu.cycleCost -=(4)
	op := cpu.opReg
	
	// Fetch source operand based on register code
	var src uint8
	reg := op & 0x07
	switch reg {
	case 0: // B
		src = uint8(cpu.bc >> 8)
	case 1: // C
		src = uint8(cpu.bc & 0xff)
	case 2: // D
		src = uint8(cpu.de >> 8)
	case 3: // E
		src = uint8(cpu.de & 0xff)
	case 4: // H
		src = uint8(cpu.hl >> 8)
	case 5: // L
		src = uint8(cpu.hl & 0xff)
	case 6: // (HL) or (IX+d)
		src = cpu.readEffHL()
	case 7: // A
		src = cpu.a
	}
	
	// Use verified ALU operation
	cpu.aluOp(0, src) // 0 = ADD A,v
	
	cpu.cycleCost -=(3) // Additional cycles for operand fetch
	cpu.next = er.InstOpINI
}

// InstOpADC implements the ADC A,n and ADC A,r micro-op chains.
func (er *ControlUnit) InstOpADC(cpu *Z80) {
	cpu.cycleCost -=(4)
	op := cpu.opReg
	
	// Fetch source operand
	var src uint8
	reg := op & 0x07
	switch reg {
	case 0: // B
		src = uint8(cpu.bc >> 8)
	case 1: // C
		src = uint8(cpu.bc & 0xff)
	case 2: // D
		src = uint8(cpu.de >> 8)
	case 3: // E
		src = uint8(cpu.de & 0xff)
	case 4: // H
		src = uint8(cpu.hl >> 8)
	case 5: // L
		src = uint8(cpu.hl & 0xff)
	case 6: // (HL) or (IX+d)
		src = cpu.readEffHL()
	case 7: // A
		src = cpu.a
	}
	
	// Use verified ALU operation
	cpu.aluOp(1, src) // 1 = ADC A,v
	
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpINI
}

// InstOpSUB implements the SUB n and SUB r micro-op chains.
func (er *ControlUnit) InstOpSUB(cpu *Z80) {
	cpu.cycleCost -=(4)
	op := cpu.opReg
	
	// Fetch source operand
	var src uint8
	reg := op & 0x07
	switch reg {
	case 0: // B
		src = uint8(cpu.bc >> 8)
	case 1: // C
		src = uint8(cpu.bc & 0xff)
	case 2: // D
		src = uint8(cpu.de >> 8)
	case 3: // E
		src = uint8(cpu.de & 0xff)
	case 4: // H
		src = uint8(cpu.hl >> 8)
	case 5: // L
		src = uint8(cpu.hl & 0xff)
	case 6: // (HL) or (IX+d)
		src = cpu.readEffHL()
	case 7: // A
		src = cpu.a
	}
	
	// Use verified ALU operation
	cpu.aluOp(2, src) // 2 = SUB v
	
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpINI
}

// InstOpSBC implements the SBC A,n and SBC A,r micro-op chains.
func (er *ControlUnit) InstOpSBC(cpu *Z80) {
	cpu.cycleCost -=(4)
	op := cpu.opReg
	
	// Fetch source operand
	var src uint8
	reg := op & 0x07
	switch reg {
	case 0: // B
		src = uint8(cpu.bc >> 8)
	case 1: // C
		src = uint8(cpu.bc & 0xff)
	case 2: // D
		src = uint8(cpu.de >> 8)
	case 3: // E
		src = uint8(cpu.de & 0xff)
	case 4: // H
		src = uint8(cpu.hl >> 8)
	case 5: // L
		src = uint8(cpu.hl & 0xff)
	case 6: // (HL) or (IX+d)
		src = cpu.readEffHL()
	case 7: // A
		src = cpu.a
	}
	
	// Use verified ALU operation
	cpu.aluOp(3, src) // 3 = SBC A,v
	
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpINI
}

// InstOpAND implements the AND n and AND r micro-op chains.
func (er *ControlUnit) InstOpAND(cpu *Z80) {
	cpu.cycleCost -=(4)
	op := cpu.opReg
	
	// Fetch source operand
	var src uint8
	reg := op & 0x07
	switch reg {
	case 0: // B
		src = uint8(cpu.bc >> 8)
	case 1: // C
		src = uint8(cpu.bc & 0xff)
	case 2: // D
		src = uint8(cpu.de >> 8)
	case 3: // E
		src = uint8(cpu.de & 0xff)
	case 4: // H
		src = uint8(cpu.hl >> 8)
	case 5: // L
		src = uint8(cpu.hl & 0xff)
	case 6: // (HL) or (IX+d)
		src = cpu.readEffHL()
	case 7: // A
		src = cpu.a
	}
	
	// Use verified ALU operation
	cpu.aluOp(4, src) // 4 = AND v
	
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpINI
}

// InstOpXOR implements the XOR n and XOR r micro-op chains.
func (er *ControlUnit) InstOpXOR(cpu *Z80) {
	cpu.cycleCost -=(4)
	op := cpu.opReg
	
	// Fetch source operand
	var src uint8
	reg := op & 0x07
	switch reg {
	case 0: // B
		src = uint8(cpu.bc >> 8)
	case 1: // C
		src = uint8(cpu.bc & 0xff)
	case 2: // D
		src = uint8(cpu.de >> 8)
	case 3: // E
		src = uint8(cpu.de & 0xff)
	case 4: // H
		src = uint8(cpu.hl >> 8)
	case 5: // L
		src = uint8(cpu.hl & 0xff)
	case 6: // (HL) or (IX+d)
		src = cpu.readEffHL()
	case 7: // A
		src = cpu.a
	}
	
	// Use verified ALU operation
	cpu.aluOp(5, src) // 5 = XOR v
	
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpINI
}

// InstOpOR implements the OR n and OR r micro-op chains.
func (er *ControlUnit) InstOpOR(cpu *Z80) {
	cpu.cycleCost -=(4)
	op := cpu.opReg
	
	// Fetch source operand
	var src uint8
	reg := op & 0x07
	switch reg {
	case 0: // B
		src = uint8(cpu.bc >> 8)
	case 1: // C
		src = uint8(cpu.bc & 0xff)
	case 2: // D
		src = uint8(cpu.de >> 8)
	case 3: // E
		src = uint8(cpu.de & 0xff)
	case 4: // H
		src = uint8(cpu.hl >> 8)
	case 5: // L
		src = uint8(cpu.hl & 0xff)
	case 6: // (HL) or (IX+d)
		src = cpu.readEffHL()
	case 7: // A
		src = cpu.a
	}
	
	// Use verified ALU operation
	cpu.aluOp(6, src) // 6 = OR v
	
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpINI
}

// InstOpCP implements the CP n and CP r micro-op chains.
func (er *ControlUnit) InstOpCP(cpu *Z80) {
	cpu.cycleCost -=(4)
	op := cpu.opReg
	
	// Fetch source operand
	var src uint8
	reg := op & 0x07
	switch reg {
	case 0: // B
		src = uint8(cpu.bc >> 8)
	case 1: // C
		src = uint8(cpu.bc & 0xff)
	case 2: // D
		src = uint8(cpu.de >> 8)
	case 3: // E
		src = uint8(cpu.de & 0xff)
	case 4: // H
		src = uint8(cpu.hl >> 8)
	case 5: // L
		src = uint8(cpu.hl & 0xff)
	case 6: // (HL) or (IX+d)
		src = cpu.readEffHL()
	case 7: // A
		src = cpu.a
	}
	
	// Use verified ALU operation
	cpu.aluOp(7, src) // 7 = CP v
	
	cpu.cycleCost -=(3)
	cpu.next = er.InstOpINI
}