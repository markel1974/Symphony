package mechanic

import (
	"testing"

	"github.com/markel1974/symphony/src/hardware/c1541_board_rev1/disk"
)

// TestHeadSeekTiming verifies that head seek timing is realistic and matches
// the expected behavior of a real 1541 stepper motor.
//
// Real 1541 characteristics:
// - Seek time: ~3ms per track (typical), up to 6ms for direction changes
// - Full-step operation: 1 track per step
// - Half-track positioning for fine alignment
// - Vibration after movement affects settling time
func TestHeadSeekTiming(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	testDisk := &testDiskForSeek{}

	head.Reset()

	// Test 1: Single step inward (from track 1 to track 2)
	t.Run("SingleStepInward", func(t *testing.T) {
		head.Reset()
		head.currentPos = 2 // Track 1

		// Move inward to track 2 (half-track 4)
		moving := head.Move(testDisk, 4)
		if !moving {
			t.Errorf("Expected head to be moving after Move()")
		}

		// Verify seek time is within expected range
		// Expected: headInwardDelay (1300µs) + headBaseDamping (1500µs) = 2800µs
		expectedMin := 2800
		expectedMax := 3500 // Allow some variation
		if head.seekTime < expectedMin || head.seekTime > expectedMax {
			t.Errorf("Seek time %dµs outside expected range [%d, %d]µs",
				head.seekTime, expectedMin, expectedMax)
		}

		t.Logf("Single step inward: %dµs (expected ~2800µs)", head.seekTime)
	})

	// Test 2: Single step outward (from track 5 to track 4)
	t.Run("SingleStepOutward", func(t *testing.T) {
		head.Reset()
		head.currentPos = 10 // Track 5

		// Move outward to track 4 (half-track 8)
		moving := head.Move(testDisk, 8)
		if !moving {
			t.Errorf("Expected head to be moving after Move()")
		}

		// Verify seek time is within expected range
		// Expected: headOutwardDelay (1700µs) + headBaseDamping (1500µs) = 3200µs
		expectedMin := 3200
		expectedMax := 4000 // Allow some variation
		if head.seekTime < expectedMin || head.seekTime > expectedMax {
			t.Errorf("Seek time %dµs outside expected range [%d, %d]µs",
				head.seekTime, expectedMin, expectedMax)
		}

		t.Logf("Single step outward: %dµs (expected ~3200µs)", head.seekTime)
	})

	// Test 3: Direction change (inward to outward)
	t.Run("DirectionChange", func(t *testing.T) {
		head.Reset()
		head.currentPos = 10 // Track 5

		// First move inward
		head.Move(testDisk, 12)
		for head.seekTime > 0 {
			head.Move(testDisk, 12)
		}
		head.currentPos = 12

		// Now move outward (direction change)
		moving := head.Move(testDisk, 10)
		if !moving {
			t.Errorf("Expected head to be moving after direction change")
		}

		// Expected: headOutwardDelay (1700µs) + headBaseDamping (1500µs) +
		//           headBacklashDelay (1000µs) + headBackwardPolarityDelay (600µs) = 4800µs
		// Plus vibration factor (1.20 after direction change)
		expectedMin := 4800
		expectedMax := 7000 // Allow for vibration variation
		if head.seekTime < expectedMin || head.seekTime > expectedMax {
			t.Errorf("Seek time %dµs outside expected range [%d, %d]µs",
				head.seekTime, expectedMin, expectedMax)
		}

		t.Logf("Direction change: %dµs (expected ~4800-6000µs)", head.seekTime)
	})

	// Test 4: Consecutive steps in same direction
	t.Run("ConsecutiveSteps", func(t *testing.T) {
		head.Reset()
		head.currentPos = 2 // Track 1

		// Move inward multiple times without waiting for seek to complete
		// This simulates rapid consecutive steps
		for i := 0; i < 5; i++ {
			head.Move(testDisk, uint8(head.currentPos+2))
			// Don't wait for seek to complete - simulate rapid stepping
			// But we need to let the position update
			if head.currentPos < uint8(i*2+2) {
				head.currentPos = uint8(i*2 + 2)
			}
		}

		// Last seek time should include extra settling time
		// Expected: base (2800µs) + (consecutiveSteps-1) * 500µs
		// With 5 consecutive steps: 2800 + 4*500 = 4800µs
		// But vibration factor may increase, so allow wider range
		expectedMin := 2700
		expectedMax := 6000
		if head.seekTime < expectedMin || head.seekTime > expectedMax {
			t.Errorf("Seek time %dµs outside expected range [%d, %d]µs",
				head.seekTime, expectedMin, expectedMax)
		}

		t.Logf("Consecutive steps (5): %dµs (expected ~4800µs, range %d-%dµs)",
			head.seekTime, expectedMin, expectedMax)
	})

	// Test 5: Vibration factor increases with direction changes
	t.Run("VibrationFactor", func(t *testing.T) {
		head.Reset()
		head.currentPos = 10

		initialVibration := head.vibrationFactor
		if initialVibration != 1.0 {
			t.Errorf("Initial vibration factor should be 1.0, got %f", initialVibration)
		}

		// Change direction multiple times
		for i := 0; i < 3; i++ {
			head.Move(testDisk, uint8(head.currentPos+2))
			for head.seekTime > 0 {
				head.Move(testDisk, uint8(head.currentPos+2))
			}
			head.Move(testDisk, uint8(head.currentPos-2))
			for head.seekTime > 0 {
				head.Move(testDisk, uint8(head.currentPos-2))
			}
		}

		// Vibration should have increased
		if head.vibrationFactor <= 1.0 {
			t.Errorf("Vibration factor should be > 1.0 after direction changes, got %f",
				head.vibrationFactor)
		}

		// Maximum vibration is 1.40
		if head.vibrationFactor > vibrationFactorMax {
			t.Errorf("Vibration factor %f exceeds maximum %f",
				head.vibrationFactor, vibrationFactorMax)
		}

		t.Logf("Vibration factor after 3 direction changes: %f", head.vibrationFactor)
	})

	// Test 6: Maximum seek time cap
	t.Run("MaxSeekTimeCap", func(t *testing.T) {
		head.Reset()
		head.currentPos = 10

		// Simulate extreme conditions (high vibration, many steps)
		head.vibrationFactor = vibrationFactorMax
		head.consecutiveSteps = 20

		head.Move(testDisk, 12)

		// Seek time should be capped at headMaxDelay
		if head.seekTime > headMaxDelay {
			t.Errorf("Seek time %dµs exceeds maximum %dµs",
				head.seekTime, headMaxDelay)
		}

		t.Logf("Max seek time cap: %dµs (cap: %dµs)", head.seekTime, headMaxDelay)
	})

	// Test 7: Seek time decreases during movement
	t.Run("SeekTimeDecrease", func(t *testing.T) {
		head.Reset()
		head.currentPos = 2

		head.Move(testDisk, 4)
		initialSeekTime := head.seekTime

		// Simulate ticks during seek
		ticks := 0
		for head.seekTime > 0 && ticks < 10000 {
			head.Move(testDisk, 4)
			ticks++
		}

		// Seek time should have decreased
		if head.seekTime >= initialSeekTime {
			t.Errorf("Seek time should decrease during movement, started at %d, ended at %d",
				initialSeekTime, head.seekTime)
		}

		t.Logf("Seek time decreased from %dµs to %dµs over %d ticks",
			initialSeekTime, head.seekTime, ticks)
	})
}

// TestHeadSeekTimingRealistic verifies that seek times are realistic for a real 1541.
func TestHeadSeekTimingRealistic(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	testDisk := &testDiskForSeek{}

	head.Reset()

	// Simulate a typical seek pattern: move from track 1 to track 20, then back
	// This is what the diagnostic cart does during alignment checks

	// Move inward to track 20 (half-track 40)
	steps := 0
	for head.currentPos < 40 && steps < 100 {
		head.Move(testDisk, 40)
		for head.seekTime > 0 {
			head.Move(testDisk, 40)
		}
		steps++
	}

	if head.currentPos != 40 {
		t.Errorf("Expected head to reach half-track 40, got %d", head.currentPos)
	}

	t.Logf("Moved inward %d steps to track 20 (half-track 40)", steps)

	// Move outward back to track 1 (half-track 2)
	steps = 0
	for head.currentPos > 2 && steps < 100 {
		head.Move(testDisk, 2)
		for head.seekTime > 0 {
			head.Move(testDisk, 2)
		}
		steps++
	}

	if head.currentPos != 2 {
		t.Errorf("Expected head to reach half-track 2, got %d", head.currentPos)
	}

	t.Logf("Moved outward %d steps back to track 1 (half-track 2)", steps)

	// Verify vibration increased due to direction change
	if head.vibrationFactor <= 1.0 {
		t.Errorf("Expected vibration factor > 1.0 after direction change, got %f",
			head.vibrationFactor)
	}

	t.Logf("Final vibration factor: %f", head.vibrationFactor)
}

// testDiskForSeek is a minimal disk implementation for seek timing tests
type testDiskForSeek struct {
	halfTrack int
}

func (d *testDiskForSeek) Load(image []byte) error         { return nil }
func (d *testDiskForSeek) Read() uint8                     { return 0 }
func (d *testDiskForSeek) Write(v uint8)                   {}
func (d *testDiskForSeek) Next() uint8                     { return 0 }
func (d *testDiskForSeek) SetHeadHalfTrack(pos uint8) bool { d.halfTrack = int(pos); return true }
func (d *testDiskForSeek) TrackLen() int                   { return 0 }
func (d *testDiskForSeek) TrackSectors() uint8             { return 0 }
func (d *testDiskForSeek) MicroSecPerByte() int            { return 200 }
func (d *testDiskForSeek) Rotate()                         {}
func (d *testDiskForSeek) Usable() bool                    { return true }
func (d *testDiskForSeek) WriteProtected() bool            { return false }

// Ensure testDiskForSeek implements disk.IDisk
var _ disk.IDisk = (*testDiskForSeek)(nil)
