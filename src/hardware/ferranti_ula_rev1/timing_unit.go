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
//   - CPU stall (design.md §5.4/§5.5): contention delays queued by the ULA
//     bus paths; the CPU clock is gated while the stall counts down.
//
// Encapsulation: every timing state field is private to this unit. The
// unit owns the socket notifications that are pure functions of time
// (IRQTrigger / IRQClear / CPUStall / VBlank); the ULA drives it through
// BeginTState() and Advance() and reads it through the query methods.
//
// Per T-state (design.md §5.5), the ULA calls:
//
//  1. BeginTState(): stall countdown, /INT edges, CPU stall edge
//  2. (video / audio slots, reading HC/VC)
//  3. Advance(): hcT/vc/fc advance, VBlank once per frame

package ferranti_ula_rev1

import "github.com/markel1974/symphony/src/references"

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

// TimingUnit owns the frame/line/field counters, the /INT generator, the
// CPU stall countdown and the time-driven socket notifications.
type TimingUnit struct {
	socket        references.IFerrantiULASocket
	hcT           uint16 // 0..223: T-state within scanline
	vc            uint16 // 0..311: scanline within frame
	fc            uint8  // 0..31: field counter (fc >> 4 = flash phase)
	frameCount    uint32 // frames since Reset
	earlyTiming   bool   // false = Late (default), true = Early profile
	intActive     bool   // true while /INT is asserted (LOW on the socket)
	intEndHC      uint16 // hcT at which the current /INT pulse ends
	vBlankPending bool   // set at /INT start; VBlank() fires at the frame wrap
	stallRemain   uint8  // contention stall T-states remaining
	stallPending  bool   // a stall is queued (consumed by the next T-state)
	cpuStalled    bool   // last CPUStall() state (socket notified on change)
}

// NewTimingUnit creates a timing unit in Late profile, counters at origin.
// The board performs the power-on Reset() that aligns them on /INT.
func NewTimingUnit() *TimingUnit {
	return &TimingUnit{}
}

// Setup completes the unit configuration (nothing to precompute).
func (t *TimingUnit) Setup() error {
	return nil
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

// Reset performs the power-on reset: releases a stalled CPU, releases /INT
// and realigns the counters on the /INT origin, so the first T-state after
// Reset() is tFrame = 0 (the /INT falling edge).
func (t *TimingUnit) Reset() {
	if t.cpuStalled {
		t.socket.CPUStall(false)
	}
	t.reset()
	t.socket.IRQClear()
}

// WarmReset releases a stalled CPU and clears the stall state; counters and
// /INT keep running (the real chip has no /RESET pin).
func (t *TimingUnit) WarmReset() {
	if t.cpuStalled {
		t.socket.CPUStall(false)
	}
	t.warmReset()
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
	t.warmReset()
}

// warmReset clears the stall state only.
func (t *TimingUnit) warmReset() {
	t.stallRemain = 0
	t.stallPending = false
	t.cpuStalled = false
}

// ---------------------------------------------------------------------------
// Queries
// ---------------------------------------------------------------------------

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

// IsVisibleLine reports whether the current scanline is a paper line.
func (t *TimingUnit) IsVisibleLine() bool {
	return t.vc < visibleLines
}

// IsCPUClockStopped reports whether the CPU clock is gated by a stall.
func (t *TimingUnit) IsCPUClockStopped() bool {
	return t.stallPending || t.stallRemain > 0 || t.cpuStalled
}

// IsIRQActive reports whether /INT is currently asserted.
func (t *TimingUnit) IsIRQActive() bool {
	return t.intActive
}

// ---------------------------------------------------------------------------
// Per-T-state machine
// ---------------------------------------------------------------------------

// BeginTState runs the time-driven events at the start of a T-state
// (design.md §5.5 steps 1-2): stall countdown, /INT assert/release and the
// CPU stall edge notification. /INT runs even while the CPU is stalled.
func (t *TimingUnit) BeginTState() {
	stalled := t.stallStep()

	if t.intStart() {
		t.socket.IRQTrigger()
	}
	if t.intEnd() {
		t.socket.IRQClear()
	}
	if stalled != t.cpuStalled {
		t.cpuStalled = stalled
		t.socket.CPUStall(stalled)
	}
}

// Advance moves the counters by one T-state (never frozen: the ULA keeps
// running during CPU stalls). It reports whether a new scanline and/or a
// new frame started; at the frame wrap it notifies VBlank once per frame.
func (t *TimingUnit) Advance() (newLine bool, newFrame bool) {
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
// Contention stall (design.md §5.4/§5.5)
// ---------------------------------------------------------------------------

// RequestStall queues a contention stall of n T-states. n==0 is a no-op.
// The stall is consumed starting from the next T-state, so the CPU clock
// freezes for exactly n T-states while audio and /INT keep running.
func (t *TimingUnit) RequestStall(n uint8) {
	if n == 0 {
		return
	}
	t.stallRemain += n
	t.stallPending = true
}

// stallStep consumes one T-state of the pending stall and reports whether
// the CPU clock must remain stopped this T-state. The T-state where
// stallRemain transitions from 1 to 0 is still a stall T-state.
func (t *TimingUnit) stallStep() bool {
	t.stallPending = false
	if t.stallRemain == 0 {
		return false
	}
	t.stallRemain--
	return true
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
