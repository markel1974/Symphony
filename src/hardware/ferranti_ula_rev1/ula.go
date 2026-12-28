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
//     (see video.go); the contention loop itself lives in the T-state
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
	// memWriteHasTriggers is set when any write path may dispatch to
	// registered write triggers (checked once per write, outside the loop).
	memWriteHasTriggers bool

	// Configuration
	is128K      bool
	romCS       bool
	boardIssue  uint8 // 2, 3 or 4 (port $1F bit 6 EAR source)
	earlyTiming bool
	currentBank uint8 // 128K: active RAM bank (0 or 1)

	// Keyboard: 8 rows of 5 bits (active low, default 0x1F = all released).
	keyRows [8]uint8
	// keyScanLUT: 256 entries indexed by (portHiByte & 0xFF); each entry
	// holds the 5 keyboard bits that are currently pulled low.
	keyScanLUT [256]uint8
	// earFeedbackLUT[issue][port>>8][mic] — precomputed per board issue:
	//   Issue 2: bit 6 set when ear AND mic.
	//   Issue 3/4: bit 6 set when ear OR tapeIn (mic-independent).
	earFeedbackLUT [3][256][2]uint8

	// FloatingBusByte: open-bus value returned by undriven reads.
	floatingBusByte uint8

	// Port state (written via $FE)
	borderColor uint8 // 3-bit border color
	micInput    uint8 // microphone input level (bit 3 of $FE write)
	earInput    uint8 // ear input level (bit 4 of $FE write)
	tapeIn      uint8 // tape input level (SetTapeIn)

	// Audio: 1-bit beeper, 4-level DAC. audioDAC is kept for inspection;
	// the actual level is recomputed in Emulate() from (ear, mic, tapeIn).
	audioDAC [8]float32
	// audioAcc accumulates the decimated fractional residue.
	audioAcc   float32
	audioCount int
	// audioBuffer holds up to one output chunk (882 samples = 20 ms @44.1k).
	audioBuffer [882]float32
	audioFill   int

	// Video (see video.go)
	raster *rasterBeam

	// T-state counter (used by timing in Fase 6)
	tStateCount uint32
	frameCount  uint32

	// Fase 6: timing and contention engines
	timing      *TimingUnit
	contention  *ContentionUnit
	flashActive bool // true when the flash bit inverts (frame >= 16)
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

	// Default keyboard: all rows released (active low)
	for i := range ula.keyRows {
		ula.keyRows[i] = 0x1F
	}

	// Fase 6: timing and contention engines
	ula.timing = newTimingUnit()
	ula.contention = newContentionUnit()

	ula.BaseComponent.Register(factory, parent, Identifier(), instance, ula, references.IdIFerrantiULA(ula, label, instance))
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

// Setup initializes the ULA.
func (u *ULA) Setup() error {
	u.rebuildRouting()
	u.rebuildKeyScanLUT()
	u.rebuildEarFeedbackLUT()
	u.raster = newRasterBeam(u)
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
	for i := range u.keyRows {
		u.keyRows[i] = 0x1F
	}
	u.rebuildKeyScanLUT()
	u.borderColor = 0
	u.micInput = 0
	u.earInput = 0
	u.tapeIn = 0
	u.rebuildEarFeedbackLUT()
	u.updateAudioDAC()
	u.audioAcc = 0
	u.audioCount = 0
	u.audioFill = 0
	u.irqPending = false
	u.tStateCount = 0
	u.frameCount = 0
	u.flashActive = false
	// Timing: realign vc/hcT/fc at origin and clear stalls.
	u.timing.reset()
	u.timing.frameCount = 0
	u.contention.updateRow(0)
	if u.socket != nil {
		u.socket.IRQClear()
	}
	if u.raster != nil {
		u.raster.Reset()
	}
}

// WarmReset performs a warm reset (keeps configuration and timing counters
// in place, clears volatile state and pending stalls — design.md §9.2).
func (u *ULA) WarmReset() {
	u.irqPending = false
	u.timing.warmReset()
	if u.raster != nil {
		u.raster.Reset()
	}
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

// ReadDirect performs an uncached read bypassing contention (used by the
// Z80 bus in Fase 7 for direct memory access).
func (u *ULA) ReadDirect(addr uint16) uint8 {
	return u.memRead[addr>>14](addr)
}

// WriteDirect performs an uncached write bypassing contention.
func (u *ULA) WriteDirect(addr uint16, value uint8) {
	u.memWrite[addr>>14](addr, value)
}

// Read performs a memory read through the ULA routing tables, requesting
// the memory contention stall for the current T-state (design.md §5.4).
// ReadDirect bypasses contention and is used by the Z80 bus for direct
// memory access.
func (u *ULA) Read(addr uint16) uint8 {
	// Contention stall request: hcT/vc are frozen while a stall is pending,
	// so the current values are stable across the access.
	u.timing.requestStall(u.contention.MemDelay(u.timing.hcT))
	return u.memRead[addr>>14](addr)
}

// Write performs a memory write through the ULA routing tables (with
// contention stall), then dispatches any registered write triggers for the
// address. WriteDirect bypasses contention.
func (u *ULA) Write(addr uint16, value uint8) {
	u.timing.requestStall(u.contention.MemDelay(u.timing.hcT))
	u.memWrite[addr>>14](addr, value)
	if u.memWriteHasTriggers && u.wTriggers.Len() > 0 {
		u.wTriggers.Exec(addr, value)
	}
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
		result |= u.earFeedbackLUT[issueIdx-2][hi][u.micInput]
		// Keyboard matrix: AND of selected rows.
		result |= u.keyScanLUT[hi]
		return result
	}
	// Odd port: external IO first, floating bus otherwise.
	if u.extIO != nil {
		if v, ok := u.extIO.IORead(port); ok {
			return v
		}
	}
	return u.floatingBusByte
}

// WritePort writes a byte to I/O ports.
func (u *ULA) WritePort(port uint16, value uint8) {
	lo := uint8(port)
	if lo&1 == 0 {
		// Even port ($FE): border color + mic + ear.
		u.borderColor = value & 0x07
		u.micInput = (value >> 3) & 1
		u.earInput = (value >> 4) & 1
		u.updateAudioDAC()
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
	u.timing.requestStall(u.contention.IODelay(PortMode(port), u.timing.hcT))
	return u.ReadPort(port)
}

// Out writes a byte to an I/O port (Z80 OUT instruction path), with the
// same I/O contention rules as In.
func (u *ULA) Out(port uint16, value uint8) {
	u.timing.requestStall(u.contention.IODelay(PortMode(port), u.timing.hcT))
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
	return t.stallPending || t.stallRemain > 0
}

// IsIRQActive reports whether an interrupt is currently asserted.
func (u *ULA) IsIRQActive() bool {
	return u.irqPending
}

// SetKeyRow updates one keyboard row (active low).
func (u *ULA) SetKeyRow(row uint8, value uint8) {
	if row > 7 {
		return
	}
	u.keyRows[row] = value & 0x1F
	u.rebuildKeyScanLUT()
}

// SetKey sets a whole keyboard row according to the IFerrantiULA interface
// (keyIndex selects a row 0..7; pressed drives all 5 bits low).
func (u *ULA) SetKey(keyIndex uint8, pressed bool) {
	if keyIndex > 7 {
		return
	}
	if pressed {
		u.keyRows[keyIndex] = 0x00
	} else {
		u.keyRows[keyIndex] = 0x1F
	}
	u.rebuildKeyScanLUT()
}

// SetMatrixKey sets/clears a single key in the matrix (active low: 0 = pressed).
func (u *ULA) SetMatrixKey(row uint8, col uint8, pressed bool) {
	if row > 7 || col > 4 {
		return
	}
	bit := uint8(1) << col
	if pressed {
		u.keyRows[row] &^= bit
	} else {
		u.keyRows[row] |= bit
	}
	u.rebuildKeyScanLUT()
}

// GetKeyRows returns a copy of the keyboard matrix state.
func (u *ULA) GetKeyRows() [8]uint8 {
	return u.keyRows
}

// rebuildKeyScanLUT recomputes the 256-entry keyboard scan LUT.
//
// For each possible high byte of the port address, the LUT holds the AND of
// every row whose select bit is low (rows are active low):
//
//	lut[hi] = AND{ keyRows[i] : (hi >> i) & 1 == 0, i in 0..7 }
func (u *ULA) rebuildKeyScanLUT() {
	for hi := 0; hi < 256; hi++ {
		v := uint8(0x1F)
		for i := 0; i < 8; i++ {
			if (hi>>uint(i))&1 == 0 {
				v &= u.keyRows[i]
			}
		}
		u.keyScanLUT[hi] = v
	}
}

// rebuildEarFeedbackLUT recomputes the EAR feedback LUT for all board
// issues, ports and mic states:
//
//	Issue 2: EAR bit (6) = ear AND mic
//	Issue 3/4: EAR bit (6) = ear OR tapeIn  (mic-independent)
func (u *ULA) rebuildEarFeedbackLUT() {
	for issue := 0; issue < 3; issue++ {
		for hi := 0; hi < 256; hi++ {
			for mic := 0; mic < 2; mic++ {
				var earBit uint8
				switch issue {
				case 0: // Issue 2
					if u.earInput == 1 && mic == 1 {
						earBit = 0x40
					}
				default: // Issue 3 / 4
					if u.earInput == 1 || u.tapeIn == 1 {
						earBit = 0x40
					}
				}
				u.earFeedbackLUT[issue][hi][mic] = earBit
			}
		}
	}
}

// SetTapeIn sets the tape input level (logical level: 1 = tape signal present).
func (u *ULA) SetTapeIn(value uint8) {
	u.tapeIn = value & 1
	u.rebuildEarFeedbackLUT()
	u.updateAudioDAC()
}

// GetTapeIn returns the current tape input level.
func (u *ULA) GetTapeIn() uint8 {
	return u.tapeIn
}

// SetFloatingBusByte sets the value returned by undriven reads.
func (u *ULA) SetFloatingBusByte(value uint8) {
	u.floatingBusByte = value
}

// SetBoardIssue sets the ULA board revision (2, 3 or 4) which changes the
// EAR feedback behaviour.
func (u *ULA) SetBoardIssue(issue uint8) {
	u.boardIssue = issue
	u.rebuildEarFeedbackLUT()
}

// SetEarlyTiming selects Early (true) or Late (false) /INT generation.
func (u *ULA) SetEarlyTiming(early bool) {
	u.earlyTiming = early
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

// ---------------------------------------------------------------------------
// Beeper audio (1-bit DAC, 4 levels)
// ---------------------------------------------------------------------------

// updateAudioDAC recomputes the DAC level from (ear, mic, tapeIn) and
// pushes any pending audio chunk to the renderer.
func (u *ULA) updateAudioDAC() {
	idx := 0
	if u.earInput == 1 {
		idx |= 1
	}
	if u.micInput == 1 {
		idx |= 2
	}
	if u.tapeIn == 1 {
		idx |= 4
	}
	// 4-level DAC mapping (per design.md §4.7):
	//   none high:    0.0 (silence)
	//   one high:     +0.33
	//   two high:     +0.66
	//   three high:   +1.0
	switch idx {
	case 0:
		u.audioDAC[0] = 0.0
	case 1, 2, 4:
		u.audioDAC[idx&7] = 0.33
	case 3, 5, 6:
		u.audioDAC[idx&7] = 0.66
	default:
		u.audioDAC[7] = 1.0
	}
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
	u.tStateCount++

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
		if u.socket != nil {
			u.socket.IRQTrigger()
		}
		u.vBlankPending = true
	}
	if t.intShouldEnd(t.hcT) {
		t.intActive = false
		if u.socket != nil {
			u.socket.IRQClear()
		}
	}

	// 3. CPU stall notification -------------------------------------
	// The board master loop gates the Z80 clock with IsCPUClockStopped();
	// the socket edge notifies any direct listener (e.g. test harness).
	if stallActive != t.cpuStalled {
		t.cpuStalled = stallActive
		if u.socket != nil {
			u.socket.CPUStall(stallActive)
		}
	}

	// 4. NZB slot dispatch: Fase 7 hook (currLinePhases) ------------

	// 5. audio accumulate -------------------------------------------
	u.accumulateAudio()

	// 6. counter advance (never frozen — ULA keeps running) ---------
	t.hcT++
	if t.hcT >= hcMax {
		t.hcT = 0
		t.vc++
		if t.vc >= vcMax {
			t.vc = 0
			t.fc = (t.fc + 1) & 31
			t.frameCount++
			u.frameCount = t.frameCount
			// Flash inverts every 16 frames (design.md §5):
			// frames 0-15 => phase 0 (inactive), 16-31 => phase 1
			// (active), 32-47 => phase 0, ...
			u.flashActive = ((t.frameCount / flashPeriod) % 2) == 1
			// VBlank notification once per frame.
			if u.vBlankPending {
				u.vBlankPending = false
				if u.socket != nil {
					u.socket.VBlank()
				}
			}
		}
		// Per-line state: contention rows follow vc.
		u.contention.updateRow(t.vc)
	}
}

// accumulateAudio performs the fractional decimation of the T-rate square
// wave into 44.1 kHz samples (box-averaging). Every 882 samples (20 ms) a
// chunk is pushed to IAudioRender.Write.
func (u *ULA) accumulateAudio() {
	// Current DAC level for this T-state.
	level := u.audioDAC[0]
	if u.earInput == 1 {
		level += 0.33
	}
	if u.micInput == 1 {
		level += 0.33
	}
	if u.tapeIn == 1 {
		level += 0.34
	}

	u.audioAcc += level
	u.audioCount++
	if u.audioCount >= 79 {
		u.audioBuffer[u.audioFill] = u.audioAcc / float32(u.audioCount)
		u.audioFill++
		u.audioAcc = 0
		u.audioCount = 0
		if u.audioFill >= 882 {
			u.flushAudio()
		}
	}
}

// flushAudio pushes the accumulated audio chunk to the renderer.
func (u *ULA) flushAudio() {
	if u.audioFill > 0 {
		if u.BaseComponent != nil {
			player := u.GetFactory().GetIAudioRender()
			if player != nil {
				buf := u.audioBuffer[:u.audioFill]
				player.Write(&buf, len(buf))
			}
		}
	}
	u.audioFill = 0
}
