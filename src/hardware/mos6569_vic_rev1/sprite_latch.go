package mos6569

const (
	LatchCount  = 2
	LatchOffset = 8
	LatchIndex0 = 0
	LatchIndex1 = 1 * LatchOffset
)

// Latched sprite data (the three bytes fetched by the sprite DMA for the line).
// Color, multicolor, expansion, priority and X are NOT latched: they are read
// from the registers while the pixels are generated, as on the real chip.
const (
	latchData0 = iota
	latchData1
	latchData2
)

var _spriteLatchZero = make([]int, (LatchCount*LatchOffset)+1)

// SpriteLatch stores latched sprite data bytes and tracks the active latch position for rendering.
type SpriteLatch struct {
	data       []int
	latchIndex int
}

// NewSpriteLatch creates a SpriteLatch with zeroed storage and the initial latch index.
func NewSpriteLatch() *SpriteLatch {
	return &SpriteLatch{
		data:       make([]int, len(_spriteLatchZero)),
		latchIndex: LatchIndex0,
	}
}

// Reset sets the latch index to the initial position and clears all latch data.
func (l *SpriteLatch) Reset() {
	l.latchIndex = LatchIndex0
	copy(l.data, _spriteLatchZero)
}

// Clear zeroes the three latched data bytes at idx.
func (l *SpriteLatch) Clear(idx int) {
	l.data[idx+latchData0] = 0
	l.data[idx+latchData1] = 0
	l.data[idx+latchData2] = 0
}

// SetIndex sets the current latch index.
func (l *SpriteLatch) SetIndex(index int) {
	l.latchIndex = index
}

// SetData stores data at the current latch index offset by bNum.
func (l *SpriteLatch) SetData(bNum int, data uint8) {
	l.data[l.latchIndex+bNum] = int(data)
}

// GetIndex returns the current latch index.
func (l *SpriteLatch) GetIndex() int {
	return l.latchIndex
}

// GetIndexData returns the latched 24-bit sprite data for the current latch index.
func (l *SpriteLatch) GetIndexData() uint32 {
	return l.GetData(l.latchIndex)
}

// GetData returns the latched 24-bit sprite data for latchIndex, aligned with the MSB at bit 31.
func (l *SpriteLatch) GetData(latchIndex int) uint32 {
	return uint32(l.data[latchIndex+latchData0])<<24 | uint32(l.data[latchIndex+latchData1])<<16 | uint32(l.data[latchIndex+latchData2])<<8
}
