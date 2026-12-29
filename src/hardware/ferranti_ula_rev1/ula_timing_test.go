// ula_timing_test.go — Fase 6 timing tests.
//
// Verifies the T-state machine per design.md §5:
//   - counter advance (hcT/vc/fc) and frame boundary at 69888 T-states
//   - /INT pulse position and width (Late/Early profiles)
//   - memory contention delay table (6,5,4,3,2,1,0,0 on hcT 0..127, vc 0..191)
//   - I/O contention mode classification
//   - Reset/WarmReset counter semantics
//   - flash inversion clock

package ferranti_ula_rev1

import (
	"testing"
)

// ---------------------------------------------------------------------------
// Counter advance
// ---------------------------------------------------------------------------

// TestTimingCounters verifies hcT/vc/fc advance correctly through a frame.
func TestTimingCounters(t *testing.T) {
	u := newTestULA()

	// One frame = 69888 T-states = 312 lines * 224 T-states.
	for i := 0; i < frameTotalTS; i++ {
		u.Emulate()
	}
	// After exactly one frame, counters must be back at origin.
	if u.timing.hcT != 0 || u.timing.vc != 0 {
		t.Errorf("after 1 frame: hcT=%d vc=%d, want 0/0", u.timing.hcT, u.timing.vc)
	}
	if u.timing.fc != 1 {
		t.Errorf("fc after 1 frame: %d, want 1", u.timing.fc)
	}
	if u.timing.frameCount != 1 {
		t.Errorf("frameCount: %d, want 1", u.timing.frameCount)
	}
}

// TestTimingHalfFrame verifies mid-frame counter values.
func TestTimingHalfFrame(t *testing.T) {
	u := newTestULA()

	// Advance 156 lines = 156*224 = 34944 T-states.
	for i := 0; i < 156*hcMax; i++ {
		u.Emulate()
	}
	if u.timing.vc != 156 || u.timing.hcT != 0 {
		t.Errorf("after 156 lines: vc=%d hcT=%d, want 156/0", u.timing.vc, u.timing.hcT)
	}
}

// TestTimingScanlineBoundary verifies hcT wraps at 224 and vc advances.
func TestTimingScanlineBoundary(t *testing.T) {
	u := newTestULA()

	// 223 T-states: hcT should be 223.
	for i := 0; i < 223; i++ {
		u.Emulate()
	}
	if u.timing.hcT != 223 {
		t.Errorf("hcT after 223: %d, want 223", u.timing.hcT)
	}
	// 224th T-state: hcT wraps to 0, vc advances to 1.
	u.Emulate()
	if u.timing.hcT != 0 || u.timing.vc != 1 {
		t.Errorf("after wrap: hcT=%d vc=%d, want 0/1", u.timing.hcT, u.timing.vc)
	}
}

// ---------------------------------------------------------------------------
// /INT generation
// ---------------------------------------------------------------------------

// fakeIntSocket records /INT assertions and CPU stall edges.
type fakeIntSocket struct {
	irqTriggered  int
	irqCleared    int
	vBlankCount   int
	stallCalls    int
	cpuStallState bool
}

func (s *fakeIntSocket) IRQTrigger() { s.irqTriggered++ }
func (s *fakeIntSocket) IRQClear()   { s.irqCleared++ }
func (s *fakeIntSocket) CPUStall(stall bool) {
	s.stallCalls++
	s.cpuStallState = stall
}
func (s *fakeIntSocket) VBlank() { s.vBlankCount++ }

// TestTimingInterruptLate verifies the Late profile /INT pulse:
// asserted at (vc=248, hcT=0), released after 32 T-states.
func TestTimingInterruptLate(t *testing.T) {
	u := newTestULA()
	sock := &fakeIntSocket{}
	u.Bind(sock)

	// Run to just before vc=248, hcT=0: 248*224 = 55552 T-states.
	for i := 0; i < 248*hcMax; i++ {
		u.Emulate()
	}
	if sock.irqTriggered != 0 {
		t.Errorf("IRQ triggered before vc=248: %d", sock.irqTriggered)
	}

	// The next T-state is (vc=248, hcT=0): /INT must assert.
	u.Emulate()
	if sock.irqTriggered != 1 {
		t.Errorf("IRQ not triggered at vc=248 hcT=0: %d", sock.irqTriggered)
	}
	if !u.timing.intActive {
		t.Error("intActive false at pulse start")
	}

	// Pulse lasts 32 T-states: released at hcT=32.
	for i := 0; i < 31; i++ {
		u.Emulate()
	}
	if !u.timing.intActive {
		t.Error("intActive false during pulse")
	}
	u.Emulate() // hcT=32
	if u.timing.intActive {
		t.Error("intActive still true at hcT=32")
	}
	if sock.irqCleared != 1 {
		t.Errorf("IRQ cleared count: %d, want 1", sock.irqCleared)
	}
}

// TestTimingInterruptEarly verifies the Early profile /INT pulse:
// asserted at (vc=248, hcT=1), released at hcT=33.
func TestTimingInterruptEarly(t *testing.T) {
	u := newTestULA()
	u.SetEarlyTiming(true)
	sock := &fakeIntSocket{}
	u.Bind(sock)

	// Run up to (vc=248, hcT=0) not yet executed: 248*224 T-states.
	for i := 0; i < 248*hcMax; i++ {
		u.Emulate()
	}

	// Execute (vc=248, hcT=0): Early must NOT assert here.
	u.Emulate()
	if sock.irqTriggered != 0 {
		t.Error("Early profile: IRQ triggered at hcT=0, want hcT=1")
	}

	// Execute (vc=248, hcT=1): /INT asserts.
	u.Emulate()
	if sock.irqTriggered != 1 {
		t.Errorf("Early: IRQ not triggered at hcT=1: %d", sock.irqTriggered)
	}

	// hcT=2..32: still asserted (32 T-states total: hcT 1..32).
	for i := 0; i < 31; i++ {
		u.Emulate()
	}
	if !u.timing.intActive {
		t.Error("Early: intActive released before hcT=33")
	}
	u.Emulate() // execute hcT=33: released
	if u.timing.intActive {
		t.Error("Early: intActive still true at hcT=33")
	}
}

// TestIRQActiveFollowsINTPulse verifies IsIRQActive() mirrors the /INT line:
// true for exactly 32 T-states from the start of the pulse, false before and
// after, and again true only on the next frame's pulse (design.md §5.1).
func TestIRQActiveFollowsINTPulse(t *testing.T) {
	for _, early := range []bool{false, true} {
		u := newTestULA()
		u.SetEarlyTiming(early)
		u.Reset() // first Emulate() is the /INT falling edge

		for frame := 0; frame < 2; frame++ {
			active := 0
			for i := 0; i < frameTotalTS; i++ {
				u.Emulate()
				if u.IsIRQActive() {
					if i >= interruptWidth {
						t.Fatalf("early=%v frame %d: IRQ still active %d T-states after the edge", early, frame, i)
					}
					active++
				}
			}
			if active != interruptWidth {
				t.Errorf("early=%v frame %d: IRQ active for %d T-states, want %d", early, frame, active, interruptWidth)
			}
		}
		if u.IsIRQActive() {
			t.Errorf("early=%v: IRQ active between pulses", early)
		}
	}
}

// TestTimingInterruptPerFrame verifies /INT fires once per frame.
func TestTimingInterruptPerFrame(t *testing.T) {
	u := newTestULA()
	sock := &fakeIntSocket{}
	u.Bind(sock)

	// Two full frames.
	for i := 0; i < 2*frameTotalTS; i++ {
		u.Emulate()
	}
	if sock.irqTriggered != 2 {
		t.Errorf("IRQ triggers over 2 frames: %d, want 2", sock.irqTriggered)
	}
	if sock.vBlankCount != 2 {
		t.Errorf("VBlank calls over 2 frames: %d, want 2", sock.vBlankCount)
	}
}

// ---------------------------------------------------------------------------
// Contention tables
// ---------------------------------------------------------------------------

// TestContentionMemDelay verifies the memory contention pattern:
// 6,5,4,3,2,1,0,0 repeating on hcT 0..127 for vc 0..191; zero elsewhere.
func TestContentionMemDelay(t *testing.T) {
	c := NewContentionUnit(NewTimingUnit())

	// Visible line: pattern on hcT 0..127.
	pattern := []uint8{6, 5, 4, 3, 2, 1, 0, 0}
	for hcT := uint16(0); hcT < 128; hcT++ {
		want := pattern[hcT&7]
		if got := memAt(c, hcT); got != want {
			t.Errorf("vc=0 hcT=%d: MemDelay=%d, want %d", hcT, got, want)
		}
	}
	// hcT >= 128: never contended.
	for hcT := uint16(128); hcT < hcMax; hcT++ {
		if got := memAt(c, hcT); got != 0 {
			t.Errorf("vc=0 hcT=%d: MemDelay=%d, want 0", hcT, got)
		}
	}

	// Non-visible line (vc=200): no contention anywhere.
	rowAt(c, 200)
	for hcT := uint16(0); hcT < hcMax; hcT++ {
		if got := memAt(c, hcT); got != 0 {
			t.Errorf("vc=200 hcT=%d: MemDelay=%d, want 0", hcT, got)
		}
	}
}

// TestContentionIOMode verifies port classification.
func TestContentionIOMode(t *testing.T) {
	cases := []struct {
		port uint16
		mode ContentionMode
	}{
		{0xFE, ModeEvenHigh},   // $00FE: even, in $4000-$7FFF? No! $00FE & 0xC000 = 0
		{0x40FE, ModeEvenHigh}, // $40FE: even, high region
		{0x7FFE, ModeEvenHigh}, // $7FFE: even, high region
		{0xBFFE, ModeEvenHigh}, // $BFFE: even, high region (0xBFFE & 0xC000 = 0x8000? no)
	}
	// Wait — let me recompute: 0xFE & 0xC000 = 0x0000 => not high.
	// 0x40FE & 0xC000 = 0x4000 => high.
	// 0x7FFE & 0xC000 = 0x4000? 0x7FFE = 0111 1111 1111 1110; & 0xC000 = 0100 0000 0000 0000 = 0x4000 => high.
	// 0xBFFE & 0xC000 = 0xBFFE = 1011 1111 1111 1110; & 0xC000 = 1000 0000 0000 0000 = 0x8000 => not high.
	_ = cases

	if PortMode(0x00FE) != ModeEvenLow {
		t.Errorf("$00FE: mode=%d, want EvenLow", PortMode(0x00FE))
	}
	if PortMode(0x40FE) != ModeEvenHigh {
		t.Errorf("$40FE: mode=%d, want EvenHigh", PortMode(0x40FE))
	}
	if PortMode(0x7FFE) != ModeEvenHigh {
		t.Errorf("$7FFE: mode=%d, want EvenHigh", PortMode(0x7FFE))
	}
	if PortMode(0x00FF) != ModeOddLow {
		t.Errorf("$00FF: mode=%d, want OddLow", PortMode(0x00FF))
	}
	if PortMode(0x40FF) != ModeOddHigh {
		t.Errorf("$40FF: mode=%d, want OddHigh", PortMode(0x40FF))
	}
	if PortMode(0xBFFE) != ModeEvenLow {
		t.Errorf("$BFFE: mode=%d, want EvenLow", PortMode(0xBFFE))
	}
}

// TestContentionIODelay checks IODelay against an independent T-state by
// T-state simulation of the §5.4 patterns over a full visible line, plus
// the beyond-window region. The reference walks one T-state at a time: on a
// contended step it idles while the ULA delay at the current T-state is
// non-zero (6,5,4,... counts down by one per idle T-state), so it does not
// reuse the "jump by delay" arithmetic of the implementation.
func TestContentionIODelay(t *testing.T) {
	c := NewContentionUnit(NewTimingUnit())
	pattern := [8]uint8{6, 5, 4, 3, 2, 1, 0, 0}
	delayAt := func(vc, hcT int) uint8 {
		if vc < visibleLines && hcT < 128 {
			return pattern[hcT&7]
		}
		return 0
	}
	type step struct {
		cont bool
		n    int
	}
	ref := map[ContentionMode][]step{
		ModeOddLow:   {{false, 4}},
		ModeEvenLow:  {{false, 1}, {true, 3}},
		ModeOddHigh:  {{true, 1}, {true, 1}, {true, 1}, {true, 1}},
		ModeEvenHigh: {{true, 1}, {true, 3}},
	}
	simulate := func(m ContentionMode, vc, hcT int) uint8 {
		var extra uint8
		for _, s := range ref[m] {
			if s.cont {
				for delayAt(vc, hcT) != 0 {
					extra++
					hcT++
				}
			}
			hcT += s.n
		}
		return extra
	}
	for _, m := range []ContentionMode{ModeOddHigh, ModeEvenHigh, ModeOddLow, ModeEvenLow} {
		for hcT := 0; hcT < 200; hcT++ { // stays on the line (no wrap)
			want := simulate(m, 100, hcT)
			if got := ioAt(c, m, 100, uint16(hcT)); got != want {
				t.Errorf("mode %d hcT=%d: %d, want %d", m, hcT, got, want)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Reset / WarmReset semantics
// ---------------------------------------------------------------------------

// TestTimingReset verifies cold reset realigns counters at origin.
func TestTimingReset(t *testing.T) {
	u := newTestULA()
	sock := &fakeIntSocket{}
	u.Bind(sock)

	// Run partway through a frame.
	for i := 0; i < 100*hcMax; i++ {
		u.Emulate()
	}
	if u.timing.vc != 100 {
		t.Fatalf("pre-reset vc: %d, want 100", u.timing.vc)
	}

	u.Reset()
	if u.timing.hcT != 0 || u.timing.vc != interruptLine || u.timing.fc != 0 {
		t.Errorf("after Reset: hcT=%d vc=%d fc=%d, want 0/248/0", u.timing.hcT, u.timing.vc, u.timing.fc)
	}
	if u.timing.intActive {
		t.Error("intActive after Reset")
	}

	// design.md §4.4: the first Emulate() after Reset() is tFrame = 0, the
	// /INT falling edge; the first contended T-state (vc=0, hcT=0) follows
	// exactly 14336 T-states later (Late profile).
	before := sock.irqTriggered
	u.Emulate()
	if sock.irqTriggered != before+1 {
		t.Fatalf("first Emulate after Reset did not assert /INT")
	}
	for i := 1; i < 14336; i++ {
		u.Emulate()
	}
	if u.timing.vc != 0 || u.timing.hcT != 0 {
		t.Errorf("after 14336 T-states from Reset: vc=%d hcT=%d, want 0/0", u.timing.vc, u.timing.hcT)
	}
}

// TestTimingResetEarly verifies the Early profile Reset origin: the first
// Emulate() asserts /INT and (vc=0, hcT=0) follows 14335 T-states later.
func TestTimingResetEarly(t *testing.T) {
	u := newTestULA()
	sock := &fakeIntSocket{}
	u.Bind(sock)
	u.SetEarlyTiming(true)
	u.Reset()

	u.Emulate()
	if sock.irqTriggered != 1 {
		t.Fatalf("Early: first Emulate after Reset did not assert /INT")
	}
	for i := 1; i < 14335; i++ {
		u.Emulate()
	}
	if u.timing.vc != 0 || u.timing.hcT != 0 {
		t.Errorf("Early: after 14335 T-states from Reset: vc=%d hcT=%d, want 0/0", u.timing.vc, u.timing.hcT)
	}
}

// TestTimingWarmReset verifies warm reset keeps counters but clears stalls.
func TestTimingWarmReset(t *testing.T) {
	u := newTestULA()

	// Run partway through a frame.
	for i := 0; i < 100*hcMax; i++ {
		u.Emulate()
	}

	u.WarmReset()
	if u.timing.hcT != 0 || u.timing.vc != 100 {
		t.Errorf("after WarmReset: hcT=%d vc=%d, want 0/100 (counters kept)", u.timing.hcT, u.timing.vc)
	}
	if u.timing.stallRemain != 0 || u.timing.stallPending {
		t.Error("stall state not cleared by WarmReset")
	}
}

// ---------------------------------------------------------------------------
// Flash inversion clock
// ---------------------------------------------------------------------------

// TestTimingFlash verifies flashActive toggles every 16 frames.
func TestTimingFlash(t *testing.T) {
	u := newTestULA()

	// Frame 0..15: flashActive false (frames 0-15 => phase 0 => false).
	for f := uint32(0); f < 16; f++ {
		for i := 0; i < frameTotalTS; i++ {
			u.Emulate()
		}
	}
	// After 16 frames, frameCount=16 => phase 1 => flashActive true.
	if !u.video.flashActive {
		t.Errorf("flashActive after 16 frames: %v, want true", u.video.flashActive)
	}

	// Frames 16..31: phase 1 covers frames 16-31, but frameCount is now 32.
	// After running 16 more frames (32 total), phase = (32/16)%2 = 0 => false.
	for f := uint32(0); f < 16; f++ {
		for i := 0; i < frameTotalTS; i++ {
			u.Emulate()
		}
	}
	if u.video.flashActive {
		t.Error("flashActive after 32 frames: want false (phase 0, frameCount=32)")
	}

	// Frames 32..47: phase = (48/16)%2 = 3%2 = 1 => true.
	// Actually, after 48 frames, frameCount=48, (48/16)%2 = 3%2 = 1 => true.
	// Let me trace: frameCount goes 0,1,...,47. At frameCount=48 (after 48 frames),
	// (48/16)%2 = 3%2 = 1 => flashActive = true.
	for f := uint32(0); f < 16; f++ {
		for i := 0; i < frameTotalTS; i++ {
			u.Emulate()
		}
	}
	if !u.video.flashActive {
		t.Error("flashActive after 48 frames: want true (phase 1, frameCount=48)")
	}
}
