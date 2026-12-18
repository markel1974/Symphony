package z80

// Micro-ops for the split LD / INC8 / DEC8 families.
//
// Timing (total T-states = 1 fetch/dispatch + work op + padding chain):
//
//	LD r,r'            4   → work + GetT2Chain0
//	LD r,n             7   → work (fetch imm) + GetT5Chain0
//	LD r,(HL)          7   → work + GetT5Chain0
//	LD (HL),r          7   → work + GetT5Chain0
//	LD (HL),n         10   → work (fetch imm + write) + GetT8Chain0
//	LD A,(BC)/(DE)     7   → work + GetT5Chain0
//	LD (BC)/(DE),A     7   → work + GetT5Chain0
//	LD (nn),A         13   → work (fetch nn + write) + GetT11Chain0
//	INC r/DEC r        4   → work + GetT2Chain0
//	INC (HL)/DEC (HL) 11   → work (read+write) + GetT9Chain0
//
// The index (opReg&0x03) encoding for register-pair ops matches the
// legacy helpers: 0=BC, 1=DE, 2=HL, 3=SP.

// InstOpLD8RegReg implements LD r,r' (4 T-states).
func (er *ControlUnit) InstOpLD8RegReg(cpu *Z80) {
	cpu.SetByteReg((cpu.opReg>>3)&7, cpu.GetByteReg(cpu.opReg&7))
	cpu.next = er.GetT2Chain0()
}

// InstOpLD8ImmA implements LD A,n (7 T-states).
func (er *ControlUnit) InstOpLD8ImmA(cpu *Z80) {
	cpu.SetA(cpu.fetchByte())
	cpu.next = er.GetT5Chain0()
}

// InstOpLD8ImmReg implements LD r,n for r in {B,C,D,E,H,L} (7 T-states).
func (er *ControlUnit) InstOpLD8ImmReg(cpu *Z80) {
	// The register is encoded in bits 3-5 of the opcode: (op >> 3) & 0x07
	reg := (cpu.opReg >> 3) & 0x07
	cpu.SetByteReg(reg, cpu.fetchByte())
	cpu.next = er.GetT5Chain0()
}

// InstOpLD8HL implements LD r,(HL) (7 T-states).
func (er *ControlUnit) InstOpLD8HL(cpu *Z80) {
	cpu.SetByteReg((cpu.opReg>>3)&7, cpu.readEffHL())
	cpu.next = er.GetT5Chain0()
}

// InstOpLD8RegHL implements LD (HL),r (7 T-states).
func (er *ControlUnit) InstOpLD8RegHL(cpu *Z80) {
	cpu.writeEffHL(cpu.GetByteReg(cpu.opReg & 7))
	cpu.next = er.GetT5Chain0()
}

// InstOpLD8ImmHL implements LD (HL),n (10 T-states).
func (er *ControlUnit) InstOpLD8ImmHL(cpu *Z80) {
	cpu.writeEffHL(cpu.fetchByte())
	cpu.next = er.GetT8Chain0()
}

// InstOpLDAHL implements LD A,(BC) / LD A,(DE) (7 T-states).
// Dispatched from opcodes 0x0A and 0x1A; the opcode itself selects the pair.
func (er *ControlUnit) InstOpLDAHL(cpu *Z80) {
	if cpu.opReg&0x10 != 0 {
		cpu.a = cpu.bus.Read(cpu.de)
	} else {
		cpu.a = cpu.bus.Read(cpu.bc)
	}
	cpu.next = er.GetT5Chain0()
}

// InstOpLDHLA implements LD (BC),A / LD (DE),A (7 T-states).
// Dispatched from opcodes 0x02 and 0x12; the opcode itself selects the pair.
func (er *ControlUnit) InstOpLDHLA(cpu *Z80) {
	if cpu.opReg&0x10 != 0 {
		cpu.bus.Write(cpu.de, cpu.a)
	} else {
		cpu.bus.Write(cpu.bc, cpu.a)
	}
	cpu.next = er.GetT5Chain0()
}

// InstOpLDAIHL implements LD A,(HL) (7 T-states).
func (er *ControlUnit) InstOpLDAIHL(cpu *Z80) {
	cpu.SetA(cpu.readEffHL())
	cpu.next = er.GetT5Chain0()
}

// InstOpLDABHL implements LD (HL),A (7 T-states).
func (er *ControlUnit) InstOpLDABHL(cpu *Z80) {
	cpu.writeEffHL(cpu.GetA())
	cpu.next = er.GetT5Chain0()
}

// InstOpLDAIX implements LD A,(IX+d) (19 T-states).
// Reads the byte at the effective address.
func (er *ControlUnit) InstOpLDAIX(cpu *Z80) {
	cpu.SetA(cpu.readEffHL())
	cpu.next = er.GetT18Chain0()
}

// InstOpLDHLAIX implements LD (IX+d),A (19 T-states).
// Writes A to the effective address.
func (er *ControlUnit) InstOpLDHLAIX(cpu *Z80) {
	cpu.writeEffHL(cpu.GetA())
	cpu.next = er.GetT18Chain0()
}

// InstOpLDnnA implements LD (nn),A (13 T-states).
func (er *ControlUnit) InstOpLDnnA(cpu *Z80) {
	lo := cpu.fetchByte()
	hi := cpu.fetchByte()
	cpu.bus.Write(uint16(lo)|(uint16(hi)<<8), cpu.GetA())
	cpu.next = er.GetT11Chain0()
}

// InstOpLDnnHL implements LD (nn),HL (16 T-states) or LD (nn),IX (20 T-states).
func (er *ControlUnit) InstOpLDnnHL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		// Indexed form: LD (nn),IX — 20 T-states total
		// Prefix: 4 T, Op: 1 T (fetch nn), Work: 2 T (write), Chain: 15 T
		lo := cpu.fetchByte()
		hi := cpu.fetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		cpu.bus.Write(addr, uint8(cpu.ix))
		cpu.bus.Write(addr+1, uint8(cpu.ix>>8))
		cpu.next = er.GetT15Chain0()
	} else {
		// Plain form: LD (nn),HL — 16 T-states total
		// Op: 1 T (fetch lo, hi, write), Chain: 14 T
		lo := cpu.fetchByte()
		hi := cpu.fetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		cpu.bus.Write(addr, uint8(cpu.hl))
		cpu.bus.Write(addr+1, uint8(cpu.hl>>8))
		cpu.next = er.GetT14Chain0()
	}
}

// InstOpLDHLnn implements LD HL,(nn) (16 T-states) or LD IX,(nn) (23 T-states).
func (er *ControlUnit) InstOpLDHLnn(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		// Indexed form: LD IX,(nn) — 23 T-states total
		// Prefix: 4 T, Op: 1 T (fetch nn), Work: 2 T (read), Chain: 16 T
		lo := cpu.fetchByte()
		hi := cpu.fetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		l := cpu.bus.Read(addr)
		h := cpu.bus.Read(addr + 1)
		cpu.ix = uint16(l) | uint16(h)<<8
		cpu.next = er.GetT16Chain0()
	} else {
		// Plain form: LD HL,(nn) — 16 T-states total
		// Op: 1 T (fetch lo, hi, read), Chain: 14 T
		lo := cpu.fetchByte()
		hi := cpu.fetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		l := cpu.bus.Read(addr)
		h := cpu.bus.Read(addr + 1)
		cpu.SetHL(uint16(l) | uint16(h)<<8)
		cpu.next = er.GetT14Chain0()
	}
}

// InstOpLDnnA2 implements LD (nn),A (13 T-states) or LD (IX+d),A (19 T-states).
func (er *ControlUnit) InstOpLDnnA2(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		// Indexed form: LD (IX+d),A — 19 T-states total
		// Prefix: 4 T, Op: 1 T (fetch disp, write), Chain: 14 T
		disp := cpu.dispByte()
		cpu.effAddr = cpu.indexReg() + uint16(int8(disp))
		cpu.bus.Write(cpu.effAddr, cpu.GetA())
		cpu.next = er.GetT14Chain0()
	} else {
		// Plain form: LD (nn),A — 13 T-states
		er.InstOpLDnnA(cpu)
	}
}

// InstOpLDAIX2 implements LD A,(nn) (13 T-states) or LD A,(IX+d) (17 T-states).
func (er *ControlUnit) InstOpLDAIX2(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		// Indexed form: LD A,(IX+d) — 17 T-states total
		// Prefix: 4 T, Op: 1 T (fetch disp, read), Chain: 12 T
		disp := cpu.dispByte()
		cpu.effAddr = cpu.indexReg() + uint16(int8(disp))
		cpu.SetA(cpu.bus.Read(cpu.effAddr))
		cpu.next = er.GetT12Chain0()
	} else {
		// Plain form: LD A,(nn) — 13 T-states
		// Op: 1 T (fetch nn, read), Chain: 11 T
		lo := cpu.fetchByte()
		hi := cpu.fetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		cpu.SetA(cpu.bus.Read(addr))
		cpu.next = er.GetT11Chain0()
	}
}

// InstOpINC8Reg implements INC r (4 T-states).
func (er *ControlUnit) InstOpINC8Reg(cpu *Z80) {
	reg := (cpu.opReg >> 3) & 0x07
	v := cpu.incReg(reg, true)
	cpu.SetByteReg(reg, v)
	cpu.next = er.GetT2Chain0()
}

// InstOpDEC8Reg implements DEC r (4 T-states).
func (er *ControlUnit) InstOpDEC8Reg(cpu *Z80) {
	reg := (cpu.opReg >> 3) & 0x07
	v := cpu.incReg(reg, false)
	cpu.SetByteReg(reg, v)
	cpu.next = er.GetT2Chain0()
}

// InstOpINC8HL implements INC (HL) (11 T-states).
func (er *ControlUnit) InstOpINC8HL(cpu *Z80) {
	v := cpu.incReg(6, true)
	_ = v
	cpu.writeEffHL(v)
	cpu.next = er.GetT9Chain0()
}

// InstOpDEC8HL implements DEC (HL) (11 T-states).
func (er *ControlUnit) InstOpDEC8HL(cpu *Z80) {
	v := cpu.incReg(6, false)
	_ = v
	cpu.writeEffHL(v)
	cpu.next = er.GetT9Chain0()
}

// InstOpLDHLbc handles LD BC,nn (0x01, 10 T-states).
func (er *ControlUnit) InstOpLDHLbc(cpu *Z80) {
	lo := cpu.fetchByte()
	hi := cpu.fetchByte()
	cpu.SetWordReg(REG_BC, uint16(lo)|uint16(hi)<<8)
	cpu.next = er.GetT8Chain0()
}

// InstOpLDHLde handles LD DE,nn (0x11, 10 T-states).
func (er *ControlUnit) InstOpLDHLde(cpu *Z80) {
	lo := cpu.fetchByte()
	hi := cpu.fetchByte()
	cpu.SetWordReg(REG_DE, uint16(lo)|uint16(hi)<<8)
	cpu.next = er.GetT8Chain0()
}

// InstOpLDHLhl handles LD HL,nn (0x21, 10 T-states).
func (er *ControlUnit) InstOpLDHLhl(cpu *Z80) {
	lo := cpu.fetchByte()
	hi := cpu.fetchByte()
	cpu.SetWordReg(REG_HL, uint16(lo)|uint16(hi)<<8)
	cpu.next = er.GetT8Chain0()
}
