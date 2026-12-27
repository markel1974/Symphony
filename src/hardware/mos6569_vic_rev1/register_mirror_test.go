package mos6569

import "testing"

// TestRegisterMirrors checks that the chip decodes only A0-A5: the registers
// repeat every 64 bytes in $D000-$D3FF (Turrican writes $D011 through $D391).
func TestRegisterMirrors(t *testing.T) {
	h := newVICHarness(t)
	for _, base := range []uint16{0xd000, 0xd040, 0xd0c0, 0xd1c0, 0xd380} {
		h.vic.WriteRegister(base+0x20, uint8(base>>6)&0x0f)
		if got, want := h.r(0x20), uint8(base>>6)&0x0f|0xf0; got != want {
			t.Fatalf("write $%04x: $D020 = $%02x, want $%02x", base+0x20, got, want)
		}
		if got, want := h.vic.ReadRegister(base+0x20), h.r(0x20); got != want {
			t.Fatalf("read $%04x = $%02x, want $%02x", base+0x20, got, want)
		}
	}
	// $D02F-$D03F are unconnected in every mirror.
	if got := h.vic.ReadRegister(0xd3ff); got != 0xff {
		t.Fatalf("read $D3FF = $%02x, want $FF", got)
	}
}
