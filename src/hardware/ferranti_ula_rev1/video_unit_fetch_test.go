package ferranti_ula_rev1

import "testing"

// Test deterministici del sequencer fetch video (design.md §5.3).
//
// Strategia: nessun hook di produzione. Il test pilota u.Emulate() T-state
// per T-state e osserva:
//   - l'indirizzo VRAM di ogni fetch (tramite fakeRam in modalità recording),
//   - il valore letto da VRAM,
//   - il valore del FloatingBus (VideoUnit.GetFloatingBus).
//
// Finestra fetch per design.md §5.3 (linea visibile, hcT = 0..223):
//   - hcT   0..127: 16 blocchi b = hcT>>3 (0..15), phase = hcT&7
//       phase 3: fetch Bitmap(2*b)      -> addr bitmap(vc, 2*b)
//       phase 4: fetch Attr(2*b)       -> addr attr(vc, 2*b)
//       phase 5: fetch Bitmap(2*b+1)   -> addr bitmap(vc, 2*b+1)
//       phase 6: fetch Attr(2*b+1)     -> addr attr(vc, 2*b+1)
//       phase 0,1,2,7: nessun fetch, bus 0xFF
//   - hcT 128..131: coda 4 T-state — nessun fetch (le latch contengono
//       già Bitmap(31)/Attr(31) caricati alle phase 5,6 di b=15), bus 0xFF
//   - hcT >= 132: nessun fetch, bus 0xFF.

// vramSeedValue è la formula di seed della VRAM: ogni byte è una funzione
// deterministica dell'indirizzo, così il test può verificare sia l'indirizzo
// sia il valore(letto).
func vramSeedValue(a uint16) uint8 {
	return uint8(a) ^ uint8(a>>8) ^ 0xC3
}

// seedVRAM riempie l'area VRAM (0x4000-0x5FFF) con pattern deterministici.
func seedVRAM(ram *fakeRam) {
	for a := uint16(0x4000); a <= 0x5FFF; a++ {
		ram.data[a] = vramSeedValue(a)
	}
}

// fetchRecord è una singola lettura VRAM registrata.
type fetchRecord struct {
	hcT   uint16 // T-state orizzontale in cui è avvenuto il fetch
	kind  uint8  // 'B' = bitmap, 'A' = attr
	addr  uint16
	value uint8
}

// newRecordingTestULA crea una ULA da test con RAM recording e VRAM seminata.
func newRecordingTestULA(t *testing.T) (*ULA, *fakeRam) {
	t.Helper()
	u := newTestULA()
	ram, ok := u.ram.(*fakeRam)
	if !ok {
		t.Fatal("newTestULA: u.ram non è *fakeRam")
	}
	ram.record = true
	ram.hcTOf = func() uint16 { return u.timing.hcT }
	ram.kindOf = func() uint8 { return u.videoUnit.fetchKind }
	seedVRAM(ram)
	return u, ram
}

// TestVideoUnit_FetchSchedule verifies the exact per-T-state fetch schedule
// (address + fetched value) for one visible line, plus the no-fetch tail.
func TestVideoUnit_FetchSchedule(t *testing.T) {
	u, ram := newRecordingTestULA(t)

	// Linea visibile 0, hcT = 0..159 (finestra fetch + coda + bordo/HSync).
	const nT = 160
	for i := 0; i < nT; i++ {
		u.Emulate()
	}

	// Costruisci la sequenza attesa di fetch, indipendente dall'implementazione:
	// indirizzi calcolati dalla formula hardware (§5.2/§5.3), valori dalla
	// formula di seed.
	var want []fetchRecord
	for b := uint16(0); b < 16; b++ {
		base := 8 * b
		bmAddr := 0x4000 | 2*b // bitmapAddress(0, col) con vc=0
		atAddr := 0x5800 | 2*b // attributeAddress(0, col) con vc=0
		want = append(want,
			fetchRecord{base + 3, 'B', bmAddr, vramSeedValue(bmAddr)},
			fetchRecord{base + 4, 'A', atAddr, vramSeedValue(atAddr)},
			fetchRecord{base + 5, 'B', bmAddr | 1, vramSeedValue(bmAddr | 1)},
			fetchRecord{base + 6, 'A', atAddr | 1, vramSeedValue(atAddr | 1)},
		)
	}

	got := ram.reads
	if len(got) != len(want) {
		t.Fatalf("numero fetch: got %d, want %d", len(got), len(want))
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.hcT != w.hcT || g.kind != w.kind || g.addr != w.addr || g.value != w.value {
			t.Errorf("fetch #%d: got {hcT=%d kind=%c addr=$%04X val=$%02X}, want {hcT=%d kind=%c addr=$%04X val=$%02X}",
				i, g.hcT, g.kind, g.addr, g.value, w.hcT, w.kind, w.addr, w.value)
		}
	}

	// Verifica esplicita della coda: nessun fetch dopo hcT=127.
	for _, r := range got {
		if r.hcT >= 128 {
			t.Errorf("fetch fuori finestra: hcT=%d addr=$%04X (atteso: nessun fetch per hcT>=128)",
				r.hcT, r.addr)
		}
	}

	// Contatori: 64 fetch per linea (32 bitmap + 32 attr).
	fetches, attrFetches, bitmapFetches := u.videoUnit.GetFetchStats()
	if fetches != 64 || bitmapFetches != 32 || attrFetches != 32 {
		t.Errorf("fetch stats: total=%d bitmap=%d attr=%d, want 64/32/32",
			fetches, bitmapFetches, attrFetches)
	}
}

// TestVideoUnit_FetchScheduleRow1 verifies the fetch addresses follow vc
// (bitmap row pointer advances with the character row).
func TestVideoUnit_FetchScheduleRow1(t *testing.T) {
	u, ram := newRecordingTestULA(t)

	u.timing.vc = 1 // riga 1: bitmap $4100..$411F, attr $5800..$581F
	u.Emulate()     // processa hcT=0

	// hcT=1..6: phase 1..6 del blocco b=0.
	for i := 0; i < 6; i++ {
		u.Emulate()
	}

	// Fetch attesi per vc=1, b=0:
	//   hcT=3: Bitmap(0) @ $4100, hcT=4: Attr(0) @ $5800,
	//   hcT=5: Bitmap(1) @ $4101, hcT=6: Attr(1) @ $5801.
	want := []fetchRecord{
		{3, 'B', 0x4100, vramSeedValue(0x4100)},
		{4, 'A', 0x5800, vramSeedValue(0x5800)},
		{5, 'B', 0x4101, vramSeedValue(0x4101)},
		{6, 'A', 0x5801, vramSeedValue(0x5801)},
	}
	if len(ram.reads) != len(want) {
		t.Fatalf("numero fetch: got %d, want %d", len(ram.reads), len(want))
	}
	for i, w := range want {
		g := ram.reads[i]
		if g.hcT != w.hcT || g.kind != w.kind || g.addr != w.addr || g.value != w.value {
			t.Errorf("fetch #%d: got {hcT=%d kind=%c addr=$%04X val=$%02X}, want {hcT=%d kind=%c addr=$%04X val=$%02X}",
				i, g.hcT, g.kind, g.addr, g.value, w.hcT, w.kind, w.addr, w.value)
		}
	}
}

// TestVideoUnit_FloatingBusSchedule verifies the floating-bus value at every
// T-state of one visible line: fetched byte during phases 3..6, 0xFF otherwise.
func TestVideoUnit_FloatingBusSchedule(t *testing.T) {
	u, _ := newRecordingTestULA(t)

	// hcT=0..159, vc=0.
	const nT = 160
	for hcT := uint16(0); hcT < nT; hcT++ {
		u.Emulate()
		phase := hcT & 7
		b := hcT >> 3

		var want uint8
		switch {
		case hcT < 128 && phase == 3:
			addr := 0x4000 | 2*b
			want = vramSeedValue(addr)
		case hcT < 128 && phase == 4:
			addr := 0x5800 | 2*b
			want = vramSeedValue(addr)
		case hcT < 128 && phase == 5:
			addr := 0x4000 | 2*b | 1
			want = vramSeedValue(addr)
		case hcT < 128 && phase == 6:
			addr := 0x5800 | 2*b | 1
			want = vramSeedValue(addr)
		default:
			// hcT >= 128 (coda + bordo + HSync): bus 0xFF anche se i latch
			// trattengono ancora i byte di col 31 (design.md §5.3).
			want = 0xFF
		}

		got := u.videoUnit.GetFloatingBus(hcT, phase)
		if got != want {
			t.Errorf("hcT=%d (b=%d phase=%d): FloatingBus got $%02X, want $%02X",
				hcT, b, phase, got, want)
		}
	}
}

// TestVideoUnit_NoFetchDuringBorder verifies no VRAM fetch happens outside
// the visible fetch window (hcT >= 132, including the right border and
// HSync/HSync regions).
func TestVideoUnit_NoFetchDuringBorder(t *testing.T) {
	u, ram := newRecordingTestULA(t)

	// hcT=0..131: finestra fetch (64 fetch) + coda.
	for i := 0; i < 132; i++ {
		u.Emulate()
	}
	afterFetchWindow := len(ram.reads)
	if afterFetchWindow != 64 {
		t.Fatalf("fetch nella finestra: got %d, want 64", afterFetchWindow)
	}

	// hcT=132..223: bordo destro + HBlank/HSync — nessun fetch.
	for i := 0; i < hcMax-132; i++ {
		u.Emulate()
	}
	if len(ram.reads) != afterFetchWindow {
		t.Errorf("fetch fuori finestra: %d nuovi fetch per hcT 132..223, want 0",
			len(ram.reads)-afterFetchWindow)
	}

	// La coda hcT=128..131 non deve generare fetch: verifica che il numero
	// totale sia ancora 64 (gia controllato sopra) e che i latch contengano
	// i byte di col 31 caricati alle phase 5,6 di b=15.
	if u.videoUnit.bitmapLatch != vramSeedValue(0x401F) {
		t.Errorf("bitmapLatch dopo coda: got $%02X, want $%02X (Bitmap col 31)",
			u.videoUnit.bitmapLatch, vramSeedValue(0x401F))
	}
	if u.videoUnit.attrLatch != vramSeedValue(0x581F) {
		t.Errorf("attrLatch dopo coda: got $%02X, want $%02X (Attr col 31)",
			u.videoUnit.attrLatch, vramSeedValue(0x581F))
	}
}

// TestVideoUnit_NoFetchDuringBlanking verifies the sequencer stays idle on
// non-visible lines (vc >= 192).
func TestVideoUnit_NoFetchDuringBlanking(t *testing.T) {
	u, ram := newRecordingTestULA(t)

	u.timing.vc = 200 // linea di blanking verticale
	u.Emulate()       // hcT=0
	for i := 0; i < 223; i++ {
		u.Emulate()
	}

	if len(ram.reads) != 0 {
		t.Errorf("fetch durante blanking: %d fetch, want 0", len(ram.reads))
	}
	fetches, _, _ := u.videoUnit.GetFetchStats()
	if fetches != 0 {
		t.Errorf("fetch stats durante blanking: total=%d, want 0", fetches)
	}
}
