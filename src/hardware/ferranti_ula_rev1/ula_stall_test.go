// ula_stall_test.go — Fase 7 contention stall tests.
//
// Verifies the stall path added in Fase 7:
//   - contended Read/Write/In queue the stall (design.md §5.4)
//   - stall countdown runs the ULA (audio, /INT, hcT/vc/fc advance) while CPU is stopped (design.md §5.5)
//   - IsCPUClockStopped() reports the real stall state
//   - socket.CPUStall() is notified on state edges

package ferranti_ula_rev1

import (
	"testing"
)

// TestReadContentionStall verifies that a memory read during the visible
// area queues the contention stall for the current hcT (design.md §5.4).
func TestReadContentionStall(t *testing.T) {
	u := newTestULA()

	// Place hcT at 0 (start of visible area, delay = 6).
	u.timing.hcT = 0
	u.timing.vc = 5 // visible area
	u.contention.updateRow(u.timing.vc)

	// Perform a contended read at $4000.
	_ = u.Read(0x4000)

	// stallPending should be true, stallRemain = 6.
	if !u.timing.stallPending {
		t.Fatalf("expected stallPending after contended read at hcT=0")
	}
	if u.timing.stallRemain != 6 {
		t.Fatalf("expected stallRemain=6, got %d", u.timing.stallRemain)
	}
	if !u.IsCPUClockStopped() {
		t.Fatalf("expected IsCPUClockStopped() true after contended read")
	}
}

// TestReadDirectNoContention verifies ReadDirect/WriteDirect bypass stalls.
func TestReadDirectNoContention(t *testing.T) {
	u := newTestULA()

	u.timing.hcT = 0
	u.timing.vc = 5
	u.contention.updateRow(u.timing.vc)

	_ = u.ReadDirect(0x4000)
	u.WriteDirect(0x4000, 0x11)

	if u.timing.stallPending || u.timing.stallRemain != 0 {
		t.Fatalf("expected ReadDirect/WriteDirect to bypass contention")
	}
	if u.IsCPUClockStopped() {
		t.Fatalf("expected IsCPUClockStopped() false after direct access")
	}
}

// TestWriteContentionStall verifies that a memory write during the visible
// area queues the contention stall for the current hcT.
func TestWriteContentionStall(t *testing.T) {
	u := newTestULA()

	// hcT=3 (delay = 3).
	u.timing.hcT = 3
	u.timing.vc = 10
	u.contention.updateRow(u.timing.vc)

	u.Write(0x5000, 0xAB)

	if !u.timing.stallPending {
		t.Fatalf("expected stallPending after contended write at hcT=3")
	}
	if u.timing.stallRemain != 3 {
		t.Fatalf("expected stallRemain=3, got %d", u.timing.stallRemain)
	}
	if !u.IsCPUClockStopped() {
		t.Fatalf("expected IsCPUClockStopped() true after contended write")
	}
}

// TestReadNoContentionOutsideVisible verifies no stall outside the visible
// area (vc >= 192) or at hcT >= 128.
func TestReadNoContentionOutsideVisible(t *testing.T) {
	u := newTestULA()

	// vc = 200 (blanking area): no memory contention.
	u.timing.hcT = 0
	u.timing.vc = 200
	u.contention.updateRow(u.timing.vc)
	_ = u.Read(0x4000)
	if u.timing.stallPending || u.timing.stallRemain != 0 {
		t.Fatalf("expected no stall outside visible area")
	}

	// hcT = 130 in visible area: no memory contention (hcT >= 128).
	u.timing.hcT = 130
	u.timing.vc = 5
	u.contention.updateRow(u.timing.vc)
	_ = u.Read(0x4000)
	if u.timing.stallPending || u.timing.stallRemain != 0 {
		t.Fatalf("expected no stall at hcT >= 128")
	}
}

// TestInContentionStallEvenPort verifies that an IN on an even port in
// $4000-$7FFF queues I/O contention (design.md §5.4 I/O patterns).
func TestInContentionStallEvenPort(t *testing.T) {
	u := newTestULA()

	// hcT=5 (delay=1), port $40FE (even, high).
	u.timing.hcT = 5
	u.contention.updateRow(50) // visible area

	_ = u.In(0x40FE)

	if !u.timing.stallPending {
		t.Fatalf("expected stallPending after IN at hcT=5 on even port")
	}
	if u.timing.stallRemain != 1 {
		t.Fatalf("expected stallRemain=1, got %d", u.timing.stallRemain)
	}
	if !u.IsCPUClockStopped() {
		t.Fatalf("expected IsCPUClockStopped() true after contended IN")
	}
}

// TestInNoContentionOddLowPort verifies that an IN on an odd port outside
// $4000-$7FFF (pattern N:4) does not queue contention.
func TestInNoContentionOddLowPort(t *testing.T) {
	u := newTestULA()

	u.timing.hcT = 0
	u.contention.updateRow(50)

	_ = u.In(0x00FF)

	if u.timing.stallPending || u.timing.stallRemain != 0 {
		t.Fatalf("expected no stall for IN on odd low port")
	}
}

// TestInContentionOddHighPort verifies the C:1,C:1,C:1,C:1 pattern on an odd
// port in $4000-$7FFF: at hcT=0 the stall is 6+0+6+0 = 12 T-states.
func TestInContentionOddHighPort(t *testing.T) {
	u := newTestULA()

	u.timing.hcT = 0
	u.contention.updateRow(0)

	_ = u.In(0x40FF)

	if u.timing.stallRemain != 12 {
		t.Fatalf("expected stallRemain=12 for IN $40FF at hcT=0, got %d", u.timing.stallRemain)
	}
}

// TestInContentionULAPortLow verifies the N:1,C:3 pattern on port $FE
// (even, outside $4000-$7FFF): at hcT=0 the C:3 step lands on hcT=1 -> 5.
func TestInContentionULAPortLow(t *testing.T) {
	u := newTestULA()

	u.timing.hcT = 0
	u.contention.updateRow(0)

	_ = u.In(0x00FE)

	if u.timing.stallRemain != 5 {
		t.Fatalf("expected stallRemain=5 for IN $00FE at hcT=0, got %d", u.timing.stallRemain)
	}
}

// TestStallCountdownKeepsCountersRunning verifies that the ULA counters
// continue advancing even while the CPU is stalled (design.md §5.5: the CPU
// waits, not the ULA).
func TestStallCountdownKeepsCountersRunning(t *testing.T) {
	u := newTestULA()

	u.timing.hcT = 0
	u.timing.vc = 10
	u.contention.updateRow(u.timing.vc)

	_ = u.Read(0x4000) // queues 6 T-states

	hc0 := u.timing.hcT
	vc0 := u.timing.vc

	// Run 4 T-states (stallRemain was 6, now 2 remaining).
	for i := 0; i < 4; i++ {
		u.Emulate()
	}

	// Counters should have advanced — the ULA keeps running during the stall.
	if u.timing.hcT == hc0 && u.timing.vc == vc0 {
		t.Fatalf("expected counters to advance during stall, got hcT=%d vc=%d", u.timing.hcT, u.timing.vc)
	}
	if u.timing.stallRemain != 2 {
		t.Fatalf("expected stallRemain=2 after 4 T-states, got %d", u.timing.stallRemain)
	}
	if !u.IsCPUClockStopped() {
		t.Fatalf("expected IsCPUClockStopped() still true")
	}

	// Run 2 more T-states (stall now exhausted).
	u.Emulate()
	u.Emulate()

	// Counters should have continued advancing.
	if u.timing.hcT == hc0 && u.timing.vc == vc0 {
		t.Fatalf("expected counters to advance after stall")
	}
	if u.timing.stallRemain != 0 {
		t.Fatalf("expected stallRemain=0 after full countdown, got %d", u.timing.stallRemain)
	}
	// cpuStalled reflects the previous T-state; after the stall exhausts,
	// one more Emulate() is needed to observe cpuStalled=false.
	u.Emulate()
	if u.IsCPUClockStopped() {
		t.Fatalf("expected IsCPUClockStopped() false after stall exhausted")
	}
}

// TestStallWithINT verifies that /INT is generated even while stalled and
// that the CPU stall edge notifies the socket exactly once per transition.
func TestStallWithINT(t *testing.T) {
	u := newTestULA()
	fakeSock := &fakeIntSocket{}
	u.Bind(fakeSock)

	// Place ULA at (vc=248, hcT=0) — the start of the /INT window.
	u.timing.vc = interruptLine
	u.timing.hcT = 0
	u.contention.updateRow(u.timing.vc)

	// Queue a 4-T-state stall.
	u.timing.requestStall(4)

	// Run 1 T-state: /INT should trigger even though stalled.
	u.Emulate()

	if fakeSock.irqTriggered == 0 {
		t.Fatalf("expected IRQTrigger() during stall at /INT start")
	}
	if !u.timing.intActive {
		t.Fatalf("expected intActive=true")
	}
	if !u.IsCPUClockStopped() {
		t.Fatalf("expected CPU still stalled after 1 of 4 stall T-states")
	}
	if fakeSock.stallCalls != 1 || !fakeSock.cpuStallState {
		t.Fatalf("expected one CPUStall(true) edge, got calls=%d state=%v",
			fakeSock.stallCalls, fakeSock.cpuStallState)
	}

	// Run 4 more T-states: stall exhausts (4 T-states total), CPU resumes.
	// The CPUStall(false) edge is sent on the T-state after the last stalled T-state.
	for i := 0; i < 4; i++ {
		u.Emulate()
	}
	if u.IsCPUClockStopped() {
		t.Fatalf("expected CPU resumed after stall exhausted")
	}
	if fakeSock.stallCalls != 2 || fakeSock.cpuStallState {
		t.Fatalf("expected one CPUStall(false) edge, got calls=%d state=%v",
			fakeSock.stallCalls, fakeSock.cpuStallState)
	}

	// Run 28 more T-states to reach /INT end (32 total).
	for i := 0; i < 28; i++ {
		u.Emulate()
	}

	if fakeSock.irqCleared == 0 {
		t.Fatalf("expected IRQClear() at /INT end")
	}
}

// TestStallWarmResetClears verifies WarmReset clears the stall state while
// keeping the counters.
func TestStallWarmResetClears(t *testing.T) {
	u := newTestULA()

	u.timing.hcT = 10
	u.timing.vc = 100
	u.contention.updateRow(u.timing.vc)
	u.timing.requestStall(6)

	u.WarmReset()

	if u.timing.stallPending || u.timing.stallRemain != 0 {
		t.Fatalf("expected WarmReset to clear stall state")
	}
	if u.timing.hcT != 10 || u.timing.vc != 100 {
		t.Fatalf("expected WarmReset to keep counters, got hcT=%d vc=%d",
			u.timing.hcT, u.timing.vc)
	}
	if u.IsCPUClockStopped() {
		t.Fatalf("expected IsCPUClockStopped() false after WarmReset")
	}
}
