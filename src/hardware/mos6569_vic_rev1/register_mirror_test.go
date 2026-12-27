package mos6569

import "testing"

// The VIC decodes only the address lines A0-A5: its 64 register slots repeat
// 16 times in $D000-$D3FF. Software uses the mirrors (Turrican writes $D011
// through $D391), so a write or a read through any mirror must reach the same
// register as the canonical address.

const (
	vicIOBase    = 0xd000
	vicIOSize    = 0x400
	vicMirrorLen = 0x40
)

// mirrorReadback lists the registers whose written value can be read back,
// with the bits the chip forces to 1 on read. Raster ($11 bit 7, $12), light
// pen ($13/$14), IRQ latch ($19) and collisions ($1E/$1F) are excluded: their
// read value does not depend only on the last write.
var mirrorReadback = map[uint16]uint8{
	0x00: 0x00, 0x01: 0x00, 0x02: 0x00, 0x03: 0x00, 0x04: 0x00, 0x05: 0x00, 0x06: 0x00, 0x07: 0x00,
	0x08: 0x00, 0x09: 0x00, 0x0a: 0x00, 0x0b: 0x00, 0x0c: 0x00, 0x0d: 0x00, 0x0e: 0x00, 0x0f: 0x00,
	0x10: 0x00,                                                 // sprite X MSB
	0x15: 0x00,                                                 // sprite enable
	0x16: 0xc0,                                                 // CR2: bits 6-7 unused
	0x17: 0x00,                                                 // sprite Y expansion
	0x18: 0x01,                                                 // memory pointers: bit 0 unused
	0x1a: 0xf0,                                                 // IRQ mask: bits 4-7 unused
	0x1b: 0x00,                                                 // sprite priority
	0x1c: 0x00,                                                 // sprite multicolor
	0x1d: 0x00,                                                 // sprite X expansion
	0x20: 0xf0, 0x21: 0xf0, 0x22: 0xf0, 0x23: 0xf0, 0x24: 0xf0, // border and background colors
	0x25: 0xf0, 0x26: 0xf0, // sprite multicolors
	0x27: 0xf0, 0x28: 0xf0, 0x29: 0xf0, 0x2a: 0xf0, 0x2b: 0xf0, 0x2c: 0xf0, 0x2d: 0xf0, 0x2e: 0xf0, // sprite colors
}

// TestRegisterMirrorsWrite writes every register through every mirror and reads
// it back through the canonical address and through all the other mirrors.
func TestRegisterMirrorsWrite(t *testing.T) {
	h := newVICHarness(t)
	for mirror := uint16(0); mirror < vicIOSize; mirror += vicMirrorLen {
		for reg, forced := range mirrorReadback {
			value := uint8(mirror>>6)<<4 ^ uint8(reg)*7 ^ 0x5a
			h.vic.WriteRegister(vicIOBase+mirror+reg, value)
			want := value | forced
			for read := uint16(0); read < vicIOSize; read += vicMirrorLen {
				if got := h.vic.ReadRegister(vicIOBase + read + reg); got != want {
					t.Fatalf("write $%02X to $%04X, read $%04X = $%02X, want $%02X", value, vicIOBase+mirror+reg, vicIOBase+read+reg, got, want)
				}
			}
		}
	}
}

// TestRegisterMirrorsCR1 checks the case found in Turrican: the video mode
// set through a high mirror of $D011 ($D391) is the one seen at $D011.
func TestRegisterMirrorsCR1(t *testing.T) {
	h := newVICHarness(t)
	h.vic.WriteRegister(0xd111, 0x7b) // ECM+BMM: invalid mode, black screen
	h.vic.WriteRegister(0xd391, 0x3b) // back to bitmap mode
	if got := h.r(0x11) & 0x7f; got != 0x3b {
		t.Fatalf("$D011 = $%02X after writing $3B to $D391, want $3B", got)
	}
}

// TestRegisterMirrorsUnconnected checks that $2F-$3F read $FF in every mirror
// and that writing them does not change any register.
func TestRegisterMirrorsUnconnected(t *testing.T) {
	h := newVICHarness(t)
	before := make([]uint8, 0x2f)
	for reg := range before {
		before[reg] = h.r(uint16(reg))
	}
	for mirror := uint16(0); mirror < vicIOSize; mirror += vicMirrorLen {
		for reg := uint16(0x2f); reg < vicMirrorLen; reg++ {
			addr := vicIOBase + mirror + reg
			h.vic.WriteRegister(addr, 0x00)
			if got := h.vic.ReadRegister(addr); got != 0xff {
				t.Fatalf("read $%04X = $%02X, want $FF", addr, got)
			}
		}
	}
	for reg, forced := range mirrorReadback {
		if got := h.r(reg); got != before[reg]|forced {
			t.Fatalf("$D0%02X changed after writes to unconnected registers: $%02X, want $%02X", reg, got, before[reg]|forced)
		}
	}
}
