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

// InstOpLD8HL implements LD r,(HL) (7 T-states).
func (er *ControlUnit) InstOpLD8HL(cpu *Z80) {
	cpu.SetByteReg((cpu.opReg>>3)&7, cpu.fetchByteHL())
	cpu.next = er.GetT5Chain0()
}

// InstOpLD8RegHL implements LD (HL),r (7 T-states).
func (er *ControlUnit) InstOpLD8RegHL(cpu *Z80) {
	cpu.storeByteHL(cpu.GetByteReg(cpu.opReg & 7))
	cpu.next = er.GetT5Chain0()
}

// InstOpLD8ImmHL implements LD (HL),n (10 T-states).
func (er *ControlUnit) InstOpLD8ImmHL(cpu *Z80) {
	cpu.storeByteHL(cpu.fetchByte())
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
	cpu.SetA(cpu.fetchByteHL())
	cpu.next = er.GetT5Chain0()
}

// InstOpLDABHL implements LD (HL),A (7 T-states).
func (er *ControlUnit) InstOpLDABHL(cpu *Z80) {
	cpu.storeByteHL(cpu.GetA())
	cpu.next = er.GetT5Chain0()
}

// InstOpLDnnA implements LD (nn),A (13 T-states).
func (er *ControlUnit) InstOpLDnnA(cpu *Z80) {
	lo := cpu.fetchByte()
	hi := cpu.fetchByte()
	cpu.bus.Write(uint16(lo)|(uint16(hi)<<8), cpu.GetA())
	cpu.next = er.GetT11Chain0()
}

// InstOpINC8Reg implements INC r (4 T-states).
func (er *ControlUnit) InstOpINC8Reg(cpu *Z80) {
	reg := cpu.opReg & 0x07
	v := cpu.incDecFlags(cpu.GetByteReg(reg), true)
	cpu.SetByteReg(reg, v)
	cpu.next = er.GetT2Chain0()
}

// InstOpDEC8Reg implements DEC r (4 T-states).
func (er *ControlUnit) InstOpDEC8Reg(cpu *Z80) {
	reg := cpu.opReg & 0x07
	v := cpu.incDecFlags(cpu.GetByteReg(reg), false)
	cpu.SetByteReg(reg, v)
	cpu.next = er.GetT2Chain0()
}

// InstOpINC8HL implements INC (HL) (11 T-states).
func (er *ControlUnit) InstOpINC8HL(cpu *Z80) {
	v := cpu.incDecFlags(cpu.fetchByteHL(), true)
	cpu.storeByteHL(v)
	cpu.next = er.GetT9Chain0()
}

// InstOpDEC8HL implements DEC (HL) (11 T-states).
func (er *ControlUnit) InstOpDEC8HL(cpu *Z80) {
	v := cpu.incDecFlags(cpu.fetchByteHL(), false)
	cpu.storeByteHL(v)
	cpu.next = er.GetT9Chain0()
}

// InstOpLDHLbc handles LD BC,nn (0x01, 10 T-states).
func (er *ControlUnit) InstOpLDHLbc(cpu *Z80) {
	lo := cpu.fetchByte()
	hi := cpu.fetchByte()
	cpu.SetWordReg(0, uint16(lo)|uint16(hi)<<8)
	cpu.next = er.GetT8Chain0()
}

// InstOpLDHLde handles LD DE,nn (0x11, 10 T-states).
func (er *ControlUnit) InstOpLDHLde(cpu *Z80) {
	lo := cpu.fetchByte()
	hi := cpu.fetchByte()
	cpu.SetWordReg(1, uint16(lo)|uint16(hi)<<8)
	cpu.next = er.GetT8Chain0()
}
