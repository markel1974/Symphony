// Shift and rotate micro-op chains for Z80 bit manipulation instructions.
//
// CB-prefixed shifts/rotates/BIT/RES/SET are implemented in cb.go/cbx.go.
// This file keeps the accumulator-only instructions the mode table uses:
// DAA, CPL, SCF, CCF.

package z80

// InstOpDAA implements the DAA (decimal adjust accumulator) instruction (4 T-states).
func (er *ControlUnit) InstOpDAA(cpu *Z80) {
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

	cpu.next = er.GetT2Chain0() // 4 total
}

// InstOpCPL implements the CPL (complement accumulator) instruction (4 T-states).
func (er *ControlUnit) InstOpCPL(cpu *Z80) {
	// Complement A
	cpu.a = ^cpu.a

	// Set flags
	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, true)

	cpu.next = er.GetT2Chain0() // 4 total
}

// InstOpSCF implements the SCF (set carry flag) instruction (4 T-states).
func (er *ControlUnit) InstOpSCF(cpu *Z80) {
	// Set carry flag, clear N and H
	cpu.SetFlagValue(FLAG_C, true)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)

	cpu.next = er.GetT2Chain0() // 4 total
}

// InstOpCCF implements the CCF (complement carry flag) instruction (4 T-states).
func (er *ControlUnit) InstOpCCF(cpu *Z80) {
	// Complement carry flag, clear N and H
	carry := !cpu.GetFlag(FLAG_C)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)

	cpu.next = er.GetT2Chain0() // 4 total
}
