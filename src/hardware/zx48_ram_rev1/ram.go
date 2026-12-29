// Package zx48_ram_rev1 emulates the 48K RAM of the ZX Spectrum: the lower
// 16K (4116 DRAMs, shared with the ULA video fetch) at $4000-$7FFF and the
// upper 32K (4532 DRAMs) at $8000-$FFFF.
package zx48_ram_rev1

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	// base is the first CPU address served by the RAM.
	base = 0x4000
	// size is the RAM size: 16K lower + 32K upper.
	size = 0xC000
)

// Ram is the 48K RAM. The ULA routes only $4000-$FFFF here, with CPU
// addresses: the storage holds exactly 48K, indexed by addr - $4000.
type Ram struct {
	*component.BaseComponent
	reflect *RamReflect
	ram     []uint8 // symphony:export ram is the 48K RAM storage, indexed by CPU address - $4000.
}

// NewRam creates the RAM and registers it in the component hierarchy.
func NewRam(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Ram {
	r := &Ram{
		BaseComponent: component.NewBaseComponent(),
		ram:           make([]uint8, size),
	}
	r.BaseComponent.Register(factory, parent, Identifier(), instance, r, references.IdIZX48Ram(r, label, instance))
	r.reflect = NewRamReflect(r)
	return r
}

// Setup clears the RAM (power-on content; the ROM tests and clears it
// anyway at boot).
func (r *Ram) Setup() error {
	clear(r.ram)
	return nil
}

// Bind connects the RAM to its board socket.
func (r *Ram) Bind(_ references.IZX48RamSocket) error {
	return nil
}

// Connect establishes runtime connections (none required).
func (r *Ram) Connect() error {
	return nil
}

// Reset keeps the content: a reset does not clear DRAM.
func (r *Ram) Reset() {
}

// Internal reports that the RAM is a board component.
func (r *Ram) Internal() bool {
	return false
}

// EmulationRequired returns false: the RAM is driven by the bus.
func (r *Ram) EmulationRequired() bool {
	return false
}

// Emulate does nothing (see EmulationRequired).
func (r *Ram) Emulate() {
}

// Read returns the byte at CPU address addr ($4000-$FFFF).
func (r *Ram) Read(addr uint16) uint8 {
	return r.ram[addr-base]
}

// Write stores value at CPU address addr ($4000-$FFFF).
func (r *Ram) Write(addr uint16, value uint8) {
	r.ram[addr-base] = value
}

// Size returns the RAM size in bytes (48K).
func (r *Ram) Size() int {
	return size
}
