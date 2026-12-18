// ED-prefixed micro-op chains for Z80.
//
// Thin *ControlUnit wrappers over the verified helpers in microops.go:
// IN r,(C) / OUT (C),r (execIn/Out r8, execOut r8), NEG, RETN/RETI,
// LD A,I / LD I,A / LD R,A / LD A,R, IM 0/1/2, RRD/RLD.
package z80

// InstOpIN implements IN r,(C): fetch register, read port (C).
// IN r,(C) is 12 T-states total: INI(1) + work(1) + 10 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpIN(cpu *Z80) {
	reg := (cpu.opByte() >> 3) & 0x07
	port := uint16(cpu.GetC())
	// IN (C) with reg 6: read (HL) — actually IN F,(C) is reg 6
	if reg == 6 {
		cpu.bus.Read(port)
		cpu.f = (cpu.f &^ (FLAG_C | FLAG_N | FLAG_H)) | 0x00
		cpu.next = er.GetT10Chain0()
		return
	}
	cpu.execInReg(reg, port)
	cpu.next = er.GetT10Chain0()
}

// execInReg performs IN r,(C) for register r (0-7).
func (cpu *Z80) execInReg(reg uint8, port uint16) {
	val := cpu.bus.Read(port)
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
	// IN with A: update flags from value
	if reg == 7 {
		cpu.logicFlags(val)
	}
}

// InstOpOUT implements OUT (C),r: fetch register, write port (C).
// OUT (C),r is 12 T-states total: INI(1) + work(1) + 10 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpOUT(cpu *Z80) {
	reg := (cpu.opByte() >> 3) & 0x07
	port := uint16(cpu.GetC())
	// OUT (C) with reg 6: write (HL) — actually OUT (C),F is reg 6
	if reg == 6 {
		val := uint8(cpu.GetHL())
		cpu.bus.Write(port, val)
		cpu.next = er.GetT10Chain0()
		return
	}
	cpu.execOutReg(reg, port)
	cpu.next = er.GetT10Chain0()
}

// execOutReg performs OUT (C),r for register r (0-7).
func (cpu *Z80) execOutReg(reg uint8, port uint16) {
	var val uint8
	switch reg {
	case 0:
		val = cpu.GetByteReg(REG_B)
	case 1:
		val = cpu.GetByteReg(REG_C)
	case 2:
		val = cpu.GetByteReg(REG_D)
	case 3:
		val = cpu.GetByteReg(REG_E)
	case 4:
		val = cpu.GetByteReg(REG_H)
	case 5:
		val = cpu.GetByteReg(REG_L)
	case 7:
		val = cpu.a
	}
	cpu.bus.Write(port, val)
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
// NEG is 16 T-states total: INI(1) + work(1) + 14 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpNEG(cpu *Z80) {
	cpu.execNEG()
	cpu.next = er.GetT14Chain0()
}

// InstOpLDAI implements LD A,I or LD A,R based on opReg bit 4.
// LD A,I / LD A,R is 9 T-states total: INI(1) + work(1) + 7 padding.
//
//go:nosplit
func (er *ControlUnit) InstOpLDAI(cpu *Z80) {
	if cpu.opReg&0x10 != 0 {
		cpu.a = cpu.i
	} else {
		cpu.a = cpu.r
	}
	cpu.logicFlags(cpu.a)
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
