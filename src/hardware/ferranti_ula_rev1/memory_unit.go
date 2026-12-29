package ferranti_ula_rev1

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

type MemoryUnit struct {
	*component.BaseComponent
	reflect             *MemoryUnitReflect
	ram                 references.IFerrantiULARam
	rom                 references.IFerrantiULARom
	memRead             [4]func(uint16) uint8  // routing tables (rebuilt only on configuration change)
	memWrite            [4]func(uint16, uint8) // routing tables (rebuilt only on configuration change)
	memWriteHasTriggers bool                   // symphony:export readonly memWriteHasTriggers is set when a write path may dispatch to registered write triggers (derived, checked once per write).
	is128K              bool                   // symphony:export readonly is128K enables the 128K banking, fixed at construction (the routing depends on it).
	romCS               bool                   // symphony:export readonly romCS is the ROM chip select: use the SetROMCS command (it rebuilds the routing).
	currentBank         uint8                  // symphony:export currentBank is the active 128K RAM bank (0 or 1).
	floatingBusByte     uint8                  // symphony:export floatingBusByte is the open-bus value returned by undriven reads.
	wTriggers           *WriteTriggers
}

func NewMemoryUnit(parent references.IComponent, factory references.IComponentFactory, label string, instance int, is128K bool) *MemoryUnit {
	u := &MemoryUnit{
		BaseComponent:   component.NewBaseComponent(),
		is128K:          is128K, // 48K default
		romCS:           true,   // ROM chip enabled by default
		floatingBusByte: 0xFF,
		wTriggers:       NewWriteTriggers(),
	}
	u.BaseComponent.Register(factory, parent, "memory", instance, u, references.IdInternalComponent(label, instance, "MemoryUnit"))
	u.reflect = NewMemoryUnitReflect(u)
	return u
}

func (u *MemoryUnit) Setup() error {
	u.rebuildRouting()
	return nil
}

// Reset keeps the configuration (ROMCS, bank, routing, write triggers):
// the memory block has no state cleared by a reset.
func (u *MemoryUnit) Reset() {
}

// Connect establishes runtime connections (none: the ULA wires the unit).
func (u *MemoryUnit) Connect() error {
	return nil
}

// Internal reports that the unit is an internal block of the ULA.
func (u *MemoryUnit) Internal() bool {
	return true
}

// EmulationRequired returns false: the ULA drives the unit every T-state.
func (u *MemoryUnit) EmulationRequired() bool {
	return false
}

// Emulate does nothing (see EmulationRequired).
func (u *MemoryUnit) Emulate() {
}

// SetFloatingBusByte sets the value returned by undriven reads.
func (u *MemoryUnit) SetFloatingBusByte(value uint8) {
	u.floatingBusByte = value
}

// SetRAM connects the RAM device.
func (u *MemoryUnit) SetRAM(ram references.IFerrantiULARam) {
	u.ram = ram
}

// SetROM connects the ROM device.
func (u *MemoryUnit) SetROM(rom references.IFerrantiULARom) {
	u.rom = rom
}

// SetROMCS enables/disables the ROM chip select. Triggers a routing rebuild
// only when the value actually changes (change detection).
func (u *MemoryUnit) SetROMCS(romCS bool) {
	if u.romCS == romCS {
		return
	}
	u.romCS = romCS
	u.rebuildRouting()
}

// rebuildRouting recompiles the memRead/memWrite dispatch tables. Called by
// Setup (invoked by the framework) and whenever ROMCS changes: the routing
// decisions (ROMCS, 128K banking fixed at construction) live here, not in
// the per-access path. RAM and ROM are attached by the board (SetRAM/SetROM)
// before emulation.
func (u *MemoryUnit) rebuildRouting() {
	for i := range u.memRead {
		u.memRead[i] = u.ramRead
		u.memWrite[i] = u.ramWrite
	}
	// Bank 0 ($0000-$3FFF): ROM when selected, floating bus otherwise.
	u.memRead[0] = u.floatingRead
	if u.romCS {
		u.memRead[0] = u.romRead
	}
	u.memWrite[0] = u.romWrite
	// Bank 1 ($4000-$7FFF): banked RAM in 128K mode.
	if u.is128K {
		u.memRead[1] = u.ramBankRead
		u.memWrite[1] = u.ramBankWrite
	}
	// The trigger flag reflects the registered triggers, not the routing:
	// a ROMCS change must not silence triggers already installed.
	u.memWriteHasTriggers = u.wTriggers.Len() > 0
}

// floatingRead serves a read from bank 0 when the ROM is deselected.
func (u *MemoryUnit) floatingRead(addr uint16) uint8 {
	return u.floatingBusByte
}

// romWrite sinks writes to the ROM region (the ROM is read-only).
func (u *MemoryUnit) romWrite(addr uint16, value uint8) {
	// Writes to the ROM region are ignored by the hardware.
}

// romRead serves a read from bank 0 when ROMCS selects the ROM.
func (u *MemoryUnit) romRead(addr uint16) uint8 {
	return u.rom.Read(addr)
}

// ramRead serves a read from unbanked RAM.
func (u *MemoryUnit) ramRead(addr uint16) uint8 {
	return u.ram.Read(addr)
}

// ramWrite serves a write to unbanked RAM.
func (u *MemoryUnit) ramWrite(addr uint16, value uint8) {
	u.ram.Write(addr, value)
}

// ramBankRead serves $4000-$7FFF in 128K mode from the selected bank.
func (u *MemoryUnit) ramBankRead(addr uint16) uint8 {
	return u.ram.Read(u.bankOffset() | addr)
}

// ramBankWrite serves $4000-$7FFF writes in 128K mode to the selected bank.
func (u *MemoryUnit) ramBankWrite(addr uint16, value uint8) {
	u.ram.Write(u.bankOffset()|addr, value)
}

// bankOffset returns the physical offset of the active 128K bank.
// Bank 0: $4000-$7FFF maps to physical $4000-$7FFF (offset 0).
// Bank 1: $4000-$7FFF maps to physical $C000-$FFFF (offset $8000).
func (u *MemoryUnit) bankOffset() uint16 {
	return uint16(u.currentBank&1) << 15
}

// Set128K enables or disables the 128K memory model and rebuilds the
// routing when the value changes.
func (u *MemoryUnit) Set128K(enable bool) {
	if u.is128K == enable {
		return
	}
	u.is128K = enable
	u.rebuildRouting()
}

// Is128K reports whether the 128K memory model is enabled.
func (u *MemoryUnit) Is128K() bool {
	return u.is128K
}

// SetBank selects the active RAM bank in 128K mode (0 or 1).
func (u *MemoryUnit) SetBank(bank uint8) {
	u.currentBank = bank & 1
}

// GetBank returns the active RAM bank in 128K mode.
func (u *MemoryUnit) GetBank() uint8 {
	return u.currentBank & 1
}

// bitmapAddress calcola l'indirizzo VRAM per il byte bitmap della colonna specificata.
// formula: 0x4000 | ((y&0xC0)<<5) | ((y&0x07)<<8) | ((y&0x38)<<2) | col
func (u *MemoryUnit) bitmapAddress(y uint16, col uint16) uint16 {
	return 0x4000 | ((y & 0xC0) << 5) | ((y & 0x07) << 8) | ((y & 0x38) << 2) | col
}

// attributeAddress calcola l'indirizzo VRAM per il byte attributi della colonna specificata.
// formula: 0x5800 | ((y>>3)<<5) | col
func (u *MemoryUnit) attributeAddress(y uint16, col uint16) uint16 {
	return 0x5800 | ((y >> 3) << 5) | col
}

// ReadBitmap reads the VRAM bitmap byte of (y, col) for the video fetch.
func (u *MemoryUnit) ReadBitmap(y uint16, col uint16) uint8 {
	return u.Read(u.bitmapAddress(y, col))
}

// ReadAttribute reads the VRAM attribute byte of (y, col) for the video fetch.
func (u *MemoryUnit) ReadAttribute(y uint16, col uint16) uint8 {
	return u.Read(u.attributeAddress(y, col))
}

// Read performs a memory read through the routing tables. The memory unit
// has no notion of contention: the stall is requested by the ULA (ULA.Read)
// before delegating here, while ULA.ReadDirect and the video fetch call it
// directly.
func (u *MemoryUnit) Read(addr uint16) uint8 {
	return u.memRead[addr>>14](addr)
}

// Write performs a memory write through the routing tables, then dispatches
// any registered write triggers for the address (CPU write path).
func (u *MemoryUnit) Write(addr uint16, value uint8) {
	u.memWrite[addr>>14](addr, value)
	if u.memWriteHasTriggers {
		u.wTriggers.Exec(addr, value)
	}
}

// WriteDirect performs a memory write through the routing tables without
// dispatching write triggers (debugger / loader path).
func (u *MemoryUnit) WriteDirect(addr uint16, value uint8) {
	u.memWrite[addr>>14](addr, value)
}

// SetWriteTrigger registers a write callback for the given address.
func (u *MemoryUnit) SetWriteTrigger(addr uint16, trigger func(uint8)) {
	if trigger == nil {
		return
	}
	u.wTriggers.Add(addr, trigger)
	u.memWriteHasTriggers = true
}

// RemoveRamTrigger removes every callback registered for the given address.
func (u *MemoryUnit) RemoveRamTrigger(addr uint16) {
	u.wTriggers.RemoveByAddress(addr)
	u.memWriteHasTriggers = u.wTriggers.Len() > 0
}
