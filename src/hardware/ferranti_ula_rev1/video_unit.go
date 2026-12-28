package ferranti_ula_rev1

// VideoUnit gestisce la pipeline fetch video a microciclo di 8 T-state
// secondo design.md §5.2-§5.3.
//
// Finestra di fetch per riga visibile (hcT 0..223):
//
//	hcT   0..127: 16 blocchi b = hcT>>3 (0..15), phase = hcT&7
//	hcT 128..131: coda 4 T-state — nessun fetch (i latch contengono già
//	              Bitmap(31)/Attr(31) caricati alle phase 5,6 di b=15)
//	hcT >= 132:  nessun fetch (bordo destro + HBlank/HSync)
//
// Sequenza per blocco (design.md §5.3, pattern contention 6-5-4-3-2-1-0-0):
//
//	phase  0: /RAS setup, delay 6 — nessun fetch, bus 0xFF
//	phase  1: DRAM addressing, delay 5 — nessun fetch, bus 0xFF
//	phase  2: pre-CAS/arbitration, delay 4 — nessun fetch, bus 0xFF
//	phase  3: fetch Bitmap(2*b)    delay 3 — bus = Bitmap(2*b)
//	phase  4: fetch Attr(2*b)      delay 2 — bus = Attr(2*b), carica
//	         shiftReg/outputAttr per la colonna 2*b (pixel emission: TODO)
//	phase  5: fetch Bitmap(2*b+1)  delay 1 — bus = Bitmap(2*b+1), shift
//	phase  6: fetch Attr(2*b+1)    delay 0 — bus = Attr(2*b+1), shift
//	phase  7: bus libero DRAM      delay 0 — bus 0xFF, shift
//
// I fetch di Bitmap(2*b+1)/Attr(2*b+1) alimentano la pipeline della colonna
// 2*b+1 nel blocco successivo: pipeline a latenza di 1 blocco.
//
// Il FloatingBus ULA riflette il byte in transito sul bus: durante le phase
// 3..6 il bus mostra il byte appena fetchato, nelle altre phase 0xFF.
type VideoUnit struct {
	ula *ULA

	// Latch correnti per il fetch
	bitmapLatch uint8 // Byte bitmap corrente (bit7 = pixel sinistro)
	attrLatch   uint8 // Byte attributi corrente
	shiftReg    uint8 // Registro di shift per emissione pixel
	outputAttr  uint8 // Attributi in output

	// Contatori di fetch per debug/test (un incremento per fetch reale)
	fetchCount    int
	attrFetches   int
	bitmapFetches int

	// fetchKind è il tag ('B'/'A') dell'ultimo fetch in corso: il readHook
	// installato dai test lo legge per classificare la lettura.
	fetchKind uint8
}

// SetReadKind imposta il tag del fetch corrente (uso esclusivo dei test:
// viene azzerato subito dopo ogni fetch).
func (v *VideoUnit) SetReadKind(kind uint8) { v.fetchKind = kind }

// NewVideoUnit istanzia una nuova unità video.
func NewVideoUnit(ula *ULA) *VideoUnit {
	return &VideoUnit{
		ula:         ula,
		bitmapLatch: 0xFF,
		attrLatch:   0xFF,
		shiftReg:    0xFF,
		outputAttr:  0xFF,
	}
}

// FetchPhase gestisce una fase della pipeline fetch 8-T-state.
// phase: hcT & 7 (0..7); b: hcT >> 3 (blocco corrente).
//
// La finestra di fetch è hcT = 0..127 (b = 0..15): la coda hcT 128..131
// e la regione hcT >= 132 non generano fetch (design.md §5.3).
func (v *VideoUnit) FetchPhase(phase uint16, b uint16) {
	// Guard della finestra: nessun fetch oltre hcT=127.
	if b >= 16 {
		return
	}
	if phase > 7 {
		return
	}

	vc := v.ula.timing.vc
	col0 := b * 2 // colonna pari del blocco
	col1 := col0 + 1

	switch phase {
	case 3:
		// Fetch bitmap colonna 2*b — bus mostra il byte fetchato.
		v.fetchKind = 'B'
		v.bitmapLatch = v.ula.ReadDirect(v.ula.bitmapAddress(vc, col0))
		v.fetchKind = 0
		v.fetchCount++
		v.bitmapFetches++

	case 4:
		// Fetch attribute colonna 2*b — bus mostra il byte fetchato.
		// Carica il registro di shift per la colonna 2*b (l'emissione dei
		// pixel è un passo successivo; qui avviene solo il caricamento).
		v.fetchKind = 'A'
		v.attrLatch = v.ula.ReadDirect(v.ula.attributeAddress(vc, col0))
		v.fetchKind = 0
		v.fetchCount++
		v.attrFetches++
		v.shiftReg = v.bitmapLatch
		v.outputAttr = v.attrLatch

	case 5:
		// Fetch bitmap colonna 2*b+1 — alimenta la pipeline della colonna
		// dispari nel blocco successivo.
		v.fetchKind = 'B'
		v.bitmapLatch = v.ula.ReadDirect(v.ula.bitmapAddress(vc, col1))
		v.fetchKind = 0
		v.fetchCount++
		v.bitmapFetches++
		v.shiftReg <<= 2 // emission px 2,3 della colonna 2*b

	case 6:
		// Fetch attribute colonna 2*b+1.
		v.fetchKind = 'A'
		v.attrLatch = v.ula.ReadDirect(v.ula.attributeAddress(vc, col1))
		v.fetchKind = 0
		v.fetchCount++
		v.attrFetches++
		v.shiftReg <<= 2 // emission px 4,5 della colonna 2*b

	default:
		// Phase 0, 1, 2, 7: bus DRAM libero — nessun fetch.
		// Phase 7: shift finale (emission px 6,7 della colonna 2*b).
		if phase == 7 {
			v.shiftReg <<= 2
		}
	}
}

// GetFloatingBus restituisce il byte del FloatingBus corrente per il T-state
// corrente della riga. hcT: T-state orizzontale corrente; phase: hcT & 7.
//
// Il bus mostra il byte VRAM appena fetchato solo nella finestra di fetch
// (hcT 0..127, phase 3..6); in coda (hcT 128..131), bordo e HSync il bus è
// 0xFF anche se i latch trattengono ancora i byte di col 31 (design.md §5.3).
func (v *VideoUnit) GetFloatingBus(hcT uint16, phase uint16) uint8 {
	if hcT >= 128 {
		return 0xFF
	}
	switch phase {
	case 3, 5:
		return v.bitmapLatch
	case 4, 6:
		return v.attrLatch
	default:
		return 0xFF
	}
}

// Reset azzera lo stato della pipeline video.
func (v *VideoUnit) Reset() {
	v.bitmapLatch = 0xFF
	v.attrLatch = 0xFF
	v.shiftReg = 0xFF
	v.outputAttr = 0xFF
	v.fetchKind = 0
	v.fetchCount = 0
	v.attrFetches = 0
	v.bitmapFetches = 0
}

// GetFetchStats restituisce le statistiche di fetch (per debug/test).
func (v *VideoUnit) GetFetchStats() (fetches, attrFetches, bitmapFetches int) {
	return v.fetchCount, v.attrFetches, v.bitmapFetches
}
