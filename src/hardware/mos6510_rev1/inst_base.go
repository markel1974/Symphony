package mos6510_rev1

// stackAddr is the base of the stack page ($0100). It is also added to an address to
// carry into the high byte when indexing crosses a page.
const (
	stackAddr = 0x100
)

// OpBase provides shared control-unit context for instruction micro-op implementations.
type OpBase struct {
	cu *ControlUnit
}

// NewOpBase creates an OpBase bound to the given control unit.
func NewOpBase(cu *ControlUnit) *OpBase {
	return &OpBase{cu: cu}
}

// InstOpHalt is the micro-op of a CPU stopped by RDY low: it does nothing and performs
// no bus access. SetRDYLow(false) restores the micro-op saved by setModeHalt.
//
//go:nosplit
func (er *OpBase) InstOpHalt(_ *CPU) {
}

// InstOpINI is T1 of every instruction: the opcode fetch at PC, PC+1, then dispatch to
// the addressing mode of the opcode (modeTable). Interrupts are recognized here, at the
// instruction boundary (Interrupts.Compute, using the opFlags left by the previous
// instruction): RESET, NMI and IRQ replace the fetch with their own sequence. With RDY
// low the CPU halts before the fetch (no interrupt is recognized while RDY is low).
//
// Conventions of all the micro-ops (one micro-op = one cycle = one bus access):
// every read returns ok=false while RDY is low; the micro-op then returns without
// side effects and is executed again when RDY returns high (TestSST6502RDY checks this).
// Writes are not stopped by RDY, as on the 6510.
//
//go:nosplit
func (er *OpBase) InstOpINI(cpu *CPU) {
	// https://www.zimmers.net/cbmpics/cbm/c64/vic-ii.txt
	// Interrupts are only recognized if the RDY line is high
	if cpu.rdyLow {
		cpu.setModeHalt()
		return
	}
	opFlags := cpu.opFlags
	cpu.opFlags = 0
	if cpu.interrupts.Compute(cpu.iFlag, opFlags) {
		return
	}
	v, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.op = v
	cpu.pc++
	cpu.next = cpu.modeTable[cpu.op]
}
