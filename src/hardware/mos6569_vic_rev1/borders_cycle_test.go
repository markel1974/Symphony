package mos6569

import "testing"

// TestBorder38ColumnPixelBounds verifies the exact MOS 6569 38-column (CSEL=0)
// horizontal border comparator positions: X=$01F (beam x=39) and X=$14F (beam x=343),
// leaving non-border pixels at beam x=39..342 (304 pixels = 38 * 8).
func TestBorder38ColumnPixelBounds(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.w(0x16, 0x00) // CSEL=0 (38 columns), XSCROLL=0
	h.runFrames(2)

	h.expectPixels(testLine, 0, 39, 14, "left 38-col border (0..38)")
	h.expectPixels(testLine, 39, 343, 6, "38-col display window (39..342)")
	h.expectPixels(testLine, 343, palLineWidth, 14, "right 38-col border (343..383)")
}

// TestBorderRightOpenCycle55Vs56 verifies per-pixel right-border CSEL=0 timing:
// clearing CSEL in cycle 55 Phi2 hits X=$14F (beam x=343) and closes the border
// one pixel early, whereas clearing CSEL in cycle 56 Phi2 misses both X=$14F and
// X=$158 and opens the right border (and next line's left border).
func TestBorderRightOpenCycle55Vs56(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.runFrames(1)

	// Cycle 55 Phi2 write (runTo(line, 56) stops right after cycle 55 VIC.Emulate):
	// X=$14F (beam x=343) matches and sets main border flip-flop at pixel 343.
	h.runTo(testLine, 56)
	h.w(0x16, 0x00) // CSEL=0 in cycle 55 Phi2
	h.runTo(testLine, 59)
	h.w(0x16, 0x08) // restore CSEL=1
	h.runTo(testLine+1, 57)
	h.expectPixels(testLine, 342, 343, 6, "pixel 342 still display")
	h.expectPixels(testLine, 343, palLineWidth, 14, "pixel 343..383 closed border")

	// Cycle 56 Phi2 write on testLine+1: X=$14F already passed in cycle 55,
	// and CSEL=0 causes cycle 57 pixel 0 (X=$158) to miss, opening the border.
	h.w(0x16, 0x00) // CSEL=0 in cycle 56 Phi2
	h.runTo(testLine+1, 59)
	h.w(0x16, 0x08) // restore CSEL=1 after cycle 57 pixel 0
	h.runTo(testLine+3, 3)
	h.expectPixels(testLine+1, 343, palLineWidth, 6, "opened right border on testLine+1")
	h.expectPixels(testLine+2, 0, 32, 6, "opened left border carried into testLine+2")
}

// TestSpriteWrapLeftBorderX496 verifies that a sprite at X=$1F0 (496) starts at
// beam x=0 (cycle 13) when the side border is open (VICE hvborder1/hvborder2).
func TestSpriteWrapLeftBorderX496(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.emptyForeground()
	h.sprite(0, 0x1f0, testSpriteY, 2, 0xff) // X=496 -> beam x 0..23
	h.runFrames(1)

	// Open the side border on testLine-1 so testLine's left border (x 0..31) is open.
	h.runTo(testLine-1, 57)
	h.w(0x16, 0x00)
	h.runTo(testLine-1, 59)
	h.w(0x16, 0x08)
	h.runTo(testLine+1, 3)

	h.expectPixels(testLine, 0, 24, 2, "wrapped sprite at X=496 (beam x 0..23)")
	h.expectPixels(testLine, 24, 32, 6, "open left border background after sprite")
}
