package mos6569

// harness_test.go: a VIC-II on its own, with a fake socket (64 KB RAM, color
// RAM, char ROM, cycle counter, IRQ line) and a fake factory whose display
// buffer keeps the committed frame, so tests can drive the chip cycle by cycle
// and look at the pixels.

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/references"
)

const (
	palTotalRasterLines = 312
	palLineWidth        = 384
)

type testFrame struct {
	pix []uint8 // RGBA, committed lines
}

func (f *testFrame) SetArray(idx int, data *[]uint8, width int) {
	if idx+width > len(f.pix) {
		grown := make([]uint8, idx+width)
		copy(grown, f.pix)
		f.pix = grown
	}
	copy(f.pix[idx:idx+width], (*data)[:width])
}

type testFactory struct {
	frame *testFrame
	cfg   *config.Config
}

func (f *testFactory) Create(references.IComponent, string, string, int) (references.IComponent, error) {
	return nil, nil
}
func (f *testFactory) GetIDisplayBuffer() references.IDisplayBuffer { return f.frame }
func (f *testFactory) GetIAudioRender() references.IAudioRender     { return nil }
func (f *testFactory) GetConfig() *config.Config                    { return f.cfg }

type testSocket struct {
	cycle    uint64
	ram      [0x10000]uint8
	colorRam [0x400]uint8
	charRom  [0x1000]uint8
	irq      bool
	lines    int // committed lines (LastCycle calls)
}

func (s *testSocket) Cycle() uint64                  { return s.cycle }
func (s *testSocket) IRQTrigger()                    { s.irq = true }
func (s *testSocket) IRQClearTrigger()               { s.irq = false }
func (s *testSocket) BALow(bool)                     {}
func (s *testSocket) AECLow(bool)                    {}
func (s *testSocket) VBlank()                        {}
func (s *testSocket) LastCycle()                     { s.lines++ }
func (s *testSocket) ScreenFreq() int                { return 50 }
func (s *testSocket) TotalRaster() int               { return palTotalRasterLines }
func (s *testSocket) ReadRam(addr uint16) uint8      { return s.ram[addr] }
func (s *testSocket) ReadColorRam(addr uint16) uint8 { return s.colorRam[addr&0x3ff] }
func (s *testSocket) ReadCharRom(addr uint16) uint8  { return s.charRom[addr&0xfff] }
func (s *testSocket) ReadCpuDataBus() uint8          { return 0xff }

type vicHarness struct {
	t      *testing.T
	vic    *VIC
	socket *testSocket
	frame  *testFrame
}

func newVICHarness(t *testing.T) *vicHarness {
	t.Helper()
	frame := &testFrame{}
	factory := &testFactory{frame: frame, cfg: config.New()}
	socket := &testSocket{}
	vic := NewVIC(nil, factory, "TEST", 0)
	if err := vic.Setup(); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if err := vic.Bind(socket); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	return &vicHarness{t: t, vic: vic, socket: socket, frame: frame}
}

func (h *vicHarness) step() {
	h.vic.Emulate()
	h.socket.cycle++
}

// runTo runs until the next cycle to execute is `cycle` (1-based) of raster line `line`.
func (h *vicHarness) runTo(line uint16, cycle uint8) {
	h.t.Helper()
	for i := 0; i < 63*palTotalRasterLines*3; i++ {
		if h.vic.currPhi1.cycle == cycle && h.vic.rasterY == line && cycle != 1 {
			return
		}
		if cycle == 1 && h.vic.currPhi1.cycle == 1 && h.vic.rasterY == line-1 {
			// rasterY is incremented by cycle 1 itself
			return
		}
		h.step()
	}
	h.t.Fatalf("runTo(%d, %d) never reached", line, cycle)
}

// runFrames runs n complete frames, starting from the beginning of line 0.
func (h *vicHarness) runFrames(n int) {
	h.runTo(0, 3)
	for i := 0; i < n*63*palTotalRasterLines; i++ {
		h.step()
	}
}

// frameHash returns the hash of the committed frame.
func (h *vicHarness) frameHash() string {
	sum := sha256.Sum256(h.frame.pix)
	return hex.EncodeToString(sum[:8])
}

// frameLine returns the index of raster line y in the committed frame.
func frameLine(y uint16) int {
	return int(y) - 16 // first displayed PAL line
}

// pixel returns the palette index of the pixel at beam x of raster line y.
func (h *vicHarness) pixel(y uint16, x int) int {
	off := (frameLine(y)*palLineWidth + x) * RGBABytesPerPixel
	p := h.frame.pix[off : off+3]
	for i := 0; i < 16; i++ {
		if PaletteOriginal[RGBAIndexRed][i] == p[0] && PaletteOriginal[RGBAIndexGreen][i] == p[1] && PaletteOriginal[RGBAIndexBlue][i] == p[2] {
			return i
		}
	}
	return -1
}

func (h *vicHarness) w(reg uint16, v uint8) { h.vic.WriteRegister(0xd000+reg, v) }
func (h *vicHarness) r(reg uint16) uint8    { return h.vic.ReadRegister(0xd000 + reg) }

// setupScreen: screen at $0400, char ROM at $1000 (bank 0), sprite pointers to
// $2000 + 64*n, deterministic pseudo-random screen, colors and char ROM.
func (h *vicHarness) setupScreen(seed uint32) {
	s := h.socket
	x := seed
	rnd := func() uint8 {
		x = x*1103515245 + 12345
		return uint8(x >> 16)
	}
	for i := range s.charRom {
		s.charRom[i] = rnd()
	}
	for i := 0; i < 1000; i++ {
		s.ram[0x0400+i] = rnd()
		s.colorRam[i] = rnd() & 0x0f
	}
	for i := 0x2000; i < 0x4000; i++ { // bitmap / sprite data area
		s.ram[i] = rnd()
	}
	for n := 0; n < 8; n++ {
		s.ram[0x07f8+n] = uint8(0x80 + n) // sprite n data at $2000 + 64*n
	}
	h.w(0x18, 0x14) // screen $0400, chars $1000
	h.w(0x11, 0x1b) // DEN, 25 rows, YSCROLL 3
	h.w(0x16, 0x08) // 40 columns
	h.w(0x20, 0x0e) // border
	h.w(0x21, 0x06) // background
	h.w(0x22, 0x02)
	h.w(0x23, 0x05)
	h.w(0x24, 0x07)
}

// sprite sets position, color and data pattern of sprite n.
func (h *vicHarness) sprite(n int, x uint16, y uint8, color uint8, pattern uint8) {
	h.w(uint16(2*n), uint8(x))
	h.w(uint16(2*n+1), y)
	msb := h.r(0x10)
	if x > 0xff {
		msb |= 1 << n
	} else {
		msb &^= 1 << n
	}
	h.w(0x10, msb)
	h.w(uint16(0x27+n), color)
	if pattern != 0 {
		for i := 0; i < 63; i++ {
			h.socket.ram[0x2000+64*n+i] = pattern
		}
	}
	h.w(0x15, h.r(0x15)|1<<n)
}

func TestHarnessRuns(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(1)
	h.runFrames(2)
	if len(h.frame.pix) != 272*palLineWidth*RGBABytesPerPixel {
		t.Fatalf("frame size %d, want %d", len(h.frame.pix), 272*palLineWidth*RGBABytesPerPixel)
	}
}

// BenchmarkFrameAllSprites: one PAL frame with 8 sprites displayed.
func BenchmarkFrameAllSprites(b *testing.B) {
	h := newVICHarness(&testing.T{})
	h.setupScreen(7)
	allSprites(h)
	h.w(0x1d, 0x0f)
	h.runFrames(1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for c := 0; c < 63*palTotalRasterLines; c++ {
			h.step()
		}
	}
}
