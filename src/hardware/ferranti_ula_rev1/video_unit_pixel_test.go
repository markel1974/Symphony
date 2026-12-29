package ferranti_ula_rev1

// Regression tests for the pixel emission pipeline (design.md §5.3) and the
// floating bus outside the paper area. They use non-uniform bit patterns on
// every column so that a mis-shifted bit, a skipped pixel pair or a missing
// column shows up immediately.

import "testing"

// pixelRGB returns the RGB of logical pixel x on framebuffer row `row`.
func pixelRGB(c *testDisplayCapture, row, x int) (uint8, uint8, uint8) {
	off := row*lineBytes + x*scale*4
	return c.data[off], c.data[off+1], c.data[off+2]
}

// rgbOf unpacks a palette index into RGB.
func rgbOf(idx uint8) (uint8, uint8, uint8) {
	p := paletteColor(idx)
	return uint8(p), uint8(p >> 8), uint8(p >> 16)
}

// renderFirstLine runs vc=0 through the full T-state machine and returns
// the captured framebuffer.
func renderFirstLine(u *ULA) *testDisplayCapture {
	capture := &testDisplayCapture{}
	u.videoUnit.display = capture
	for i := 0; i < hcMax; i++ {
		u.Emulate()
	}
	return capture
}

// TestPixelEmission_AllColumnsAllPixels renders line 0 with a distinct
// bitmap and attribute per column and checks all 256 active pixels plus
// both borders.
func TestPixelEmission_AllColumnsAllPixels(t *testing.T) {
	u := newTestULA()
	ram := testRAM(u)

	bitmapOf := func(col int) uint8 {
		// 0x81, 0xAA, 0x55, 0x0F, 0xF0, 0x3C, 0xC3, 0x01 ... cycling, xor col
		pats := [8]uint8{0x81, 0xAA, 0x55, 0x0F, 0xF0, 0x3C, 0xC3, 0x01}
		return pats[col&7] ^ uint8(col>>3)
	}
	attrOf := func(col int) uint8 {
		ink := uint8(col % 7)         // 0..6
		paper := uint8((col + 3) % 8) // differs from ink
		if paper == ink {
			paper = 7
		}
		return paper<<3 | ink | uint8(col&1)<<6 // bright on odd columns
	}
	for col := 0; col < 32; col++ {
		ram.data[u.memory.bitmapAddress(0, uint16(col))] = bitmapOf(col)
		ram.data[u.memory.attributeAddress(0, uint16(col))] = attrOf(col)
	}
	u.videoUnit.SetBorderColor(2) // red border

	capture := renderFirstLine(u)
	row := 48 // vc=0 -> framebuffer row 48

	for col := 0; col < 32; col++ {
		bm, attr := bitmapOf(col), attrOf(col)
		bright := (attr >> 6) & 1
		for px := 0; px < 8; px++ {
			idx := (attr >> 3) & 7 // paper
			if bm&(0x80>>uint(px)) != 0 {
				idx = attr & 7 // ink
			}
			wr, wg, wb := rgbOf(idx | bright<<3)
			r, g, b := pixelRGB(capture, row, leftBorderPx+col*8+px)
			if r != wr || g != wg || b != wb {
				t.Errorf("col %d px %d (bitmap %08b): got (%02X,%02X,%02X), want (%02X,%02X,%02X)",
					col, px, bm, r, g, b, wr, wg, wb)
			}
		}
	}
	// Borders emitted during this line: px 40..47 (hcT 0..3) and 304..351
	// (hcT 132..155). Px 0..39 belong to the previous line's hcT 204..223
	// (see TestBorder_MidLineChange).
	for _, x := range []int{40, 47, 304, 351} {
		r, g, b := pixelRGB(capture, row, x)
		if r != 0xD8 || g != 0 || b != 0 {
			t.Errorf("border px %d: got (%02X,%02X,%02X), want red", x, r, g, b)
		}
	}
}

// TestPixelEmission_Flash verifies the flash swap per pixel once the flash
// phase is active.
func TestPixelEmission_Flash(t *testing.T) {
	u := newTestULA()
	ram := testRAM(u)
	for col := 0; col < 32; col++ {
		ram.data[u.memory.bitmapAddress(0, uint16(col))] = 0xA5
		ram.data[u.memory.attributeAddress(0, uint16(col))] = 0x80 | 1<<3 | 6 // flash, paper blue, ink yellow
	}
	u.videoUnit.SetFlashActive(true)
	capture := renderFirstLine(u)

	for col := 0; col < 32; col++ {
		for px := 0; px < 8; px++ {
			idx := uint8(6) // swapped: bit 0 -> ink colour
			if 0xA5&(0x80>>uint(px)) != 0 {
				idx = 1 // bit 1 -> paper colour
			}
			wr, wg, wb := rgbOf(idx)
			r, g, b := pixelRGB(capture, 48, leftBorderPx+col*8+px)
			if r != wr || g != wg || b != wb {
				t.Fatalf("flash col %d px %d: got (%02X,%02X,%02X), want (%02X,%02X,%02X)",
					col, px, r, g, b, wr, wg, wb)
			}
		}
	}
}

// TestFloatingBus_BorderLines verifies the floating bus reads 0xFF on
// border/VBlank lines even though the latches still hold the last fetched
// bytes, and returns the fetched byte on paper lines.
func TestFloatingBus_BorderLines(t *testing.T) {
	u := newTestULA()
	ram := testRAM(u)
	for i := 0x4000; i < 0x5B00; i++ {
		ram.data[i] = 0x00
	}
	ram.data[u.memory.bitmapAddress(0, 0)] = 0x3C

	// vc=0 hcT=3 is the bitmap fetch of column 0: after Emulate() of that
	// T-state the bus must show it while hcT is still in phase 3.
	for u.timing.hcT != 3 {
		u.Emulate()
	}
	u.videoUnit.FetchPhase(3, 0)
	if got := u.ReadPort(0x00FF); got != 0x3C {
		t.Errorf("paper line vc=0 hcT=3: got 0x%02X, want 0x3C", got)
	}

	// Run to a border line with the latches loaded with non-0xFF bytes.
	for u.timing.vc != 200 || u.timing.hcT != 3 {
		u.Emulate()
	}
	u.videoUnit.bitmapLatch = 0x12
	u.videoUnit.attrLatch = 0x34
	for hcT := uint16(3); hcT <= 6; hcT++ {
		u.timing.hcT = hcT
		if got := u.ReadPort(0x00FF); got != 0xFF {
			t.Errorf("border line vc=200 hcT=%d: got 0x%02X, want 0xFF", hcT, got)
		}
	}
}

// runTo advances the ULA until (vc, hcT) is the next T-state to execute.
func runTo(u *ULA, vc, hcT uint16) {
	for u.timing.vc != vc || u.timing.hcT != hcT {
		u.Emulate()
	}
}

// TestBorder_MidLineChange verifies the border is emitted per T-state: an
// OUT $FE in the middle of a border line changes colour from the very next
// T-state (2 px per T-state, x = 48 + (hcT-4)*2 in the hcT 4..131 region).
// It also verifies the left border px 0..39 come from the previous line's
// hcT 204..223 and that the line is committed at the end of hcT 155.
func TestBorder_MidLineChange(t *testing.T) {
	u := newTestULA()
	capture := &testDisplayCapture{}
	u.videoUnit.display = capture

	runTo(u, 199, 204)
	u.WritePort(0x00FE, 0x02) // red, before the left border of vc=200
	runTo(u, 200, 100)
	u.WritePort(0x00FE, 0x01) // blue from hcT=100 => x = 48 + 96*2 = 240

	runTo(u, 200, commitHC)
	row := 200 + 48
	if len(capture.data) > row*lineBytes {
		t.Fatalf("row %d committed before hcT %d", row, commitHC)
	}
	u.Emulate() // execute hcT 155: right border complete, commit
	if len(capture.data) < (row+1)*lineBytes {
		t.Fatalf("row %d not committed at the end of hcT %d", row, commitHC)
	}

	for x := 0; x < scanlinePx; x++ {
		r, g, b := pixelRGB(capture, row, x)
		wantR, wantB := uint8(0xD8), uint8(0) // red
		if x >= 240 {
			wantR, wantB = 0, 0xD8 // blue
		}
		if r != wantR || g != 0 || b != wantB {
			t.Fatalf("x=%d: got (%02X,%02X,%02X), want (%02X,00,%02X)", x, r, g, b, wantR, wantB)
		}
	}
}

// TestBorder_PaperLineBorders verifies that on a paper line the border
// covers exactly px 0..47 and 304..351 and never overwrites the 256 active
// pixels, even with a mid-line border change.
func TestBorder_PaperLineBorders(t *testing.T) {
	u := newTestULA()
	ram := testRAM(u)
	for col := uint16(0); col < 32; col++ {
		ram.data[u.memory.bitmapAddress(10, col)] = 0x00
		ram.data[u.memory.attributeAddress(10, col)] = 7 << 3 // white paper
	}
	capture := &testDisplayCapture{}
	u.videoUnit.display = capture

	runTo(u, 9, 204)
	u.WritePort(0x00FE, 0x04) // green
	runTo(u, 10, 60)
	u.WritePort(0x00FE, 0x01) // blue during the active area: affects only the right border
	runTo(u, 10, commitHC+1)

	row := 10 + 48
	for x := 0; x < scanlinePx; x++ {
		r, g, b := pixelRGB(capture, row, x)
		var wr, wg, wb uint8
		switch {
		case x < leftBorderPx:
			wg = 0xD8 // green
		case x < leftBorderPx+videoWidth:
			wr, wg, wb = 0xD8, 0xD8, 0xD8 // white paper
		default:
			wb = 0xD8 // blue
		}
		if r != wr || g != wg || b != wb {
			t.Fatalf("x=%d: got (%02X,%02X,%02X), want (%02X,%02X,%02X)", x, r, g, b, wr, wg, wb)
		}
	}
}

// TestWarmResetKeepsVideoState verifies design.md §4.4: WarmReset leaves the
// counters, the border colour and the video latches untouched and only
// clears the CPU stall.
func TestWarmResetKeepsVideoState(t *testing.T) {
	u := newTestULA()
	runTo(u, 50, 10)
	u.WritePort(0x00FE, 0x05)
	u.videoUnit.bitmapLatch, u.videoUnit.attrLatch = 0x12, 0x34
	u.timing.requestStall(4)

	u.WarmReset()

	if u.timing.vc != 50 || u.timing.hcT != 10 {
		t.Errorf("counters changed: vc=%d hcT=%d", u.timing.vc, u.timing.hcT)
	}
	if u.videoUnit.borderColor != 5 {
		t.Errorf("border colour changed: %d", u.videoUnit.borderColor)
	}
	if u.videoUnit.bitmapLatch != 0x12 || u.videoUnit.attrLatch != 0x34 {
		t.Errorf("video latches changed: %02X/%02X", u.videoUnit.bitmapLatch, u.videoUnit.attrLatch)
	}
	if u.IsCPUClockStopped() {
		t.Error("CPU stall not cleared")
	}
}

// TestWriteTriggersSurviveROMCS verifies that changing ROMCS (which
// rebuilds the routing tables) does not silence registered write triggers.
func TestWriteTriggersSurviveROMCS(t *testing.T) {
	u := newTestULA()
	hits := 0
	u.SetWriteTrigger(0x8000, func(uint8) { hits++ })

	u.Write(0x8000, 1)
	u.SetROMCS(false)
	u.Write(0x8000, 2)
	u.SetROMCS(true)
	u.Write(0x8000, 3)
	if hits != 3 {
		t.Fatalf("trigger hits = %d, want 3", hits)
	}

	// WriteDirect (direct access) writes memory but never fires triggers.
	u.WriteDirect(0x8000, 4)
	if hits != 3 {
		t.Fatalf("WriteDirect fired a write trigger (hits = %d, want 3)", hits)
	}
	if got := u.ReadDirect(0x8000); got != 4 {
		t.Fatalf("WriteDirect did not write memory: got %d, want 4", got)
	}

	u.RemoveRamTrigger(0x8000)
	if u.memory.memWriteHasTriggers {
		t.Fatalf("memWriteHasTriggers still set after removing the last trigger")
	}
}
