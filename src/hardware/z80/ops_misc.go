package z80

// OpsMisc provides miscellaneous instruction micro-ops backed by a control unit.
type OpsMisc struct {
	cu *ControlUnit
}

// NewOpsMisc creates an OpsMisc instance bound to the provided control unit.
func NewOpsMisc(cu *ControlUnit) *OpsMisc {
	return &OpsMisc{
		cu: cu,
	}
}

// InstOpBITAcc implements BIT b,A: test bit b of A and set flags.
// Flags: Z set if bit==0, N=0, H=1, P/parity set if bit==0, S=val, XY=val.
func (er *OpsMisc) InstOpBITAcc(cpu *Z80) {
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
	cpu.SetXY(cpu.a)

	// BIT b,A takes 8 T-states: 1 work op + 7 padding
	cpu.next = er.cu.GetT7Chain0()
}

// InstOpBITReg implements BIT b,r: test bit b of register r and set flags.
// Flags: Z set if bit==0, N=0, H=1, P set if bit==0, XY=val.
func (er *OpsMisc) InstOpBITReg(cpu *Z80) {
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
		val = uint8(cpu.EffHL() >> 8)
	case 5: // L (or IXL/IYL with index prefix)
		val = uint8(cpu.EffHL() & 0xff)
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
	cpu.SetXY(val)

	// BIT b,r takes 8 T-states: 1 work op + 7 padding
	cpu.next = er.cu.GetT7Chain0()
}

// InstOpBITRegMem implements BIT b,(IX+d) or BIT b,(IY+d): test bit b of memory
// and set flags. This is the first part of a 2-micro-op chain.
// Flags: Z set if bit==0, N=0, H=1, P set if bit==0.
func (er *OpsMisc) InstOpBITRegMem(cpu *Z80) {
	// Get bit position from opReg (bits 3-5)
	bit := (cpu.opReg >> 3) & 0x07

	// Fetch displacement byte and Compute effective address
	disp := cpu.DispByte()
	addr := cpu.IndexReg() + uint16(int8(disp))

	// Read the value from memory
	val := cpu.bus.Read(addr)

	// Test the bit
	result := val&(1<<bit) != 0

	// Set flags
	cpu.SetFlagValue(FLAG_Z, !result)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, true)
	cpu.SetFlagValue(FLAG_P, !result)
	cpu.SetXY(val)

	// BIT b,(IX+d) takes 20 T-states: 1 work op + 19 padding
	cpu.next = er.cu.GetT19Chain0()
}

// InstOpDI disables interrupts (IFF1 = IFF2 = 0) (4 T-states).
func (er *OpsMisc) InstOpDI(cpu *Z80) {
	cpu.iff1 = false
	cpu.iff2 = false
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpEI enables interrupts (IFF1 = 1, IFF2 = 1) and arms the EI delay flop (4 T-states).
func (er *OpsMisc) InstOpEI(cpu *Z80) {
	cpu.iff1 = true
	cpu.iff2 = true
	cpu.eiDelay = true // Delayed EI: blocks IRQ for next instruction
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpOUTn implements OUT (n),A: write A to port (A:n) (11 T-states).
// The Z80 places the immediate n on A0-A7 and the accumulator on A8-A15.
func (er *OpsMisc) InstOpOUTn(cpu *Z80) {
	n := cpu.OpByte()
	port := (uint16(cpu.a) << 8) | uint16(n)
	// MEMPTR rule: low byte = (n + 1) & 0xFF, high byte = A.
	cpu.wz = (uint16(cpu.a) << 8) | uint16(uint8(n+1))
	cpu.bus.Out(port, cpu.a)
	cpu.next = er.cu.GetT9Chain0()
}

// InstOpINn implements IN A,(n): read port (A:n) into A (11 T-states).
// The Z80 places the immediate n on A0-A7 and the accumulator on A8-A15.
func (er *OpsMisc) InstOpINn(cpu *Z80) {
	n := cpu.OpByte()
	port := (uint16(cpu.a) << 8) | uint16(n)
	// MEMPTR rule: WZ = port + 1 (16-bit), computed before A is overwritten.
	cpu.wz = port + 1
	cpu.a = cpu.bus.In(port)
	cpu.next = er.cu.GetT9Chain0()
}
