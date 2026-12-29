package mos6569

// Color sources of a graphics pixel (VICE colors[] in draw_graphics).
const (
	gColB0C    = iota // 0: $D021
	gColB1C           // 1: $D022
	gColB2C           // 2: $D023
	gColB3C           // 3: $D024
	gColCBuf          // 4: color RAM nibble
	gColCBufMC        // 5: color RAM nibble, bits 0-2 (multicolor text)
	gColVBufL         // 6: video matrix byte, low nibble (hires bitmap "0")
	gColVBufH         // 7: video matrix byte, high nibble
	gColECM           // 8: ECM: background register selected by bits 6-7 of the character
	gColBlack         // 9: invalid modes
)

// _graphicsColors: color source of each pixel value (0-3) for every display
// mode (index: ECM<<2 | BMM<<1 | MCM).
var _graphicsColors = [displayModeSize][pixelValueSize]uint8{
	{gColB0C, gColB0C, gColCBuf, gColCBuf},       // text standard
	{gColB0C, gColB1C, gColB2C, gColCBufMC},      // text multicolor
	{gColVBufL, gColVBufL, gColVBufH, gColVBufH}, // bitmap standard
	{gColB0C, gColVBufH, gColVBufL, gColCBuf},    // bitmap multicolor
	{gColECM, gColECM, gColCBuf, gColCBuf},       // text ECM
	{gColBlack, gColBlack, gColBlack, gColBlack}, // invalid: ECM + MCM
	{gColBlack, gColBlack, gColBlack, gColBlack}, // invalid: ECM + BMM
	{gColBlack, gColBlack, gColBlack, gColBlack}, // invalid: ECM + BMM + MCM
}

// multiColorPixels reports whether the graphics pixels are multicolor (bit
// pairs) in displayMode: MCM with BMM, or MCM with bit 3 of the color nibble.
//
//go:nosplit
func multiColorPixels(displayMode uint8, cBuf uint8) bool {
	return displayMode&1 != 0 && (displayMode&2 != 0 || cBuf&8 != 0)
}

// GraphicsShiftRegister is the graphics pixel generator (VICE
// vicii-draw-cycle.c, draw_graphics): it outputs the 8 bits of the g-access
// one pixel per beam pixel, MSB first, together with the c-data latched with
// them (vBuf: video matrix byte, cBuf: color RAM nibble). In multicolor a bit
// pair is loaded into the pixel register only when the multicolor flip-flop is
// set (set at the load, toggled at every pixel), so a pair covers 2 pixels.
//
// The pixel value (0-3) selects the color through graphicsColors with the
// display mode: in hires the value is 0 or 3, as in VICE.
type GraphicsShiftRegister struct {
	gBuf   uint8 // graphics data being shifted out, MSB first
	vBuf   uint8 // video matrix byte latched with gBuf
	cBuf   uint8 // color RAM nibble latched with gBuf
	mcFlop bool  // multicolor flip-flop: a bit pair is loaded only when it is set
	pixel  uint8 // pixel register (0-3)
}

// NewGraphicsShiftRegister creates an empty graphics shift register.
func NewGraphicsShiftRegister() *GraphicsShiftRegister {
	return &GraphicsShiftRegister{}
}

// Reset clears the register.
func (r *GraphicsShiftRegister) Reset() {
	r.gBuf = 0
	r.vBuf = 0
	r.cBuf = 0
	r.mcFlop = false
	r.pixel = 0
}

// Load takes the graphics byte and its c-data (at the pixel equal to XSCROLL
// on the chip) and sets the multicolor flip-flop.
func (r *GraphicsShiftRegister) Load(gBuf, vBuf, cBuf uint8) {
	r.gBuf = gBuf
	r.vBuf = vBuf
	r.cBuf = cBuf
	r.mcFlop = true
}

// Step outputs one pixel: in multicolor the bit pair loaded when the
// multicolor flip-flop is set (held for the next pixel), in hires 3 for a set
// bit and 0 otherwise; then the register shifts and the flip-flop toggles.
func (r *GraphicsShiftRegister) Step(multiColor bool) uint8 {
	return r.StepPixel(multiColor, 3)
}

// StepPixel is Step with the value of a set hires bit (VICE: 3, or 2 while
// MCM is latched but its delayed copy is not yet set).
func (r *GraphicsShiftRegister) StepPixel(multiColor bool, hiresValue uint8) uint8 {
	if multiColor {
		if r.mcFlop {
			r.pixel = r.gBuf >> 6
		}
	} else if r.gBuf&0x80 != 0 {
		r.pixel = hiresValue
	} else {
		r.pixel = 0
	}
	r.gBuf <<= 1
	r.mcFlop = !r.mcFlop
	return r.pixel
}

// Empty reports whether the register and the pixel register are both empty:
// the register shifts zeros in, so from here on it outputs only 0 pixels.
func (r *GraphicsShiftRegister) Empty() bool {
	return r.gBuf == 0 && r.pixel == 0
}

// ClearMultiColorFlipFlop clears the multicolor flip-flop (MCM rising, pixel 7).
func (r *GraphicsShiftRegister) ClearMultiColorFlipFlop() {
	r.mcFlop = false
}

// VBuf returns the video matrix byte latched with the graphics data.
func (r *GraphicsShiftRegister) VBuf() uint8 {
	return r.vBuf
}

// CBuf returns the color RAM nibble latched with the graphics data.
func (r *GraphicsShiftRegister) CBuf() uint8 {
	return r.cBuf
}
