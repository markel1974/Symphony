// Shift and rotate micro-op chains for Z80 bit manipulation instructions.
//
// CB-prefixed shifts/rotates/BIT/RES/SET are implemented in ops_cb.go/ops_cbx.go.
// This file keeps the accumulator-only instructions the mode table uses:
// DAA, CPL, SCF, CCF.
//
// Pattern:
//   - Each instruction has a PUBLIC entry point (unnumbered) that sets cpu.next
//     to its private numbered chain (starting at 1).
//   - The private numbered chain (microOp…1, microOp…2, …) is fully unrolled
//     inside this file. Each micro-op does its logic then sets cpu.next to the
//     next micro-op. The last micro-op sets cpu.next to ReturnToDispatcher.
//     No master chains (GetTxCy0) are used.

package z80

// OpsShift groups Z80 accumulator adjustment and carry flag instruction handlers.
type OpsShift struct {
	cu *ControlUnit
}

// NewOpsShift creates an OpsShift bound to the provided control unit.
func NewOpsShift(cu *ControlUnit) *OpsShift {
	return &OpsShift{
		cu: cu,
	}
}

// OpDAA implements the DAA (decimal adjust accumulator) instruction (4 T-states).
// Public entry point: sets cpu.next to the private numbered chain.
func (er *OpsShift) OpDAA(cpu *Z80) {
	cpu.next = er.microOpDAA1
}

// microOpDAA1 performs the DAA micro-operation, decimal-adjusting A and updating flags.
// microOpDAA1 preserves N, updates S, Z, H, P, C, X, and Y, then returns to the dispatcher.
func (er *OpsShift) microOpDAA1(cpu *Z80) {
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
	cpu.SetXY(a)

	cpu.next = er.cu.ReturnToDispatcher
}

// OpCPL implements the CPL (complement accumulator) instruction (4 T-states).
// Public entry point: sets cpu.next to the private numbered chain.
func (er *OpsShift) OpCPL(cpu *Z80) {
	cpu.next = er.microOpCPLD1
}

// microOpCPLD1 complements the accumulator for CPL, sets N and H, updates X/Y, and returns to the dispatcher.
func (er *OpsShift) microOpCPLD1(cpu *Z80) {
	// Complement A
	cpu.a = ^cpu.a

	// Set flags
	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, true)
	cpu.SetXY(cpu.a)

	cpu.next = er.cu.ReturnToDispatcher
}

// OpSCF implements the SCF (set carry flag) instruction (4 T-states).
// Public entry point: sets cpu.next to the private numbered chain.
func (er *OpsShift) OpSCF(cpu *Z80) {
	// T1: decode — salva lo stato necessario per l'execute
	cpu.next = er.microOpSCFD1
}

func (er *OpsShift) microOpSCFD1(cpu *Z80) {
	// T2: execute — usa il valore salvato in T1

	// Update X/Y bits: xy = (A | (F ^ Q)) & 0x28
	// Note: with DD/FD prefix, cpu.q is cleared to 0 by the prefix handler,
	// so this reduces to (A | F) & 0x28 automatically.
	xy := (cpu.a | (cpu.f ^ cpu.q)) & 0x28

	// Set carry flag, clear N and H (SetFlagValue sets fModified = true)
	cpu.SetFlagValue(FLAG_C, true)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)

	cpu.f = (cpu.f & ^uint8(0x28)) | xy
	cpu.fModified = true

	cpu.next = er.cu.ReturnToDispatcher
}

// OpCCF implements the CCF (complement carry flag) instruction (4 T-states).
// Public entry point: sets cpu.next to the private numbered chain.
func (er *OpsShift) OpCCF(cpu *Z80) {
	cpu.next = er.microOpCCFD1
}

func (er *OpsShift) microOpCCFD1(cpu *Z80) {
	oldCarry := cpu.GetFlag(FLAG_C)

	// Update X/Y bits:
	// - Without DD/FD prefix: xy = (A | (F ^ Q)) & 0x28
	// - With DD/FD prefix: xy = (A | F) & 0x28 (Q is not used)
	var xy uint8
	if cpu.indexPrefix != 0 {
		xy = (cpu.a | cpu.f) & 0x28
	} else {
		xy = (cpu.a | (cpu.f ^ cpu.q)) & 0x28
	}

	// Copy old carry into H, then complement C and clear N
	cpu.SetFlagValue(FLAG_H, oldCarry)
	cpu.SetFlagValue(FLAG_C, !oldCarry)
	cpu.SetFlagValue(FLAG_N, false)

	cpu.f = (cpu.f & ^uint8(0x28)) | xy
	cpu.fModified = true

	cpu.next = er.cu.ReturnToDispatcher
}

// OpRLCA implements RLCA (rotate left circular accumulator, 4 T-states).
// Public entry point: sets cpu.next to the private numbered chain.
func (er *OpsShift) OpRLCA(cpu *Z80) {
	cpu.next = er.microOpRLCAD1
}

// microOpRLCAD1: D1 — execute RLCA (rotate left circular) and set flags.
func (er *OpsShift) microOpRLCAD1(cpu *Z80) {
	cpu.ExecRLCA()
	cpu.next = er.cu.ReturnToDispatcher
}

// OpRRCA implements RRCA (rotate right circular accumulator, 4 T-states).
// Public entry point: sets cpu.next to the private numbered chain.
func (er *OpsShift) OpRRCA(cpu *Z80) {
	cpu.next = er.microOpRRCAD1
}

// microOpRRCAD1: D1 — execute RRCA (rotate right circular) and set flags.
func (er *OpsShift) microOpRRCAD1(cpu *Z80) {
	cpu.ExecRRCA()
	cpu.next = er.cu.ReturnToDispatcher
}

// OpRLA implements RLA (rotate left accumulator, 4 T-states).
// Public entry point: sets cpu.next to the private numbered chain.
func (er *OpsShift) OpRLA(cpu *Z80) {
	cpu.next = er.microOpRLAD1
}

// microOpRLAD1: D1 — execute RLA (rotate left through carry) and set flags.
func (er *OpsShift) microOpRLAD1(cpu *Z80) {
	cpu.ExecRLA()
	cpu.next = er.cu.ReturnToDispatcher
}

// OpRRA implements RRA (rotate right accumulator, 4 T-states).
// Public entry point: sets cpu.next to the private numbered chain.
func (er *OpsShift) OpRRA(cpu *Z80) {
	cpu.next = er.microOpRRAD1
}

// microOpRRAD1: D1 — execute RRA (rotate right through carry) and set flags.
func (er *OpsShift) microOpRRAD1(cpu *Z80) {
	cpu.ExecRRA()
	cpu.next = er.cu.ReturnToDispatcher
}
