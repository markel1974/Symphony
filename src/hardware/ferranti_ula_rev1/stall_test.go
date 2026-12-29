package ferranti_ula_rev1

import "testing"

// TestStall_StateConsistency verifies that a stall of n T-states freezes the
// CPU clock for exactly n T-states (design.md §5.4): the T-state where the
// residual count goes from 1 to 0 is still a stall T-state; the CPU resumes
// on the next call.
func TestStall_StateConsistency(t *testing.T) {
	u := newTestULA()

	// Request a stall of 3 T-states.
	u.contention.RequestStall(3)

	// Before any step: stall is pending.
	if !u.IsCPUClockStopped() {
		t.Fatal("IsCPUClockStopped should be true immediately after RequestStall")
	}

	// Stall T-states: StallStep() must return true exactly 3 times.
	for i := 1; i <= 3; i++ {
		if !u.contention.stallStep() {
			t.Fatalf("StallStep %d should return true", i)
		}
	}

	// CPU resumed: no more stall.
	if u.contention.stallStep() {
		t.Fatal("StallStep after exhaustion should return false")
	}
	if u.IsCPUClockStopped() {
		t.Fatal("IsCPUClockStopped should be false after stall exhaustion")
	}
}
