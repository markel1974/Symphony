package mos6569

// GraphicsModeLatch : the display mode bits as seen by the pixel generator
// (6569, draw_graphics8 with color_latency): MCM and the rising edges of
// ECM/BMM are latched before pixel 4 of a cycle, the falling edges of ECM/BMM
// before pixel 6; before pixel 7, if MCM has just risen the multicolor
// flip-flop of the shift register is cleared, and the delayed MCM (mcmDelayed,
// which decides multicolor or hires pixels) takes the new value. Bits as in
// displayMode: bit 0 MCM, bit 1 BMM, bit 2 ECM.
type GraphicsModeLatch struct {
	ecmBmm     uint8 // bits 1-2
	mcm        uint8 // bit 0
	mcmDelayed uint8 // bit 0
}

// NewGraphicsModeLatch creates a graphics mode latch with all mode bits cleared.
func NewGraphicsModeLatch() *GraphicsModeLatch {
	return &GraphicsModeLatch{}
}

// Pixel4 latches MCM and the rising edges of ECM/BMM.
func (m *GraphicsModeLatch) Pixel4(mode uint8) {
	m.mcm = mode & 1
	m.ecmBmm |= mode & 6
}

// Pixel5 latches the falling edge of BMM ($D011 bit 5).
func (m *GraphicsModeLatch) Pixel5(mode uint8) {
	m.ecmBmm &= (mode & 2) | 4
}

// Pixel6 latches the falling edge of ECM ($D011 bit 6).
func (m *GraphicsModeLatch) Pixel6(mode uint8) {
	m.ecmBmm &= (mode & 4) | 2
}

// Pixel7 updates the delayed MCM; it reports whether MCM has just risen
// (the multicolor flip-flop must be cleared).
func (m *GraphicsModeLatch) Pixel7() bool {
	rose := m.mcm != 0 && m.mcmDelayed == 0
	m.mcmDelayed = m.mcm
	return rose
}

// Cycle applies the latches of a whole cycle at once (columns drawn
// without the pixel generator).
func (m *GraphicsModeLatch) Cycle(mode uint8) bool {
	m.Pixel4(mode)
	m.Pixel5(mode)
	m.Pixel6(mode)
	return m.Pixel7()
}

// ColorMode returns the mode used to select the pixel colors.
func (m *GraphicsModeLatch) ColorMode() uint8 {
	return m.ecmBmm | m.mcm
}
