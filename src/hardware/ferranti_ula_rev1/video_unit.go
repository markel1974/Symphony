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

	timing *TimingUnit
	raster *RasterBeam

	// Latch correnti per il fetch
	bitmapLatch uint8 // Byte bitmap corrente (bit7 = pixel sinistro)
	attrLatch   uint8 // Byte attributi corrente
	shiftReg    uint8 // Registro di shift per emissione pixel
	outputAttr  uint8 // Attributi in output

	// Per-line render buffer: accumula i pixel man mano che vengono emessi
	// dal sequencer. Ogni colonna (8 pixel) viene aggiunta quando il suo
	// shift register è completo (phase 7 del blocco corrente).
	//
	// Layout: scanlinePx = 352 px logici (48 bordo SX + 256 attivi + 48
	// bordo DX), RGBA 4 byte per px, scale px per px logico. Il buffer è
	// grande quanto una scanline intera (lineBytes); StartLine() lo riempie
	// con il bordo, FetchPhase() sovrascrive la regione attiva (px 48..303).
	renderBuf [lineBytes]uint8

	// Contatori di fetch per debug/test (un incremento per fetch reale)
	fetchCount    int
	attrFetches   int
	bitmapFetches int

	// fetchKind è il tag ('B'/'A') dell'ultimo fetch in corso: il readHook
	// installato dai test lo legge per classificare la lettura.
	fetchKind uint8

	// Port state (written via $FE)
	borderColor uint8 // 3-bit border color
	flashActive bool  // true when the flash bit inverts (frame >= 16)
}

// NewVideoUnit istanzia una nuova unità video.
func NewVideoUnit(ula *ULA, timing *TimingUnit, raster *RasterBeam) *VideoUnit {
	return &VideoUnit{
		ula:         ula,
		timing:      timing,
		raster:      raster,
		bitmapLatch: 0xFF,
		attrLatch:   0xFF,
		shiftReg:    0xFF,
		outputAttr:  0xFF,
	}
}

// SetReadKind imposta il tag del fetch corrente (uso esclusivo dei test:
// viene azzerato subito dopo ogni fetch).
func (v *VideoUnit) SetReadKind(kind uint8) { v.fetchKind = kind }

// FetchPhase gestisce una fase della pipeline fetch 8-T-state.
// phase: hcT & 7 (0..7); b: hcT >> 3 (blocco corrente, 0..16).
//
// Finestra di fetch (design.md §5.3): hcT = 0..127 (b = 0..15) genera i
// fetch di fase 3..6; la coda hcT = 128..131 (b = 16) completa la colonna
// 31 senza fetch; hcT >= 132 non fa nulla.
//
// Emissione pixel (§5.3, tabella phase 0..7):
//   - b == 0: il fetch avviene ma l'emissione è omessa (le colonne 0,1 sono
//     coperte dal bordo sinistro di StartLine(), stesso colore: si omettono)
//   - b > 0, phase 0: carica shiftReg = bitmapLatch e outputAttr =
//     attrLatch (colonna 2*b-1, latch del blocco b-1) ed emette px 0,1
//   - b > 0, phase 1..3: shift <<2 ed emette px 2,3 / 4,5 / 6,7
//   - phase 4: fetch Attr(2*b), carica shiftReg = bitmapLatch e
//     outputAttr = attrLatch (colonna 2*b) ed emette px 0,1 SENZA shift
//   - phase 5..7: shift <<2 ed emette px 2,3 / 4,5 / 6,7 (shift singolo
//     in phase 7)
//   - coda b == 16: hcT=128 (phase 0) carica la colonna 31 ed emette
//     px 0,1; hcT 129..131 (phase 1..3) shifta ed emette px 2..7
func (v *VideoUnit) FetchPhase(phase uint16, b uint16) {
	if b > 16 {
		return // oltre la finestra di fetch
	}
	if phase > 7 {
		return
	}

	vc := v.timing.GetVC()

	// --- Fetch VRAM (solo b < 16, phase 3..6) ------------------------
	if b < 16 {
		col0 := b * 2 // colonna pari del blocco
		col1 := col0 + 1

		switch phase {
		case 3:
			// Fetch bitmap colonna 2*b — bus mostra il byte fetchato.
			v.fetchKind = 'B'
			v.bitmapLatch = v.ula.ReadDirectBitmap(vc, col0)
			v.fetchKind = 0
			v.fetchCount++
			v.bitmapFetches++

		case 4:
			// Fetch attribute colonna 2*b — bus mostra il byte fetchato.
			v.fetchKind = 'A'
			v.attrLatch = v.ula.ReadDirectAttribute(vc, col0)
			v.fetchKind = 0
			v.fetchCount++
			v.attrFetches++

		case 5:
			// Fetch bitmap colonna 2*b+1 — alimenta la pipeline della
			// colonna dispari nel blocco successivo.
			v.fetchKind = 'B'
			v.bitmapLatch = v.ula.ReadDirectBitmap(vc, col1)
			v.fetchKind = 0
			v.fetchCount++
			v.bitmapFetches++

		case 6:
			// Fetch attribute colonna 2*b+1.
			v.fetchKind = 'A'
			v.attrLatch = v.ula.ReadDirectAttribute(vc, col1)
			v.fetchKind = 0
			v.fetchCount++
			v.attrFetches++

		default:
			// Phase 0, 1, 2, 7: bus DRAM libero — nessun fetch.
		}
	}

	// --- Caricamento shift register e emissione pixel ----------------
	// La colonna emessa e la coppia di pixel (0..3) derivano dallo schedule
	// §5.3. Il blocco b == 0 non emette (bordo sinistro già nel buffer).
	if b == 0 {
		return
	}
	var col int  // colonna attiva 0..31 (bordoSX omessa)
	var pair int // coppia di pixel nella colonna 0..3 (px = pair*2, pair*2+1)
	switch {
	case b < 16 && phase == 0:
		// Fase 0 di blocco b > 0: carica la colonna 2*b-1 (latch del
		// blocco precedente) ed emette px 0,1.
		v.shiftReg = v.bitmapLatch
		v.outputAttr = v.attrLatch
		col = int(b)*2 - 1
		pair = 0

	case b < 16 && phase >= 1 && phase <= 3:
		// Fase 1..3: shift ed emette px 2,3 / 4,5 / 6,7 della colonna
		// 2*b-1 caricata in phase 0.
		v.shiftReg <<= 2
		col = int(b)*2 - 1
		pair = int(phase)

	case b < 16 && phase == 4:
		// Fase 4: carica la colonna 2*b (bitmap fetchata in phase 3,
		// attr fetchata ora) ed emette px 0,1 SENZA shift.
		v.shiftReg = v.bitmapLatch
		v.outputAttr = v.attrLatch
		col = int(b) * 2
		pair = 0

	case b < 16 && phase >= 5:
		// Fase 5..7: shift ed emette px 2,3 / 4,5 / 6,7 della colonna
		// 2*b (shift singolo in phase 7).
		v.shiftReg <<= 2
		col = int(b) * 2
		pair = int(phase - 3)

	default: // b == 16 (coda hcT 128..131)
		// hcT=128 (phase 0): carica la colonna 31 (latch del blocco 15)
		// ed emette px 0,1; hcT 129..131 (phase 1..3): shifta ed emette
		// px 2..7.
		if phase == 0 {
			v.shiftReg = v.bitmapLatch
			v.outputAttr = v.attrLatch
		} else {
			v.shiftReg <<= 2
		}
		col = 31
		pair = int(phase)
		// La coda dura 4 microcicli (hcT 128..131): le phase 0..3
		// emettono px 0..7, le phase 4..7 non emettono nulla (bordo).
		if phase > 3 {
			return
		}
	}

	// Emissione della coppia di pixel: la coppia pair usa i bit 7..4 dello
	// shift register (px pair*2 = bit 7-pair*2, px pair*2+1 = bit 6-pair*2).
	// Ogni pixel è 1 bit: shiftReg >>= 2 per ogni coppia (2 pixel).
	hi := uint8((v.shiftReg >> uint(7-pair*2)) & 0x01)
	lo := uint8((v.shiftReg >> uint(6-pair*2)) & 0x01)
	v.emitPixel(col, pair*2, hi, v.outputAttr)
	v.emitPixel(col, pair*2+1, lo, v.outputAttr)
}

// emitPixel scrive un pixel (1 bit: 0=paper, 1=ink) nel render buffer
// alla posizione (col, px). Applica il flash se attivo.
func (v *VideoUnit) emitPixel(col, px int, bits uint8, attr uint8) {
	// Estrai ink, paper, bright, flash dall'attributo corrente.
	ink := attr & 0x07
	paper := (attr >> 3) & 0x07
	bright := (attr >> 6) & 0x01
	flash := (attr >> 7) & 0x01

	// Applica il flash se attivo.
	if flash == 1 && v.flashActive {
		ink, paper = paper, ink
	}

	// Calcola il colore: 00 = paper, altri = ink.
	var color uint32
	if bits == 0 {
		color = paletteColor(paper | bright<<3)
	} else {
		color = paletteColor(ink | bright<<3)
	}

	// Scrivi nel buffer: ogni pixel logico occupa scale px fisici, ciascuno
	// RGBA (4 byte). L'offset include il bordo sinistro (48 px logici,
	// design.md §5.2).
	base := (leftBorderPx + col*8 + px) * scale * 4
	for s := 0; s < scale; s++ {
		off := base + s*4
		v.renderBuf[off] = byte(color & 0xFF)
		v.renderBuf[off+1] = byte((color >> 8) & 0xFF)
		v.renderBuf[off+2] = byte((color >> 16) & 0xFF)
		v.renderBuf[off+3] = byte((color >> 24) & 0xFF)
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
	v.borderColor = 0
	v.flashActive = false
	// Reset del render buffer: viene riempito dal sequencer man mano che
	// i pixel vengono emessi (fetch phase 0..7 dei blocchi b >= 1 + coda
	// hcT 128..131 per la colonna 31).
	for i := range v.renderBuf {
		v.renderBuf[i] = 0
	}
}

func (v *VideoUnit) SetFlashActive(value bool) {
	v.flashActive = value
}

func (v *VideoUnit) SetBorderColor(value uint8) {
	v.borderColor = value & 0x07
}

// CommitLine pusha il render buffer accumulato nel display buffer alla riga
// corrente. Chiamata una volta per ogni scanline dal T-state machine (righe
// attive E bordo). Il buffer deve essere già stato riempito con il colore del
// bordo prima dell'inizio della riga (vedi StartLine).
//
// Mapping verticale (design.md §5.1): il contatore vc è nel dominio 0..311:
//   - vc 0..191   => righe framebuffer 48..239 (area attiva + bordo SX)
//   - vc 192..239 => righe framebuffer 240..287 (bordo inferiore)
//   - vc 240..263 => margine: non committato
//   - vc 264..311 => righe framebuffer 0..47 (bordo superiore)
func (v *VideoUnit) CommitLine() {
	vc := int(v.timing.GetVC())
	var row int
	switch {
	case vc <= 239:
		row = vc + 48
	case vc >= 264:
		row = vc - 264
	default:
		return // margine verticale: non committato
	}
	// Pusha al display buffer.
	offset := row * lineBytes
	v.raster.SetArray(offset, v.renderBuf[:], lineBytes)
}

// StartLine riempie il render buffer con il colore del bordo e resetta il
// contatore di colonne. Chiamata all'inizio di ogni scanline visibile.
func (v *VideoUnit) StartLine() {
	border := v.borderColor & 0x07
	borderRGBA := packRGBA(borderR(border), borderG(border), borderB(border), 0xFF)
	fillScanline(v.renderBuf[:], borderRGBA)
}

// GetFetchStats restituisce le statistiche di fetch (per debug/test).
func (v *VideoUnit) GetFetchStats() (fetches, attrFetches, bitmapFetches int) {
	return v.fetchCount, v.attrFetches, v.bitmapFetches
}
