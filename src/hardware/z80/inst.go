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
// HALT is 4 T-states: INI(1) + HALT(1) + 2 padding = 4.
func (er *ControlUnit) InstOpHalt(cpu *Z80) {
	cpu.halted = true
	cpu.next = er.GetT2Chain0()
}

// InstOpNOP implements the NOP instruction (4 T-states total).
// INI does the fetch (1 T-state), so NOP needs 3 more idle cycles.
// Each micro-op represents one T-state.
func (er *ControlUnit) InstOpNOP(cpu *Z80) {
	// First idle cycle
	cpu.next = er.GetInstOpNOP1()
}

// InstOpNOP1 is the second T-state of NOP (idle).
func (er *ControlUnit) InstOpNOP1(cpu *Z80) {
	cpu.next = er.GetInstOpNOP2()
}

// InstOpNOP2 is the third T-state of NOP (idle), then return to dispatcher.
func (er *ControlUnit) InstOpNOP2(cpu *Z80) {
	er.ReturnToDispatcher(cpu)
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
// Implementation is in cb.go.

// InstOpEDPrefix handles the ED prefix: fetch the ED opcode and dispatch
// through the ED table. Opcodes with dedicated micro-op chains run with
// correct T-state timing; undefined ED opcodes act as 8 T-state NOPs.
func (er *ControlUnit) InstOpEDPrefix(cpu *Z80) {
	op := cpu.fetchByteR()
	cpu.opReg = op
	if fn := er.edTable[op]; fn != nil {
		cpu.next = fn
		return
	}
	// Undefined ED opcode acts as 8 T-state NOP: INI(1) + EDPrefix(1) + T6Chain0(6) = 8
	cpu.next = er.GetT6Chain0()
}

// InstOpIXPrefix handles the DD prefix (IX index register).
// Sets the index prefix and fetches the next opcode (the indexed instruction).
func (er *ControlUnit) InstOpIXPrefix(cpu *Z80) {
	cpu.indexPrefix = 0xDD
	// The DD prefix does not modify the flags, so the internal Q latch is
	// cleared during its M1 cycle. This matters for undocumented X/Y sampling
	// in SCF/CCF which reads (A | (F ^ Q)).
	cpu.q = 0

	// Fetch the indexed opcode (M1 cycle increments R)
	op := cpu.fetchByteR()
	cpu.opReg = op

	if op == 0xCB {
		// DD CB: indexed CB instruction — dedicated chain.
		cpu.next = er.GetInstOpIndexedCBPrefix()
		return
	}
	// The DD prefix itself occupies 4 T-states on real hardware: the opcode
	// fetch above is one, and the Z80 stretches the M1 cycle with 3
	// additional memory-read wait states. Model that stretch with the
	// indexed wait chain, which ends by dispatching to the real instruction.
	cpu.next = er.GetInstOpIndexWait1()
}

// InstOpFDPrefix handles the FD prefix (IY index register).
// Sets the index prefix and fetches the next opcode (the indexed instruction).
func (er *ControlUnit) InstOpFDPrefix(cpu *Z80) {
	cpu.indexPrefix = 0xFD
	// The FD prefix does not modify the flags, so the internal Q latch is
	// cleared during its M1 cycle. This matters for undocumented X/Y sampling
	// in SCF/CCF which reads (A | (F ^ Q)).
	cpu.q = 0

	// Fetch the indexed opcode (M1 cycle increments R)
	op := cpu.fetchByteR()
	cpu.opReg = op

	if op == 0xCB {
		// FD CB: indexed CB instruction — dedicated chain.
		cpu.next = er.GetInstOpIndexedCBPrefix()
		return
	}
	// The FD prefix itself occupies 4 T-states on real hardware: the opcode
	// fetch above is one, and the Z80 stretches the M1 cycle with 3
	// additional memory-read wait states. Model that stretch with the
	// indexed wait chain, which ends by dispatching to the real instruction.
	cpu.next = er.GetInstOpIndexWait1()
}

// ---------------------------------------------------------------------------
// Indexed (DD/FD) prefix stretch — after fetching the index prefix the Z80
// stretches the following M1 cycle with internal wait T-states while it
// latches the opcode. The SST traces show these wait states assert no bus
// pins at all, so they are modeled as pure wait micro-ops that end by
// dispatching to the real instruction (cpu.opReg holds the prefix, the
// opcode is fetched by the instruction itself).
// ---------------------------------------------------------------------------

// InstOpIndexWait1 is the first prefix-stretch micro-op.
func (er *ControlUnit) InstOpIndexWait1(cpu *Z80) {
	cpu.next = er.GetInstOpIndexWait2()
}

// InstOpIndexWait2 is the second prefix-stretch micro-op.
func (er *ControlUnit) InstOpIndexWait2(cpu *Z80) {
	cpu.next = er.GetInstOpIndexWait3()
}

// InstOpIndexWait3 is the third prefix-stretch micro-op; after it the real
// instruction is dispatched based on cpu.opReg (which holds the prefix byte).
func (er *ControlUnit) InstOpIndexWait3(cpu *Z80) {
	if er.modeTable[cpu.opReg] != nil {
		cpu.next = er.modeTable[cpu.opReg]
	} else {
		// Undefined opcode - treat as NOP
		cpu.next = er.GetInstOpNOP()
	}
}
