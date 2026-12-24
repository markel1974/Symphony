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
	started          bool // the X comparator matched on this line: the sprite shift register is running
	carried          bool // shift register carried across cycle 63 -> cycle 1 HBLANK wrap
	start            int  // beam x at which the sprite started on this line
	exhausted        bool // the sprite has output all its pixels on this line (shift register empty)
	reloaded         bool // after being exhausted, the sprite DMA has refilled the shift register
	reloadedInCycle  bool // DMA completed in the current cycle: shift register can start only at pixel 7 of this cycle
	fromFetch        bool // the current display uses the data just fetched (restart after a reload)
	reloadMinX       int  // after a reload: first beam x at which the X comparator may restart the sprite
	sr               *SpriteShiftRegister
}

// noReloadMinX: no pending restriction on the X comparator after a reload.
const noReloadMinX = -1 << 30

// NewSprite initializes and returns a new Sprite instance with the provided VIC core, display buffer, and sprite number.
// It allocates memory for sprite data, sets initial values for counters, and configures the display function.
func NewSprite(parent references.IComponent, factory references.IComponentFactory, label string, instance int, beam *RasterBeam, collisions *CollisionsUnit, sNum uint8, sMax int) *Sprite {
	sp := &Sprite{
		BaseComponent:    component.NewBaseComponent(),
		collisions:       collisions,
		beam:             beam,
		num:              sNum,
		mask:             uint8(1) << sNum,
		latch:            NewSpriteLatch(), //make([]int, (LatchCount*LatchOffset)+1),
		counterBase:      0,
		counterIncrement: 0,
		counter:          dataCounterLastByte, // Initialize sprite data counter to the last byte.
		ptr:              0,
		max:              sMax,
		reloadMinX:       noReloadMinX,
	}
	sp.sr = NewShiftRegister(sp.latch)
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
	sp.started = false
	sp.carried = false
	sp.exhausted = false
	sp.reloaded = false
	sp.reloadedInCycle = false
	sp.fromFetch = false
	sp.reloadMinX = noReloadMinX
	sp.start = 0
	sp.sr.Reset()
	sp.counter = dataCounterLastByte
	sp.ptr = 0
	sp.counterBase = 0
	sp.counterIncrement = 0
	sp.latch.Reset()
}

func (sp *Sprite) SetLatchIndex(index int) {
	sp.latch.SetIndex(index)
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
	//latch
	sp.latch.SetData(bNum, data)
	//sp.latch[sp.latchIndex+bNum] = int(data)
	sp.counter = (sp.counter + 1) & dataCounterLastByte
	if bNum == latchData2 && sp.exhausted {
		sp.reloaded = true
		sp.reloadedInCycle = true
	}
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

// clearLatch zeroes the 3 bytes of latch slot idx before sprite DMA in cycles 1..10.
//
//go:nosplit
func (sp *Sprite) clearLatch(idx int) {
	sp.latch.Clear(idx)
}

// resetLine clears all per-line shift state when a sprite is not displayed on the new line.
//
//go:nosplit
func (sp *Sprite) resetLine() {
	sp.started = false
	sp.carried = false
	sp.exhausted = false
	sp.reloaded = false
	sp.reloadedInCycle = false
	sp.fromFetch = false
	sp.reloadMinX = noReloadMinX
	sp.sr.Reset()
}

// startLine re-arms the X comparator at the beginning of a raster line, while
// carrying over any shift register still active across the cycle 63 -> cycle 1 seam.
//
//go:nosplit
func (sp *Sprite) startLine(carryEnd, xLimit int, expandedH bool) {
	width := spriteUnexpandedPixels
	if expandedH {
		width = spriteExpandedPixels
	}
	if sp.started && !sp.sr.Finished() && sp.start+width > carryEnd {
		sp.start -= xLimit
		sp.carried = true
		sp.exhausted = false
		sp.reloaded = false
		sp.reloadedInCycle = false
		sp.fromFetch = false
		sp.reloadMinX = noReloadMinX
		return
	}
	sp.resetLine()
}

// isStarted reports whether the sprite shift register is currently active on this line.
//
//go:nosplit
func (sp *Sprite) isStarted() bool {
	return sp.started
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
// latches them) and the colors of this moment. The sprite starts when the
// beam reaches xPos (X + 8); once started it runs to the end even if X
// changes, and then its shift register is empty: an X moved ahead of the beam
// does not start it again. Only if its DMA refills the shift register later
// on the line (sprite fetch at the end of the line) can the X comparator
// start it again, with the data just fetched (the "9 sprites" trick of
// Krestage 3, VICE spritex/testsuite cases 14-17). head is false for the last
// pixels of a column, generated in the following cycle: a DMA completed in
// that cycle belongs to the next column. The pixels come from the
// SpriteShiftRegister, loaded from the SpriteLatch.
//
// Per pixel: sprite-background collision where a foreground pixel is under a
// non-transparent sprite pixel; with priority behind the foreground the pixel
// is not drawn; the lowest-numbered sprite owns the pixel (sprite-sprite
// collision otherwise).
//
//go:nosplit
func (sp *Sprite) drawRange(latchIndex int, snap *[2]uint32, x0, x1, colStart, xPos int, head, multiColor, expandedH bool, color, mm0, mm1 uint8, behind bool) bool {
	// Shift register exhausted.
	if sp.started && sp.sr.Empty() {
		sp.started = false
		if sp.carried {
			sp.carried = false
			sp.exhausted = false
		} else {
			sp.exhausted = true
		}
		sp.fromFetch = false
	}

	// X comparator.
	if !sp.started {
		if sp.reloadedInCycle {
			if !head {
				// refilled in this cycle: not before the next column
				return false
			}
			// When DMA finishes fetching byte 2 in Phi2 of this cycle, the
			// refilled shift register becomes eligible on the last pixel (x0+7)
			// of this cycle (e.g. Sprite 0 at X=367 / beam x=375 in cycle 59).
			sp.reloadedInCycle = false
			sp.reloadMinX = colStart + 7
		}
		if sp.exhausted && !sp.reloaded {
			return false
		}

		minX := x0
		if sp.exhausted && sp.reloadMinX > minX {
			minX = sp.reloadMinX
		}

		if xPos < minX || xPos >= x1 {
			return false
		}

		sp.started = true
		sp.start = xPos
		sp.reloadMinX = noReloadMinX
		sp.sr.Start()

		if sp.exhausted {
			sp.fromFetch = true
			sp.reloaded = false
		}
	}

	from := x0
	if sp.start > from {
		from = sp.start
	}

	// Select the DMA data currently driving the shift register: the latch
	// now, or (snap) the latch as it was when the column started (pixels
	// 4-5, generated in the next cycle, after a sprite DMA may have
	// rewritten it): [0] slot latchIndex, [1] slot being fetched.
	switch {
	case snap != nil && sp.fromFetch:
		sp.sr.LoadData(snap[1])
	case snap != nil:
		sp.sr.LoadData(snap[0])
	case sp.fromFetch:
		sp.sr.Load(sp.latch.GetIndex())
	default:
		sp.sr.Load(latchIndex)
	}

	draw := false
	for x := from; x < x1; x++ {
		pixel, ok := sp.sr.Step(multiColor, expandedH)
		if !ok {
			break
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
