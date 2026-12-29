package ferranti_ula_rev1

import "testing"

// TestTimingUnit_InitialState verifies initial timing state.
func TestTimingUnit_InitialState(t *testing.T) {
	u := newTestULA()
	tim := u.timing

	// Counters start at origin.
	if tim.hcT != 0 {
		t.Errorf("hcT initial: got %d, want 0", tim.hcT)
	}
	if tim.vc != 0 {
		t.Errorf("vc initial: got %d, want 0", tim.vc)
	}
	if tim.fc != 0 {
		t.Errorf("fc initial: got %d, want 0", tim.fc)
	}
	if tim.frameCount != 0 {
		t.Errorf("frameCount initial: got %d, want 0", tim.frameCount)
	}
	if tim.earlyTiming != false {
		t.Errorf("earlyTiming initial: got %v, want false (Late default)", tim.earlyTiming)
	}
	if tim.intActive != false {
		t.Errorf("intActive initial: got %v, want false", tim.intActive)
	}
}

// TestTimingUnit_NewTimingUnit verifies standalone constructor.
func TestTimingUnit_NewTimingUnit(t *testing.T) {
	tim := newTestTimingUnit()
	if tim == nil {
		t.Fatal("NewTimingUnit returned nil")
	}
	if tim.hcT != 0 || tim.vc != 0 || tim.fc != 0 {
		t.Errorf("NewTimingUnit initial counters: hcT=%d vc=%d fc=%d, want all 0", tim.hcT, tim.vc, tim.fc)
	}
	if tim.earlyTiming != false {
		t.Errorf("NewTimingUnit earlyTiming: got %v, want false", tim.earlyTiming)
	}
}

// TestTimingUnit_Reset verifies reset behavior.
func TestTimingUnit_Reset(t *testing.T) {
	u := newTestULA()
	tim := u.timing

	// Set some state.
	tim.hcT = 100
	tim.vc = 50
	tim.fc = 10
	tim.frameCount = 5
	tim.intActive = true

	tim.reset()

	// Late profile: counters realigned on the /INT origin (vc=248, hcT=0).
	if tim.hcT != 0 || tim.vc != interruptLine || tim.fc != 0 || tim.frameCount != 0 {
		t.Errorf("after reset: hcT=%d vc=%d fc=%d frameCount=%d, want 0/248/0/0",
			tim.hcT, tim.vc, tim.fc, tim.frameCount)
	}
	// Early profile: (vc=248, hcT=1).
	tim.earlyTiming = true
	tim.reset()
	if tim.hcT != 1 || tim.vc != interruptLine {
		t.Errorf("after reset (Early): hcT=%d vc=%d, want 1/248", tim.hcT, tim.vc)
	}
	if tim.intActive != false {
		t.Errorf("intActive after reset: got %v, want false", tim.intActive)
	}
}

// TestTimingUnit_IntStartHC verifies /INT start hcT for Late/Early profiles.
func TestTimingUnit_IntStartHC(t *testing.T) {
	u := newTestULA()
	tim := u.timing

	// Late (default): starts at hcT=0.
	if got := tim.intStartHC(); got != 0 {
		t.Errorf("intStartHC Late: got %d, want 0", got)
	}

	// Early: starts at hcT=1.
	tim.earlyTiming = true
	if got := tim.intStartHC(); got != 1 {
		t.Errorf("intStartHC Early: got %d, want 1", got)
	}
}

// TestTimingUnit_IntStart verifies /INT start detection on the current
// counters, and that the edge arms the pulse end and the VBlank.
func TestTimingUnit_IntStart(t *testing.T) {
	cases := []struct {
		early   bool
		vc, hcT uint16
		want    bool
	}{
		{false, 248, 0, true},
		{false, 248, 1, false},
		{false, 247, 0, false},
		{true, 248, 0, false},
		{true, 248, 1, true},
	}
	for _, c := range cases {
		tim := newTestTimingUnit()
		tim.earlyTiming = c.early
		tim.vc, tim.hcT = c.vc, c.hcT
		if got := tim.intStart(); got != c.want {
			t.Errorf("intStart(early=%v, vc=%d, hcT=%d): got %v, want %v", c.early, c.vc, c.hcT, got, c.want)
			continue
		}
		if c.want && (!tim.intActive || tim.intEndHC != c.hcT+interruptWidth || !tim.vBlankPending) {
			t.Errorf("intStart(early=%v): intActive=%v intEndHC=%d vBlankPending=%v",
				c.early, tim.intActive, tim.intEndHC, tim.vBlankPending)
		}
	}
}

// TestTimingUnit_IntEnd verifies /INT release on the current hcT.
func TestTimingUnit_IntEnd(t *testing.T) {
	tim := newTestTimingUnit()

	// Not active: should not end.
	if tim.intEnd() {
		t.Errorf("intEnd when inactive: got true, want false")
	}

	// Active with intEndHC=32: does not end at hcT=31, ends at hcT=32.
	tim.intActive = true
	tim.intEndHC = 32
	tim.hcT = 31
	if tim.intEnd() {
		t.Errorf("intEnd(hcT=31): got true, want false")
	}
	tim.hcT = 32
	if !tim.intEnd() {
		t.Errorf("intEnd(hcT=32): got false, want true")
	}
	if tim.intActive {
		t.Errorf("intActive still set after intEnd")
	}
}

// TestVideoUnit_FlashFromFC verifies the video unit derives the flash phase
// from the field counter (design.md §5.5: fc >> 4): fc 0..15 inactive,
// 16..31 active.
func TestVideoUnit_FlashFromFC(t *testing.T) {
	v := newTestULA().video
	for fc := uint8(0); fc < 32; fc++ {
		v.timing.fc = fc
		v.NewFrame()
		if got, want := v.flashActive, fc >= 16; got != want {
			t.Errorf("flashActive(fc=%d): got %v, want %v", fc, got, want)
		}
	}
}
