package ferranti_ula_rev1

import "testing"

// The contention unit reads (vc, hcT) from its timing unit: these helpers
// position the timing and query the unit, as the T-state machine does.

// rowAt moves the timing to scanline vc.
func rowAt(c *ContentionUnit, vc uint16) {
	c.timing.vc = vc
}

// memAt returns the memory delay at hcT on the current row.
func memAt(c *ContentionUnit, hcT uint16) uint8 {
	c.timing.hcT = hcT
	return c.MemDelay()
}

// ioAt returns the I/O delay of an access starting at (vc, hcT).
func ioAt(c *ContentionUnit, mode ContentionMode, vc, hcT uint16) uint8 {
	c.timing.vc, c.timing.hcT = vc, hcT
	return c.IODelay(mode)
}

// TestContentionUnit_MemDelayPattern verifies the 6,5,4,3,2,1,0,0 memory
// contention pattern on visible lines at hcT 0..127.
func TestContentionUnit_MemDelayPattern(t *testing.T) {
	u := newTestULA()
	c := u.contention

	// Visible line vc=0: hcT 0..127 contend with pattern 6,5,4,3,2,1,0,0.
	rowAt(c, 0)

	want := []uint8{6, 5, 4, 3, 2, 1, 0, 0}
	for hcT := 0; hcT < 128; hcT++ {
		expected := want[hcT&7]
		if got := memAt(c, uint16(hcT)); got != expected {
			t.Errorf("vc=0 hcT=%d: MemDelay=%d, want %d", hcT, got, expected)
		}
	}

	// hcT >= 128 never contends on visible lines.
	for hcT := 128; hcT < hcMax; hcT++ {
		if got := memAt(c, uint16(hcT)); got != 0 {
			t.Errorf("vc=0 hcT=%d: MemDelay=%d, want 0 (>=128 never contends)", hcT, got)
		}
	}
}

// TestContentionUnit_MemDelayPattern_SpotCheck spot-checks specific hcT values.
func TestContentionUnit_MemDelayPattern_SpotCheck(t *testing.T) {
	u := newTestULA()
	c := u.contention

	rowAt(c, 0)

	tests := []struct {
		hcT  uint16
		want uint8
	}{
		{0, 6},
		{1, 5},
		{2, 4},
		{3, 3},
		{4, 2},
		{5, 1},
		{6, 0},
		{7, 0},   // This was the bug: was returning 255 instead of 0
		{8, 6},   // Pattern repeats
		{15, 0},  // Last slot of second iteration
		{127, 0}, // 127 & 7 = 7, should be 0
	}

	for _, tt := range tests {
		if got := memAt(c, tt.hcT); got != tt.want {
			t.Errorf("hcT=%d: MemDelay=%d, want %d", tt.hcT, got, tt.want)
		}
	}
}

// TestContentionUnit_MemDelayVerticalBlank verifies no contention during
// vertical blank (vc >= visibleLines).
func TestContentionUnit_MemDelayVerticalBlank(t *testing.T) {
	u := newTestULA()
	c := u.contention

	// vc=192 (first blank line): no memory contention.
	rowAt(c, 192)
	for hcT := 0; hcT < hcMax; hcT++ {
		if got := memAt(c, uint16(hcT)); got != 0 {
			t.Errorf("vc=192 hcT=%d: MemDelay=%d, want 0 (vertical blank)", hcT, got)
		}
	}

	// vc=311 (last line): no memory contention.
	rowAt(c, 311)
	for hcT := 0; hcT < hcMax; hcT++ {
		if got := memAt(c, uint16(hcT)); got != 0 {
			t.Errorf("vc=311 hcT=%d: MemDelay=%d, want 0 (vertical blank)", hcT, got)
		}
	}
}

// TestContentionUnit_IODelay verifies the four §5.4 I/O patterns with
// hand-computed values (delay pattern 6,5,4,3,2,1,0,0 on hcT 0..127):
//
//	EvenHigh C:1,C:3   hcT=0: d(0)=6 -> t=7, d(7)=0             = 6
//	                   hcT=7: d(7)=0 -> t=8, d(8)=6             = 6
//	EvenLow  N:1,C:3   hcT=0: t=1, d(1)=5                       = 5
//	OddHigh  C:1 x4    hcT=0: 6 (t=7), 0 (t=8), 6 (t=15), 0     = 12
//	                   hcT=4: 2 (t=7), 0 (t=8), 6 (t=15), 0     = 8
//	OddLow   N:4       always                                   = 0
func TestContentionUnit_IODelay(t *testing.T) {
	c := NewContentionUnit(NewTimingUnit())
	cases := []struct {
		mode     ContentionMode
		vc, hcT  uint16
		want     uint8
		describe string
	}{
		{ModeEvenHigh, 0, 0, 6, "C:1,C:3 @0"},
		{ModeEvenHigh, 0, 1, 5, "C:1,C:3 @1"},
		{ModeEvenHigh, 0, 6, 0, "C:1,C:3 @6"},
		{ModeEvenHigh, 0, 7, 6, "C:1,C:3 @7 (C:3 lands on next block)"},
		{ModeEvenLow, 0, 0, 5, "N:1,C:3 @0 ($FE)"},
		{ModeEvenLow, 0, 7, 6, "N:1,C:3 @7 ($FE)"},
		{ModeEvenLow, 0, 127, 0, "N:1,C:3 @127 (C lands on 128)"},
		{ModeOddHigh, 0, 0, 12, "C:1x4 @0"},
		{ModeOddHigh, 0, 4, 8, "C:1x4 @4"},
		{ModeOddLow, 0, 0, 0, "N:4 @0"},
		{ModeOddLow, 0, 5, 0, "N:4 @5"},
	}
	for _, tc := range cases {
		if got := ioAt(c, tc.mode, tc.vc, tc.hcT); got != tc.want {
			t.Errorf("%s: IODelay(mode=%d, vc=%d, hcT=%d) = %d, want %d",
				tc.describe, tc.mode, tc.vc, tc.hcT, got, tc.want)
		}
	}
}

// TestContentionUnit_IODelayVerticalBlank verifies no I/O contention outside
// the visible area, and that the walk wraps across line/frame boundaries.
func TestContentionUnit_IODelayVerticalBlank(t *testing.T) {
	c := NewContentionUnit(NewTimingUnit())

	for _, mode := range []ContentionMode{ModeOddHigh, ModeEvenHigh, ModeOddLow, ModeEvenLow} {
		if got := ioAt(c, mode, 192, 0); got != 0 {
			t.Errorf("mode %d vc=192 hcT=0: got %d, want 0", mode, got)
		}
		if got := ioAt(c, mode, 250, 100); got != 0 {
			t.Errorf("mode %d vc=250 hcT=100: got %d, want 0", mode, got)
		}
	}
	// Last line of paper, last T-state: the C:3 step lands on vc=192 -> 0.
	if got := ioAt(c, ModeEvenLow, 191, 223); got != 0 {
		t.Errorf("EvenLow vc=191 hcT=223: got %d, want 0", got)
	}
	// Frame wrap: vc=311 hcT=223, N:1 lands on (vc=0, hcT=0) -> delay 6.
	if got := ioAt(c, ModeEvenLow, 311, 223); got != 6 {
		t.Errorf("EvenLow vc=311 hcT=223 (frame wrap): got %d, want 6", got)
	}
}

// TestContentionUnit_PortMode verifies port classification.
func TestContentionUnit_PortMode(t *testing.T) {
	tests := []struct {
		port uint16
		want ContentionMode
	}{
		// Contended region ($4000-$7FFF), odd: ModeOddHigh.
		{0x4001, ModeOddHigh},
		{0x4FFF, ModeOddHigh},
		{0x5A5F, ModeOddHigh},
		{0x7FFF, ModeOddHigh},
		// Contended region, even: ModeEvenHigh.
		{0x4000, ModeEvenHigh},
		{0x4FFE, ModeEvenHigh},
		{0x5A5E, ModeEvenHigh},
		{0x7FFE, ModeEvenHigh},
		// Outside contended region (< $4000), odd: ModeOddLow.
		{0x0001, ModeOddLow},
		{0x3FFF, ModeOddLow},
		{0x00FF, ModeOddLow},
		// Outside contended region, even: ModeEvenLow.
		{0x0000, ModeEvenLow},
		{0x3FFE, ModeEvenLow},
		{0x00FE, ModeEvenLow},
	}

	for _, tt := range tests {
		if got := PortMode(tt.port); got != tt.want {
			t.Errorf("PortMode(0x%04X): got %d, want %d", tt.port, got, tt.want)
		}
	}
}

// TestContentionUnit_FollowsTiming verifies MemDelay always reflects the
// current timing position with no per-line refresh: across the
// paper/border boundary and the frame wrap driven by Emulate, and after
// Reset (which moves the counters to vc=248).
func TestContentionUnit_FollowsTiming(t *testing.T) {
	u := newTestULA()
	c := u.contention

	steps := []struct {
		vc, hcT uint16
		want    uint8
		what    string
	}{
		{191, 0, 6, "last paper line, block start"},
		{191, 1, 5, "last paper line, hcT=1"},
		{192, 0, 0, "first border line"},
		{0, 0, 6, "next frame, first paper line"},
		{0, 130, 0, "paper line, beyond the fetch window"},
	}
	for _, s := range steps {
		runTo(u, s.vc, s.hcT)
		if got := c.MemDelay(); got != s.want {
			t.Errorf("%s (vc=%d hcT=%d): MemDelay=%d, want %d", s.what, s.vc, s.hcT, got, s.want)
		}
	}

	u.Reset() // counters move to the /INT origin (vc=248): no contention
	if got := c.MemDelay(); got != 0 {
		t.Errorf("after Reset (vc=%d): MemDelay=%d, want 0", u.timing.vc, got)
	}
}

// TestContentionUnit_MemDelayFullTable verifies the full memDelay table.
func TestContentionUnit_MemDelayFullTable(t *testing.T) {
	u := newTestULA()
	c := u.contention

	pattern := []uint8{6, 5, 4, 3, 2, 1, 0, 0}
	// Check a few representative scanlines.
	for _, vc := range []uint16{0, 1, 95, 191, 192, 250, 311} {
		rowAt(c, vc)
		for hcT := 0; hcT < hcMax; hcT++ {
			expected := uint8(0)
			if vc < visibleLines && hcT < 128 {
				expected = pattern[hcT&7]
			}
			if got := memAt(c, uint16(hcT)); got != expected {
				t.Errorf("vc=%d hcT=%d: MemDelay=%d, want %d", vc, hcT, got, expected)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// CPU clock gating (stall)
// ---------------------------------------------------------------------------

// TestContentionUnit_RequestStall verifies stall request behavior.
func TestContentionUnit_RequestStall(t *testing.T) {
	c := newTestULA().contention

	// n=0 is no-op.
	c.RequestStall(0)
	if c.stallRemain != 0 || c.stallPending != false {
		t.Errorf("RequestStall(0): stallRemain=%d stallPending=%v, want 0/false",
			c.stallRemain, c.stallPending)
	}

	// n=3 queues stall.
	c.RequestStall(3)
	if c.stallRemain != 3 || !c.stallPending {
		t.Errorf("RequestStall(3): stallRemain=%d stallPending=%v, want 3/true", c.stallRemain, c.stallPending)
	}

	// Multiple requests accumulate.
	c.RequestStall(2)
	if c.stallRemain != 5 {
		t.Errorf("RequestStall(2) after 3: stallRemain=%d, want 5", c.stallRemain)
	}
}

// TestContentionUnit_StallStep verifies stall consumption.
func TestContentionUnit_StallStep(t *testing.T) {
	c := newTestULA().contention

	if c.stallStep() {
		t.Errorf("stallStep with no stall: got true, want false")
	}

	c.RequestStall(2)
	for i, wantRemain := range []uint8{1, 0} {
		if !c.stallStep() {
			t.Errorf("stallStep %d: got false, want true", i+1)
		}
		if c.stallRemain != wantRemain {
			t.Errorf("stallRemain after step %d: got %d, want %d", i+1, c.stallRemain, wantRemain)
		}
	}
	if c.stallStep() {
		t.Errorf("stallStep after exhaustion: got true, want false")
	}
}

// TestContentionUnit_BeginTStateNotifiesEdges verifies the CPU stall edges
// reach the socket exactly once each, and the clock gating window.
func TestContentionUnit_BeginTStateNotifiesEdges(t *testing.T) {
	u := newTestULA()
	sock := &fakeIntSocket{}
	u.Bind(sock)
	c := u.contention

	c.RequestStall(3)
	if !c.IsCPUClockStopped() {
		t.Fatal("clock not stopped right after RequestStall")
	}
	c.BeginTState() // stall on
	if sock.stallCalls != 1 || !sock.cpuStallState {
		t.Fatalf("after first T-state: stallCalls=%d state=%v, want 1/true", sock.stallCalls, sock.cpuStallState)
	}
	c.BeginTState()
	c.BeginTState() // last stalled T-state: no new edge
	if sock.stallCalls != 1 {
		t.Fatalf("edge notified more than once: stallCalls=%d", sock.stallCalls)
	}
	c.BeginTState() // stall off
	if sock.stallCalls != 2 || sock.cpuStallState {
		t.Fatalf("after release: stallCalls=%d state=%v, want 2/false", sock.stallCalls, sock.cpuStallState)
	}
	if c.IsCPUClockStopped() {
		t.Fatal("clock still stopped after release")
	}
}

// TestContentionUnit_WarmReset verifies the warm reset releases a stalled
// CPU (notifying CPUStall(false)) and leaves the timing counters untouched.
func TestContentionUnit_WarmReset(t *testing.T) {
	u := newTestULA()
	sock := &fakeIntSocket{}
	u.Bind(sock)
	c := u.contention
	u.timing.vc, u.timing.hcT = 50, 100

	c.RequestStall(4)
	c.BeginTState() // CPU stalled
	c.WarmReset()

	if c.stallRemain != 0 || c.stallPending || c.cpuStalled {
		t.Errorf("stall state not cleared: remain=%d pending=%v stalled=%v", c.stallRemain, c.stallPending, c.cpuStalled)
	}
	if sock.cpuStallState || sock.stallCalls != 2 {
		t.Errorf("CPU not released on the socket: stallCalls=%d state=%v, want 2/false", sock.stallCalls, sock.cpuStallState)
	}
	if u.timing.vc != 50 || u.timing.hcT != 100 {
		t.Errorf("timing counters changed: vc=%d hcT=%d, want 50/100", u.timing.vc, u.timing.hcT)
	}
}
