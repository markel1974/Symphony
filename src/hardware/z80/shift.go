// Shift and rotate micro-op chains for Z80 bit manipulation instructions.
//
// These methods implement the CB-prefixed shift/rotate operations: RLC, RRC,
// RL, RR, SLA, SRA, SRL, SLL, and BIT. Each chain executes one micro-step.

package z80

// InstOpShift implements the CB shift/rotate instruction chains.
func (er *ControlUnit) InstOpShift(cpu *Z80) {
	cpu.cycleCost -=(8) // 8 T-states for most CB ops
	op := cpu.opReg
	reg := op & 0x07
	opType := (op >> 6) & 0x03
	bit := (op >> 3) & 0x07

	// Load value to operate on
	var val uint8
	switch reg {
	case 0:
		val = uint8(cpu.bc >> 8) // B
	case 1:
		val = uint8(cpu.bc) // C
	case 2:
		val = uint8(cpu.de >> 8) // D
	case 3:
		val = uint8(cpu.de) // E
	case 4:
		val = uint8(cpu.hl >> 8) // H
	case 5:
		val = uint8(cpu.hl) // L
	case 6:
		if cpu.indexPrefix == 0 {
			val = cpu.readEffHL()
		} else {
			val = cpu.bus.Read(uint16(cpu.indexPrefix) + uint16(cpu.opByte()))
			cpu.cycleCost -=(3)
		}
	case 7:
		val = cpu.a
	}

	// Perform shift/rotate based on opType and bit
	switch opType {
	case 0: // Rotate/shift operations
		switch bit {
		case 0: // RLC
			carry := val&0x80 != 0
			val = (val << 1) | (val >> 7)
			cpu.rotFlags(val, carry)
		case 1: // RL
			oldCarry := cpu.GetFlag(FLAG_C)
			newCarry := val&0x80 != 0
			val = (val << 1) & 0xFF
			if oldCarry {
				val |= 1
			}
			cpu.rotFlags(val, newCarry)
		case 2: // RR
			oldCarry := cpu.GetFlag(FLAG_C)
			newCarry := val&0x01 != 0
			val = (val >> 1) & 0x7F
			if oldCarry {
				val |= 0x80
			}
			cpu.rotFlags(val, newCarry)
		case 3: // RRC
			carry := val&0x01 != 0
			val = (val >> 1) | (val << 7)
			cpu.rotFlags(val, carry)
		case 4: // SLA
			carry := val&0x80 != 0
			val <<= 1
			cpu.rotFlags(val, carry)
		case 5: // SRA
			carry := val&0x01 != 0
			sign := val & 0x80
			val = (val >> 1) | sign
			cpu.rotFlags(val, carry)
		case 6: // SRL
			carry := val&0x01 != 0
			val >>= 1
			cpu.rotFlags(val, carry)
		case 7: // SLL (undocumented)
			carry := val&0x80 != 0
			val = (val << 1) | 1
			cpu.rotFlags(val, carry)
		}
	case 1: // BIT
		result := val & (1 << bit)
		cpu.SetFlagValue(FLAG_Z, result == 0)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, true)
		cpu.SetFlagValue(FLAG_P, result == 0)
		cpu.setXY(cpu.a)
	case 2: // RES
		val &^= 1 << bit
	case 3: // SET
		val |= 1 << bit
	}

	// Store result back
	switch reg {
	case 0:
		cpu.bc = uint16(val)<<8 | cpu.bc&0xff
	case 1:
		cpu.bc = cpu.bc&0xff00 | uint16(val)
	case 2:
		cpu.de = uint16(val)<<8 | cpu.de&0xff
	case 3:
		cpu.de = cpu.de&0xff00 | uint16(val)
	case 4:
		cpu.hl = uint16(val)<<8 | cpu.hl&0xff
	case 5:
		cpu.hl = cpu.hl&0xff00 | uint16(val)
	case 6:
		idx := cpu.indexReg()
		if idx == 0 {
			cpu.writeEffHL(val)
		} else {
			disp := int8(cpu.bus.Read(cpu.pc - 1))
			cpu.bus.Write(uint16(int16(idx)+int16(disp)), val)
		}
	case 7:
		cpu.a = val
	}

	er.ReturnToDispatcher(cpu)
}

// InstOpBIT implements BIT b,r micro-op chains specifically.
func (er *ControlUnit) InstOpBIT(cpu *Z80) {
	op := cpu.opReg
	reg := op & 0x07
	bit := (op >> 3) & 0x07

	// Load value to test
	var val uint8
	switch reg {
	case 0:
		val = uint8(cpu.bc >> 8) // B
	case 1:
		val = uint8(cpu.bc) // C
	case 2:
		val = uint8(cpu.de >> 8) // D
	case 3:
		val = uint8(cpu.de) // E
	case 4:
		val = uint8(cpu.hl >> 8) // H
	case 5:
		val = uint8(cpu.hl) // L
	case 6:
		if cpu.indexPrefix == 0 {
			val = cpu.readEffHL()
		} else {
			val = cpu.bus.Read(uint16(cpu.indexPrefix) + uint16(cpu.opByte()))
			cpu.cycleCost -=(3)
		}
	case 7:
		val = cpu.a
	}

	// BIT operation
	result := val & (1 << bit)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, true)
	cpu.SetFlagValue(FLAG_P, result == 0)
	cpu.setXY(cpu.a)

	er.ReturnToDispatcher(cpu)
}

// InstOpRLD implements the RLD (rotate left digit) instruction.
func (er *ControlUnit) InstOpRLD(cpu *Z80) {
	cpu.cycleCost -=(8)
	cpu.execRLD()
	er.ReturnToDispatcher(cpu)
}

// InstOpDAA implements the DAA (decimal adjust accumulator) instruction.
func (er *ControlUnit) InstOpDAA(cpu *Z80) {
	cpu.cycleCost -=(4)

	a := cpu.a
	carry := cpu.GetFlag(FLAG_C)
	half := cpu.GetFlag(FLAG_H)
	nFlag := cpu.GetFlag(FLAG_N)

	// Adjust lower nibble
	if half || (!nFlag && (a&0x0F) > 0x09) {
		a += 6
	}

	// Adjust upper nibble
	if carry || (!nFlag && a > 0x9F) {
		a += 0x60
		cpu.SetFlagValue(FLAG_C, true)
	}

	cpu.a = a
	cpu.SetFlagValue(FLAG_H, false)
	cpu.setXY(cpu.a)

	er.ReturnToDispatcher(cpu)
}

// InstOpCPL implements the CPL (complement accumulator) instruction.
func (er *ControlUnit) InstOpCPL(cpu *Z80) {
	cpu.cycleCost -=(4)

	// Complement A
	cpu.a = ^cpu.a

	// Set flags
	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, true)

	er.ReturnToDispatcher(cpu)
}

// InstOpSCF implements the SCF (set carry flag) instruction.
func (er *ControlUnit) InstOpSCF(cpu *Z80) {
	cpu.cycleCost -=(4)

	// Set carry flag, clear N and H
	cpu.SetFlagValue(FLAG_C, true)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)

	er.ReturnToDispatcher(cpu)
}

// InstOpCCF implements the CCF (complement carry flag) instruction.
func (er *ControlUnit) InstOpCCF(cpu *Z80) {
	cpu.cycleCost -=(4)

	// Complement carry flag, clear N and H
	carry := !cpu.GetFlag(FLAG_C)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)

	er.ReturnToDispatcher(cpu)
}