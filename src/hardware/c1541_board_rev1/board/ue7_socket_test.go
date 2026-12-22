package board

import (
	"testing"

	"github.com/markel1974/symphony/src/hardware/ttl74ls193_rev1"
)

// pulseCounter counts rising edges of the encoder/decoder clock trace.
type pulseCounter struct {
	n     int
	level bool
}

func (p *pulseCounter) SetEncoderClock(level bool) {
	if level && !p.level {
		p.n++
	}
	p.level = level
}

func newUE7(t *testing.T) (*UE7Socket, *pulseCounter) {
	t.Helper()
	out := &pulseCounter{}
	s := NewUE7Socket(nil, "TEST", out)
	if err := s.insert(ttl74ls193_rev1.NewTTL74LS193(nil, nil, "TEST", ue7Instance)); err != nil {
		t.Fatal(err)
	}
	return s, out
}

// TestUE7DividerRatios verifies the 1541 encoder/decoder clock: 16 MHz
// divided by 13/14/15/16 for density 3/2/1/0 (service manual table).
func TestUE7DividerRatios(t *testing.T) {
	for d, div := range map[uint8]int{3: 13, 2: 14, 1: 15, 0: 16} {
		s, out := newUE7(t)
		s.SetDensity(d)
		const us = 13 * 14 * 15 * 16 // whole number of output periods for every divisor
		for i := 0; i < us; i++ {
			s.OscillatorTick()
		}
		want := us * masterClockPerCycle / div
		if diff := out.n - want; diff < -1 || diff > 1 {
			t.Errorf("d=%d: %d pulses in %d µs, want %d (16 MHz / %d)", d, out.n, us, want, div)
		}
	}
}

// TestUE7ByteTime: 32 encoder/decoder pulses per byte => 26/28/30/32 µs.
func TestUE7ByteTime(t *testing.T) {
	for d, usPerByte := range map[uint8]int{3: 26, 2: 28, 1: 30, 0: 32} {
		s, out := newUE7(t)
		s.SetDensity(d)
		for i := 0; i < usPerByte*100; i++ {
			s.OscillatorTick()
		}
		if bytes := out.n / 32; bytes < 99 || bytes > 100 {
			t.Errorf("d=%d: %d byte times in %d µs, want 100", d, bytes, usPerByte*100)
		}
	}
}

// TestDensityChangeTakesEffect: the divisor follows D0-D1 at the next reload.
func TestDensityChangeTakesEffect(t *testing.T) {
	s, out := newUE7(t)
	s.SetDensity(0)
	for i := 0; i < 1000; i++ {
		s.OscillatorTick()
	}
	slow := out.n
	out.n = 0
	s.SetDensity(3)
	for i := 0; i < 1000; i++ {
		s.OscillatorTick()
	}
	if out.n <= slow {
		t.Errorf("density 3 gave %d pulses vs %d at density 0: expected faster clock", out.n, slow)
	}
}

type densityRecorder struct{ values []uint8 }

func (r *densityRecorder) SetDensity(d uint8) { r.values = append(r.values, d) }

// TestVIA2PB5PB6DriveDensity: VIA2 PB5-PB6 are wired to D0-D1 of the divider.
func TestVIA2PB5PB6DriveDensity(t *testing.T) {
	rec := &densityRecorder{}
	v := NewVIA2Socket(nil, "TEST", nil, nil, rec, nil)
	v.SignalPRB(0x60) // PB6=1 PB5=1 -> 3
	v.SignalPRB(0x40) // PB6=1 PB5=0 -> 2
	v.SignalPRB(0x40) // no change -> not signalled
	v.SignalPRB(0x20) // PB6=0 PB5=1 -> 1
	v.SignalPRB(0x00) // -> 0
	want := []uint8{3, 2, 1, 0}
	if len(rec.values) != len(want) {
		t.Fatalf("density values %v, want %v", rec.values, want)
	}
	for i := range want {
		if rec.values[i] != want[i] {
			t.Fatalf("density values %v, want %v", rec.values, want)
		}
	}
}
