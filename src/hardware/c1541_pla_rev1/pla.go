package c1541_pla_rev1

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// $0000-$07ff _ram (2K)
// $0800-$0fff _ram mirror
// $1000-$17ff free
// $1800-$1bff VIA 1
// $1c00-$1fff VIA 2
// $2000-$7fff free
// $8000-$9fff optional 8K extra RAM (RAMBOard / DolphinDOS / Professional DOS)
// $a000-$bfff free
// $c000-$ffff _rom (16K)

const (
	extraRamStart = 0x8000
	extraRamEnd   = 0xa000
	extraRamSize  = extraRamEnd - extraRamStart // 0x2000 (8 KB)
	extraRamMask  = extraRamSize - 1            // 0x1fff
)

// PLA represents a programmable logic array that links memory and peripheral devices in a system.
// It embeds BaseComponent and provides RAM, ROM, optional 8K track-buffer RAM, and connections to two VIA components.
type PLA struct {
	*component.BaseComponent
	bankRead   func(uint16) uint8
	bankWrite  func(uint16, uint8)
	kernalRead func(uint16) uint8
	via1       references.IMos6522
	via2       references.IMos6522
	extraRam   [extraRamSize]uint8
	extraRamOn bool
}

// NewPLA initializes and returns a new instance of the PLA structure with specified parent, factory, and instance Id.
func NewPLA(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *PLA {
	p := &PLA{
		BaseComponent: component.NewBaseComponent(),
		extraRamOn:    false,
	}
	p.BaseComponent.Register(factory, parent, Identifier(), instance, p, references.IdIC1541Pla(p, label, instance))
	_ = p.CommandAdd("SetExtraRam", "SetExtraRam(enabled) - enables the 8KB extra RAM expansion at $8000-$9FFF (off by default, as on a stock 1541).", p.SetExtraRam)
	_ = p.CommandAdd("ExtraRamEnabled", "ExtraRamEnabled() bool - reports whether the 8KB extra RAM expansion is enabled.", p.ExtraRamEnabled)
	return p
}

// SetExtraRam enables or disables the 8KB extra RAM mapped at $8000-$9FFF.
func (r *PLA) SetExtraRam(enabled bool) {
	r.extraRamOn = enabled
}

// ExtraRamEnabled reports whether the 8KB extra RAM expansion is enabled.
func (r *PLA) ExtraRamEnabled() bool {
	return r.extraRamOn
}

func (r *PLA) Setup() error {
	return nil
}

func (r *PLA) Bind(_ references.IC1541PlaSocket, via1 references.IMos6522, via2 references.IMos6522, ram references.IC1541Ram, roms references.IC1541Roms) error {
	r.via1 = via1
	r.via2 = via2
	r.bankRead = ram.Read
	r.bankWrite = ram.Write
	r.kernalRead = roms.KernalRead
	return nil
}

// Connect associates the PLA with two VIA interfaces and loads ROM data via the provided ROM loader.
func (r *PLA) Connect() error {
	return nil
}

func (r *PLA) Internal() bool {
	return false
}

// Reset restores the PLA instance to its initial state, clearing extra RAM.
func (r *PLA) Reset() {
	for i := range r.extraRam {
		r.extraRam[i] = 0
	}
}

// Emulate performs a cycle of emulation logic for the PLA, handling memory and I/O operations as required.
func (r *PLA) Emulate() {}

// EmulationRequired determines if emulation is needed for the current component. Always returns false for this implementation.
func (r *PLA) EmulationRequired() bool {
	return false
}

// Read retrieves a byte of data from the specified memory address, accessing either ROM, RAM, extra RAM, or I/O based on the address.
//
//go:nosplit
func (r *PLA) Read(addr uint16) uint8 {
	if addr >= 0xc000 {
		return r.kernalRead(addr)
	}
	if addr < 0x1000 {
		return r.bankRead(addr & 0x07ff)
	}
	if r.extraRamOn && (addr&0xe000) == extraRamStart {
		return r.extraRam[addr&extraRamMask]
	}
	return r.readByteIO(addr)
}

// Write stores a byte of data at a given memory address, handling RAM, extra RAM, or calling IO write methods based on the address range.
//
//go:nosplit
func (r *PLA) Write(addr uint16, data uint8) {
	if addr < 0x1000 {
		r.bankWrite(addr&0x07ff, data)
		return
	}
	if r.extraRamOn && (addr&0xe000) == extraRamStart {
		r.extraRam[addr&extraRamMask] = data
		return
	}
	r.writeByteIO(addr, data)
}

// readByteIO reads a byte from a specified I/O address.
// Delegates the read operation to via1 or via2 based on the address range.
// Returns the high byte of the address if no match is found.
//
//go:nosplit
func (r *PLA) readByteIO(addr uint16) uint8 {
	v := addr & 0xfc00
	if v == 0x1800 {
		return r.via1.ReadByte(addr)
	}
	if v == 0x1c00 {
		return r.via2.ReadByte(addr)
	}
	return uint8(addr >> 8)
}

// writeByteIO handles the write operations to I/O devices based on the given address and data.
//
//go:nosplit
func (r *PLA) writeByteIO(addr uint16, data uint8) {
	v := addr & 0xfc00
	if v == 0x1800 {
		r.via1.WriteByte(addr, data)
		return
	}
	if v == 0x1c00 {
		r.via2.WriteByte(addr, data)
		return
	}
}
