package z80

// OpsStack coordinates stack-related operations for the execution control flow.
type OpsStack struct {
	cu *ControlUnit
}

// NewOpsStack creates an OpsStack bound to the provided control unit.
func NewOpsStack(cu *ControlUnit) *OpsStack {
	return &OpsStack{
		cu: cu,
	}
}

// InstOpPUSH pushes a 16-bit register onto the stack (11 T-states).
func (er *OpsStack) InstOpPUSH(cpu *Z80) {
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
func (er *OpsStack) InstOpPOP(cpu *Z80) {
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
