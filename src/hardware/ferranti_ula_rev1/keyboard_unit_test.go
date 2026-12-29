package ferranti_ula_rev1

import "testing"

// TestKeyboardUnit_InitialState verifies that a new keyboard unit has all rows released (0x1F).
func TestKeyboardUnit_InitialState(t *testing.T) {
	k := newTestKeyboardUnit()
	rows := k.GetKeyRows()
	for i := 0; i < 8; i++ {
		if rows[i] != 0x1F {
			t.Errorf("row %d initial state: got 0x%02X, want 0x1F (all released)", i, rows[i])
		}
	}
}

// TestKeyboardUnit_SetKeyRow verifies that setting a row updates the matrix and LUT.
func TestKeyboardUnit_SetKeyRow(t *testing.T) {
	k := newTestKeyboardUnit()

	// Set row 2 to a specific pattern (active low).
	k.SetKeyRow(2, 0x15) // bits 0,2,4 low

	// Verify matrix.
	rows := k.GetKeyRows()
	if rows[2] != 0x15 {
		t.Errorf("row 2 after SetKeyRow: got 0x%02X, want 0x15", rows[2])
	}

	// Verify LUT: when row 2 is selected (hi bit 2 = 0), the LUT should show 0x15.
	// hi byte with bit 2 = 0: e.g., 0xFB (11111011).
	lutVal := k.GetScanKey(0xFB)
	if lutVal != 0x15 {
		t.Errorf("LUT[0xFB] after setting row 2: got 0x%02X, want 0x15", lutVal)
	}

	// Other rows should not be affected: row 2 not selected => all released.
	lutVal2 := k.GetScanKey(0x00) // all rows selected
	// All rows selected: AND of all rows = 0x1F & 0x1F & ... & 0x15 & ... = 0x15
	// Actually: all rows except row 2 are 0x1F, so AND = 0x1F & 0x1F & 0x15 & ... = 0x15
	if lutVal2 != 0x15 {
		t.Errorf("LUT[0x00] after setting row 2: got 0x%02X, want 0x15 (AND of all rows)", lutVal2)
	}
}

// TestKeyboardUnit_SetKey verifies the SetKey method (all bits low or all high).
func TestKeyboardUnit_SetKey(t *testing.T) {
	k := newTestKeyboardUnit()

	// Press row 3 (all bits low).
	k.SetKey(3, true)
	rows := k.GetKeyRows()
	if rows[3] != 0x00 {
		t.Errorf("row 3 after SetKey(true): got 0x%02X, want 0x00 (all pressed)", rows[3])
	}

	// Release row 3.
	k.SetKey(3, false)
	rows = k.GetKeyRows()
	if rows[3] != 0x1F {
		t.Errorf("row 3 after SetKey(false): got 0x%02X, want 0x1F (all released)", rows[3])
	}
}

// TestKeyboardUnit_SetMatrixKey verifies single key press/release in the matrix.
func TestKeyboardUnit_SetMatrixKey(t *testing.T) {
	k := newTestKeyboardUnit()

	// Press row 2, col 3 (bit 3 low).
	k.SetMatrixKey(2, 3, true)
	rows := k.GetKeyRows()
	if rows[2] != 0x17 { // 0x1F &^ 0x08 = 0x17
		t.Errorf("row 2 after SetMatrixKey(2,3,true): got 0x%02X, want 0x17", rows[2])
	}

	// Release row 2, col 3.
	k.SetMatrixKey(2, 3, false)
	rows = k.GetKeyRows()
	if rows[2] != 0x1F {
		t.Errorf("row 2 after SetMatrixKey(2,3,false): got 0x%02X, want 0x1F", rows[2])
	}

	// Press multiple keys in the same row.
	k.SetMatrixKey(5, 0, true)
	k.SetMatrixKey(5, 2, true)
	rows = k.GetKeyRows()
	if rows[5] != 0x1A { // 0x1F &^ 0x01 &^ 0x04 = 0x1A
		t.Errorf("row 5 after pressing cols 0 and 2: got 0x%02X, want 0x1A", rows[5])
	}
}

// TestKeyboardUnit_InvalidIndex verifies that invalid indices are ignored.
func TestKeyboardUnit_InvalidIndex(t *testing.T) {
	k := newTestKeyboardUnit()

	// Try to set row 8 (invalid).
	k.SetKeyRow(8, 0x00)
	rows := k.GetKeyRows()
	if rows[7] != 0x1F {
		t.Errorf("row 7 should remain 0x1F after invalid SetKeyRow(8): got 0x%02X", rows[7])
	}

	// Try to set key 9 (invalid).
	k.SetKey(9, true)
	rows = k.GetKeyRows()
	if rows[0] != 0x1F {
		t.Errorf("row 0 should remain 0x1F after invalid SetKey(9): got 0x%02X", rows[0])
	}

	// Try to set matrix key (row 9, col 0) - invalid row.
	k.SetMatrixKey(9, 0, true)
	rows = k.GetKeyRows()
	if rows[0] != 0x1F {
		t.Errorf("row 0 should remain 0x1F after invalid SetMatrixKey(9,0): got 0x%02X", rows[0])
	}

	// Try to set matrix key (row 0, col 5) - invalid col.
	k.SetMatrixKey(0, 5, true)
	rows = k.GetKeyRows()
	if rows[0] != 0x1F {
		t.Errorf("row 0 should remain 0x1F after invalid SetMatrixKey(0,5): got 0x%02X", rows[0])
	}
}

// TestKeyboardUnit_Reset verifies that Reset releases all keys.
func TestKeyboardUnit_Reset(t *testing.T) {
	k := newTestKeyboardUnit()

	// Press some keys.
	k.SetMatrixKey(1, 2, true)
	k.SetMatrixKey(3, 4, true)
	k.SetKey(5, true)

	// Reset.
	k.Reset()

	// All rows should be 0x1F.
	rows := k.GetKeyRows()
	for i := 0; i < 8; i++ {
		if rows[i] != 0x1F {
			t.Errorf("row %d after Reset: got 0x%02X, want 0x1F", i, rows[i])
		}
	}

	// LUT should be rebuilt: all rows selected => 0x1F.
	lutVal := k.GetScanKey(0x00)
	if lutVal != 0x1F {
		t.Errorf("LUT[0x00] after Reset: got 0x%02X, want 0x1F", lutVal)
	}
}

// TestKeyboardUnit_RebuildLUT verifies LUT rebuild with various row combinations.
func TestKeyboardUnit_RebuildLUT(t *testing.T) {
	k := newTestKeyboardUnit()

	// Set row 0 to 0x0F (bits 0-3 low).
	k.SetKeyRow(0, 0x0F)

	// Set row 1 to 0xF0 (bits 4-7 high... but only 5 bits, so 0x10).
	k.SetKeyRow(1, 0x10)

	// LUT[0x00]: all rows selected => AND(0x0F, 0x10, 0x1F, 0x1F, ...) = 0x00
	lutVal := k.GetScanKey(0x00)
	if lutVal != 0x00 {
		t.Errorf("LUT[0x00] with rows 0x0F,0x10: got 0x%02X, want 0x00", lutVal)
	}

	// LUT[0xFE]: row 0 selected (bit 0 = 0), others not => 0x0F
	lutVal = k.GetScanKey(0xFE)
	if lutVal != 0x0F {
		t.Errorf("LUT[0xFE] with row 0=0x0F: got 0x%02X, want 0x0F", lutVal)
	}

	// LUT[0xFD]: row 1 selected (bit 1 = 0) => 0x10
	lutVal = k.GetScanKey(0xFD)
	if lutVal != 0x10 {
		t.Errorf("LUT[0xFD] with row 1=0x10: got 0x%02X, want 0x10", lutVal)
	}

	// LUT[0xFC]: rows 0 and 1 selected => AND(0x0F, 0x10) = 0x00
	lutVal = k.GetScanKey(0xFC)
	if lutVal != 0x00 {
		t.Errorf("LUT[0xFC] with rows 0x0F,0x10: got 0x%02X, want 0x00", lutVal)
	}
}

// TestKeyboardUnit_LUTAllReleased verifies that with all rows released, LUT is all 0x1F.
func TestKeyboardUnit_LUTAllReleased(t *testing.T) {
	k := newTestKeyboardUnit()

	// With all rows 0x1F, any selection should give 0x1F.
	for hi := 0; hi < 256; hi++ {
		lutVal := k.GetScanKey(uint8(hi))
		if lutVal != 0x1F {
			t.Errorf("LUT[%d] with all rows released: got 0x%02X, want 0x1F", hi, lutVal)
			break
		}
	}
}
