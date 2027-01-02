package mos6569

const drawLoopCycles = 36 // drawLoopCycles defines the number of iterations for the main display loop in video cycle data processing.

// SequencerData represents a chainable unit in a sequencer containing a function, a next node, and cycle information.
type SequencerData struct {
	fn          func()
	next        *SequencerData
	cycle       uint8
	cycleBorder uint8
}

// NewSequencerData creates and returns a new instance of SequencerData with the provided function initialized.
func NewSequencerData(fn func()) *SequencerData {
	return &SequencerData{fn: fn}
}

// finalizeSequencerRing links nodes into a circular ring and pre-calculates 1-based cycle and border column indices.
func finalizeSequencerRing(data []*SequencerData, first *SequencerData, borderFirstCycle uint8) {
	first.cycleBorder = 0xff
	first.cycle = 1
	if 1 >= borderFirstCycle {
		first.cycleBorder = 1 - borderFirstCycle
	}
	prev := first
	for idx := 1; idx < len(data); idx++ {
		seq := data[idx]
		prev.next = seq
		seq.next = first
		seq.cycleBorder = 0xff
		seq.cycle = uint8(idx) + 1
		if seq.cycle >= borderFirstCycle {
			seq.cycleBorder = seq.cycle - borderFirstCycle
		}
		prev = seq
	}
	prev.next = first
}

// Sequencer coordinates the complementary φ1 and φ2 cycle sequencers and holds raster timing geometry.
type Sequencer struct {
	lineWidth          int
	height             int
	totalRasters       uint16 // Total number of raster lines
	firstDisplayedLine uint16 // First displayed line
	lastDisplayedLine  uint16 // Last displayed line
	firstDmaLine       uint16 // First possible line for Bad Lines
	lastDmaLine        uint16 // Last possible line for Bad Lines
	row25YStart        uint16 // Display window coordinates
	row25YStop         uint16
	row24YStart        uint16
	row24YStop         uint16
	rasterYMax         uint16
	displaySize        int
	borderFirstCycle   uint8
	phi1               *SequencerPhi1
	phi2               *SequencerPhi2
}

// NewSequencerPal initializes the synchronized PAL (63 cycles/line) φ1 and φ2 video timing sequencers.
func NewSequencerPal(vic *VIC) *Sequencer {
	const palWidth = 384
	const palHeight = 272
	const palTotalRasters = 312
	const palFirstDisplayedLine = 16
	const palLastDisplayedLine = 287
	const palBorderFirstCycle = 13
	const palFirstDmaLine = 48
	const palLastDmaLine = 247
	const palRow25YStart = 51
	const palRow25YStop = 251
	seq := &Sequencer{
		lineWidth:          palWidth,
		height:             palHeight,
		totalRasters:       palTotalRasters,
		firstDisplayedLine: palFirstDisplayedLine,
		lastDisplayedLine:  palLastDisplayedLine,
		firstDmaLine:       palFirstDmaLine,
		lastDmaLine:        palLastDmaLine,
		row25YStart:        palRow25YStart,
		row25YStop:         palRow25YStop,
		row24YStart:        palRow25YStart + 4,
		row24YStop:         palRow25YStop - 4,
		rasterYMax:         palTotalRasters - 1,
		displaySize:        (palWidth + 64) * palHeight,
		borderFirstCycle:   palBorderFirstCycle,
	}
	seq.phi1 = NewSequencerPhi1Pal(vic, seq.borderFirstCycle)
	seq.phi2 = NewSequencerPhi2Pal(vic, seq.borderFirstCycle)
	return seq
}

// NewSequencerNtsc initializes the synchronized NTSC (65 cycles/line) φ1 and φ2 video timing sequencers.
func NewSequencerNtsc(vic *VIC) *Sequencer {
	const ntscWidth = 384
	const ntscHeight = 240
	const ntscTotalRasters = 263
	const ntscFirstDisplayedLine = 13
	const ntscLastDisplayedLine = 261
	const ntscBorderFirstCycle = 15
	const ntscFirstDmaLine = 48
	const ntscLastDmaLine = 247
	const ntscRow25YStart = 51
	const ntscRow25YStop = 251
	seq := &Sequencer{
		lineWidth:          ntscWidth,
		height:             ntscHeight,
		totalRasters:       ntscTotalRasters,
		firstDisplayedLine: ntscFirstDisplayedLine,
		lastDisplayedLine:  ntscLastDisplayedLine,
		firstDmaLine:       ntscFirstDmaLine,
		lastDmaLine:        ntscLastDmaLine,
		row25YStart:        ntscRow25YStart,
		row25YStop:         ntscRow25YStop,
		row24YStart:        ntscRow25YStart + 4,
		row24YStop:         ntscRow25YStop - 4,
		rasterYMax:         ntscTotalRasters - 1,
		displaySize:        (ntscWidth + 64) * ntscHeight,
		borderFirstCycle:   ntscBorderFirstCycle,
	}
	seq.phi1 = NewSequencerPhi1Ntsc(vic, seq.borderFirstCycle)
	seq.phi2 = NewSequencerPhi2Ntsc(vic, seq.borderFirstCycle)
	return seq
}

// Phi1 returns the φ1 sequencer instance.
func (seq *Sequencer) Phi1() *SequencerPhi1 {
	return seq.phi1
}

// Phi2 returns the φ2 sequencer instance.
func (seq *Sequencer) Phi2() *SequencerPhi2 {
	return seq.phi2
}

// StartPhi1 returns the initial φ1 sequencer entry (cycle 1).
func (seq *Sequencer) StartPhi1() *SequencerData {
	return seq.phi1.Start()
}

// StartPhi2 returns the initial φ2 sequencer entry (power-on bootstrap node leading into cycle 1 φ2).
func (seq *Sequencer) StartPhi2() *SequencerData {
	return seq.phi2.Start()
}

// GetRasterYMax returns the maximum Y-coordinate value of the raster as uint16.
func (seq *Sequencer) GetRasterYMax() uint16 {
	return seq.rasterYMax
}

// GetSpriteXLimit returns the number of beam positions of a line (8 per
// cycle, at most 512): a sprite X at or beyond it is never matched by the X
// comparator (PAL: X 504..511 is never displayed).
func (seq *Sequencer) GetSpriteXLimit() int {
	return min(seq.phi1.Len()*8, 512)
}

// GetLineWidth returns the width of the Sequencer instance.
func (seq *Sequencer) GetLineWidth() int {
	return seq.lineWidth
}

// GetFirstDmaLine retrieves the first DMA line of the Sequencer.
func (seq *Sequencer) GetFirstDmaLine() uint16 {
	return seq.firstDmaLine
}

// GetLastDmaLine retrieves the last DMA line value stored in the Sequencer instance.
func (seq *Sequencer) GetLastDmaLine() uint16 {
	return seq.lastDmaLine
}

// GetRow24YStart returns the starting Y-coordinate value for row 24.
func (seq *Sequencer) GetRow24YStart() uint16 {
	return seq.row24YStart
}

// GetRow24YStop retrieves the value of the row24YStop property from the Sequencer.
func (seq *Sequencer) GetRow24YStop() uint16 {
	return seq.row24YStop
}

// GetRow25YStart returns the Y-axis starting position for row 25 within the sequencer.
func (seq *Sequencer) GetRow25YStart() uint16 {
	return seq.row25YStart
}

// GetRow25YStop retrieves the value of row25YStop from the Sequencer instance.
func (seq *Sequencer) GetRow25YStop() uint16 {
	return seq.row25YStop
}

// GetFirstDisplayedLine retrieves the first raster line that is displayed on the screen from the Sequencer instance.
func (seq *Sequencer) GetFirstDisplayedLine() uint16 {
	return seq.firstDisplayedLine
}

// GetLastDisplayedLine retrieves the last displayed raster line value from the Sequencer instance.
func (seq *Sequencer) GetLastDisplayedLine() uint16 {
	return seq.lastDisplayedLine
}
