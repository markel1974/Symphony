package z80

// ops_cb.go — 0xCB-prefixed instruction chains (1:1 local chains).

type OpsCB struct {
	cu *ControlUnit
}

// NewOpsCB creates an OpsCB instance bound to the provided control unit.
func NewOpsCB(cu *ControlUnit) *OpsCB {
	return &OpsCB{cu: cu}
}

// OpCBPrefix fetches and decodes a CB-prefixed opcode, prepares operand state, and schedules CB execution.
func (er *OpsCB) OpCBPrefix(cpu *Z80) {
	op := cpu.FetchByteR()
	cpu.cbPrefixOp = op
	cpu.cbPrefixBit = (op >> 3) & 7
	cpu.cbPrefixReg = op & 7
	cpu.cbPrefixType = op >> 6
	if cpu.cbPrefixType == 0 {
		if cpu.cbPrefixReg == 6 {
			cpu.effAddr = cpu.ReadEffAddr16()
			cpu.opVal = cpu.bus.Read(cpu.effAddr)
		} else {
			cpu.opVal = cpu.GetCBReg(int(cpu.cbPrefixReg))
		}
	} else if cpu.cbPrefixReg == 6 {
		cpu.effAddr = cpu.ReadEffAddr16()
	}
	cpu.next = er.dispatch
}

// dispatch executes the decoded CB-prefixed operation, updates CPU state and flags, and schedules completion cycles.
func (er *OpsCB) dispatch(cpu *Z80) {
	reg := int(cpu.cbPrefixReg)
	switch cpu.cbPrefixType {
	case 0:
		val := cpu.opVal
		switch cpu.cbPrefixBit {
		case 0:
			c := val&0x80 != 0
			val = (val << 1) | (val >> 7)
			cpu.SetRotFlags(val, c)
		case 1:
			c := val&0x01 != 0
			val = (val >> 1) | (val << 7)
			cpu.SetRotFlags(val, c)
		case 2:
			oldC := cpu.GetFlag(FLAG_C)
			newC := val&0x80 != 0
			val <<= 1
			if oldC {
				val |= 1
			}
			cpu.SetRotFlags(val, newC)
		case 3:
			oldC := cpu.GetFlag(FLAG_C)
			newC := val&0x01 != 0
			val >>= 1
			if oldC {
				val |= 0x80
			}
			cpu.SetRotFlags(val, newC)
		case 4:
			c := val&0x80 != 0
			val <<= 1
			cpu.SetRotFlags(val, c)
		case 5:
			c := val&0x01 != 0
			val = (val >> 1) | (val & 0x80)
			cpu.SetRotFlags(val, c)
		case 6:
			c := val&0x80 != 0
			val = (val << 1) | 1
			cpu.SetRotFlags(val, c)
		case 7:
			c := val&0x01 != 0
			val >>= 1
			cpu.SetRotFlags(val, c)
		}
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			cpu.next = er.microOpCB2MemD1
		} else if cpu.cbPrefixReg < 6 {
			cpu.next = er.microOpCB2RegD1
		} else {
			cpu.a = val
			cpu.next = er.microOpCB1D1
		}
	case 1:
		var val uint8
		if cpu.cbPrefixReg < 6 {
			val = cpu.GetCBReg(reg)
		} else if cpu.cbPrefixReg == 6 {
			val = cpu.bus.Read(cpu.effAddr)
		} else {
			val = cpu.a
		}
		masked := val & (1 << cpu.cbPrefixBit)
		result := masked != 0
		cpu.SetFlagValue(FLAG_Z, !result)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, true)
		cpu.SetFlagValue(FLAG_S, masked&0x80 != 0)
		cpu.SetFlagValue(FLAG_P, !result)
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			cpu.SetXY(uint8(cpu.wz >> 8))
			cpu.next = er.microOpCB1BitD1
		} else {
			cpu.SetXY(val)
			cpu.next = er.microOpCB1D1
		}
	case 2:
		var val uint8
		if cpu.cbPrefixReg < 6 {
			val = cpu.GetCBReg(reg)
		} else if cpu.cbPrefixReg == 6 {
			val = cpu.bus.Read(cpu.effAddr)
		} else {
			val = cpu.a
		}
		val &^= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			cpu.next = er.microOpCB2MemD1
		} else {
			cpu.next = er.microOpCB2RegD1
		}
	case 3:
		var val uint8
		if cpu.cbPrefixReg < 6 {
			val = cpu.GetCBReg(reg)
		} else if cpu.cbPrefixReg == 6 {
			val = cpu.bus.Read(cpu.effAddr)
		} else {
			val = cpu.a
		}
		val |= 1 << cpu.cbPrefixBit
		cpu.opVal = val
		cpu.opReg = cpu.cbPrefixReg
		if cpu.cbPrefixReg == 6 {
			cpu.next = er.microOpCB2MemD1
		} else {
			cpu.next = er.microOpCB2RegD1
		}
	}
}

// T5 local chain
func (er *OpsCB) microOpCB1D1(cpu *Z80) { cpu.next = er.microOpCB1D2 }
func (er *OpsCB) microOpCB1D2(cpu *Z80) { cpu.next = er.microOpCB1D3 }
func (er *OpsCB) microOpCB1D3(cpu *Z80) { cpu.next = er.microOpCB1D4 }
func (er *OpsCB) microOpCB1D4(cpu *Z80) { cpu.next = er.microOpCB1D5 }
func (er *OpsCB) microOpCB1D5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// T9 local chain
func (er *OpsCB) microOpCB1BitD1(cpu *Z80) { cpu.next = er.microOpCB1BitD2 }
func (er *OpsCB) microOpCB1BitD2(cpu *Z80) { cpu.next = er.microOpCB1BitD3 }
func (er *OpsCB) microOpCB1BitD3(cpu *Z80) { cpu.next = er.microOpCB1BitD4 }
func (er *OpsCB) microOpCB1BitD4(cpu *Z80) { cpu.next = er.microOpCB1BitD5 }
func (er *OpsCB) microOpCB1BitD5(cpu *Z80) { cpu.next = er.microOpCB1BitD6 }
func (er *OpsCB) microOpCB1BitD6(cpu *Z80) { cpu.next = er.microOpCB1BitD7 }
func (er *OpsCB) microOpCB1BitD7(cpu *Z80) { cpu.next = er.microOpCB1BitD8 }
func (er *OpsCB) microOpCB1BitD8(cpu *Z80) { cpu.next = er.microOpCB1BitD9 }
func (er *OpsCB) microOpCB1BitD9(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// OpCB2Mem writes the CB operation result to the effective memory address and schedules completion cycles.
func (er *OpsCB) microOpCB2MemD1(cpu *Z80) {
	cpu.bus.Write(cpu.effAddr, cpu.opVal)
	cpu.next = er.microOpCB2MemD2
}
func (er *OpsCB) microOpCB2MemD2(cpu *Z80)  { cpu.next = er.microOpCB2MemD3 }
func (er *OpsCB) microOpCB2MemD3(cpu *Z80)  { cpu.next = er.microOpCB2MemD4 }
func (er *OpsCB) microOpCB2MemD4(cpu *Z80)  { cpu.next = er.microOpCB2MemD5 }
func (er *OpsCB) microOpCB2MemD5(cpu *Z80)  { cpu.next = er.microOpCB2MemD6 }
func (er *OpsCB) microOpCB2MemD6(cpu *Z80)  { cpu.next = er.microOpCB2MemD7 }
func (er *OpsCB) microOpCB2MemD7(cpu *Z80)  { cpu.next = er.microOpCB2MemD8 }
func (er *OpsCB) microOpCB2MemD8(cpu *Z80)  { cpu.next = er.microOpCB2MemD9 }
func (er *OpsCB) microOpCB2MemD9(cpu *Z80)  { cpu.next = er.microOpCB2MemD10 }
func (er *OpsCB) microOpCB2MemD10(cpu *Z80) { cpu.next = er.microOpCB2MemD11 }
func (er *OpsCB) microOpCB2MemD11(cpu *Z80) { cpu.next = er.microOpCB2MemD12 }
func (er *OpsCB) microOpCB2MemD12(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }

// OpCB2Reg stores the CB operation result in the selected register and schedules the completion cycles.
func (er *OpsCB) microOpCB2RegD1(cpu *Z80) {
	cpu.StoreCBReg(cpu.opReg, cpu.opVal)
	cpu.next = er.microOpCB2RegD2
}
func (er *OpsCB) microOpCB2RegD2(cpu *Z80) { cpu.next = er.microOpCB2RegD3 }
func (er *OpsCB) microOpCB2RegD3(cpu *Z80) { cpu.next = er.microOpCB2RegD4 }
func (er *OpsCB) microOpCB2RegD4(cpu *Z80) { cpu.next = er.microOpCB2RegD5 }
func (er *OpsCB) microOpCB2RegD5(cpu *Z80) { er.cu.ReturnToDispatcher(cpu) }
