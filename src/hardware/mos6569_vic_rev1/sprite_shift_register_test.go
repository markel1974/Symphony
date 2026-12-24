package mos6569

import (
	"strings"
	"testing"
)

// newTestShiftRegister returns a started shift register loaded with the
// three bytes b0, b1, b2 (latch slot 0).
func newTestShiftRegister(b0, b1, b2 uint8) *SpriteShiftRegister {
	l := NewSpriteLatch()
	l.SetData(latchData0, b0)
	l.SetData(latchData1, b1)
	l.SetData(latchData2, b2)
	r := NewShiftRegister()
	r.Start()
	r.LoadData(l.GetData())
	return r
}

// run steps the register with fixed bits until it is empty (as the pixel
// generator does: register and pixel register both empty) and returns the
// pixels as a string ('.' transparent, '1' $D025, '2' sprite color, '3'
// $D026), without the transparent pixels at the end.
func run(r *SpriteShiftRegister, multiColor, expanded bool) string {
	s := ""
	for i := 0; i < 100; i++ {
		if r.Empty() {
			return strings.TrimRight(s, ".")
		}
		s += string(".123"[r.Step(multiColor, expanded)])
	}
	return s + "!" // never empty
}

func TestShiftRegisterHires(t *testing.T) {
	got := run(newTestShiftRegister(0x80, 0x00, 0x01), false, false)
	want := "2......................2"
	if got != want {
		t.Errorf("hires: got %q, want %q", got, want)
	}
}

func TestShiftRegisterHiresExpanded(t *testing.T) {
	got := run(newTestShiftRegister(0xc0, 0x00, 0x01), false, true)
	want := "2222" + strings.Repeat(".", 42) + "22" // bits 0-1, 2-22, 23
	if got != want {
		t.Errorf("hires expanded: got %q (%d), want %q", got, len(got), want)
	}
}

func TestShiftRegisterMulticolor(t *testing.T) {
	// pairs 01 10 11 00 | 00.. | ..11
	got := run(newTestShiftRegister(0x6c, 0x00, 0x03), true, false)
	want := "112233.." + "........" + "......33"
	if got != want {
		t.Errorf("multicolor: got %q, want %q", got, want)
	}
}

// An expansion change in the middle continues from the current bit.
func TestShiftRegisterExpansionMidway(t *testing.T) {
	r := newTestShiftRegister(0x55, 0x55, 0x55) // bit k set for odd k
	s := ""
	for i := 0; i < 10; i++ { // bits 0..9 unexpanded
		p := r.Step(false, false)
		s += string(".123"[p])
	}
	s += run(r, false, true) // bits 10..23 expanded: 28 pixels
	want := ".2.2.2.2.2" + "..22..22..22..22..22..22..22"
	if s != want {
		t.Errorf("expansion midway: got %q, want %q", s, want)
	}
}

// After the last bit an unaligned multicolor pair stays out one more pixel
// (two expanded): the multicolor flip-flop skips the next load.
func TestShiftRegisterMulticolorResidual(t *testing.T) {
	r := newTestShiftRegister(0x00, 0x00, 0x03)
	r.Step(false, false) // bit 0 hires: the multicolor flip-flop stays set
	got := run(r, true, false)
	// pairs loaded at odd bits: (21,22)=01, then (23,24)=10 held 1 more pixel
	want := strings.Repeat(".", 20) + "11" + "22"
	if got != want {
		t.Errorf("residual: got %q, want %q", got, want)
	}

	r = newTestShiftRegister(0x00, 0x00, 0x03)
	r.Step(false, true) // bit 0 expanded: 2 pixels
	r.Step(false, true)
	got = run(r, true, true)
	want = strings.Repeat(".", 40) + "1111" + "2222"
	if got != want {
		t.Errorf("residual expanded: got %q, want %q", got, want)
	}
}

func TestShiftRegisterReset(t *testing.T) {
	r := newTestShiftRegister(0xff, 0xff, 0xff)
	r.Step(false, false)
	r.Reset()
	if !r.Empty() {
		t.Errorf("reset register not empty")
	}
	if p := r.Step(false, false); p != 0 {
		t.Errorf("reset register outputs %d, want 0 (no data)", p)
	}
}
