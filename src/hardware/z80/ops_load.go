package z80

// ops_load.go — ControlUnit micro-op implementations for load instructions.

// OpsLoad provides Z80 load-instruction micro-operations and schedules their timing through the control unit.
type OpsLoad struct {
	cu *ControlUnit
}

// NewOpsLoad creates an OpsLoad instance using the provided control unit.
func NewOpsLoad(cu *ControlUnit) *OpsLoad {
	return &OpsLoad{
		cu: cu,
	}
}

// ---------------------------------------------------------------------------
// 8-bit loads
// ---------------------------------------------------------------------------

// InstOpLD is the micro-op for 8-bit register-to-register loads (LD r,r').
// Reg-reg: 4 T-states total: INI(1) + work(1) + 2 padding.
// (HL) forms: 7 T-states total: INI(1) + work(1) + 5 padding.
//
//go:nosplit
func (er *OpsLoad) InstOpLD(cpu *Z80) {
	dst := (cpu.opReg >> 3) & 7
	src := cpu.opReg & 7
	val := cpu.GetByteReg(src)
	if dst == 6 {
		// LD (HL),r — store via HL
		cpu.StoreByteHL(val)
		cpu.next = er.cu.GetT5Chain0()
		return
	} else if src == 6 {
		// LD r,(HL) — load via HL
		val = cpu.FetchByteHL()
		cpu.SetByteReg(dst, val)
		cpu.next = er.cu.GetT5Chain0()
		return
	}
	cpu.SetByteReg(dst, val)
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpLDA is the micro-op for LD A,(BC) / LD A,(DE) / LD (BC),A / LD (DE),A.
// 7 T-states total: INI(1) + work(1) + 5 padding.
//
//go:nosplit
func (er *OpsLoad) InstOpLDA(cpu *Z80) {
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
	cpu.next = er.cu.GetT5Chain0()
}

// InstOpLDBCHL is the micro-op for LD BC,(nn) / LD DE,(nn) / LD HL,(nn).
// 11 T-states total: INI(1) + work(1) + 9 padding.
//
//go:nosplit
func (er *OpsLoad) InstOpLDBCHL(cpu *Z80) {
	lo := cpu.FetchByte()
	hi := cpu.FetchByte()
	cpu.SetWordReg((cpu.opReg>>4)&3, uint16(hi)<<8|uint16(lo))
	cpu.next = er.cu.GetT9Chain0()
}

// InstOpLDSPL is the micro-op for LD SP,HL.
// 6 T-states total: INI(1) + work(1) + 4 padding.
//
//go:nosplit
func (er *OpsLoad) InstOpLDSPL(cpu *Z80) {
	cpu.sp = cpu.hl
	cpu.next = er.cu.GetT4Chain0()
}

// InstOpLDPCHL is the micro-op for LD (nn),HL / LD HL,(nn).
// LD HL,(nn): 16 T-states total: INI(1) + work(1) + 13 padding.
// LD (nn),HL: 13 T-states total: INI(1) + work(1) + 11 padding.
//
//go:nosplit
func (er *OpsLoad) InstOpLDPCHL(cpu *Z80) {
	lo := cpu.FetchByte()
	hi := cpu.FetchByte()
	addr := uint16(lo) | uint16(hi)<<8
	if cpu.opReg&0x10 != 0 {
		// LD HL,(nn)
		l := cpu.bus.Read(addr)
		h := cpu.bus.Read(addr + 1)
		cpu.hl = uint16(l) | uint16(h)<<8
		cpu.next = er.cu.GetT13Chain0()
	} else {
		// LD (nn),HL
		cpu.bus.Write(addr, uint8(cpu.hl))
		cpu.bus.Write(addr+1, uint8(cpu.hl>>8))
		cpu.next = er.cu.GetT11Chain0()
	}
}

// InstOpLDSPHL is the micro-op for LD SP,HL (or LD SP,IX/IY with DD/FD prefix).
// 6 T-states total: INI(1) + work(1) + 4 padding.
//
//go:nosplit
func (er *OpsLoad) InstOpLDSPHL(cpu *Z80) {
	switch cpu.indexPrefix {
	case 0xDD:
		cpu.sp = cpu.ix
	case 0xFD:
		cpu.sp = cpu.iy
	default:
		cpu.sp = cpu.hl
	}
	cpu.next = er.cu.GetT4Chain0()
}

// InstOpLDSPnn is the micro-op for LD SP,nn (opcode 0x31).
// 10 T-states total: INI(1) + work(1) + 8 padding.
//
//go:nosplit
func (er *OpsLoad) InstOpLDSPnn(cpu *Z80) {
	lo := cpu.FetchByte()
	hi := cpu.FetchByte()
	cpu.sp = uint16(lo) | uint16(hi)<<8
	cpu.next = er.cu.GetT8Chain0()
}

// InstOpLDAI1 is the micro-op for LD A,I / LD A,R.
// 9 T-states total: INI(1) + work(1) + 7 padding.
//
//go:nosplit
func (er *OpsLoad) InstOpLDAI1(cpu *Z80) {
	if cpu.opReg&0x10 != 0 {
		cpu.a = cpu.i
	} else {
		cpu.a = cpu.r
	}
	cpu.LogicFlags(cpu.a)
	cpu.next = er.cu.GetT7Chain0()
}

// InstOpLDAI2 is the micro-op for LD (BC),HL / LD (DE),HL.
// 10 T-states total: INI(1) + work(1) + 8 padding.
//
//go:nosplit
func (er *OpsLoad) InstOpLDAI2(cpu *Z80) {
	if cpu.opReg&0x10 != 0 {
		cpu.bus.Write(cpu.de, uint8(cpu.hl))
		cpu.bus.Write(cpu.de+1, uint8(cpu.hl>>8))
	} else {
		cpu.bus.Write(cpu.bc, uint8(cpu.hl))
		cpu.bus.Write(cpu.bc+1, uint8(cpu.hl>>8))
	}
	cpu.next = er.cu.GetT8Chain0()
}

// InstOpLDAI3 is the micro-op for LD HL,(BC) / LD HL,(DE).
// 10 T-states total: INI(1) + work(1) + 8 padding.
//
//go:nosplit
func (er *OpsLoad) InstOpLDAI3(cpu *Z80) {
	if cpu.opReg&0x10 != 0 {
		l := cpu.bus.Read(cpu.de)
		h := cpu.bus.Read(cpu.de + 1)
		cpu.hl = uint16(l) | uint16(h)<<8
	} else {
		l := cpu.bus.Read(cpu.bc)
		h := cpu.bus.Read(cpu.bc + 1)
		cpu.hl = uint16(l) | uint16(h)<<8
	}
	cpu.next = er.cu.GetT8Chain0()
}
