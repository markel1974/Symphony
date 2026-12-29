package ferranti_ula_rev1

import "testing"

// TestVideoUnit_InitialState verifies initial video state.
func TestVideoUnit_InitialState(t *testing.T) {
	u := newTestULA()
	v := u.video

	// Latch initialize to 0xFF (idle bus state).
	if v.bitmapLatch != 0xFF {
		t.Errorf("bitmapLatch initial: got 0x%02X, want 0xFF", v.bitmapLatch)
	}
	if v.attrLatch != 0xFF {
		t.Errorf("attrLatch initial: got 0x%02X, want 0xFF", v.attrLatch)
	}
	if v.shiftReg != 0xFF {
		t.Errorf("shiftReg initial: got 0x%02X, want 0xFF", v.shiftReg)
	}
	if v.outputAttr != 0xFF {
		t.Errorf("outputAttr initial: got 0x%02X, want 0xFF", v.outputAttr)
	}
}

// TestVideoUnit_Reset verifies reset restores video state.
func TestVideoUnit_Reset(t *testing.T) {
	u := newTestULA()
	v := u.video

	// Set some state.
	v.bitmapLatch = 0xAB
	v.attrLatch = 0xCD
	v.shiftReg = 0x78
	v.outputAttr = 0xEF

	v.Reset()

	if v.bitmapLatch != 0xFF {
		t.Errorf("bitmapLatch after Reset: got 0x%02X, want 0xFF", v.bitmapLatch)
	}
	if v.attrLatch != 0xFF {
		t.Errorf("attrLatch after Reset: got 0x%02X, want 0xFF", v.attrLatch)
	}
	if v.shiftReg != 0xFF {
		t.Errorf("shiftReg after Reset: got 0x%02X, want 0xFF", v.shiftReg)
	}
	if v.outputAttr != 0xFF {
		t.Errorf("outputAttr after Reset: got 0x%02X, want 0xFF", v.outputAttr)
	}
}

// TestVideoUnit_GetFloatingBus verifies floating bus behavior.
func TestVideoUnit_GetFloatingBus(t *testing.T) {
	u := newTestULA()
	v := u.video

	u.timing.vc = 0 // visible line

	// Set latches to known values (non-0xFF, so idle slots are visible).
	v.bitmapLatch = 0x42
	v.attrLatch = 0x99

	// Every hcT of the line: phases 3,5 show the bitmap latch and 4,6 the
	// attribute latch inside the fetch window (hcT < 128); everything else
	// (phases 0,1,2,7, tail, right border, HBlank) is 0xFF.
	for hcT := uint16(0); hcT < hcMax; hcT++ {
		want := uint8(0xFF)
		if hcT < 128 {
			switch hcT & 7 {
			case 3, 5:
				want = 0x42
			case 4, 6:
				want = 0x99
			}
		}
		u.timing.hcT = hcT
		if got := v.GetFloatingBus(); got != want {
			t.Errorf("hcT=%d (phase %d): got 0x%02X, want 0x%02X", hcT, hcT&7, got, want)
		}
	}
}

// TestVideoUnit_FetchCounts verifies phases 3..6 of a block perform two
// bitmap and two attribute fetches, observed on the RAM device.
func TestVideoUnit_FetchCounts(t *testing.T) {
	u := newTestULA()
	v := u.video

	u.memory.Write(0x4000, 0xAB)
	u.memory.Write(0x5800, 0xCD)
	u.timing.vc = 0
	recordFetches(u)

	// Phase 3: bitmap fetch.
	fetchAt(v, 3, 0)
	// Phase 4: attr fetch.
	fetchAt(v, 4, 0)
	// Phase 5: bitmap fetch.
	fetchAt(v, 5, 0)
	// Phase 6: attr fetch.
	fetchAt(v, 6, 0)

	if bm, at := fetchCounts(u); bm != 2 || at != 2 {
		t.Errorf("fetches: bitmap=%d attr=%d, want 2/2", bm, at)
	}
}

// TestVideoUnit_FetchPhase_NoFetch verifies phases 0,1,2,7 do not fetch.
func TestVideoUnit_FetchPhase_NoFetch(t *testing.T) {
	u := newTestULA()
	u.memory.Write(0x4000, 0xAB)
	u.memory.Write(0x5800, 0xCD)
	u.timing.vc = 0

	v := u.video
	recordFetches(u)

	for _, phase := range []uint16{0, 1, 2, 7} {
		fetchAt(v, phase, 0)
		if n := len(testRAM(u).reads); n != 0 {
			t.Errorf("phase %d should not fetch: %d RAM reads", phase, n)
		}
	}
}

// TestVideoUnit_FetchPhase_BitmapFetch verifies bitmap fetch at phase 3.
func TestVideoUnit_FetchPhase_BitmapFetch(t *testing.T) {
	u := newTestULA()
	u.memory.Write(0x4000, 0xAB) // bitmap col 0, vc=0
	u.timing.vc = 0

	v := u.video
	v.bitmapLatch = 0x00
	recordFetches(u)

	fetchAt(v, 3, 0) // b=0 -> bitmap col 0

	if v.bitmapLatch != 0xAB {
		t.Errorf("bitmapLatch after phase 3 fetch: got 0x%02X, want 0xAB", v.bitmapLatch)
	}
	if bm, at := fetchCounts(u); bm != 1 || at != 0 {
		t.Errorf("fetches: bitmap=%d attr=%d, want 1/0", bm, at)
	}
}

// TestVideoUnit_FetchPhase_AttrFetch verifies attr fetch at phase 4 loads shiftReg/outputAttr.
// Il test usa b = 1: la fase 4 del blocco 1 carica la colonna 2 (bitmap
// fetchata in phase 3 del blocco 1).
func TestVideoUnit_FetchPhase_AttrFetch(t *testing.T) {
	u := newTestULA()
	u.memory.Write(0x4001, 0xAB) // bitmap col 1 (fetchata in phase 3 di b=1? no: col 2)
	u.memory.Write(0x5800, 0xCD) // attr col 0

	v := u.video
	v.outputAttr = 0x00

	// Con b = 1: phase 3 fetcha bitmap col 2, phase 4 fetcha attr col 2.
	// Impostiamo la memoria di col 2 di conseguenza.
	ram := testRAM(u)
	ram.data[u.memory.bitmapAddress(0, 2)] = 0xAB
	ram.data[u.memory.attributeAddress(0, 2)] = 0xCD
	u.memory.Write(0x4002, 0xAB) // bitmap col 2
	u.memory.Write(0x5802, 0xCD) // attr col 2

	// Load bitmap latch first (phase 4 loads shiftReg from bitmapLatch).
	v.bitmapLatch = 0xAB
	recordFetches(u)
	fetchAt(v, 4, 1)

	if v.attrLatch != 0xCD {
		t.Errorf("attrLatch after phase 4 fetch: got 0x%02X, want 0xCD", v.attrLatch)
	}
	if v.outputAttr != 0xCD {
		t.Errorf("outputAttr after phase 4: got 0x%02X, want 0xCD", v.outputAttr)
	}
	if v.shiftReg != 0xAB {
		t.Errorf("shiftReg after phase 4: got 0x%02X, want 0xAB (loaded from bitmapLatch)", v.shiftReg)
	}
	if bm, at := fetchCounts(u); bm != 0 || at != 1 {
		t.Errorf("fetches: bitmap=%d attr=%d, want 0/1", bm, at)
	}
}

// TestVideoUnit_FetchPhase_Shift verifies shift behavior at phases 5,6,7.
// Il test usa b = 1: phase 5 fetcha bitmap col 3 e poi shifta <<2.
func TestVideoUnit_FetchPhase_Shift(t *testing.T) {
	u := newTestULA()
	u.memory.Write(0x4003, 0xEF) // bitmap col 3, vc=0
	u.timing.vc = 0

	v := u.video
	v.shiftReg = 0xFF

	// Phase 5 (b=1): fetcha col 3 in bitmapLatch, poi shiftReg <<= 2.
	fetchAt(v, 5, 1)
	// 0xFF << 2 = 0xFC
	if v.shiftReg != 0xFC {
		t.Errorf("shiftReg after phase 5: got 0x%02X, want 0xFC", v.shiftReg)
	}
	if v.bitmapLatch != 0xEF {
		t.Errorf("bitmapLatch after phase 5: got 0x%02X, want 0xEF", v.bitmapLatch)
	}

	// Phase 6 (b=1): fetcha attr col 3, poi shiftReg <<= 2.
	fetchAt(v, 6, 1)
	// 0xFC << 2 = 0xF0
	if v.shiftReg != 0xF0 {
		t.Errorf("shiftReg after phase 6: got 0x%02X, want 0xF0", v.shiftReg)
	}

	// Phase 7 (b=1): nessun fetch, shiftReg <<= 2.
	fetchAt(v, 7, 1)
	// 0xF0 << 2 = 0xC0
	if v.shiftReg != 0xC0 {
		t.Errorf("shiftReg after phase 7: got 0x%02X, want 0xC0", v.shiftReg)
	}
}

// TestVideoUnit_FetchPhase_Guard verifies fetch guard for b >= 16.
func TestVideoUnit_FetchPhase_Guard(t *testing.T) {
	u := newTestULA()
	u.timing.vc = 0

	v := u.video
	recordFetches(u)

	// b=16 and b=17 should not fetch (guard: if b >= 16 return).
	fetchAt(v, 3, 16)
	fetchAt(v, 4, 16)
	fetchAt(v, 5, 17)

	if n := len(testRAM(u).reads); n != 0 {
		t.Errorf("b>=16: %d RAM reads, want 0 (no fetch)", n)
	}
}
