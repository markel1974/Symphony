package mos6569

// SpriteShiftRegister is the sprite shift register: it outputs the 24 bits loaded from the SpriteLatch, one pixel
// per beam pixel. A pixel is loaded when the X-expansion flip-flop is set (a
// multicolor bit pair only when the multicolor flip-flop is set too), the
// register shifts when the X-expansion flip-flop is set, and the flip-flop
// toggles with X expansion or stays set without it. So changing $D01C/$D01D
// in the middle of a sprite continues from the current bit (spritesplit).
type SpriteShiftRegister struct {
	latch    *SpriteLatch
	data     uint32 // the 24 bits being output, MSB at bit 31
	shifted  int    // bits already shifted out
	expFlop  bool   // X-expansion flip-flop: the register shifts only when it is set
	mcFlop   bool   // multicolor flip-flop: a bit pair is loaded only when it is set
	pixel    uint8  // pixel register: 0 transparent, 1 $D025, 2 sprite color, 3 $D026
	residual int    // pixels the pixel register still outputs after the last bit
}

// NewShiftRegister creates the shift register fed by latch.
func NewShiftRegister(latch *SpriteLatch) *SpriteShiftRegister {
	return &SpriteShiftRegister{latch: latch}
}

// Reset clears the shift register state.
func (r *SpriteShiftRegister) Reset() {
	r.data = 0
	r.shifted = 0
	r.expFlop = false
	r.mcFlop = false
	r.pixel = 0
	r.residual = 0
}

// Start arms the register when the X comparator matches: both flip-flops set,
// pixel register empty, no bit shifted out yet.
func (r *SpriteShiftRegister) Start() {
	r.shifted = 0
	r.expFlop = true
	r.mcFlop = true
	r.pixel = 0
	r.residual = 0
}

// Load takes the 24 bits of latch slot latchIndex as the data being output.
func (r *SpriteShiftRegister) Load(latchIndex int) {
	r.data = r.latch.GetData(latchIndex)
}

// LoadData takes data (24 bits, MSB at bit 31) as the data being output: the
// latch content saved earlier (SpriteLatch.GetData).
func (r *SpriteShiftRegister) LoadData(data uint32) {
	r.data = data
}

// Finished reports whether the 24 bits have been shifted out and the
// X-expansion flip-flop allows the next shift (24 pixels, 48 with X
// expansion, any mix if $D01D changes meanwhile).
func (r *SpriteShiftRegister) Finished() bool {
	return r.shifted >= spriteUnexpandedPixels && r.expFlop
}

// Empty reports whether the register has nothing more to output, including
// the residual pixels of the pixel register.
func (r *SpriteShiftRegister) Empty() bool {
	return r.Finished() && r.residual == 0
}

// ClearMultiColorFlop resets the multicolor flip-flop: on the 6569 this
// happens when the sprite's $D01C bit toggles (latched at pixel 7 of a cycle).
func (r *SpriteShiftRegister) ClearMultiColorFlop() {
	r.mcFlop = false
}

// Step generates one pixel with the multicolor/expansion bits latched for it
// and returns the pixel register (0: transparent, 1: $D025, 2: sprite color,
// 3: $D026); ok is false when the register is empty. After the last bit an
// unaligned multicolor pair, not reloaded because the multicolor flip-flop is
// clear, stays out 1 more pixel (2 with X expansion; ss-hires-mc).
func (r *SpriteShiftRegister) Step(multiColor, expanded bool) (pixel uint8, ok bool) {
	if r.Finished() {
		if r.residual == 0 {
			return 0, false
		}
		r.residual-- // the pixel register keeps its value
		return r.pixel, true
	}
	if r.expFlop {
		if multiColor {
			if r.mcFlop {
				r.pixel = uint8(r.data>>(30-r.shifted)) & 3
			}
			r.mcFlop = !r.mcFlop
		} else {
			r.pixel = uint8(r.data>>(31-r.shifted)) & 1 << 1
		}
		r.shifted++
		if r.shifted == spriteUnexpandedPixels && multiColor && !r.mcFlop {
			// the next load is skipped: the last pair stays out longer
			r.residual = 1
			if expanded {
				r.residual = 2
			}
		}
	}
	if expanded {
		r.expFlop = !r.expFlop
	} else {
		r.expFlop = true
	}
	return r.pixel, true
}
