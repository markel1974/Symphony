package mos6569

// The three bytes fetched by the sprite DMA for the line. Color, multicolor,
// expansion, priority and X are NOT latched: they are read from the registers
// while the pixels are generated, as on the real chip.
const (
	latchData0 = iota
	latchData1
	latchData2
	latchSize
	// latchMask keeps a latch byte index within the fixed-size array so the
	// compiler elides the bounds checks.
	latchMask = latchSize - 1
)

// SpriteLatch is the set of sprite data registers written by the sprite DMA
// (the three s-accesses of the line). The sprite shift register is loaded
// from it in the cycle of the second and third s-access.
type SpriteLatch struct {
	data [latchSize]int
}

// NewSpriteLatch creates a SpriteLatch with zeroed registers.
func NewSpriteLatch() *SpriteLatch {
	return &SpriteLatch{}
}

// Reset clears the registers.
func (l *SpriteLatch) Reset() {
	for i := range l.data {
		l.data[i] = 0
	}
}

// SetData stores the byte of s-access bNum (0-2).
func (l *SpriteLatch) SetData(bNum uint8, data uint8) {
	l.data[bNum&latchMask] = int(data)
}

// GetData returns the 24 bits of the registers, aligned with the MSB at bit 31:
// the first fetched byte carries the MSB of the shift register.
func (l *SpriteLatch) GetData() uint32 {
	return uint32(l.data[latchData0])<<24 | uint32(l.data[latchData1])<<16 | uint32(l.data[latchData2])<<8
}
