// 16-bit arithmetic micro-op chains for Z80.
//
// These methods implement 16-bit ADC/SBC HL,rr instructions and other
// 16-bit operations like INC16, DEC16.

package z80

// InstOpADCHL implements ADC HL,rr (16-bit add with carry).
// 15 T-states total: INI(1) + work(1) + 13 padding.
func (er *ControlUnit) InstOpADCHL(cpu *Z80) {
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

	cpu.next = er.GetT13Chain0()
}

// InstOpSBC16 implements SBC HL,rr (16-bit subtract with carry).
// 15 T-states total: INI(1) + work(1) + 13 padding.
func (er *ControlUnit) InstOpSBC16(cpu *Z80) {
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

	cpu.next = er.GetT13Chain0()
}

// InstOpINC16 implements INC rr (16-bit increment).
// 6 T-states total: INI(1) + work(1) + 4 padding. With DD/FD prefix the
// prefix handler already accounts for the extra 4 T-states (1 prefix fetch +
// 3 wait states), so no extra padding is added here: INC IX = 4 (prefix) +
// 6 (INC) = 10 T-states, matching real silicon.
func (er *ControlUnit) InstOpINC16(cpu *Z80) {
	op := cpu.opReg

	// Determine which register pair based on opcode
	switch op {
	case 0x03: // INC BC
		cpu.bc++
	case 0x13: // INC DE
		cpu.de++
	case 0x23: // INC HL / INC IX / INC IY
		if cpu.indexPrefix != 0 {
			cpu.incIndex()
		} else {
			cpu.hl++
		}
	case 0x33: // INC SP
		cpu.sp++
	}

	cpu.next = er.GetT4Chain0()
}

// InstOpDEC16 implements DEC rr (16-bit decrement).
// 6 T-states total: INI(1) + work(1) + 4 padding. With DD/FD prefix the
// prefix handler already accounts for the extra 4 T-states (1 prefix fetch +
// 3 wait states), so no extra padding is added here: DEC IY = 4 (prefix) +
// 6 (DEC) = 10 T-states, matching real silicon.
func (er *ControlUnit) InstOpDEC16(cpu *Z80) {
	op := cpu.opReg

	// Determine which register pair based on opcode
	switch op {
	case 0x0B: // DEC BC
		cpu.bc--
	case 0x1B: // DEC DE
		cpu.de--
	case 0x2B: // DEC HL / DEC IX / DEC IY
		if cpu.indexPrefix != 0 {
			cpu.decIndex()
		} else {
			cpu.hl--
		}
	case 0x3B: // DEC SP
		cpu.sp--
	}

	cpu.next = er.GetT4Chain0()
}
