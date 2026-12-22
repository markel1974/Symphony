package mos6569

// graphics_xscroll_test.go: the pixels between the end of what was drawn on a
// line and the start of a column delayed by XSCROLL come out of the empty
// shift register and show the background color ($D021).

import "testing"

// TestXScrollFirstColumnBackground: with XSCROLL = 7 the first 7 pixels of the
// 40-column window (x 32..38) are background, the foreground starts at x 39.
func TestXScrollFirstColumnBackground(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.solidForeground(1)
	h.w(0x16, 0x08|7)
	h.runFrames(2)
	h.expectPixels(testLine, 24, 32, 14, "left border")
	h.expectPixels(testLine, 32, 39, 6, "background before the delayed column")
	h.expectPixels(testLine, 39, 48, 1, "foreground")
}

// TestXScrollIncreaseMidLine: XSCROLL from 0 to 5 written in cycle 27
// (column x 112..119, drawn before the write): the next column starts at
// x 120 + 5, the 5 pixels in between are background.
func TestXScrollIncreaseMidLine(t *testing.T) {
	h := newVICHarness(t)
	h.setupScreen(3)
	h.solidForeground(1)
	h.w(0x16, 0x08)
	h.runFrames(1)
	h.runTo(testLine, 28)
	h.w(0x16, 0x08|5)
	h.runTo(testLine+1, 3)
	h.expectPixels(testLine, 104, 120, 1, "foreground before the change")
	h.expectPixels(testLine, 120, 125, 6, "gap: background")
	h.expectPixels(testLine, 125, 140, 1, "foreground after the change")
}
