package z80

// ops_cb.go — 0xCB-prefixed instruction chains (distributed local micro-op FSM).

type OpsCB struct {
	cu *ControlUnit
}

// NewOpsCB creates an OpsCB instance bound to the provided control unit.
func NewOpsCB(cu *ControlUnit) *OpsCB {
	return &OpsCB{cu: cu}
}

// OpCBPrefix fetches and decodes a CB-prefixed opcode and schedules dispatch.
func (er *OpsCB) OpCBPrefix(cpu *Z80) {
	op := cpu.FetchByteR()
	cpu.cbPrefixOp = op
	cpu.cbPrefixBit = (op >> 3) & 7
	cpu.cbPrefixReg = op & 7
	cpu.cbPrefixType = op >> 6
	cpu.opReg = cpu.cbPrefixReg
	cpu.next = er.dispatch
}

// dispatch routes execution to the independent local micro-op chain.
func (er *OpsCB) dispatch(cpu *Z80) {
	if cpu.cbPrefixReg == 6 {
		if cpu.cbPrefixType == 1 {
			cpu.next = er.microOpCB1BitD1
		} else {
			cpu.next = er.microOpCB2MemD1
		}
		return
	}
	if cpu.cbPrefixType == 1 || (cpu.cbPrefixType == 0 && cpu.cbPrefixReg == 7) {
		cpu.next = er.microOpCB1D1
		return
	}
	cpu.next = er.microOpCB2RegD1
}

// T5 local chain (rot/shift A, BIT b,r)
func (er *OpsCB) microOpCB1D1(cpu *Z80) {
	if cpu.cbPrefixReg < 6 {
		cpu.opVal = cpu.GetCBReg(int(cpu.cbPrefixReg))
	} else {
		cpu.opVal = cpu.a
	}
	cpu.next = er.microOpCB1D2
}

func (er *OpsCB) microOpCB1D2(cpu *Z80) {
	if cpu.cbPrefixType == 0 {
		val := cpu.opVal
		var c bool
		switch cpu.cbPrefixBit {
		case 0:
			c, val = val&0x80 != 0, (val<<1)|(val>>7)
		case 1:
			c, val = val&0x01 != 0, (val>>1)|(val<<7)
		case 2:
			oldC := cpu.GetFlag(FLAG_C)
			c, val = val&0x80 != 0, val<<1
			if oldC {
				val |= 1
			}
		case 3:
			oldC := cpu.GetFlag(FLAG_C)
			c, val = val&0x01 != 0, val>>1
			if oldC {
				val |= 0x80
			}
		case 4:
			c, val = val&0x80 != 0, val<<1
		case 5:
			c, val = val&0x01 != 0, (val>>1)|(val&0x80)
		case 6:
			c, val = val&0x80 != 0, (val<<1)|1
		case 7:
			c, val = val&0x01 != 0, val>>1
		}
		cpu.SetRotFlags(val, c)
		cpu.opVal = val
	} else {
		m := cpu.opVal & (1 << cpu.cbPrefixBit)
		nz := m != 0
		cpu.SetFlagValue(FLAG_Z, !nz)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, true)
		cpu.SetFlagValue(FLAG_S, m&0x80 != 0)
		cpu.SetFlagValue(FLAG_P, !nz)
	}
	cpu.next = er.microOpCB1D3
}

func (er *OpsCB) microOpCB1D3(cpu *Z80) {
	if cpu.cbPrefixType == 0 {
		cpu.a = cpu.opVal
	} else {
		cpu.SetXY(cpu.opVal)
	}
	cpu.next = er.microOpCB1D4
}

func (er *OpsCB) microOpCB1D4(cpu *Z80) { cpu.next = er.microOpCB1D5 }
func (er *OpsCB) microOpCB1D5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// T9 local chain (BIT b,(HL): M2 tail + M3 memory read & test)
func (er *OpsCB) microOpCB1BitD1(cpu *Z80) { cpu.next = er.microOpCB1BitD2 }
func (er *OpsCB) microOpCB1BitD2(cpu *Z80) { cpu.next = er.microOpCB1BitD3 }
func (er *OpsCB) microOpCB1BitD3(cpu *Z80) { cpu.next = er.microOpCB1BitD4 }
func (er *OpsCB) microOpCB1BitD4(cpu *Z80) { cpu.next = er.microOpCB1BitD5 }
func (er *OpsCB) microOpCB1BitD5(cpu *Z80) {
	cpu.effAddr = cpu.ReadEffAddr16()
	cpu.next = er.microOpCB1BitD6
}
func (er *OpsCB) microOpCB1BitD6(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.microOpCB1BitD7
}
func (er *OpsCB) microOpCB1BitD7(cpu *Z80) {
	m := cpu.opVal & (1 << cpu.cbPrefixBit)
	nz := m != 0
	cpu.SetFlagValue(FLAG_Z, !nz)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, true)
	cpu.SetFlagValue(FLAG_S, m&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, !nz)
	cpu.next = er.microOpCB1BitD8
}
func (er *OpsCB) microOpCB1BitD8(cpu *Z80) {
	cpu.SetXY(uint8(cpu.wz >> 8))
	cpu.next = er.microOpCB1BitD9
}
func (er *OpsCB) microOpCB1BitD9(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// T12 local chain (rot/shift/RES/SET (HL): M2 tail + M3 read/ALU + M4 write)
func (er *OpsCB) microOpCB2MemD1(cpu *Z80) { cpu.next = er.microOpCB2MemD2 }
func (er *OpsCB) microOpCB2MemD2(cpu *Z80) { cpu.next = er.microOpCB2MemD3 }
func (er *OpsCB) microOpCB2MemD3(cpu *Z80) { cpu.next = er.microOpCB2MemD4 }
func (er *OpsCB) microOpCB2MemD4(cpu *Z80) { cpu.next = er.microOpCB2MemD5 }
func (er *OpsCB) microOpCB2MemD5(cpu *Z80) {
	cpu.effAddr = cpu.ReadEffAddr16()
	cpu.next = er.microOpCB2MemD6
}
func (er *OpsCB) microOpCB2MemD6(cpu *Z80) {
	cpu.opVal = cpu.bus.Read(cpu.effAddr)
	cpu.next = er.microOpCB2MemD7
}
func (er *OpsCB) microOpCB2MemD7(cpu *Z80) {
	val := cpu.opVal
	switch cpu.cbPrefixType {
	case 0:
		var c bool
		switch cpu.cbPrefixBit {
		case 0:
			c, val = val&0x80 != 0, (val<<1)|(val>>7)
		case 1:
			c, val = val&0x01 != 0, (val>>1)|(val<<7)
		case 2:
			oldC := cpu.GetFlag(FLAG_C)
			c, val = val&0x80 != 0, val<<1
			if oldC {
				val |= 1
			}
		case 3:
			oldC := cpu.GetFlag(FLAG_C)
			c, val = val&0x01 != 0, val>>1
			if oldC {
				val |= 0x80
			}
		case 4:
			c, val = val&0x80 != 0, val<<1
		case 5:
			c, val = val&0x01 != 0, (val>>1)|(val&0x80)
		case 6:
			c, val = val&0x80 != 0, (val<<1)|1
		case 7:
			c, val = val&0x01 != 0, val>>1
		}
		cpu.SetRotFlags(val, c)
	case 2:
		val &^= 1 << cpu.cbPrefixBit
	case 3:
		val |= 1 << cpu.cbPrefixBit
	}
	cpu.opVal = val
	cpu.next = er.microOpCB2MemD8
}
func (er *OpsCB) microOpCB2MemD8(cpu *Z80) { cpu.next = er.microOpCB2MemD9 }
func (er *OpsCB) microOpCB2MemD9(cpu *Z80) { cpu.next = er.microOpCB2MemD10 }
func (er *OpsCB) microOpCB2MemD10(cpu *Z80) {
	cpu.bus.Write(cpu.effAddr, cpu.opVal)
	cpu.next = er.microOpCB2MemD11
}
func (er *OpsCB) microOpCB2MemD11(cpu *Z80) { cpu.next = er.microOpCB2MemD12 }
func (er *OpsCB) microOpCB2MemD12(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// T5 local chain (rot/shift r<6, RES/SET r)
func (er *OpsCB) microOpCB2RegD1(cpu *Z80) {
	if cpu.cbPrefixReg < 6 {
		cpu.opVal = cpu.GetCBReg(int(cpu.cbPrefixReg))
	} else {
		cpu.opVal = cpu.a
	}
	cpu.next = er.microOpCB2RegD2
}
func (er *OpsCB) microOpCB2RegD2(cpu *Z80) {
	val := cpu.opVal
	switch cpu.cbPrefixType {
	case 0:
		var c bool
		switch cpu.cbPrefixBit {
		case 0:
			c, val = val&0x80 != 0, (val<<1)|(val>>7)
		case 1:
			c, val = val&0x01 != 0, (val>>1)|(val<<7)
		case 2:
			oldC := cpu.GetFlag(FLAG_C)
			c, val = val&0x80 != 0, val<<1
			if oldC {
				val |= 1
			}
		case 3:
			oldC := cpu.GetFlag(FLAG_C)
			c, val = val&0x01 != 0, val>>1
			if oldC {
				val |= 0x80
			}
		case 4:
			c, val = val&0x80 != 0, val<<1
		case 5:
			c, val = val&0x01 != 0, (val>>1)|(val&0x80)
		case 6:
			c, val = val&0x80 != 0, (val<<1)|1
		case 7:
			c, val = val&0x01 != 0, val>>1
		}
		cpu.SetRotFlags(val, c)
	case 2:
		val &^= 1 << cpu.cbPrefixBit
	case 3:
		val |= 1 << cpu.cbPrefixBit
	}
	cpu.opVal = val
	cpu.next = er.microOpCB2RegD3
}
func (er *OpsCB) microOpCB2RegD3(cpu *Z80) {
	cpu.StoreCBReg(cpu.opReg, cpu.opVal)
	cpu.next = er.microOpCB2RegD4
}
func (er *OpsCB) microOpCB2RegD4(cpu *Z80) { cpu.next = er.microOpCB2RegD5 }
func (er *OpsCB) microOpCB2RegD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }
