// ED-prefixed micro-op chains for Z80.
//
// Thin *ControlUnit wrappers over the verified helpers in microops.go:
// IN r,(C) / OUT (C),r, NEG, RETN/RETI,
// LD A,I / LD I,A / LD R,A / LD A,R, IM 0/1/2, RRD/RLD.
package z80

// InstOpIN implements IN r,(C) (ED 40-78).
//
// Real hardware (Zilog UM0080 + SST fixtures):
//
//	12 T-states. No operand fetch: the register number comes from
//	bits 3-5 of the ED opcode and the port address from BC:
//
//	  reg  = (opcode >> 3) & 7   ->  0:B 1:C 2:D 3:E 4:H 5:L 6:-- 7:A
//	  port = (B << 8) | C
//
// Flags from the data: S/Z/PV computed, XY = data bits 5/3, H=0, N=0,
// C unchanged. ED 0x70 (reg 6) reads the port but writes no register.
// R advances by 1 here; the ED-prefix fetch adds the second increment.
//
//go:nosplit
func (er *ControlUnit) InstOpIN(cpu *Z80) {
	reg := (cpu.opReg >> 3) & 0x07
	port := (uint16(cpu.GetB()) << 8) | uint16(cpu.GetC())
	// MEMPTR rule: WZ = port + 1, before the destination register is written
	// (matters when reg is B or C).
	cpu.wz = port + 1
	data := cpu.bus.In(port)

	if reg != 6 {
		cpu.setInReg(reg, data)
	}

	c := cpu.GetFlag(FLAG_C)
	cpu.logicFlags(data)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_C, c)

	cpu.next = er.GetT10Chain0()
}

// InstOpOUT implements OUT (C),r (ED 41-79).
//
// Same address rule as IN r,(C); flags are untouched. ED 0x71 (reg 6)
// outputs a zero byte. R was already incremented by the ED-prefix fetch; do
// not increment it again here.
//
//go:nosplit
func (er *ControlUnit) InstOpOUT(cpu *Z80) {
	reg := (cpu.opReg >> 3) & 0x07
	port := (uint16(cpu.GetB()) << 8) | uint16(cpu.GetC())
	// MEMPTR rule: WZ = port + 1, before the source register is read
	// (matters when reg is B or C).
	cpu.wz = port + 1

	var val uint8
	if reg == 6 {
		val = 0 // ED 0x71: OUT (C),0
	} else {
		val = cpu.getInReg(reg)
	}
	cpu.bus.Out(port, val)

	cpu.next = er.GetT10Chain0()
}

// setInReg stores IN data into the register selected by bits 3-5.
func (cpu *Z80) setInReg(reg uint8, val uint8) {
	switch reg {
	case 0:
		cpu.SetByteReg(REG_B, val)
	case 1:
		cpu.SetByteReg(REG_C, val)
	case 2:
		cpu.SetByteReg(REG_D, val)
	case 3:
		cpu.SetByteReg(REG_E, val)
	case 4:
		cpu.SetByteReg(REG_H, val)
	case 5:
		cpu.SetByteReg(REG_L, val)
	case 7:
		cpu.a = val
	}
}

// getInReg returns the register selected by bits 3-5.
func (cpu *Z80) getInReg(reg uint8) uint8 {
	switch reg {
	case 0:
		return cpu.GetByteReg(REG_B)
	case 1:
		return cpu.GetByteReg(REG_C)
	case 2:
		return cpu.GetByteReg(REG_D)
	case 3:
		return cpu.GetByteReg(REG_E)
	case 4:
		return cpu.GetByteReg(REG_H)
	case 5:
		return cpu.GetByteReg(REG_L)
	case 7:
		return cpu.a
	}
	return 0
}

// InstOpIM0 implements IM 0: interrupt mode 0.
// IM 0 is 8 T-states total: INI(1) + work(1) + 6 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpIM0(cpu *Z80) {
	cpu.im = 0
	cpu.next = er.GetT6Chain0()
}

// InstOpIM1 implements IM 1: interrupt mode 1.
// IM 1 is 8 T-states total: INI(1) + work(1) + 6 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpIM1(cpu *Z80) {
	cpu.im = 1
	cpu.next = er.GetT6Chain0()
}

// InstOpIM2 implements IM 2: interrupt mode 2.
// IM 2 is 8 T-states total: INI(1) + work(1) + 6 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpIM2(cpu *Z80) {
	cpu.im = 2
	cpu.next = er.GetT6Chain0()
}

// InstOpNEG implements NEG: A = -A, update flags.
// NEG is 8 T-states total: INI(1) + EDPrefix(1) + work(1) + 5 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpNEG(cpu *Z80) {
	cpu.execNEG()
	cpu.next = er.GetT6Chain0()
}

// InstOpLDAI implements LD A,I (0x57) or LD A,R (0x5F) based on opReg bit 3.
// LD A,I / LD A,R is 9 T-states total: INI(1) + EDPrefix(1) + work(1) + 6 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpLDAI(cpu *Z80) {
	if cpu.opReg&0x08 != 0 {
		cpu.execLDARA() // 0x5F: LD A,R
	} else {
		cpu.execLDARI() // 0x57: LD A,I
	}
	cpu.next = er.GetT7Chain0()
}

// InstOpLDIAR implements LD I,A (0x47) or LD R,A (0x4F) based on opReg bit 3.
// LD I,A / LD R,A is 9 T-states total: INI(1) + work(1) + 7 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpLDIAR(cpu *Z80) {
	if cpu.opReg&0x08 != 0 {
		cpu.r = cpu.a & 0x7f
	} else {
		cpu.i = cpu.a
	}
	cpu.next = er.GetT7Chain0()
}

// InstOpRRD implements RRD: rotate right digits through A and (HL).
// RRD is 18 T-states total: INI(1) + work(1) + 16 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpRRD(cpu *Z80) {
	cpu.execRRD()
	cpu.next = er.GetT16Chain0()
}

// InstOpRLDE implements RLD (ED prefix variant).
// RLD is 18 T-states total: INI(1) + work(1) + 16 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpRLDE(cpu *Z80) {
	cpu.execRLD()
	cpu.next = er.GetT16Chain0()
}

// InstOpEDLDnnrr implements LD (nn),rr (ED 43/53/63/73).
// Stores the selected 16-bit register to the address specified by the two bytes following the opcode.
// The opcode byte has been fetched by InstOpEDPrefix; opReg holds the ED opcode.
// 20 T-states total: INI(1) + EDPrefix(1) + work(1) + 18 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpEDLDnnrr(cpu *Z80) {
	// Fetch the 16-bit address (little-endian)
	addr := cpu.fetchWord()

	// Select register based on bits 4-5 of opReg
	regIdx := (cpu.opReg >> 4) & 3
	var val uint16
	switch regIdx {
	case 0:
		val = cpu.bc
	case 1:
		val = cpu.de
	case 2:
		val = cpu.hl
	case 3:
		val = cpu.sp
	}

	// Store the 16-bit value (low byte first)
	cpu.bus.Write(addr, uint8(val))
	cpu.bus.Write(addr+1, uint8(val>>8))

	// MEMPTR rule: WZ = addr + 1.
	cpu.wz = addr + 1

	// 20 T-states total: INI(1) + EDPrefix(1) + work(1) + 18 via T18Chain0
	cpu.next = er.GetT18Chain0()
}

// InstOpEDLDrrnn implements LD rr,(nn) (ED 4B/5B/6B/7B).
// Loads the selected 16-bit register from the address specified by the two bytes following the opcode.
// The opcode byte has been fetched by InstOpEDPrefix; opReg holds the ED opcode.
// 20 T-states total: INI(1) + EDPrefix(1) + work(1) + 18 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpEDLDrrnn(cpu *Z80) {
	// Fetch the 16-bit address (little-endian)
	addr := cpu.fetchWord()

	// Load the 16-bit value from memory (low byte first)
	val := cpu.fetchWordAt(addr)

	// MEMPTR rule: WZ = addr + 1.
	cpu.wz = addr + 1

	// Select register based on bits 4-5 of opReg
	regIdx := (cpu.opReg >> 4) & 3
	switch regIdx {
	case 0:
		cpu.bc = val
	case 1:
		cpu.de = val
	case 2:
		cpu.hl = val
	case 3:
		cpu.sp = val
	}

	// 20 T-states total: INI(1) + EDPrefix(1) + work(1) + 18 via T18Chain0
	cpu.next = er.GetT18Chain0()
}
