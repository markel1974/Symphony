package mos6510_rev1

// Arithmetic
//
// InstOp* read operations are the last cycle of a memory-operand instruction: they read the operand
// at the effective address ar computed by the addressing mode. InstOi* are the immediate forms (T2,
// operand read at PC, PC+1). InstOa* (accumulator) and INX/DEX/INY/DEY (implied) take 2 cycles:
// T2 is a dummy read at PC, PC not incremented. RMW InstOp* (INC, DEC, ASL, LSR, ROL, ROR) are the final write cycle: the original
// value was read into rmw and dummy-written back by the InstMp* addressing mode.

// OpArithmetic provides CPU arithmetic and increment/decrement instruction cycle handlers.
type OpArithmetic struct {
	cu *ControlUnit
}

// NewOpArithmetic creates an arithmetic operation handler bound to the given control unit.
func NewOpArithmetic(cu *ControlUnit) *OpArithmetic {
	return &OpArithmetic{
		cu: cu,
	}
}

// InstOpADC is the ADC final cycle: reads the operand at ar and adds it to A with carry (doADC, binary or decimal).
//
//go:nosplit
func (er *OpArithmetic) InstOpADC(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.doADC(data)
	cpu.next = er.cu.GetInstOpINI()
}

// InstOiADC is ADC #imm ($69) T2: reads the operand at PC, PC+1, then doADC.
//
//go:nosplit
func (er *OpArithmetic) InstOiADC(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.doADC(data)
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpSBC is the SBC final cycle: reads the operand at ar and subtracts it from A with borrow (doSBC, binary or decimal).
//
//go:nosplit
func (er *OpArithmetic) InstOpSBC(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.doSBC(data)
	cpu.next = er.cu.GetInstOpINI()
}

// InstOiSBC is SBC #imm T2 (official $E9 and undocumented $EB): reads the operand at PC, PC+1, then doSBC.
//
//go:nosplit
func (er *OpArithmetic) InstOiSBC(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.doSBC(data)
	cpu.next = er.cu.GetInstOpINI()
}

// Increment, decrement

// InstOpINX is INX ($E8) T2: dummy read at PC; X+1, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpINX(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.x++
	cpu.nFlag = cpu.x
	cpu.zFlag = cpu.x
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpDEX is DEX ($CA) T2: dummy read at PC; X-1, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpDEX(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.x--
	cpu.nFlag = cpu.x
	cpu.zFlag = cpu.x
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpINY is INY ($C8) T2: dummy read at PC; Y+1, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpINY(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.y++
	cpu.nFlag = cpu.y
	cpu.zFlag = cpu.y
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpDEY is DEY ($88) T2: dummy read at PC; Y-1, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpDEY(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.y--
	cpu.nFlag = cpu.y
	cpu.zFlag = cpu.y
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpINC is the INC final RMW cycle: writes rmw+1 to ar, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpINC(cpu *CPU) {
	v := cpu.rmw + 1
	cpu.nFlag = v
	cpu.zFlag = v
	cpu.bus.Write(cpu.ar, v)
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpDEC is the DEC final RMW cycle: writes rmw-1 to ar, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpDEC(cpu *CPU) {
	v := cpu.rmw - 1
	cpu.nFlag = v
	cpu.zFlag = v
	cpu.bus.Write(cpu.ar, v)
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpAND is the AND final cycle: reads the operand at ar, A &= operand, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpAND(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.a &= data
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOiAND is AND #imm ($29) T2: reads the operand at PC, PC+1, A &= operand, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOiAND(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.a &= data
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpORA is the ORA final cycle: reads the operand at ar, A |= operand, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpORA(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.a |= data
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOiOPA is ORA #imm ($09) T2 ("OPA" is a misspelling of ORA): reads the operand at PC,
// PC+1, A |= operand, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOiOPA(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.a |= data
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpEOR is the EOR final cycle: reads the operand at ar, A ^= operand, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpEOR(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.a ^= data
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOiEOR is EOR #imm ($49) T2: reads the operand at PC, PC+1, A ^= operand, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOiEOR(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.a ^= data
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpCMP is the CMP final cycle: reads the operand at ar and computes A - operand (ar is reused as
// scratch); sets N and Z from the low byte, C = 1 if A >= operand (no borrow).
//
//go:nosplit
func (er *OpArithmetic) InstOpCMP(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.ar = uint16(cpu.a) - uint16(data)
	cpu.nFlag = uint8(cpu.ar)
	cpu.zFlag = uint8(cpu.ar)
	// Set Carry flag if result is >= 0 (no borrow occurred).
	// The result of (A - M) is stored in cpu.ar.
	// If cpu.ar < 0x100, it means the high byte is 0, so no borrow.
	if cpu.ar < stackAddr {
		cpu.cFlag = 1
	} else {
		cpu.cFlag = 0
	}
	cpu.next = er.cu.GetInstOpINI()
}

// InstOiCMP is CMP #imm ($C9) T2: reads the operand at PC, PC+1, then compares like InstOpCMP.
//
//go:nosplit
func (er *OpArithmetic) InstOiCMP(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(cpu.a) - uint16(data)
	cpu.nFlag = uint8(cpu.ar)
	cpu.zFlag = uint8(cpu.ar)
	if cpu.ar < stackAddr {
		cpu.cFlag = 1
	} else {
		cpu.cFlag = 0
	}
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpCPX is the CPX final cycle (zp/abs): reads the operand at ar and compares X with it
// (N, Z from X - operand, C = X >= operand; ar is reused as scratch).
//
//go:nosplit
func (er *OpArithmetic) InstOpCPX(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.ar = uint16(cpu.x) - uint16(data)
	cpu.nFlag = uint8(cpu.ar)
	cpu.zFlag = uint8(cpu.ar)
	if cpu.ar < stackAddr {
		cpu.cFlag = 1
	} else {
		cpu.cFlag = 0
	}
	cpu.next = er.cu.GetInstOpINI()
}

// InstOiCPX is CPX #imm ($E0) T2: reads the operand at PC, PC+1, then compares like InstOpCPX.
//
//go:nosplit
func (er *OpArithmetic) InstOiCPX(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(cpu.x) - uint16(data)
	cpu.nFlag = uint8(cpu.ar)
	cpu.zFlag = uint8(cpu.ar)
	if cpu.ar < stackAddr {
		cpu.cFlag = 1
	} else {
		cpu.cFlag = 0
	}
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpCPY is the CPY final cycle (zp/abs): reads the operand at ar and compares Y with it
// (N, Z from Y - operand, C = Y >= operand; ar is reused as scratch).
//
//go:nosplit
func (er *OpArithmetic) InstOpCPY(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.ar = uint16(cpu.y) - uint16(data)
	cpu.nFlag = uint8(cpu.ar)
	cpu.zFlag = uint8(cpu.ar)
	if cpu.ar < stackAddr {
		cpu.cFlag = 1
	} else {
		cpu.cFlag = 0
	}
	cpu.next = er.cu.GetInstOpINI()
}

// InstOiCPY is CPY #imm ($C0) T2: reads the operand at PC, PC+1, then compares like InstOpCPY.
//
//go:nosplit
func (er *OpArithmetic) InstOiCPY(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(cpu.y) - uint16(data)
	cpu.nFlag = uint8(cpu.ar)
	cpu.zFlag = uint8(cpu.ar)
	if cpu.ar < stackAddr {
		cpu.cFlag = 1
	} else {
		cpu.cFlag = 0
	}
	cpu.next = er.cu.GetInstOpINI()
}

// Bit-test

// InstOpBIT is the BIT final cycle (zp/abs): reads the operand at ar; Z from A & operand, N and V are
// copied from operand bits 7 and 6. A is unchanged.
//
//go:nosplit
func (er *OpArithmetic) InstOpBIT(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.zFlag = cpu.a & data
	cpu.nFlag = data
	cpu.vFlag = data & 0x40
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpASL is the ASL final RMW cycle: writes rmw<<1 to ar; C = old bit 7, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpASL(cpu *CPU) {
	cpu.cFlag = cpu.rmw & 0x80
	v := cpu.rmw << 1
	cpu.nFlag = v
	cpu.zFlag = v
	cpu.bus.Write(cpu.ar, v)
	cpu.next = er.cu.GetInstOpINI()
}

// InstOaASL is ASL A ($0A) T2: dummy read at PC; A <<= 1, C = old bit 7, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOaASL(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.cFlag = cpu.a & 0x80
	cpu.a <<= 1
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpLSR is the LSR final RMW cycle: writes rmw>>1 to ar; C = old bit 0, N = 0, sets Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpLSR(cpu *CPU) {
	cpu.cFlag = cpu.rmw & 0x1
	v := cpu.rmw >> 1
	cpu.nFlag = v
	cpu.zFlag = v
	cpu.bus.Write(cpu.ar, v)
	cpu.next = er.cu.GetInstOpINI()
}

// InstOaLSR is LSR A ($4A) T2: dummy read at PC; A >>= 1, C = old bit 0, N = 0, sets Z.
//
//go:nosplit
func (er *OpArithmetic) InstOaLSR(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.cFlag = cpu.a & 0x1
	cpu.a >>= 1
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpROL is the ROL final RMW cycle: writes (rmw<<1)|C to ar; C = old bit 7, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpROL(cpu *CPU) {
	var t uint8
	if cpu.cFlag != 0 {
		t = (cpu.rmw << 1) | 0x1
	} else {
		t = cpu.rmw << 1
	}
	cpu.nFlag = t
	cpu.zFlag = t
	cpu.bus.Write(cpu.ar, t)
	cpu.cFlag = cpu.rmw & 0x80
	cpu.next = er.cu.GetInstOpINI()
}

// InstOaROL is ROL A ($2A) T2: dummy read at PC; A = (A<<1)|C, C = old bit 7, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOaROL(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	data := cpu.a & 0x80
	if cpu.cFlag != 0 {
		cpu.a = (cpu.a << 1) | 0x1
	} else {
		cpu.a = cpu.a << 1
	}
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.cFlag = data
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpROR is the ROR final RMW cycle: writes (rmw>>1)|(C<<7) to ar; C = old bit 0, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOpROR(cpu *CPU) {
	var t uint8
	if cpu.cFlag != 0 {
		t = (cpu.rmw >> 1) | 0x80
	} else {
		t = cpu.rmw >> 1
	}
	cpu.nFlag = t
	cpu.zFlag = t
	cpu.bus.Write(cpu.ar, t)
	cpu.cFlag = cpu.rmw & 0x1
	cpu.next = er.cu.GetInstOpINI()
}

// InstOaROR is ROR A ($6A) T2: dummy read at PC; A = (A>>1)|(C<<7), C = old bit 0, sets N and Z.
//
//go:nosplit
func (er *OpArithmetic) InstOaROR(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	data := cpu.a & 0x1
	if cpu.cFlag != 0 {
		cpu.a = (cpu.a >> 1) | 0x80
	} else {
		cpu.a = cpu.a >> 1
	}
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.cFlag = data
	cpu.next = er.cu.GetInstOpINI()
}
