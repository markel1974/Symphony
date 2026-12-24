package mos6569

// GraphicsColumn : the beam column whose pixels from graphicsTailPixel on
// are generated after the CPU access of the cycle, with the g-access data to
// load into the shift register at beam x loadX (column start + XSCROLL).
type GraphicsColumn struct {
	pending  bool
	colStart int  // beam x of the column
	load     bool // the data below have not been loaded yet
	loadX    int  // beam x of the load (column start + XSCROLL)
	gBuf     uint8
	vBuf     uint8
	cBuf     uint8
}

// NewGraphicsColumnTail creates and returns a new graphics column tail with no pending state.
func NewGraphicsColumnTail() *GraphicsColumn {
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

// Reset clears any pending graphics column tail.
func (t *GraphicsColumn) Reset() {
	t.pending = false
	t.load = false
}

// PendingAck reports whether a tail is pending and clears the pending state.
func (t *GraphicsColumn) PendingAck() bool {
	if !t.pending {
		return false
	}
	t.pending = false
	return true
}
