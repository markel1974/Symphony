package mos6569

// GraphicsColumn : the beam column of the cycle between its φ1 half (pixels
// 0-3) and its φ2 half (pixels 4-7, from phase2Pixel, after the CPU access):
// its position and the g-access data (gBuf/vBuf/cBuf) waiting to be loaded
// into the shift register at beam x loadX (column start + XSCROLL).
type GraphicsColumn struct {
	pending  bool
	colStart int  // beam x of the column
	load     bool // the data below have not been loaded yet
	loadX    int  // beam x of the load (column start + XSCROLL)
	gBuf     uint8
	vBuf     uint8
	cBuf     uint8
}

// NewGraphicsColumn creates a GraphicsColumn with no column in progress.
func NewGraphicsColumn() *GraphicsColumn {
	return &GraphicsColumn{}
}

// Update starts the column at colStart with the data to load at loadX.
func (t *GraphicsColumn) Update(colStart, loadX int, gBuf, vBuf, cBuf uint8) {
	t.pending = true
	t.colStart = colStart
	t.load = true
	t.loadX = loadX
	t.gBuf = gBuf
	t.vBuf = vBuf
	t.cBuf = cBuf
}

// UpdateDrain starts a drain column at colStart without reloading vBuf/cBuf.
func (t *GraphicsColumn) UpdateDrain(colStart int) {
	t.pending = true
	t.colStart = colStart
	t.load = false
}

// Reset clears the column in progress.
func (t *GraphicsColumn) Reset() {
	t.pending = false
	t.load = false
}

// PendingAck reports whether a column is waiting for its φ2 half and clears
// the state.
func (t *GraphicsColumn) PendingAck() bool {
	if !t.pending {
		return false
	}
	t.pending = false
	return true
}

// GetColStart returns the beam x coordinate of the column in progress.
func (t *GraphicsColumn) GetColStart() int {
	return t.colStart
}
