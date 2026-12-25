package mos6569

import "testing"

// TestGraphicsShiftRegisterHires: every graphics byte gives, MSB first, 3 for
// set bits and 0 for clear bits (RasterBeam.DrawStandard order).
func TestGraphicsShiftRegisterHires(t *testing.T) {
	r := NewGraphicsShiftRegister()
	for b := 0; b < 256; b++ {
		r.Load(uint8(b), 0, 0)
		for i := 0; i < 8; i++ {
			want := uint8(0)
			if b&(0x80>>i) != 0 {
				want = 3
			}
			if got := r.Step(false); got != want {
				t.Fatalf("byte %02x pixel %d: got %d, want %d", b, i, got, want)
			}
		}
	}
}

// TestGraphicsShiftRegisterMulticolor: every graphics byte gives the 4 bit
// pairs, MSB first, each for 2 pixels (RasterBeam.DrawMultiColor order).
func TestGraphicsShiftRegisterMulticolor(t *testing.T) {
	r := NewGraphicsShiftRegister()
	for b := 0; b < 256; b++ {
		r.Load(uint8(b), 0, 0)
		for i := 0; i < 8; i++ {
			want := uint8(b>>(6-(i&^1))) & 3
			if got := r.Step(true); got != want {
				t.Fatalf("byte %02x pixel %d: got %d, want %d", b, i, got, want)
			}
		}
	}
}

// TestGraphicsShiftRegisterLatches: the c-data are latched with the graphics
// byte; after the 8 bits the register outputs 0.
func TestGraphicsShiftRegisterLatches(t *testing.T) {
	r := NewGraphicsShiftRegister()
	r.Load(0xff, 0x5a, 0x0c)
	if r.VBuf() != 0x5a || r.CBuf() != 0x0c {
		t.Fatalf("latches: vbuf %02x cbuf %02x", r.VBuf(), r.CBuf())
	}
	for i := 0; i < 8; i++ {
		r.Step(false)
	}
	if got := r.Step(false); got != 0 {
		t.Errorf("after 8 pixels: got %d, want 0", got)
	}
	r.Reset()
	if r.VBuf() != 0 || r.CBuf() != 0 || r.Step(true) != 0 {
		t.Errorf("reset register not empty")
	}
}

// TestMultiColorPixels: multicolor pixels with MCM and BMM, or MCM and bit 3
// of the color nibble (also in the invalid modes, for the collisions).
func TestMultiColorPixels(t *testing.T) {
	for mode := uint8(0); mode < 8; mode++ {
		for _, cbuf := range []uint8{0x00, 0x08} {
			want := mode&1 != 0 && (mode&2 != 0 || cbuf != 0)
			if got := multiColorPixels(mode, cbuf); got != want {
				t.Errorf("mode %d cbuf %x: got %v, want %v", mode, cbuf, got, want)
			}
		}
	}
}

// TestGraphicsModeLatch: MCM and rising ECM/BMM at pixel 4, falling ECM/BMM
// at pixel 6, delayed MCM (and multicolor flip-flop clear on MCM rising) at
// pixel 7 (6569 draw_graphics8).
func TestGraphicsModeLatch(t *testing.T) {
	var m GraphicsModeLatch
	m.Pixel4(0b111) // ECM|BMM|MCM written
	if m.ColorMode() != 0b111 || m.mcmDelayed != 0 {
		t.Fatalf("pixel 4: color mode %03b delayed %d", m.ColorMode(), m.mcmDelayed)
	}
	if !m.Pixel7() || m.mcmDelayed != 1 {
		t.Fatalf("pixel 7: MCM rising not reported")
	}
	if m.Pixel7() {
		t.Fatalf("pixel 7: MCM rising reported twice")
	}
	m.Pixel4(0b001) // ECM|BMM cleared: falling edges wait for pixels 5 (BMM) and 6 (ECM)
	if m.ColorMode() != 0b111 {
		t.Fatalf("falling edge latched at pixel 4: %03b", m.ColorMode())
	}
	m.Pixel5(0b001)
	if m.ColorMode() != 0b101 {
		t.Fatalf("pixel 5: color mode %03b, want 101", m.ColorMode())
	}
	m.Pixel6(0b001)
	if m.ColorMode() != 0b001 {
		t.Fatalf("pixel 6: color mode %03b, want 001", m.ColorMode())
	}
}
