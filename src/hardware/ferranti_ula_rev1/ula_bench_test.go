package ferranti_ula_rev1

import "testing"

// tStatesPerFrame is one full 48K frame: 312 lines x 224 T-states.
const tStatesPerFrame = vcMax * hcMax

// newBenchULA returns a ULA with non-trivial screen content (bitmap and
// attributes with flash/bright set) so every pixel path is exercised.
func newBenchULA() *ULA {
	u := newTestULA()
	for i := 0; i < 0x1800; i++ {
		u.WriteDirect(0x4000+uint16(i), uint8(i*37+11)) // bitmap
	}
	for i := 0x1800; i < 0x1B00; i++ {
		u.WriteDirect(0x4000+uint16(i), uint8(i*53+7)) // attributes
	}
	return u
}

// BenchmarkEmulateFrame measures one full frame of the T-state machine.
func BenchmarkEmulateFrame(b *testing.B) {
	u := newBenchULA()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for t := 0; t < tStatesPerFrame; t++ {
			u.Emulate()
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*tStatesPerFrame), "ns/T-state")
}

// BenchmarkIODelay measures the I/O contention lookup over every position
// of a frame, for the most expensive pattern (4 contended segments).
func BenchmarkIODelay(b *testing.B) {
	c := newTestULA().contention
	var sink uint8
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.timing.vc = uint16(i/hcMax) % vcMax
		c.timing.hcT = uint16(i % hcMax)
		sink += c.IODelay(ModeOddHigh)
	}
	_ = sink
}
