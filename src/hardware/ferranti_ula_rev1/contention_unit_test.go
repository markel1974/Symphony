package ferranti_ula_rev1

import "testing"

// TestContentionUnit_MemDelayPattern verifies the 6,5,4,3,2,1,0,0 memory
// contention pattern on visible lines at hcT 0..127.
func TestContentionUnit_MemDelayPattern(t *testing.T) {
	u := newTestULA()
	c := u.contention

	// Visible line vc=0: hcT 0..127 contend with pattern 6,5,4,3,2,1,0,0.
	c.updateRow(0)

	want := []uint8{6, 5, 4, 3, 2, 1, 0, 0}
	for hcT := 0; hcT < 128; hcT++ {
		expected := want[hcT&7]
		if got := c.MemDelay(uint16(hcT)); got != expected {
			t.Errorf("vc=0 hcT=%d: MemDelay=%d, want %d", hcT, got, expected)
		}
	}

	// hcT >= 128 never contends on visible lines.
	for hcT := 128; hcT < hcMax; hcT++ {
		if got := c.MemDelay(uint16(hcT)); got != 0 {
			t.Errorf("vc=0 hcT=%d: MemDelay=%d, want 0 (>=128 never contends)", hcT, got)
		}
	}
}

// TestContentionUnit_MemDelayPattern_SpotCheck spot-checks specific hcT values.
func TestContentionUnit_MemDelayPattern_SpotCheck(t *testing.T) {
	u := newTestULA()
	c := u.contention

	c.updateRow(0)

	tests := []struct {
		hcT  uint16
		want uint8
	}{
		{0, 6},
		{1, 5},
		{2, 4},
		{3, 3},
		{4, 2},
		{5, 1},
		{6, 0},
		{7, 0},   // This was the bug: was returning 255 instead of 0
		{8, 6},   // Pattern repeats
		{15, 0},  // Last slot of second iteration
		{127, 0}, // 127 & 7 = 7, should be 0
	}

	for _, tt := range tests {
		if got := c.MemDelay(tt.hcT); got != tt.want {
			t.Errorf("hcT=%d: MemDelay=%d, want %d", tt.hcT, got, tt.want)
		}
	}
}

// TestContentionUnit_MemDelayVerticalBlank verifies no contention during
// vertical blank (vc >= visibleLines).
func TestContentionUnit_MemDelayVerticalBlank(t *testing.T) {
	u := newTestULA()
	c := u.contention

	// vc=192 (first blank line): no memory contention.
	c.updateRow(192)
	for hcT := 0; hcT < hcMax; hcT++ {
		if got := c.MemDelay(uint16(hcT)); got != 0 {
			t.Errorf("vc=192 hcT=%d: MemDelay=%d, want 0 (vertical blank)", hcT, got)
		}
	}

	// vc=311 (last line): no memory contention.
	c.updateRow(311)
	for hcT := 0; hcT < hcMax; hcT++ {
		if got := c.MemDelay(uint16(hcT)); got != 0 {
			t.Errorf("vc=311 hcT=%d: MemDelay=%d, want 0 (vertical blank)", hcT, got)
		}
	}
}

// TestContentionUnit_IODelay verifies I/O contention only for ModeEvenHigh.
func TestContentionUnit_IODelay(t *testing.T) {
	u := newTestULA()
	c := u.contention

	// Visible line: ModeEvenHigh contends.
	if got := c.IODelay(ModeEvenHigh, 0, 0); got != 6 {
		t.Errorf("IODelay(ModeEvenHigh, vc=0, hcT=0): got %d, want 6", got)
	}
	if got := c.IODelay(ModeEvenHigh, 0, 1); got != 5 {
		t.Errorf("IODelay(ModeEvenHigh, vc=0, hcT=1): got %d, want 5", got)
	}

	// Other modes never contend.
	for _, mode := range []ContentionMode{ModeOddHigh, ModeOddLow, ModeEvenLow} {
		if got := c.IODelay(mode, 0, 0); got != 0 {
			t.Errorf("IODelay(%v, vc=0, hcT=0): got %d, want 0", mode, got)
		}
	}
}

// TestContentionUnit_IODelayVerticalBlank verifies no I/O contention during
// vertical blank.
func TestContentionUnit_IODelayVerticalBlank(t *testing.T) {
	u := newTestULA()
	c := u.contention

	// vc >= visibleLines: no I/O contention even for ModeEvenHigh.
	if got := c.IODelay(ModeEvenHigh, 192, 0); got != 0 {
		t.Errorf("IODelay(ModeEvenHigh, vc=192, hcT=0): got %d, want 0", got)
	}
	if got := c.IODelay(ModeEvenHigh, 311, 127); got != 0 {
		t.Errorf("IODelay(ModeEvenHigh, vc=311, hcT=127): got %d, want 0", got)
	}
}

// TestContentionUnit_PortMode verifies port classification.
func TestContentionUnit_PortMode(t *testing.T) {
	tests := []struct {
		port uint16
		want ContentionMode
	}{
		// Contended region ($4000-$7FFF), odd: ModeOddHigh.
		{0x4001, ModeOddHigh},
		{0x4FFF, ModeOddHigh},
		{0x5A5F, ModeOddHigh},
		{0x7FFF, ModeOddHigh},
		// Contended region, even: ModeEvenHigh.
		{0x4000, ModeEvenHigh},
		{0x4FFE, ModeEvenHigh},
		{0x5A5E, ModeEvenHigh},
		{0x7FFE, ModeEvenHigh},
		// Outside contended region (< $4000), odd: ModeOddLow.
		{0x0001, ModeOddLow},
		{0x3FFF, ModeOddLow},
		{0x00FF, ModeOddLow},
		// Outside contended region, even: ModeEvenLow.
		{0x0000, ModeEvenLow},
		{0x3FFE, ModeEvenLow},
		{0x00FE, ModeEvenLow},
	}

	for _, tt := range tests {
		if got := PortMode(tt.port); got != tt.want {
			t.Errorf("PortMode(0x%04X): got %d, want %d", tt.port, got, tt.want)
		}
	}
}

// TestContentionUnit_UpdateRow verifies row pointer update.
func TestContentionUnit_UpdateRow(t *testing.T) {
	u := newTestULA()
	c := u.contention

	// Update to vc=0: currMemRow should point to memDelay[0].
	c.updateRow(0)
	if c.currMemRow != &c.memDelay[0] {
		t.Errorf("updateRow(0): currMemRow doesn't point to memDelay[0]")
	}

	// Update to vc=100.
	c.updateRow(100)
	if c.currMemRow != &c.memDelay[100] {
		t.Errorf("updateRow(100): currMemRow doesn't point to memDelay[100]")
	}
}

// TestContentionUnit_MemDelayFullTable verifies the full memDelay table.
func TestContentionUnit_MemDelayFullTable(t *testing.T) {
	u := newTestULA()
	c := u.contention

	pattern := []uint8{6, 5, 4, 3, 2, 1, 0, 0}
	// Check a few representative scanlines.
	for _, vc := range []uint16{0, 1, 95, 191, 192, 250, 311} {
		c.updateRow(vc)
		for hcT := 0; hcT < hcMax; hcT++ {
			expected := uint8(0)
			if vc < visibleLines && hcT < 128 {
				expected = pattern[hcT&7]
			}
			if got := c.MemDelay(uint16(hcT)); got != expected {
				t.Errorf("vc=%d hcT=%d: MemDelay=%d, want %d", vc, hcT, got, expected)
			}
		}
	}
}
