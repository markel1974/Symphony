package ferranti_ula_rev1

import (
	"encoding/binary"
	"github.com/markel1974/symphony/src/kernel/component"

	"github.com/markel1974/symphony/src/references"
)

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
	*component.BaseComponent
	reflect *VideoUnitReflect
	memory  *MemoryUnit
	timing  *TimingUnit
	display references.IDisplayBuffer

	// Latch correnti per il fetch
	bitmapLatch uint8 // symphony:export bitmapLatch is the current bitmap byte (bit 7 = leftmost pixel).
	attrLatch   uint8 // symphony:export attrLatch is the current attribute byte.
	shiftReg    uint8 // symphony:export shiftReg is the pixel output shift register.
	outputAttr  uint8 // symphony:export readonly outputAttr is the attribute of the column being output (inkRGBA/paperRGBA derive from it).

	// Colori della colonna in uscita, risolti da outputAttr (ink/paper,
	// bright, flash) una volta al caricamento dello shift register: ogni
	// pixel sceglie solo fra i due.
	inkRGBA   uint32 // symphony:export readonly inkRGBA is the ink colour of the output column, resolved from outputAttr.
	paperRGBA uint32 // symphony:export readonly paperRGBA is the paper colour of the output column, resolved from outputAttr.
	// EmitBorder, area attiva via FetchPhase).
	//
	// Layout: scanlinePx = 352 px logici (48 bordo SX + 256 attivi + 48
	// bordo DX), RGBA 4 byte per px, scale px per px logico.
	renderBuf   [lineBytes]uint8 // symphony:export readonly renderBuf is the RGBA buffer of the scanline being rendered, rewritten every T-state.
	borderColor uint8            // symphony:export borderColor is the 3-bit border colour.
	borderRGBA  uint32           // symphony:export readonly borderRGBA is zxPalette[borderColor], precomputed by SetBorderColor.
	flashActive bool             // symphony:export readonly flashActive is the flash phase, taken from the field counter at every new frame.

	// borderRow punta alla tabella borderX della riga corrente (paper o
	// bordo), aggiornata a ogni avanzamento di vc (UpdateLine).
	borderRow *[hcMax]int16
}

// NewVideoUnit istanzia una nuova unità video.
func NewVideoUnit(parent references.IComponent, factory references.IComponentFactory, label string, instance int, memory *MemoryUnit, timing *TimingUnit, display references.IDisplayBuffer) *VideoUnit {
	v := &VideoUnit{
		BaseComponent: component.NewBaseComponent(),
		memory:        memory,
		timing:        timing,
		display:       display,
		bitmapLatch:   0xFF,
		attrLatch:     0xFF,
		shiftReg:      0xFF,
		outputAttr:    0xFF,
		borderRGBA:    zxPalette[0],
	}
	v.BaseComponent.Register(factory, parent, "video", instance, v, references.IdInternalComponent(label, instance, "VideoUnit"))
	v.reflect = NewVideoUnitReflect(v)
	v.UpdateLine()
	return v
}

func (v *VideoUnit) Setup() error {
	return nil
}

// Connect establishes runtime connections (none: the ULA wires the unit).
func (v *VideoUnit) Connect() error {
	return nil
}

// Internal reports that the unit is an internal block of the ULA.
func (v *VideoUnit) Internal() bool {
	return true
}

// EmulationRequired returns false: the ULA drives the unit every T-state.
func (v *VideoUnit) EmulationRequired() bool {
	return false
}

// Emulate does nothing (see EmulationRequired).
func (v *VideoUnit) Emulate() {
}

// IsVisibleLine reports whether the current scanline is a paper line.
func (v *VideoUnit) IsVisibleLine() bool {
	return v.timing.GetVC() < visibleLines
}

// UpdateLine seleziona la tabella di emissione del bordo per la riga vc.
// Chiamata a ogni avanzamento di vc e al Reset.
func (v *VideoUnit) UpdateLine() {
	if v.IsVisibleLine() {
		v.borderRow = &_borderXPaper
	} else {
		v.borderRow = &_borderXBlank
	}
}

// BorderX restituisce il pixel logico (x nel render buffer) in cui il
// T-state corrente depone i suoi 2 pixel di bordo, oppure -1 se in questo
// T-state non c'è bordo da emettere (area paper, HBlank, righe non
// visualizzate).
func (v *VideoUnit) BorderX() int16 {
	return v.borderRow[v.timing.GetHCT()]
}

// EmitBorder depone i 2 pixel di bordo al pixel logico x (ottenuto da
// BorderX, x >= 0) con il colore corrente: un cambio di bordo a metà riga è
// visibile dal T-state successivo, come sul silicio.
func (v *VideoUnit) EmitBorder(x int16) {
	// Conversione ad array di dimensione fissa: un solo controllo dei
	// limiti per i 2 pixel (2*scale px fisici), poi indici costanti senza
	// controlli. PutUint32 diventa una singola store a 32 bit. Non tornare
	// allo slicing per scrittura (renderBuf[off+i*4:]): costa ~11% del frame.
	p := (*[2 * scale * 4]byte)(v.renderBuf[int(x)*scale*4:])
	c := v.borderRGBA
	for i := 0; i < 2*scale; i++ {
		binary.LittleEndian.PutUint32(p[i*4:], c)
	}
}

// FetchPhase esegue lo slot video del T-state corrente della pipeline
// fetch 8-T-state, leggendo la posizione dal timing: phase = hcT & 7
// (0..7), b = hcT >> 3 (blocco corrente).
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
func (v *VideoUnit) FetchPhase() {
	hcT := v.timing.GetHCT()
	phase, b := hcT&7, hcT>>3
	if b > 16 {
		return // oltre la finestra di fetch
	}

	// --- Fetch VRAM (solo b < 16, phase 3..6) ------------------------
	if b < 16 {
		switch phase {
		case 3:
			col0 := b * 2 // colonna pari del blocco
			v.bitmapLatch = v.memory.ReadBitmap(v.timing.GetVC(), col0)
		case 4:
			col0 := b * 2 // colonna pari del blocco
			v.attrLatch = v.memory.ReadAttribute(v.timing.GetVC(), col0)
		case 5:
			col1 := (b * 2) + 1 // colonna dispari del blocco
			v.bitmapLatch = v.memory.ReadBitmap(v.timing.GetVC(), col1)
		case 6:
			col1 := (b * 2) + 1 // colonna dispari del blocco
			v.attrLatch = v.memory.ReadAttribute(v.timing.GetVC(), col1)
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

	pair := int(phase & 3)
	if pair == 0 {
		v.loadShiftReg()
	} else {
		v.shiftReg <<= 2
	}
	v.emitPair(col, pair*2)
}

// loadShiftReg carica shift register e attributo di uscita dai latch e
// risolve i due colori della colonna: ink/paper scambiati se il bit flash
// è attivo nella fase corrente, bright come bit 3 dell'indice palette.
// flashActive cambia solo a inizio frame, mai a metà colonna.
func (v *VideoUnit) loadShiftReg() {
	v.shiftReg = v.bitmapLatch
	attr := v.attrLatch
	v.outputAttr = attr
	ink, paper := attr&0x07, (attr>>3)&0x07
	if attr&0x80 != 0 && v.flashActive {
		ink, paper = paper, ink
	}
	bright := (attr >> 3) & 0x08
	v.inkRGBA = zxPalette[ink|bright]
	v.paperRGBA = zxPalette[paper|bright]
}

// emitPair scrive nel render buffer i 2 pixel del T-state (bit 7,6 dello
// shift register: 1 = ink, 0 = paper) alle posizioni px, px+1 della
// colonna col. Ogni pixel logico occupa scale px fisici RGBA; l'offset
// include il bordo sinistro (48 px logici, design.md §5.2).
func (v *VideoUnit) emitPair(col, px int) {
	c0, c1 := v.paperRGBA, v.paperRGBA
	if v.shiftReg&0x80 != 0 {
		c0 = v.inkRGBA
	}
	if v.shiftReg&0x40 != 0 {
		c1 = v.inkRGBA
	}
	// Un solo controllo dei limiti per i 2 pixel (vedi EmitBorder).
	p := (*[2 * scale * 4]byte)(v.renderBuf[(leftBorderPx+col*8+px)*scale*4:])
	for s := 0; s < scale; s++ {
		binary.LittleEndian.PutUint32(p[s*4:], c0)
		binary.LittleEndian.PutUint32(p[(scale+s)*4:], c1)
	}
}

// GetFloatingBus restituisce il byte del FloatingBus nel T-state corrente,
// letto dal timing (phase = hcT & 7).
//
// Il bus mostra il byte VRAM appena fetchato solo nella finestra di fetch
// delle righe attive (vc 0..191, hcT 0..127, phase 3..6); in coda
// (hcT 128..131), bordo, HSync e sulle righe di bordo/VBlank il bus è 0xFF
// anche se i latch trattengono ancora gli ultimi byte (design.md §5.3).
func (v *VideoUnit) GetFloatingBus() uint8 {
	hcT := v.timing.GetHCT()
	if hcT >= 128 || !v.IsVisibleLine() {
		return 0xFF
	}
	switch hcT & 7 {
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
	v.SetBorderColor(0)
	v.flashActive = false
	v.UpdateLine()
	// Reset del render buffer: viene riempito T-state per T-state (bordo
	// via EmitBorder, area attiva via FetchPhase).
	for i := range v.renderBuf {
		v.renderBuf[i] = 0
	}
}

func (v *VideoUnit) NewFrame() {
	// FlashActive reports the flash phase driven by the field counter
	// (design.md §5.5: fc >> 4): fc 0..15 inactive, 16..31 active.
	v.flashActive = v.timing.GetFC()&flashPeriod != 0
}

func (v *VideoUnit) SetBorderColor(value uint8) {
	v.borderColor = value & 0x07
	v.borderRGBA = zxPalette[v.borderColor]
}

func (v *VideoUnit) CanCommitLine() bool {
	return v.timing.GetHCT() == commitHC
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
	offset := row * lineBytes
	v.display.SetArray(offset, v.renderBuf[:], lineBytes)
}
