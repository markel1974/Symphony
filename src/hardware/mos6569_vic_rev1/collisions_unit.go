package mos6569

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// collisionClearHalves: a read of $D01E/$D01F in φ2 of a cycle keeps the
// collisions cleared through φ2 of that cycle and φ1 of the next one.
const collisionClearHalves = 2

// CollisionsUnit is the collision logic of the pixel output and the collision
// registers $D01E/$D01F. At every pixel the chip sees together the priority
// bit of the graphics pixel (foreground: pixel value "1x") and the outputs of
// the 8 sprite pixel generators. Graphics and sprites are generated one after
// the other for each half of the column of a cycle, so the unit keeps these
// signals for the 8 pixels of the column of the cycle (VICE pri_buffer),
// cleared at every new column (NewColumn).
type CollisionsUnit struct {
	*component.BaseComponent
	reflect         *CollisionsUnitReflect
	irqEmit         func(irq uint8)
	bgrState        uint8                      // bgrState represents the collision state of all graphics in the current line.
	sprState        uint8                      // sprState represent the state and collision mask of all active sprites in the current line.
	spr2BgrClx      uint8                      // spr2BgrClx sprite to background collision
	spr2SprClx      uint8                      // spr2SprClx sprite to sprite collision
	clearSprite     uint8                      // half cycles left of the clear of $D01E started by a read
	clearBackground uint8                      // half cycles left of the clear of $D01F started by a read
	foreground      uint8                      // priority bit of the graphics pixels of the column (bit 7: pixel 0)
	sprPresence     [characterPixelWidth]uint8 // sprites with a non-transparent pixel at each pixel of the column
}

// NewCollisions creates and returns a new CollisionsUnit instance, associated with the given VIC core.
func NewCollisions(parent references.IComponent, factory references.IComponentFactory, label string, instance int, irqEmit func(irq uint8)) *CollisionsUnit {
	c := &CollisionsUnit{
		BaseComponent: component.NewBaseComponent(),
		irqEmit:       irqEmit,
		sprState:      0,
		spr2SprClx:    0,
		spr2BgrClx:    0,
		bgrState:      0,
	}
	c.BaseComponent.Register(factory, parent, "collisionsUnit", instance, c, references.IdInternalComponent(label, instance, "CollisionsUnit"))
	c.reflect = NewCollisionsUnitReflect(c)
	return c
}

// Setup initializes the collision detection system, preparing necessary configurations for its operation.
func (c *CollisionsUnit) Setup() error {
	return nil
}

// Connect establishes necessary connections required by the CollisionsUnit instance and initializes its dependencies.
func (c *CollisionsUnit) Connect() error {
	return nil
}

// EmulationRequired determines if emulation is required for the current state of the collision system. Always returns false.
func (c *CollisionsUnit) EmulationRequired() bool {
	return false
}

// Emulate performs the collision emulation process for the current frame, updating internal state based on collisions detected.
func (c *CollisionsUnit) Emulate() {
}

// Internal checks if the collision detection system is operating in internal mode and returns a boolean value.
func (c *CollisionsUnit) Internal() bool {
	return true
}

// Reset clears all collision states and buffers, preparing the collision system for a new frame.
func (c *CollisionsUnit) Reset() {
}

// RetrieveSprite2Sprite reads and clears the sprite-to-sprite collision state, returning its value as an 8-bit unsigned integer.
//
// The read clears the register and the collisions still on their way to it:
// the clear lasts until the end of φ1 of the next cycle (VICE
// clear_collisions, applied after the next drawn cycle; spritevssprite).
func (c *CollisionsUnit) RetrieveSprite2Sprite() uint8 {
	ret := c.spr2SprClx
	c.spr2SprClx = 0 // Operand and clear
	c.sprState = 0
	c.clearSprite = collisionClearHalves
	return ret
}

// RetrieveSprite2Background reads and resets the sprite-to-background collision state, returning its value as an 8-bit unsigned integer.
func (c *CollisionsUnit) RetrieveSprite2Background() uint8 {
	// Sprite-background collision
	ret := c.spr2BgrClx
	c.spr2BgrClx = 0 // Operand and clear
	c.bgrState = 0
	c.clearBackground = collisionClearHalves
	return ret
}

// Phase2PreviousComplete applies the pending collision-register clear countdown.
//
// It is called at the beginning of VIC.Emulate(), after the CPU's φ2
// access has completed and before the remaining pixels of the previous
// graphics column are generated.
//
// A read of $D01E or $D01F starts the corresponding clear countdown.
//
//go:nosplit
func (c *CollisionsUnit) Phase2PreviousComplete(bus uint8) {
	if c.clearSprite != 0 {
		c.clearSprite--
		c.sprState = 0
	}
	if c.clearBackground != 0 {
		c.clearBackground--
		c.bgrState = 0
	}
}

// SetSprite updates the sprite-to-sprite collision state with the specified value.
func (c *CollisionsUnit) SetSprite(data uint8) {
	c.spr2SprClx = data
}

// SetBackground sets the sprite-to-background collision state with the given value.
func (c *CollisionsUnit) SetBackground(data uint8) {
	c.spr2BgrClx = data
}

// Prepare resets the pending collision bits.
// Called at the beginning of each raster line with displayed sprites.
func (c *CollisionsUnit) Prepare() {
	// Reset the sprite-to-sprite collision result.
	c.sprState = 0
	// Reset the sprite-to-background collision result.
	c.bgrState = 0
}

// NewColumn starts the column of a new cycle: no graphics foreground pixel
// and no sprite pixel yet.
//
//go:nosplit
func (c *CollisionsUnit) NewColumn() {
	c.foreground = 0
	c.sprPresence = [characterPixelWidth]uint8{}
}

// SetSprite2BackgroundPresence sets a collision bit for bgrState by performing a bitwise OR operation with the given bit.
// 'sBit' is a bitmask representing the sprite that collided with the background (1, 2, 4, 8, 16, 32, 64, 128).
func (c *CollisionsUnit) SetSprite2BackgroundPresence(sBit uint8) {
	if c.clearBackground != 0 {
		return // cleared by a read of $D01F
	}
	// Set the corresponding bit in the 'bgrState' collision result.
	c.bgrState |= sBit
}

// SetSprite2SpritePresence checks and sets sprite collision at a specific index with a sprite bit and returns collision status.
// If a collision occurs, it updates the sprite collision state;
// otherwise, it updates the sprite buffer with the new bit.
func (c *CollisionsUnit) SetSprite2SpritePresence(index int, spriteBit uint8) bool {
	idx := index & (characterPixelWidth - 1)
	sBitPresence := c.sprPresence[idx]
	c.sprPresence[idx] = sBitPresence | spriteBit
	if sBitPresence == 0 {
		return false
	}
	if c.clearSprite != 0 {
		return true // cleared by a read of $D01E
	}
	// If any sprite is already present at this pixel, update the collision mask
	// with both the previously present sprite(s) and the new sprite.
	c.sprState |= sBitPresence | spriteBit
	return true
}

// CommitSprite adds the sprite-sprite collisions found in this cycle to $D01E.
// The IRQ flag is set only when the register goes from 0 to non-zero (first
// collision since the last read), as on the chip.
//
//go:nosplit
func (c *CollisionsUnit) CommitSprite() {
	if c.sprState == 0 {
		return
	}
	if c.spr2SprClx == 0 {
		c.irqEmit(irqSpriteToSpriteBit)
	}
	c.spr2SprClx |= c.sprState
	c.sprState = 0
}

// CommitBackground adds the sprite-background collisions found in this cycle to
// $D01F; the IRQ flag is set only when the register goes from 0 to non-zero.
//
//go:nosplit
func (c *CollisionsUnit) CommitBackground() {
	if c.bgrState == 0 {
		return
	}
	if c.spr2BgrClx == 0 {
		c.irqEmit(irqSpriteToGraphicBit)
	}
	c.spr2BgrClx |= c.bgrState
	c.bgrState = 0
}

// SetForegroundAt marks the graphics pixel at beam x of the column as
// foreground (pixel value "1x" of the graphics shift register: VICE
// pri_buffer).
//
//go:nosplit
func (c *CollisionsUnit) SetForegroundAt(x int) {
	c.foreground |= 0x80 >> (x & (characterPixelWidth - 1))
}

// arbitrateSprite records sprite-sprite and sprite-background collisions for sprite mask at beam x
// and reports whether this sprite wins visual priority to emit its pixel.
//
//go:nosplit
func (c *CollisionsUnit) arbitrateSprite(x int, mask uint8, behind bool) bool {
	prev := c.sprPresence[x&7]
	c.sprPresence[x&7] = prev | mask
	if prev != 0 && c.clearSprite == 0 {
		c.sprState |= prev | mask
	}
	if c.foreground&(0x80>>(x&7)) != 0 {
		if c.clearBackground == 0 {
			c.bgrState |= mask
		}
		return prev == 0 && !behind
	}
	return prev == 0
}

// foregroundAt reports whether the graphics pixel at beam x of the column is
// foreground.
//
//go:nosplit
func (c *CollisionsUnit) foregroundAt(x int) bool {
	return c.foreground&(0x80>>(x&(characterPixelWidth-1))) != 0
}
