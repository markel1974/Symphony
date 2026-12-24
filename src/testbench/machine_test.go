package testbench

// machine_test.go: a complete C64 built from the hardware list, like
// symphony.Setup does, with two test components put in the list in place of
// production ones (the board finds every component by interface + label, so
// a component that implements the same interface takes its place, as a
// snapshot would do):
//
//   - testbench_throttle: an IThrottle that never sleeps (the emulation runs
//     as fast as the host allows);
//   - testbench_sid: the real SID with a "debug cart" in front of it: a write
//     to $D7FF (I/O area of the SID) ends the test with the written value as
//     exit code, as VICE's -debugcart does ($00 pass, $FF fail).
//
// No display render: the display buffer keeps the frame drawn by the VIC.

import (
	"fmt"
	"strings"

	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/hardware"
	"github.com/markel1974/symphony/src/hardware/c64_board_rev1/prg"
	"github.com/markel1974/symphony/src/hardware/mos6569_vic_rev1"
	"github.com/markel1974/symphony/src/hardware/mos6581_sid_rev1"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
	"github.com/markel1974/symphony/src/registry"
	"github.com/markel1974/symphony/src/renderers/audio/null_audio_render"
)

const (
	frameWidth    = 0x180
	frameHeight   = 0x110
	debugCartAddr = 0xd7ff
)

var testHardware = []struct {
	label    string
	id       string
	instance int
}{
	{"c64", "c64_board", 0},
	{"c64", "iec", 0},
	{"c64", "mos6569", 0},
	{"c64", "mos6526", 0},
	{"c64", "mos6526", 1},
	{"c64", "c64_cartridges", 0},
	{"c64", "mos6510", 0},
	{"c64", "testbench_throttle", 0},
	{"c64", "testbench_sid", 0},
	{"c64", "c64_ram", 0},
	{"c64", "c64_color_ram", 0},
	{"c64", "c64_roms", 0},
	{"c64", "c64_pla", 0},
	{"c64", "c64_keyboard", 0},
	{"c64", "c64_joystick", 0},
	{"c64", "c64_joystick", 1},
	{"c64", "quartz", 0},
}

func init() {
	registry.RegisterComponentFactory(&simpleFactory{id: "testbench_throttle", create: func(p references.IComponent, f references.IComponentFactory, label string, instance int) references.IComponent {
		return newFastThrottle(p, f, label, instance)
	}})
	registry.RegisterComponentFactory(&simpleFactory{id: "testbench_sid", create: func(p references.IComponent, f references.IComponentFactory, label string, instance int) references.IComponent {
		return newDebugCartSID(p, f, label, instance)
	}})
}

type simpleFactory struct {
	id     string
	create func(references.IComponent, references.IComponentFactory, string, int) references.IComponent
}

func (f *simpleFactory) Identifier() string { return f.id }
func (f *simpleFactory) Create(p references.IComponent, factory references.IComponentFactory, label string, instance int) references.IComponent {
	return f.create(p, factory, label, instance)
}

// ---------------------------------------------------------------- throttle

type fastThrottle struct {
	*component.BaseComponent
	counter uint64
}

func newFastThrottle(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *fastThrottle {
	t := &fastThrottle{BaseComponent: component.NewBaseComponent()}
	t.BaseComponent.Register(factory, parent, "testbench_throttle", instance, t, references.IdIThrottle(t, label, instance))
	return t
}

func (t *fastThrottle) Setup() error                                 { return nil }
func (t *fastThrottle) Bind(references.IThrottleSocket, int64) error { return nil }
func (t *fastThrottle) Connect() error                               { return nil }
func (t *fastThrottle) Counter() uint64                              { return t.counter }
func (t *fastThrottle) Update()                                      { t.counter++ }
func (t *fastThrottle) Internal() bool                               { return false }
func (t *fastThrottle) Emulate()                                     {}
func (t *fastThrottle) EmulationRequired() bool                      { return false }
func (t *fastThrottle) Reset()                                       {}

// ---------------------------------------------------------------- SID + debug cart

type debugCartSID struct {
	*component.BaseComponent
	sid      *mos6581.SID
	exited   bool
	exitCode uint8
}

func newDebugCartSID(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *debugCartSID {
	d := &debugCartSID{BaseComponent: component.NewBaseComponent()}
	// the real SID is not a child of the board: the board sees the debug cart in its place
	d.sid = mos6581.NewSID(nil, factory, label, instance)
	d.BaseComponent.Register(factory, parent, "testbench_sid", instance, d, references.IdIMos6581(d, label, instance))
	return d
}

func (d *debugCartSID) Setup() error { return d.sid.Setup() }
func (d *debugCartSID) Bind(s references.IMos6581Socket, fragFreq int, rasters int) error {
	return d.sid.Bind(s, fragFreq, rasters)
}
func (d *debugCartSID) Connect() error          { return d.sid.Connect() }
func (d *debugCartSID) Internal() bool          { return false }
func (d *debugCartSID) Emulate()                { d.sid.Emulate() }
func (d *debugCartSID) EmulationRequired() bool { return d.sid.EmulationRequired() }
func (d *debugCartSID) Reset()                  { d.sid.Reset() }
func (d *debugCartSID) SetPotX(x uint8)         { d.sid.SetPotX(x) }
func (d *debugCartSID) SetPotY(y uint8)         { d.sid.SetPotY(y) }
func (d *debugCartSID) Prepare()                { d.sid.Prepare() }
func (d *debugCartSID) Update()                 { d.sid.Update() }
func (d *debugCartSID) ReadRegister(addr uint16) uint8 {
	return d.sid.ReadRegister(addr)
}
func (d *debugCartSID) WriteRegister(addr uint16, data uint8) {
	if addr == debugCartAddr && !d.exited {
		d.exited = true
		d.exitCode = data
	}
	d.sid.WriteRegister(addr, data)
}

// ---------------------------------------------------------------- display

type frameBuffer struct {
	pix []uint8
}

func (f *frameBuffer) SetArray(idx int, data *[]uint8, width int) {
	if idx < 0 || idx+width > len(f.pix) {
		return
	}
	copy(f.pix[idx:idx+width], (*data)[:width])
}

type graphicFactory struct{}

// ---------------------------------------------------------------- machine

// screenText converts the VIC screen codes of a GetText() buffer into the
// text the C64 would print on screen. At power-on the VIC uses the
// upper/graphics charset ($D018=$15), in which screen codes $01-$1A are the
// uppercase letters 'A'-'Z', $20-$3F match the printable ASCII range and $00
// is '@' (the BASIC banner "READY." is stored as $12 $05 $01 $04 $19 $2E).
// Codes outside the printable range become '#'.
func screenText(raw []byte) string {
	out := make([]byte, 0, len(raw))
	for _, c := range raw {
		switch {
		case c == 0x00:
			out = append(out, '@')
		case c >= 0x01 && c <= 0x1A:
			out = append(out, byte('A'+c-0x01))
		case c >= 0x20 && c <= 0x3F:
			out = append(out, c)
		default:
			out = append(out, '#')
		}
	}
	return string(out)
}

type machine struct {
	board references.IC64Board
	ram   references.IC64Ram
	sid   *debugCartSID
	vic   *mos6569.VIC
	frame *frameBuffer
	// trace, when non-nil, receives one snapshot per emulated cycle.
	trace []mos6569.TraceSnapshot
	// traceWindow, when set, restricts tracing to the raster Y band
	// [traceY0, traceY1] (inclusive).
	traceWindow bool
	traceY0     int
	traceY1     int
	frames      int
}

func (m *machine) VBlank()                 { m.frames++ }
func (m *machine) LedActivity(uint8, bool) {}

func newMachine() (*machine, error) {
	cfg := config.New()
	cfg.DisableJiffy()
	m := &machine{frame: &frameBuffer{pix: make([]uint8, frameWidth*frameHeight*4)}}
	hwFactory := hardware.NewFactory(m.frame, null_audio_render.NewAudio(), cfg)
	var root references.IComponent
	var hw []references.IComponent
	for _, h := range testHardware {
		comp, err := hwFactory.Create(root, h.label, h.id, h.instance)
		if err != nil {
			return nil, err
		}
		if root == nil {
			root = comp
		}
		if s, ok := comp.(*debugCartSID); ok {
			m.sid = s
		}
		if v, ok := comp.(*mos6569.VIC); ok {
			m.vic = v
		}
		if r, ok := comp.(references.IC64Ram); ok {
			m.ram = r
		}
		hw = append(hw, comp)
	}
	for _, c := range hw {
		if err := c.Setup(); err != nil {
			return nil, err
		}
	}
	for _, c := range hw {
		if err := c.Connect(); err != nil {
			return nil, err
		}
	}
	board, ok := root.(references.IC64Board)
	if !ok {
		return nil, fmt.Errorf("root is not a board")
	}
	m.board = board
	if err := board.Wire(m); err != nil {
		return nil, err
	}
	if err := board.Start(); err != nil {
		return nil, err
	}
	return m, nil
}

// run emulates up to `cycles` cycles or until the debug cart is written.
// Returns the cycles emulated.
func (m *machine) run(cycles int) int {
	for i := 0; i < cycles; i++ {
		m.board.Emulate()
		if m.sid.exited {
			return i + 1
		}
	}
	return cycles
}

// recordTrace installs the VIC trace hook if a trace window is set, and
// appends one snapshot per cycle to m.trace. The hook filters on the raster Y
// band [traceY0, traceY1]; RasterX is not filtered because the divergence of
// interest is a horizontal shift within a line.
func (m *machine) recordTrace() {
	if m.vic == nil || !m.traceWindow {
		return
	}
	m.vic.SetTraceHook(func(s *mos6569.TraceSnapshot) {
		if int(s.Raster) < m.traceY0 || int(s.Raster) > m.traceY1 {
			return
		}
		m.trace = append(m.trace, *s)
	})
}

// startTrace enables tracing for the window [traceY0, traceY1]. It must be
// called before the emulation starts.
func (m *machine) startTrace(y0, y1 int) {
	m.traceWindow = true
	m.traceY0 = y0
	m.traceY1 = y1
	m.recordTrace()
}

// autostart does what VICE's autostart in "inject" mode does: waits for
// READY, copies the program into RAM, sets the BASIC pointers and puts
// "RUN<return>" in the KERNAL keyboard buffer ($0277, count in $C6).
// Returns the cycles emulated.
func (m *machine) autostart(program []byte, maxCycles int) (int, error) {
	if len(program) < 3 {
		return 0, fmt.Errorf("invalid prg")
	}
	cycles := 0
	for frames := m.frames; ; {
		m.board.Emulate()
		cycles++
		if m.frames != frames {
			frames = m.frames
			if strings.Contains(screenText(m.board.GetText()), "READY.") {
				break
			}
		}
		if cycles >= maxCycles {
			return cycles, fmt.Errorf("READY not reached")
		}
	}
	start := uint16(program[0]) | uint16(program[1])<<8
	if int(start)+len(program)-2 > 0x10000 {
		return cycles, fmt.Errorf("prg too large")
	}
	prg.NewObserver(m.ram).Inject(false, start, program[2:])
	for i, c := range []uint8{'R', 'U', 'N', 0x0d} {
		m.ram.Write(0x0277+uint16(i), c)
	}
	m.ram.Write(0xc6, 4)
	return cycles, nil
}
