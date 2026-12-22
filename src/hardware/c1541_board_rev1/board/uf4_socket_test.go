package board

import (
	"testing"

	"github.com/markel1974/symphony/src/hardware/ttl74ls193_rev1"
)

type cellCounter struct{ n int }

func (c *cellCounter) BitCellClock() { c.n++ }

func newUF4(t *testing.T) (*UF4Socket, *cellCounter) {
	t.Helper()
	out := &cellCounter{}
	s := NewUF4Socket(nil, "TEST", nil, nil, out)
	if err := s.insert(ttl74ls193_rev1.NewTTL74LS193(nil, nil, "TEST", uf4Instance)); err != nil {
		t.Fatal(err)
	}
	return s, out
}

// TestUF4DividesByFour: UF4 QB rises once every 4 encoder clock pulses.
func TestUF4DividesByFour(t *testing.T) {
	s, out := newUF4(t)
	for i := 0; i < 400; i++ {
		s.SetEncoderClock(true)
		s.SetEncoderClock(false)
	}
	if out.n != 100 {
		t.Errorf("%d bit cells in 400 clock pulses, want 100", out.n)
	}
}

// TestUF4NotInserted: driving the clock before insertion is harmless.
func TestUF4NotInserted(t *testing.T) {
	s := NewUF4Socket(nil, "TEST", nil, nil, &cellCounter{})
	s.SetEncoderClock(true)
	s.SetEncoderClock(false)
	s.Reset()
}

// TestClockChainBitCellTiming wires UE7 -> UF4 as on the board and checks the
// bit cell time: 3.25/3.50/3.75/4.00 µs for density 3/2/1/0, i.e. a byte
// (8 cells) every 26/28/30/32 µs.
func TestClockChainBitCellTiming(t *testing.T) {
	for d, usPerByte := range map[uint8]int{3: 26, 2: 28, 1: 30, 0: 32} {
		uf4, cells := newUF4(t)
		ue7 := NewUE7Socket(nil, "TEST", uf4)
		if err := ue7.insert(ttl74ls193_rev1.NewTTL74LS193(nil, nil, "TEST", 0)); err != nil {
			t.Fatal(err)
		}
		ue7.SetDensity(d)
		const bytes = 1000
		for i := 0; i < bytes*usPerByte; i++ {
			ue7.OscillatorTick()
		}
		if got := cells.n / 8; got < bytes-1 || got > bytes {
			t.Errorf("d=%d: %d byte times (%d cells) in %d µs, want %d", d, got, cells.n, bytes*usPerByte, bytes)
		}
	}
}
