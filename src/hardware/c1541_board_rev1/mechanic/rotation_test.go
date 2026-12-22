package mechanic

import (
	"testing"
)

// bitCellsFor returns how many bit cells (UF4 QB edges: 4 pulses of the
// 16 MHz / (16-d) encoder/decoder clock) elapse in us microseconds.
func bitCellsFor(us int, d int) int {
	return us * 16 / (16 - d) / 4
}

// TestDiskByteTimingFromDensityClock verifies that a byte time elapses every
// bitCellsPerByte bit cells, i.e. 26/28/30/32 µs for density 3/2/1/0.
func TestDiskByteTimingFromDensityClock(t *testing.T) {
	cases := []struct {
		d       int
		usPerB  int
		trackSz int
	}{
		{3, 26, 7692}, {2, 28, 7140}, {1, 30, 6666}, {0, 32, 6247},
	}
	for _, c := range cases {
		a := NewAsync(nil, nil, "TEST", 0)
		d := &testDiskForRotation{}
		_ = a.InsertDisk(d)
		a.SetMotor(true)
		a.motor.spinUpTime = 0

		const seconds = 1
		us := seconds * 1_000_000
		for i := 0; i < bitCellsFor(us, c.d); i++ {
			a.BitCellClock()
		}
		want := us / c.usPerB
		if diff := d.rotateCount - want; diff < -1 || diff > 1 {
			t.Errorf("d=%d: %d bytes in 1 s, want %d (%d µs/byte)", c.d, d.rotateCount, want, c.usPerB)
		}
		// One revolution of the matching zone takes ~200 ms (300 RPM).
		rev := float64(c.trackSz*c.usPerB) / 1000.0
		if rev < 199.5 || rev > 200.5 {
			t.Errorf("d=%d: revolution %.2f ms, want ~200 ms", c.d, rev)
		}
	}
}

// TestNoDiskMotionWithoutMotor verifies that bit cells are ignored while the
// motor is off or spinning up.
func TestNoDiskMotionWithoutMotor(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	d := &testDiskForRotation{}
	_ = a.InsertDisk(d)

	for i := 0; i < 10*bitCellsPerByte; i++ {
		a.BitCellClock()
	}
	if d.rotateCount != 0 {
		t.Errorf("motor off: %d bytes, want 0", d.rotateCount)
	}

	a.SetMotor(true) // spin-up pending
	for i := 0; i < 10*bitCellsPerByte; i++ {
		a.BitCellClock()
	}
	if d.rotateCount != 0 {
		t.Errorf("spinning up: %d bytes, want 0", d.rotateCount)
	}

	for a.motor.SpinUp() {
	}
	for i := 0; i < 10*bitCellsPerByte; i++ {
		a.BitCellClock()
	}
	if d.rotateCount != 10 {
		t.Errorf("at speed: %d bytes in 10 byte times, want 10", d.rotateCount)
	}
}

// testDiskForRotation is a minimal disk implementation for rotation testing
type testDiskForRotation struct {
	rotateCount int
}

func (d *testDiskForRotation) Load(image []byte) error         { return nil }
func (d *testDiskForRotation) Read() uint8                     { return 0 }
func (d *testDiskForRotation) Write(v uint8)                   {}
func (d *testDiskForRotation) Next() uint8                     { return 0 }
func (d *testDiskForRotation) SetHeadHalfTrack(pos uint8) bool { return true }
func (d *testDiskForRotation) TrackLen() int                   { return 0 }
func (d *testDiskForRotation) TrackSectors() uint8             { return 0 }
func (d *testDiskForRotation) MicroSecPerByte() int            { return 0 }
func (d *testDiskForRotation) Rotate()                         { d.rotateCount++ }
func (d *testDiskForRotation) Usable() bool                    { return true }
func (d *testDiskForRotation) WriteProtected() bool            { return false }
