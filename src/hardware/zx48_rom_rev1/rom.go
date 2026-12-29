// Package zx48_rom_rev1 emulates the 16K ROM of the ZX Spectrum 48K (IC 5),
// mapped at $0000-$3FFF by the ULA.
//
// There is no built-in image: Setup loads it from the asset configured with
// config.SetZX48RomAsset (16384 bytes, e.g. the original 48.rom).
package zx48_rom_rev1

import (
	"fmt"

	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// size is the ROM size: 16K.
const size = 0x4000

// Rom is the 16K ROM.
type Rom struct {
	*component.BaseComponent
	reflect *RomReflect
	rom     []uint8 // symphony:export readonly rom is the 16K ROM image.
}

// NewRom creates the ROM and registers it in the component hierarchy.
func NewRom(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Rom {
	r := &Rom{
		BaseComponent: component.NewBaseComponent(),
		rom:           make([]uint8, size),
	}
	r.BaseComponent.Register(factory, parent, Identifier(), instance, r, references.IdIZX48Rom(r, label, instance))
	r.reflect = NewRomReflect(r)
	return r
}

// Setup loads the ROM image from the configured asset. The image must be
// exactly 16384 bytes: a missing or wrong-sized image is an error, the
// machine cannot run without its ROM.
func (r *Rom) Setup() error {
	cfg := r.GetFactory().GetConfig()
	asset := cfg.ZX48RomAsset()
	if asset == "" {
		return fmt.Errorf("zx48 rom: no ROM image configured (SetZX48RomAsset)")
	}
	data, err := cfg.AssetRead(asset)
	if err != nil {
		return fmt.Errorf("zx48 rom: %w", err)
	}
	return r.Load(data)
}

// Load installs a ROM image (exactly 16384 bytes).
func (r *Rom) Load(data []byte) error {
	if len(data) != size {
		return fmt.Errorf("zx48 rom: image is %d bytes, want %d", len(data), size)
	}
	copy(r.rom, data)
	return nil
}

// Bind connects the ROM to its board socket.
func (r *Rom) Bind(_ references.IZX48RomSocket) error {
	return nil
}

// Connect establishes runtime connections (none required).
func (r *Rom) Connect() error {
	return nil
}

// Reset does nothing: the ROM content is fixed.
func (r *Rom) Reset() {
}

// Internal reports that the ROM is a board component.
func (r *Rom) Internal() bool {
	return false
}

// EmulationRequired returns false: the ROM is driven by the bus.
func (r *Rom) EmulationRequired() bool {
	return false
}

// Emulate does nothing (see EmulationRequired).
func (r *Rom) Emulate() {
}

// Read returns the ROM byte at addr (A0-A13; the ULA maps $0000-$3FFF).
func (r *Rom) Read(addr uint16) uint8 {
	return r.rom[addr&(size-1)]
}
