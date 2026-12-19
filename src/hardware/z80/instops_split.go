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

// getReg8Idx reads an 8-bit register (0=B,1=C,2=D,3=E,4=H,5=L,7=A),
// honoring the DD/FD index prefix for the H/L codes (4/5): with a prefix
// active these refer to IXH/IXL (DD) or IYH/IYL (FD) instead of H/L.
// Only for instructions that do NOT use (HL)/(IX+d)/(IY+d) memory forms.
func (cpu *Z80) getReg8Idx(reg uint8) uint8 {
	if cpu.indexPrefix != 0 && (reg == 4 || reg == 5) {
		idx := cpu.indexReg()
		if reg == 4 {
			return uint8(idx >> 8)
		}
		return uint8(idx)
	}
	return cpu.getCBReg(int(reg))
}

// setReg8Idx writes an 8-bit register, honoring the DD/FD index prefix
// for the H/L codes (4/5) the same way as getReg8Idx.
func (cpu *Z80) setReg8Idx(reg uint8, val uint8) {
	if cpu.indexPrefix != 0 && (reg == 4 || reg == 5) {
		if cpu.indexPrefix == 0xDD {
			if reg == 4 {
				cpu.ix = (cpu.ix & 0x00ff) | uint16(val)<<8
			} else {
				cpu.ix = (cpu.ix & 0xff00) | uint16(val)
			}
		} else {
			if reg == 4 {
				cpu.iy = (cpu.iy & 0x00ff) | uint16(val)<<8
			} else {
				cpu.iy = (cpu.iy & 0xff00) | uint16(val)
			}
		}
		return
	}
	cpu.storeCBReg(reg, val)
}

// InstOpLD8RegReg implements LD r,r' (4 T-states).
func (er *ControlUnit) InstOpLD8RegReg(cpu *Z80) {
	cpu.setReg8Idx((cpu.opReg>>3)&7, cpu.getReg8Idx(cpu.opReg&7))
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
	cpu.setReg8Idx(reg, cpu.fetchByte())
	cpu.next = er.GetT5Chain0()
}

// InstOpLD8HL implements LD r,(HL) (7 T-states; 19 with DD/FD prefix).
func (er *ControlUnit) InstOpLD8HL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.dispByte() // compute effAddr from displacement
	}
	cpu.SetByteReg((cpu.opReg>>3)&7, cpu.readEffHL())
	if cpu.indexPrefix != 0 {
		cpu.next = er.GetT13Chain0() // 4 prefix + 1 INI + 1 work + 13 padding = 19T
	} else {
		cpu.next = er.GetT5Chain0() // 1 INI + 1 work + 5 padding = 7T
	}
}

// InstOpLD8RegHL implements LD (HL),r (7 T-states; 19 with DD/FD prefix).
func (er *ControlUnit) InstOpLD8RegHL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.dispByte() // compute effAddr from displacement
	}
	cpu.writeEffHL(cpu.GetByteReg(cpu.opReg & 7))
	if cpu.indexPrefix != 0 {
		cpu.next = er.GetT13Chain0() // 4 prefix + 1 INI + 1 work + 13 padding = 19T
	} else {
		cpu.next = er.GetT5Chain0() // 1 INI + 1 work + 5 padding = 7T
	}
}

// InstOpLD8ImmHL implements LD (HL),n (10 T-states; 19 with DD/FD prefix).
func (er *ControlUnit) InstOpLD8ImmHL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.dispByte() // compute effAddr from displacement
	}
	cpu.writeEffHL(cpu.fetchByte())
	if cpu.indexPrefix != 0 {
		cpu.next = er.GetT13Chain0() // 4 prefix + 1 INI + 1 work + 13 padding = 19T (disp+imm combined)
	} else {
		cpu.next = er.GetT8Chain0() // 1 INI + 1 work + 8 padding = 10T
	}
}

// InstOpLDAHL implements LD A,(BC) / LD A,(DE) (7 T-states).
// Dispatched from opcodes 0x0A and 0x1A; the opcode itself selects the pair.
func (er *ControlUnit) InstOpLDAHL(cpu *Z80) {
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
	cpu.next = er.GetT5Chain0()
}

// InstOpLDHLA implements LD (BC),A / LD (DE),A (7 T-states).
// Dispatched from opcodes 0x02 and 0x12; the opcode itself selects the pair.
func (er *ControlUnit) InstOpLDHLA(cpu *Z80) {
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
	addr := uint16(lo) | uint16(hi)<<8
	cpu.bus.Write(addr, cpu.GetA())
	// MEMPTR rule: low byte = (addr+1) with 8-bit wrap, high byte = A.
	cpu.wz = (uint16(cpu.a) << 8) | uint16(uint8(addr+1))
	cpu.next = er.GetT11Chain0()
}

// InstOpLDnnHL implements LD (nn),HL (16 T-states) or LD (nn),IX (20 T-states).
func (er *ControlUnit) InstOpLDnnHL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		// Indexed form: LD (nn),IX/IY — 20 T-states total
		// Prefix flow: 6 T before work op, Chain: 14 T
		idx := cpu.indexReg()
		lo := cpu.fetchByte()
		hi := cpu.fetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		cpu.bus.Write(addr, uint8(idx))
		cpu.bus.Write(addr+1, uint8(idx>>8))
		// MEMPTR rule: WZ = addr + 1.
		cpu.wz = addr + 1
		cpu.next = er.GetT14Chain0()
	} else {
		// Plain form: LD (nn),HL — 16 T-states total
		// Op: 1 T (fetch lo, hi, write), Chain: 14 T
		lo := cpu.fetchByte()
		hi := cpu.fetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		cpu.bus.Write(addr, uint8(cpu.hl))
		cpu.bus.Write(addr+1, uint8(cpu.hl>>8))
		// MEMPTR rule: WZ = addr + 1.
		cpu.wz = addr + 1
		cpu.next = er.GetT14Chain0()
	}
}

// InstOpLDHLnn implements LD HL,(nn) (16 T-states) or LD IX,(nn) (20 T-states).
func (er *ControlUnit) InstOpLDHLnn(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		// Indexed form: LD IX/IY,(nn) — 20 T-states total
		// Prefix flow: 6 T before work op, Chain: 14 T
		lo := cpu.fetchByte()
		hi := cpu.fetchByte()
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
		cpu.next = er.GetT14Chain0()
	} else {
		// Plain form: LD HL,(nn) — 16 T-states total
		// Op: 1 T (fetch lo, hi, read), Chain: 14 T
		lo := cpu.fetchByte()
		hi := cpu.fetchByte()
		addr := uint16(lo) | uint16(hi)<<8
		l := cpu.bus.Read(addr)
		h := cpu.bus.Read(addr + 1)
		cpu.SetHL(uint16(l) | uint16(h)<<8)
		// MEMPTR rule: WZ = addr + 1.
		cpu.wz = addr + 1
		cpu.next = er.GetT14Chain0()
	}
}

// InstOpLDnnA2 implements LD (nn),A (13 T-states, or 17 T after DD/FD).
// The DD/FD prefix does NOT change this opcode's behavior: it references only
// A and nn, so the prefix is a no-op costing one extra M1 (4 T). The indexed
// 8-bit store form is 0x77 (LD (IX+d),A), not 0x32.
func (er *ControlUnit) InstOpLDnnA2(cpu *Z80) {
	er.InstOpLDnnA(cpu)
}

// InstOpLDAIX2 implements LD A,(nn) (13 T-states, or 17 T after DD/FD).
// The DD/FD prefix does NOT change this opcode's behavior: it references only
// A and nn, so the prefix is a no-op costing one extra M1 (4 T). The indexed
// 8-bit load form is 0x7E (LD A,(IX+d)), not 0x3A.
func (er *ControlUnit) InstOpLDAIX2(cpu *Z80) {
	// Op: 1 T (fetch nn, read), Chain: 11 T
	lo := cpu.fetchByte()
	hi := cpu.fetchByte()
	addr := uint16(lo) | uint16(hi)<<8
	cpu.SetA(cpu.bus.Read(addr))
	// MEMPTR rule: WZ = addr + 1.
	cpu.wz = addr + 1
	cpu.next = er.GetT11Chain0()
}

// InstOpINC8Reg implements INC r (4 T-states).
func (er *ControlUnit) InstOpINC8Reg(cpu *Z80) {
	reg := (cpu.opReg >> 3) & 0x07
	v := cpu.incDecFlags(cpu.getReg8Idx(reg), true)
	cpu.setReg8Idx(reg, v)
	cpu.next = er.GetT2Chain0()
}

// InstOpDEC8Reg implements DEC r (4 T-states).
func (er *ControlUnit) InstOpDEC8Reg(cpu *Z80) {
	reg := (cpu.opReg >> 3) & 0x07
	v := cpu.incDecFlags(cpu.getReg8Idx(reg), false)
	cpu.setReg8Idx(reg, v)
	cpu.next = er.GetT2Chain0()
}

// InstOpINC8HL implements INC (HL) (11 T-states; 23 with DD/FD prefix).
func (er *ControlUnit) InstOpINC8HL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.dispByte() // compute effAddr from displacement
	}
	v := cpu.incReg(6, true)
	_ = v
	cpu.writeEffHL(v)
	if cpu.indexPrefix != 0 {
		cpu.next = er.GetT17Chain0() // 4 prefix + 1 INI + 1 work + 17 padding = 23T
	} else {
		cpu.next = er.GetT9Chain0() // 1 INI + 1 work + 9 padding = 11T
	}
}

// InstOpDEC8HL implements DEC (HL) (11 T-states; 23 with DD/FD prefix).
func (er *ControlUnit) InstOpDEC8HL(cpu *Z80) {
	if cpu.indexPrefix != 0 {
		cpu.dispByte() // compute effAddr from displacement
	}
	v := cpu.incReg(6, false)
	_ = v
	cpu.writeEffHL(v)
	if cpu.indexPrefix != 0 {
		cpu.next = er.GetT17Chain0() // 4 prefix + 1 INI + 1 work + 17 padding = 23T
	} else {
		cpu.next = er.GetT9Chain0() // 1 INI + 1 work + 9 padding = 11T
	}
}

// InstOpLDHLbc handles LD BC,nn (0x01, 10 T-states).
// The opcode fetch already incremented R; additional byte fetches use
// fetchByteNoR to avoid extra increments.
func (er *ControlUnit) InstOpLDHLbc(cpu *Z80) {
	lo := cpu.fetchByteNoR()
	hi := cpu.fetchByteNoR()
	cpu.SetWordReg(REG_BC, uint16(lo)|uint16(hi)<<8)
	cpu.next = er.GetT8Chain0()
}

// InstOpLDHLde handles LD DE,nn (0x11, 10 T-states).
func (er *ControlUnit) InstOpLDHLde(cpu *Z80) {
	lo := cpu.fetchByteNoR()
	hi := cpu.fetchByteNoR()
	cpu.SetWordReg(REG_DE, uint16(lo)|uint16(hi)<<8)
	cpu.next = er.GetT8Chain0()
}

// InstOpLDHLhl handles LD HL,nn (0x21, 10 T-states) or LD IX/IY,nn (14 T-states).
// The prefix handler already accounts for the extra 4 T-states, so the chain
// length is the same in both cases: LD IX,nn = 4 (prefix) + 10 (LD HL,nn) = 14T.
func (er *ControlUnit) InstOpLDHLhl(cpu *Z80) {
	lo := cpu.fetchByteNoR()
	hi := cpu.fetchByteNoR()
	if cpu.indexPrefix != 0 {
		cpu.setEffHL(uint16(lo) | uint16(hi)<<8)
	} else {
		cpu.SetWordReg(REG_HL, uint16(lo)|uint16(hi)<<8)
	}
	cpu.next = er.GetT8Chain0()
}
