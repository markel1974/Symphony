package ferranti_ula_rev1

import "testing"

// TestUnitsReflect_Arrays verifies the generated array accessors of the
// units: flattened properties and indexed getters match the live arrays,
// while the read-only arrays refuse every write.
func TestUnitsReflect_Arrays(t *testing.T) {
	c := newTestContentionUnit()
	flat := c.reflect.getMemDelay()
	if len(flat) != vcMax*hcMax {
		t.Fatalf("getMemDelay() len = %d, want %d", len(flat), vcMax*hcMax)
	}
	for _, p := range [][2]int{{0, 0}, {0, 5}, {100, 127}, {191, 1}, {250, 10}} {
		v, err := c.reflect.getMemDelayEntry(p[0], p[1])
		if err != nil || v != c.memDelay[p[0]][p[1]] || flat[p[0]*hcMax+p[1]] != v {
			t.Errorf("memDelay[%d][%d]: entry=%d err=%v flat=%d live=%d", p[0], p[1], v, err, flat[p[0]*hcMax+p[1]], c.memDelay[p[0]][p[1]])
		}
	}
	if _, err := c.reflect.getMemDelayEntry(vcMax, 0); err == nil {
		t.Error("getMemDelayEntry(vcMax, 0): no out-of-bounds error")
	}
	if err := c.reflect.setMemDelayEntry(0, 0, 0); err == nil || c.memDelay[0][0] != 6 {
		t.Error("setMemDelayEntry wrote a read-only table")
	}

	k := newTestKeyboardUnit()
	k.SetMatrixKey(2, 1, true)
	rows := k.GetKeyRows()
	if got := k.reflect.getKeyRows(); len(got) != 8 || got[2] != rows[2] {
		t.Errorf("getKeyRows() = %v, want %v", got, rows)
	}
	if v, err := k.reflect.getKeyScanLUTEntry(0xFB); err != nil || v != k.GetScanKey(0xFB) {
		t.Errorf("getKeyScanLUTEntry($FB) = %d, %v; want %d", v, err, k.GetScanKey(0xFB))
	}
	if err := k.reflect.setKeyRowsEntry(2, 0x1F); err == nil || k.GetKeyRows() != rows {
		t.Error("setKeyRowsEntry wrote the key matrix (keyScanLUT would desync)")
	}
}
