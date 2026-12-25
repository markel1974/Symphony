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
func finalizeSequencerRing(data []*SequencerData, borderFirstCycle uint8) {
	last := len(data) - 1
	for idx := 0; idx < len(data); idx++ {
		data[idx].cycleBorder = 0xff
		data[idx].cycle = uint8(idx) + 1
		if data[idx].cycle >= borderFirstCycle {
			data[idx].cycleBorder = data[idx].cycle - borderFirstCycle
		}
		if idx == last {
			data[idx].next = data[0]
		} else {
			data[idx].next = data[idx+1]
		}
	}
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

	seq := &Sequencer{
		lineWidth:          palWidth,
		height:             palHeight,
		totalRasters:       palTotalRasters,
		firstDisplayedLine: 16,
		lastDisplayedLine:  287,
		firstDmaLine:       48,
		lastDmaLine:        247,
		row25YStart:        51,
		row25YStop:         251,
		rasterYMax:         palTotalRasters - 1,
		displaySize:        (palWidth + 64) * palHeight,
		borderFirstCycle:   13,
	}
	seq.prepare()
	seq.phi1 = NewSequencerPhi1Pal(vic, seq.borderFirstCycle)
	seq.phi2 = NewSequencerPhi2Pal(vic, seq.borderFirstCycle)
	return seq
}

// NewSequencerNtsc initializes the synchronized NTSC (65 cycles/line) φ1 and φ2 video timing sequencers.
func NewSequencerNtsc(vic *VIC) *Sequencer {
	const ntscWidth = 384
	const ntscHeight = 240
	const ntscTotalRasters = 263

	seq := &Sequencer{
		lineWidth:          ntscWidth,
		height:             ntscHeight,
		totalRasters:       ntscTotalRasters,
		firstDisplayedLine: 13,
		lastDisplayedLine:  261,
		firstDmaLine:       48,
		lastDmaLine:        247,
		row25YStart:        51,
		row25YStop:         251,
		rasterYMax:         ntscTotalRasters - 1,
		displaySize:        (ntscWidth + 64) * ntscHeight,
		borderFirstCycle:   15,
	}
	seq.prepare()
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

// prepare computes the 24-row vertical border comparison coordinates.
func (seq *Sequencer) prepare() {
	seq.row24YStart = seq.row25YStart + 4
	seq.row24YStop = seq.row25YStop - 4
}

// drawColumnBackground generates the φ1 half of the beam column of this
// cycle: background, then sprites, then border (φ2: SequencerPhi2).
//
//go:nosplit
func (vic *VIC) drawColumnBackground() {
	x0 := vic.graphics.offset()
	vic.beam.BeginColumn(x0)
	vic.graphics.DrawBackground()
	vc, da := vic.graphics.GetDisplayAccess()
	vic.sprites.DrawColumn(vc, da, x0)
	vic.borders.DrawColumn()
}

// drawColumnDisplay generates the φ1 half of the beam column of this cycle:
// graphics (background when the vertical border inhibited the g-access,
// foreground otherwise), then sprites, then border (φ2: SequencerPhi2).
//
//go:nosplit
func (vic *VIC) drawColumnDisplay() {
	x0 := vic.graphics.offset()
	vic.beam.BeginColumn(x0)
	if vic.graphics.InhibitGraphics() {
		vic.graphics.DrawBackground()
	} else {
		vic.graphics.DrawForeground()
	}
	vc, da := vic.graphics.GetDisplayAccess()
	vic.sprites.DrawColumn(vc, da, x0)
	vic.borders.DrawColumn()
}

// lightPenTick samples the light-pen input pin and, when a trigger is pending,
// latches the beam position.
//
//go:nosplit
func (vic *VIC) lightPenTick() {
	vic.LightPenTrigger()
	if vic.lightPen.frameStart {
		// vicii_cycle_start_of_frame(): the trigger is cleared and, while the
		// pen is held down, a retrigger fires with the beam at the left edge.
		vic.lightPen.frameStart = false
		vic.lightPen.TriggerClear()
		if vic.lightPenState() != 0 {
			vic.lightPen.SetXExtraBits(vic.lightPen.ColorLatency())
			vic.lightPen.Trigger(true, 0xd1, 0, false)
		}
		return
	}
	if vic.lightPen.TriggerPending(vic.socketCycle()) {
		skipLastLine := vic.rasterY == vic.rasterYMax
		y := vic.rasterY
		if vic.currPhi1.cycle == 1 && !skipLastLine {
			y++
		}
		vic.lightPen.Trigger(false, uint16(vic.rasterX)/2, y, skipLastLine)
	}
}
