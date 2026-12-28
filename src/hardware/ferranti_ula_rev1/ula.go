package ferranti_ula_rev1

import (
	"log"

	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// itoa is a tiny local integer-to-string helper.
func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [4]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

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

	// Socket interface
	socket references.IFerrantiULASocket

	// Memory
	ram       references.IFerrantiULARam
	rom       references.IFerrantiULARom
	extIO     references.IFerrantiULAExternalIO
	wTriggers *WriteTriggers

	// NZB routing tables (rebuilt only on configuration change)
	memRead  [4]func(uint16) uint8
	memWrite [4]func(uint16, uint8)

	// readHook, when non-nil, observes every memory read performed through
	// Read/ReadDirect (addr, value). Nil by default: production leaves it
	// untouched; tests install it to record VRAM fetches (the video
	// sequencer tags kind via VideoUnit.SetReadKind).
	readHook func(addr uint16, value uint8)
	// memWriteHasTriggers is set when any write path may dispatch to
	// registered write triggers (checked once per write, outside the loop).
	memWriteHasTriggers bool

	// Configuration
	is128K      bool
	romCS       bool
	boardIssue  uint8 // 2, 3 or 4 (port $1F bit 6 EAR source)
	earlyTiming bool
	currentBank uint8 // 128K: active RAM bank (0 or 1)

	// earFeedbackLUT[issue][port>>8][mic] — precomputed per board issue:
	//   Issue 2: bit 6 set when ear AND mic.
	//   Issue 3/4: bit 6 set when ear OR tapeIn (mic-independent).
	//earFeedbackLUT [3][256][2]uint8

	// FloatingBusByte: open-bus value returned by undriven reads.
	floatingBusByte uint8

	// Video (see raster_beam.go)
	raster       *RasterBeam
	videoUnit    *VideoUnit // Fetch sequencer 8-T-state (design.md §5.3)
	audioUnit    *AudioUnit
	keyboardUnit *KeyboardUnit

	// T-state counter (used by timing in Fase 6)
	//tStateCount uint32
	//frameCount uint32

	// Fase 6: timing and contention engines
	timing     *TimingUnit
	contention *ContentionUnit

	// vBlankPending is set when the /INT pulse starts; the socket's
	// VBlank() fires once per frame at the vc wrap.
	vBlankPending bool

	// IRQ state
	irqPending bool
}

// NewULA creates a new ULA instance with default configuration.
func NewULA(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *ULA {
	ula := &ULA{
		BaseComponent:   component.NewBaseComponent(),
		wTriggers:       NewWriteTriggers(),
		boardIssue:      4,
		earlyTiming:     false, // Late timing (default)
		is128K:          false, // 48K default
		romCS:           true,  // ROM chip enabled by default
		floatingBusByte: 0xFF,
	}

	// Register first so GetFactory() is valid for the rest of the
	// constructor (VIC pattern: Register before any GetFactory use).
	ula.BaseComponent.Register(factory, parent, Identifier(), instance, ula, references.IdIFerrantiULA(ula, label, instance))

	player := ula.GetFactory().GetIAudioRender()

	// Fase 6: timing and contention engines
	ula.timing = NewTimingUnit()
	ula.contention = newContentionUnit()
	// Raster beam before videoUnit: NewVideoUnit stores the raster and the
	// pipeline commits through raster.SetArray, so it must be valid. The
	// display buffer comes from the factory (VIC pattern) so it is never nil.
	ula.raster = NewRasterBeam(ula.GetFactory().GetIDisplayBuffer())
	ula.videoUnit = NewVideoUnit(ula, ula.timing, ula.raster)
	ula.audioUnit = NewAudioUnit(player)
	ula.keyboardUnit = NewKeyboardUnit()

	return ula
}

// String returns a human-readable description of the ULA instance.
func (u *ULA) String() string {
	mode := "48K"
	if u.is128K {
		mode = "128K"
	}
	timing := "Late"
	if u.earlyTiming {
		timing = "Early"
	}
	return "Ferranti ULA 6C001E-7 (" + mode + " " + timing + ", Issue " + itoa(int(u.boardIssue)) + ")"
}

// Setup initializes the ULA.
func (u *ULA) Setup() error {
	u.rebuildRouting()
	u.keyboardUnit.RebuildKeyScanLUT()
	u.audioUnit.RebuildEarFeedback()

	log.Printf("[ULA] Setup complete: %s", u.String())
	return nil
}

// Bind connects the ULA to its socket.
func (u *ULA) Bind(socket references.IFerrantiULASocket) error {
	u.socket = socket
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

// Reset performs a cold reset: keyboard released, port state cleared,
// interrupts inactive, timing counters realigned at origin (design.md §4.4).
func (u *ULA) Reset() {
	u.keyboardUnit.Reset()
	u.audioUnit.Reset()
	u.irqPending = false
	// Timing: realign vc/hcT/fc at origin and clear stalls (notify socket if CPU was stalled).
	u.timing.resetWithStallClear(u.socket)
	u.timing.frameCount = 0

	u.contention.updateRow(0)
	u.socket.IRQClear()
	u.raster.Reset()
	u.videoUnit.Reset()

}

// SetTapeIn sets the tape input level and updates audio and EAR feedback state.
func (u *ULA) SetTapeIn(value uint8) {
	u.audioUnit.SetTapeIn(value)
}

// SetKeyRow updates a keyboard row with the given active-low 5-bit value.
func (u *ULA) SetKeyRow(row uint8, value uint8) {
	u.keyboardUnit.SetKeyRow(row, value)
}

// SetKey sets the keyboard row selected by keyIndex to pressed or released.
func (u *ULA) SetKey(keyIndex uint8, pressed bool) {
	u.keyboardUnit.SetKey(keyIndex, pressed)
}

// WarmReset performs a warm reset (keeps configuration and timing counters
// in place, clears volatile state and pending stalls — design.md §9.2).
func (u *ULA) WarmReset() {
	u.irqPending = false
	u.timing.warmResetWithStallClear(u.socket)
	u.raster.Reset()
	u.videoUnit.Reset()
}

// ---------------------------------------------------------------------------
// NZB memory routing
// ---------------------------------------------------------------------------

// rebuildRouting recompiles the memRead/memWrite dispatch tables. Called on
// construction and whenever ROMCS/128K configuration changes.
func (u *ULA) rebuildRouting() {
	for i := range u.memRead {
		u.memRead[i] = u.ramRead
		u.memWrite[i] = u.ramWrite
	}
	// Bank 0 ($0000-$3FFF): ROM when selected, floating bus otherwise.
	u.memRead[0] = u.romRead
	u.memWrite[0] = u.romWrite
	u.memWriteHasTriggers = false
}

// SetROMCS enables/disables the ROM chip select. Triggers a routing rebuild
// only when the value actually changes (change detection).
func (u *ULA) SetROMCS(romCS bool) {
	if u.romCS == romCS {
		return
	}
	u.romCS = romCS
	u.rebuildRouting()
}

// romRead serves a read from bank 0: the ROM when selected, floating bus
// otherwise.
func (u *ULA) romRead(addr uint16) uint8 {
	if u.romCS && u.rom != nil {
		return u.rom.Read(addr)
	}
	return u.floatingBusByte
}

// romWrite sinks writes to the ROM region (the ROM is read-only).
func (u *ULA) romWrite(addr uint16, value uint8) {
	// Writes to the ROM region are ignored by the hardware.
}

// ramRead serves a read from the RAM banks. In 128K mode, addresses in
// $4000-$7FFF are served from the currently selected bank.
func (u *ULA) ramRead(addr uint16) uint8 {
	if u.ram == nil {
		return u.floatingBusByte
	}
	if u.is128K && addr < 0x8000 && addr >= 0x4000 {
		return u.ram.Read(u.bankOffset() | addr)
	}
	return u.ram.Read(addr)
}

// ramWrite serves a write to the RAM banks.
func (u *ULA) ramWrite(addr uint16, value uint8) {
	if u.ram == nil {
		return
	}
	if u.is128K && addr < 0x8000 && addr >= 0x4000 {
		u.ram.Write(u.bankOffset()|addr, value)
		return
	}
	u.ram.Write(addr, value)
}

// bankOffset returns the physical offset of the active 128K bank.
// Bank 0: $4000-$7FFF maps to physical $4000-$7FFF (offset 0).
// Bank 1: $4000-$7FFF maps to physical $C000-$FFFF (offset $8000).
func (u *ULA) bankOffset() uint16 {
	return uint16(u.currentBank&1) << 15
}

// Set128K enables or disables the 128K memory model (7K010E-5 variant).
func (u *ULA) Set128K(enable bool) {
	u.is128K = enable
}

// Is128K reports whether the 128K memory model is enabled.
func (u *ULA) Is128K() bool {
	return u.is128K
}

// SetBank selects the active RAM bank in 128K mode (0 or 1).
func (u *ULA) SetBank(bank uint8) {
	u.currentBank = bank & 1
}

// GetBank returns the active RAM bank in 128K mode.
func (u *ULA) GetBank() uint8 {
	return u.currentBank & 1
}

// bitmapAddress calcola l'indirizzo VRAM per il byte bitmap della colonna specificata.
// formula: 0x4000 | ((y&0xC0)<<5) | ((y&0x07)<<8) | ((y&0x38)<<2) | col
func (u *ULA) bitmapAddress(y uint16, col uint16) uint16 {
	return 0x4000 | ((y & 0xC0) << 5) | ((y & 0x07) << 8) | ((y & 0x38) << 2) | col
}

// attributeAddress calcola l'indirizzo VRAM per il byte attributi della colonna specificata.
// formula: 0x5800 | ((y>>3)<<5) | col
func (u *ULA) attributeAddress(y uint16, col uint16) uint16 {
	return 0x5800 | ((y >> 3) << 5) | col
}

func (u *ULA) ReadDirectBitmap(y uint16, col uint16) uint8 {
	return u.ReadDirect(u.bitmapAddress(y, col))
}

func (u *ULA) ReadDirectAttribute(y uint16, col uint16) uint8 {
	return u.ReadDirect(u.attributeAddress(y, col))
}

// ReadDirect performs an uncached read bypassing contention (used by the
// Z80 bus in Fase 7 for direct memory access).
func (u *ULA) ReadDirect(addr uint16) uint8 {
	v := u.memRead[addr>>14](addr)
	if u.readHook != nil {
		u.readHook(addr, v)
	}
	return v
}

// WriteDirect performs an uncached write bypassing contention.
func (u *ULA) WriteDirect(addr uint16, value uint8) {
	u.memWrite[addr>>14](addr, value)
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
	v := u.memRead[addr>>14](addr)
	if u.readHook != nil {
		u.readHook(addr, v)
	}
	return v
}

// Write performs a memory write through the ULA routing tables (with
// contention stall), then dispatches any registered write triggers for the
// address. WriteDirect bypasses contention.
func (u *ULA) Write(addr uint16, value uint8) {
	u.requestMemContention(addr)
	u.memWrite[addr>>14](addr, value)
	if u.memWriteHasTriggers && u.wTriggers.Len() > 0 {
		u.wTriggers.Exec(addr, value)
	}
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
	u.timing.requestStall(u.contention.MemDelay(u.timing.hcT))
}

// SetWriteTrigger registers a write callback for the given address.
func (u *ULA) SetWriteTrigger(addr uint16, trigger func(uint8)) {
	if trigger == nil {
		return
	}
	u.wTriggers.Add(addr, trigger)
	u.memWriteHasTriggers = true
}

// RemoveRamTrigger removes every callback registered for the given address.
func (u *ULA) RemoveRamTrigger(addr uint16) {
	u.wTriggers.RemoveByAddress(addr)
}

// ---------------------------------------------------------------------------
// I/O port decoding ($FE keyboard/mic/ear, $FF floating bus / external IO)
// ---------------------------------------------------------------------------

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
		result := uint8(0xA0) // bits 7, 5 and 0 always read high
		// EAR feedback in bit 6 (board issue dependent, LUT-driven).
		// LUT index: issue 2 -> 0, issue 3 -> 1, issue 4 -> 2 (clamped).
		issueIdx := u.boardIssue
		if issueIdx < 2 {
			issueIdx = 2
		} else if issueIdx > 4 {
			issueIdx = 4
		}
		result |= u.audioUnit.GetEarFeedback(issueIdx-2, hi)
		// Keyboard matrix: AND of selected rows.
		result |= u.keyboardUnit.GetKeyScanLUT(hi)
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
	return u.videoUnit.GetFloatingBus(u.timing.hcT, u.timing.hcT&7)
}

// WritePort writes a byte to I/O ports.
func (u *ULA) WritePort(port uint16, value uint8) {
	lo := uint8(port)
	if lo&1 == 0 {
		// Even port ($FE): border color + mic + ear.
		u.videoUnit.SetBorderColor(value)
		u.audioUnit.SetMicEarIn(value)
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
	u.timing.requestStall(u.contention.IODelay(PortMode(port), u.timing.vc, u.timing.hcT))
	return u.ReadPort(port)
}

// Out writes a byte to an I/O port (Z80 OUT instruction path), with the
// same I/O contention rules as In.
func (u *ULA) Out(port uint16, value uint8) {
	u.timing.requestStall(u.contention.IODelay(PortMode(port), u.timing.vc, u.timing.hcT))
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
	t := u.timing
	return t.stallPending || t.stallRemain > 0 || t.cpuStalled
}

// IsIRQActive reports whether an interrupt is currently asserted.
func (u *ULA) IsIRQActive() bool {
	return u.irqPending
}

// SetFloatingBusByte sets the value returned by undriven reads.
func (u *ULA) SetFloatingBusByte(value uint8) {
	u.floatingBusByte = value
}

// SetBoardIssue sets the ULA board revision (2, 3 or 4) which changes the
// EAR feedback behaviour.
func (u *ULA) SetBoardIssue(issue uint8) {
	u.boardIssue = issue
	u.audioUnit.RebuildEarFeedback()
}

// SetEarlyTiming selects Early (true) or Late (false) /INT generation.
func (u *ULA) SetEarlyTiming(early bool) {
	u.earlyTiming = early
	u.timing.earlyTiming = early
}

// SetRAM connects the RAM device.
func (u *ULA) SetRAM(ram references.IFerrantiULARam) {
	u.ram = ram
}

// SetROM connects the ROM device.
func (u *ULA) SetROM(rom references.IFerrantiULARom) {
	u.rom = rom
}

// SetExternalIO connects the external I/O device (DivIDE, Multiface, ...).
func (u *ULA) SetExternalIO(extIO references.IFerrantiULAExternalIO) {
	u.extIO = extIO
}

// Emulate advances the ULA by one T-state (3.5 MHz clock).
//
// Event order per design.md §5.5:
//  1. stall countdown + /INT line management
//  2. NZB slot dispatch (currLinePhases[hcT]) — no-op in Fase 6, the Z80
//     drives memory accesses directly through Read/Write/In/Out
//  3. audio accumulate
//  4. counter advance (hcT/vc/fc) with per-line state updates on vc wrap
//
// Important: the ULA's raster engine, video fetches, audio generation, and
// /INT scheduling run independently of CPU stalls. When the CPU is stalled
// due to contention, the ULA continues advancing at 3.5 MHz; only the CPU
// clock is gated by IsCPUClockStopped() in the board master loop.
func (u *ULA) Emulate() {
	t := u.timing
	//u.tStateCount++

	// 1. stall countdown --------------------------------------------
	// The stall countdown runs first: a stall queued by the previous T-state
	// (memory/I-O contention) holds the CPU for stallRemain T-states.
	// The ULA counters, /INT, audio, and video all keep advancing — the
	// CPU is the one that waits (design.md §5.5).
	stallActive := t.stallStep()

	// 2. /INT line management ---------------------------------------
	// /INT is generated at (vc=248, hcT=intStart..intStart+31): asserted LOW
	// for 32 T-states (design.md §5.6). It runs even while stalled.
	if t.intShouldStart(t.vc, t.hcT) {
		t.intActive = true
		t.intEndHC = t.hcT + interruptWidth
		u.irqPending = true
		u.socket.IRQTrigger()
		u.vBlankPending = true
	}
	if t.intShouldEnd(t.hcT) {
		t.intActive = false
		u.socket.IRQClear()
	}

	// 3. CPU stall notification -------------------------------------
	// The board master loop gates the Z80 clock with IsCPUClockStopped();
	// the socket edge notifies any direct listener (e.g. test harness).
	if stallActive != t.cpuStalled {
		t.cpuStalled = stallActive
		u.socket.CPUStall(stallActive)
	}

	// 4. NZB slot dispatch: video fetch sequencer -------------------
	// La pipeline fetch 8-T-state (design.md §5.3) acquisisce bitmap e
	// attributi VRAM nei T-state corretti. Solo per linee visibili (vc < 192).
	// La finestra di fetch è hcT = 0..127: b = hcT>>3 vale 0..15 e il
	// sequencer scarta b >= 16 (coda hcT 128..131, bordo e HSync non fetch).
	// StartLine riempie il buffer con il bordo: va fatto per TUTTE le righe
	// (bordo incluso, vc >= visibleLines), altrimenti CommitLine pusha il
	// residuo della riga precedente.
	if t.hcT == 0 {
		u.videoUnit.StartLine()
	}
	if t.vc < visibleLines {
		b := t.hcT >> 3    // Blocco corrente
		phase := t.hcT & 7 // Fase nel microciclo (0..7)
		u.videoUnit.FetchPhase(phase, b)
	}

	// 5. audio accumulate -------------------------------------------
	u.audioUnit.AccumulateAudio()

	// 6. counter advance (never frozen — ULA keeps running) ---------
	t.hcT++
	if t.hcT >= hcMax {
		t.hcT = 0
		// Fine riga: committa il buffer (righe attive E bordo). Il mapping
		// vc→riga framebuffer vive in CommitLine, che legge t.vc prima
		// dell'incremento.
		u.videoUnit.CommitLine()
		t.vc++
		if t.vc >= vcMax {
			t.vc = 0
			t.fc = (t.fc + 1) & 31
			t.frameCount++
			//u.frameCount = t.frameCount
			// Flash inverts every 16 frames (design.md §5):
			// frames 0-15 => phase 0 (inactive), 16-31 => phase 1
			// (active), 32-47 => phase 0, ...
			u.videoUnit.SetFlashActive(((t.frameCount / flashPeriod) % 2) == 1)
			// VBlank notification once per frame.
			if u.vBlankPending {
				u.vBlankPending = false
				u.socket.VBlank()
			}
			// Nuovo frame: il contatore di riga del raster riparte da 0.
			u.raster.StartFrame()
		}
		// Per-line state: contention rows follow vc.
		u.contention.updateRow(t.vc)
	}
}
