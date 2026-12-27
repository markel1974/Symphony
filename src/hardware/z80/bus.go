package z80

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// Bus provides memory and I/O access for the Z80 CPU.
type Bus struct {
	*component.BaseComponent
	reflect              *BusReflect
	status               uint8
	realRead             func(uint16) uint8
	realWrite            func(uint16, uint8)
	Read                 func(uint16) uint8
	Write                func(uint16, uint8)
	In                   func(uint16) uint8
	Out                  func(uint16, uint8)
	InterruptAcknowledge func(uint16) uint8
}

// NewBus initializes and returns a new Bus instance.
func NewBus(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Bus {
	p := &Bus{
		status:        0,
		BaseComponent: component.NewBaseComponent(),
	}
	p.BaseComponent.Register(factory, parent, "bus", instance, p, references.IdInternalComponent(label, instance, "Bus"))
	p.reflect = NewBusReflect(p)
	return p
}

// Setup initializes the bus with the provided references.
func (b *Bus) Setup() error {
	b.Read = func(addr uint16) uint8 { return 0 }
	b.Write = func(addr uint16, value uint8) {}
	b.In = func(addr uint16) uint8 { return 0 }
	b.Out = func(addr uint16, value uint8) {}
	b.InterruptAcknowledge = func(addr uint16) uint8 { return 0 }
	return nil
}

// Bind connects the bus to external memory and I/O functions.
func (b *Bus) Bind(bus references.IZ80Bus) error {
	b.realRead = bus.Read
	b.realWrite = bus.Write
	b.Read = bus.Read
	b.Write = bus.Write
	// The Z80 I/O space is memory-mapped on many systems; without a dedicated
	// In/Out hook, route port accesses to the bound bus too.
	if b.In == nil {
		b.In = bus.Read
	}
	if b.Out == nil {
		b.Out = func(addr uint16, value uint8) { bus.Write(addr, value) }
	}
	return nil
}

// Reset resets the bus to its default state.
func (b *Bus) Reset() {
	b.status = 0
}

// Connect establishes necessary connections for the Bus, preparing it for operation.
func (b *Bus) Connect() error {
	return nil
}

// Emulate executes the bus emulation cycle (no-op for the bus).
func (b *Bus) Emulate() {
}

// Internal determines whether the Bus is in an internal state, returning false as the default implementation.
func (b *Bus) Internal() bool {
	return false
}

// EmulationRequired indicates whether emulation is necessary for the Bus.
func (b *Bus) EmulationRequired() bool {
	return false
}

// ReadMem reads a byte from memory at the given address.
func (b *Bus) ReadMem(addr uint16) uint8 {
	if b.Read == nil {
		return 0
	}
	return b.Read(addr)
}

// WriteMem writes a byte to memory at the given address.
func (b *Bus) WriteMem(addr uint16, value uint8) {
	if b.Write != nil {
		b.Write(addr, value)
	}
}

// EmptyBus returns a bus with no-op implementations (for testing).
func EmptyBus() *Bus {
	return &Bus{
		BaseComponent:        component.NewBaseComponent(),
		Read:                 func(uint16) uint8 { return 0 },
		Write:                func(uint16, uint8) {},
		In:                   func(uint16) uint8 { return 0 },
		Out:                  func(uint16, uint8) {},
		InterruptAcknowledge: func(uint16) uint8 { return 0 },
	}
}
