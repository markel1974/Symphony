// timing_unit.go — ULA timing engine.
//
// Implements the cycle-accurate T-state machine of the Ferranti ULA per
// design.md §5:
//
//   - hcT (0..223): horizontal counter, T-states within the scanline.
//   - vc  (0..311): vertical counter, scanline within the frame.
//   - fc  (0..31):  field counter, advances on vc wrap; fc >> 4 is the
//     flash phase.
//
//   - /INT pulse (design.md §5.6): asserted LOW for 32 T-states:
//       Late  (default): vc=248, hcT=0..31
//       Early           : vc=248, hcT=1..32
//     T-states to /INT start: 14336 (Late) / 14335 (Early).
//
// Encapsulation: every timing state field is private to this unit. The
// unit owns the socket notifications driven by the counters (IRQTrigger /
// IRQClear / VBlank); the ULA drives it through BeginTState() and Advance()
// and the other blocks read the position through the query methods. The
// CPU clock gating (stall) is the contention block's (ContentionUnit).
//
// Per T-state (design.md §5.5), the ULA calls:
//
//  1. contention.BeginTState(): stall countdown, CPU stall edge
//  2. timing.BeginTState(): /INT edges
//  3. (video / audio slots, reading HC/VC)
//  4. timing.Advance(): hcT/vc/fc advance, VBlank once per frame

package ferranti_ula_rev1

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// ---------------------------------------------------------------------------
// Frame constants (design.md §5.1)
// ---------------------------------------------------------------------------

const (
	hcMax        = 224           // T-states per scanline (hcT: 0..223)
	vcMax        = 312           // scanlines per frame (vc: 0..311)
	frameTotalTS = hcMax * vcMax // 69888 T-states per PAL frame

	visibleLines   = 192 // visible scanlines (vc: 0..191)
	interruptLine  = 248 // vc at which /INT is generated
	interruptWidth = 32  // /INT asserted LOW for 32 T-states

	flashPeriod = 16 // flash toggles every 16 frames (69888*16 T-states)
)

// ---------------------------------------------------------------------------
// Timing state
// ---------------------------------------------------------------------------

// TimingUnit owns the frame/line/field counters, the /INT generator and
// the VBlank notification. The CPU clock gating (stall) belongs to the
// contention block (ContentionUnit), as on the chip.
type TimingUnit struct {
	*component.BaseComponent
	reflect       *TimingUnitReflect
	socket        references.IFerrantiULASocket
	hcT           uint16 // symphony:export readonly hcT is the T-state within the scanline (0..223).
	vc            uint16 // symphony:export readonly vc is the scanline within the frame (0..311); video and contention follow it per line.
	fc            uint8  // symphony:export readonly fc is the field counter (0..31, fc >> 4 = flash phase).
	frameCount    uint32 // symphony:export frameCount counts the frames since Reset.
	earlyTiming   bool   // symphony:export earlyTiming selects the timing profile: false = Late (default), true = Early.
	intActive     bool   // symphony:export readonly intActive is true while /INT is asserted (LOW on the socket).
	intEndHC      uint16 // symphony:export readonly intEndHC is the hcT at which the current /INT pulse ends.
	vBlankPending bool   // symphony:export readonly vBlankPending is set at /INT start; VBlank() fires at the frame wrap.
	clock         uint64 // symphony:export readonly clock counts the T-states since construction: monotonic, never rewound (not even by Reset).
}

// NewTimingUnit creates a timing unit in Late profile, counters at origin.
// The board performs the power-on Reset() that aligns them on /INT.
func NewTimingUnit(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *TimingUnit {
	t := &TimingUnit{
		BaseComponent: component.NewBaseComponent(),
	}
	t.BaseComponent.Register(factory, parent, "timing", instance, t, references.IdInternalComponent(label, instance, "TimingUnit"))
	t.reflect = NewTimingUnitReflect(t)
	return t
}

// Setup completes the unit configuration (nothing to precompute).
func (t *TimingUnit) Setup() error {
	return nil
}

// Connect establishes runtime connections (none: the ULA wires the unit).
func (t *TimingUnit) Connect() error {
	return nil
}

// Internal reports that the unit is an internal block of the ULA.
func (t *TimingUnit) Internal() bool {
	return true
}

// EmulationRequired returns false: the ULA drives the unit every T-state.
func (t *TimingUnit) EmulationRequired() bool {
	return false
}

// Emulate does nothing (see EmulationRequired).
func (t *TimingUnit) Emulate() {
}

// Bind attaches the socket that receives the time-driven notifications.
func (t *TimingUnit) Bind(socket references.IFerrantiULASocket) {
	t.socket = socket
}

// SetEarlyTiming selects the Early (true) or Late (false) /INT profile.
func (t *TimingUnit) SetEarlyTiming(early bool) {
	t.earlyTiming = early
}

// ---------------------------------------------------------------------------
// Reset semantics (design.md §4.4)
// ---------------------------------------------------------------------------

// Reset performs the power-on reset: releases /INT and realigns the
// counters on the /INT origin, so the first T-state after Reset() is
// tFrame = 0 (the /INT falling edge). WarmReset has no timing counterpart:
// the real chip has no /RESET pin, counters and /INT keep running.
func (t *TimingUnit) Reset() {
	t.reset()
	t.socket.IRQClear()
}

// reset realigns the counters on the /INT origin (design.md §4.4, D5):
// (vc=248, hcT=0) for Late, (vc=248, hcT=1) for Early.
func (t *TimingUnit) reset() {
	t.hcT = t.intStartHC()
	t.vc = interruptLine
	t.fc = 0
	t.frameCount = 0
	t.intActive = false
	t.intEndHC = 0
	t.vBlankPending = false
}

// ---------------------------------------------------------------------------
// Queries
// ---------------------------------------------------------------------------

// GetClock returns the absolute T-state count since construction. It is
// monotonic across Reset, so the timestamps given to the socket (AudioOut)
// never go backwards.
func (t *TimingUnit) GetClock() uint64 {
	return t.clock
}

// GetHCT returns the current T-state within the scanline (0..223).
func (t *TimingUnit) GetHCT() uint16 {
	return t.hcT
}

// GetVC returns the current scanline within the frame (0..311).
func (t *TimingUnit) GetVC() uint16 {
	return t.vc
}

func (t *TimingUnit) GetFC() uint8 {
	return t.fc
}

// IsIRQActive reports whether /INT is currently asserted.
func (t *TimingUnit) IsIRQActive() bool {
	return t.intActive
}

// ---------------------------------------------------------------------------
// Per-T-state machine
// ---------------------------------------------------------------------------

// BeginTState runs the /INT line management at the start of a T-state
// (design.md §5.5 step 2): assert at the pulse start, release after 32
// T-states. /INT runs even while the CPU is stalled.
func (t *TimingUnit) BeginTState() {
	if t.intStart() {
		t.socket.IRQTrigger()
	}
	if t.intEnd() {
		t.socket.IRQClear()
	}
}

// Advance moves the counters by one T-state (never frozen: the ULA keeps
// running during CPU stalls). It reports whether a new scanline and/or a
// new frame started; at the frame wrap it notifies VBlank once per frame.
func (t *TimingUnit) Advance() (newLine bool, newFrame bool) {
	t.clock++
	t.hcT++
	if t.hcT < hcMax {
		return false, false
	}
	t.hcT = 0
	t.vc++
	if t.vc < vcMax {
		return true, false
	}
	t.vc = 0
	t.fc = (t.fc + 1) & 31
	t.frameCount++
	if t.vBlankPending {
		t.vBlankPending = false
		t.socket.VBlank()
	}
	return true, true
}

// ---------------------------------------------------------------------------
// /INT generation (design.md §5.6)
// ---------------------------------------------------------------------------

// intStartHC returns the hcT at which the /INT pulse starts for the current
// profile: Late -> 0, Early -> 1.
func (t *TimingUnit) intStartHC() uint16 {
	if t.earlyTiming {
		return 1
	}
	return 0
}

// intStart asserts /INT when the current T-state is the pulse start and
// reports the edge.
func (t *TimingUnit) intStart() bool {
	if t.vc == interruptLine && t.hcT == t.intStartHC() {
		t.intActive = true
		t.intEndHC = t.hcT + interruptWidth
		t.vBlankPending = true
		return true
	}
	return false
}

// intEnd releases /INT when the pulse is over and reports the edge.
func (t *TimingUnit) intEnd() bool {
	if t.intActive && t.hcT == t.intEndHC {
		t.intActive = false
		return true
	}
	return false
}
