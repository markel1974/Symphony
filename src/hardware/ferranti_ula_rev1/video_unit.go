package ferranti_ula_rev1

import (
	"encoding/binary"

	"github.com/markel1974/symphony/src/references"
)

// Emissione del bordo per T-state (design.md §5.2). Ogni T-state produce 2
// pixel; borderX[hcT] è la x logica del primo dei due (-1 = nessun pixel di
// bordo in quel T-state). Le righe paper e le righe di bordo differiscono
// solo nella regione hcT 4..131, che sulle righe paper è emessa da
// FetchPhase.
//
//	hcT 204..223: bordo SX della riga successiva, x = 0..39
//	hcT   0..3  : bordo SX, x = 40..47
//	hcT   4..131: (solo righe di bordo) x = 48..303
//	hcT 132..155: bordo DX, x = 304..351; a fine hcT 155 CommitLine
//	hcT 156..203: HBlank/HSync, nessuna emissione
const commitHC = 155

var borderXPaper, borderXBlank = buildBorderX()

func buildBorderX() (paper, blank [hcMax]int16) {
	for hcT := 0; hcT < hcMax; hcT++ {
		x := int16(-1)
		switch {
		case hcT <= 3:
			x = int16(40 + hcT*2)
		case hcT >= 132 && hcT <= 155:
			x = int16(304 + (hcT-132)*2)
		case hcT >= 204:
			x = int16((hcT - 204) * 2)
		}
		paper[hcT] = x
		blank[hcT] = x
		if hcT >= 4 && hcT <= 131 {
			blank[hcT] = int16(48 + (hcT-4)*2)
		}
	}
	return paper, blank
}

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
//	         shiftReg/outputAttr per la colonna 2*b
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
	memory  *MemoryUnit
	timing  *TimingUnit
	display references.IDisplayBuffer

	// Latch correnti per il fetch
	bitmapLatch uint8 // Byte bitmap corrente (bit7 = pixel sinistro)
	attrLatch   uint8 // Byte attributi corrente
	shiftReg    uint8 // Registro di shift per emissione pixel
	outputAttr  uint8 // Attributi in output

	// Per-line render buffer: ogni T-state vi depone 2 pixel (bordo via
	// EmitBorder, area attiva via FetchPhase).
	//
	// Layout: scanlinePx = 352 px logici (48 bordo SX + 256 attivi + 48
	// bordo DX), RGBA 4 byte per px, scale px per px logico.
	renderBuf [lineBytes]uint8

	// Contatori di fetch per debug/test (un incremento per fetch reale)
	fetchCount    int
	attrFetches   int
	bitmapFetches int

	// Port state (written via $FE)
	borderColor uint8  // 3-bit border color
	borderRGBA  uint32 // zxPalette[borderColor], precalcolato in SetBorderColor
	flashActive bool   // true when the flash bit inverts (frame >= 16)

	// borderRow punta alla tabella borderX della riga corrente (paper o
	// bordo), aggiornata a ogni avanzamento di vc (UpdateLine).
	borderRow *[hcMax]int16
}

// NewVideoUnit istanzia una nuova unità video.
func NewVideoUnit(memory *MemoryUnit, timing *TimingUnit, display references.IDisplayBuffer) *VideoUnit {
	v := &VideoUnit{
		memory:      memory,
		timing:      timing,
		display:     display,
		bitmapLatch: 0xFF,
		attrLatch:   0xFF,
		shiftReg:    0xFF,
		outputAttr:  0xFF,
		borderRGBA:  zxPalette[0],
	}
	v.UpdateLine(timing.vc)
	return v
}

// UpdateLine seleziona la tabella di emissione del bordo per la riga vc.
// Chiamata a ogni avanzamento di vc e al Reset.
func (v *VideoUnit) UpdateLine(vc uint16) {
	if vc < visibleLines {
		v.borderRow = &borderXPaper
	} else {
		v.borderRow = &borderXBlank
	}
}

// EmitBorder depone i 2 pixel di bordo del T-state hcT (se previsti) con il
// colore corrente: un cambio di bordo a metà riga è visibile dal T-state
// successivo, come sul silicio.
func (v *VideoUnit) EmitBorder(hcT uint16) {
	x := v.borderRow[hcT]
	if x < 0 {
		return
	}
	off := int(x) * scale * 4
	for i := 0; i < 2*scale; i++ {
		binary.LittleEndian.PutUint32(v.renderBuf[off+i*4:], v.borderRGBA)
	}
}

// FetchPhase gestisce una fase della pipeline fetch 8-T-state.
// phase: hcT & 7 (0..7); b: hcT >> 3 (blocco corrente, 0..16).
//
// Finestra di fetch (design.md §5.3): hcT = 0..127 (b = 0..15) genera i
// fetch di fase 3..6; la coda hcT = 128..131 (b = 16) completa la colonna
// 31 senza fetch; hcT >= 132 non fa nulla.
//
// Emissione pixel (§5.3, tabella phase 0..7):
//   - b == 0, phase 0..3: bordo SX (scritto da EmitBorder), nessuna
//     emissione
//   - b > 0, phase 0: carica shiftReg = bitmapLatch e outputAttr =
//     attrLatch (colonna 2*b-1, latch del blocco b-1) ed emette px 0,1
//   - b > 0, phase 1..3: shift <<2 ed emette px 2,3 / 4,5 / 6,7
//   - phase 4 (anche b == 0): fetch Attr(2*b), carica shiftReg e
//     outputAttr (colonna 2*b) ed emette px 0,1 SENZA shift
//   - phase 5..7: shift <<2 ed emette px 2,3 / 4,5 / 6,7
//   - coda b == 16: hcT=128 (phase 0) carica la colonna 31 ed emette
//     px 0,1; hcT 129..131 (phase 1..3) shifta ed emette px 2..7
//
// I pixel emessi sono sempre i bit 7,6 dello shift register.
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
			v.bitmapLatch = v.memory.ReadBitmap(vc, col0)
			v.fetchCount++
			v.bitmapFetches++

		case 4:
			// Fetch attribute colonna 2*b — bus mostra il byte fetchato.
			v.attrLatch = v.memory.ReadAttribute(vc, col0)
			v.fetchCount++
			v.attrFetches++

		case 5:
			// Fetch bitmap colonna 2*b+1 — alimenta la pipeline della
			// colonna dispari nel blocco successivo.
			v.bitmapLatch = v.memory.ReadBitmap(vc, col1)
			v.fetchCount++
			v.bitmapFetches++

		case 6:
			// Fetch attribute colonna 2*b+1.
			v.attrLatch = v.memory.ReadAttribute(vc, col1)
			v.fetchCount++
			v.attrFetches++

		default:
			// Phase 0, 1, 2, 7: bus DRAM libero — nessun fetch.
		}
	}

	// --- Caricamento shift register e emissione pixel ----------------
	// Schedule §5.3:
	//   - phase 0..3: colonna dispari 2*b-1 (latch del blocco b-1); nel
	//     blocco b == 0 queste phase sono bordo SX (EmitBorder).
	//   - phase 4..7: colonna pari 2*b (bitmap phase 3, attr phase 4).
	//   - coda b == 16: phase 0..3 emettono la colonna 31, poi bordo.
	// Al caricamento si emettono i bit 7,6; ogni shift <<2 porta la coppia
	// successiva in posizione 7,6. pair = numero di shift dal caricamento.
	var col int
	pair := int(phase & 3)
	if phase < 4 {
		if b == 0 {
			return // bordo SX
		}
		col = int(b)*2 - 1 // b == 16 => colonna 31
	} else {
		if b == 16 {
			return // coda conclusa: bordo DX
		}
		col = int(b) * 2
	}
	if pair == 0 {
		v.shiftReg = v.bitmapLatch
		v.outputAttr = v.attrLatch
	} else {
		v.shiftReg <<= 2
	}
	v.emitPixel(col, pair*2, (v.shiftReg>>7)&1, v.outputAttr)
	v.emitPixel(col, pair*2+1, (v.shiftReg>>6)&1, v.outputAttr)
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

	// Colore dalla LUT statica: bit 0 = paper, bit 1 = ink.
	idx := paper
	if bits != 0 {
		idx = ink
	}
	color := zxPalette[idx|bright<<3]

	// Scrivi nel buffer: ogni pixel logico occupa scale px fisici, ciascuno
	// RGBA (4 byte). L'offset include il bordo sinistro (48 px logici,
	// design.md §5.2).
	base := (leftBorderPx + col*8 + px) * scale * 4
	for s := 0; s < scale; s++ {
		binary.LittleEndian.PutUint32(v.renderBuf[base+s*4:], color)
	}
}

// GetFloatingBus restituisce il byte del FloatingBus corrente per il T-state
// corrente della riga. hcT: T-state orizzontale corrente; phase: hcT & 7.
//
// Il bus mostra il byte VRAM appena fetchato solo nella finestra di fetch
// delle righe attive (vc 0..191, hcT 0..127, phase 3..6); in coda
// (hcT 128..131), bordo, HSync e sulle righe di bordo/VBlank il bus è 0xFF
// anche se i latch trattengono ancora gli ultimi byte (design.md §5.3).
func (v *VideoUnit) GetFloatingBus(hcT uint16, phase uint16) uint8 {
	if hcT >= 128 || v.timing.vc >= visibleLines {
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
	v.fetchCount = 0
	v.attrFetches = 0
	v.bitmapFetches = 0
	v.SetBorderColor(0)
	v.flashActive = false
	v.UpdateLine(v.timing.vc)
	// Reset del render buffer: viene riempito T-state per T-state (bordo
	// via EmitBorder, area attiva via FetchPhase).
	for i := range v.renderBuf {
		v.renderBuf[i] = 0
	}
}

func (v *VideoUnit) SetFlashActive(value bool) {
	v.flashActive = value
}

func (v *VideoUnit) SetBorderColor(value uint8) {
	v.borderColor = value & 0x07
	v.borderRGBA = zxPalette[v.borderColor]
}

// CommitLine pusha il render buffer accumulato nel display buffer alla riga
// corrente. Chiamata una volta per scanline dal T-state machine al termine di
// hcT = commitHC (155), quando il bordo DX è completo (design.md §5.2); il
// bordo SX della riga successiva viene poi scritto a hcT 204..223.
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
	v.display.SetArray(offset, v.renderBuf[:], lineBytes)
}

// GetFetchStats restituisce le statistiche di fetch (per debug/test).
func (v *VideoUnit) GetFetchStats() (fetches, attrFetches, bitmapFetches int) {
	return v.fetchCount, v.attrFetches, v.bitmapFetches
}
