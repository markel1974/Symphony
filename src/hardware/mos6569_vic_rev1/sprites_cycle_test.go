package mos6569

// sprites_cycle_test.go: sprites are generated pixel by pixel while the beam
// moves (8 pixels per cycle, like the graphics), using the register values of
// that moment. PAL: the pixels of beam column c (x = 8c..8c+7) are generated in
// cycle 13+c; a sprite at X starts at beam x = X+8.
//
// A register written by the harness after runTo(line, n) is a CPU write in
// cycle n-1. Color registers: on the 6569 the new color is output from the
// second pixel of the column of that cycle (the color resolution stage of
// RasterBeam resolves a pixel while outputting the previous one).

import "testing"

const (
	testLine    = 110 // a line in the middle of sprites at Y=100
	testSpriteY = 100
)

// solidForeground fills the screen with a character whose pixels are all set,
// in color fg, so every graphics pixel is foreground.
func (h *vicHarness) solidForeground(fg uint8) {
	for i := 0; i < 8; i++ {
		h.socket.charRom[0xa0*8+i] = 0xff
	}
	for i := 0; i < 1000; i++ {
		h.socket.ram[0x0400+i] = 0xa0
		h.socket.colorRam[i] = fg
	}
}

// emptyForeground: no foreground pixels at all (no sprite-background collisions).
func (h *vicHarness) emptyForeground() {
	for i := range h.socket.charRom {
		h.socket.charRom[i] = 0
	}
}

func (h *vicHarness) expectPixels(y uint16, from, to int, color int, what string) {
	h.t.Helper()
	for x := from; x < to; x++ {
		if got := h.pixel(y, x); got != color {
			h.t.Errorf("%s: line %d x=%d color %d, want %d", what, y, x, got, color)
			return
		}
	}
}

// TestSpriteColorChangeMidLine: $D027 written while sprite 0 is being drawn:
// the pixels already generated keep the old color, the rest use the new one.
func TestSpriteColorChangeMidLine(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.sprite(0, 100, testSpriteY, 2, 0xff) // beam x 108..131, cycles 26..29
	h.runFrames(1)
	h.runTo(testLine, 28) // write in cycle 27: column x 112..119
	h.w(0x27, 5)
	h.runTo(testLine+1, 3)
	h.expectPixels(testLine, 108, 113, 2, "before the write")
	h.expectPixels(testLine, 113, 132, 5, "after the write")
}

// TestSpritePriorityChangeMidLine: $D01B written mid-sprite: the chip latches
// it before pixel 6 of the cycle, so from pixel 6 of the column of the write
// the foreground covers the sprite (spritesplit/ss-pri).
func TestSpritePriorityChangeMidLine(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.solidForeground(1)
	h.sprite(0, 100, testSpriteY, 2, 0xff)
	h.runFrames(1)
	h.runTo(testLine, 28)
	h.w(0x1b, 0x01) // sprite 0 behind foreground, write in cycle 27: column x 112..119
	h.runTo(testLine+1, 3)
	h.expectPixels(testLine, 108, 118, 2, "sprite in front")
	h.expectPixels(testLine, 118, 132, 1, "sprite behind foreground")
}

// TestSpriteBackgroundCollisionMaskPerPixel: the sprite-background collision
// mask is the graphics foreground pixel by pixel. Characters with only their
// last pixel set (x = 8k+7, XSCROLL 0) and a sprite with one pixel every 8:
// on pixel 0 of the columns no collision (the old per-column hires mask moved
// bit 0 there), on pixel 7 a collision.
func TestSpriteBackgroundCollisionMaskPerPixel(t *testing.T) {
	for _, tc := range []struct {
		x    uint16 // sprite X: beam x = X + 8
		want uint8
	}{
		{96, 0x00}, // beam x 104, 112, 120: pixel 0 of the columns
		{95, 0x01}, // beam x 103, 111, 119: pixel 7, foreground
	} {
		h := newVICHarness(t)
		h.setupScreen(3)
		for i := 0; i < 8; i++ {
			h.socket.charRom[0xa0*8+i] = 0x01
		}
		for i := 0; i < 1000; i++ {
			h.socket.ram[0x0400+i] = 0xa0
			h.socket.colorRam[i] = 1
		}
		h.sprite(0, tc.x, testSpriteY, 2, 0x80) // bits 0, 8, 16 of every line
		h.runFrames(1)
		h.r(0x1f) // clear
		h.runFrames(1)
		if got := h.r(0x1f) & 0x01; got != tc.want {
			t.Errorf("sprite X=%d: $D01F bit 0 = %d, want %d", tc.x, got, tc.want)
		}
	}
}

// TestSpriteExpansionChangeMidSprite: $D01D set while sprite 0 is being drawn:
// the chip latches it before pixel 6 of the cycle of the write and the shift
// register continues from the current bit at half speed
// (spritesplit/ss-unexp-exp-hires). Pattern 0x55: bit k is set for odd k.
func TestSpriteExpansionChangeMidSprite(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.sprite(0, 100, testSpriteY, 2, 0x55) // beam x 108..
	h.runFrames(1)
	h.runTo(testLine, 28)
	h.w(0x1d, 0x01) // write in cycle 27: column x 112..119, latched at x 118
	h.runTo(testLine+1, 3)
	h.expectPixels(testLine, 117, 118, 2, "bit 9, unexpanded")
	h.expectPixels(testLine, 118, 120, 6, "bit 10, then held by the expansion flip-flop")
	h.expectPixels(testLine, 120, 122, 2, "bit 11, expanded")
	h.expectPixels(testLine, 122, 124, 6, "bit 12, expanded")
	h.expectPixels(testLine, 144, 146, 2, "bit 23, expanded")
	h.expectPixels(testLine, 146, 160, 6, "after the last bit")
}

// TestSpriteMulticolorChangeMidSprite: $D01C set while sprite 0 is being
// drawn: latched before pixel 7 of the cycle of the write; the toggle resets
// the multicolor flip-flop, so pixel 7 keeps the last hires pixel and the
// pairs are loaded from the next pixel (VICE spritesplit/ss-hires-mc).
func TestSpriteMulticolorChangeMidSprite(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.w(0x25, 9)
	h.w(0x26, 13)
	h.sprite(0, 100, testSpriteY, 2, 0x55)
	h.runFrames(1)
	h.runTo(testLine, 28)
	h.w(0x1c, 0x01) // write in cycle 27: column x 112..119, latched at x 119
	h.runTo(testLine+1, 3)
	h.expectPixels(testLine, 117, 118, 2, "hires bit 9")
	h.expectPixels(testLine, 118, 120, 6, "hires bit 10, held at the toggle")
	h.expectPixels(testLine, 120, 132, 9, "multicolor pairs 01")
	h.expectPixels(testLine, 132, 140, 6, "after the last bit")
}

// TestSpriteMulticolorRegisterMidLine: $D025 (multicolor 0) written mid-sprite.
func TestSpriteMulticolorRegisterMidLine(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.w(0x1c, 0x01) // sprite 0 multicolor
	h.w(0x25, 9)
	h.sprite(0, 100, testSpriteY, 2, 0x55) // all pixels "01" = multicolor 0
	h.runFrames(1)
	h.runTo(testLine, 28)
	h.w(0x25, 13)
	h.runTo(testLine+1, 3)
	h.expectPixels(testLine, 108, 113, 9, "before the write")
	h.expectPixels(testLine, 113, 132, 13, "after the write")
}

// TestSpriteXChangeBeforeStart: X written before the beam reaches the sprite:
// the sprite starts at the new position on the same line.
func TestSpriteXChangeBeforeStart(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.sprite(0, 300, testSpriteY, 2, 0xff) // beam x 308, cycle 51
	h.runFrames(1)
	h.runTo(testLine, 30)
	h.w(0x00, 200)  // beam x 208, cycle 39: not reached yet
	h.w(0x10, 0x00) // clear the X MSB (300 had it set)
	h.runTo(testLine+1, 3)
	h.expectPixels(testLine, 208, 232, 2, "sprite at the new X")
	h.expectPixels(testLine, 308, 332, 6, "nothing at the old X")
}

// TestSpriteXChangeAfterStart: X written after the sprite started: it is
// completed where it started and not displayed again on that line.
func TestSpriteXChangeAfterStart(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.sprite(0, 200, testSpriteY, 2, 0xff) // beam x 208..231, cycles 39..41
	h.runFrames(1)
	h.runTo(testLine, 40) // started in cycle 39
	h.w(0x00, 240)        // beam x 248: ahead of the beam
	h.runTo(testLine+1, 3)
	h.expectPixels(testLine, 208, 232, 2, "sprite completed at the start position")
	h.expectPixels(testLine, 232, 272, 6, "not displayed again")
}

// TestSpriteCollisionAtPixel: the sprite-sprite collision register and IRQ
// flag are set by the overlapping pixels, not at the end of the line: the
// pixels generated in cycle 39 are visible to the CPU from cycle 40 (a read in
// cycle 39 does not see them yet).
func TestSpriteCollisionAtPixel(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.sprite(0, 200, testSpriteY, 2, 0xff) // beam x 208, cycle 39
	h.sprite(1, 204, testSpriteY, 5, 0xff) // overlaps from x 212
	h.runFrames(1)
	h.runTo(testLine, 3)
	_ = h.r(0x1e)   // read clears
	h.w(0x19, 0x0f) // acknowledge IRQ flags
	h.runTo(testLine, 39)
	if got := h.vic.collisions.spr2SprClx; got != 0 {
		t.Fatalf("collision register $%02X before the overlap", got)
	}
	h.runTo(testLine, 40) // cycle 39 generated x 208..215
	if got := h.vic.collisions.spr2SprClx; got != 0 {
		t.Errorf("collision register $%02X in the cycle of the overlapping pixels, want $00", got)
	}
	h.runTo(testLine, 41) // committed at the start of cycle 40
	if got := h.vic.collisions.spr2SprClx; got != 0x03 {
		t.Errorf("collision register $%02X right after the overlapping pixels, want $03", got)
	}
	if h.vic.interrupts.irqLatch&irqSpriteToSpriteBit == 0 {
		t.Errorf("sprite-sprite IRQ flag not set in the cycle of the collision")
	}
}

// TestSpriteCollisionNoSpuriousIRQ: a sprite that collides with nothing must
// not set the collision IRQ flags (they are set only when a collision register
// goes from 0 to non-zero).
func TestSpriteCollisionNoSpuriousIRQ(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.sprite(0, 200, testSpriteY, 2, 0xff)
	h.runFrames(1)
	_, _ = h.r(0x1e), h.r(0x1f)
	h.w(0x19, 0x0f)
	h.runFrames(1)
	if got := h.r(0x19) & (irqSpriteToSpriteBit | irqSpriteToGraphicBit); got != 0 {
		t.Errorf("collision IRQ flags $%02X without any collision", got)
	}
	if a, b := h.r(0x1e), h.r(0x1f); a != 0 || b != 0 {
		t.Errorf("collision registers $%02X $%02X without any collision", a, b)
	}
}

// TestSpriteStaticUnchanged: control — a sprite with no register change is
// drawn whole, in its color (passes before and after the change).
func TestSpriteStaticUnchanged(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.sprite(0, 100, testSpriteY, 2, 0xff)
	h.runFrames(2)
	h.expectPixels(testLine, 108, 132, 2, "static sprite")
	h.expectPixels(testLine, 100, 108, 6, "background before")
	h.expectPixels(testLine, 132, 140, 6, "background after")
}

// TestBackgroundColorWriteInCycle: $D021 written in cycle 27 (column x
// 112..119): the new color from x 113, as in the VICE spritesplit reference.
func TestBackgroundColorWriteInCycle(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.runFrames(1)
	h.runTo(testLine, 28)
	h.w(0x21, 1)
	h.runTo(testLine+1, 3)
	h.expectPixels(testLine, 100, 113, 6, "before the write")
	h.expectPixels(testLine, 113, 140, 1, "after the write")
}

// TestBorderColorWriteInCycle: $D020 written in cycle 13 (left border
// column x 0..7): the new color from x 1.
func TestBorderColorWriteInCycle(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.runFrames(1)
	h.runTo(testLine, 14)
	h.w(0x20, 1)
	h.runTo(testLine+1, 3)
	h.expectPixels(testLine, 0, 1, 14, "before the write")
	h.expectPixels(testLine, 1, 32, 1, "after the write")
}

func TestSpriteCollisionBehindForeground(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.solidForeground(1)

	h.sprite(0, 200, testSpriteY, 2, 0xff)
	h.sprite(1, 204, testSpriteY, 5, 0xff)

	h.w(0x1b, 0x01) // Sprite 0 behind foreground.

	h.runFrames(1)
	h.runTo(testLine+1, 41)

	if got := h.r(0x1e); got != 0x03 {
		t.Fatalf("collision $%02X, want $03", got)
	}
}

// TestSpriteReloadFirstPixelX367 verifies the "9 sprites" reload boundary for
// Sprite 0 (Krestage 3 / VICE spritex/testsuite cases 14-16): after finishing
// its 24 pixels earlier on the line, Sprite 0's DMA in cycles 58-59 refills its
// shift register in time for X=367 (beam x=375), but not X=366 (beam x=374).
func TestSpriteReloadFirstPixelX367(t *testing.T) {
	for _, tc := range []struct {
		newX uint16
		want uint8
	}{
		{366, 0x00},
		{367, 0x81},
	} {
		h := newVICHarness(t)
		h.setupScreen(3)
		h.emptyForeground()
		h.sprite(0, 100, testSpriteY, 2, 0xff)
		h.sprite(7, tc.newX, testSpriteY, 5, 0x80)
		h.runFrames(1)
		h.runTo(testLine, 45) // after Sprite 0 finished at beam x 108..131, before cycle 58 DMA
		_ = h.r(0x1e)         // clear earlier collisions
		h.w(0x00, uint8(tc.newX))
		h.w(0x10, 0x81) // MSB set for Sprite 0 and Sprite 7
		h.runTo(testLine+1, 3)
		if got := h.r(0x1e); got != tc.want {
			t.Errorf("X=%d: collision $%02X, want $%02X", tc.newX, got, tc.want)
		}
	}
}
