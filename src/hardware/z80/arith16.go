// 16-bit arithmetic micro-op chains for Z80.
//
// These methods implement 16-bit ADC/SBC HL,rr instructions and other
// 16-bit operations like INC16, DEC16.

package z80

// InstOpADCHL implements ADC HL,rr (16-bit add with carry).
func (er *ControlUnit) InstOpADCHL(cpu *Z80) {
	cpu.cycleCost -=(8)
	op := cpu.opReg

	// Select source register based on op bits
	var src uint16
	switch (op >> 4) & 0x03 {
	case 0: // BC
		src = cpu.bc
	case 1: // DE
		src = cpu.de
	case 2: // HL
		src = cpu.hl
	case 3: // SP
		src = cpu.sp
	}

	// Use verified helper
	cpu.execADC16(src, false) // false = ADC

	er.ReturnToDispatcher(cpu)
}

// InstOpSBC16 implements SBC HL,rr (16-bit subtract with carry).
func (er *ControlUnit) InstOpSBC16(cpu *Z80) {
	cpu.cycleCost -=(8)
	op := cpu.opReg

	// Select source register based on op bits
	var src uint16
	switch (op >> 4) & 0x03 {
	case 0: // BC
		src = cpu.bc
	case 1: // DE
		src = cpu.de
	case 2: // HL
		src = cpu.hl
	case 3: // SP
		src = cpu.sp
	}

	// Use verified helper
	cpu.execADC16(src, true) // true = SBC

	er.ReturnToDispatcher(cpu)
}

// InstOpINC16 implements INC rr (16-bit increment).
func (er *ControlUnit) InstOpINC16(cpu *Z80) {
	cpu.cycleCost -=(6)
	op := cpu.opReg

	// Determine which register pair based on opcode
	switch op {
	case 0x03: // INC BC
		cpu.bc++
	case 0x13: // INC DE
		cpu.de++
	case 0x23: // INC HL
		cpu.hl++
	case 0x33: // INC SP
		cpu.sp++
	}

	er.ReturnToDispatcher(cpu)
}

// InstOpDEC16 implements DEC rr (16-bit decrement).
func (er *ControlUnit) InstOpDEC16(cpu *Z80) {
	cpu.cycleCost -=(6)
	op := cpu.opReg

	// Determine which register pair based on opcode
	switch op {
	case 0x0B: // DEC BC
		cpu.bc--
	case 0x1B: // DEC DE
		cpu.de--
	case 0x2B: // DEC HL
		cpu.hl--
	case 0x3B: // DEC SP
		cpu.sp--
	}

	er.ReturnToDispatcher(cpu)
}