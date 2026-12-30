package mos6569

// SpriteColumn : the beam column of the cycle between its φ1 half (pixels
// 0-3, DrawColumn/StepHBlank/StepOffscreen) and its φ2 half (pixels 4-7,
// Phase2): its position, the cycle flags of the sprite DMA (VICE
// cycle_flags_pipe) and the X comparator values of the cycle. The comparators
// keep the X registers of the start of the cycle for the whole column: a CPU
// write to X is seen from the next cycle (comparing the current registers in
// φ2 breaks spritesplit/ss-xpos and spritex/testsuite).
type SpriteColumn struct {
	pending      bool
	x0, x1       int
	colStart     int
	xPos         [spritesNumber]int
	vc           uint16
	inDisplay    bool
	dmaPtr       uint8
	dmaData      uint8
	displayCheck bool // the display check (cycle 58) happened in this cycle
}

// NewSpriteColumn creates and returns a new SpriteColumn with default state.
func NewSpriteColumn() *SpriteColumn {
	return &SpriteColumn{}
}

func (t *SpriteColumn) Update(x0, x1, head int, xPos *[spritesNumber]int, vc uint16, inDisplay bool, dmaPtr, dmaData uint8, displayCheck bool) {
	t.pending = true
	t.x0 = head
	t.x1 = x1
	t.colStart = x0
	//TODO BETTER IMPLEMENTATION
	t.xPos = *xPos
	t.vc = vc
	t.inDisplay = inDisplay
	t.dmaPtr = dmaPtr
	t.dmaData = dmaData
	t.displayCheck = displayCheck
}

// PendingAck reports whether a column is waiting for its φ2 half and clears
// the state.
func (t *SpriteColumn) PendingAck() bool {
	if !t.pending {
		return false
	}
	t.pending = false
	return true
}

func (t *SpriteColumn) GetColStart() int {
	return t.colStart
}
