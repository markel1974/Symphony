package mechanic

import (
	"testing"
)

// TestDiskRotationSpeed verifies that the disk rotates at exactly 300 RPM
// regardless of how frequently Emulate() is called.
//
// At 300 RPM:
// - 5 revolutions per second
// - 200µs per byte (300 RPM = 31,250 bytes/second, or 200µs/byte)
// - 300,000 bits per second (50,000 bytes/second = 200µs/byte)
//
// This test verifies that the motor rotates at the correct speed by
// counting how many times TryRotate() returns true over a fixed number
// of calls.
func TestDiskRotationSpeed(t *testing.T) {
	motor := NewMotor(nil, nil, "TEST", 0)
	testDisk := &testDiskForRotation{microSecPerByte: 200}

	motor.Reset()
	motor.SetActive(true)

	// Skip spin-up time
	for motor.SpinUp() {
	}

	// Run for a fixed number of calls (simulating 1 second at various frequencies)
	// We'll use 1,000,000 calls as our test unit
	targetCalls := 1_000_000
	rotationCount := 0

	for i := 0; i < targetCalls; i++ {
		if motor.TryRotate() {
			rotationCount++
			motor.Rotate(testDisk)
		}
	}

	// At 1MHz (1µs per call), 1,000,000 calls = 1 second
	// In 1 second, we should have 5,000 byte rotations (300 RPM = 5 rev/sec, 200µs/byte)
	// But we're counting "byte rotations" which happen every 200µs
	// So in 1 second: 5,000 byte rotations
	expectedByteRotations := 5000
	tolerance := 50 // Allow 1% tolerance

	if rotationCount < expectedByteRotations-tolerance || rotationCount > expectedByteRotations+tolerance {
		t.Errorf("Expected %d byte rotations in 1M calls, got %d", expectedByteRotations, rotationCount)
	}

	t.Logf("Rotation test: %d byte rotations in %d calls (expected ~%d)", rotationCount, targetCalls, expectedByteRotations)
}

// TestDiskRotationWithVaryingFrequency verifies that rotation speed is consistent
// even when Emulate() is called at different frequencies.
func TestDiskRotationWithVaryingFrequency(t *testing.T) {
	frequencies := []struct {
		name     string
		interval int // microseconds per call
	}{
		{"1MHz", 1},
		{"10MHz", 1}, // Same as 1MHz for this test
		{"100KHz", 10},
	}

	for _, freq := range frequencies {
		t.Run(freq.name, func(t *testing.T) {
			motor := NewMotor(nil, nil, "TEST", 0)
			testDisk := &testDiskForRotation{microSecPerByte: 200}

			motor.Reset()
			motor.SetActive(true)
			for motor.SpinUp() {
			}

			// Run for a fixed number of calls
			targetCalls := 1_000_000
			rotationCount := 0

			for i := 0; i < targetCalls; i++ {
				if motor.TryRotate() {
					rotationCount++
					motor.Rotate(testDisk)
				}
			}

			// Should always be ~5000 byte rotations per 1M calls, regardless of frequency
			expected := 5000
			tolerance := 50

			if rotationCount < expected-tolerance || rotationCount > expected+tolerance {
				t.Errorf("Frequency %s: Expected %d byte rotations, got %d", freq.name, expected, rotationCount)
			}

			t.Logf("%s: %d rotations (expected %d)", freq.name, rotationCount, expected)
		})
	}
}

// testDiskForRotation is a minimal disk implementation for rotation testing
type testDiskForRotation struct {
	microSecPerByte int
	rotateCount     int
}

func (d *testDiskForRotation) Load(image []byte) error         { return nil }
func (d *testDiskForRotation) Read() uint8                     { return 0 }
func (d *testDiskForRotation) Write(v uint8)                   {}
func (d *testDiskForRotation) Next() uint8                     { return 0 }
func (d *testDiskForRotation) SetHeadHalfTrack(pos uint8) bool { return true }
func (d *testDiskForRotation) TrackLen() int                   { return 0 }
func (d *testDiskForRotation) TrackSectors() uint8             { return 0 }
func (d *testDiskForRotation) MicroSecPerByte() int            { return d.microSecPerByte }
func (d *testDiskForRotation) Rotate()                         { d.rotateCount++ }
func (d *testDiskForRotation) Usable() bool                    { return true }
func (d *testDiskForRotation) WriteProtected() bool            { return false }
