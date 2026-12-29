package ferranti_ula_rev1

import (
	"log"

	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// ULA implements the Ferranti ULA (6C001E-7) emulator.
//
// Architecture: Paradigma PLA + NZB.
//   - NZB (Next Zone Bus) memory routing: reads/writes to ROM/RAM are
//     dispatched through a per-bank table (memRead/memWrite) rebuilt only
//     when the configuration (ROMCS, 128K mode) changes — no branch inside
//     the hot path.
//   - Contention: contended RAM reads are detected by the raster engine
//     (see raster_beam.go); the contention loop itself lives in the T-state
//     machine (Fase 6).
//   - 128K mode: bank switching is driven by the Z80 bus (Fase 7); the
//     ULA exposes SetBank and reports the active bank to the RAM driver.
type ULA struct {
	*component.BaseComponent
	extIO      references.IFerrantiULAExternalIO
	video      *VideoUnit
	audio      *AudioUnit
	keyboard   *KeyboardUnit
	timing     *TimingUnit
	contention *ContentionUnit
	memory     *MemoryUnit
	details    string
}

// NewULA creates a new ULA instance with default configuration.
func NewULA(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *ULA {
	ula := &ULA{
		BaseComponent: component.NewBaseComponent(),
	}
	const is128K = false
	ula.BaseComponent.Register(factory, parent, Identifier(), instance, ula, references.IdIFerrantiULA(ula, label, instance))
	display := ula.GetFactory().GetIDisplayBuffer()
	player := ula.GetFactory().GetIAudioRender()

	ula.memory = NewMemoryUnit(is128K)
	ula.timing = NewTimingUnit()
	ula.contention = NewContentionUnit(ula.timing)
	ula.video = NewVideoUnit(ula.memory, ula.timing, display)
	ula.audio = NewAudioUnit(player)
	ula.keyboard = NewKeyboardUnit()

	mode := "48K"
	if is128K {
		mode = "128K"
	}
	ula.details = "Ferranti ULA 6C001E-7 (" + mode + ")"

	return ula
}

// Setup initializes the ULA.
func (u *ULA) Setup() error {
	if err := u.memory.Setup(); err != nil {
		return err
	}
	if err := u.timing.Setup(); err != nil {
		return err
	}
	if err := u.contention.Setup(); err != nil {
		return err
	}
	if err := u.video.Setup(); err != nil {
		return err
	}
	if err := u.audio.Setup(); err != nil {
		return err
	}
	if err := u.keyboard.Setup(); err != nil {
		return err
	}
	log.Printf("[ULA] Setup complete: %s", u.String())
	return nil
}

// Bind connects the ULA to its socket. Every socket notification is
// time-driven (/INT, CPU stall, VBlank), so the timing unit owns it.
func (u *ULA) Bind(socket references.IFerrantiULASocket) error {
	u.timing.Bind(socket)
	return nil
}

// Connect completes the component connection phase (no-op for the ULA).
func (u *ULA) Connect() error {
	return nil
}

// Internal reports that the ULA is an internal component.
func (u *ULA) Internal() bool {
	return false
}

// EmulationRequired reports that the ULA requires emulation each T-state.
func (u *ULA) EmulationRequired() bool {
	return true
}

// Reset performs a cold (power-on) reset: keyboard released, port state
// cleared, interrupts inactive, timing counters realigned on the /INT origin
// (vc=248, hcT=0 Late / 1 Early) so the first Emulate() is tFrame = 0
// (design.md §4.4, D5).
func (u *ULA) Reset() {
	u.keyboard.Reset()
	u.audio.Reset()
	u.timing.Reset() // realign on the /INT origin, release stall and /INT
	u.video.Reset()  // after timing: selects the border row for the new vc
}

// String returns a human-readable description of the ULA instance.
func (u *ULA) String() string {
	return u.details
}

func (u *ULA) SetROMCS(active bool) {
	u.memory.SetROMCS(active)
}

// SetTapeIn sets the tape input level and updates audio and EAR feedback state.
func (u *ULA) SetTapeIn(value uint8) {
	u.audio.SetTapeIn(value)
}

// SetKeyRow updates a keyboard row with the given active-low 5-bit value.
func (u *ULA) SetKeyRow(row uint8, value uint8) {
	u.keyboard.SetKeyRow(row, value)
}

// SetKey sets the keyboard row selected by keyIndex to pressed or released.
func (u *ULA) SetKey(keyIndex uint8, pressed bool) {
	u.keyboard.SetKey(keyIndex, pressed)
}

// SetBank selects the active RAM bank in 128K mode (0 or 1).
func (u *ULA) SetBank(bank uint8) {
	u.memory.SetBank(bank)
}

// Set128K enables or disables the 128K memory model (rebuilds the routing).
func (u *ULA) Set128K(enable bool) {
	u.memory.Set128K(enable)
}

// ReadDirect performs a memory read without contention (direct access).
func (u *ULA) ReadDirect(addr uint16) uint8 {
	return u.memory.Read(addr)
}

// WriteDirect performs a memory write without contention and without
// dispatching write triggers (direct access).
func (u *ULA) WriteDirect(addr uint16, value uint8) {
	u.memory.WriteDirect(addr, value)
}

// WarmReset performs a warm reset (design.md §4.4): the real chip has no
// /RESET pin, so hcT/vc/fc, the video latches in flight, the border and the
// /INT line keep running; only the CPU stall is cleared (CLKCPU released).
func (u *ULA) WarmReset() {
	u.timing.WarmReset()
}

// Read performs a memory read through the ULA routing tables, requesting
// the memory contention stall for the current T-state (design.md §5.4).
// Contention applies only to the $4000-$7FFF RAM region: in 128K mode the
// physical bank behind that window may be either bank (depending on the
// paging model the board implements), so the contention decision is based on
// the physical RAM location actually accessed, not on the bank selector.
// ReadDirect bypasses contention and is used by the Z80 bus for direct
// memory access.
func (u *ULA) Read(addr uint16) uint8 {
	u.requestMemContention(addr)
	return u.memory.Read(addr)
}

// Write performs a memory write through the ULA routing tables (with
// contention stall), then dispatches any registered write triggers for the
// address. WriteDirect bypasses contention.
func (u *ULA) Write(addr uint16, value uint8) {
	u.requestMemContention(addr)
	u.memory.Write(addr, value)
}

// requestMemContention queues the memory contention stall for the given
// access. Contention applies to the $4000-$7FFF window only: the ULA steals
// T-states while it fetches video from the RAM bank mapped there. The
// decision uses the physical address routed through the dispatch tables
// (ramRead/ramWrite) so the current bank mapping is the single source of
// truth; no separate bank-model inference is made here.
func (u *ULA) requestMemContention(addr uint16) {
	if (addr & 0xC000) != 0x4000 {
		return // ROM, I/O, or $8000+ : never contended.
	}
	u.timing.RequestStall(u.contention.MemDelay())
}

// SetWriteTrigger registers a write callback for the given address.
func (u *ULA) SetWriteTrigger(addr uint16, trigger func(uint8)) {
	u.memory.SetWriteTrigger(addr, trigger)
}

// RemoveRamTrigger removes every callback registered for the given address.
func (u *ULA) RemoveRamTrigger(addr uint16) {
	u.memory.RemoveRamTrigger(addr)
}

// ReadPort reads a byte from I/O ports.
//
// Port decoding (active-low, 16-bit address space):
//   - $00xx (bit 0 of port low byte = 0): even port — keyboard read + EAR
//     feedback + microphone input + floating bus.
//   - $01xx (odd): external I/O (DivIDE, Multiface, ...) or floating bus.
func (u *ULA) ReadPort(port uint16) uint8 {
	lo := uint8(port)
	hi := uint8(port >> 8)
	if lo&1 == 0 {
		// Even port ($FE and friends): keyboard matrix + EAR + MIC.
		result := uint8(0xA0) // bits 7 and 5 always read high
		result |= u.audio.GetEarFeedback()
		result |= u.keyboard.GetScanKey(hi)
		return result
	}
	// Odd port: external IO first, floating bus otherwise.
	if u.extIO != nil {
		if v, ok := u.extIO.IORead(port); ok {
			return v
		}
	}
	// Floating bus: sequencer-driven value for current T-state (design.md §5.3).
	// Phase is hcT & 7; GetFloatingBus returns the VRAM byte just fetched
	// during the fetch window (hcT 0..127), or 0xFF in tail/border/HSync.
	hcT := u.timing.GetHCT()
	return u.video.GetFloatingBus(hcT, hcT&7)
}

// WritePort writes a byte to I/O ports.
func (u *ULA) WritePort(port uint16, value uint8) {
	lo := uint8(port)
	if (lo & 1) == 0 {
		// Even port ($FE): border color + mic + ear.
		u.video.SetBorderColor(value)
		u.audio.SetMicEarIn(value)
		return
	}
	// Odd port: external IO first.
	if u.extIO != nil {
		if u.extIO.IOWrite(port, value) {
			return
		}
	}
	// Writes to $FF with no external device: no effect.
}

// In reads a byte from an I/O port (Z80 IN instruction path), with I/O
// contention on even ports in the $4000-$7FFF range (design.md §5.4).
func (u *ULA) In(port uint16) uint8 {
	u.timing.RequestStall(u.contention.IODelay(PortMode(port)))
	return u.ReadPort(port)
}

// Out writes a byte to an I/O port (Z80 OUT instruction path), with the
// same I/O contention rules as In.
func (u *ULA) Out(port uint16, value uint8) {
	u.timing.RequestStall(u.contention.IODelay(PortMode(port)))
	u.WritePort(port, value)
}

// InterruptAcknowledge returns the interrupt vector for the given opcode.
func (u *ULA) InterruptAcknowledge(vector uint16) uint8 {
	return 0xFF // no daisy-chained interrupt devices on the ULA
}

// IsCPUClockStopped reports whether the CPU clock is currently stopped by
// a pending contention stall (master loop gating: while true the Z80 must
// not be clocked).
func (u *ULA) IsCPUClockStopped() bool {
	return u.timing.IsCPUClockStopped()
}

// IsIRQActive reports whether /INT is currently asserted: true only during
// the 32-T-state pulse (design.md §5.1/§5.6). A CPU that keeps interrupts
// disabled past the pulse misses the interrupt, as on the real machine.
func (u *ULA) IsIRQActive() bool {
	return u.timing.IsIRQActive()
}

// SetFloatingBusByte sets the value returned by undriven reads.
func (u *ULA) SetFloatingBusByte(value uint8) {
	u.memory.SetFloatingBusByte(value)
}

// SetBoardIssue sets the ULA board revision (2, 3 or 4) which changes the EAR feedback behavior.
func (u *ULA) SetBoardIssue(issue uint8) {
	u.audio.SetBoardIssue(issue)
}

// SetEarlyTiming selects Early (true) or Late (false) /INT generation.
func (u *ULA) SetEarlyTiming(early bool) {
	u.timing.SetEarlyTiming(early)
}

// SetRAM connects the RAM device.
func (u *ULA) SetRAM(ram references.IFerrantiULARam) {
	u.memory.SetRAM(ram)
}

// SetROM connects the ROM device.
func (u *ULA) SetROM(rom references.IFerrantiULARom) {
	u.memory.SetROM(rom)
}

// SetExternalIO connects the external I/O device (DivIDE, Multiface, ...).
func (u *ULA) SetExternalIO(extIO references.IFerrantiULAExternalIO) {
	u.extIO = extIO
}

// Emulate advances the ULA by one T-state (3.5 MHz clock).
//
// Event order per design.md §5.5:
//  1. timing: stall countdown, /INT edges, CPU stall edge (BeginTState)
//  2. video slot: fetch + pixel/border emission, line commit at hcT 155
//  3. audio accumulate
//  4. timing: counter advance (Advance, VBlank at the frame wrap), then the
//     per-line state of the other units follows the new vc
//
// The ULA keeps running during CPU stalls: only the CPU clock is gated by
// IsCPUClockStopped() in the board master loop.
func (u *ULA) Emulate() {
	t := u.timing
	t.BeginTState()

	hcT := t.GetHCT()
	if t.IsVisibleLine() {
		u.video.FetchPhase(hcT&7, hcT>>3) // phase in the micro-cycle, block
	}
	u.video.EmitBorder(hcT)
	if hcT == commitHC {
		u.video.CommitLine() // vc→framebuffer row mapping lives in CommitLine
	}

	u.audio.AccumulateAudio()

	newLine, newFrame := t.Advance()
	if newFrame {
		u.video.NewFrame()
	}
	if newLine {
		u.video.UpdateLine()
	}
}
