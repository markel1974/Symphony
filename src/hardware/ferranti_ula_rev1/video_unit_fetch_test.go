package ferranti_ula_rev1

// This file contains the deterministic T-state video tests: fetch-window
// schedule and the pixel emission pipeline (shift register, border offset,
// line commit) described in design.md §5.3.

import "testing"

// fetchAt positions the timing at block b, phase of the 8-T-state
// micro-cycle (hcT = 8*b + phase) and runs that T-state's video slot, as
// Emulate does.
func fetchAt(v *VideoUnit, phase, b uint16) {
	v.timing.hcT = b<<3 | phase
	v.FetchPhase()
}

// testDisplayCapture is a minimal IDisplayBuffer that records SetArray calls.
type testDisplayCapture struct {
	data []uint8
}

func (c *testDisplayCapture) SetArray(idx int, data []uint8, width int) {
	if idx+width > len(c.data) {
		grown := make([]uint8, idx+width)
		copy(grown, c.data)
		c.data = grown
	}
	copy(c.data[idx:idx+width], data[:width])
}

// TestVideoUnit_FetchWindow exercises the fetch schedule of §5.3:
// - fetches only for b < 16 (hcT 0..127)
// - phase 3: fetch Bitmap(2b); phase 4: fetch Attr(2b)
// - phase 5: fetch Bitmap(2b+1); phase 6: fetch Attr(2b+1)
// - phases 0,1,2,7 and hcT >= 128: no fetch
func TestVideoUnit_FetchWindow(t *testing.T) {
	u := newTestULA()
	v := u.video

	ram := testRAM(u)
	for i := range ram.data {
		ram.data[i] = 0xFF
	}

	// Distinctive values so we can identify each fetch:
	// Bitmap(k) = 0xA0 | k (k = 0..63), Attr(k) = 0x10 | k.
	for k := 0; k < 64; k++ {
		ram.data[u.memory.bitmapAddress(0, uint16(k))] = 0xA0 | byte(k)
		ram.data[u.memory.attributeAddress(0, uint16(k))] = 0x10 | byte(k)
	}
	ram.reads = nil
	ram.record = true // il fakeRam registra solo se record è attivo

	// Walk the full line window hcT 0..223 with phases 0..7.
	var fetchesAt []int
	for hcT := 0; hcT < 224; hcT++ {
		b := hcT >> 3
		phase := hcT & 7
		before := len(ram.reads)
		fetchAt(v, uint16(phase), uint16(b))
		if len(ram.reads) > before {
			fetchesAt = append(fetchesAt, hcT)
		}
	}

	// Expected fetch positions: hcT 8b+3 .. 8b+6 for b = 0..15.
	if len(fetchesAt) != 64 {
		t.Fatalf("expected 64 fetches per line, got %d", len(fetchesAt))
	}
	for i, hcT := range fetchesAt {
		wantB := i / 4
		wantPhase := 3 + (i % 4)
		wantHC := wantB*8 + wantPhase
		if hcT != wantHC {
			t.Fatalf("fetch %d at hcT=%d, want %d", i, hcT, wantHC)
		}
	}

	// Latch contents after the last fetch (b=15, phase 6):
	// bitmapLatch = Bitmap(31) = 0xA0|31, attrLatch = Attr(31) = 0x10|31.
	if v.bitmapLatch != 0xA0|31 {
		t.Errorf("bitmapLatch after line: got 0x%02X, want 0x%02X", v.bitmapLatch, 0xA0|31)
	}
	if v.attrLatch != 0x10|31 {
		t.Errorf("attrLatch after line: got 0x%02X, want 0x%02X", v.attrLatch, 0x10|31)
	}

	// 32 bitmap + 32 attribute fetches per line.
	if bm, at := fetchCounts(u); bm != 32 || at != 32 {
		t.Errorf("fetches per line: bitmap=%d attr=%d, want 32/32", bm, at)
	}

	// No fetch at hcT >= 128 (tail and blanking): the loop above covers
	// hcT 0..223, so verify nothing was fetched after hcT 127.
	for _, hcT := range fetchesAt {
		if hcT >= 128 {
			t.Errorf("unexpected fetch at hcT=%d (must be >= 128 guard)", hcT)
		}
	}
}

// TestVideoUnit_FetchLatchValues verifies the fetched bytes land in the
// correct latch per phase.
func TestVideoUnit_FetchLatchValues(t *testing.T) {
	u := newTestULA()
	v := u.video

	ram := testRAM(u)
	for i := range ram.data {
		ram.data[i] = 0x00
	}

	// Block b=1: Bitmap(2)=0xC2, Attr(2)=0x12, Bitmap(3)=0xC3, Attr(3)=0x13.
	ram.data[u.memory.bitmapAddress(0, 2)] = 0xC2
	ram.data[u.memory.attributeAddress(0, 2)] = 0x12
	ram.data[u.memory.bitmapAddress(0, 3)] = 0xC3
	ram.data[u.memory.attributeAddress(0, 3)] = 0x13

	fetchAt(v, 3, 1) // fetch Bitmap(2)
	if v.bitmapLatch != 0xC2 {
		t.Errorf("phase 3: bitmapLatch got 0x%02X, want 0xC2", v.bitmapLatch)
	}
	fetchAt(v, 4, 1) // fetch Attr(2)
	if v.attrLatch != 0x12 {
		t.Errorf("phase 4: attrLatch got 0x%02X, want 0x12", v.attrLatch)
	}
	fetchAt(v, 5, 1) // fetch Bitmap(3)
	if v.bitmapLatch != 0xC3 {
		t.Errorf("phase 5: bitmapLatch got 0x%02X, want 0xC3", v.bitmapLatch)
	}
	fetchAt(v, 6, 1) // fetch Attr(3)
	if v.attrLatch != 0x13 {
		t.Errorf("phase 6: attrLatch got 0x%02X, want 0x13", v.attrLatch)
	}

	// Phases 0,1,2,7 must not fetch: latch unchanged.
	beforeBM, beforeAttr := v.bitmapLatch, v.attrLatch
	fetchAt(v, 0, 2)
	fetchAt(v, 1, 2)
	fetchAt(v, 2, 2)
	fetchAt(v, 7, 2)
	if v.bitmapLatch != beforeBM || v.attrLatch != beforeAttr {
		t.Errorf("phases 0/1/2/7 must not fetch: bitmapLatch 0x%02X attrLatch 0x%02X",
			v.bitmapLatch, v.attrLatch)
	}

	// b = 16 (tail) must not fetch either.
	fetchAt(v, 3, 16)
	if v.bitmapLatch != beforeBM {
		t.Errorf("tail block must not fetch: bitmapLatch 0x%02X", v.bitmapLatch)
	}
}

// TestVideoUnit_FloatingBusSchedule verifies the floating bus values
// presented on odd IN ports across the fetch window.
func TestVideoUnit_FloatingBusSchedule(t *testing.T) {
	u := newTestULA()
	v := u.video

	// Set distinctive latch values.
	v.bitmapLatch = 0xA5
	v.attrLatch = 0x5A

	// hcT >= 128: bus is 0xFF (no ULA memory activity).
	for _, hcT := range []uint16{128, 131, 155, 200} {
		u.timing.hcT = hcT
		if got := v.GetFloatingBus(); got != 0xFF {
			t.Errorf("hcT=%d: floating bus got 0x%02X, want 0xFF", hcT, got)
		}
	}

	// Phases 3,5: bitmap latch; phases 4,6: attr latch; else 0xFF.
	cases := []struct {
		hcT  uint16
		want uint8
	}{
		{0, 0xFF}, // phase 0
		{1, 0xFF}, // phase 1
		{2, 0xFF}, // phase 2
		{3, 0xA5}, // phase 3 -> bitmap
		{4, 0x5A}, // phase 4 -> attr
		{5, 0xA5}, // phase 5 -> bitmap
		{6, 0x5A}, // phase 6 -> attr
		{7, 0xFF}, // phase 7
		{8, 0xFF}, // phase 0 of next block
	}
	for _, c := range cases {
		u.timing.hcT = c.hcT
		if got := v.GetFloatingBus(); got != c.want {
			t.Errorf("hcT=%d: floating bus got 0x%02X, want 0x%02X", c.hcT, got, c.want)
		}
	}
}

// TestVideoUnit_EmitPixelPipeline walks one full visible line through the
// sequencer (FetchPhase) and verifies the emitted pixels land in the
// framebuffer at the correct column (48-px left border, scale 4).
func TestVideoUnit_EmitPixelPipeline(t *testing.T) {
	u := newTestULA()
	v := u.video

	ram := testRAM(u)
	for i := range ram.data {
		ram.data[i] = 0x00
	}

	// Use a capture display double so CommitLine writes somewhere we can read.
	captureBuf := &testDisplayCapture{}
	u.video.display = captureBuf

	// Column 1: bitmap 0b10101010, attr 0b00111010 (paper red+bright, ink blue).
	// Column 1 is in block 0 (col0=0, col1=1), fetched in phases 3-6.
	// Emission starts at block 1, phase 0, which loads the latch from block 0.
	ram.data[u.memory.bitmapAddress(0, 1)] = 0b10101010
	ram.data[u.memory.attributeAddress(0, 1)] = 0b00111010

	// The border is emitted by Emulate (EmitBorder); here only the fetch
	// sequencer runs, so the border region keeps the reset value (black).
	// Walk hcT 0..223 (b 0..15 + tail at b 16), phases 0..7.
	for hcT := 0; hcT < 224; hcT++ {
		fetchAt(v, uint16(hcT&7), uint16(hcT>>3))
	}
	v.CommitLine()

	// Capture the framebuffer contents via the test double.
	// Each logical pixel occupies scale*4 = 16 bytes (scale=4 physical px, 4 bytes each).
	// CommitLine writes vc=0 to row 48, so offset = 48 * lineBytes.
	buf := captureBuf.data[48*lineBytes : 49*lineBytes]

	// Column 1 pixel 0 = MSB of 0b10101010 = 1 = ink (red, ink=2).
	// Left border is 48 px, so this is buffer px 48 + 8 = 56.
	off := (leftBorderPx + 1*8 + 0) * scale * 4
	if buf[off] != 0xD8 || buf[off+1] != 0 || buf[off+2] != 0 {
		t.Errorf("col1 pixel 0: got R=%d G=%d B=%d, want red (0xD8,0,0)",
			buf[off], buf[off+1], buf[off+2])
	}
	// Pixel 1 = next bit = 0 = paper (white, paper=7).
	off = (leftBorderPx + 1*8 + 1) * scale * 4
	if buf[off] != 0xD8 || buf[off+1] != 0xD8 || buf[off+2] != 0xD8 {
		t.Errorf("col1 pixel 1: got R=%d G=%d B=%d, want white (0xD8,0xD8,0xD8)",
			buf[off], buf[off+1], buf[off+2])
	}
	// Pixel 2 = 1 = ink red again.
	off = (leftBorderPx + 1*8 + 2) * scale * 4
	if buf[off] != 0xD8 || buf[off+1] != 0 || buf[off+2] != 0 {
		t.Errorf("col1 pixel 2: got R=%d G=%d B=%d, want red (0xD8,0,0)",
			buf[off], buf[off+1], buf[off+2])
	}
	// Pixel 7 = LSB of 0b10101010 = 0 = paper white.
	off = (leftBorderPx + 1*8 + 7) * scale * 4
	if buf[off] != 0xD8 || buf[off+1] != 0xD8 || buf[off+2] != 0xD8 {
		t.Errorf("col1 pixel 7: got R=%d G=%d B=%d, want white (0xD8,0xD8,0xD8)",
			buf[off], buf[off+1], buf[off+2])
	}

	// Left border (px 0..47) stays border colour (black).
	off = (10) * scale * 4
	if buf[off] != 0 || buf[off+1] != 0 || buf[off+2] != 0 {
		t.Errorf("left border: got R=%d G=%d B=%d, want black border",
			buf[off], buf[off+1], buf[off+2])
	}

	// Right border (px 304..351) stays border colour (black).
	off = (304 + 10) * scale * 4
	if buf[off] != 0 || buf[off+1] != 0 || buf[off+2] != 0 {
		t.Errorf("right border: got R=%d G=%d B=%d, want black border",
			buf[off], buf[off+1], buf[off+2])
	}
}
