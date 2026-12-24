package mos6569

// SpriteShiftRegister is the sprite shift register (VICE vicii-draw-cycle.c,
// draw_sprites): it outputs the 24 bits given to LoadData, one pixel per beam
// pixel. It does not know where the data come from (Sprite loads it from its
// SpriteLatch during the sprite DMA).
//
// A pixel is loaded into the pixel register when the X-expansion flip-flop is
// set (a multicolor bit pair only when the multicolor flip-flop is set too),
// the register shifts when the X-expansion flip-flop is set, and the
// flip-flop toggles with X expansion or stays set without it. So changing
// $D01C/$D01D in the middle of a sprite continues from the current bit
// (spritesplit). The register shifts zeros in: the sprite has nothing more to
// output when both the register and the pixel register are empty (an
// unaligned last multicolor pair is held one more pixel by the pixel
// register, two with X expansion).
type SpriteShiftRegister struct {
	data    uint32 // the 24 bits being output, MSB at bit 31
	expFlop bool   // X-expansion flip-flop: the register shifts only when it is set
	mcFlop  bool   // multicolor flip-flop: a bit pair is loaded only when it is set
	pixel   uint8  // pixel register: 0 transparent, 1 $D025, 2 sprite color, 3 $D026
}

// NewShiftRegister creates an empty sprite shift register.
func NewShiftRegister() *SpriteShiftRegister {
	return &SpriteShiftRegister{}
}

// Reset clears the shift register state.
func (r *SpriteShiftRegister) Reset() {
	r.data = 0
	r.expFlop = false
	r.mcFlop = false
	r.pixel = 0
}

// Start sets both flip-flops when the X comparator matches.
func (r *SpriteShiftRegister) Start() {
	r.expFlop = true
	r.mcFlop = true
}

// LoadData takes data (24 bits, MSB at bit 31) as the data being output.
func (r *SpriteShiftRegister) LoadData(data uint32) {
	r.data = data
}

// Empty reports whether the register and the pixel register are both empty.
func (r *SpriteShiftRegister) Empty() bool {
	return r.data == 0 && r.pixel == 0
}

// Pixel returns the pixel register (output while the register is halted).
func (r *SpriteShiftRegister) Pixel() uint8 {
	return r.pixel
}

// ClearMultiColorFlop resets the multicolor flip-flop: on the 6569 this
// happens when the sprite's $D01C bit toggles (latched at pixel 7 of a cycle).
func (r *SpriteShiftRegister) ClearMultiColorFlop() {
	r.mcFlop = false
}

// Step generates one pixel with the multicolor/expansion bits latched for it
// and returns the pixel register (0: transparent, 1: $D025, 2: sprite color,
// 3: $D026).
func (r *SpriteShiftRegister) Step(multiColor, expanded bool) uint8 {
	if r.expFlop {
		if multiColor {
			if r.mcFlop {
				r.pixel = uint8(r.data>>30) & 3
			}
			r.mcFlop = !r.mcFlop
		} else {
			r.pixel = uint8(r.data>>31) << 1
		}
		r.data <<= 1
	}
	if expanded {
		r.expFlop = !r.expFlop
	} else {
		r.expFlop = true
	}
	return r.pixel
}
