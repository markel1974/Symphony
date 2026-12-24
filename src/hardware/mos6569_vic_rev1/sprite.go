package mos6569

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	dataCounterLastByte      = 0x3f
	spriteUnexpandedPixels   = 24
	spriteExpandedHalfPixels = 32
	spriteExpandedPixels     = 48
	planesMSB                = 1 << 31 // planesMSB is the MSB Used to check the leftmost pixel containing sprite data.
)

const (
	dataAlignment = 3
)

// Pixels of the cycles of the sprite DMA at which the pixel generator is
// affected (VICE draw_sprites8): from pixel 3 of the p-access cycle the shift
// register is halted; in the cycle of the second and third s-access the
// sprite is deactivated at pixel 2, the shift register is loaded from the
// data registers at pixel 4, and the halt ends before pixel 7.
const (
	dmaDeactivatePixel = 2
	dmaHaltPixel       = 3
	dmaLoadPixel       = 4
	dmaResumePixel     = 7
)

// Sprite represents a hardware sprite object used for rendering graphical elements on a screen.
// sNum is the sprite number, identifying the specific sprite.
// sBit is the sprite bit, used for masking and collision flag operations
// core is a reference to the VIC, responsible for accessing hardware functionalities
// data is a buffer storing the sprite's graphical data
// dataPtr points to the memory address of the sprite data
// counter is a counter used to track the fetching of sprite data
// dataCounterBase serves as a base value for resetting the sprite data counter
// set is a function for setting pixel data on the sprite's display buffer
type Sprite struct {
	*component.BaseComponent
	reflect          *SpriteReflect
	collisions       *CollisionsUnit
	beam             *RasterBeam
	num              uint8
	max              int
	mask             uint8
	latch            *SpriteLatch
	ptr              uint16
	counter          uint16
	counterBase      uint16
	counterIncrement uint16
	active           bool // the X comparator matched: the pixel generator outputs the shift register
	halted           bool // the shift register does not shift (sprite DMA)
	sr               *SpriteShiftRegister
}

// NewSprite initializes and returns a new Sprite instance with the provided VIC core, display buffer, and sprite number.
// It allocates memory for sprite data, sets initial values for counters, and configures the display function.
func NewSprite(parent references.IComponent, factory references.IComponentFactory, label string, instance int, beam *RasterBeam, collisions *CollisionsUnit, sNum uint8, sMax int) *Sprite {
	sp := &Sprite{
		BaseComponent:    component.NewBaseComponent(),
		collisions:       collisions,
		beam:             beam,
		num:              sNum,
		mask:             uint8(1) << sNum,
		latch:            NewSpriteLatch(),
		sr:               NewShiftRegister(),
		counterBase:      0,
		counterIncrement: 0,
		counter:          dataCounterLastByte, // Initialize sprite data counter to the last byte.
		ptr:              0,
		max:              sMax,
	}
	sp.reflect = NewSpriteReflect(sp, factory, parent, "sprite", instance, references.IdInternalComponent(label, instance, "Sprite"))
	return sp
}

// Setup initializes the Sprite instance with necessary configurations prior to rendering or operation.
func (sp *Sprite) Setup() error {
	return nil
}

// Connect establishes a connection between the sprite and its core, enabling necessary hardware dependencies.
// Returns an error if the connection fails.
func (sp *Sprite) Connect() error {
	return nil
}

// EmulationRequired determines if emulation logic is required for the sprite, always returning false.
func (sp *Sprite) EmulationRequired() bool {
	return false
}

// Emulate executes the main processing logic for the sprite during each emulation cycle, updating its state and behavior.
func (sp *Sprite) Emulate() {
}

// Internal checks if the sprite operates in internal mode, typically for system-bound sprites or debug states.
func (sp *Sprite) Internal() bool {
	return true
}

// Reset reinitializes the sprite's internal state, counters, and data to their default configuration.
func (sp *Sprite) Reset() {
	sp.active = false
	sp.halted = false
	sp.sr.Reset()
	sp.counter = dataCounterLastByte
	sp.ptr = 0
	sp.counterBase = 0
	sp.counterIncrement = 0
	sp.latch.Reset()
}

// Number returns the unique identifier of the sprite as an 8-bit unsigned integer.
func (sp *Sprite) Number() uint8 {
	return sp.num
}

func (sp *Sprite) Counter() uint16 {
	return sp.counter
}

func (sp *Sprite) SetPtr(ptr uint16) {
	sp.ptr = ptr
}

func (sp *Sprite) Ptr() uint16 {
	return sp.ptr
}

// Mask returns the bitmask representing the sprite's unique identifier for operations like collision detection.
func (sp *Sprite) Mask() uint8 {
	return sp.mask
}

func (sp *Sprite) SetData(bNum int, data uint8) {
	sp.latch.SetData(bNum, data)
	sp.counter = (sp.counter + 1) & dataCounterLastByte
}

// IncrementCounterBase marks that the Y-expansion flip-flop was set in cycle 15.
func (sp *Sprite) IncrementCounterBase() {
	sp.counterIncrement = dataAlignment
}

// CommitIncrementCounterBase updates MCBASE in cycle 16 when the Y-expansion flip-flop is set in both cycles 15 and 16.
func (sp *Sprite) CommitIncrementCounterBase() bool {
	if sp.counterIncrement != 0 {
		sp.counterBase = sp.counter & dataCounterLastByte
		sp.counterIncrement = 0
	}
	return (sp.counterBase & dataCounterLastByte) == dataCounterLastByte
}

// CrunchCounterBase updates MCBASE in cycle 16 when the Y-expansion flip-flop was 0 in cycle 15 and became 1 before cycle 16 ($D017 cleared in cycle 15 Phi2).
func (sp *Sprite) CrunchCounterBase() bool {
	mc := sp.counter & dataCounterLastByte
	mcBase := sp.counterBase & dataCounterLastByte
	sp.counterBase = (0x2a & (mcBase & mc)) | (0x15 & (mcBase | mc))
	sp.counterIncrement = 0
	return sp.counterBase == dataCounterLastByte
}

// ResetCounterBase resets the sprite's counterBase to zero. It is typically used to reinitialize the base counter.
func (sp *Sprite) ResetCounterBase() {
	sp.counterBase = 0
}

// CommitCounterBase sets the sprite's data counter to its base value stored in dataCounterBase.
func (sp *Sprite) CommitCounterBase() {
	sp.counter = sp.counterBase
}

// isActive reports whether the pixel generator of the sprite is running.
//
//go:nosplit
func (sp *Sprite) isActive() bool {
	return sp.active
}

// isHalted reports whether the shift register is halted by the sprite DMA.
//
//go:nosplit
func (sp *Sprite) isHalted() bool {
	return sp.halted
}

// dmaLoad applies at once the data cycle of the sprite DMA when no pixels
// are generated (lines outside the displayed area): the sprite is
// deactivated, the halt ends and the shift register takes the data registers.
//
//go:nosplit
func (sp *Sprite) dmaLoad() {
	sp.active = false
	sp.halted = false
	sp.sr.LoadData(sp.latch.GetData())
}

// clearMultiColorFlop resets the multicolor flip-flop of the shift register:
// on the 6569 this happens when the sprite's $D01C bit toggles (latched at
// pixel 7 of a cycle).
//
//go:nosplit
func (sp *Sprite) clearMultiColorFlop() {
	sp.sr.ClearMultiColorFlop()
}

// drawRange generates the sprite pixels whose beam x is in [x0, x1) of the
// column starting at colStart, with the multicolor/expansion/priority bits
// latched for these pixels (SpritesUnit splits the column where the chip
// latches them) and the colors of this moment (VICE draw_sprites8):
//
//   - ptrCycle/dataCycle: this column is the p-access cycle / the cycle of
//     the second and third s-access of the sprite DMA (dma* pixels);
//   - X comparator: a displayed (pending) sprite that is not active and not
//     halted starts when the beam reaches xPos (X + 8). Once started it runs
//     until its shift register is empty, even if X changes; an X moved ahead
//     of the beam starts it again only if the DMA has refilled the register
//     in the meantime (the "9 sprites" trick of Krestage 3, spritex
//     testsuite cases 14-17);
//   - a halted sprite keeps outputting its pixel register.
//
// Per pixel: sprite-background collision where a foreground pixel is under a
// non-transparent sprite pixel; with priority behind the foreground the pixel
// is not drawn; the lowest-numbered sprite owns the pixel (sprite-sprite
// collision otherwise).
//
//go:nosplit
func (sp *Sprite) drawRange(x0, x1, colStart, xPos int, pending, ptrCycle, dataCycle, multiColor, expandedH bool, color, mm0, mm1 uint8, behind bool) bool {
	draw := false
	for x := x0; x < x1; x++ {
		switch x - colStart {
		case dmaDeactivatePixel:
			if dataCycle {
				sp.active = false
			}
		case dmaHaltPixel:
			if ptrCycle {
				sp.halted = true
			}
		case dmaLoadPixel:
			if dataCycle {
				sp.sr.LoadData(sp.latch.GetData())
			}
		case dmaResumePixel:
			if dataCycle {
				sp.halted = false
			}
		}
		// X comparator.
		if !sp.active && pending && !sp.halted && x == xPos {
			sp.active = true
			sp.sr.Start()
		}
		if !sp.active {
			continue
		}
		if sp.sr.Empty() {
			sp.active = false
			continue
		}
		var pixel uint8
		if sp.halted {
			pixel = sp.sr.Pixel()
		} else {
			pixel = sp.sr.Step(multiColor, expandedH)
		}

		var c uint8
		switch pixel {
		case 0:
			continue
		case 1:
			c = mm0
		case 2:
			c = color
		default:
			c = mm1
		}
		// Sprite-background collision.
		fg := sp.collisions.foregroundAt(x)
		if fg {
			sp.collisions.SetSprite2BackgroundPresence(sp.mask)
		}
		// Sprite-sprite collision and priority arbitration.
		occupied := sp.collisions.SetSprite2SpritePresence(x, sp.mask)
		// Pixel visibility: behind ($D01B) hides the sprite only behind foreground
		// pixels, while still taking part in sprite-sprite priority arbitration.
		if !(behind && fg) && !occupied {
			sp.beam.Draw(x, c)
			draw = true
		}
	}
	return draw
}
