// Shift and rotate micro-op chains for Z80 bit manipulation instructions.
//
// CB-prefixed shifts/rotates/BIT/RES/SET are implemented in cb.go/cbx.go.
// This file keeps the accumulator-only instructions the mode table uses:
// DAA, CPL, SCF, CCF.

package z80

// InstOpDAA implements the DAA (decimal adjust accumulator) instruction (4 T-states).
func (er *ControlUnit) InstOpDAA(cpu *Z80) {
	a := cpu.a
	orig := a // Keep original for flag computation
	carry := cpu.GetFlag(FLAG_C)
	h := cpu.GetFlag(FLAG_H)
	nFlag := cpu.GetFlag(FLAG_N)

	// Compute correction from the ORIGINAL A value (as all references
	// agree) using the 0x99 threshold for both addition and subtraction.
	correction := uint8(0)
	if (orig&0x0F) > 0x09 || h {
		correction += 0x06
	}
	upperCarry := orig > 0x99 || carry
	if upperCarry {
		correction += 0x60
	}

	// Apply correction and compute new flags
	var newH, newC bool
	if nFlag {
		// After subtraction: subtract correction
		newH = h && ((orig & 0x0F) < 6)
		a = (a - correction) & 0xFF
		// For subtraction: C is set only if the upper-nibble correction
		// applies (0x99 threshold) — NOT if input carry was set.
		newC = upperCarry
	} else {
		// After addition: add correction
		newH = (orig & 0x0F) > 9
		sum := uint16(a) + uint16(correction)
		a = uint8(sum & 0xFF)
		// For addition: C is set if sum overflowed OR upper correction applied
		newC = carry || sum > 0xFF || upperCarry
	}

	cpu.a = a
	cpu.SetFlagValue(FLAG_C, newC)
	// N flag is preserved
	cpu.SetFlagValue(FLAG_H, newH)
	cpu.SetFlagValue(FLAG_Z, a == 0)
	cpu.SetFlagValue(FLAG_S, a&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[a])
	cpu.setXY(a)

	cpu.next = er.GetT2Chain0() // 4 total
}

// InstOpCPL implements the CPL (complement accumulator) instruction (4 T-states).
func (er *ControlUnit) InstOpCPL(cpu *Z80) {
	// Complement A
	cpu.a = ^cpu.a

	// Set flags
	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, true)
	cpu.setXY(cpu.a)

	cpu.next = er.GetT2Chain0() // 4 total
}

// InstOpSCF implements the SCF (set carry flag) instruction (4 T-states).
func (er *ControlUnit) InstOpSCF(cpu *Z80) {
	// Set carry flag, clear N and H
	cpu.SetFlagValue(FLAG_C, true)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)

	// Update X/Y bits using Q latch: xy = (A | (F ^ Q)) & 0x28
	xy := (cpu.a | (cpu.f ^ cpu.q)) & 0x28
	cpu.f = (cpu.f & ^uint8(0x28)) | xy

	cpu.next = er.GetT2Chain0() // 4 total
}

// InstOpCCF implements the CCF (complement carry flag) instruction (4 T-states).
func (er *ControlUnit) InstOpCCF(cpu *Z80) {
	// Copy old carry into H, then complement C and clear N.
	oldCarry := cpu.GetFlag(FLAG_C)
	cpu.SetFlagValue(FLAG_H, oldCarry)
	cpu.SetFlagValue(FLAG_C, !oldCarry)
	cpu.SetFlagValue(FLAG_N, false)

	// Update X/Y bits using Q latch: xy = (A | (F ^ Q)) & 0x28
	xy := (cpu.a | (cpu.f ^ cpu.q)) & 0x28
	cpu.f = (cpu.f & ^uint8(0x28)) | xy

	cpu.next = er.GetT2Chain0() // 4 total
}
