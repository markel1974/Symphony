package z80

// ops_base.go — the ControlUnit micro-op instruction implementations.
//
// Every micro-op is a method on *ControlUnit taking *Z80 as a parameter,
// mirroring the mos6510_rev1 architecture. Each micro-op performs one machine
// cycle (bus read/write, or internal T-state cost) and assigns cpu.next to
// the next micro-op in the chain.

// ---------------------------------------------------------------------------
// Instruction fetch / decode
// ---------------------------------------------------------------------------

// OpDispatcher is the instruction fetch entry point: check for interrupts,
// fetch the opcode, and dispatch to the first micro-op of the instruction.

// OpsBase provides shared micro-operations for core Z80 instruction dispatch and timing.
type OpsBase struct {
	cu *ControlUnit
}

// NewOpsBase creates an OpsBase bound to the provided control unit.
func NewOpsBase(cu *ControlUnit) *OpsBase {
	return &OpsBase{
		cu: cu,
	}
}

// OpDispatcher dispatches the next instruction, handling interrupts, halt state, ED-prefixed opcodes, and undefined NOPs.
func (er *OpsBase) OpDispatcher(cpu *Z80) {
	// Check for interrupts and handle NMI/IRQ. Compute() also clears eiDelay.
	if cpu.Compute() {
		return
	}

	// Halted: wait for NMI
	if cpu.halted {
		cpu.next = er.cu.GetInstOpHalt()
		return
	}

	// Reset index prefix after previous instruction completed
	cpu.indexPrefix = 0

	// Snapshot F for Q latch computation
	cpu.prevF = cpu.f
	cpu.fModified = false

	// Fetch opcode and dispatch. M1 cycles increment R.
	op := cpu.FetchByteR()
	cpu.SetOpReg(op)

	// Handle ED prefix inline to avoid extra T-state.
	// In the real Z80, the ED prefix and following opcode are fetched in the
	// same machine cycle, so they should only count as 1 T-state in this model.
	if op == 0xED {
		op = cpu.FetchByteR()
		cpu.SetOpReg(op)
		if fn := er.cu.GetEdTable(op); fn != nil {
			cpu.next = fn
			return
		}
		cpu.ExecEDDeprecated(op)
		er.cu.ReturnToDispatcher(cpu)
		return
	}

	// Look up in mode table and dispatch
	if mt := er.cu.GetModeTable(op); mt != nil {
		cpu.next = mt
	} else {
		// Undefined opcode - treat as NOP
		cpu.next = er.cu.GetInstOpNOP()
	}
}

// OpHalt halts the CPU until an interrupt occurs.
// HALT is 4 T-states: INI(1) + HALT(1) + 2 micro-op private.
func (er *OpsBase) OpHalt(cpu *Z80) {
	cpu.halted = true
	cpu.next = er.microOpHaltD1
}

// microOpHaltD1: D1 (T3) — halt phase (noop).
func (er *OpsBase) microOpHaltD1(cpu *Z80) {
	cpu.next = er.microOpHaltD2
}

// microOpHaltD2: D2 (T4) — return to dispatcher.
func (er *OpsBase) microOpHaltD2(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// OpNOP implements the NOP instruction (4 T-states total).
// INI does the fetch (1 T-state), so NOP needs 3 more idle cycles.
// Each micro-op represents one T-state.
func (er *OpsBase) OpNOP(cpu *Z80) {
	// First idle cycle
	cpu.next = er.cu.GetInstOpNOP1()
}

// OpNOP1 is the second T-state of NOP (idle).
func (er *OpsBase) OpNOP1(cpu *Z80) {
	cpu.next = er.cu.GetInstOpNOP2()
}

// OpNOP2 is the third T-state of NOP (idle), then return to dispatcher.
func (er *OpsBase) OpNOP2(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---------------------------------------------------------------------------
// Interrupt handlers
// ---------------------------------------------------------------------------

// InstOpNMI and InstOpIRQ0..2 are implemented in interrupts.go where the
// interrupt Acknowledge sequences live.

// ---------------------------------------------------------------------------
// Prefix handlers
// ---------------------------------------------------------------------------

// InstOpCBPrefix handles the CB prefix.
// Implementation is in ops_cb.go.

// OpEDPrefix handles the ED prefix: fetch the ED opcode and dispatch
// through the ED table. Opcodes with dedicated micro-op chains run with
// correct T-state timing; undefined ED opcodes act as 8 T-state NOPs.
func (er *OpsBase) OpEDPrefix(cpu *Z80) {
	op := cpu.FetchByteR()
	cpu.SetOpReg(op)
	if fn := er.cu.GetEdTable(op); fn != nil {
		cpu.next = fn
		return
	}
	// Undefined ED opcode acts as 8 T-state NOP: INI(1) + EDPrefix(1) + 6 micro-op private
	cpu.next = er.microOpEDNOPD1
}

// microOpEDNOPD1: D1 (T3) — noop.
func (er *OpsBase) microOpEDNOPD1(cpu *Z80) {
	cpu.next = er.microOpEDNOPD2
}

// microOpEDNOPD2: D2 (T4) — noop.
func (er *OpsBase) microOpEDNOPD2(cpu *Z80) {
	cpu.next = er.microOpEDNOPD3
}

// microOpEDNOPD3: D3 (T5) — noop.
func (er *OpsBase) microOpEDNOPD3(cpu *Z80) {
	cpu.next = er.microOpEDNOPD4
}

// microOpEDNOPD4: D4 (T6) — noop.
func (er *OpsBase) microOpEDNOPD4(cpu *Z80) {
	cpu.next = er.microOpEDNOPD5
}

// microOpEDNOPD5: D5 (T7) — noop.
func (er *OpsBase) microOpEDNOPD5(cpu *Z80) {
	cpu.next = er.microOpEDNOPD6
}

// microOpEDNOPD6: D6 (T8) — return to dispatcher.
func (er *OpsBase) microOpEDNOPD6(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// OpIXPrefix handles the DD prefix (IX index register).
// Sets the index prefix and fetches the next opcode (the indexed instruction).
func (er *OpsBase) OpIXPrefix(cpu *Z80) {
	cpu.indexPrefix = 0xDD
	// The DD prefix does not modify the flags, so the internal Q latch is
	// cleared during its M1 cycle. This matters for undocumented X/Y sampling
	// in SCF/CCF which reads (A | (F ^ Q)).
	cpu.q = 0

	// Fetch the indexed opcode (M1 cycle increments R)
	op := cpu.FetchByteR()
	cpu.SetOpReg(op)
	if op == 0xCB {
		// DD CB: indexed CB instruction — dedicated chain.
		cpu.next = er.cu.GetInstOpIndexedCBPrefix()
		return
	}
	// The DD prefix itself occupies 4 T-states on real hardware: the opcode
	// fetch above is one, and the Z80 stretches the M1 cycle with 3
	// additional memory-read wait states. Model that stretch with the
	// indexed wait chain, which ends by dispatching to the real instruction.
	cpu.next = er.cu.GetInstOpIndexWait1()
}

// OpFDPrefix handles the FD prefix (IY index register).
// Sets the index prefix and fetches the next opcode (the indexed instruction).
func (er *OpsBase) OpFDPrefix(cpu *Z80) {
	cpu.indexPrefix = 0xFD
	// The FD prefix does not modify the flags, so the internal Q latch is
	// cleared during its M1 cycle. This matters for undocumented X/Y sampling
	// in SCF/CCF which reads (A | (F ^ Q)).
	cpu.q = 0

	// Fetch the indexed opcode (M1 cycle increments R)
	op := cpu.FetchByteR()
	cpu.SetOpReg(op)
	if op == 0xCB {
		// FD CB: indexed CB instruction — dedicated chain.
		cpu.next = er.cu.GetInstOpIndexedCBPrefix()
		return
	}
	// The FD prefix itself occupies 4 T-states on real hardware: the opcode
	// fetch above is one, and the Z80 stretches the M1 cycle with 3
	// additional memory-read wait states. Model that stretch with the
	// indexed wait chain, which ends by dispatching to the real instruction.
	cpu.next = er.cu.GetInstOpIndexWait1()
}

// ---------------------------------------------------------------------------
// Indexed (DD/FD) prefix stretch — after fetching the index prefix the Z80
// stretches the following M1 cycle with internal wait T-states while it
// latches the opcode. The SST traces show these wait states assert no bus
// pins at all, so they are modeled as pure wait micro-ops that end by
// dispatching to the real instruction (cpu.GetOpReg()) holds the prefix, the
// opcode is fetched by the instruction itself).
// ---------------------------------------------------------------------------

// OpIndexWait1 is the first prefix-stretch micro-op.
func (er *OpsBase) OpIndexWait1(cpu *Z80) {
	cpu.next = er.cu.GetInstOpIndexWait2()
}

// OpIndexWait2 is the second prefix-stretch micro-op.
func (er *OpsBase) OpIndexWait2(cpu *Z80) {
	cpu.next = er.cu.GetInstOpIndexWait3()
}

// OpIndexWait3 is the third prefix-stretch micro-op; after it the real
// instruction is dispatched based on cpu.GetOpReg() (which holds the prefix byte).
func (er *OpsBase) OpIndexWait3(cpu *Z80) {
	if mt := er.cu.GetModeTable(cpu.GetOpReg()); mt != nil {
		cpu.next = mt
	} else {
		// Undefined opcode - treat as NOP
		cpu.next = er.cu.GetInstOpNOP()
	}
}
