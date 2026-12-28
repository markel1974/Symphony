package ferranti_ula_rev1

import "testing"

// TestVideoUnit_InitialState verifies initial video state.
func TestVideoUnit_InitialState(t *testing.T) {
	u := newTestULA()
	v := u.videoUnit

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
	if v.fetchKind != 0 {
		t.Errorf("fetchKind initial: got %d, want 0 (no fetch)", v.fetchKind)
	}
	if v.fetchCount != 0 || v.attrFetches != 0 || v.bitmapFetches != 0 {
		t.Errorf("fetch counters initial: got (%d, %d, %d), want (0, 0, 0)",
			v.fetchCount, v.attrFetches, v.bitmapFetches)
	}
}

// TestVideoUnit_Reset verifies reset restores video state.
func TestVideoUnit_Reset(t *testing.T) {
	u := newTestULA()
	v := u.videoUnit

	// Set some state.
	v.bitmapLatch = 0xAB
	v.attrLatch = 0xCD
	v.shiftReg = 0x78
	v.outputAttr = 0xEF
	v.fetchCount = 10
	v.attrFetches = 4
	v.bitmapFetches = 6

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
	if v.fetchKind != 0 {
		t.Errorf("fetchKind after Reset: got %d, want 0", v.fetchKind)
	}
	if v.fetchCount != 0 || v.attrFetches != 0 || v.bitmapFetches != 0 {
		t.Errorf("fetch counters after Reset: got (%d, %d, %d), want (0, 0, 0)",
			v.fetchCount, v.attrFetches, v.bitmapFetches)
	}
}

// TestVideoUnit_GetFloatingBus verifies floating bus behavior.
func TestVideoUnit_GetFloatingBus(t *testing.T) {
	u := newTestULA()
	v := u.videoUnit

	// hcT >= 128: always 0xFF (no contention), regardless of phase.
	for phase := 0; phase < 8; phase++ {
		for hcT := 128; hcT < 140; hcT++ {
			if got := v.GetFloatingBus(uint16(hcT), uint16(phase)); got != 0xFF {
				t.Errorf("GetFloatingBus(%d, %d): got 0x%02X, want 0xFF", hcT, phase, got)
			}
		}
	}

	// Set latches to known values.
	v.bitmapLatch = 0x42
	v.attrLatch = 0x99

	// Phase 3,5: bitmap latch.
	for _, phase := range []uint16{3, 5} {
		if got := v.GetFloatingBus(10, phase); got != 0x42 {
			t.Errorf("GetFloatingBus(10, %d): got 0x%02X, want 0x42 (bitmap)", phase, got)
		}
	}

	// Phase 4,6: attribute latch.
	for _, phase := range []uint16{4, 6} {
		if got := v.GetFloatingBus(12, phase); got != 0x99 {
			t.Errorf("GetFloatingBus(12, %d): got 0x%02X, want 0x99 (attr)", phase, got)
		}
	}

	// Phase 0,1,2,7: 0xFF (no floating bus).
	for _, phase := range []uint16{0, 1, 2, 7} {
		if got := v.GetFloatingBus(8, phase); got != 0xFF {
			t.Errorf("GetFloatingBus(8, %d): got 0x%02X, want 0xFF", phase, got)
		}
	}
}

// TestVideoUnit_GetFetchStats verifies fetch statistics.
func TestVideoUnit_GetFetchStats(t *testing.T) {
	u := newTestULA()
	v := u.videoUnit

	fetches, attrFetches, bitmapFetches := v.GetFetchStats()
	if fetches != 0 || attrFetches != 0 || bitmapFetches != 0 {
		t.Errorf("initial fetch stats: got (%d, %d, %d), want (0, 0, 0)",
			fetches, attrFetches, bitmapFetches)
	}

	// Simulate some fetches via FetchPhase.
	u.ramWrite(0x4000, 0xAB)
	u.ramWrite(0x5800, 0xCD)
	u.timing.vc = 0

	// Phase 3: bitmap fetch.
	v.FetchPhase(3, 0)
	// Phase 4: attr fetch.
	v.FetchPhase(4, 0)
	// Phase 5: bitmap fetch.
	v.FetchPhase(5, 0)
	// Phase 6: attr fetch.
	v.FetchPhase(6, 0)

	fetches, attrFetches, bitmapFetches = v.GetFetchStats()
	if fetches != 4 {
		t.Errorf("total fetches: got %d, want 4", fetches)
	}
	if bitmapFetches != 2 {
		t.Errorf("bitmap fetches: got %d, want 2", bitmapFetches)
	}
	if attrFetches != 2 {
		t.Errorf("attr fetches: got %d, want 2", attrFetches)
	}
}

// TestVideoUnit_FetchPhase_NoFetch verifies phases 0,1,2,7 do not fetch.
func TestVideoUnit_FetchPhase_NoFetch(t *testing.T) {
	u := newTestULA()
	u.ramWrite(0x4000, 0xAB)
	u.ramWrite(0x5800, 0xCD)
	u.timing.vc = 0

	v := u.videoUnit

	for _, phase := range []uint16{0, 1, 2, 7} {
		before := v.fetchCount
		v.FetchPhase(phase, 0)
		if v.fetchCount != before {
			t.Errorf("phase %d should not fetch: fetchCount went %d -> %d",
				phase, before, v.fetchCount)
		}
	}
}

// TestVideoUnit_FetchPhase_BitmapFetch verifies bitmap fetch at phase 3.
func TestVideoUnit_FetchPhase_BitmapFetch(t *testing.T) {
	u := newTestULA()
	u.ramWrite(0x4000, 0xAB) // bitmap col 0, vc=0
	u.timing.vc = 0

	v := u.videoUnit
	v.bitmapLatch = 0x00

	v.FetchPhase(3, 0) // b=0 -> bitmap col 0

	if v.bitmapLatch != 0xAB {
		t.Errorf("bitmapLatch after phase 3 fetch: got 0x%02X, want 0xAB", v.bitmapLatch)
	}
	if v.bitmapFetches != 1 {
		t.Errorf("bitmapFetches: got %d, want 1", v.bitmapFetches)
	}
}

// TestVideoUnit_FetchPhase_AttrFetch verifies attr fetch at phase 4 loads shiftReg/outputAttr.
// Nota: l'emissione pixel avviene solo per b > 0 (design.md §5.3: la colonna
// 0 è coperta dal bordo sinistro), quindi il test usa b = 1: la fase 4 del
// blocco 1 carica la colonna 2 (bitmap fetchata in phase 3 del blocco 1).
func TestVideoUnit_FetchPhase_AttrFetch(t *testing.T) {
	u := newTestULA()
	u.ramWrite(0x4001, 0xAB) // bitmap col 1 (fetchata in phase 3 di b=1? no: col 2)
	u.ramWrite(0x5800, 0xCD) // attr col 0

	v := u.videoUnit
	v.outputAttr = 0x00

	// Con b = 1: phase 3 fetcha bitmap col 2, phase 4 fetcha attr col 2.
	// Impostiamo la memoria di col 2 di conseguenza.
	ram := u.ram.(*fakeRam)
	ram.data[u.bitmapAddress(0, 2)] = 0xAB
	ram.data[u.attributeAddress(0, 2)] = 0xCD
	u.ramWrite(0x4002, 0xAB) // bitmap col 2
	u.ramWrite(0x5802, 0xCD) // attr col 2

	// Load bitmap latch first (phase 4 loads shiftReg from bitmapLatch).
	v.bitmapLatch = 0xAB
	v.FetchPhase(4, 1)

	if v.attrLatch != 0xCD {
		t.Errorf("attrLatch after phase 4 fetch: got 0x%02X, want 0xCD", v.attrLatch)
	}
	if v.outputAttr != 0xCD {
		t.Errorf("outputAttr after phase 4: got 0x%02X, want 0xCD", v.outputAttr)
	}
	if v.shiftReg != 0xAB {
		t.Errorf("shiftReg after phase 4: got 0x%02X, want 0xAB (loaded from bitmapLatch)", v.shiftReg)
	}
	if v.attrFetches != 1 {
		t.Errorf("attrFetches: got %d, want 1", v.attrFetches)
	}
}

// TestVideoUnit_FetchPhase_Shift verifies shift behavior at phases 5,6,7.
// Nota: lo shift avviene nella sezione emissione (solo per b > 0), quindi il
// test usa b = 1: phase 5 fetcha bitmap col 3 e poi shifta <<2.
func TestVideoUnit_FetchPhase_Shift(t *testing.T) {
	u := newTestULA()
	u.ramWrite(0x4003, 0xEF) // bitmap col 3, vc=0
	u.timing.vc = 0

	v := u.videoUnit
	v.shiftReg = 0xFF

	// Phase 5 (b=1): fetcha col 3 in bitmapLatch, poi shiftReg <<= 2.
	v.FetchPhase(5, 1)
	// 0xFF << 2 = 0xFC
	if v.shiftReg != 0xFC {
		t.Errorf("shiftReg after phase 5: got 0x%02X, want 0xFC", v.shiftReg)
	}
	if v.bitmapLatch != 0xEF {
		t.Errorf("bitmapLatch after phase 5: got 0x%02X, want 0xEF", v.bitmapLatch)
	}

	// Phase 6 (b=1): fetcha attr col 3, poi shiftReg <<= 2.
	v.FetchPhase(6, 1)
	// 0xFC << 2 = 0xF0
	if v.shiftReg != 0xF0 {
		t.Errorf("shiftReg after phase 6: got 0x%02X, want 0xF0", v.shiftReg)
	}

	// Phase 7 (b=1): nessun fetch, shiftReg <<= 2.
	v.FetchPhase(7, 1)
	// 0xF0 << 2 = 0xC0
	if v.shiftReg != 0xC0 {
		t.Errorf("shiftReg after phase 7: got 0x%02X, want 0xC0", v.shiftReg)
	}
}

// TestVideoUnit_FetchPhase_Guard verifies fetch guard for b >= 16.
func TestVideoUnit_FetchPhase_Guard(t *testing.T) {
	u := newTestULA()
	u.timing.vc = 0

	v := u.videoUnit
	before := v.fetchCount

	// b=16 and b=17 should not fetch (guard: if b >= 16 return).
	v.FetchPhase(3, 16)
	v.FetchPhase(4, 16)
	v.FetchPhase(5, 17)

	if v.fetchCount != before {
		t.Errorf("fetchCount with b>=16: got %d, want %d (no fetch)", v.fetchCount, before)
	}
}

// TestVideoUnit_FetchPhase_PhaseGuard verifies phase > 7 is ignored.
func TestVideoUnit_FetchPhase_PhaseGuard(t *testing.T) {
	u := newTestULA()
	u.timing.vc = 0

	v := u.videoUnit
	before := v.fetchCount

	v.FetchPhase(8, 0)
	v.FetchPhase(15, 0)

	if v.fetchCount != before {
		t.Errorf("fetchCount with phase>7: got %d, want %d (no fetch)", v.fetchCount, before)
	}
}

// TestVideoUnit_SetReadKind verifies the read-kind tag helper (test instrumentation).
func TestVideoUnit_SetReadKind(t *testing.T) {
	u := newTestULA()
	v := u.videoUnit

	v.SetReadKind('B')
	if v.fetchKind != 'B' {
		t.Errorf("fetchKind after SetReadKind('B'): got %d, want %d", v.fetchKind, 'B')
	}

	v.SetReadKind(0)
	if v.fetchKind != 0 {
		t.Errorf("fetchKind after SetReadKind(0): got %d, want 0", v.fetchKind)
	}
}
