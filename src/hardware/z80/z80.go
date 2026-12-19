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
)

// Z80 emulates the Zilog Z80 8-bit CPU as a clock-driven temporal machine,
// not an instruction interpreter. The core is a finite state machine over
// micro-operations (threaded code, same model as mos6510_rev1).
//
// Three invariants define the execution model — every change to this package
// must preserve all of them:
//
//  1. Emulate() corresponds to a single clock impulse (one T-state). It never
//     runs a whole instruction and never counts cycles internally: there is
//     no cycleCost and no bulk timing accounting anywhere.
//
//  2. cpu.next identifies the next micro-op. The meaning of "executing" an
//     instruction is not contained in any single function — it is distributed
//     across the network of micro-ops linked by assignments to cpu.next.
//     Emulate() executes exactly the micro-op cpu.next points to; the
//     micro-op decides what comes next (another micro-op of the chain, a
//     padding chain op, or ReturnToDispatcher).
//
//  3. Every micro-op must preserve the correct temporal progression: it
//     models the bus activity (or internal wait) of exactly one T-state and
//     always leaves cpu.next set to a valid micro-op, so the machine can be
//     suspended and resumed at any T-state boundary (external devices take
//     over between Emulate() calls).
//
//  4. A micro-op must not alter the clock semantics arbitrarily: the timing
//     contract (one micro-op == one T-state) is verified independently of the
//     instruction's semantics. No micro-op may add or consume extra clock
//     impulses, and none may mutate the timing state (e.g. the eiDelay flop)
//     as a side effect of what an instruction means.
//
// The state transition is S(t+1) = F(S(t), E(t)): the next state depends on
// the current register/memory state, the selected micro-op, and external
// events (bus wait states, NMI/IRQ lines). Reading a single function tells
// you what a micro-op does, but the instruction's behavior — and its total
// T-state count — only emerges from composing the chain, and its T-state
// assignment only exists at runtime. Do not "simplify" Emulate() into an
// instruction loop: that would destroy the temporal model.
type Z80 struct {
	*component.BaseComponent
	reflect     *Z80Reflect
	label       string
	next        func(cpu *Z80) // micro-op chain: each micro-op sets cpu.next to the next
	nextName    string         // debug name of the current micro-op (irq service chains)
	cu          *ControlUnit   // micro-op registry / dispatcher
	a           uint8
	f           uint8
	aP          uint8 // shadow accumulator (EX AF,AF')
	fP          uint8 // shadow flags (EX AF,AF')
	bc          uint16
	de          uint16
	hl          uint16
	bcP         uint16
	deP         uint16
	hlP         uint16
	sp          uint16
	pc          uint16
	i           uint8
	r           uint8
	ix          uint16 // index register selected by the last DD/FD prefix
	iy          uint16
	indexPrefix uint8  // 0 = none, DD, or FD
	effAddr     uint16 // (IX+d)/(IY+d) effective address computed by opByte
	iff1        bool
	iff2        bool
	im          uint8
	halted      bool
	nmiPending  bool
	nmiActive   bool
	irqPending  bool
	eiDelay     bool
	irqTaken    bool // set by Emulate when an interrupt service chain was installed
	bus         *Bus

	// Micro-op chain temporary registers (mos6510-style)
	opReg   uint8  // operand byte fetched during micro-op chain
	wordReg uint16 // 16-bit value (immediate, address, etc.)
	opVal   uint8  // operand value for multi-phase chains
	opId    uint8  // opcode identifier for multi-phase chains

	atInstructionBoundary bool   // true when cpu.next is the dispatcher (instruction complete)
	addrReg               uint16 // memory address for read/write micro-ops
	dataReg               uint8  // data register for ALU operations
	tmpReg                uint8  // temporary register for intermediate results

	// CB prefix micro-op state
	cbPrefixOp    uint8
	cbPrefixType  uint8
	cbPrefixBit   uint8
	cbPrefixReg   uint8
	cbPrefixPhase uint8

	// Undocumented internal registers (verified by SST fixtures)
	wz        uint16 // MEMPTR: tracks last memory address accessed (for X/Y flag bits)
	q         uint8  // Q latch: captures F if instruction modified flags, else 0
	prevF     uint8  // snapshot of F before instruction starts
	fModified bool   // set true if instruction wrote to F (for Q computation)
}

// NewZ80 initializes and returns a new Z80 CPU instance with the provided id.
func NewZ80(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Z80 {
	cpu := &Z80{
		BaseComponent: component.NewBaseComponent(),
		label:         label,
		cu:            NewControlUnit(),
	}
	cpu.reflect = NewZ80Reflect(cpu, factory, parent, Identifier(), instance, references.IdIZ80(cpu, label, instance))
	return cpu
}

// Setup initializes the Z80 CPU.
func (cpu *Z80) Setup() error {
	cpu.bus = NewBus(cpu, cpu.GetFactory(), cpu.label, 0)
	if err := cpu.bus.Setup(); err != nil {
		return err
	}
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
	// Reset next micro-op pointer.
	if cpu.cu != nil {
		cpu.next = cpu.cu.GetInstOpINI()
	} else {
		cpu.next = func(c *Z80) {} // no-op until control unit is attached
	}

	// Registers and state.
	cpu.a = 0
	cpu.f = 0
	cpu.aP = 0
	cpu.fP = 0
	cpu.bc = 0
	cpu.de = 0
	cpu.hl = 0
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
	cpu.irqPending = false
	cpu.eiDelay = false
	cpu.wz = 0
	cpu.q = 0
	cpu.prevF = 0
	cpu.fModified = false
	cpu.next = cpu.cu.InstOpINI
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
	cpu.fModified = true
}

// GetFlag returns the value of a flag.
func (cpu *Z80) GetFlag(flag uint8) bool {
	return cpu.f&(1<<flag) != 0
}

// SetFlag sets a specific flag (the flag is a FLAG_* index).
func (cpu *Z80) SetFlag(flag uint8) {
	cpu.f |= 1 << flag
	cpu.fModified = true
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
	}
}

// Emulate executes exactly one micro-op — one T-state, one clock impulse.
// It does NOT execute an instruction: the instruction's meaning is distributed
// across the chain of micro-ops linked by cpu.next (see the Z80 type doc for
// the three invariants). The decoder micro-op (InstOpINI) samples interrupts
// once per instruction boundary.
//
// Emulate satisfies the references.IHardware interface (Emulate() with no return
// value). Callers that need to know whether an interrupt was taken should use
// EmulateIRQ() instead.
//
//go:nosplit
func (cpu *Z80) Emulate() {
	cpu.next(cpu)
	// If an interrupt service chain was installed, record the event for callers
	// that poll it (EmulateIRQ / irqTaken). The chain is identified by a name
	// assigned by the service routines because func values cannot be compared.
	if cpu.nextName == "irq" {
		cpu.irqTaken = true
	}
}

// EmulateIRQ executes one micro-op and reports whether it installed an interrupt
// service chain (instOpNMI/instOpIRQ0/1/2) — in other words, whether an
// interrupt was taken. Callers should stop feeding the core after such an event
// and let the platform layer react (for the ZX Spectrum this is how the ULA
// observes the interrupt M1 cycle).
//
//go:nosplit
func (cpu *Z80) EmulateIRQ() bool {
	cpu.irqTaken = false
	cpu.Emulate()
	return cpu.irqTaken
}

// NMI forces a Non-Maskable Interrupt. Like the mos6510 model, NMI preempts the
// current micro-op chain immediately: cpu.next is replaced with the NMI service
// sequence, which runs to completion on the next Emulate() call.
//
//go:nosplit
func (cpu *Z80) NMI() {
	// Install the NMI acknowledge micro-op chain and run it immediately.
	cpu.next = cpu.cu.InstOpNMI
	cpu.next(cpu)
}

// IRQ forces a maskable interrupt request. If interrupts are globally enabled
// (iff1) the IRQ service sequence takes over immediately; otherwise the request
// is latched and serviced at the next instruction boundary.
//
//go:nosplit
func (cpu *Z80) IRQ() {
	cpu.irqPending = true
}
