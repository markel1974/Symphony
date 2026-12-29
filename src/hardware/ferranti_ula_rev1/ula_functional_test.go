package ferranti_ula_rev1

import (
	"testing"

	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/references"
)

// ---------------------------------------------------------------------------
// Test doubles
// ---------------------------------------------------------------------------

// fetchRecord describes a single observed memory access.
type fetchRecord struct {
	addr  uint16
	value uint8
	hcT   uint16
	kind  uint8 // 0 = unknown, 1 = bitmap, 2 = attribute
}

// fakeRam is a simple RAM device for tests. When record is true, every
// Read is appended to reads (opt-in; off by default so existing tests are
// unaffected). hcTOf/kindOf supply the observation context for the record.
type fakeRam struct {
	data   [0x10000]uint8
	record bool
	reads  []fetchRecord
	hcTOf  func() uint16
	kindOf func() uint8
}

func (r *fakeRam) Read(addr uint16) uint8 {
	v := r.data[addr]
	if r.record {
		rec := fetchRecord{addr: addr, value: v}
		if r.hcTOf != nil {
			rec.hcT = r.hcTOf()
		}
		if r.kindOf != nil {
			rec.kind = r.kindOf()
		}
		r.reads = append(r.reads, rec)
	}
	return v
}
func (r *fakeRam) Write(addr uint16, value uint8) {
	r.data[addr] = value
}
func (r *fakeRam) Size() int { return len(r.data) }

// fakeRom returns a fixed byte pattern.
type fakeRom struct{}

func (r *fakeRom) Read(addr uint16) uint8 { return uint8(addr ^ 0x5A) }

// fakeExtIO is a controllable external I/O device.
type fakeExtIO struct {
	reads  map[uint16]uint8
	writes []uint16
}

func (e *fakeExtIO) IORead(port uint16) (uint8, bool) {
	v, ok := e.reads[port]
	return v, ok
}
func (e *fakeExtIO) IOWrite(port uint16, value uint8) bool {
	e.writes = append(e.writes, port)
	return true
}

// vramTables holds the full VRAM address maps produced by the ULA's
// production address functions (bitmapAddress/attributeAddress).
type vramTables struct {
	vRamBitmapAddr [videoHeight][attrsPerLine]uint16
	vRamAttrAddr   [videoHeight][attrsPerLine]uint16
}

func vramAddrTables(u *ULA) *vramTables {
	r := &vramTables{}
	for y := uint16(0); y < videoHeight; y++ {
		for x := uint16(0); x < attrsPerLine; x++ {
			r.vRamBitmapAddr[y][x] = u.memory.bitmapAddress(y, x)
			r.vRamAttrAddr[y][x] = u.memory.attributeAddress(y, x)
		}
	}
	return r
}

// testFactory supplies the ULA dependencies the framework would provide: a
// real in-memory display buffer and a no-op audio renderer (VIC harness
// pattern, mos6569_vic_rev1/harness_test.go).
type testFactory struct {
	display *testDisplayCapture
	audio   *nopAudioRender
}

func (f *testFactory) Create(references.IComponent, string, string, int) (references.IComponent, error) {
	return nil, nil
}
func (f *testFactory) GetIDisplayBuffer() references.IDisplayBuffer { return f.display }
func (f *testFactory) GetIAudioRender() references.IAudioRender     { return f.audio }
func (f *testFactory) GetConfig() *config.Config                    { return nil }

// newTestULA creates a 48K ULA with RAM and ROM attached. The harness plays
// the framework role: it builds the ULA through the production constructor
// NewULA, assigns every dependency (display, audio, socket, RAM, ROM) and
// invokes Setup().
func newTestULA() *ULA {
	factory := &testFactory{display: &testDisplayCapture{}, audio: &nopAudioRender{}}
	u := NewULA(nil, factory, "TEST", 0)
	u.SetRAM(&fakeRam{})
	u.SetROM(&fakeRom{})
	u.Bind(&fakeIntSocket{})
	if err := u.Setup(); err != nil {
		panic(err)
	}
	return u
}

// newTestTimingUnit, newTestContentionUnit and newTestKeyboardUnit build a
// standalone unit through its production constructor (no parent, test
// factory), for the tests exercising a single ULA block.
func newTestTimingUnit() *TimingUnit {
	return NewTimingUnit(nil, &testFactory{}, "TEST", 0)
}

func newTestContentionUnit() *ContentionUnit {
	return NewContentionUnit(nil, &testFactory{}, "TEST", 0, newTestTimingUnit())
}

func newTestKeyboardUnit() *KeyboardUnit {
	return NewKeyboardUnit(nil, &testFactory{}, "TEST", 0)
}

// testRAM returns the fake RAM attached by newTestULA.
func testRAM(u *ULA) *fakeRam { return u.memory.ram.(*fakeRam) }

// recordFetches starts recording every RAM read (the video fetches go
// through the same RAM device as the CPU).
func recordFetches(u *ULA) {
	ram := testRAM(u)
	ram.reads = nil
	ram.record = true
}

// fetchCounts classifies the RAM reads recorded since recordFetches by
// VRAM region: bitmap $4000-$57FF, attributes $5800-$5AFF.
func fetchCounts(u *ULA) (bitmap, attr int) {
	for _, r := range testRAM(u).reads {
		if r.addr < 0x5800 {
			bitmap++
		} else {
			attr++
		}
	}
	return bitmap, attr
}

// nopAudioRender is a no-op IAudioRender for tests (no player attached).
type nopAudioRender struct{}

func (n *nopAudioRender) Setup(cfg *config.Config) error  { return nil }
func (n *nopAudioRender) Write(data *[]float32, size int) {}

// ---------------------------------------------------------------------------
// TestFunctional gate: memory routing, ROMCS, ports, keyboard, audio
// ---------------------------------------------------------------------------

// TestFunctionalMemoryRouting verifies NZB dispatch across all 4 banks.
func TestFunctionalMemoryRouting(t *testing.T) {
	u := newTestULA()

	// Bank 0 (ROM region): reads come from the ROM when romCS is true.
	if got := u.Read(0x0000); got != 0x00^0x5A {
		t.Errorf("ROM read $0000: got $%02X, want $%02X", got, 0x00^0x5A)
	}
	want3FFF := uint8(0xFF ^ 0x5A) // 0x3FFF low byte is 0xFF
	if got := u.Read(0x3FFF); got != want3FFF {
		t.Errorf("ROM read $3FFF: got $%02X, want $%02X", got, want3FFF)
	}

	// RAM region (banks 1..3): writes land in RAM, reads come back.
	u.Write(0x4000, 0x42)
	if got := u.Read(0x4000); got != 0x42 {
		t.Errorf("RAM read $4000: got $%02X, want $0x42", got)
	}
	u.Write(0x8000, 0x99)
	if got := u.Read(0x8000); got != 0x99 {
		t.Errorf("RAM read $8000: got $%02X, want $0x99", got)
	}

	// Writes to the ROM region are ignored (ROM is read-only).
	u.Write(0x1000, 0xAA)
	want1000 := uint8(0x00 ^ 0x5A) // 0x1000 low byte is 0x00
	if got := u.Read(0x1000); got != want1000 {
		t.Errorf("ROM write leaked: got $%02X, want $%02X", got, want1000)
	}

	// Direct access behaves identically.
	if got := u.ReadDirect(0x0001); got != 0x01^0x5A {
		t.Errorf("ReadDirect $0001: got $%02X, want $%02X", got, 0x01^0x5A)
	}
	u.WriteDirect(0x5000, 0x77)
	if got := u.ReadDirect(0x5000); got != 0x77 {
		t.Errorf("WriteDirect $5000: got $%02X, want $0x77", got)
	}
}

// TestFunctionalROMCS verifies ROM chip-select change detection and the
// floating bus when the ROM is disabled.
func TestFunctionalROMCS(t *testing.T) {
	u := newTestULA()

	// With romCS enabled (default) the ROM answers.
	if got := u.Read(0x0000); got != 0x5A {
		t.Errorf("ROM read with romCS=true: got $%02X, want $0x5A", got)
	}

	// Disabling the ROM turns bank 0 into the floating bus.
	u.SetROMCS(false)
	if got := u.Read(0x0000); got != 0xFF {
		t.Errorf("floating read with romCS=false: got $%02X, want $0xFF", got)
	}
	if got := u.Read(0x3FFF); got != 0xFF {
		t.Errorf("floating read $3FFF with romCS=false: got $%02X, want $0xFF", got)
	}

	// The floating bus value is configurable.
	u.SetFloatingBusByte(0xC3)
	if got := u.Read(0x0000); got != 0xC3 {
		t.Errorf("floating read with custom byte: got $%02X, want $0xC3", got)
	}

	// Re-enabling the ROM restores the ROM reads (and the routing rebuild
	// must not have broken the RAM path).
	u.SetROMCS(true)
	if got := u.Read(0x0000); got != 0x5A {
		t.Errorf("ROM read after re-enable: got $%02X, want $0x5A", got)
	}
	u.Write(0x6000, 0x11)
	if got := u.Read(0x6000); got != 0x11 {
		t.Errorf("RAM read after routing rebuild: got $%02X, want $0x11", got)
	}
}

// TestFunctional128KBanks verifies the 128K bank offset addressing.
func TestFunctional128KBanks(t *testing.T) {
	u := newTestULA()
	u.Set128K(true)
	if !u.memory.Is128K() {
		t.Fatal("Is128K() should be true after Set128K(true)")
	}

	u.SetBank(0)
	u.Write(0x4000, 0xA0)
	u.Write(0x4001, 0xA1)
	if got := u.Read(0x4000); got != 0xA0 {
		t.Errorf("bank0 $4000: got $%02X, want $0xA0", got)
	}

	u.SetBank(1)
	// Bank 1 maps $4000 to physical $C000, which is zero-initialized.
	if got := u.Read(0x4000); got != 0x00 {
		t.Errorf("bank1 $4000 (fresh): got $%02X, want $0x00 (empty RAM at $C000)", got)
	}
	u.Write(0x4000, 0xB0)
	if got := u.Read(0x4000); got != 0xB0 {
		t.Errorf("bank1 $4000 after write: got $%02X, want $0xB0", got)
	}

	// Bank 1 data lands at $C000 in the physical RAM (bankOffset = (bank&1)<<15).
	ram := testRAM(u)
	if ram.data[0xC000] != 0xB0 {
		t.Errorf("bank1 write leaked to wrong physical address: $C000=$%02X", ram.data[0xC000])
	}

	// Switching back to bank 0 sees the original data.
	u.SetBank(0)
	if got := u.Read(0x4000); got != 0xA0 {
		t.Errorf("bank0 restore: got $%02X, want $0xA0", got)
	}

	// Addresses outside $4000-$7FFF are unaffected by the bank.
	u.SetBank(1)
	u.Write(0x8000, 0xC8)
	if got := u.Read(0x8000); got != 0xC8 {
		t.Errorf("$8000 unaffected by bank: got $%02X, want $0xC8", got)
	}

	// 48K mode: no bank switching, $4000-$7FFF always base RAM.
	u.Set128K(false)
	u.SetBank(0)
	if got := u.Read(0x4000); got != 0xA0 {
		t.Errorf("48K $4000: got $%02X, want $0xA0", got)
	}
}

// TestFunctionalPortFE verifies port $FE read: keyboard matrix AND, EAR
// feedback per board issue, and the always-high bits.
func TestFunctionalPortFE(t *testing.T) {
	u := newTestULA()

	// Default state: no keys pressed, no EAR/MIC => 0xBF (0xA0 | 0x1F all rows released).
	if got := u.ReadPort(0xFEFE); got != 0xBF {
		t.Errorf("port $FE default: got $%02X, want $0xBF", got)
	}

	// Keyboard: pressing row 0 (all 5 bits low) must pull the low bits to 0.
	u.SetKey(0, true)
	if got := u.ReadPort(0xFEFE); got != 0xA0 {
		// Row 0 selected (hi byte bit0 low) => row0=0x00 => 0xA0.
		t.Errorf("port $FE row0 pressed: got $%02X, want $0xA0 (low bits pulled low)", got)
	}

	// Single key press via matrix: row 2 col 3.
	u2 := newTestULA()
	u2.keyboard.SetMatrixKey(2, 3, true)
	// Row 2 selected => hi byte bit2 low => e.g. $FB.
	// keyRows[2] = 0x1F &^ 0x08 = 0x17 => result = 0xA0 | 0x17 = 0xB7.
	if got := u2.ReadPort(0xFBF8); got != 0xB7 {
		t.Errorf("port $FB row2col3: got $%02X, want $%02X", got, 0xB7)
	}
	// Row 3 selected: row 2 not selected => keyRows[3]=0x1F => 0xBF.
	if got := u2.ReadPort(0xF7F8); got != 0xBF {
		t.Errorf("port $F7 row3 (row2 not selected): got $%02X, want $0xBF", got)
	}

	// EAR feedback: Issue 4 (default) => ear OR tapeIn, mic-independent.
	u3 := newTestULA()
	u3.SetTapeIn(1)
	if got := u3.ReadPort(0xFEFE); got&0x40 == 0 {
		t.Errorf("Issue4 EAR from tapeIn: got $%02X, want bit6 set", got)
	}
	u3.SetTapeIn(0)
	u3.audio.earInput = 1
	u3.audio.rebuildEarFeedback()
	if got := u3.ReadPort(0xFEFE); got&0x40 == 0 {
		t.Errorf("Issue4 EAR from earInput: got $%02X, want bit6 set", got)
	}
	u3.audio.earInput = 0
	u3.audio.rebuildEarFeedback()
	if got := u3.ReadPort(0xFEFE); got&0x40 != 0 {
		t.Errorf("Issue4 EAR quiet: got $%02X, want bit6 clear", got)
	}

	// Issue 2: EAR = ear OR mic (design.md §3.1: (PortFE & 0x18) != 0).
	u4 := newTestULA()
	u4.SetBoardIssue(2)
	u4.WritePort(0x00FE, 0x08) // MIC only
	if got := u4.ReadPort(0xFEFE); got&0x40 == 0 {
		t.Errorf("Issue2 EAR mic only: got $%02X, want bit6 set", got)
	}
	u4.WritePort(0x00FE, 0x10) // EAR only
	if got := u4.ReadPort(0xFEFE); got&0x40 == 0 {
		t.Errorf("Issue2 EAR ear only: got $%02X, want bit6 set", got)
	}
	u4.WritePort(0x00FE, 0x00) // both low
	if got := u4.ReadPort(0xFEFE); got&0x40 != 0 {
		t.Errorf("Issue2 EAR both low: got $%02X, want bit6 clear", got)
	}

	// Issue 3 behaves like Issue 4.
	u5 := newTestULA()
	u5.SetBoardIssue(3)
	u5.audio.earInput = 1
	u5.audio.rebuildEarFeedback()
	if got := u5.ReadPort(0xFEFE); got&0x40 == 0 {
		t.Errorf("Issue3 EAR: got $%02X, want bit6 set", got)
	}
}

// TestFunctionalPortWrite verifies $FE writes: border color, mic, ear.
func TestFunctionalPortWrite(t *testing.T) {
	u := newTestULA()

	u.WritePort(0xFEFE, 0b00111011) // border=3, mic=1, ear=1 (bit4=1)
	if u.video.borderColor != 3 {
		t.Errorf("borderColor: got %d, want 3", u.video.borderColor)
	}
	if u.audio.GetMicIn() != 1 {
		t.Errorf("micInput: got %d, want 1", u.audio.GetMicIn())
	}
	if u.audio.earInput != 1 {
		t.Errorf("earInput: got %d, want 1", u.audio.earInput)
	}

	u.WritePort(0xFEFE, 0b00110111) // border=7, mic=0, ear=1
	if u.video.borderColor != 7 || u.audio.GetMicIn() != 0 || u.audio.earInput != 1 {
		t.Errorf("second $FE write: border=%d mic=%d ear=%d", u.video.borderColor, u.audio.GetMicIn(), u.audio.earInput)
	}

	// In/Out are thin wrappers over ReadPort/WritePort.
	u.Out(0xFEFE, 0x02)
	if u.video.borderColor != 2 {
		t.Errorf("Out $FE: borderColor=%d, want 2", u.video.borderColor)
	}
	if got := u.In(0xFEFE); got != 0xBF {
		t.Errorf("In $FE: got $%02X, want $0xBF (no keys pressed)", got)
	}
}

// TestFunctionalExternalIO verifies odd-port routing to external devices.
func TestFunctionalExternalIO(t *testing.T) {
	u := newTestULA()

	// No external device: odd port reads the floating bus.
	if got := u.ReadPort(0xFFFF); got != 0xFF {
		t.Errorf("odd port floating: got $%02X, want $0xFF", got)
	}

	ext := &fakeExtIO{reads: map[uint16]uint8{0xF0FF: 0x7E}}
	u.SetExternalIO(ext)

	if got := u.ReadPort(0xF0FF); got != 0x7E {
		t.Errorf("extIO read: got $%02X, want $0x7E", got)
	}
	// Unmapped port still falls back to the floating bus.
	if got := u.ReadPort(0xF1FF); got != 0xFF {
		t.Errorf("extIO unmapped: got $%02X, want $0xFF", got)
	}
	u.WritePort(0xF0FF, 0x42)
	if len(ext.writes) != 1 || ext.writes[0] != 0xF0FF {
		t.Errorf("extIO write not forwarded: %v", ext.writes)
	}
}

// TestFunctionalWriteTriggers verifies write trigger dispatch.
func TestFunctionalWriteTriggers(t *testing.T) {
	u := newTestULA()

	var fired uint8
	u.SetWriteTrigger(0x4000, func(v uint8) { fired = v })

	u.Write(0x4000, 0x55)
	if fired != 0x55 {
		t.Errorf("trigger not fired: got $%02X, want $0x55", fired)
	}
	u.Write(0x5000, 0x66) // different address: no trigger
	if fired != 0x55 {
		t.Errorf("trigger fired on wrong address")
	}

	u.RemoveRamTrigger(0x4000)
	fired = 0x00
	u.Write(0x4000, 0x77)
	if fired != 0x00 {
		t.Errorf("trigger still active after removal")
	}
}

// TestFunctionalVideoLUTs verifies the VRAM address permutation used by the
// fetch sequencer (design.md §4.3).
func TestFunctionalVideoLUTs(t *testing.T) {
	u := newTestULA()
	r := vramAddrTables(u)

	// Spot-check the permutation: (y=0, x=0) => 0x4000.
	if got := r.vRamBitmapAddr[0][0]; got != 0x4000 {
		t.Errorf("vramBitmapAddr[0][0]: got $%04X, want $0x4000", got)
	}
	if got := r.vRamAttrAddr[0][0]; got != 0x5800 {
		t.Errorf("vramAttrAddr[0][0]: got $%04X, want $0x5800", got)
	}

	// (y=1, x=0): Y0 set => ((y&0x07)<<8) = bit 8.
	if got := r.vRamBitmapAddr[1][0]; got != 0x4100 {
		t.Errorf("vramBitmapAddr[1][0]: got $%04X, want $0x4100", got)
	}
	// (y=0, x=1): col 1 => bit 0.
	if got := r.vRamBitmapAddr[0][1]; got != 0x4001 {
		t.Errorf("vramBitmapAddr[0][1]: got $%04X, want $0x4001", got)
	}
	// (y=64, x=0): Y6 set => ((y&0xC0)<<5) = bit 11.
	if got := r.vRamBitmapAddr[64][0]; got != 0x4800 {
		t.Errorf("vramBitmapAddr[64][0]: got $%04X, want $0x4800", got)
	}
	// (y=8, x=0): Y3 set => ((y&0x38)<<2) = bit 5.
	if got := r.vRamBitmapAddr[8][0]; got != 0x4020 {
		t.Errorf("vramBitmapAddr[8][0]: got $%04X, want $0x4020", got)
	}
	// (y=32, x=5): attr linear layout => 0x5800 | (32>>3)<<5 | 5 = 0x5885.
	if got := r.vRamAttrAddr[32][5]; got != 0x5885 {
		t.Errorf("vramAttrAddr[32][5]: got $%04X, want $0x5885", got)
	}

	// All addresses must stay inside their region.
	for y := 0; y < videoHeight; y++ {
		for x := 0; x < attrsPerLine; x++ {
			b := r.vRamBitmapAddr[y][x]
			if b < 0x4000 || b >= 0x5800 {
				t.Fatalf("bitmap addr out of region: y=%d x=%d addr=$%04X", y, x, b)
			}
			a := r.vRamAttrAddr[y][x]
			if a < 0x5800 || a > 0x5AFF {
				t.Fatalf("attr addr out of region: y=%d x=%d addr=$%04X", y, x, a)
			}
		}
	}

	// Uniqueness: no two (y,x) map to the same bitmap address.
	seen := make(map[uint16]bool, videoHeight*attrsPerLine)
	for y := 0; y < videoHeight; y++ {
		for x := 0; x < attrsPerLine; x++ {
			b := r.vRamBitmapAddr[y][x]
			if seen[b] {
				t.Fatalf("duplicate bitmap address $%04X at y=%d x=%d", b, y, x)
			}
			seen[b] = true
		}
	}
}

// TestFunctionalPalette verifies the 16-color palette and helpers
// (design.md §4.3: bit0=blue, bit1=red, bit2=green, bit3=bright;
// levels 0x00/0xD8/0xFF; black invariant under Bright).
func TestFunctionalPalette(t *testing.T) {
	// Black = 0x000000FF (RGBA bytes: R=0,G=0,B=0,A=0xFF).
	if zxPalette[0] != packRGBA(0, 0, 0, 0xFF) {
		t.Errorf("palette black: got %08X", zxPalette[0])
	}
	// Bright white = all channels 0xFF.
	if zxPalette[15] != packRGBA(0xFF, 0xFF, 0xFF, 0xFF) {
		t.Errorf("palette bright white: got %08X", zxPalette[15])
	}
	// Index 2 = red (bit1) => R=0xD8.
	if zxPalette[2] != packRGBA(0xD8, 0, 0, 0xFF) {
		t.Errorf("palette red: got %08X", zxPalette[2])
	}
	// Black with Bright set stays black.
	if zxPalette[8] != packRGBA(0, 0, 0, 0xFF) {
		t.Errorf("palette bright black: got %08X", zxPalette[8])
	}

	// paletteColor: index 1 (blue) => B=0xD8.
	c := paletteColor(1)
	if c != packRGBA(0, 0, 0xD8, 0xFF) {
		t.Errorf("paletteColor(1): got %08X", c)
	}
	// paletteColor: index 9 (bright blue) => B=0xFF.
	c = paletteColor(9)
	if c != packRGBA(0, 0, 0xFF, 0xFF) {
		t.Errorf("paletteColor(9): got %08X", c)
	}

	// Border colours are palette entries 0..7 (never bright), precomputed
	// in SetBorderColor (design bit order: bit0=blue, bit1=red, bit2=green).
	v := newTestULA().video
	for _, tc := range []struct {
		color      uint8
		r, g, b    uint8
		descriptor string
	}{
		{1, 0, 0, 0xD8, "blue"},
		{2, 0xD8, 0, 0, "red"},
		{4, 0, 0xD8, 0, "green"},
		{7, 0xD8, 0xD8, 0xD8, "white"},
		{0x0F, 0xD8, 0xD8, 0xD8, "white (bit 3 ignored)"},
	} {
		v.SetBorderColor(tc.color)
		if v.borderRGBA != packRGBA(tc.r, tc.g, tc.b, 0xFF) {
			t.Errorf("border %s: got %08X", tc.descriptor, v.borderRGBA)
		}
	}
}

// TestFunctionalRenderLine verifies scanline rendering into the buffer.
// The test now uses the unified pipeline: the sequencer emits pixels as it
// fetches, and CommitLine() pushes the buffer to the display.
func TestFunctionalRenderLine(t *testing.T) {
	u := newTestULA()

	// Capture double for the display buffer (CommitLine pushes renderBuf).
	capture := &testDisplayCapture{}
	u.video.display = capture

	// Render line 0 with a known pattern: attr = ink=red(2), paper=white(7),
	// bitmap = 0b10101010. (design bit order: bit0=blue, bit1=red, bit2=green)
	// Set bitmap/attr for column 1.
	u.Write(0x5800+1, 0b00111010) // attr for col 1: ink=red(2), paper=white(7)
	ram := testRAM(u)
	ram.data[0x4000+1] = 0b10101010 // bitmap for (0,1)

	// Run 2 full lines (vc 0 and 1 = 448 T-states total). Per T-state:
	//   - hcT=0..3 and 132..155 (and 204..223 for the next line): border
	//     emitted with the current colour (EmitBorder)
	//   - hcT=3..131: fetch blocks 0..15 + tail, emitting the 256 pixels
	//   - end of hcT=155: CommitLine() pushes the line to the display
	for i := 0; i < 448; i++ {
		u.Emulate()
	}

	// Layout (design.md §5.2): left border 48 px, then 32 active columns
	// (256 px), then right border. Each logical px = scale*4 = 16 bytes.
	// Active area starts at logical px 48 => byte offset 48*16 = 768.
	activeBase := leftBorderPx * scale * 4

	// Read from the captured buffer (CommitLine has already pushed it).
	// CommitLine writes vc=0 to row 48, so offset = 48 * lineBytes.
	buf := capture.data[48*lineBytes : 49*lineBytes]

	// Check column 1, pixel 0 (bit 7 of bitmap = 1) => ink (red = 0xD8,0,0).
	// Column 1 starts at logical px 48 + 8 = 56.
	off := activeBase + 8*scale*4
	if buf[off] != 0xD8 || buf[off+1] != 0 || buf[off+2] != 0 {
		t.Errorf("col1 pixel0: got R=%d G=%d B=%d, want R=0xD8", buf[off], buf[off+1], buf[off+2])
	}
	// Check pixel 1 (bit 6 = 0) => paper (white = 0xD8 on all channels).
	off = activeBase + 8*scale*4 + scale*4
	if buf[off] != 0xD8 || buf[off+1] != 0xD8 || buf[off+2] != 0xD8 {
		t.Errorf("col1 pixel1: got R=%d G=%d B=%d, want white", buf[off], buf[off+1], buf[off+2])
	}
	// Left border (before the active area) must be the default border color
	// (black => all channels 0).
	if buf[0] != 0 || buf[1] != 0 {
		t.Errorf("left border: got R=%d G=%d, want black", buf[0], buf[1])
	}

	// Border area (after the 256 active pixels) must be the border color.
	// Set border to blue and render another line.
	u.WritePort(0xFEFE, 0x01) // border = blue (bit0, design.md order)
	// Run 2 full lines (448 T-states): the border is emitted per T-state, so
	// the next right border (hcT 132..155) is already blue.
	for i := 0; i < 448; i++ {
		u.Emulate()
	}
	// Re-read the buffer after the second line (vc=2 pushed to row 50).
	buf2 := capture.data[50*lineBytes : 51*lineBytes]
	borderOff := (leftBorderPx + 256) * scale * 4
	if buf2[borderOff] != 0 || buf2[borderOff+1] != 0 || buf2[borderOff+2] != 0xD8 {
		t.Errorf("border: got R=%d G=%d B=%d, want blue", buf2[borderOff], buf2[borderOff+1], buf2[borderOff+2])
	}
}

// TestFunctionalAudioOut verifies the beeper square wave reaches the
// socket as edges through the CPU port path, with exact T-state stamps.
func TestFunctionalAudioOut(t *testing.T) {
	u := newTestULA()
	sock := &fakeIntSocket{}
	u.Bind(sock)

	// Toggle EAR every 100 T-states (on, off, on, ...), rewriting the same
	// border each time.
	for i := 0; i < 10; i++ {
		for k := 0; k < 100; k++ {
			u.Emulate()
		}
		u.Out(0x00FE, uint8((i+1)&1)<<4|0x02)
	}
	if len(sock.audio) != 10 {
		t.Fatalf("edges: got %d, want 10", len(sock.audio))
	}
	for i, ev := range sock.audio {
		if want := uint64(i+1) * 100; ev.t != want {
			t.Errorf("edge %d at t=%d, want %d", i, ev.t, want)
		}
		wantEar := i&1 == 0
		if ev.ear != wantEar || ev.mic || ev.tape {
			t.Errorf("edge %d: got %+v, want ear=%v only", i, ev, wantEar)
		}
	}
}

// TestFunctionalLifecycle verifies the lifecycle methods and interface
// compliance (TestLifecycle gate).
func TestFunctionalLifecycle(t *testing.T) {
	u := newTestULA()

	// The concrete ULA must satisfy the public interface.
	var _ references.IFerrantiULA = u

	if err := u.Setup(); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if err := u.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if !u.EmulationRequired() {
		t.Error("EmulationRequired should be true")
	}

	u.Reset()
	if u.IsIRQActive() {
		t.Error("IRQ should be inactive after Reset")
	}
	if u.IsCPUClockStopped() {
		t.Error("clock should not be stopped in Fase 5")
	}
	if got := u.InterruptAcknowledge(0xFF); got != 0xFF {
		t.Errorf("InterruptAcknowledge: got $%02X, want $0xFF", got)
	}

	// WarmReset (design.md §4.4) only clears the CPU stall: the /INT line
	// keeps running (covered by TestWarmResetKeepsVideoState and
	// TestIRQActiveFollowsINTPulse).
	u.WarmReset()
	if u.IsCPUClockStopped() {
		t.Error("clock stopped after WarmReset")
	}

	// String() must mention the mode.
	if s := u.String(); s == "" {
		t.Error("String() empty")
	}
}
