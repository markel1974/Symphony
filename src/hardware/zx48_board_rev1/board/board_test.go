package board

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/hardware/dynamic_throttle_rev1"
	"github.com/markel1974/symphony/src/hardware/ferranti_ula_rev1"
	"github.com/markel1974/symphony/src/hardware/quartz_rev1"
	"github.com/markel1974/symphony/src/hardware/z80"
	"github.com/markel1974/symphony/src/hardware/zx48_ram_rev1"
	"github.com/markel1974/symphony/src/hardware/zx48_rom_rev1"
	"github.com/markel1974/symphony/src/references"
)

const (
	testLabel       = "zx"
	tStatesPerFrame = 312 * 224
)

// ---------------------------------------------------------------------------
// Host side: real in-memory display and audio sink, VBlank counter
// ---------------------------------------------------------------------------

type displayBuffer struct{ data []uint8 }

func (d *displayBuffer) SetArray(idx int, data []uint8, width int) {
	if idx+width > len(d.data) {
		grown := make([]uint8, idx+width)
		copy(grown, d.data)
		d.data = grown
	}
	copy(d.data[idx:idx+width], data[:width])
}

type audioSink struct{ chunks [][]float32 }

func (a *audioSink) Setup(*config.Config) error { return nil }
func (a *audioSink) Write(data *[]float32, size int) {
	a.chunks = append(a.chunks, append([]float32(nil), (*data)[:size]...))
}

type hostFactory struct {
	display *displayBuffer
	audio   *audioSink
	cfg     *config.Config
}

func (f *hostFactory) Create(references.IComponent, string, string, int) (references.IComponent, error) {
	return nil, nil
}
func (f *hostFactory) GetIDisplayBuffer() references.IDisplayBuffer { return f.display }
func (f *hostFactory) GetIAudioRender() references.IAudioRender     { return f.audio }
func (f *hostFactory) GetConfig() *config.Config                    { return f.cfg }

type host struct{ vblanks int }

func (h *host) VBlank() { h.vblanks++ }

// romFile writes program into a 16K ROM image in a temporary directory and
// returns its path (the ROM component loads it from the configuration).
func romFile(t *testing.T, program []uint8) string {
	t.Helper()
	image := make([]uint8, 0x4000)
	copy(image, program)
	path := filepath.Join(t.TempDir(), "test.rom")
	if err := os.WriteFile(path, image, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// ---------------------------------------------------------------------------
// Machine assembly (the framework role: create, Setup, Connect, Start)
// ---------------------------------------------------------------------------

type machine struct {
	board *Board
	ram   *zx48_ram_rev1.Ram
	host  *host
	f     *hostFactory
}

func newMachine(t *testing.T, rom []uint8) *machine {
	t.Helper()
	cfg := config.New()
	cfg.SetZX48RomAsset(romFile(t, rom))
	f := &hostFactory{display: &displayBuffer{}, audio: &audioSink{}, cfg: cfg}
	b := NewBoard(nil, f, testLabel, 0)
	m := &machine{board: b, host: &host{}, f: f}
	m.ram = zx48_ram_rev1.NewRam(b, f, testLabel, 0)
	children := []references.IComponent{
		z80.NewZ80(b, f, testLabel, 0),
		ferranti_ula_rev1.NewULA(b, f, testLabel, 0),
		quartz_rev1.NewQuartz(b, f, testLabel, 0),
		dynamic_throttle_rev1.NewDynamicThrottle(b, f, testLabel, 0),
		m.ram,
		zx48_rom_rev1.NewRom(b, f, testLabel, 0),
	}
	for _, c := range append([]references.IComponent{b}, children...) {
		if err := c.Setup(); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.Connect(); err != nil {
		t.Fatal(err)
	}
	if err := b.Wire(m.host); err != nil {
		t.Fatal(err)
	}
	if err := b.Start(); err != nil {
		t.Fatal(err)
	}
	return m
}

func (m *machine) run(tStates int) {
	for i := 0; i < tStates; i++ {
		m.board.Emulate()
	}
}

// interruptROM sets a red border, enables IM1 and halts; the interrupt
// handler counts interrupts in contended RAM ($6000) and toggles EAR on
// every interrupt (a 25 Hz square wave on the beeper).
var interruptROM = []uint8{
	0xF3,             // 0000 DI
	0x31, 0x00, 0x80, // 0001 LD SP,$8000
	0x3E, 0x02, //       0004 LD A,2
	0xD3, 0xFE, //       0006 OUT ($FE),A     border red, EAR low
	0xED, 0x56, //       0008 IM 1
	0xFB,       //       000A EI
	0x76,       //       000B HALT
	0x18, 0xFD, //       000C JR $000B
	0x37:             0x00, // pad: the handler starts at $0038
	0xF5,             // 0038 PUSH AF
	0x21, 0x00, 0x60, // 0039 LD HL,$6000
	0x34,       // 003C INC (HL)
	0x7E,       // 003D LD A,(HL)
	0xE6, 0x01, //       003E AND 1
	0x07, 0x07, 0x07, 0x07, // 0040 RLCA x4      bit 0 -> bit 4 (EAR)
	0xF6, 0x02, //       0044 OR 2            keep the border red
	0xD3, 0xFE, //       0046 OUT ($FE),A
	0xF1,       //       0048 POP AF
	0xFB,       //       0049 EI
	0xED, 0x4D, //       004A RETI
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

// TestBoard_WiresEveryComponent verifies Connect resolves every socket.
func TestBoard_WiresEveryComponent(t *testing.T) {
	m := newMachine(t, interruptROM)
	b := m.board
	if b.cpu == nil || b.ula == nil || b.quartz == nil {
		t.Fatalf("hot path not resolved: cpu=%v ula=%v quartz=%v", b.cpu, b.ula, b.quartz)
	}
	var _ references.IZX48Board = b
	var _ references.IFerrantiULASocket = b
}

// TestBoard_RunsProgram runs the ROM program for 5 frames and checks every
// path of the board: ROM fetch through the ULA, OUT to port $FE (border,
// EAR), /INT from the ULA to the Z80 (one interrupt per frame), RAM writes
// in contended memory, VBlank to the host and throttle, quartz clock and
// the EAR node through the board audio stage.
func TestBoard_RunsProgram(t *testing.T) {
	m := newMachine(t, interruptROM)
	const frames = 5
	m.run(frames*tStatesPerFrame + 500)

	// /INT: Reset aligns the ULA on the /INT origin, so the pulse at T=0
	// falls inside the DI..EI prologue (44 T-states > 32) and is lost, as
	// on the real machine. Then one interrupt per frame.
	if got := m.ram.Read(0x6000); got != frames {
		t.Errorf("interrupts counted in RAM: %d, want %d", got, frames)
	}
	if m.host.vblanks != frames {
		t.Errorf("VBlank to host: %d, want %d", m.host.vblanks, frames)
	}
	if c := m.board.throttleSocket.Counter(); c != frames {
		t.Errorf("throttle updates: %d, want %d", c, frames)
	}
	if c := m.board.quartz.Cycle(); c != frames*tStatesPerFrame+500 {
		t.Errorf("quartz cycles: %d, want %d", c, frames*tStatesPerFrame+500)
	}

	// Border: framebuffer row 10 is top border (vc 274), pixel 0.
	const lineBytes = 352 * 4 * 4
	px := m.f.display.data[10*lineBytes:]
	if px[0] != 0xD8 || px[1] != 0 || px[2] != 0 {
		t.Errorf("border pixel RGB = %02X %02X %02X, want D8 00 00 (red)", px[0], px[1], px[2])
	}

	// Audio: EAR toggles every frame; the stage must have produced the
	// chunks for ~100 ms with a non-silent signal.
	if n := len(m.f.audio.chunks); n < 4 {
		t.Fatalf("audio chunks: %d, want >= 4 (~100 ms)", n)
	}
	var peak float32
	for _, c := range m.f.audio.chunks {
		for _, v := range c {
			if v < 0 {
				v = -v
			}
			if v > peak {
				peak = v
			}
		}
	}
	if peak < 0.1 {
		t.Errorf("audio peak %.3f: EAR toggling did not reach the speaker", peak)
	}
}

// TestBoard_ContentionGatesCPU verifies the CPU clock is gated by the ULA:
// the same loop runs fewer iterations per frame when its memory operand is
// in contended RAM ($4000-$7FFF) than in uncontended RAM. Iterations are
// counted in DE (16 bit: a frame runs ~2400 of them).
func TestBoard_ContentionGatesCPU(t *testing.T) {
	loop := func(addrHi uint8) []uint8 {
		return []uint8{
			0xF3,               // DI
			0x21, 0x00, addrHi, // LD HL,addr
			0x11, 0x00, 0x00, // LD DE,0
			0x34,       // INC (HL)   11 T, two memory accesses to (HL)
			0x13,       // INC DE      6 T
			0x18, 0xFC, // JR -4      12 T (back to INC (HL))
		}
	}
	count := func(addrHi uint8) int {
		m := newMachine(t, loop(addrHi))
		m.run(tStatesPerFrame) // one full frame: the paper area is included
		return int(m.board.cpu.GetDE())
	}
	contended, free := count(0x60), count(0x90)
	t.Logf("loop iterations in one frame: contended RAM %d, uncontended RAM %d", contended, free)

	// Uncontended: 29 T-states per iteration, but the opcode fetches from
	// ROM and the stack-free loop never touch contended memory.
	if want := tStatesPerFrame / 29; free < want-1 || free > want+1 {
		t.Errorf("uncontended iterations: %d, want %d (29 T-states each)", free, want)
	}
	// Contended: the ULA steals T-states during the 192 paper lines, so
	// the loop must lose a clear share of its iterations.
	if contended >= free*95/100 {
		t.Errorf("contended iterations %d not clearly below uncontended %d", contended, free)
	}
}
