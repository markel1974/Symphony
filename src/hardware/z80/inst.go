package z80

// inst.go — the ControlUnit micro-op instruction implementations.
//
// Every micro-op is a method on *ControlUnit taking *Z80 as a parameter,
// mirroring the mos6510_rev1 architecture. Each micro-op performs one machine
// cycle (bus read/write, or internal T-state cost) and assigns cpu.next to
// the next micro-op in the chain.

// ---------------------------------------------------------------------------
// Instruction fetch / decode
// ---------------------------------------------------------------------------

// InstOpINI is the instruction fetch entry point: check for interrupts,
// fetch the opcode, and dispatch to the first micro-op of the instruction.
// NOTE: The actual implementation is in block.go as a thin wrapper around
// the verified execMain dispatcher. This file only contains other micro-ops.

// InstOpHalt halts the CPU until an interrupt occurs.
func (er *ControlUnit) InstOpHalt(cpu *Z80) {
	cpu.pc-- // re-execute the HALT instruction
	cpu.cycleCost += 4
	cpu.halted = true
}

// InstOpNOP is a no-op instruction.
func (er *ControlUnit) InstOpNOP(cpu *Z80) {
	cpu.charge(4)
	cpu.next = er.GetInstOpINI()
}

// ---------------------------------------------------------------------------
// Interrupt handlers
// ---------------------------------------------------------------------------

// InstOpNMI and InstOpIRQ0..2 are implemented in interrupts.go where the
// interrupt acknowledge sequences live.

// ---------------------------------------------------------------------------
// Prefix handlers
// ---------------------------------------------------------------------------

// InstOpCBPrefix handles the CB prefix.
func (er *ControlUnit) InstOpCBPrefix(cpu *Z80) {
	cpu.execCB()
}

// InstOpEDPrefix handles the ED prefix.
func (er *ControlUnit) InstOpEDPrefix(cpu *Z80) {
	cpu.execED()
}

// InstOpIXPrefix handles the DD prefix (IX index register).
func (er *ControlUnit) InstOpIXPrefix(cpu *Z80) {
	cpu.execIndexPrefix(0xDD)
}

// InstOpFDPrefix handles the FD prefix (IY index register).
func (er *ControlUnit) InstOpFDPrefix(cpu *Z80) {
	cpu.execIndexPrefix(0xFD)
}