package z80

// OpsStubs provides instruction operation stubs backed by a control unit.
type OpsStubs struct {
	cu *ControlUnit
}

// NewOpsStubs creates an OpsStubs instance bound to the provided control unit.
func NewOpsStubs(cu *ControlUnit) *OpsStubs {
	return &OpsStubs{
		cu: cu,
	}
}

// InstOpADDHL implements ADD HL,rr (11 T-states).
func (er *OpsStubs) InstOpADDHL(cpu *Z80) {
	var src uint16
	switch (cpu.opReg >> 4) & 0x03 {
	case 0:
		src = cpu.bc
	case 1:
		src = cpu.de
	case 2:
		if cpu.indexPrefix == 0xDD {
			src = cpu.ix
		} else if cpu.indexPrefix == 0xFD {
			src = cpu.iy
		} else {
			src = cpu.hl
		}
	case 3:
		src = cpu.sp
	}
	cpu.addHL(src)
	cpu.next = er.cu.GetT9Chain0()
}

// InstOpBITAcc implements BIT b,A: test bit b of A and set flags.
// Flags: Z set if bit==0, N=0, H=1, P/parity set if bit==0, S=val, XY=val.
func (er *OpsStubs) InstOpBITAcc(cpu *Z80) {
	// Get bit position from opReg (bits 3-5 encode the bit number)
	bit := (cpu.opReg >> 3) & 0x07

	// Test the bit
	result := cpu.a&(1<<bit) != 0

	// Set flags based on result
	cpu.SetFlagValue(FLAG_Z, !result)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, true)
	cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, !result) // P set if bit==0 (treated as parity even)
	cpu.setXY(cpu.a)

	// BIT b,A takes 8 T-states: 1 work op + 7 padding
	cpu.next = er.cu.GetT7Chain0()
}

// InstOpBITReg implements BIT b,r: test bit b of register r and set flags.
// Flags: Z set if bit==0, N=0, H=1, P set if bit==0, XY=val.
func (er *OpsStubs) InstOpBITReg(cpu *Z80) {
	// Get register selector (bits 0-2) and bit position (bits 3-5)
	reg := cpu.opReg & 0x07
	bit := (cpu.opReg >> 3) & 0x07

	// Get the register value
	var val uint8
	switch reg {
	case 0: // B
		val = uint8(cpu.bc >> 8)
	case 1: // C
		val = uint8(cpu.bc)
	case 2: // D
		val = uint8(cpu.de >> 8)
	case 3: // E
		val = uint8(cpu.de)
	case 4: // H (or IXH/IYH with index prefix)
		val = uint8(cpu.effHL() >> 8)
	case 5: // L (or IXL/IYL with index prefix)
		val = uint8(cpu.effHL() & 0xff)
	default:
		// Should not happen, but fall back to A
		val = cpu.a
	}

	// Test the bit
	result := val&(1<<bit) != 0

	// Set flags
	cpu.SetFlagValue(FLAG_Z, !result)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, true)
	cpu.SetFlagValue(FLAG_P, !result)
	cpu.setXY(val)

	// BIT b,r takes 8 T-states: 1 work op + 7 padding
	cpu.next = er.cu.GetT7Chain0()
}

// InstOpBITRegMem implements BIT b,(IX+d) or BIT b,(IY+d): test bit b of memory
// and set flags. This is the first part of a 2-micro-op chain.
// Flags: Z set if bit==0, N=0, H=1, P set if bit==0.
func (er *OpsStubs) InstOpBITRegMem(cpu *Z80) {
	// Get bit position from opReg (bits 3-5)
	bit := (cpu.opReg >> 3) & 0x07

	// Fetch displacement byte and compute effective address
	disp := cpu.dispByte()
	addr := cpu.indexReg() + uint16(int8(disp))

	// Read the value from memory
	val := cpu.bus.Read(addr)

	// Test the bit
	result := val&(1<<bit) != 0

	// Set flags
	cpu.SetFlagValue(FLAG_Z, !result)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, true)
	cpu.SetFlagValue(FLAG_P, !result)
	cpu.setXY(val)

	// BIT b,(IX+d) takes 20 T-states: 1 work op + 19 padding
	cpu.next = er.cu.GetT19Chain0()
}

// InstOpDI disables interrupts (IFF1 = IFF2 = 0) (4 T-states).
func (er *OpsStubs) InstOpDI(cpu *Z80) {
	cpu.iff1 = false
	cpu.iff2 = false
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpEI enables interrupts (IFF1 = 1, IFF2 = 1) and arms the EI delay flop (4 T-states).
func (er *OpsStubs) InstOpEI(cpu *Z80) {
	cpu.iff1 = true
	cpu.iff2 = true
	cpu.eiDelay = true // Delayed EI: blocks IRQ for next instruction
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpEXDEHL exchanges DE and HL registers (4 T-states).
func (er *OpsStubs) InstOpEXDEHL(cpu *Z80) {
	cpu.de, cpu.hl = cpu.hl, cpu.de
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpEXSPHL exchanges HL (or IX/IY under DD/FD prefix) with (SP) (19 T-states).
// Bus sequence: T1=M1 fetch (done by dispatcher), T2=this op (does all bus work),
// then padding for remaining T-states.
func (er *OpsStubs) InstOpEXSPHL(cpu *Z80) {
	cpu.execExSPHL()
	cpu.next = er.cu.GetT17Chain0()
}

// InstOpEXX exchanges BC, DE, HL with their shadow counterparts (4 T-states).
func (er *OpsStubs) InstOpEXX(cpu *Z80) {
	cpu.bc, cpu.bcP = cpu.bcP, cpu.bc
	cpu.de, cpu.deP = cpu.deP, cpu.de
	cpu.hl, cpu.hlP = cpu.hlP, cpu.hl
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpOUTn implements OUT (n),A: write A to port (A:n) (11 T-states).
// The Z80 places the immediate n on A0-A7 and the accumulator on A8-A15.
func (er *OpsStubs) InstOpOUTn(cpu *Z80) {
	n := cpu.opByte()
	port := (uint16(cpu.a) << 8) | uint16(n)
	// MEMPTR rule: low byte = (n + 1) & 0xFF, high byte = A.
	cpu.wz = (uint16(cpu.a) << 8) | uint16(uint8(n+1))
	cpu.bus.Out(port, cpu.a)
	cpu.next = er.cu.GetT9Chain0()
}

// InstOpINn implements IN A,(n): read port (A:n) into A (11 T-states).
// The Z80 places the immediate n on A0-A7 and the accumulator on A8-A15.
func (er *OpsStubs) InstOpINn(cpu *Z80) {
	n := cpu.opByte()
	port := (uint16(cpu.a) << 8) | uint16(n)
	// MEMPTR rule: WZ = port + 1 (16-bit), computed before A is overwritten.
	cpu.wz = port + 1
	cpu.a = cpu.bus.In(port)
	cpu.next = er.cu.GetT9Chain0()
}
