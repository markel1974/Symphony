package z80

// load.go — ControlUnit micro-op implementations for load instructions.

// ---------------------------------------------------------------------------
// 8-bit loads
// ---------------------------------------------------------------------------

// InstOpLD is the micro-op for 8-bit register-to-register loads (LD r,r').
func (er *ControlUnit) InstOpLD(cpu *Z80) {
	dst := (cpu.opReg >> 3) & 7
	src := cpu.opReg & 7
	val := cpu.GetByteReg(src)
	if dst == 6 {
		// LD (HL),r — store via HL
		cpu.storeByteHL(val)
		cpu.cycleCost -=(5)
	} else if src == 6 {
		// LD r,(HL) — load via HL
		val = cpu.fetchByteHL()
		cpu.SetByteReg(dst, val)
		cpu.cycleCost -=(5)
	} else {
		cpu.SetByteReg(dst, val)
		cpu.cycleCost -=(4)
	}
	er.ReturnToDispatcher(cpu)
}

// InstOpLDA is the micro-op for LD A,(BC) / LD A,(DE) / LD (BC),A / LD (DE),A.
func (er *ControlUnit) InstOpLDA(cpu *Z80) {
	switch cpu.opReg & 0x3F {
	case 0x0A: // LD A,(BC)
		cpu.a = cpu.bus.Read(cpu.bc)
	case 0x1A: // LD A,(DE)
		cpu.a = cpu.bus.Read(cpu.de)
	case 0x02: // LD (BC),A
		cpu.bus.Write(cpu.bc, cpu.a)
	case 0x12: // LD (DE),A
		cpu.bus.Write(cpu.de, cpu.a)
	}
	cpu.cycleCost -=(7)
	er.ReturnToDispatcher(cpu)
}

// InstOpLDBCHL is the micro-op for LD BC,(nn) / LD DE,(nn) / LD HL,(nn).
func (er *ControlUnit) InstOpLDBCHL(cpu *Z80) {
	lo := cpu.fetchByte()
	hi := cpu.fetchByte()
	cpu.SetWordReg((cpu.opReg>>4)&3, uint16(hi)<<8|uint16(lo))
	cpu.cycleCost -=(11)
	er.ReturnToDispatcher(cpu)
}

// InstOpLDSPL is the micro-op for LD SP,HL.
func (er *ControlUnit) InstOpLDSPL(cpu *Z80) {
	cpu.sp = cpu.hl
	cpu.cycleCost -=(6)
	er.ReturnToDispatcher(cpu)
}

// InstOpLDPCHL is the micro-op for LD (nn),HL / LD HL,(nn).
func (er *ControlUnit) InstOpLDPCHL(cpu *Z80) {
	lo := cpu.fetchByte()
	hi := cpu.fetchByte()
	addr := uint16(lo) | uint16(hi)<<8
	if cpu.opReg&0x10 != 0 {
		// LD HL,(nn)
		l := cpu.bus.Read(addr)
		h := cpu.bus.Read(addr+1)
		cpu.hl = uint16(l) | uint16(h)<<8
		cpu.cycleCost -=(16)
	} else {
		// LD (nn),HL
		cpu.bus.Write(addr, uint8(cpu.hl))
		cpu.bus.Write(addr+1, uint8(cpu.hl>>8))
		cpu.cycleCost -=(13)
	}
	er.ReturnToDispatcher(cpu)
}

// InstOpLDSPHL is the micro-op for LD SP,HL.
func (er *ControlUnit) InstOpLDSPHL(cpu *Z80) {
	cpu.sp = cpu.hl
	cpu.cycleCost -=(6)
	er.ReturnToDispatcher(cpu)
}

// InstOpLDAI1 is the micro-op for LD A,I / LD A,R.
func (er *ControlUnit) InstOpLDAI1(cpu *Z80) {
	if cpu.opReg&0x10 != 0 {
		cpu.a = cpu.i
	} else {
		cpu.a = cpu.r
	}
	cpu.logicFlags(cpu.a)
	cpu.cycleCost -=(9)
	er.ReturnToDispatcher(cpu)
}

// InstOpLDIAR is the micro-op for LD I,A / LD R,A.
func (er *ControlUnit) InstOpLDIAR(cpu *Z80) {
	if cpu.opReg&0x10 != 0 {
		cpu.i = cpu.a
	} else {
		cpu.r = cpu.a & 0x7f
	}
	cpu.cycleCost -=(9)
	er.ReturnToDispatcher(cpu)
}

// InstOpLDAI2 is the micro-op for LD (BC),HL / LD (DE),HL.
func (er *ControlUnit) InstOpLDAI2(cpu *Z80) {
	if cpu.opReg&0x10 != 0 {
		cpu.bus.Write(cpu.de, uint8(cpu.hl))
		cpu.bus.Write(cpu.de+1, uint8(cpu.hl>>8))
	} else {
		cpu.bus.Write(cpu.bc, uint8(cpu.hl))
		cpu.bus.Write(cpu.bc+1, uint8(cpu.hl>>8))
	}
	cpu.cycleCost -=(10)
	er.ReturnToDispatcher(cpu)
}

// InstOpLDAI3 is the micro-op for LD HL,(BC) / LD HL,(DE).
func (er *ControlUnit) InstOpLDAI3(cpu *Z80) {
	if cpu.opReg&0x10 != 0 {
		l := cpu.bus.Read(cpu.de)
		h := cpu.bus.Read(cpu.de+1)
		cpu.hl = uint16(l) | uint16(h)<<8
	} else {
		l := cpu.bus.Read(cpu.bc)
		h := cpu.bus.Read(cpu.bc+1)
		cpu.hl = uint16(l) | uint16(h)<<8
	}
	cpu.cycleCost -=(10)
	er.ReturnToDispatcher(cpu)
}