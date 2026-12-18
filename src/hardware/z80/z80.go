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
	REG_BC = 6
	REG_DE = 7
	REG_HL = 8
	REG_I  = 9
	REG_R  = 10
	REG_BCP = 11  // BC pair (shadow)
	REG_DEP = 12  // DE pair (shadow)
	REG_HLP = 13  // HL pair (shadow)
)

// Z80 emulates the Zilog Z80 8-bit CPU.
type Z80 struct {
	*component.BaseComponent
	reflect *Z80Reflect

	// CPU Registers
	a       uint8
	f       uint8
	bc      uint16
	de      uint16
	hl      uint16
	sp      uint16
	pc      uint16
	i       uint8
	r       uint8
	iff1    bool
	iff2    bool
	im      uint8 // Interrupt mode (0, 1, 2)
	halted  bool  // Halted state
	inst    *Instruction

	instructionTable [256]*InstructionTemplate

	bus Bus
}

// Z80Reflect is the reflection interface for the Z80 component.
type Z80Reflect struct {
	ref *Z80
}

// NewZ80 creates a new Z80 CPU component.
func NewZ80(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Z80 {
	p := &Z80{
		BaseComponent: component.NewBaseComponent(),
		bus:           Bus{},
	}
	p.buildInstructionTable()
	p.reflect = NewZ80Reflect(p, factory, parent, Identifier(), instance, references.IdInternalComponent(label, instance, "Z80"))
	return p
}

// Setup initializes the Z80 CPU.
func (cpu *Z80) Setup() error {
	cpu.Reset()
	return nil
}

// ReadMem reads a byte from memory at the given address.
func (cpu *Z80) ReadMem(addr uint16, isInstruction bool, cpuRef *Z80) byte {
	return cpu.bus.Read(addr)
}

// WriteMem writes a byte to memory at the given address.
func (cpu *Z80) WriteMem(addr uint16, value uint8, cpuRef *Z80) {
	cpu.bus.Write(addr, value)
}

// InPort reads a byte from an I/O port.
func (cpu *Z80) InPort(port uint16) uint8 {
	return cpu.bus.In(port)
}

// OutPort writes a byte to an I/O port.
func (cpu *Z80) OutPort(port uint16, value uint8) {
	cpu.bus.Out(port, value)
}

// GetA returns the accumulator register.
func (cpu *Z80) GetA() uint8 {
	return cpu.a
}

// SetA sets the accumulator register.
func (cpu *Z80) SetA(value uint8) {
	cpu.a = value
}

// GetPC returns the program counter.
func (cpu *Z80) GetPC() uint16 {
	return cpu.pc
}

// SetPC sets the program counter.
func (cpu *Z80) SetPC(pc uint16) {
	cpu.pc = pc
}

// IncrementSP increments the stack pointer.
func (cpu *Z80) IncrementSP() {
	cpu.sp++
}

// DecrementSP decrements the stack pointer.
func (cpu *Z80) DecrementSP() {
	cpu.sp--
}

// GetSP returns the stack pointer.
func (cpu *Z80) GetSP() uint16 {
	return cpu.sp
}

// GetHL returns the HL register.
func (cpu *Z80) GetHL() uint16 {
	return cpu.hl
}

// SetHL sets the HL register.
func (cpu *Z80) SetHL(hl uint16) {
	cpu.hl = hl
}

// GetDE returns the DE register.
func (cpu *Z80) GetDE() uint16 {
	return cpu.de
}

// SetDE sets the DE register.
func (cpu *Z80) SetDE(value uint16) {
	cpu.de = value
}

// GetBC returns the BC register.
func (cpu *Z80) GetBC() uint16 {
	return cpu.bc
}

// SetBC sets the BC register.
func (cpu *Z80) SetBC(value uint16) {
	cpu.bc = value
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

// SetFlag sets a specific flag.
func (cpu *Z80) SetFlag(flag uint8) {
	cpu.f |= flag
}

// FlagIsSet returns true if the specified flag is set.
func (cpu *Z80) FlagIsSet(flag uint8) bool {
	return cpu.f&flag != 0
}

// ResetFlag clears a flag.
func (cpu *Z80) ResetFlag(flag uint8) {
	cpu.SetFlagValue(flag, false)
}

// GetByteReg returns the value of a byte register (A, B, C, D, E, H, L).
func (cpu *Z80) GetByteReg(reg uint8) uint8 {
	switch reg {
	case REG_B:
		return uint8(cpu.bc >> 8)
	case REG_C:
		return uint8(cpu.bc)
	case REG_D:
		return uint8(cpu.de >> 8)
	case REG_E:
		return uint8(cpu.de)
	case REG_H:
		return uint8(cpu.hl >> 8)
	case REG_L:
		return uint8(cpu.hl)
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

// GetWordReg returns a word register value (BC, DE, HL).
func (cpu *Z80) GetWordReg(reg uint8) uint16 {
	switch reg {
	case REG_BC:
		return cpu.bc
	case REG_DE:
		return cpu.de
	case REG_HL:
		return cpu.hl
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
	}
}

// SetBus sets the bus interface for the CPU.
func (cpu *Z80) SetBus(bus Bus) {
	cpu.bus = bus
}

// GetBus returns the bus interface.
func (cpu *Z80) GetBus() *Bus {
	return &cpu.bus
}

// NewZ80Reflect creates a new Z80 reflector and registers the component.
func NewZ80Reflect(r *Z80, factory references.IComponentFactory, parent references.IComponent, identifier string, instance int, hardwareId string) *Z80Reflect {
	reflector := &Z80Reflect{
		ref: r,
	}
	r.BaseComponent.Register(factory, parent, identifier, instance, r, hardwareId)
	return reflector
}

// Connect connects the Z80 component to its parent and child components.
func (cpu *Z80) Connect() error {
	return nil
}

// GetId returns the component ID.
func (cpu *Z80) GetId() string {
	return cpu.BaseComponent.GetId()
}

// GetName returns the component name.
func (cpu *Z80) GetName() string {
	return cpu.BaseComponent.GetName()
}

// HardwareId returns the hardware ID.
func (cpu *Z80) HardwareId() string {
	return cpu.BaseComponent.HardwareId()
}

// EmulationRequired returns true as Z80 always requires emulation.
func (cpu *Z80) EmulationRequired() bool {
	return true
}

// Internal returns false as Z80 is not an internal component.
func (cpu *Z80) Internal() bool {
	return false
}

// Emulate executes one instruction cycle.
func (cpu *Z80) Emulate() {
	if cpu.halted {
		return
	}

	inst := cpu.fetchInstruction()
	cpu.executeInstruction(inst)
}

// Reset resets the Z80 to initial state.
func (cpu *Z80) Reset() {
	cpu.a = 0
	cpu.f = 0
	cpu.bc = 0
	cpu.de = 0
	cpu.hl = 0
	cpu.sp = 0
	cpu.pc = 0
	cpu.i = 0
	cpu.r = 0
	cpu.iff1 = false
	cpu.iff2 = false
	cpu.im = 0
	cpu.halted = false
	cpu.inst = nil
}

// fetchInstruction fetches the next instruction from memory.
func (cpu *Z80) fetchInstruction() *Instruction {
	opcode := cpu.ReadMem(cpu.pc, true, cpu)
	cpu.pc++
	cpu.r = (cpu.r + 1) & 0x7f

	template := cpu.instructionTable[opcode]
	if template == nil {
		return nil
	}

	inst := &Instruction{
		IT:     template,
		immediate: 0,
	}

	// Fetch immediates if needed
	if template.immediateLen > 0 {
		for i := 0; i < template.immediateLen; i++ {
			b := cpu.ReadMem(cpu.pc, true, cpu)
			cpu.pc++
			inst.immediate |= uint(b) << (i * 8)
		}
	}

	return inst
}

// executeInstruction executes the given instruction.
func (cpu *Z80) executeInstruction(inst *Instruction) {
	if inst == nil || inst.IT == nil {
		cpu.halted = true
		return
	}

	cpu.inst = inst

	if inst.IT.handler != nil {
		inst.IT.handler(inst)
	}
}