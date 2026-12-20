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

// InstOpLD8RegReg implements LD r,r' (4 T-states).
func (er *OpsLoad) InstOpLD8RegReg(cpu *Z80) {
	cpu.SetReg8Idx((cpu.opReg>>3)&7, cpu.GetReg8Idx(cpu.opReg&7))
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpLD8ImmA implements LD A,n (7 T-states).
func (er *OpsLoad) InstOpLD8ImmA(cpu *Z80) {
	cpu.SetA(cpu.FetchByte())
	cpu.next = er.cu.GetT5Chain0()
}

// InstOpLD8ImmReg implements LD r,n for r in {B,C,D,E,H,L} (7 T-states).
func (er *OpsLoad) InstOpLD8ImmReg(cpu *Z80) {
	// The register is encoded in bits 3-5 of the opcode: (op >> 3) & 0x07
	reg := (cpu.opReg >> 3) & 0x07
	cpu.SetReg8Idx(reg, cpu.FetchByte())
	cpu.next = er.cu.GetT5Chain0()
}

// InstOpLD8HL implements LD r,(HL) (7 T-states; 19 with DD/FD prefix).
func (er *OpsLoad) InstOpLD8HL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.DispByte() // Compute effAddr from displacement
	}
	cpu.SetByteReg((cpu.opReg>>3)&7, cpu.ReadEffHL())
	if cpu.indexPrefix != 0 {
		cpu.next = er.cu.GetT13Chain0() // 4 prefix + 1 INI + 1 work + 13 padding = 19T
	} else {
		cpu.next = er.cu.GetT5Chain0() // 1 INI + 1 work + 5 padding = 7T
	}
}

// InstOpLD8RegHL implements LD (HL),r (7 T-states; 19 with DD/FD prefix).
func (er *OpsLoad) InstOpLD8RegHL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.DispByte() // Compute effAddr from displacement
	}
	cpu.WriteEffHL(cpu.GetByteReg(cpu.opReg & 7))
	if cpu.indexPrefix != 0 {
		cpu.next = er.cu.GetT13Chain0() // 4 prefix + 1 INI + 1 work + 13 padding = 19T
	} else {
		cpu.next = er.cu.GetT5Chain0() // 1 INI + 1 work + 5 padding = 7T
	}
}

// InstOpLD8ImmHL implements LD (HL),n (10 T-states; 19 with DD/FD prefix).
func (er *OpsLoad) InstOpLD8ImmHL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.DispByte() // Compute effAddr from displacement
	}
	cpu.WriteEffHL(cpu.FetchByte())
	if cpu.indexPrefix != 0 {
		cpu.next = er.cu.GetT13Chain0() // 4 prefix + 1 INI + 1 work + 13 padding = 19T (disp+imm combined)
	} else {
		cpu.next = er.cu.GetT8Chain0() // 1 INI + 1 work + 8 padding = 10T
	}
}

// InstOpLDAHL implements LD A,(BC) / LD A,(DE) (7 T-states).
// Dispatched from opcodes 0x0A and 0x1A; the opcode itself selects the pair.
func (er *OpsLoad) InstOpLDAHL(cpu *Z80) {
	var addr uint16
	if cpu.opReg&0x10 != 0 {
		addr = cpu.de
		cpu.a = cpu.bus.Read(cpu.de)
	} else {
		addr = cpu.bc
		cpu.a = cpu.bus.Read(cpu.bc)
	}
	// MEMPTR rule: WZ = addr + 1 (16-bit sum).
	cpu.wz = addr + 1
	cpu.next = er.cu.GetT5Chain0()
}

// InstOpLDHLA implements LD (BC),A / LD (DE),A (7 T-states).
// Dispatched from opcodes 0x02 and 0x12; the opcode itself selects the pair.
func (er *OpsLoad) InstOpLDHLA(cpu *Z80) {
	var addr uint16
	if cpu.opReg&0x10 != 0 {
		addr = cpu.de
		cpu.bus.Write(cpu.de, cpu.a)
	} else {
		addr = cpu.bc
		cpu.bus.Write(cpu.bc, cpu.a)
	}
	// MEMPTR rule: low byte = (addr+1) with 8-bit wrap, high byte = A.
	cpu.wz = (uint16(cpu.a) << 8) | uint16(uint8(addr+1))
	cpu.next = er.cu.GetT5Chain0()
}

// InstOpLDAIHL implements LD A,(HL) (7 T-states).
func (er *OpsLoad) InstOpLDAIHL(cpu *Z80) {
	cpu.SetA(cpu.ReadEffHL())
	cpu.next = er.cu.GetT5Chain0()
}

// InstOpLDABHL implements LD (HL),A (7 T-states).
func (er *OpsLoad) InstOpLDABHL(cpu *Z80) {
	cpu.WriteEffHL(cpu.GetA())
	cpu.next = er.cu.GetT5Chain0()
}

// InstOpLDAIX implements LD A,(IX+d) (19 T-states).
// Reads the byte at the effective address.
func (er *OpsLoad) InstOpLDAIX(cpu *Z80) {
	cpu.SetA(cpu.ReadEffHL())
	cpu.next = er.cu.GetT18Chain0()
}

// InstOpLDHLAIX implements LD (IX+d),A (19 T-states).
// Writes A to the effective address.
func (er *OpsLoad) InstOpLDHLAIX(cpu *Z80) {
	cpu.WriteEffHL(cpu.GetA())
	cpu.next = er.cu.GetT18Chain0()
}

// InstOpLDnnA implements LD (nn),A (13 T-states).
func (er *OpsLoad) InstOpLDnnA(cpu *Z80) {
	lo := cpu.FetchByte()
	hi := cpu.FetchByte()
	addr := uint16(lo) | uint16(hi)<<8
	cpu.bus.Write(addr, cpu.GetA())
	// MEMPTR rule: low byte = (addr+1) with 8-bit wrap, high byte = A.
	cpu.wz = (uint16(cpu.a) << 8) | uint16(uint8(addr+1))
	cpu.next = er.cu.GetT11Chain0()
}

// InstOpLDnnHL implements LD (nn),HL (16 T-states) or LD (nn),IX (20 T-states).
func (er *OpsLoad) InstOpLDnnHL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		// Indexed form: LD (nn),IX/IY — 20 T-states total
		// Prefix flow: 6 T before work op, Chain: 14 T
		idx := cpu.IndexReg()
		lo := cpu.FetchByte()
		hi := cpu.FetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		cpu.bus.Write(addr, uint8(idx))
		cpu.bus.Write(addr+1, uint8(idx>>8))
		// MEMPTR rule: WZ = addr + 1.
		cpu.wz = addr + 1
		cpu.next = er.cu.GetT14Chain0()
	} else {
		// Plain form: LD (nn),HL — 16 T-states total
		// Op: 1 T (fetch lo, hi, write), Chain: 14 T
		lo := cpu.FetchByte()
		hi := cpu.FetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		cpu.bus.Write(addr, uint8(cpu.hl))
		cpu.bus.Write(addr+1, uint8(cpu.hl>>8))
		// MEMPTR rule: WZ = addr + 1.
		cpu.wz = addr + 1
		cpu.next = er.cu.GetT14Chain0()
	}
}

// InstOpLDHLnn implements LD HL,(nn) (16 T-states) or LD IX,(nn) (20 T-states).
func (er *OpsLoad) InstOpLDHLnn(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		// Indexed form: LD IX/IY,(nn) — 20 T-states total
		// Prefix flow: 6 T before work op, Chain: 14 T
		lo := cpu.FetchByte()
		hi := cpu.FetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		l := cpu.bus.Read(addr)
		h := cpu.bus.Read(addr + 1)
		idx := uint16(l) | uint16(h)<<8
		if cpu.indexPrefix == 0xFD {
			cpu.iy = idx
		} else {
			cpu.ix = idx
		}
		// MEMPTR rule: WZ = addr + 1.
		cpu.wz = addr + 1
		cpu.next = er.cu.GetT14Chain0()
	} else {
		// Plain form: LD HL,(nn) — 16 T-states total
		// Op: 1 T (fetch lo, hi, read), Chain: 14 T
		lo := cpu.FetchByte()
		hi := cpu.FetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		l := cpu.bus.Read(addr)
		h := cpu.bus.Read(addr + 1)
		cpu.SetHL(uint16(l) | uint16(h)<<8)
		// MEMPTR rule: WZ = addr + 1.
		cpu.wz = addr + 1
		cpu.next = er.cu.GetT14Chain0()
	}
}

// InstOpLDnnA2 implements LD (nn),A (13 T-states, or 17 T after DD/FD).
// The DD/FD prefix does NOT change this opcode's behavior: it references only
// A and nn, so the prefix is a no-op costing one extra M1 (4 T). The indexed
// 8-bit store form is 0x77 (LD (IX+d),A), not 0x32.
func (er *OpsLoad) InstOpLDnnA2(cpu *Z80) {
	er.InstOpLDnnA(cpu)
}

// InstOpLDAIX2 implements LD A,(nn) (13 T-states, or 17 T after DD/FD).
// The DD/FD prefix does NOT change this opcode's behavior: it references only
// A and nn, so the prefix is a no-op costing one extra M1 (4 T). The indexed
// 8-bit load form is 0x7E (LD A,(IX+d)), not 0x3A.
func (er *OpsLoad) InstOpLDAIX2(cpu *Z80) {
	// Op: 1 T (fetch nn, read), Chain: 11 T
	lo := cpu.FetchByte()
	hi := cpu.FetchByte()
	addr := uint16(lo) | uint16(hi)<<8
	cpu.SetA(cpu.bus.Read(addr))
	// MEMPTR rule: WZ = addr + 1.
	cpu.wz = addr + 1
	cpu.next = er.cu.GetT11Chain0()
}

// InstOpLDHLbc handles LD BC,nn (0x01, 10 T-states).
// The opcode fetch already incremented R; additional byte fetches use
// FetchByteNoR to avoid extra increments.
func (er *OpsLoad) InstOpLDHLbc(cpu *Z80) {
	lo := cpu.FetchByteNoR()
	hi := cpu.FetchByteNoR()
	cpu.SetWordReg(REG_BC, uint16(lo)|uint16(hi)<<8)
	cpu.next = er.cu.GetT8Chain0()
}

// InstOpLDHLde handles LD DE,nn (0x11, 10 T-states).
func (er *OpsLoad) InstOpLDHLde(cpu *Z80) {
	lo := cpu.FetchByteNoR()
	hi := cpu.FetchByteNoR()
	cpu.SetWordReg(REG_DE, uint16(lo)|uint16(hi)<<8)
	cpu.next = er.cu.GetT8Chain0()
}

// InstOpLDHLhl handles LD HL,nn (0x21, 10 T-states) or LD IX/IY,nn (14 T-states).
// The prefix handler already accounts for the extra 4 T-states, so the chain
// length is the same in both cases: LD IX,nn = 4 (prefix) + 10 (LD HL,nn) = 14T.
func (er *OpsLoad) InstOpLDHLhl(cpu *Z80) {
	lo := cpu.FetchByteNoR()
	hi := cpu.FetchByteNoR()
	if cpu.indexPrefix != 0 {
		cpu.SetEffHL(uint16(lo) | uint16(hi)<<8)
	} else {
		cpu.SetWordReg(REG_HL, uint16(lo)|uint16(hi)<<8)
	}
	cpu.next = er.cu.GetT8Chain0()
}
