package mos6569

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	collisionsSize = 1 << 10
	collisionsMask = collisionsSize - 1
)

// CollisionsUnit encapsulate collision detection functionality between sprites and bgrState within a VIC system.
// It includes buffers for handling sprite-sprite and sprite-bgrState collision data as well as priorities.
// The struct also manages foreground masks and offsets for sprite-bgrState collision computations.
type CollisionsUnit struct {
	*component.BaseComponent
	reflect          *CollisionsUnitReflect
	irqEmit          func(irq uint8)
	bgrState         uint8   // bgrState represents the collision state of all graphics in the current line.
	sprState         uint8   // sprState represent the state and collision mask of all active sprites in the current line.
	sprPresence      []uint8 // sprPresence stores the state of sprite presence at each pixel, used for collision detection within the line.
	bgrBuffer        []uint8 // bgrBuffer holds the collision state for background bgrState.
	bgrBufferOffset  int     // bgrBufferOffset tracks the current position in the bgrState buffer for collision updates.
	spr2BgrClx       uint8   // spr2BgrClx sprite to background collision
	spr2SprClx       uint8   // spr2SprClx sprite to sprite collision
	sprPresenceEmpty []uint8 // sprPresenceEmpty is the initialized buffer used to reset sprite collision states for each line.
	bgrBufferEmpty   []uint8 // bgrBufferEmpty holds an initialized empty buffer for resetting or clearing bgrState collision data.
}

// NewCollisions creates and returns a new CollisionsUnit instance, associated with the given VIC core.
func NewCollisions(parent references.IComponent, factory references.IComponentFactory, label string, instance int, irqEmit func(irq uint8)) *CollisionsUnit {
	c := &CollisionsUnit{
		BaseComponent:    component.NewBaseComponent(),
		irqEmit:          irqEmit,
		sprState:         0,
		sprPresence:      make([]uint8, collisionsSize),
		sprPresenceEmpty: make([]uint8, collisionsSize),
		spr2SprClx:       0,
		spr2BgrClx:       0,
		bgrState:         0,
		bgrBuffer:        make([]uint8, collisionsSize),
		bgrBufferEmpty:   make([]uint8, collisionsSize),
		bgrBufferOffset:  0,
	}
	//c.BaseComponent.Register(factory, parent, "collisionsUnit", instance, c, references.IdInternalComponent(label, instance, "CollisionsUnit"))
	c.reflect = NewCollisionsUnitReflect(c, factory, parent, "collisionsUnit", instance, references.IdInternalComponent(label, instance, "CollisionsUnit"))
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
func (c *CollisionsUnit) RetrieveSprite2Sprite() uint8 {
	ret := c.spr2SprClx
	c.spr2SprClx = 0 // Operand and clear
	return ret
}

// RetrieveSprite2Background reads and resets the sprite-to-background collision state, returning its value as an 8-bit unsigned integer.
func (c *CollisionsUnit) RetrieveSprite2Background() uint8 {
	// Sprite-background collision
	ret := c.spr2BgrClx
	c.spr2BgrClx = 0 // Operand and clear
	return ret
}

// SetSprite updates the sprite-to-sprite collision state with the specified value.
func (c *CollisionsUnit) SetSprite(data uint8) {
	c.spr2SprClx = data
}

// SetBackground sets the sprite-to-background collision state with the given value.
func (c *CollisionsUnit) SetBackground(data uint8) {
	c.spr2BgrClx = data
}

// Prepare resets the per-pixel sprite presence of the line and the pending collision bits.
// Called at the beginning of each raster line with displayed sprites.
func (c *CollisionsUnit) Prepare() {
	// Reset the sprite-to-sprite collision result.
	c.sprState = 0
	// Reset the sprite-to-background collision result.
	c.bgrState = 0
	// Reset the sprite buffer by copying the empty buffer.  This is *much* faster than iterating.
	copy(c.sprPresence, c.sprPresenceEmpty)
}

// SetSprite2BackgroundPresence sets a collision bit for bgrState by performing a bitwise OR operation with the given bit.
// 'sBit' is a bitmask representing the sprite that collided with the background (1, 2, 4, 8, 16, 32, 64, 128).
func (c *CollisionsUnit) SetSprite2BackgroundPresence(sBit uint8) {
	// Set the corresponding bit in the 'bgrState' collision result.
	c.bgrState |= sBit
}

// SetSprite2SpritePresence checks and sets sprite collision at a specific index with a sprite bit and returns collision status.
// If a collision occurs, it updates the sprite collision state;
// otherwise, it updates the sprite buffer with the new bit.
func (c *CollisionsUnit) SetSprite2SpritePresence(index int, spriteBit uint8) bool {
	idx := index & collisionsMask
	sBitPresence := c.sprPresence[idx]
	c.sprPresence[idx] = sBitPresence | spriteBit
	if sBitPresence == 0 {
		return false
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

// IncrementBackgroundOffset increments the bgrBufferOffset field
// to track the bgrState buffer position during updates.
func (c *CollisionsUnit) IncrementBackgroundOffset() {
	// Increment the offset (in bytes).
	c.bgrBufferOffset++
}

// ClearBackground resets the bgrState collision buffer and its offset to their initial empty states.
// Called at the *beginning* of each frame.
func (c *CollisionsUnit) ClearBackground() {
	c.bgrBufferOffset = 0
	copy(c.bgrBuffer, c.bgrBufferEmpty)
}

// UpdateBackground updates the bgrState collision buffer with provided foreground mask values a and b at the current offset.
// Called during *background* rendering.  'a' and 'b' represent the pixel data for two *consecutive* pixels.
func (c *CollisionsUnit) UpdateBackground(a uint8, b uint8) {
	c.bgrBuffer[c.bgrBufferOffset] |= a   // Reset the bgrState buffer by copying the empty buffer.
	c.bgrBuffer[c.bgrBufferOffset+1] |= b // Reset the offset.
}

// SetForegroundAt marks the graphics pixel at beam x as foreground (pixel
// value "1x" of the graphics shift register: VICE pri_buffer).
//
//go:nosplit
func (c *CollisionsUnit) SetForegroundAt(x int) {
	if uint(x) >= collisionsSize<<3 {
		return
	}
	c.bgrBuffer[x>>3] |= 0x80 >> (x & 7)
}

// foregroundAt reports whether the graphics pixel at beam x is foreground
// (bgrBuffer: one byte per 8-pixel column, MSB first).
//
//go:nosplit
func (c *CollisionsUnit) foregroundAt(x int) bool {
	if uint(x) >= collisionsSize<<3 {
		return false
	}
	return c.bgrBuffer[x>>3]&(0x80>>(x&7)) != 0
}
