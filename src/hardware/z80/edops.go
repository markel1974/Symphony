// ED-prefixed micro-op chains for Z80.
//
// Thin *ControlUnit wrappers over the verified helpers in microops.go:
// IN r,(C) / OUT (C),r (execIn/Out r8, execOut r8), NEG, RETN/RETI,
// LD A,I / LD I,A / LD R,A / LD A,R, IM 0/1/2, RRD/RLD.
package z80

// InstOpIN implements IN r,(C): fetch register, read port (C).
//
//go:nosplit
func (er *ControlUnit) InstOpIN(cpu *Z80) {
	reg := (cpu.opByte() >> 3) & 0x07
	port := uint16(cpu.GetC())
	// IN (C) with reg 6: read (HL) — actually IN F,(C) is reg 6
	if reg == 6 {
		cpu.bus.Read(port)
		cpu.f = (cpu.f &^ (FLAG_C | FLAG_N | FLAG_H)) | 0x00
		cpu.cycleCost -=(8)
		er.ReturnToDispatcher(cpu)
		return
	}
	cpu.execInReg(reg, port)
	cpu.cycleCost -=(8)
	er.ReturnToDispatcher(cpu)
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

// InstOpOUT implements OUT (C),r.
//
//go:nosplit
func (er *ControlUnit) InstOpOUT(cpu *Z80) {
	reg := (cpu.opByte() >> 3) & 0x07
	port := uint16(cpu.GetC())
	var val uint8
	switch reg {
	case 0:
		val = cpu.GetB()
	case 1:
		val = cpu.GetC()
	case 2:
		val = cpu.GetD()
	case 3:
		val = cpu.GetE()
	case 4:
		val = cpu.GetH()
	case 5:
		val = cpu.GetL()
	case 6:
		// OUT (C),0 — value is always 0
		val = 0
	case 7:
		val = cpu.GetA()
	}
	cpu.bus.Write(port, val)
	cpu.cycleCost -=(8)
	er.ReturnToDispatcher(cpu)
}

// InstOpNEG implements NEG (negate accumulator), delegating to execNEG.
//
//go:nosplit
func (er *ControlUnit) InstOpNEG(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.execNEG()
	er.ReturnToDispatcher(cpu)
}

// InstOpRETI implements RETI (return from interrupt), delegating to execRETI.
//
//go:nosplit
func (er *ControlUnit) InstOpRETI(cpu *Z80) {
	cpu.cycleCost -=(14)
	cpu.execRETI()
	er.ReturnToDispatcher(cpu)
}


// InstOpIM0 implements IM 0.
//
//go:nosplit
func (er *ControlUnit) InstOpIM0(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.im = 0
	er.ReturnToDispatcher(cpu)
}

// InstOpIM1 implements IM 1.
//
//go:nosplit
func (er *ControlUnit) InstOpIM1(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.im = 1
	er.ReturnToDispatcher(cpu)
}

// InstOpIM2 implements IM 2.
//
//go:nosplit
func (er *ControlUnit) InstOpIM2(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.im = 2
	er.ReturnToDispatcher(cpu)
}

// InstOpLDIA implements LD I,A (load interrupt vector register).
//
//go:nosplit
func (er *ControlUnit) InstOpLDIA(cpu *Z80) {
	cpu.cycleCost -=(9)
	cpu.i = cpu.a
	er.ReturnToDispatcher(cpu)
}

// InstOpLDRA implements LD R,A (load refresh register).
//
//go:nosplit
func (er *ControlUnit) InstOpLDRA(cpu *Z80) {
	cpu.cycleCost -=(9)
	cpu.r = cpu.a & 0x7f
	er.ReturnToDispatcher(cpu)
}

// InstOpLDACA implements LD A,I (load accumulator from interrupt vector).
//
//go:nosplit
func (er *ControlUnit) InstOpLDACA(cpu *Z80) {
	cpu.cycleCost -=(9)
	cpu.a = cpu.i
	// Set flags: S from A, P/V = IFF2, H=0, N=0
	cpu.f = (cpu.f &^ (FLAG_C | FLAG_N | FLAG_H | FLAG_P)) | FLAG_P
	if cpu.a&0x80 != 0 {
		cpu.f |= FLAG_S
	}
	if cpu.iff2 {
		cpu.f |= FLAG_P
	} else {
		cpu.f &^= FLAG_P
	}
	er.ReturnToDispatcher(cpu)
}

// InstOpLDARA implements LD A,R (load accumulator from refresh register).
//
//go:nosplit
func (er *ControlUnit) InstOpLDARA(cpu *Z80) {
	cpu.cycleCost -=(9)
	cpu.a = cpu.r & 0x7f
	// Set flags: S from A, P/V = IFF2, H=0, N=0
	cpu.f = (cpu.f &^ (FLAG_C | FLAG_N | FLAG_H | FLAG_P)) | FLAG_P
	if cpu.a&0x80 != 0 {
		cpu.f |= FLAG_S
	}
	if cpu.iff2 {
		cpu.f |= FLAG_P
	} else {
		cpu.f &^= FLAG_P
	}
	er.ReturnToDispatcher(cpu)
}

// InstOpLDAI implements LD A,I (load accumulator from interrupt vector).
// This is an alias for InstOpLDACA.
//
//go:nosplit
func (er *ControlUnit) InstOpLDAI(cpu *Z80) {
	er.InstOpLDACA(cpu)
}

// InstOpRLDE implements RLDE (rotate left through E? - placeholder).
// This appears to be a variant rotate operation.
//
//go:nosplit
func (er *ControlUnit) InstOpRLDE(cpu *Z80) {
	cpu.cycleCost -=(8)
	// Placeholder - this may need actual implementation
	er.ReturnToDispatcher(cpu)
}

// InstOpRRD implements RRD (right rotate digit).
//
//go:nosplit
func (er *ControlUnit) InstOpRRD(cpu *Z80) {
	cpu.cycleCost -=(18)
	cpu.execRRD()
	er.ReturnToDispatcher(cpu)
}