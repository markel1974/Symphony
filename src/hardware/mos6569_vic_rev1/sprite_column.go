package mos6569

// SpriteColumn holds the beam column of the cycle between its φ1 half (pixels
// 0-3, DrawColumn/StepHBlank/StepOffscreen) and its φ2 half (pixels 4-7,
// Phase2): its position, the cycle flags of the sprite DMA (VICE
// cycle_flags_pipe), and the X comparator matches of the cycle. The comparators
// keep the X registers of the start of the cycle for the whole column: a CPU
// write to X is seen from the next cycle (comparing the current registers in
// φ2 breaks spritesplit/ss-xpos and spritex/testsuite).
type SpriteColumn struct {
	pending       bool
	x0, x1        int
	colStart      int
	xPos          [spritesNumber]int
	xMatch        uint8 // bitmask of sprites whose X comparator position falls within [colStart, colStart+8)
	vc            uint16
	dmaPtr        uint8
	dmaData       uint8
	displayCheck  bool // the display check (cycle 58) happened in this cycle
	displayAccess bool
}

// NewSpriteColumn creates and returns a new SpriteColumn with default state.
func NewSpriteColumn() *SpriteColumn {
	return &SpriteColumn{}
}

// Update records the φ2 continuation parameters for the current 8-pixel column.
// xPos entries for matching sprites (xMatch) are written directly in place prior to Update.
//
//go:nosplit
func (t *SpriteColumn) Update(x0, x1, head int, xMatch uint8, vc uint16, dmaPtr, dmaData uint8, displayCheck bool, displayAccess bool) {
	t.pending = true
	t.x0 = head
	t.x1 = x1
	t.colStart = x0
	t.xMatch = xMatch
	t.vc = vc
	t.dmaPtr = dmaPtr
	t.dmaData = dmaData
	t.displayCheck = displayCheck
	t.displayAccess = displayAccess
}

// PendingAck reports whether a column is waiting for its φ2 half and clears
// the state.
//
//go:nosplit
func (t *SpriteColumn) PendingAck() bool {
	if !t.pending {
		return false
	}
	t.pending = false
	return true
}

// GetColStart returns the starting X coordinate of the 8-pixel column.
//
//go:nosplit
func (t *SpriteColumn) GetColStart() int {
	return t.colStart
}
