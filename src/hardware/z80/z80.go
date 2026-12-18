package z80

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	REG_B  = 0
	REG_C  = 1
	REG_D  = 2
	REG_E  = 3
	REG_H  = 4
	REG_L  = 5
	REG_A  = 6
	REG_BC = 7
	REG_DE = 8
	REG_HL = 9
	REG_I  = 10
	REG_R  = 11
	// Alternate register pairs for EXX.
	REG_BCP = 12
	REG_DEP = 13
	REG_HLP = 14
	REG_SP  = 15
)

// Z80 emulates the Zilog Z80 8-bit CPU.
type Z80 struct {
	*component.BaseComponent
	reflect            *Z80Reflect
	label              string
	next               func(cpu *Z80)
	a                  uint8
	f                  uint8
	bc                 uint16
	de                 uint16
	hl                 uint16
	afP                uint16 //!< Shadow AF pair (A<<8|F, low F bits masked to 0xf8).
	bcP                uint16
	deP                uint16
	hlP                uint16
	sp                 uint16
	pc                 uint16
	i                  uint8
	r                  uint8
	iff1               bool
	iff2               bool
	im                 uint8
	halted             bool
	nmiActive          bool   //!< NMI line asserted (level state of the request).
	nmiPending         bool   //!< NMI request waiting to be serviced.
	nmiAckPending      bool   //!< NMI acknowledge sequence in progress.
	irqActive          bool   //!< IRQ line asserted (level state of the request).
	irqPending         bool   //!< IRQ request waiting to be serviced.
	irqAckPending      bool   //!< IRQ acknowledge sequence in progress.
	irqBreaker         bool   //!< Suppresses IRQ re-entry while the line stays asserted.
	eiDelay            bool   //!< EI deferred-enable flop armed.
	tStates            uint64 //!< Accumulated T-state counter, used for interrupt request timing.
	firstNMITStates    uint64 //!< T-state at which the current pending NMI was first requested.
	firstIrqTStates    uint64 //!< T-state at which the current pending IRQ was first requested.
	instructionCount   uint64 //!< Number of instructions executed.
	verbose            bool   //!< Trace output.
	inst               *Instruction
	instructionTable   [256]*InstructionTemplate
	instructionTableCB [256]*InstructionTemplate
	instructionTableED [256]*InstructionTemplate
	bus                *Bus
}

// NewZ80 initializes and returns a new Z80 CPU instance with the provided id.
func NewZ80(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Z80 {
	cpu := &Z80{
		BaseComponent: component.NewBaseComponent(),
		label:         label,
	}
	cpu.reflect = NewZ80Reflect(cpu, factory, parent, Identifier(), instance, references.IdIZ80(cpu, label, instance))
	// A single Instruction is reused for every fetched opcode: decoding
	// overwrites its fields in place, so no per-fetch allocation is needed.
	cpu.inst = &Instruction{}
	return cpu
}

// Setup initializes the Z80 CPU.
func (cpu *Z80) Setup() error {
	cpu.bus = NewBus(cpu, cpu.GetFactory(), cpu.label, 0)
	if err := cpu.bus.Setup(); err != nil {
		return err
	}
	cpu.buildInstructionTable()
	cpu.Reset()
	return nil
}

// Bind initializes the connections between the CPU and its socket, quartz, and bus.
func (cpu *Z80) Bind(socket references.IZ80Socket, quartz references.IQuartz, bus references.IZ80Bus) error {
	return cpu.bus.Bind(bus)
}

// Connect establishes necessary connections for the CPU, preparing it for operation.
func (cpu *Z80) Connect() error {
	return nil
}

// EmulationRequired indicates whether emulation is necessary for the Z80 CPU.
func (cpu *Z80) EmulationRequired() bool {
	return true
}

// Internal determines whether the CPU is in an internal state, returning false as the default implementation.
func (cpu *Z80) Internal() bool {
	return false
}

// Reset initializes or restores the CPU to a default state.
func (cpu *Z80) Reset() {
	cpu.a = 0
	cpu.f = 0
	cpu.bc = 0
	cpu.de = 0
	cpu.hl = 0
	cpu.afP = 0
	cpu.bcP = 0
	cpu.deP = 0
	cpu.hlP = 0
	cpu.sp = 0
	cpu.pc = 0
	cpu.i = 0
	cpu.r = 0
	cpu.iff1 = false
	cpu.iff2 = false
	cpu.im = 0
	cpu.halted = false
	cpu.nmiPending = false
	cpu.nmiActive = false
	cpu.nmiAckPending = false
	cpu.irqPending = false
	cpu.irqActive = false
	cpu.irqAckPending = false
	cpu.irqBreaker = false
	cpu.eiDelay = false
	cpu.instructionCount = 0
	cpu.inst.iTemplate = nil
	cpu.inst.immediate = 0
	cpu.bus.Reset()
}

// WriteMem writes a byte to memory through the CPU bus.
func (cpu *Z80) WriteMem(addr uint16, value uint8, cpuRef *Z80) {
	cpu.bus.Write(addr, value)
}

// ReadMem reads a byte from memory through the CPU bus.
func (cpu *Z80) ReadMem(addr uint16, isInstruction bool, cpuRef *Z80) byte {
	return cpu.bus.Read(addr)
}

// ReadInterruptAcknowledge returns the byte placed on the data bus during an
// interrupt acknowledge cycle. Hardware places an opcode (IM0) or the low
// byte of the vector (IM2) on the bus through the interrupt acknowledge
// mechanism, not as a plain memory read at the current PC; the Bus exposes a
// dedicated hook for it.
func (cpu *Z80) ReadInterruptAcknowledge() byte {
	if cpu.bus.InterruptAcknowledge != nil {
		return cpu.bus.InterruptAcknowledge(cpu.pc)
	}
	return cpu.bus.Read(cpu.pc)
}

// GetA returns the accumulator register.
func (cpu *Z80) GetA() uint8 {
	return cpu.a
}

// SetA sets the accumulator register.
func (cpu *Z80) SetA(value uint8) {
	cpu.a = value
}

// GetF returns the flags register.
func (cpu *Z80) GetF() uint8 {
	return cpu.f
}

// SetF sets the flags register.
func (cpu *Z80) SetF(value uint8) {
	cpu.f = value
}

// GetB returns the B register.
func (cpu *Z80) GetB() uint8 {
	return uint8(cpu.bc >> 8)
}

// GetC returns the C register.
func (cpu *Z80) GetC() uint8 {
	return uint8(cpu.bc)
}

// GetD returns the D register.
func (cpu *Z80) GetD() uint8 {
	return uint8(cpu.de >> 8)
}

// GetE returns the E register.
func (cpu *Z80) GetE() uint8 {
	return uint8(cpu.de)
}

// GetH returns the H register.
func (cpu *Z80) GetH() uint8 {
	return uint8(cpu.hl >> 8)
}

// GetL returns the L register.
func (cpu *Z80) GetL() uint8 {
	return uint8(cpu.hl)
}

// SetB sets the B register.
func (cpu *Z80) SetB(value uint8) {
	cpu.bc = (cpu.bc & 0x00ff) | uint16(value)<<8
}

// SetC sets the C register.
func (cpu *Z80) SetC(value uint8) {
	cpu.bc = (cpu.bc & 0xff00) | uint16(value)
}

// GetBC returns the BC register pair.
func (cpu *Z80) GetBC() uint16 {
	return cpu.bc
}

// SetBC sets the BC register pair.
func (cpu *Z80) SetBC(value uint16) {
	cpu.bc = value
}

// GetDE returns the DE register pair.
func (cpu *Z80) GetDE() uint16 {
	return cpu.de
}

// SetD sets the D register.
func (cpu *Z80) SetD(value uint8) {
	cpu.de = (cpu.de & 0x00ff) | uint16(value)<<8
}

// SetDE sets the DE register pair.
func (cpu *Z80) SetDE(value uint16) {
	cpu.de = value
}

// GetHL returns the HL register pair.
func (cpu *Z80) GetHL() uint16 {
	return cpu.hl
}

// SetHL sets the HL register pair.
func (cpu *Z80) SetHL(value uint16) {
	cpu.hl = value
}

// GetSP returns the stack pointer.
func (cpu *Z80) GetSP() uint16 {
	return cpu.sp
}

// SetSP sets the stack pointer.
func (cpu *Z80) SetSP(value uint16) {
	cpu.sp = value
}

// IncrementSP increments the stack pointer by 1.
func (cpu *Z80) IncrementSP() {
	cpu.sp++
}

// DecrementSP decrements the stack pointer by 1.
func (cpu *Z80) DecrementSP() {
	cpu.sp--
}

// Push writes a 16-bit value onto the stack (high byte first), as the
// interrupt acknowledge sequences do.
func (cpu *Z80) Push(value uint16) {
	cpu.DecrementSP()
	cpu.WriteMem(cpu.GetSP(), uint8(value>>8), cpu)
	cpu.DecrementSP()
	cpu.WriteMem(cpu.GetSP(), uint8(value&0xff), cpu)
}

// Pop reads a 16-bit value from the stack (high byte first).
func (cpu *Z80) Pop() uint16 {
	low := uint16(cpu.ReadMem(cpu.GetSP(), false, cpu))
	cpu.IncrementSP()
	high := uint16(cpu.ReadMem(cpu.GetSP(), false, cpu)) << 8
	cpu.IncrementSP()
	return high | low
}

// GetPC returns the program counter.
func (cpu *Z80) GetPC() uint16 {
	return cpu.pc
}

// SetPC sets the program counter.
func (cpu *Z80) SetPC(value uint16) {
	cpu.pc = value
}

// GetI returns the interrupt vector register.
func (cpu *Z80) GetI() uint8 {
	return cpu.i
}

// SetI sets the interrupt vector register.
func (cpu *Z80) SetI(value uint8) {
	cpu.i = value
}

// GetR returns the memory refresh register.
func (cpu *Z80) GetR() uint8 {
	return cpu.r
}

// SetR sets the memory refresh register.
func (cpu *Z80) SetR(value uint8) {
	cpu.r = value
}

// SetFlagValue sets or clears a flag.
func (cpu *Z80) SetFlagValue(flag uint8, value bool) {
	mask := uint8(1) << flag
	if value {
		cpu.f |= mask
	} else {
		cpu.f &= ^mask
	}
}

// GetFlag returns the value of a flag.
func (cpu *Z80) GetFlag(flag uint8) bool {
	return cpu.f&(1<<flag) != 0
}

// SetFlag sets a specific flag (the flag is a FLAG_* index).
func (cpu *Z80) SetFlag(flag uint8) {
	cpu.f |= 1 << flag
}

// FlagIsSet returns true if the specified flag is set (the flag is a
// FLAG_* index).
func (cpu *Z80) FlagIsSet(flag uint8) bool {
	return cpu.f&(1<<flag) != 0
}

// ResetFlag clears a flag.
func (cpu *Z80) ResetFlag(flag uint8) {
	cpu.SetFlagValue(flag, false)
}

// GetByteReg returns the value of a byte register (A, B, C, D, E, H, L).
func (cpu *Z80) GetByteReg(reg uint8) uint8 {
	switch reg {
	case REG_B:
		return cpu.GetB()
	case REG_C:
		return cpu.GetC()
	case REG_D:
		return cpu.GetD()
	case REG_E:
		return cpu.GetE()
	case REG_H:
		return cpu.GetH()
	case REG_L:
		return cpu.GetL()
	default:
		return cpu.a
	}
}

// SetByteReg sets the value of a byte register.
func (cpu *Z80) SetByteReg(reg uint8, value uint8) {
	switch reg {
	case REG_B:
		cpu.bc = (cpu.bc & 0x00ff) | uint16(value)<<8
	case REG_C:
		cpu.bc = (cpu.bc & 0xff00) | uint16(value)
	case REG_D:
		cpu.de = (cpu.de & 0x00ff) | uint16(value)<<8
	case REG_E:
		cpu.de = (cpu.de & 0xff00) | uint16(value)
	case REG_H:
		cpu.hl = (cpu.hl & 0x00ff) | uint16(value)<<8
	case REG_L:
		cpu.hl = (cpu.hl & 0xff00) | uint16(value)
	default:
		cpu.a = value
	}
}

// GetWordReg returns a word register value (BC, DE, HL and alternates).
func (cpu *Z80) GetWordReg(reg uint8) uint16 {
	switch reg {
	case REG_BC:
		return cpu.bc
	case REG_DE:
		return cpu.de
	case REG_HL:
		return cpu.hl
	case REG_BCP:
		return cpu.bcP
	case REG_DEP:
		return cpu.deP
	case REG_HLP:
		return cpu.hlP
	case REG_SP:
		return cpu.sp
	default:
		return 0
	}
}

// SetWordReg sets a word register value.
func (cpu *Z80) SetWordReg(reg uint8, value uint16) {
	switch reg {
	case REG_BC:
		cpu.bc = value
	case REG_DE:
		cpu.de = value
	case REG_HL:
		cpu.hl = value
	case REG_BCP:
		cpu.bcP = value
	case REG_DEP:
		cpu.deP = value
	case REG_HLP:
		cpu.hlP = value
	case REG_SP:
		cpu.sp = value
	}
}

// Emulate executes one instruction cycle.
func (cpu *Z80) Emulate() {
	// EI deferred enable takes effect after the previous instruction: the
	// flop runs before interrupt sampling so that an interrupt requested
	// while EI was in flight is still gated by the old iff1 for one more
	// instruction, exactly like hardware.
	cpu.eiDelayFlop()

	// Sample the interrupt lines at the instruction boundary, exactly like
	// the fetch phase of the 6510 model: NMI has top priority (edge
	// triggered, ignores iff1/iff2), then IRQ when iff1 is set (level
	// triggered). When an interrupt is taken the normal fetch is skipped.
	if cpu.serviceInterrupts() {
		return
	}

	if cpu.halted {
		return
	}

	inst := cpu.fetchInstruction()
	cpu.executeInstruction(inst)
}

// fetchInstruction fetches the next instruction from memory, decoding it
// into the pre-allocated cpu.inst record. No new Instruction pointer is
// emitted per fetch: only the fields of the reusable record are overwritten.
func (cpu *Z80) fetchInstruction() *Instruction {
	opcode := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.r = (cpu.r + 1) & 0x7f
	return cpu.fetchInstructionWithOpcode(opcode)
}

// fetchInstructionAt decodes the instruction at the given address without
// advancing the PC. It is used by the IM0 interrupt acknowledge, which must
// execute the opcode placed on the data bus without disturbing the normal
// fetch sequence.
func (cpu *Z80) fetchInstructionAt(addr uint16) *Instruction {
	opcode := cpu.bus.Read(addr)
	return cpu.fetchInstructionWithOpcode(opcode)
}

// fetchInstructionFromOpcode decodes an instruction whose opcode is already
// known (e.g. placed on the data bus during an interrupt acknowledge) into
// the reusable cpu.inst record. The caller is responsible for the PC.
func (cpu *Z80) fetchInstructionFromOpcode(opcode byte) *Instruction {
	return cpu.fetchInstructionWithOpcode(opcode)
}

// fetchInstructionWithOpcode decodes the given main-table opcode (resolving
// CB/ED prefixes and fetching immediates) into the reusable cpu.inst record.
// The caller is responsible for any PC advancement and R refresh.
func (cpu *Z80) fetchInstructionWithOpcode(opcode byte) *Instruction {
	inst := cpu.inst
	template := cpu.instructionTable[opcode]
	// Resolve CB/ED prefixes: the handler for the prefixed opcode is the
	// template found in the corresponding sub-table.
	switch opcode {
	case 0xCB:
		sub := cpu.bus.Read(cpu.pc)
		cpu.pc++
		cpu.r = (cpu.r + 1) & 0x7f
		template = cpu.instructionTableCB[sub]
	case 0xED:
		sub := cpu.bus.Read(cpu.pc)
		cpu.pc++
		cpu.r = (cpu.r + 1) & 0x7f
		template = cpu.instructionTableED[sub]
	}
	inst.iTemplate = template
	inst.immediate = 0
	inst.additionalTStates = 0
	inst.rIncrement = 0
	inst.offset = 0
	if inst.iTemplate == nil {
		return inst
	}

	// Fetch immediates if needed
	if inst.iTemplate.immediateLen > 0 {
		for i := 0; i < inst.iTemplate.immediateLen; i++ {
			b := cpu.bus.Read(cpu.pc)
			cpu.pc++
			inst.immediate |= uint(b) << (i * 8)
		}
	}

	// Expose the signed displacement operand separately so handlers can use
	// inst.offset directly. TYPE_OFFSET and TYPE_DISP both carry a single
	// signed 8-bit displacement; TYPE_OFFSET_IMM_N carries a displacement in
	// the low byte and an immediate in the high byte.
	switch inst.iTemplate.iType {
	case TYPE_OFFSET, TYPE_DISP:
		inst.offset = int(int8(inst.immediate))
	case TYPE_OFFSET_IMM_N:
		inst.offset = int(int8(inst.immediate & 0xff))
	}

	return inst
}

// executeInstruction executes the given instruction.
func (cpu *Z80) executeInstruction(inst *Instruction) {
	if inst == nil || inst.iTemplate == nil {
		// Undefined opcode: treated as a NOP, matching common emulator
		// behaviour; the CPU keeps running.
		cpu.tStates += 4
		return
	}

	if inst.iTemplate.handler != nil {
		inst.iTemplate.handler(inst)
	}

	// Accumulate the T-state cost of the instruction just executed. The
	// counter feeds the interrupt request-distance checks; branch handlers
	// add their penalty via additionalTStates.
	cost := uint64(inst.iTemplate.tStates)
	if cost == 0 {
		cost = 4 // Default M1 fetch cost when the template has no cost.
	}
	cpu.tStates += cost + uint64(inst.additionalTStates)
}
