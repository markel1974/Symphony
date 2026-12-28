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
	if tim.stallRemain != 0 {
		t.Errorf("stallRemain initial: got %d, want 0", tim.stallRemain)
	}
	if tim.stallPending != false {
		t.Errorf("stallPending initial: got %v, want false", tim.stallPending)
	}
}

// TestTimingUnit_NewTimingUnit verifies standalone constructor.
func TestTimingUnit_NewTimingUnit(t *testing.T) {
	tim := NewTimingUnit()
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
	tim.stallRemain = 3
	tim.stallPending = true

	tim.reset()

	if tim.hcT != 0 || tim.vc != 0 || tim.fc != 0 || tim.frameCount != 0 {
		t.Errorf("after reset: hcT=%d vc=%d fc=%d frameCount=%d, want all 0",
			tim.hcT, tim.vc, tim.fc, tim.frameCount)
	}
	if tim.intActive != false {
		t.Errorf("intActive after reset: got %v, want false", tim.intActive)
	}
	if tim.stallRemain != 0 {
		t.Errorf("stallRemain after reset: got %d, want 0", tim.stallRemain)
	}
	if tim.stallPending != false {
		t.Errorf("stallPending after reset: got %v, want false", tim.stallPending)
	}
}

// TestTimingUnit_WarmReset verifies warm reset keeps counters.
func TestTimingUnit_WarmReset(t *testing.T) {
	u := newTestULA()
	tim := u.timing

	// Set counters and stall state.
	tim.hcT = 100
	tim.vc = 50
	tim.fc = 10
	tim.frameCount = 5
	tim.stallRemain = 3
	tim.stallPending = true

	tim.warmReset()

	// Counters should be preserved.
	if tim.hcT != 100 || tim.vc != 50 || tim.fc != 10 || tim.frameCount != 5 {
		t.Errorf("after warmReset: hcT=%d vc=%d fc=%d frameCount=%d, want preserved (100, 50, 10, 5)",
			tim.hcT, tim.vc, tim.fc, tim.frameCount)
	}
	// Stall state should be cleared.
	if tim.stallRemain != 0 {
		t.Errorf("stallRemain after warmReset: got %d, want 0", tim.stallRemain)
	}
	if tim.stallPending != false {
		t.Errorf("stallPending after warmReset: got %v, want false", tim.stallPending)
	}
}

// TestTimingUnit_RequestStall verifies stall request behavior.
func TestTimingUnit_RequestStall(t *testing.T) {
	u := newTestULA()
	tim := u.timing

	// n=0 is no-op.
	tim.requestStall(0)
	if tim.stallRemain != 0 || tim.stallPending != false {
		t.Errorf("requestStall(0): stallRemain=%d stallPending=%v, want 0/false",
			tim.stallRemain, tim.stallPending)
	}

	// n=3 queues stall.
	tim.requestStall(3)
	if tim.stallRemain != 3 {
		t.Errorf("requestStall(3): stallRemain=%d, want 3", tim.stallRemain)
	}
	if tim.stallPending != true {
		t.Errorf("requestStall(3): stallPending=%v, want true", tim.stallPending)
	}

	// Multiple requests accumulate.
	tim.requestStall(2)
	if tim.stallRemain != 5 {
		t.Errorf("requestStall(2) after 3: stallRemain=%d, want 5", tim.stallRemain)
	}
}

// TestTimingUnit_StallStep verifies stall consumption.
func TestTimingUnit_StallStep(t *testing.T) {
	u := newTestULA()
	tim := u.timing

	// No stall pending: should not stall.
	if stalled := tim.stallStep(); stalled != false {
		t.Errorf("stallStep with no stall: got %v, want false", stalled)
	}

	// Queue stall of 2.
	tim.requestStall(2)

	// First stallStep: stalled=true, stallRemain goes 2->1.
	if stalled := tim.stallStep(); stalled != true {
		t.Errorf("first stallStep: got %v, want true", stalled)
	}
	if tim.stallRemain != 1 {
		t.Errorf("stallRemain after first step: got %d, want 1", tim.stallRemain)
	}

	// Second stallStep: stalled=true, stallRemain goes 1->0.
	if stalled := tim.stallStep(); stalled != true {
		t.Errorf("second stallStep: got %v, want true", stalled)
	}
	if tim.stallRemain != 0 {
		t.Errorf("stallRemain after second step: got %d, want 0", tim.stallRemain)
	}

	// Third stallStep: no more stall.
	if stalled := tim.stallStep(); stalled != false {
		t.Errorf("third stallStep: got %v, want false", stalled)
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

// TestTimingUnit_IntShouldStart verifies /INT start detection.
func TestTimingUnit_IntShouldStart(t *testing.T) {
	u := newTestULA()
	tim := u.timing

	// Late: vc=248, hcT=0.
	if !tim.intShouldStart(248, 0) {
		t.Errorf("intShouldStart(Late, vc=248, hcT=0): got false, want true")
	}
	if tim.intShouldStart(248, 1) {
		t.Errorf("intShouldStart(Late, vc=248, hcT=1): got true, want false")
	}
	if tim.intShouldStart(247, 0) {
		t.Errorf("intShouldStart(Late, vc=247, hcT=0): got true, want false")
	}

	// Early: vc=248, hcT=1.
	tim.earlyTiming = true
	if tim.intShouldStart(248, 0) {
		t.Errorf("intShouldStart(Early, vc=248, hcT=0): got true, want false")
	}
	if !tim.intShouldStart(248, 1) {
		t.Errorf("intShouldStart(Early, vc=248, hcT=1): got false, want true")
	}
}

// TestTimingUnit_IntShouldEnd verifies /INT end detection.
func TestTimingUnit_IntShouldEnd(t *testing.T) {
	u := newTestULA()
	tim := u.timing

	// Not active: should not end.
	if tim.intShouldEnd(0) {
		t.Errorf("intShouldEnd when inactive: got true, want false")
	}

	// Active with intEndHC=32: ends at hcT=32.
	tim.intActive = true
	tim.intEndHC = 32
	if !tim.intShouldEnd(32) {
		t.Errorf("intShouldEnd(hcT=32): got false, want true")
	}
	if tim.intShouldEnd(31) {
		t.Errorf("intShouldEnd(hcT=31): got true, want false")
	}
}

// TestTimingUnit_FlashPhase verifies flash phase calculation.
func TestTimingUnit_FlashPhase(t *testing.T) {
	u := newTestULA()
	tim := u.timing

	// frameCount=0: phase=0.
	if got := tim.flashPhase(); got != 0 {
		t.Errorf("flashPhase(frameCount=0): got %d, want 0", got)
	}

	// frameCount=15: phase=15.
	tim.frameCount = 15
	if got := tim.flashPhase(); got != 15 {
		t.Errorf("flashPhase(frameCount=15): got %d, want 15", got)
	}

	// frameCount=16: phase=0 (wrap).
	tim.frameCount = 16
	if got := tim.flashPhase(); got != 0 {
		t.Errorf("flashPhase(frameCount=16): got %d, want 0", got)
	}

	// frameCount=17: phase=1.
	tim.frameCount = 17
	if got := tim.flashPhase(); got != 1 {
		t.Errorf("flashPhase(frameCount=17): got %d, want 1", got)
	}
}
