package z80

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	REG_B   = 0
	REG_C   = 1
	REG_D   = 2
	REG_E   = 3
	REG_H   = 4
	REG_L   = 5
	REG_A   = 6
	REG_BC  = 7
	REG_DE  = 8
	REG_HL  = 9
	REG_I   = 10
	REG_R   = 11
	REG_BCP = 12 // Alternate register pairs for EXX.
	REG_DEP = 13
	REG_HLP = 14
)

// opReg encoding for INC/DEC/ADD/ADC/SBC/CMP/LOGICAL operations.
// These differ from REG_* constants above.
const (
	OPREG_B  = 0
	OPREG_C  = 1
	OPREG_D  = 2
	OPREG_E  = 3
	OPREG_H  = 4
	OPREG_L  = 5
	OPREG_HL = 6 // (HL) with index prefix support
	OPREG_A  = 7
)

// ---------------------------------------------------------------------------
// ---------------------------------------------------------------------------
// Flag bit indexes (F: 7=S 6=Z 5=Y 4=H 3=X 2=PV 1=N 0=C)
// ---------------------------------------------------------------------------

const (
	FLAG_C = iota // Carry             (bit 0)
	FLAG_N        // Add/Subtract      (bit 1)
	FLAG_P        // Parity/Overflow   (bit 2)
	FLAG_X        // Bit 3 copy        (bit 3)
	FLAG_H        // Half carry        (bit 4)
	FLAG_Y        // Bit 5 copy        (bit 5)
	FLAG_Z        // Zero              (bit 6)
	FLAG_S        // Sign              (bit 7)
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

// This file implements the interrupt subsystem for the cycle-accurate core,
// modelled on the mos6510_rev1 interrupt design:
//
//   - NMI/IRQ request lines are latched by TriggerNMI/TriggerIRQ/ClearIRQ.
//   - Interrupts are recognized at the instruction boundary, inside instOpINI,
//     via Compute(). NMI has top priority and preempts unconditionally; IRQ is
//     taken only when iff1 is set.
//   - NMI()/IRQ() provide the immediate-preempt entry points used by the
//     mos6510-style model: NMI() swaps cpu.next to the NMI service chain and
//     runs it.
//   - EI is deferred: interrupts become enabled only after the instruction
//     following EI completes (the eiDelay flop is applied in Compute()).
//
// The Acknowledge sequences (IM0/IM1/IM2) are implemented as micro-op chains so
// that each bus cycle is individually observable to the bus.

type nextKind int

const (
	nextKindNone nextKind = iota
	nextKindIrq
)

type Z80 struct {
	*component.BaseComponent
	reflect     *Z80Reflect
	label       string
	next        func(cpu *Z80) // micro-op chain: each micro-op sets cpu.next to the next
	nextKind    nextKind       // debug name of the current micro-op (irq service chains)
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
	effAddr     uint16 // (IX+d)/(IY+d) effective address computed by OpByte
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

	// blockSrc caches the source operand byte of a block transfer/compare
	// between the memory-read micro step and the arithmetic micro step.
	blockSrc uint8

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
		nextKind:      nextKindNone,
	}
	cpu.BaseComponent.Register(factory, parent, Identifier(), instance, cpu, references.IdIZ80(cpu, label, instance))
	cpu.reflect = NewZ80Reflect(cpu)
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
	// Reset next micro-op pointer to the dispatcher.
	cpu.next = cpu.cu.GetInstOpINI()
	cpu.bus.Reset()
}

// TriggerNMI raises the non-maskable interrupt request line. NMI is
// edge-triggered and latched; it is serviced at the next instruction boundary
// regardless of iff1/iff2.
func (cpu *Z80) TriggerNMI() {
	cpu.nmiPending = true
}

// TriggerIRQ raises the maskable interrupt request line. IRQ is level
// triggered and latched; it is serviced at the next instruction boundary only
// when iff1 is set.
func (cpu *Z80) TriggerIRQ() {
	cpu.irqPending = true
}

// ClearIRQ deasserts the IRQ line, cancelling any pending request.
func (cpu *Z80) ClearIRQ() {
	cpu.irqPending = false
}

// Compute evaluates pending interrupt requests at the instruction boundary. It
// returns true if an interrupt was taken, in which case instOpINI must not
// decode another opcode (the service micro-op chain is already installed in
// cpu.next).
//
// NMI has strict top priority. IRQ is taken only when interrupts are globally
// enabled (iff1) and not deferred: after EI, iff1/iff2 are set immediately but
// eiDelay blocks IRQ acceptance for the instruction following EI.
func (cpu *Z80) Compute() bool {
	// NMI: edge-triggered, highest priority, preempts unconditionally.
	if cpu.nmiPending {
		cpu.eiDelay = false
		cpu.ServiceNMI()
		return true
	}

	// IRQ: level-triggered, only when globally enabled. The deferred-EI flop
	// blocks acceptance for one instruction after EI; it is cleared here so
	// the instruction after the EI-adjacent one can see interrupts.
	if cpu.eiDelay {
		cpu.eiDelay = false
	} else if cpu.irqPending && cpu.iff1 {
		cpu.ServiceIRQ()
		return true
	}

	return false
}

// NOTE (invariant 4): clearing eiDelay is a clock-semantic operation that
// must happen exactly once per instruction, at the interrupt-sampling point
// (this function, called from the INI micro-op only). It is deliberately
// NOT done inside InstOpEI — a micro-op must not mutate the timing contract
// as a side effect of its instruction's semantics.

// PushStack writes a 16-bit value to the stack, decrementing SP twice and
// performing one bus write cycle per byte. This is the low-level primitive used
// by CALL/RST/PUSH and the interrupt Acknowledge sequences.
func (cpu *Z80) PushStack(v uint16) {
	cpu.sp--
	cpu.bus.Write(cpu.sp, uint8(v>>8))
	cpu.sp--
	cpu.bus.Write(cpu.sp, uint8(v&0xff))
}

// PopStack reads a 16-bit value from the stack, incrementing SP twice and
// performing one bus read cycle per byte.
func (cpu *Z80) PopStack() uint16 {
	lo := cpu.bus.Read(cpu.sp)
	cpu.sp++
	hi := cpu.bus.Read(cpu.sp)
	cpu.sp++
	return uint16(hi)<<8 | uint16(lo)
}

// ServiceNMI services a pending NMI by installing the NMI micro-op chain. The
// Z80 pushes the current PC, jumps to the fixed vector 0x0066, and blocks
// further interrupts during the ack by copying iff1 into iff2 and clearing iff1.
func (cpu *Z80) ServiceNMI() {
	cpu.nmiPending = false
	cpu.halted = false

	cpu.iff2 = cpu.iff1
	cpu.iff1 = false
	cpu.eiDelay = false

	// Install the NMI Acknowledge chain: push PC, then jump to 0x0066.
	cpu.next = cpu.cu.GetInstOpNMI()
	cpu.nextKind = nextKindIrq
}

// ServiceIRQ services a pending IRQ according to the active interrupt mode by
// installing the appropriate micro-op chain.
func (cpu *Z80) ServiceIRQ() {
	cpu.irqPending = false
	cpu.halted = false

	cpu.iff2 = cpu.iff1
	cpu.iff1 = false
	cpu.eiDelay = false

	switch cpu.im {
	case 0:
		cpu.next = cpu.cu.GetInstOpIRQ0()
	case 1:
		cpu.next = cpu.cu.GetInstOpIRQ1()
	default:
		cpu.next = cpu.cu.GetInstOpIRQ2()
	}
	cpu.nextKind = nextKindIrq
}

// Acknowledge performs a single interrupt-Acknowledge read, returning the byte
// presented by the peripheral. If the bus provides an InterruptAcknowledge hook
// it is used so the peripheral can distinguish a real IORQ/M1 Acknowledge from
// an ordinary memory read; otherwise it falls back to a plain read from the
// current PC.
func (cpu *Z80) Acknowledge() uint8 {
	if cpu.bus.InterruptAcknowledge != nil {
		return cpu.bus.InterruptAcknowledge(cpu.pc)
	}
	return cpu.bus.Read(cpu.pc)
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

// GetOpReg returns the current opcode register value.
func (cpu *Z80) GetOpReg() uint8 {
	return cpu.opReg
}

// SetOpReg sets the operation register value.
func (cpu *Z80) SetOpReg(opReg uint8) {
	cpu.opReg = opReg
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

// ReadOperand reads a byte from the operand specified by reg encoding:
// OPREG_B..OPREG_L = registers; OPREG_HL = (HL)/(IX+d)/(IY+d); OPREG_A = A.
func (cpu *Z80) ReadOperand() (uint8, uint8) {
	reg := cpu.opReg
	if reg == OPREG_HL {
		return reg, cpu.ReadEffHL()
	} else if reg == OPREG_A {
		return reg, cpu.GetA()
	}
	return reg, cpu.GetByteReg(reg)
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
// the three invariants). The decoder micro-op (OpINI) samples interrupts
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
	if cpu.nextKind == nextKindIrq {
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
	// Install the NMI Acknowledge micro-op chain and run it immediately.
	cpu.next = cpu.cu.GetInstOpNMI()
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

// ---------------------------------------------------------------------------
// Bus primitives
// ---------------------------------------------------------------------------

// FetchByte reads a byte from PC, advancing PC. R is NOT incremented here;
// only M1 cycles (opcode fetches) increment R.
func (cpu *Z80) FetchByte() uint8 {
	v := cpu.bus.Read(cpu.pc)
	cpu.pc++
	return v
}

// incR increments the low 7 bits of R while preserving bit 7 (only LD R,A writes bit 7).
//
//go:nosplit
func (cpu *Z80) incR() {
	cpu.r = (cpu.r & 0x80) | ((cpu.r + 1) & 0x7f)
}

// FetchByteR reads a byte from PC, advancing PC, and increments the low 7 bits of R.
// Used for M1 cycles (opcode fetches).
func (cpu *Z80) FetchByteR() uint8 {
	v := cpu.bus.Read(cpu.pc)
	cpu.pc++
	cpu.incR()
	return v
}

// FetchByteNoR reads a byte from PC without incrementing R.
// Alias for FetchByte (which also doesn't increment R).
func (cpu *Z80) FetchByteNoR() uint8 {
	return cpu.FetchByte()
}

// fetchWord reads a 16-bit immediate (low byte first) from PC.
func (cpu *Z80) fetchWord() uint16 {
	lo := uint16(cpu.FetchByte())
	hi := uint16(cpu.FetchByte())
	return hi<<8 | lo
}

// FetchByteHL reads the byte addressed by HL without changing PC or R.
func (cpu *Z80) FetchByteHL() uint8 {
	return cpu.bus.Read(cpu.hl)
}

// FetchWordHL reads a 16-bit word at HL (low byte first).
func (cpu *Z80) FetchWordHL() uint16 {
	lo := uint16(cpu.bus.Read(cpu.hl))
	hi := uint16(cpu.bus.Read(cpu.hl + 1))
	return hi<<8 | lo
}

// StoreByteHL writes v to the address in HL.
func (cpu *Z80) StoreByteHL(v uint8) {
	cpu.bus.Write(cpu.hl, v)
}

// StoreWordHL writes a 16-bit value (low byte first) to the address in HL.
func (cpu *Z80) StoreWordHL(v uint16) {
	cpu.bus.Write(cpu.hl, uint8(v))
	cpu.bus.Write(cpu.hl+1, uint8(v>>8))
}

// ---------------------------------------------------------------------------
// Parity lookup: even number of set bits.
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Flag computation helpers
//
// All helpers operate on 8-bit values and update cpu.f through SetFlagValue.
// The sub-flag helpers below are written to match the Z80 flag truth table
// exactly.
// ---------------------------------------------------------------------------

// setX/Y copies bits 3 and 5 of v into the X and Y flag positions.
func (cpu *Z80) SetXY(v uint8) {
	cpu.SetFlagValue(FLAG_X, v&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, v&0x20 != 0)
}

// LogicFlags sets flags after a logical operation (AND, OR, XOR, IN). C and N
// are cleared; H is cleared (kept for logic). Z, S, P (parity), X and Y are
// computed from the result.
func (cpu *Z80) LogicFlags(v uint8) {
	cpu.SetFlagValue(FLAG_C, false)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_Z, v == 0)
	cpu.SetFlagValue(FLAG_S, v&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[v])
	cpu.SetXY(v)
}

// AddFlags sets flags for ADD/ADC (add=true) or SUB/SBC (add=false) of op1 with
// op2 and input carry c. It does NOT modify any register; callers apply the
// result separately.
func (cpu *Z80) AddFlags(op1, op2, c uint8, add bool) {
	var result uint8
	var carry, half bool

	if add {
		sum := uint16(op1) + uint16(op2) + uint16(c)
		result = uint8(sum)
		carry = sum > 0xFF
		half = (op1&0x0F)+(op2&0x0F)+c > 0x0F
		// Overflow: operands share a sign but the result differs.
		ovf := ^(op1^op2)&(op1^result)&0x80 != 0
		cpu.SetFlagValue(FLAG_P, ovf)
	} else {
		diff := int(op1) - int(op2) - int(c)
		result = uint8(diff)
		carry = diff < 0 // borrow
		half = (op1 & 0x0F) < (op2&0x0F)+c
		ovf := (op1^op2)&(op1^result)&0x80 != 0
		cpu.SetFlagValue(FLAG_P, ovf)
	}

	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, !add)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetXY(result)
}

// SubFlags computes the CP (compare) flags: A - op2, leaving A unchanged.
func (cpu *Z80) SubFlags(a, op2 uint8) {
	diff := int(a) - int(op2)
	result := uint8(diff)
	carry := diff < 0
	half := (a & 0x0F) < (op2 & 0x0F)
	ovf := (a^op2)&(a^result)&0x80 != 0
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, ovf)
	// X/Y come from the operand in CP, not the subtraction result.
	cpu.SetXY(op2)
}

// IncFlags computes flags for INC (8-bit). C is left unchanged; H and
// the overflow flag follow the Z80 INC rules. Returns the new value.
func (cpu *Z80) IncFlags(v uint8) uint8 {
	result := v + 1
	half := (v & 0x0F) == 0x0F
	ovf := v == 0x7F
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, ovf)
	cpu.SetXY(result)
	// C is preserved.
	return result
}

// DecFlags computes flags for DEC (8-bit). C is left unchanged; H and
// the overflow flag follow the Z80 DEC rules. Returns the new value.
func (cpu *Z80) DecFlags(v uint8) uint8 {
	result := v - 1
	half := (v & 0x0F) == 0x00
	ovf := v == 0x80
	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, ovf)
	cpu.SetXY(result)
	// C is preserved.
	return result
}

// ---------------------------------------------------------------------------
// Condition evaluation (JP/JR/CALL/RET condition codes 0..7)
// ---------------------------------------------------------------------------

func (cpu *Z80) CondTrue(cond uint8) bool {
	switch cond {
	case 0:
		return !cpu.GetFlag(FLAG_Z) // NZ
	case 1:
		return cpu.GetFlag(FLAG_Z) // Z
	case 2:
		return !cpu.GetFlag(FLAG_C) // NC
	case 3:
		return cpu.GetFlag(FLAG_C) // C
	case 4:
		return !cpu.GetFlag(FLAG_P) // PO
	case 5:
		return cpu.GetFlag(FLAG_P) // PE
	case 6:
		return !cpu.GetFlag(FLAG_S) // P
	default:
		return cpu.GetFlag(FLAG_S) // M
	}
}

// ---------------------------------------------------------------------------
// ALU dispatch: op 0x80..0xBF (op = (code>>3)&7) operates on A and v.
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Decoder — the instruction boundary
// ---------------------------------------------------------------------------

// instOpINI is the instruction-boundary decoder. It applies the deferred EI
// enable, samples interrupts, parks a halted CPU, then fetches and dispatches
// the next opcode.

// IndexReg returns the index register selected by the last DD/FD prefix:
// cpu.ix for DD, cpu.iy for FD, 0 when no index prefix is active.
// EffHL returns the effective HL register: IX when DD prefix is active,
// IY when FD prefix is active, HL otherwise. Used for H/L register access
// in instructions that don't involve (HL) memory.
func (cpu *Z80) EffHL() uint16 {
	switch cpu.indexPrefix {
	case 0xDD:
		return cpu.ix
	case 0xFD:
		return cpu.iy
	default:
		return cpu.hl
	}
}

// SetEffHL sets the effective HL register (IX, IY, or HL depending on prefix).
func (cpu *Z80) SetEffHL(v uint16) {
	switch cpu.indexPrefix {
	case 0xDD:
		cpu.ix = v
	case 0xFD:
		cpu.iy = v
	default:
		cpu.hl = v
	}
}

// IncIndex increments the index register (IX or IY) selected by the last prefix.
func (cpu *Z80) IncIndex() {
	switch cpu.indexPrefix {
	case 0xDD:
		cpu.ix++
	case 0xFD:
		cpu.iy++
	}
}

// DecIndex decrements the index register (IX or IY) selected by the last prefix.
func (cpu *Z80) DecIndex() {
	switch cpu.indexPrefix {
	case 0xDD:
		cpu.ix--
	case 0xFD:
		cpu.iy--
	}
}

// IndexReg returns the active index register selected by the DD or FD prefix, or 0 when no index prefix is active.
func (cpu *Z80) IndexReg() uint16 {
	switch cpu.indexPrefix {
	case 0xDD:
		return cpu.ix
	case 0xFD:
		return cpu.iy
	default:
		return 0
	}
}

// OpByte fetches the next operand byte without any index-prefix interpretation.
// The DD/FD displacement is consumed separately by DispByte, which only the
// opcodes that reference (HL)/(IX+d) call.
func (cpu *Z80) OpByte() uint8 {
	return cpu.FetchByte()
}

// DispByte fetches a displacement byte and, when an index prefix is active,
// computes the (IX+d)/(IY+d) effective address into cpu.effAddr. With no prefix
// the byte is consumed as an ordinary operand and no effective address is formed.
func (cpu *Z80) DispByte() uint8 {
	b := cpu.FetchByte()
	if cpu.indexPrefix != 0 {
		cpu.effAddr = cpu.IndexReg() + uint16(int8(b))
		// MEMPTR rule: every computed (IX+d)/(IY+d) effective address feeds WZ.
		cpu.wz = cpu.effAddr
	}
	return b
}

// ReadEffHL reads the effective (HL) operand. With an index prefix active the
// address was computed by OpByte into cpu.effAddr.
func (cpu *Z80) ReadEffHL() uint8 {
	if cpu.indexPrefix != 0 {
		return cpu.bus.Read(cpu.effAddr)
	}
	return cpu.bus.Read(cpu.hl)
}

// WriteEffHL writes the effective (HL) operand. With an index prefix active the
// address was computed by OpByte into cpu.effAddr.
func (cpu *Z80) WriteEffHL(v uint8) {
	if cpu.indexPrefix != 0 {
		cpu.bus.Write(cpu.effAddr, v)
		return
	}
	cpu.bus.Write(cpu.hl, v)
}

// Operand bytes are fetched through a helper that, when a DD/FD index prefix is
// active, consumes the first byte via DispByte so the (IX+d)/(IY+d) effective
// address is formed into cpu.effAddr for opcodes that reference (HL). Opcodes
// that do not reference (HL) ignore the prefix entirely.

// AddHL adds a 16-bit value to HL and updates flags.
func (cpu *Z80) AddHL(v uint16) {
	// With an index prefix, ADD IX/IX,IY etc. operate on the index register.
	dst := &cpu.hl
	if cpu.indexPrefix != 0 {
		dst = &cpu.ix
		if cpu.indexPrefix == 0xFD {
			dst = &cpu.iy
		}
	}
	base := *dst
	// MEMPTR rule: WZ = base + 1 (16-bit sum of HL/IX/IY before the add).
	cpu.wz = base + 1
	result := uint32(base) + uint32(v)
	carry := result > 0xFFFF
	half := (base&0x0FFF)+(v&0x0FFF) > 0x0FFF

	*dst = uint16(result)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_H, half)
	// ADD HL,rr clears the N flag. The undocumented X (bit 3) and Y (bit 5)
	// flags are loaded from bits 3 and 5 of the high byte of the RESULT.
	// S, Z and P/V are unaffected.
	cpu.ResetFlag(FLAG_N)
	cpu.SetXY(uint8(result >> 8))
}

// FetchWordAt reads a 16-bit word from an absolute address (low byte first).
func (cpu *Z80) FetchWordAt(addr uint16) uint16 {
	lo := cpu.bus.Read(addr)
	hi := cpu.bus.Read(addr + 1)
	return uint16(hi)<<8 | uint16(lo)
}

// ExecLDRR executes LD r,r' instructions (0x40-0x7F, excluding 0x76 HALT).
func (cpu *Z80) ExecLDRR(op uint8, opByte func() uint8) {
	// LD r,r' / LD r,(HL) encoding: bits[5:3] = destination register,
	// bits[2:0] = source register. Register code 6 = (HL)/(IX+d), 7 = A.
	dstReg := (op >> 3) & 0x07
	srcReg := op & 0x07

	// Get source value
	var src uint8
	switch srcReg {
	case 0:
		src = uint8(cpu.bc >> 8)
	case 1:
		src = uint8(cpu.bc)
	case 2:
		src = uint8(cpu.de >> 8)
	case 3:
		src = uint8(cpu.de)
	case 4:
		src = uint8(cpu.hl >> 8)
	case 5:
		src = uint8(cpu.hl)
	case 6:
		src = cpu.ReadEffHL() // LD r,(HL) or LD r,(IX+d)
	case 7:
		src = cpu.a
	}

	// Set destination value
	switch dstReg {
	case 0:
		cpu.bc = uint16(src)<<8 | cpu.bc&0xff
	case 1:
		cpu.bc = cpu.bc&0xff00 | uint16(src)
	case 2:
		cpu.de = uint16(src)<<8 | cpu.de&0xff
	case 3:
		cpu.de = cpu.de&0xff00 | uint16(src)
	case 4:
		cpu.hl = uint16(src)<<8 | cpu.hl&0xff
	case 5:
		cpu.hl = cpu.hl&0xff00 | uint16(src)
	case 6:
		cpu.WriteEffHL(src)
	case 7:
		cpu.a = src
	}

}

// ExecRLCA rotates A left circular, copying bit 7 to carry.
func (cpu *Z80) ExecRLCA() {
	carry := cpu.a&0x80 != 0
	cpu.a = (cpu.a << 1) | (cpu.a >> 7)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetXY(cpu.a)
}

// ExecRRCA rotates A right circular, copying bit 0 to carry.
func (cpu *Z80) ExecRRCA() {
	carry := cpu.a&0x01 != 0
	cpu.a = (cpu.a >> 1) | (cpu.a << 7)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetXY(cpu.a)
}

// ExecRLA rotates A left through carry.
func (cpu *Z80) ExecRLA() {
	oldCarry := cpu.GetFlag(FLAG_C)
	newCarry := cpu.a&0x80 != 0
	cpu.a = cpu.a << 1
	if oldCarry {
		cpu.a |= 1
	}
	cpu.SetFlagValue(FLAG_C, newCarry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetXY(cpu.a)
}

// ExecRRA rotates A right through carry.
func (cpu *Z80) ExecRRA() {
	oldCarry := cpu.GetFlag(FLAG_C)
	newCarry := cpu.a&0x01 != 0
	cpu.a = cpu.a >> 1
	if oldCarry {
		cpu.a |= 0x80
	}
	cpu.SetFlagValue(FLAG_C, newCarry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetXY(cpu.a)
}

// ExecDAA performs decimal adjust accumulator.
func (cpu *Z80) ExecDAA() {
	a := cpu.a
	carry := cpu.GetFlag(FLAG_C)
	half := cpu.GetFlag(FLAG_H)
	nFlag := cpu.GetFlag(FLAG_N)

	// Adjust lower nibble
	if half || (!nFlag && (a&0x0F) > 0x09) {
		a += 6
	}

	// Adjust upper nibble
	newCarry := carry
	if !nFlag && a > 0x9F {
		a += 0x60
		newCarry = true
	}

	cpu.a = a
	cpu.SetFlagValue(FLAG_C, newCarry)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
	cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[cpu.a])
	cpu.SetXY(cpu.a)
}

// ExecJRCond executes conditional relative jump and reports whether it was taken.
func (cpu *Z80) ExecJRCond(cond uint8, operand uint16) bool {
	if cpu.CondTrue(cond) {
		cpu.pc = uint16(int16(int16(cpu.pc) + int16(int8(operand))))
		return true
	}
	return false
}

// ExecDJNZ decrements B and jumps if B != 0, reporting whether it was taken.
// DJNZ does NOT affect flags (unlike DEC B).
func (cpu *Z80) ExecDJNZ(operand uint16) bool {
	b := uint8(cpu.bc >> 8)
	b--
	cpu.bc = uint16(b)<<8 | cpu.bc&0xff

	if b != 0 {
		cpu.pc = uint16(int16(cpu.pc) + int16(int8(operand)))
		return true
	}
	return false
}

// ExecInchHL increments or decrements the byte at the effective (HL)/(IX+d)
// address and updates flags. Under an index prefix the displacement has already
// been consumed and the effective address formed in cpu.effAddr by execMain.
func (cpu *Z80) ExecInchHL(isInc bool) {
	val := cpu.ReadEffHL()
	var newVal uint8
	if isInc {
		newVal = cpu.IncFlags(val)
	} else {
		newVal = cpu.DecFlags(val)
	}
	cpu.WriteEffHL(newVal)
}

// ExecRet executes unconditional RET.
func (cpu *Z80) ExecRet() {
	cpu.pc = cpu.PopStack()
}

// ExecRetCond executes conditional RET. Returns true if the return was taken.
func (cpu *Z80) ExecRetCond(cond uint8) bool {
	if cpu.CondTrue(cond) {
		cpu.pc = cpu.PopStack()
		return true
	}
	return false
}

// ExecCall executes a CALL instruction.
func (cpu *Z80) ExecCall(target uint16) {
	cpu.PushStack(cpu.pc)
	cpu.pc = target
}

// ExecRST executes a RST instruction. The Z80 RST is a 5-cycle instruction:
// 1. Fetch opcode (PC++)
// 2-5. Push PC and jump to vector.
// Total: 11 T-states.
func (cpu *Z80) ExecRST(op uint8) {
	vector := uint16(op & 0x38) // RST vectors are 0x00, 0x08, 0x10, 0x18, 0x20, 0x28, 0x30, 0x38
	cpu.PushStack(cpu.pc)
	cpu.pc = vector
}

// ExecExSPHL exchanges HL (or IX/IY under an index prefix) with the 16-bit
// value at (SP): read (SP) low, read (SP+1) high, then write the high byte to
// (SP+1) and the low byte to (SP). The Z80 writes the high byte first.
func (cpu *Z80) ExecExSPHL() {
	dst := &cpu.hl
	if cpu.indexPrefix != 0 {
		dst = &cpu.ix
		if cpu.indexPrefix == 0xFD {
			dst = &cpu.iy
		}
	}
	base := *dst
	lo := cpu.bus.Read(cpu.sp)
	hi := cpu.bus.Read(cpu.sp + 1)
	cpu.bus.Write(cpu.sp+1, uint8(base>>8))
	cpu.bus.Write(cpu.sp, uint8(base))
	*dst = uint16(hi)<<8 | uint16(lo)
	// MEMPTR rule: WZ = the value loaded into the register.
	cpu.wz = *dst
}

// PushWord pushes a 16-bit value onto the stack.
func (cpu *Z80) PushWord(v uint16) {
	cpu.PushStack(v)
}

// PopWord pops a 16-bit value from the stack.
func (cpu *Z80) PopWord() uint16 {
	return cpu.PopStack()
}

// RotFlags applies the standard rotate/shift flag set: C from carry, N=0, H=0,
// Z/S/P/V from the result.
func (cpu *Z80) RotFlags(val uint8, carry bool) {
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_Z, val == 0)
	cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[val])
	cpu.SetXY(val)
}

// StoreCBReg writes the result of a RES/SET operation back to the target
// register or memory location.
func (cpu *Z80) StoreCBReg(reg uint8, val uint8) {
	switch reg {
	case 0:
		cpu.bc = uint16(val)<<8 | cpu.bc&0xff
	case 1:
		cpu.bc = cpu.bc&0xff00 | uint16(val)
	case 2:
		cpu.de = uint16(val)<<8 | cpu.de&0xff
	case 3:
		cpu.de = cpu.de&0xff00 | uint16(val)
	case 4:
		cpu.hl = uint16(val)<<8 | cpu.hl&0xff
	case 5:
		cpu.hl = cpu.hl&0xff00 | uint16(val)
	case 6:
		cpu.WriteEffHL(val) // (HL) or (IX+d)/(IY+d)
	default: // 7 = A
		cpu.a = val
	}
}

// execED executes ED-prefixed opcodes. The index prefix state is consulted by
// ReadEffHL/WriteEffHL for the (IX+d)/(IY+d) forms of RRD/RLD.

// ExecNEG performs NEG: A = 0 - A with flags.
func (cpu *Z80) ExecNEG() {
	oldA := cpu.a
	cpu.a = uint8(0 - oldA)

	// Flags from subtraction 0 - A:
	// C = 1 if A != 0, H = 1 if lower nibble of A != 0
	// N = 1, Z = A==0, S = result bit 7, P/V = overflow (0 - A == -128)
	cpu.SetFlagValue(FLAG_C, oldA != 0)
	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, oldA&0x0F != 0)
	cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
	cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
	// Overflow only when 0 - 0x80 = 0x80 (result unchanged, overflow)
	cpu.SetFlagValue(FLAG_P, oldA == 0x80)
	cpu.SetXY(cpu.a)
}

// ExecRETN implements RETN: pop PC, restore IFF1 from IFF2. R is advanced once
// per instruction by the caller (instOpINI), so it is not touched here.
func (cpu *Z80) ExecRETN() {
	cpu.pc = cpu.PopStack()
	cpu.iff1 = cpu.iff2
}

// ExecRETI implements RETI: pop PC and restore interrupt enable from IFF2.
// R is advanced once per instruction by the caller (instOpINI).
func (cpu *Z80) ExecRETI() {
	cpu.pc = cpu.PopStack()
	cpu.iff1 = cpu.iff2
}

// ExecLDARI implements LD A,I: A = I, flags from I with P/V = IFF2.
func (cpu *Z80) ExecLDARI() {
	cpu.a = cpu.i
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
	cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, cpu.iff2)
	cpu.SetXY(cpu.a)
}

// ExecLDARA implements LD A,R: A = R, flags from R with P/V = IFF2.
func (cpu *Z80) ExecLDARA() {
	cpu.a = cpu.r
	cpu.ResetFlag(FLAG_N)
	cpu.ResetFlag(FLAG_H)
	cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
	cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, cpu.iff2)
	cpu.SetXY(cpu.a)
}

// ExecRRD rotates right through (HL) or (IX+d)/(IY+d):
// (HL)(7:4) ← A(3:0), (HL)(3:0) ← (HL)(7:4), A(3:0) ← (HL)(3:0)
func (cpu *Z80) ExecRRD() {
	v := cpu.ReadEffHL()
	// RRD: A(3:0) <- (HL)(3:0); (HL)(7:4) <- A(3:0); (HL)(3:0) <- (HL)(7:4)
	cpu.wz = cpu.hl + 1
	cpu.WriteEffHL((cpu.a&0x0F)<<4 | v>>4)
	cpu.a = cpu.a&0xF0 | v&0x0F
	cpu.RotateFlags(cpu.a)
}

// ExecRLD rotates left through (HL) or (IX+d)/(IY+d):
// A(3:0) <- (HL)(7:4); (HL)(7:4) <- (HL)(3:0); (HL)(3:0) <- A(3:0)
func (cpu *Z80) ExecRLD() {
	v := cpu.ReadEffHL()
	cpu.wz = cpu.hl + 1
	cpu.WriteEffHL(v&0x0F<<4 | cpu.a&0x0F)
	cpu.a = cpu.a&0xF0 | v>>4
	cpu.RotateFlags(cpu.a)
}

// RotateFlags sets S/Z/PV from v and clears N, preserving C (RRD/RLD leave the
// carry untouched and force H to 0).
func (cpu *Z80) RotateFlags(v uint8) {
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_Z, v == 0)
	cpu.SetFlagValue(FLAG_S, v&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[v])
	cpu.SetXY(v)
}

// ExecBlockTransferInc executes one Z80 LDI step, copying (HL) to (DE) and incrementing HL and DE.
// It decrements BC and updates N, H, P/V, X, and Y flags.
func (cpu *Z80) ExecBlockTransferInc() {
	v := cpu.ReadEffHL()
	cpu.bus.Write(cpu.de, v)
	cpu.hl++
	cpu.de++
	cpu.bc--

	n := cpu.a + v
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_P, cpu.bc != 0)
	cpu.SetFlagValue(FLAG_X, n&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, n&0x02 != 0)
}

// ExecBlockTransferDec executes LDD: transfer (HL)->(DE), HL--, DE--, BC--.
func (cpu *Z80) ExecBlockTransferDec() {
	v := cpu.ReadEffHL()
	cpu.bus.Write(cpu.de, v)
	cpu.hl--
	cpu.de--
	cpu.bc--

	n := cpu.a + v
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_P, cpu.bc != 0)
	cpu.SetFlagValue(FLAG_X, n&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, n&0x02 != 0)
}

// ExecBlockTransferIncRepeat executes LDIR step: same as Inc, returns true if BC!=0 (repeat).
func (cpu *Z80) ExecBlockTransferIncRepeat() bool {
	cpu.ExecBlockTransferInc()
	if cpu.bc != 0 {
		cpu.pc -= 2
		cpu.wz = cpu.pc + 1
		cpu.SetXY(uint8(cpu.pc >> 8))
		return true
	}
	return false
}

// ExecBlockTransferDecRepeat executes LDDR step: same as Dec, returns true if BC!=0 (repeat).
func (cpu *Z80) ExecBlockTransferDecRepeat() bool {
	cpu.ExecBlockTransferDec()
	if cpu.bc != 0 {
		cpu.pc -= 2
		cpu.wz = cpu.pc + 1
		cpu.SetXY(uint8(cpu.pc >> 8))
		return true
	}
	return false
}

// ExecBlockCompareInc executes CPI: compare A with (HL), HL++, BC--.
func (cpu *Z80) ExecBlockCompareInc() {
	v := cpu.ReadEffHL()
	cpu.hl++
	cpu.bc--

	a := cpu.a
	diff := a - v
	half := (a & 0x0F) < (v & 0x0F)

	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_P, cpu.bc != 0)
	cpu.SetFlagValue(FLAG_Z, diff == 0)
	cpu.SetFlagValue(FLAG_S, diff&0x80 != 0)
	n := diff
	if half {
		n--
	}
	cpu.SetFlagValue(FLAG_Y, n&0x02 != 0)
	cpu.SetFlagValue(FLAG_X, n&0x08 != 0)
	cpu.wz++
}

// ExecBlockCompareDec executes CPD: compare A with (HL), HL--, BC--.
func (cpu *Z80) ExecBlockCompareDec() {
	v := cpu.ReadEffHL()
	cpu.hl--
	cpu.bc--

	a := cpu.a
	diff := a - v
	half := (a & 0x0F) < (v & 0x0F)

	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_P, cpu.bc != 0)
	cpu.SetFlagValue(FLAG_Z, diff == 0)
	cpu.SetFlagValue(FLAG_S, diff&0x80 != 0)
	n := diff
	if half {
		n--
	}
	cpu.SetFlagValue(FLAG_Y, n&0x02 != 0)
	cpu.SetFlagValue(FLAG_X, n&0x08 != 0)
	cpu.wz--
}

// ExecBlockCompareIncRepeat executes CPIR step, returns true if should repeat.
func (cpu *Z80) ExecBlockCompareIncRepeat() bool {
	v := cpu.ReadEffHL()
	cpu.hl++
	cpu.bc--

	a := cpu.a
	diff := a - v
	half := (a & 0x0F) < (v & 0x0F)

	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_P, cpu.bc != 0)
	cpu.SetFlagValue(FLAG_Z, diff == 0)
	cpu.SetFlagValue(FLAG_S, diff&0x80 != 0)
	n := diff
	if half {
		n--
	}
	cpu.SetFlagValue(FLAG_Y, n&0x02 != 0)
	cpu.SetFlagValue(FLAG_X, n&0x08 != 0)

	if diff != 0 && cpu.bc != 0 {
		cpu.pc -= 2
		cpu.wz = cpu.pc + 1
		cpu.SetXY(uint8(cpu.pc >> 8))
		return true
	}
	cpu.wz++
	return false
}

// ExecBlockCompareDecRepeat executes CPDR step, returns true if should repeat.
func (cpu *Z80) ExecBlockCompareDecRepeat() bool {
	v := cpu.ReadEffHL()
	cpu.hl--
	cpu.bc--

	a := cpu.a
	diff := a - v
	half := (a & 0x0F) < (v & 0x0F)

	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_P, cpu.bc != 0)
	cpu.SetFlagValue(FLAG_Z, diff == 0)
	cpu.SetFlagValue(FLAG_S, diff&0x80 != 0)
	n := diff
	if half {
		n--
	}
	cpu.SetFlagValue(FLAG_Y, n&0x02 != 0)
	cpu.SetFlagValue(FLAG_X, n&0x08 != 0)

	if diff != 0 && cpu.bc != 0 {
		cpu.pc -= 2
		cpu.wz = cpu.pc + 1
		cpu.SetXY(uint8(cpu.pc >> 8))
		return true
	}
	cpu.wz--
	return false
}

// ExecBlockInInc executes INI: input from (BC), write (HL), HL++, B--, flags.
func (cpu *Z80) ExecBlockInInc() {
	val := cpu.bus.In(cpu.bc)
	cpu.bus.Write(cpu.hl, val)

	cpu.wz = cpu.bc + 1

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)

	c := uint8(cpu.bc)
	cpu.hl++
	k := uint16(val) + uint16(uint8(c+1))

	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.SetXY(b)
}

// ExecBlockInDec executes IND: input from (BC), write (HL), HL--, B--, flags.
func (cpu *Z80) ExecBlockInDec() {
	val := cpu.bus.In(cpu.bc)
	cpu.bus.Write(cpu.hl, val)

	cpu.wz = cpu.bc - 1

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)

	c := uint8(cpu.bc)
	cpu.hl--
	k := uint16(val) + uint16(uint8(c-1))

	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.SetXY(b)
}

// ExecBlockInIncRepeat executes INIR step, returns true if should repeat (B!=0).
func (cpu *Z80) ExecBlockInIncRepeat() bool {
	val := cpu.bus.In(cpu.bc)
	cpu.bus.Write(cpu.hl, val)

	cpu.wz = cpu.bc + 1

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)

	c := uint8(cpu.bc)
	cpu.hl++
	k := uint16(val) + uint16(uint8(c+1))

	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.SetXY(b)

	if b != 0 {
		cpu.pc -= 2
		cpu.wz = cpu.pc + 1
		cpu.SetXY(uint8(cpu.pc >> 8))
		// Correct P/V and H for repeat case
		pv := cpu.GetFlag(FLAG_P)
		carry := cpu.GetFlag(FLAG_C)
		if carry {
			if val&0x80 != 0 {
				pv = pv == parityEven[(b-1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x00)
			} else {
				pv = pv == parityEven[(b+1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x0f)
			}
		} else {
			pv = pv == parityEven[b&0x07]
			cpu.SetFlagValue(FLAG_H, false)
		}
		cpu.SetFlagValue(FLAG_P, pv)
		return true
	}
	return false
}

// ExecBlockInDecRepeat executes INDR step, returns true if should repeat (B!=0).
func (cpu *Z80) ExecBlockInDecRepeat() bool {
	val := cpu.bus.In(cpu.bc)
	cpu.bus.Write(cpu.hl, val)

	cpu.wz = cpu.bc - 1

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)

	c := uint8(cpu.bc)
	cpu.hl--
	k := uint16(val) + uint16(c-1)

	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.SetXY(b)

	if b != 0 {
		cpu.pc -= 2
		cpu.wz = cpu.pc + 1
		cpu.SetXY(uint8(cpu.pc >> 8))
		pv := cpu.GetFlag(FLAG_P)
		carry := cpu.GetFlag(FLAG_C)
		if carry {
			if val&0x80 != 0 {
				pv = pv == parityEven[(b-1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x00)
			} else {
				pv = pv == parityEven[(b+1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x0f)
			}
		} else {
			pv = pv == parityEven[b&0x07]
			cpu.SetFlagValue(FLAG_H, false)
		}
		cpu.SetFlagValue(FLAG_P, pv)
		return true
	}
	return false
}

// ExecBlockOutInc executes OUTI: read (HL), output to (BC), HL++, B--, flags.
func (cpu *Z80) ExecBlockOutInc() {
	val := cpu.bus.Read(cpu.hl)

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)
	cpu.wz = cpu.bc + 1
	cpu.bus.Out(cpu.bc, val)

	cpu.hl++

	k := uint16(val) + uint16(uint8(cpu.hl))
	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.SetXY(b)
}

// ExecBlockOutDec executes OUTD: read (HL), output to (BC), HL--, B--, flags.
func (cpu *Z80) ExecBlockOutDec() {
	val := cpu.bus.Read(cpu.hl)

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)
	cpu.wz = cpu.bc - 1
	cpu.bus.Out(cpu.bc, val)

	cpu.hl--

	k := uint16(val) + uint16(uint8(cpu.hl))
	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.SetXY(b)
}

// ExecBlockOutIncRepeat executes OTIR step, returns true if should repeat (B!=0).
func (cpu *Z80) ExecBlockOutIncRepeat() bool {
	val := cpu.bus.Read(cpu.hl)

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)
	cpu.wz = cpu.bc + 1
	cpu.bus.Out(cpu.bc, val)

	cpu.hl++

	k := uint16(val) + uint16(uint8(cpu.hl))
	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.SetXY(b)

	if b != 0 {
		cpu.pc -= 2
		cpu.wz = cpu.pc + 1
		cpu.SetXY(uint8(cpu.pc >> 8))
		pv := cpu.GetFlag(FLAG_P)
		if k > 0xff {
			if val&0x80 != 0 {
				pv = pv == parityEven[(b-1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x00)
			} else {
				pv = pv == parityEven[(b+1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x0f)
			}
		} else {
			pv = pv == parityEven[b&0x07]
			cpu.SetFlagValue(FLAG_H, false)
		}
		cpu.SetFlagValue(FLAG_P, pv)
		return true
	}
	return false
}

// ExecBlockOutDecRepeat executes OTDR step, returns true if should repeat (B!=0).
func (cpu *Z80) ExecBlockOutDecRepeat() bool {
	val := cpu.bus.Read(cpu.hl)

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)
	cpu.wz = cpu.bc - 1
	cpu.bus.Out(cpu.bc, val)

	cpu.hl--

	k := uint16(val) + uint16(uint8(cpu.hl))
	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.SetXY(b)

	if b != 0 {
		cpu.pc -= 2
		cpu.wz = cpu.pc + 1
		cpu.SetXY(uint8(cpu.pc >> 8))
		pv := cpu.GetFlag(FLAG_P)
		if k > 0xff {
			if val&0x80 != 0 {
				pv = pv == parityEven[(b-1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x00)
			} else {
				pv = pv == parityEven[(b+1)&0x07]
				cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x0f)
			}
		} else {
			pv = pv == parityEven[b&0x07]
			cpu.SetFlagValue(FLAG_H, false)
		}
		cpu.SetFlagValue(FLAG_P, pv)
		return true
	}
	return false
}

// ---- Block-op micro steps --------------------------------------------------
// Granular Z80 actions for the block-op micro-op chains in ops_block.go.
// Each method performs one hardware action that happens in one T-state of
// the instruction; the ExecBlock* methods above remain the single-call
// reference used by the tests.

// BlockReadSrc reads the source byte at (HL) into the block latch.
// ED-prefixed block instructions always address (HL) directly, ignoring any DD/FD prefix.
func (cpu *Z80) BlockReadSrc() {
	cpu.blockSrc = cpu.bus.Read(cpu.hl)
}

// BlockReadPort reads one byte from I/O port (BC) into the block latch
// before B is decremented (used by INI/IND/INIR/INDR during the IORQ T-state).
func (cpu *Z80) BlockReadPort() {
	cpu.blockSrc = cpu.bus.In(cpu.bc)
}

// BlockTransferStep performs the transfer write and register/flag updates
// (reference ExecBlockTransfer* semantics): writes the latched source byte to
// (DE), advances HL/DE by inc (+1/-1), decrements BC, and updates flags
// N=0, H=0, P/V=(BC!=0), X/Y from n := A + src bits 3/1.
func (cpu *Z80) BlockTransferStep(inc int) {
	cpu.bus.Write(cpu.de, cpu.blockSrc)
	if inc > 0 {
		cpu.hl++
		cpu.de++
	} else {
		cpu.hl--
		cpu.de--
	}
	cpu.bc--

	n := cpu.a + cpu.blockSrc
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_P, cpu.bc != 0)
	cpu.SetFlagValue(FLAG_X, n&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, n&0x02 != 0)
}

// BlockCompareStep performs the compare arithmetic (reference ExecBlockCompare*
// semantics): diff := A - blockSrc, half-carry from the low nibbles, HL/BC/WZ
// updated, flags N=1, H=half, P/V=(BC!=0), Z=(diff==0), S=(diff&0x80), and
// X/Y from n := diff (decremented when half) bits 3/1.
func (cpu *Z80) BlockCompareStep(inc int) {
	a := cpu.a
	v := cpu.blockSrc

	if inc > 0 {
		cpu.hl++
	} else {
		cpu.hl--
	}
	cpu.bc--

	diff := a - v
	half := (a & 0x0F) < (v & 0x0F)

	cpu.SetFlagValue(FLAG_N, true)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_P, cpu.bc != 0)
	cpu.SetFlagValue(FLAG_Z, diff == 0)
	cpu.SetFlagValue(FLAG_S, diff&0x80 != 0)

	n := diff
	if half {
		n--
	}
	cpu.SetFlagValue(FLAG_X, n&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, n&0x02 != 0)

	if inc > 0 {
		cpu.wz++
	} else {
		cpu.wz--
	}
}

// BlockInputStep performs the INI/IND memory write and register/flag updates
// (reference ExecBlockIn* semantics): stores the byte latched by BlockReadPort
// at (HL), updates WZ from pre-decrement BC (+/- 1), decrements B, advances HL,
// and sets flags Z/S from B, N from bit 7 of the input byte, C/H from
// k := val + uint8(C +/- 1), P/V from parityEven[(k&0x07)^B], and X/Y from B.
func (cpu *Z80) BlockInputStep(inc int) {
	val := cpu.blockSrc
	cpu.bus.Write(cpu.hl, val)

	if inc > 0 {
		cpu.wz = cpu.bc + 1
	} else {
		cpu.wz = cpu.bc - 1
	}

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)

	c := uint8(cpu.bc)
	var k uint16
	if inc > 0 {
		cpu.hl++
		k = uint16(val) + uint16(uint8(c+1))
	} else {
		cpu.hl--
		k = uint16(val) + uint16(uint8(c-1))
	}

	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.SetXY(b)
}

// BlockOutputStep performs the OUTI/OUTD port write and register/flag updates
// (reference ExecBlockOut* semantics): uses the byte latched in blockSrc by
// BlockReadSrc, decrements B, updates WZ from the new BC (+/- 1), outputs the
// byte to port BC, advances HL, and sets flags Z/S from B, N from bit 7 of the
// output byte, C/H from k := val + L_after, P/V from parityEven[(k&0x07)^B],
// and X/Y from B.
func (cpu *Z80) BlockOutputStep(inc int) {
	val := cpu.blockSrc

	b := uint8(cpu.bc>>8) - 1
	cpu.bc = uint16(b)<<8 | (cpu.bc & 0x00ff)
	if inc > 0 {
		cpu.wz = cpu.bc + 1
	} else {
		cpu.wz = cpu.bc - 1
	}
	cpu.bus.Out(cpu.bc, val)

	if inc > 0 {
		cpu.hl++
	} else {
		cpu.hl--
	}

	k := uint16(val) + uint16(uint8(cpu.hl))
	cpu.SetFlagValue(FLAG_Z, b == 0)
	cpu.SetFlagValue(FLAG_S, b&0x80 != 0)
	cpu.SetFlagValue(FLAG_N, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_C, k > 0xff)
	cpu.SetFlagValue(FLAG_H, k > 0xff)
	cpu.SetFlagValue(FLAG_P, parityEven[(uint8(k)&0x07)^b])
	cpu.SetXY(b)
}

// BlockRepeatFlagFix applies the P/V and H flag correction for repeating block
// I/O ops (INIR/INDR/OTIR/OTDR) when B != 0 after the step (reference
// ExecBlockIn/Out*Repeat semantics), using FLAG_C (k > 0xff) and blockSrc bit 7.
func (cpu *Z80) BlockRepeatFlagFix() {
	b := uint8(cpu.bc >> 8)
	if b == 0 {
		return
	}
	pv := cpu.GetFlag(FLAG_P)
	if cpu.GetFlag(FLAG_C) {
		if cpu.blockSrc&0x80 != 0 {
			pv = pv == parityEven[(b-1)&0x07]
			cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x00)
		} else {
			pv = pv == parityEven[(b+1)&0x07]
			cpu.SetFlagValue(FLAG_H, (b&0x0f) == 0x0f)
		}
	} else {
		pv = pv == parityEven[b&0x07]
		cpu.SetFlagValue(FLAG_H, false)
	}
	cpu.SetFlagValue(FLAG_P, pv)
}

// BlockRepeatRewind is the +5 T-state tail of the R-prefixed block ops
// (reference ExecBlock*Repeat semantics): rewinds the program counter by two
// so the opcode is re-executed, sets wz to the new PC+1, and Y/X to the high
// byte of the new PC.
func (cpu *Z80) BlockRepeatRewind() {
	cpu.pc -= 2
	cpu.wz = cpu.pc + 1
	cpu.SetXY(uint8(cpu.pc >> 8))
}

// ExecEDDeprecated executes legacy ED-prefixed Z80 opcodes not handled by the main ED dispatch table.
func (cpu *Z80) ExecEDDeprecated(op uint8) {
	switch op {
	case 0x40, 0x48, 0x50, 0x58, 0x60, 0x68, 0x78: // IN r,(C)
		var val uint8
		switch op {
		case 0x40:
			val = cpu.bus.In(cpu.bc)
			cpu.bc = uint16(val)<<8 | cpu.bc&0xff
		case 0x48:
			val = cpu.bus.In(cpu.bc)
			cpu.bc = cpu.bc&0xff00 | uint16(val)
		case 0x50:
			val = cpu.bus.In(cpu.bc)
			cpu.de = uint16(val)<<8 | cpu.de&0xff
		case 0x58:
			val = cpu.bus.In(cpu.bc)
			cpu.de = cpu.de&0xff00 | uint16(val)
		case 0x60:
			val = cpu.bus.In(cpu.bc)
			cpu.hl = uint16(val)<<8 | cpu.hl&0xff
		case 0x68:
			val = cpu.bus.In(cpu.bc)
			cpu.hl = cpu.hl&0xff00 | uint16(val)
		case 0x78:
			val = cpu.bus.In(cpu.bc)
			cpu.a = val
		}
		cpu.LogicFlags(val)

	case 0x41, 0x49, 0x51, 0x59, 0x61, 0x69, 0x79: // OUT (C),r
		switch op {
		case 0x41:
			cpu.bus.Out(cpu.bc, uint8(cpu.bc>>8))
		case 0x49:
			cpu.bus.Out(cpu.bc, uint8(cpu.bc))
		case 0x51:
			cpu.bus.Out(cpu.bc, uint8(cpu.de>>8))
		case 0x59:
			cpu.bus.Out(cpu.bc, uint8(cpu.de))
		case 0x61:
			cpu.bus.Out(cpu.bc, uint8(cpu.hl>>8))
		case 0x69:
			cpu.bus.Out(cpu.bc, uint8(cpu.hl))
		case 0x79:
			cpu.bus.Out(cpu.bc, cpu.a)
		}

	case 0x42, 0x4A, 0x52, 0x5A, 0x62, 0x6A, 0x72, 0x7A: // SBC HL,r
		var v uint16
		switch op {
		case 0x42:
			v = cpu.bc
		case 0x4A:
			v = cpu.de
		case 0x52:
			v = cpu.hl
		case 0x62:
			v = cpu.sp
		}
		carry := uint16(0)
		if cpu.GetFlag(FLAG_C) {
			carry = 1
		}
		result := uint32(cpu.hl) - uint32(v) - uint32(carry)
		half := (cpu.hl & 0x0FFF) < (v&0x0FFF)+carry
		ovf := (cpu.hl^v)&(cpu.hl^uint16(result))&0x8000 != 0

		cpu.hl = uint16(result)
		cpu.SetFlagValue(FLAG_C, result > 0xFFFFFFFF)
		cpu.SetFlagValue(FLAG_N, true)
		cpu.SetFlagValue(FLAG_H, half)
		cpu.SetFlagValue(FLAG_Z, cpu.hl == 0)
		cpu.SetFlagValue(FLAG_S, cpu.hl&0x8000 != 0)
		cpu.SetFlagValue(FLAG_P, ovf)

	case 0x43, 0x4B, 0x53, 0x5B, 0x6B: // LD (nn),rr / LD rr,(nn)
		if op == 0x43 || op == 0x53 {
			// LD (nn),rr - store
			addr := cpu.FetchWordAt(cpu.pc - 2) // PC was already incremented by FetchByte
			val := uint16(0)
			switch op {
			case 0x43:
				val = cpu.bc
			case 0x53:
				val = cpu.hl
			}
			cpu.bus.Write(addr, uint8(val))
			cpu.bus.Write(addr+1, uint8(val>>8))
		} else {
			// LD rr,(nn) - load
			addr := cpu.FetchWordAt(cpu.pc - 2)
			val := cpu.FetchWordAt(addr)
			switch op {
			case 0x4B:
				cpu.bc = val
			case 0x5B:
				cpu.de = val
			case 0x6B:
				cpu.hl = val
			}
		}

	case 0x44, 0x4C, 0x54, 0x5C, 0x64, 0x6C, 0x74, 0x7C: // NEG
		var val uint8
		switch op {
		case 0x44:
			val = uint8(cpu.bc >> 8)
		case 0x4C:
			val = uint8(cpu.bc)
		case 0x54:
			val = uint8(cpu.de >> 8)
		case 0x5C:
			val = uint8(cpu.de)
		case 0x64:
			val = uint8(cpu.hl >> 8)
		case 0x6C:
			val = uint8(cpu.hl)
		case 0x74:
			val = cpu.a
		case 0x7C:
			val = cpu.FetchByteHL()
		}
		// NEG is A = -A, which is 0 - A
		cpu.AddFlags(0, val, 0, false)
		if op == 0x74 || op == 0x7C {
			if op == 0x74 {
				cpu.a = uint8(0 - val)
			} else {
				cpu.StoreByteHL(uint8(0 - val))
			}
		}

	case 0x45, 0x4D, 0x55, 0x5D, 0x65, 0x6D, 0x75, 0x7D: // RETN/RETI
		cpu.pc = cpu.PopStack()
		if op == 0x45 || op == 0x55 || op == 0x65 || op == 0x75 {
			// RETN - pop I from stack (simplified)
		}
		// RETI - just return

	case 0x46, 0x4E, 0x56, 0x5E, 0x66, 0x6E, 0x76, 0x7E: // NOP or IM
		if op == 0x46 || op == 0x66 || op == 0x6E || op == 0x76 || op == 0x7E {
			// IM instructions
			switch op {
			case 0x46:
				cpu.im = 0
			case 0x56:
				cpu.im = 0
			case 0x66:
				cpu.im = 0
			case 0x6E:
				cpu.im = 1
			case 0x7E:
				cpu.im = 2
			}
		}
		// Otherwise NOP

	case 0x47: // LD I,A
		cpu.i = cpu.a
	case 0x4F: // LD R,A
		cpu.r = cpu.a
	case 0x57: // LD A,I
		cpu.a = cpu.i
		cpu.SetFlagValue(FLAG_P, cpu.iff2)
		cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
		cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, false)
		cpu.SetXY(cpu.a)
	case 0x5F: // LD A,R
		cpu.a = cpu.r
		cpu.SetFlagValue(FLAG_P, cpu.iff2)
		cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
		cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
		cpu.SetFlagValue(FLAG_N, false)
		cpu.SetFlagValue(FLAG_H, false)
		cpu.SetXY(cpu.a)
	case 0x67: // RRD
		val := cpu.FetchByteHL()
		newVal := (cpu.a << 4) | (val >> 4)
		cpu.a = (cpu.a & 0xF0) | (val & 0x0F)
		cpu.StoreByteHL(newVal)
		cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
		cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
		cpu.SetFlagValue(FLAG_P, parityEven[cpu.a])
		cpu.SetXY(cpu.a)
	case 0x6F: // RLD
		val := cpu.FetchByteHL()
		newVal := (val << 4) | (cpu.a & 0x0F)
		cpu.a = (cpu.a & 0xF0) | (val >> 4)
		cpu.StoreByteHL(newVal)
		cpu.SetFlagValue(FLAG_Z, cpu.a == 0)
		cpu.SetFlagValue(FLAG_S, cpu.a&0x80 != 0)
		cpu.SetFlagValue(FLAG_P, parityEven[cpu.a])
		cpu.SetXY(cpu.a)

	default:
		// Undefined ED opcode: NOP
	}
}

// ExecADC16 performs 16-bit ADC or SBC with HL as destination.
// If subtract is false, performs ADC; if true, performs SBC.
func (cpu *Z80) ExecADC16(v uint16, subtract bool) {
	carryIn := uint32(0)
	if cpu.FlagIsSet(FLAG_C) {
		carryIn = 1
	}

	oldHL := cpu.hl
	// MEMPTR rule: WZ = HL + 1 (16-bit sum before the ADC/SBC).
	cpu.wz = oldHL + 1
	var res uint32
	var ovf, half, carry bool

	if subtract {
		res = uint32(oldHL) - uint32(v) - carryIn
		carry = res > 0xFFFF // borrow
		half = (oldHL & 0x0FFF) < (v&0x0FFF)+uint16(carryIn)
		ovf = ((oldHL ^ v) & (oldHL ^ uint16(res)) & 0x8000) != 0
	} else {
		res = uint32(oldHL) + uint32(v) + carryIn
		carry = res > 0xFFFF
		half = (oldHL&0x0FFF)+(v&0x0FFF)+uint16(carryIn) > 0x0FFF
		ovf = (^(oldHL ^ v) & (oldHL ^ uint16(res)) & 0x8000) != 0
	}

	cpu.hl = uint16(res)
	cpu.SetFlagValue(FLAG_N, subtract)
	cpu.SetFlagValue(FLAG_P, ovf)
	cpu.SetFlagValue(FLAG_H, half)
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_X, cpu.hl&0x0800 != 0)
	cpu.SetFlagValue(FLAG_Y, cpu.hl&0x2000 != 0)
	cpu.SetFlagValue(FLAG_Z, cpu.hl == 0)
	cpu.SetFlagValue(FLAG_S, cpu.hl&0x8000 != 0)
}

// GetReg8Idx reads an 8-bit register (0=B,1=C,2=D,3=E,4=H,5=L,7=A),
// honoring the DD/FD index prefix for the H/L codes (4/5): with a prefix
// active these refer to IXH/IXL (DD) or IYH/IYL (FD) instead of H/L.
// Only for instructions that do NOT use (HL)/(IX+d)/(IY+d) memory forms.
func (cpu *Z80) GetReg8Idx(reg uint8) uint8 {
	if cpu.indexPrefix != 0 && (reg == 4 || reg == 5) {
		idx := cpu.IndexReg()
		if reg == 4 {
			return uint8(idx >> 8)
		}
		return uint8(idx)
	}
	return cpu.GetCBReg(int(reg))
}

// SetReg8Idx writes an 8-bit register, honoring the DD/FD index prefix
// for the H/L codes (4/5) the same way as GetReg8Idx.
func (cpu *Z80) SetReg8Idx(reg uint8, val uint8) {
	if cpu.indexPrefix != 0 && (reg == 4 || reg == 5) {
		if cpu.indexPrefix == 0xDD {
			if reg == 4 {
				cpu.ix = (cpu.ix & 0x00ff) | uint16(val)<<8
			} else {
				cpu.ix = (cpu.ix & 0xff00) | uint16(val)
			}
		} else {
			if reg == 4 {
				cpu.iy = (cpu.iy & 0x00ff) | uint16(val)<<8
			} else {
				cpu.iy = (cpu.iy & 0xff00) | uint16(val)
			}
		}
		return
	}
	cpu.StoreCBReg(reg, val)
}

// SetInReg stores IN data into the register selected by bits 3-5.
func (cpu *Z80) SetInReg(reg uint8, val uint8) {
	switch reg {
	case 0:
		cpu.SetByteReg(REG_B, val)
	case 1:
		cpu.SetByteReg(REG_C, val)
	case 2:
		cpu.SetByteReg(REG_D, val)
	case 3:
		cpu.SetByteReg(REG_E, val)
	case 4:
		cpu.SetByteReg(REG_H, val)
	case 5:
		cpu.SetByteReg(REG_L, val)
	case 7:
		cpu.a = val
	}
}

// GetInReg returns the register selected by bits 3-5.
func (cpu *Z80) GetInReg(reg uint8) uint8 {
	switch reg {
	case 0:
		return cpu.GetByteReg(REG_B)
	case 1:
		return cpu.GetByteReg(REG_C)
	case 2:
		return cpu.GetByteReg(REG_D)
	case 3:
		return cpu.GetByteReg(REG_E)
	case 4:
		return cpu.GetByteReg(REG_H)
	case 5:
		return cpu.GetByteReg(REG_L)
	case 7:
		return cpu.a
	}
	return 0
}

// GetCBReg returns the 8-bit CPU register selected by a CB opcode register field.
// It maps 0=B, 1=C, 2=D, 3=E, 4=H, 5=L, and all other values to A.
func (cpu *Z80) GetCBReg(reg int) uint8 {
	switch reg {
	case 0:
		return uint8(cpu.bc >> 8)
	case 1:
		return uint8(cpu.bc)
	case 2:
		return uint8(cpu.de >> 8)
	case 3:
		return uint8(cpu.de)
	case 4:
		return uint8(cpu.hl >> 8)
	case 5:
		return uint8(cpu.hl)
	default:
		return cpu.a
	}
}

// SetRotFlags updates Z80 flags after rotate or shift operations using val and carry.
func (cpu *Z80) SetRotFlags(val uint8, carry bool) {
	cpu.SetFlagValue(FLAG_C, carry)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, false)
	cpu.SetFlagValue(FLAG_Z, val == 0)
	cpu.SetFlagValue(FLAG_S, val&0x80 != 0)
	cpu.SetFlagValue(FLAG_P, parityEven[val])
	cpu.SetXY(val)
}

// ReadEffAddr16 returns the active 16-bit effective address, using the indexed address when prefixed.
// ReadEffAddr16 returns HL when no index prefix is active.
func (cpu *Z80) ReadEffAddr16() uint16 {
	if cpu.indexPrefix != 0 {
		return cpu.effAddr
	}
	return cpu.hl
}

// ALUSource fetches the source operand for an ALU operation. For reg-reg forms
// (0x80-0xBF) the register code selects the operand; reg 6 reads (HL)/(IX+d).
// For immediate forms (0xC6 etc.) the next byte is the operand.
func (cpu *Z80) ALUSource(reg uint8, isImm bool) uint8 {
	if isImm {
		return cpu.FetchByte()
	}
	switch reg {
	case 0: // B
		return uint8(cpu.bc >> 8)
	case 1: // C
		return uint8(cpu.bc & 0xff)
	case 2: // D
		return uint8(cpu.de >> 8)
	case 3: // E
		return uint8(cpu.de & 0xff)
	case 4: // H (or IXH/IYH with index prefix)
		return uint8(cpu.EffHL() >> 8)
	case 5: // L (or IXL/IYL with index prefix)
		return uint8(cpu.EffHL() & 0xff)
	case 6: // (HL) or (IX+d)
		if cpu.indexPrefix != 0 {
			cpu.DispByte() // Compute effAddr from displacement
		}
		return cpu.ReadEffHL()
	case 7: // A
		return cpu.a
	}
	return 0
}
