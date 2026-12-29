// timing_unit.go — ULA timing engine (Fase 6).
//
// Implements the cycle-accurate T-state machine of the Ferranti ULA per
// design.md §5:
//
//   - hcT (0..223): horizontal counter, T-states within the scanline.
//   - vc  (0..311): vertical counter, scanline within the frame.
//   - fc  (0..31):  field/attribute-frame counter, advances on vc wrap;
//     the attribute LUT swaps on fc wrap (currAttrLUT = &attrPairRGBA[fc>>4]).
//
//   - /INT pulse (design.md §5.6): asserted LOW for 32 T-states:
//       Late  (default): vc=248, hcT=0..31
//       Early           : vc=248, hcT=1..32
//     T-states to /INT start: 14336 (Late) / 14335 (Early).
//
//   - Contention (design.md §5.4): memory contention delays 6,5,4,3,2,1,0,0
//     on hcT 0..127 for vc 0..191 (visible area); I/O contention on even
//     ports in the $4000-$7FFF range.
//
// All counters advance exactly once per Emulate() call (= 1 T-state).
// The event order inside each T-state follows design.md §5.5:
//
//  1. stall countdown /INT line management
//  2. NZB slot dispatch (currLinePhases[hcT])
//  3. audio accumulate
//  4. counter advance (hcT/vc/fc) and per-line state (currLinePhases,
//     currContentionRow, currVRAMRow, yOut)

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

// TimingUnit owns the frame/line/field counters and the /INT generator.
// It is embedded into ULA by pointer for phase 6; the design.md §6 split
// into a separate internal component is a later refinement.
type TimingUnit struct {
	hcT          uint16 // 0..223: T-state within scanline
	vc           uint16 // 0..311: scanline within frame
	fc           uint8  // 0..31: attribute-frame counter
	frameCount   uint32 // frames since Reset (flash inversion clock)
	earlyTiming  bool   // false = Late (default), true = Early profile
	intActive    bool   // true while /INT is asserted (LOW on the socket)
	intEndHC     uint16 // hcT at which the current /INT pulse ends
	stallRemain  uint8  // contention stall T-states remaining
	stallPending bool   // a stall is queued (consumed by the next Emulate)
	cpuStalled   bool   // last CPUStall() state (socket notified on change)
}

// NewTimingUnit creates a timing unit in Late profile, counters at origin.
func NewTimingUnit() *TimingUnit {
	return &TimingUnit{}
}

func (t *TimingUnit) Setup() error {
	return nil
}

// reset realigns the counters on the /INT origin (design.md §4.4, D5):
// (vc=248, hcT=0) for Late, (vc=248, hcT=1) for Early, so the first
// Emulate() after Reset() is tFrame = 0 (the /INT falling edge), as the ZX
// Spectrum test suites assume. NewTimingUnit leaves the counters at (0,0):
// the board performs the power-on Reset().
func (t *TimingUnit) reset() {
	t.hcT = t.intStartHC()
	t.vc = interruptLine
	t.fc = 0
	t.frameCount = 0
	t.intActive = false
	t.intEndHC = 0
	t.stallRemain = 0
	t.stallPending = false
	t.cpuStalled = false
}

func (t *TimingUnit) GetVC() uint16 {
	return t.vc
}

// warmReset keeps vc/hcT/fc in place but clears the stall state
// (design.md §9.2: WarmReset "mantiene vc, hcT, fc invariati ma azzera
// cpuStallRemaining").
func (t *TimingUnit) warmReset() {
	t.stallRemain = 0
	t.stallPending = false
	t.cpuStalled = false
}

// resetWithStallClear clears the stall state and notifies the socket if the
// CPU was previously stalled (so the master loop resumes the CPU clock).
func (t *TimingUnit) resetWithStallClear(socket references.IFerrantiULASocket) {
	if t.cpuStalled {
		socket.CPUStall(false)
	}
	t.reset()
}

// warmResetWithStallClear clears the stall state (keeping counters in place)
// and notifies the socket if the CPU was previously stalled.
func (t *TimingUnit) warmResetWithStallClear(socket references.IFerrantiULASocket) {
	if t.cpuStalled {
		socket.CPUStall(false)
	}
	t.warmReset()
}

func (t *TimingUnit) SetEarlyTiming(early bool) {
	t.earlyTiming = early
}

// ---------------------------------------------------------------------------
// Contention stall (design.md §5.4/§5.5)
// ---------------------------------------------------------------------------

// requestStall queues a contention stall of n T-states. n==0 is a no-op.
// The stall is consumed at the start of the next Emulate() call, so the
// CPU clock freezes for exactly n T-states while audio and /INT keep
// running (design.md §5.5).
func (t *TimingUnit) requestStall(n uint8) {
	if n == 0 {
		return
	}
	t.stallRemain += n
	t.stallPending = true
}

// stallStep consumes one T-state of the pending stall and reports whether
// the CPU clock must remain stopped this T-state. The countdown only starts
// when a stall is pending; the ULA keeps running (audio, /INT, and hcT/vc/fc
// counters advance) during the stall (design.md §5.5).
//
// The CPU is stalled for exactly n T-states: the T-state where stallRemain
// transitions from 1 to 0 is still a stall T-state (the CPU resumes on the
// next call when stallRemain == 0).
func (t *TimingUnit) stallStep() (stalled bool) {
	if t.stallPending {
		t.stallPending = false
	}
	if t.stallRemain == 0 {
		return false
	}
	// Decrement; the current T-state is still stalled if we had a positive count.
	stalled = t.stallRemain > 0
	t.stallRemain--
	return stalled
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

// intShouldStart reports whether /INT must be asserted on this T-state.
func (t *TimingUnit) intShouldStart(vc, hcT uint16) bool {
	return vc == interruptLine && hcT == t.intStartHC()
}

// intShouldEnd reports whether the current /INT pulse must be released.
func (t *TimingUnit) intShouldEnd(hcT uint16) bool {
	return t.intActive && hcT == t.intEndHC
}

// flashActive reports the flash phase driven by the field counter
// (design.md §5.5: fc >> 4): frames 0..15 inactive, 16..31 active.
func (t *TimingUnit) flashActive() bool {
	return t.fc&flashPeriod != 0
}
