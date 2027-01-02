package mos6569

import (
	mathbits "math/bits"

	"github.com/markel1974/symphony/src/common/bits"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	spritesNumber   = uint8(8)
	spritesDataSize = 1 << spritesNumber
	spritesMask     = spritesNumber - 1
)

// bitSprite0 to bitSprite7 represent bitmask values for individual sprite identifiers.
const (
	bitSprite0 = 0x1
	bitSprite1 = 0x2
	bitSprite2 = 0x4
	bitSprite3 = 0x8
	bitSprite4 = 0x10
	bitSprite5 = 0x20
	bitSprite6 = 0x40
	bitSprite7 = 0x80
)

// Pixels of a cycle at which the chip latches $D01B/$D01D (6) and $D01C (7,
// 6569): both in the φ2 half of the column.
const (
	spriteLatchPixel   = 6
	spriteLatchMcPixel = 7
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

// noXMatch: beam x never reached (sprite X beyond the X comparator range).
const noXMatch = -1 << 30

// SpritePhi2Access records a pending sprite access scheduled for the Phi2 phase.
type SpritePhi2Access struct {
	pending bool
	sNum    uint8
	bNum    uint8
	aecLow  bool
}

// NewSpritePhi2Access creates a new SpritePhi2Access instance with no pending access.
func NewSpritePhi2Access() *SpritePhi2Access {
	return &SpritePhi2Access{}
}

// Update records a pending sprite phase-2 access with its sprite number, byte number, and AEC state.
func (a *SpritePhi2Access) Update(sNum uint8, bNum uint8, aecLow bool) {
	a.pending = true
	a.sNum = sNum
	a.bNum = bNum
	a.aecLow = aecLow
}

// PendingAck reports whether an access is pending and clears the pending state when one is found.
func (a *SpritePhi2Access) PendingAck() bool {
	if !a.pending {
		return false
	}
	a.pending = false
	return true
}

// Retrieve returns the stored sprite number, byte number, and AEC-low state for the pending phi2 access.
func (a *SpritePhi2Access) Retrieve() (uint8, uint8, bool) {
	return a.sNum, a.bNum, a.aecLow
}

// SpritesUnit manages sprite functionalities within the VIC-II system, including rendering, collisions, and DMA operations.
type SpritesUnit struct {
	*component.BaseComponent
	reflect            *SpritesUnitReflect
	memory             *MemoryUnit
	collisions         *CollisionsUnit // collisions manages sprite collision detection within the SpritesUnit.
	beam               *RasterBeam
	sprites            [spritesDataSize]*Sprite // sprites stores pointers to all Sprite instances managed by the SpritesUnit, indexed by the full sprite number (uint8).
	mXx                [spritesDataSize]uint16  // VIC registers [m0x - m1x - m2x - m3x - m4x - m5x - m6x - m7x], indexed by the full sprite number (uint8)
	mXy                [spritesDataSize]uint8   // VIC registers [m0y - m1y - m2y - m3y - m4y - m5y - m6y - m7y], indexed by the full sprite number (uint8)
	mXc                [spritesDataSize]uint8   // VIC registers [m0c - m1c - m2c - m3c - m4c - m5c - m6c - m7c], indexed by the full sprite number (uint8)
	dmaFlags           uint8                    // dmaFlags represents the active Direct MemoryUnit Update (DMA) flags for sprite operations in the current cycle.
	spriteFlags        uint8                    // spriteFlags represents the combined state of sprite display activity for the current line in the VIC-II system.
	lineFlags          uint8                    // lineFlags: sprites pending for the X comparator (VICE sprite_pending_bits), set from the display check at pixel 4 of its cycle (58)
	lineWidth          int                      // lineWidth: drawn pixels per line
	xLimit             int                      // xLimit: sprites with X >= xLimit are never displayed (X comparator range)
	currentSpriteFlags uint8                    // currentSpriteFlags represents the active display flags for sprites, updated based on their DMA state and counters.
	yExpansion         uint8                    // 8 sprite y expansion FlipFlops
	dmaStartedCycle55  uint8                    // sprites whose DMA turned on in cycle 55 Phi1 (keep yExpansion reset across cycle 55 Phi2)
	mx8                uint8                    // VIC register
	mmc                uint8                    // VIC register
	mxe                uint8                    // VIC register
	me                 uint8                    // Sprite Enabled
	mye                uint8                    // VIC register
	mdp                uint8                    // Sprite data priority
	mm0                uint8
	mm1                uint8
	active             *Sprite
	textBuffer         *TextBuffer
	// Bits used by the pixel generator, latched by the chip inside every
	// cycle (VICE draw_sprites8): $D01B and $D01D before pixel 6, $D01C
	// before pixel 7 (6569). A write to them is visible from pixel 6/7 of the
	// cycle of the write.
	latchMdp uint8
	latchMxe uint8
	latchMmc uint8
	// Sprite DMA cycles of the column of this cycle (VICE cycle flags):
	// p-access cycle (dmaPtr) and cycle of the second and third s-access
	// (dmaData), one bit per sprite.
	dmaPtr        uint8
	dmaData       uint8
	displayCheck  bool              // display check in this cycle (cycle 58)
	phi2          *SpritePhi2Access // s-access of φ2 of this cycle
	column        *SpriteColumn     // the column of this cycle, completed in φ2
	spritesActive uint8
}

const (
	actNone uint8 = iota
	actDeactivate
	actHalt
	actLoad
	actResume
)

// NewSprites initializes and returns a new instance of the SpritesUnit struct with default settings and allocations.
// It sets up sprite data, counters, and dependencies using the provided VIC core, collisions, and display buffer.
func NewSprites(parent references.IComponent, factory references.IComponentFactory, label string, instance int, memory *MemoryUnit, collisions *CollisionsUnit, surface *RasterBeam, lineWidth int, xLimit int, textBuffer *TextBuffer) *SpritesUnit {
	s := &SpritesUnit{
		BaseComponent:      component.NewBaseComponent(),
		lineWidth:          lineWidth,
		xLimit:             xLimit,
		beam:               surface,
		memory:             memory,
		collisions:         collisions,
		currentSpriteFlags: 0,
		dmaFlags:           0,
		yExpansion:         0xff,
		mx8:                0,
		mmc:                0,
		mxe:                0,
		me:                 0,
		mye:                0,
		mdp:                0,
		mm0:                Sourced(srcMM0, 0),
		mm1:                Sourced(srcMM1, 0),
		active:             nil,
		textBuffer:         textBuffer,
		phi2:               NewSpritePhi2Access(),
		column:             NewSpriteColumn(),
	}
	s.BaseComponent.Register(factory, parent, "spritesUnit", instance, s, references.IdInternalComponent(label, instance, "SpritesUnit"))
	s.reflect = NewSpritesUnitReflect(s)
	for i := range s.mXc {
		s.mXc[i] = Sourced(srcSprite0+uint8(i), 0)
	}
	for x := uint8(0); x < spritesNumber; x++ {
		sprite := NewSprite(s, factory, "Sprite", int(x), surface, collisions, x, int(spritesNumber))
		s.sprites[x] = sprite
	}
	return s
}

// Setup initializes the SpritesUnit instance, preparing internal state and configurations needed for sprite operations.
func (sp *SpritesUnit) Setup() error {
	// Nothing to do here at the moment, as initialization is handled in NewSprites.
	// This function is kept for consistency and potential future use.
	return nil
}

// Connect establishes and initializes the necessary connections for the SpritesUnit. Returns an error if connection fails.
func (sp *SpritesUnit) Connect() error {
	return nil
}

// EmulationRequired determines if sprite emulation logic is required for the current system configuration.
func (sp *SpritesUnit) EmulationRequired() bool {
	return false
}

// Emulate executes a single emulation step for sprite processing, handling rendering, collisions, and DMA updates.
func (sp *SpritesUnit) Emulate() {
}

// Internal determines whether the SpritesUnit operates in an internal, self-contained mode, returning a boolean value.
func (sp *SpritesUnit) Internal() bool {
	return true
}

// Reset reinitializes the SpritesUnit's internal state and configurations to its default settings.
func (sp *SpritesUnit) Reset() {
	m := uint8(0)
	for x := uint8(0); x < spritesNumber; x++ {
		sprite := sp.sprites[x]
		sprite.Reset()
		if sprite.IsActive() {
			m |= sprite.Mask()
		}
	}
	sp.spritesActive = m
}

func (sp *SpritesUnit) Prepare() {
	if sp.lineFlags|sp.spritesActive != 0 {
		sp.collisions.Prepare()
	}
}

// DMAPointerCycle marks the cycle of the p-access of sprite sNum (its shift
// register is halted from pixel 3). It happens in every line, whether the
// sprite DMA is on or not.
func (sp *SpritesUnit) DMAPointerCycle(sNum uint8) {
	sp.dmaPtr |= 1 << sNum
}

// DMADataCycle marks the cycle of the second and third s-access of sprite
// sNum (deactivated at pixel 2, shift register loaded from the data
// registers at pixel 4, halt ended before pixel 7).
func (sp *SpritesUnit) DMADataCycle(sNum uint8) {
	sp.dmaData |= 1 << sNum
}

// ReadMM0 returns the mm0 value of the sprite with the upper nibble set to 0xf.
func (sp *SpritesUnit) ReadMM0() uint8 {
	return sp.mm0 | 0xf0
}

// ReadMM1 returns the result of the bitwise OR operation between the mm1 field and the constant 0xf0.
func (sp *SpritesUnit) ReadMM1() uint8 {
	return sp.mm1 | 0xf0
}

// Sprite returns sprite number index.
func (sp *SpritesUnit) Sprite(index int) *Sprite {
	////if index < 0 || index >= 8 {
	//	return nil
	//}
	return sp.sprites[uint8(index)]
}

// ReadMe returns the current value of the sprite enable flag stored in the 'me' field.
func (sp *SpritesUnit) ReadMe() uint8 {
	return sp.me // Sprite enable
}

// ReadMDp retrieves the sprite data priority (MDp) from the SpritesUnit and returns it as an unsigned 8-bit integer.
func (sp *SpritesUnit) ReadMDp() uint8 {
	return sp.mdp // Sprite data priority
}

// ReadMYe retrieves the current Sprite Y expansion value.
func (sp *SpritesUnit) ReadMYe() uint8 {
	return sp.mye // Sprite Y expansion
}

// ReadMMc returns the sprite multicolor configuration stored in the `mmc` field of the SpritesUnit.
func (sp *SpritesUnit) ReadMMc() uint8 {
	return sp.mmc // Sprite multicolor
}

// ReadMXe retrieves the current state of the sprite's X expansion flag.
func (sp *SpritesUnit) ReadMXe() uint8 {
	return sp.mxe // Sprite X expansion
}

// ReadMXc0 reads and returns the first element of the mXc array combined with a fixed mask of 0xf0.
func (sp *SpritesUnit) ReadMXc0() uint8 {
	return sp.mXc[0] | 0xf0
}

// ReadMXc1 returns the second element of the mXc array bitwise OR'd with 0xf0.
func (sp *SpritesUnit) ReadMXc1() uint8 {
	return sp.mXc[1] | 0xf0
}

// ReadMXc2 reads the third value from the mXc array and combines it with 0xf0 using bitwise OR, returning the result.
func (sp *SpritesUnit) ReadMXc2() uint8 {
	return sp.mXc[2] | 0xf0
}

// ReadMXc3 reads the fourth element of the mXc array, applies a bitwise OR with 0xf0, and returns the resulting value.
func (sp *SpritesUnit) ReadMXc3() uint8 {
	return sp.mXc[3] | 0xf0
}

// ReadMXc4 returns the value of the fifth element of the mXc array OR'ed with 0xf0.
func (sp *SpritesUnit) ReadMXc4() uint8 {
	return sp.mXc[4] | 0xf0
}

// ReadMXc5 retrieves and returns the modified value of the sixth multi-color register for the sprite system.
func (sp *SpritesUnit) ReadMXc5() uint8 {
	return sp.mXc[5] | 0xf0
}

// ReadMXc6 retrieves the seventh sprite's X-coordinate high bit, combined with a fixed high nibble value of 0xf.
func (sp *SpritesUnit) ReadMXc6() uint8 {
	return sp.mXc[6] | 0xf0
}

// ReadMXc7 retrieves the 8th sprite's collision configuration, combining it with a constant value of 0xf0.
func (sp *SpritesUnit) ReadMXc7() uint8 {
	return sp.mXc[7] | 0xf0
}

// ReadMXx0 returns the least-significant byte of the X-coordinate for the first sprite stored in the mXx array.
func (sp *SpritesUnit) ReadMXx0() uint8 {
	return uint8(sp.mXx[0])
}

// ReadMXy0 retrieves the first element of the mXy array, representing the Y-coordinate-related sprite data.
func (sp *SpritesUnit) ReadMXy0() uint8 {
	return sp.mXy[0]
}

// ReadMXx1 retrieves the most significant bit of the x-coordinate for sprite 1 from the internal mXx array.
func (sp *SpritesUnit) ReadMXx1() uint8 {
	return uint8(sp.mXx[1])
}

// ReadMXy1 retrieves the Y position of the second sprite from the mXy array.
func (sp *SpritesUnit) ReadMXy1() uint8 {
	return sp.mXy[1]
}

// ReadMXx2 retrieves the X-coordinate of the third sprite from the internal mXx array as an unsigned 8-bit integer.
func (sp *SpritesUnit) ReadMXx2() uint8 {
	return uint8(sp.mXx[2])
}

// ReadMXy2 retrieves the Y-coordinate value of the third sprite (index 2) from the internal mXy array.
func (sp *SpritesUnit) ReadMXy2() uint8 {
	return sp.mXy[2]
}

// ReadMXx3 retrieves the value of the fourth element in the mXx slice of SpritesUnit as an unsigned 8-bit integer.
func (sp *SpritesUnit) ReadMXx3() uint8 {
	return uint8(sp.mXx[3])
}

// ReadMXy3 retrieves the Y coordinate value of the third sprite from the internal mXy array.
// It returns a uint8 representing the Y coordinate.
func (sp *SpritesUnit) ReadMXy3() uint8 {
	return sp.mXy[3]
}

// ReadMXx4 retrieves the fourth horizontal position value for a sprite from the mXx array in the SpritesUnit.
func (sp *SpritesUnit) ReadMXx4() uint8 {
	return uint8(sp.mXx[4])
}

// ReadMXy4 retrieves the Y-coordinate value for the sprite stored at index 4 in the mXy array.
func (sp *SpritesUnit) ReadMXy4() uint8 {
	return sp.mXy[4]
}

// ReadMXx5 returns the value of the 6th element in the mXx array as an unsigned 8-bit integer.
func (sp *SpritesUnit) ReadMXx5() uint8 {
	return uint8(sp.mXx[5])
}

// ReadMXy5 retrieves the Y-coordinate of the sixth sprite from the mXy array in the SpritesUnit struct.
func (sp *SpritesUnit) ReadMXy5() uint8 {
	return sp.mXy[5]
}

// ReadMXx6 retrieves the X-coordinate value of the 6th sprite from the internal mXx array of the SpritesUnit.
func (sp *SpritesUnit) ReadMXx6() uint8 {
	return uint8(sp.mXx[6])
}

// ReadMXy6 retrieves the Y-coordinate value of the 6th sprite from the mXy array.
func (sp *SpritesUnit) ReadMXy6() uint8 {
	return sp.mXy[6]
}

// ReadMXx7 returns the 8th element of the mXx array as a uint8 representing the X-coordinate of sprite 7.
func (sp *SpritesUnit) ReadMXx7() uint8 {
	return uint8(sp.mXx[7])
}

// ReadMXy7 retrieves the value stored at index 7 of the mXy array in the SpritesUnit.
func (sp *SpritesUnit) ReadMXy7() uint8 {
	return sp.mXy[7]
}

// ReadMX8 retrieves the most significant bit (MSB) of sprite X positions.
// Returns the value of the mx8 field as an 8-bit unsigned integer.
func (sp *SpritesUnit) ReadMX8() uint8 {
	// Sprite X position MSB
	return sp.mx8
}

// WriteMM0 assigns the provided 8-bit unsigned integer value to the mm0 field of the SpritesUnit instance.
func (sp *SpritesUnit) WriteMM0(data uint8) {
	sp.mm0 = Sourced(srcMM0, data)
	sp.beam.SetColorRegister(srcMM0, sp.mm0)
}

// WriteMM1 sets the value of the mm1 property in the SpritesUnit instance using the provided 8-bit unsigned integer.
func (sp *SpritesUnit) WriteMM1(data uint8) {
	sp.mm1 = Sourced(srcMM1, data)
	sp.beam.SetColorRegister(srcMM1, sp.mm1)
}

// WriteMe sets the sprite enable register to the provided data value.
func (sp *SpritesUnit) WriteMe(data uint8) {
	sp.me = data // Sprite enable
}

// WriteMYe sets the sprite Y expansion register with the provided data.
// Updates the internal `yExpansion` state based on the input value.
func (sp *SpritesUnit) WriteMYe(data uint8) {
	sp.mye = data // Sprite Y expansion
	sp.yExpansion |= ^data
}

// WriteMDp sets the sprite data priority (mdp) to the provided uint8 value.
func (sp *SpritesUnit) WriteMDp(data uint8) {
	sp.mdp = data // Sprite data priority
}

// WriteMMc sets the sprite multicolor register (read while the pixels are generated).
func (sp *SpritesUnit) WriteMMc(data uint8) {
	sp.mmc = data
}

// WriteMXe sets the sprite X expansion register (read while the pixels are generated).
func (sp *SpritesUnit) WriteMXe(data uint8) {
	sp.mxe = data
}

// WriteMXx0 updates the lower byte of the first mXx element with the provided data while preserving the upper byte.
func (sp *SpritesUnit) WriteMXx0(data uint8) {
	sp.mXx[0] = (sp.mXx[0] & 0xff00) | uint16(data)
}

// WriteMXy0 updates the first element of the SpritesUnit's mXy slice with the provided data value.
func (sp *SpritesUnit) WriteMXy0(data uint8) {
	sp.mXy[0] = data
}

// WriteMXx1 updates the lower 8 bits of the mXx[1] field with the provided data value, preserving the upper 8 bits.
func (sp *SpritesUnit) WriteMXx1(data uint8) {
	sp.mXx[1] = (sp.mXx[1] & 0xff00) | uint16(data)
}

// WriteMXy1 writes the given uint8 data to the second index (1) of the mXy slice in the SpritesUnit struct.
func (sp *SpritesUnit) WriteMXy1(data uint8) {
	sp.mXy[1] = data
}

// WriteMXx2 updates the lower byte of the third element in the mXx array with the provided uint8 data value.
func (sp *SpritesUnit) WriteMXx2(data uint8) {
	sp.mXx[2] = (sp.mXx[2] & 0xff00) | uint16(data)
}

// WriteMXy2 sets the third index of the mXy slice to the specified data value.
func (sp *SpritesUnit) WriteMXy2(data uint8) {
	sp.mXy[2] = data
}

// WriteMXx3 updates the lowest 8 bits of the fourth element in the mXx array with the provided data.
func (sp *SpritesUnit) WriteMXx3(data uint8) {
	sp.mXx[3] = (sp.mXx[3] & 0xff00) | uint16(data)
}

// WriteMXy3 sets the value of the fourth element in the mXy slice to the specified data.
func (sp *SpritesUnit) WriteMXy3(data uint8) {
	sp.mXy[3] = data
}

// WriteMXx4 updates the lower 8 bits of the fifth element in the mXx array with the given uint8 data value.
func (sp *SpritesUnit) WriteMXx4(data uint8) {
	sp.mXx[4] = (sp.mXx[4] & 0xff00) | uint16(data)
}

// WriteMXy4 sets the fifth element of the mXy array in SpritesUnit to the provided uint8 data value.
func (sp *SpritesUnit) WriteMXy4(data uint8) {
	sp.mXy[4] = data
}

// WriteMXx5 writes an 8-bit value to the lower 8 bits of the 6th element in the mXx array.
func (sp *SpritesUnit) WriteMXx5(data uint8) {
	sp.mXx[5] = (sp.mXx[5] & 0xff00) | uint16(data)
}

// WriteMXy5 updates the sixth element (index 5) of the mXy slice with the provided data value.
func (sp *SpritesUnit) WriteMXy5(data uint8) {
	sp.mXy[5] = data
}

// WriteMXx6 writes the provided 8-bit data to the lower byte of the mXx[6] field, preserving the upper byte.
func (sp *SpritesUnit) WriteMXx6(data uint8) {
	sp.mXx[6] = (sp.mXx[6] & 0xff00) | uint16(data)
}

// WriteMXy6 sets the seventh element of the mXy array to the specified data value.
func (sp *SpritesUnit) WriteMXy6(data uint8) {
	sp.mXy[6] = data
}

// WriteMXx7 updates the lower 8 bits of the 7th element in the mXx array with the provided data while preserving the upper bits.
func (sp *SpritesUnit) WriteMXx7(data uint8) {
	sp.mXx[7] = (sp.mXx[7] & 0xff00) | uint16(data)
}

// WriteMXy7 sets the 8th index of the mXy slice in the SpritesUnit to the provided uint8 value.
func (sp *SpritesUnit) WriteMXy7(data uint8) {
	sp.mXy[7] = data
}

// WriteMX8 updates the MSBs of X coordinates for sprite handling based on the given data.
func (sp *SpritesUnit) WriteMX8(data uint8) { //MSBs of X coordinates
	sp.mx8 = data
	for i := uint8(0); i < spritesNumber; i++ {
		if (data & bits.Uint8s[i]) != 0 {
			sp.mXx[i] |= 0x100
		} else {
			sp.mXx[i] &= 0xff
		}
	}
}

// WriteMXc0 assigns the provided uint8 data value to the first element of the mXc array in the SpritesUnit.
func (sp *SpritesUnit) WriteMXc0(data uint8) {
	sp.mXc[0] = Sourced(srcSprite0+0, data)
	sp.beam.SetColorRegister(srcSprite0+0, sp.mXc[0])
}

// WriteMXc1 sets the second element of the mXc slice to the provided data value.
func (sp *SpritesUnit) WriteMXc1(data uint8) {
	sp.mXc[1] = Sourced(srcSprite0+1, data)
	sp.beam.SetColorRegister(srcSprite0+1, sp.mXc[1])
}

// WriteMXc2 sets the third element (index 2) of the mXc array in the SpritesUnit to the specified data value.
func (sp *SpritesUnit) WriteMXc2(data uint8) {
	sp.mXc[2] = Sourced(srcSprite0+2, data)
	sp.beam.SetColorRegister(srcSprite0+2, sp.mXc[2])
}

// WriteMXc3 assigns the given data to the fourth index of the mXc array in the SpritesUnit.
func (sp *SpritesUnit) WriteMXc3(data uint8) {
	sp.mXc[3] = Sourced(srcSprite0+3, data)
	sp.beam.SetColorRegister(srcSprite0+3, sp.mXc[3])
}

// WriteMXc4 writes a uint8 value to the fifth element of the mXc array within the SpritesUnit struct.
func (sp *SpritesUnit) WriteMXc4(data uint8) {
	sp.mXc[4] = Sourced(srcSprite0+4, data)
	sp.beam.SetColorRegister(srcSprite0+4, sp.mXc[4])
}

// WriteMXc5 updates the fifth element of the mXc slice with the provided 8-bit unsigned integer data.
func (sp *SpritesUnit) WriteMXc5(data uint8) {
	sp.mXc[5] = Sourced(srcSprite0+5, data)
	sp.beam.SetColorRegister(srcSprite0+5, sp.mXc[5])
}

// WriteMXc6 writes the provided data to the 6th index of the mXc slice in the SpritesUnit.
func (sp *SpritesUnit) WriteMXc6(data uint8) {
	sp.mXc[6] = Sourced(srcSprite0+6, data)
	sp.beam.SetColorRegister(srcSprite0+6, sp.mXc[6])
}

// WriteMXc7 sets the 7th index of the mXc array to the provided uint8 data value.
func (sp *SpritesUnit) WriteMXc7(data uint8) {
	sp.mXc[7] = Sourced(srcSprite0+7, data)
	sp.beam.SetColorRegister(srcSprite0+7, sp.mXc[7])
}

// UpdateYExpansion adjusts the sprite's vertical expansion state based on the MYE register using an inversion technique.
func (sp *SpritesUnit) UpdateYExpansion() {
	// Invert y expansion FlipFlop in cycle 55 Phi2 (if MYE bit is set and DMA did not just start in cycle 55 Phi1)
	invert := sp.mye &^ sp.dmaStartedCycle55
	sp.yExpansion ^= invert
	sp.dmaStartedCycle55 = 0
}

// GetDMAFlag checks and returns the active DMA flag for the specified sprite(s) by performing a bitwise AND operation.
func (sp *SpritesUnit) GetDMAFlag(b uint8) uint8 {
	return sp.dmaFlags & b
}

// ActivateSprite sets the active sprite to the one specified by the index sNum.
func (sp *SpritesUnit) ActivateSprite(sNum uint8) {
	sp.active = sp.sprites[sNum]
}

// ReadPtr reads a sprite pointer from memory and sets the active sprite's pointer to the calculated address.
func (sp *SpritesUnit) ReadPtr(base uint16) {
	addrPtr := base | 0x03f8 | uint16(sp.active.num)
	ptr := sp.memory.ReadByte(addrPtr)
	sp.active.SetPtr(uint16(ptr) << 6)
}

// ReadData reads a byte of data from memory using the calculated address and sets it within the active SpriteUnit state.
func (sp *SpritesUnit) ReadData(bNum uint8) {
	addrData := (sp.active.counter & dataCounterLastByte) | sp.active.ptr
	data := sp.memory.ReadByte(addrData)
	sp.active.SetData(bNum, data)
}

// Phase2AccessStart records the s-access of sprite sNum in φ2 of this cycle (byte
// bNum, 0 or 2). φ2 comes after the CPU access, so it is completed by
// Phase2PreviousComplete at the start of the next VIC.Emulate.
func (sp *SpritesUnit) Phase2AccessStart(sNum uint8, bNum uint8, aecLow bool) {
	sp.phi2.Update(sNum, bNum, aecLow)
}

// Phase2PreviousComplete completes the s-access of φ2 (VICE sprite_dma_cycle_0/2). With
// the sprite DMA on and AEC low the VIC reads the memory; otherwise the CPU
// owns the bus (the 3 cycles after BA went low, or no DMA at all) and the
// data register takes the VIC internal bus: the value of a CPU access to a
// VIC register in this cycle, $FF otherwise (spriteenable2, sb_sprite_fetch).
// The data counter advances only with the DMA on.
//
//go:nosplit
func (sp *SpritesUnit) Phase2PreviousComplete(bus uint8) {
	if !sp.phi2.PendingAck() {
		return
	}
	sNum, bNum, aecLow := sp.phi2.Retrieve()
	sprite := sp.sprites[sNum]
	if sp.dmaFlags&sprite.Mask() == 0 {
		sprite.latch.SetData(bNum, bus)
		return
	}
	if aecLow {
		bus = sp.memory.ReadByte((sprite.counter & dataCounterLastByte) | sprite.ptr)
	}
	sprite.SetData(bNum, bus)
}

// IdleData is the s-access of φ1 (byte 1) of sprite sNum without the sprite
// DMA: the VIC does its idle access and the data register takes its byte
// (VICE vicii_fetch_idle).
func (sp *SpritesUnit) IdleData(sNum uint8, data uint8) {
	sp.sprites[sNum].latch.SetData(latchData1, data)
}

// UpdateDMA updates the Direct MemoryUnit Update (DMA) flags for sprites at the current raster line position.
// It resets the counter-base for active sprites and handles vertical expansion mode and line-specific configurations.
func (sp *SpritesUnit) UpdateDMA(rasterY uint16) {
	rasterYLow := uint8(rasterY & 0xff)
	for x := uint8(0); x < spritesNumber; x++ {
		sprite := sp.sprites[x]
		num := sprite.Number()
		mask := sprite.Mask()
		if ((sp.me & mask) != 0) && (rasterYLow == sp.mXy[num]) && ((sp.dmaFlags & mask) == 0) {
			sp.dmaFlags |= mask
			sp.dmaStartedCycle55 |= mask
			sprite.ResetCounterBase()
			if (sp.mye & mask) != 0 {
				sp.yExpansion &= ^mask
			}
		}
	}
}

// TryIncrementCounterBase samples each sprite's Y-expansion flip-flop in cycle 15 for the 2-phase MC -> MCBASE update.
func (sp *SpritesUnit) TryIncrementCounterBase() {
	for x := uint8(0); x < spritesNumber; x++ {
		sprite := sp.sprites[x]
		mask := sprite.Mask()
		if (sp.yExpansion & mask) != 0 {
			sprite.IncrementCounterBase()
		} else {
			sprite.counterIncrement = 0
		}
	}
}

// CommitIncrementCounterBase completes the MC -> MCBASE update in cycle 16 (including sprite crunch) and clears DMA at MCBASE == 63.
func (sp *SpritesUnit) CommitIncrementCounterBase() {
	for x := uint8(0); x < spritesNumber; x++ {
		sprite := sp.sprites[x]
		mask := sprite.Mask()
		var done bool
		if (sp.yExpansion & mask) != 0 {
			if sprite.counterIncrement != 0 {
				done = sprite.CommitIncrementCounterBase()
			} else {
				done = sprite.CrunchCounterBase()
			}
		} else {
			sprite.counterIncrement = 0
			done = (sprite.counterBase & dataCounterLastByte) == dataCounterLastByte
		}
		if done {
			sp.dmaFlags &= ^mask
		}
	}
}

// PrepareSpriteFlags updates the current sprite display flags based on DMA activity and the current raster line position.
func (sp *SpritesUnit) PrepareSpriteFlags(rasterY uint16) {
	rasterYLow := uint8(rasterY & 0xff)
	for x := uint8(0); x < spritesNumber; x++ {
		sprite := sp.sprites[x]
		num := sprite.Number()
		mask := sprite.Mask()
		sprite.CommitCounterBase()
		// display check (cycle 58, VICE check_sprite_display): DMA on, Y
		// match and the sprite still enabled in $D015 (spriteenable 1/2/4)
		if ((sp.dmaFlags & mask) != 0) && ((sp.me & mask) != 0) && (rasterYLow == sp.mXy[num]) {
			sp.currentSpriteFlags |= mask
		}
	}
	// the result becomes the set of pending sprites at pixel 4 of the column
	// of this cycle (Phase2)
	sp.displayCheck = true
}

// CommitSpriteFlags updates the display flags for sprites by checking and clearing flags based on DMA activity status.
// It determines which sprites are currently active for display based on DMA and counter-status.
func (sp *SpritesUnit) CommitSpriteFlags() {
	sp.spriteFlags = sp.currentSpriteFlags
	for x := uint8(0); x < spritesNumber; x++ {
		sprite := sp.sprites[x]
		mask := sprite.Mask()
		if ((sp.currentSpriteFlags & mask) != 0) && ((sp.dmaFlags & mask) == 0) {
			sp.currentSpriteFlags &= ^mask
		}
	}
}

// computeColumnXMatch evaluates the X comparator positions only for sprites pending on this line
// (or becoming pending at cycle 58 displayCheck) and records into sp.column.xPos only those falling
// within the 8-pixel column [x0, x0+8), returning their bitmask.
//
//go:nosplit
func (sp *SpritesUnit) computeColumnXMatch(x0 int, wrap bool) uint8 {
	cand := sp.lineFlags
	if sp.displayCheck {
		cand |= sp.currentSpriteFlags
	}
	if cand == 0 {
		return 0
	}
	t := sp.column
	var xMatch uint8
	if wrap {
		wrapBase := sp.xLimit - int(spritesNumber)
		for m := cand; m != 0; m &= m - 1 {
			sNum := uint8(mathbits.TrailingZeros8(m))
			rawX := int(sp.mXx[sNum])
			if rawX < sp.xLimit {
				pos := rawX - wrapBase
				if uint(pos-x0) < characterPixelWidth {
					t.xPos[sNum&spritesMask] = pos
					xMatch |= m & -m
				}
			}
		}
		return xMatch
	}
	for m := cand; m != 0; m &= m - 1 {
		sNum := uint8(mathbits.TrailingZeros8(m))
		rawX := int(sp.mXx[sNum])
		if rawX < sp.xLimit {
			pos := rawX + int(spritesNumber)
			if uint(pos-x0) < characterPixelWidth {
				t.xPos[sNum&spritesMask] = pos
				xMatch |= m & -m
			}
		}
	}
	return xMatch
}

// DrawColumn generates the pixels of the sprites for the beam column
// starting at x0 (8 pixels, called in every drawn cycle right after the
// graphics), with the register values of this cycle: X (start of the sprite),
// colors, multicolor/expansion/priority bits as latched by the chip. The
// collisions found in this column are committed at the start of the next cycle
// (VIC.Emulate): a CPU read in this cycle does not see them yet, as on the
// chip (VICE spritecollisions/*-collision-cycle).
//
//go:nosplit
func (sp *SpritesUnit) DrawColumn(vc uint16, displayAccess bool, x0 int) {
	//inDisplay := x0 >= 32 && x0 <= 344 && displayAccess && vc > 0
	xMatch := sp.computeColumnXMatch(x0, x0 <= 0)
	sp.drawColumn8Phi1(x0, xMatch, vc, displayAccess)
}

// StepHBlank advances the sprites across a pre-display HBLANK cycle [x0, x0+8)
// in cycles 1..12 (x0 in [-96..-8], matching VIC X coordinates [xLimit-104..xLimit-9]).
//
//go:nosplit
func (sp *SpritesUnit) StepHBlank(x0 int) {
	xMatch := sp.computeColumnXMatch(x0, true)
	sp.drawColumn8Phi1(x0, xMatch, 0, true)
}

// StepOffscreen advances the sprites across an off-screen HBLANK beam range
// [lineWidth+offsetFromRight, end), detecting off-screen collisions per cycle.
//
//go:nosplit
func (sp *SpritesUnit) StepOffscreen(offsetFromRight int) {
	x0 := sp.lineWidth + offsetFromRight
	xMatch := sp.computeColumnXMatch(x0, false)
	sp.drawColumn8Phi1(x0, xMatch, 0, false)
}

// Phase2 generates the φ2 half of the column of the cycle (pixels 4-7),
// after the CPU access, with the bits the chip latches there: $D01B/$D01D
// before pixel 6, $D01C before pixel 7 (6569: a toggled bit resets the
// multicolor flip-flop of the sprite). Called by VIC.Emulate
// before the next cycle.
//
//go:nosplit
func (sp *SpritesUnit) Phase2() {
	t := sp.column
	if !t.PendingAck() {
		return
	}
	// pixel 4 of the cycle of the display check: the sprites displayed on
	// the next line become pending (sprite_pending_bits), so a sprite
	// whose X is still ahead of the beam starts on this line with the data
	// just fetched (sb_sprite_fetch, spritegap)
	if t.displayCheck {
		sp.lineFlags = sp.currentSpriteFlags
	}
	set, pendingMatch := sp.activeSprites(t.xMatch, t.dmaPtr, t.dmaData)
	if set == 0 {
		return
	}
	xMatch, dmaPtr, dmaData, vc, displayAccess := t.xMatch, t.dmaPtr, t.dmaData, t.vc, t.displayAccess
	col1 := t.colStart
	col8 := col1 + characterPixelWidth
	col4 := col1 + phase2Pixel
	// Fast path (>99.9% of cycles): no mid-cycle change to $D01B, $D01C, or $D01D,
	// so pixels [4..8) share identical latches and render in a single pass.
	if ((sp.mdp ^ sp.latchMdp) | (sp.mxe ^ sp.latchMxe) | (sp.mmc ^ sp.latchMmc)) == 0 {
		sp.drawSprites(set, pendingMatch, col1, col4, col8, xMatch, dmaPtr, dmaData, vc, displayAccess)
		return
	}

	col6 := col1 + spriteLatchPixel
	col7 := col1 + spriteLatchMcPixel
	// pixels 4-5: bits latched in the previous cycle
	sp.drawSprites(set, pendingMatch, col1, col4, col6, xMatch, dmaPtr, dmaData, vc, displayAccess)
	sp.latchMdp = sp.mdp
	sp.latchMxe = sp.mxe
	sp.drawSprites(set, pendingMatch, col1, col6, col7, xMatch, dmaPtr, dmaData, vc, displayAccess)
	if toggled := sp.mmc ^ sp.latchMmc; toggled != 0 {
		for m := toggled; m != 0; m &= m - 1 {
			sNum := uint8(mathbits.TrailingZeros8(m))
			sp.sprites[sNum].ClearMultiColorFlop()
		}
		sp.latchMmc = sp.mmc
	}
	sp.drawSprites(set, pendingMatch, col1, col7, col8, xMatch, dmaPtr, dmaData, vc, displayAccess)
}

// activeSprites returns the set of active sprites for the current cycle.
//
//go:nosplit
func (sp *SpritesUnit) activeSprites(xMatch, dmaPtr, dmaData uint8) (uint8, uint8) {
	pendingMatch := sp.lineFlags & xMatch
	set := pendingMatch | sp.spritesActive | dmaPtr | dmaData
	return set, pendingMatch
}

// drawColumn8Phi1 generates the φ1 half of the sprite pixels of the column [x0, x1)
// of this cycle (pixels 0-3); the rest is generated in φ2 (Phase2). The
// sprite DMA cycles marked in this cycle belong to this column.
//
//go:nosplit
func (sp *SpritesUnit) drawColumn8Phi1(colStart int, xMatch uint8, vc uint16, displayAccess bool) {
	dmaPtr, dmaData, displayCheck := sp.dmaPtr, sp.dmaData, sp.displayCheck
	if set, pendingMatch := sp.activeSprites(xMatch, dmaPtr, dmaData); set > 0 {
		sp.drawSprites(set, pendingMatch, colStart, colStart, colStart+phase2Pixel, xMatch, dmaPtr, dmaData, vc, displayAccess)
	}
	sp.column.Update(colStart, xMatch, vc, dmaPtr, dmaData, displayCheck, displayAccess)
	sp.dmaPtr = 0
	sp.dmaData = 0
	sp.displayCheck = false
}

// drawSprites generates the pixels [x0, x1) of the sprites that are
// starting in this column (lineFlags & xMatch), actively shifting (spritesActive),
// or in one of their DMA cycles (dmaPtr | dmaData), using register bit-scanning
// and fully inlined per-pixel collision/beam emission.
//
//go:nosplit
func (sp *SpritesUnit) drawSprites(set, pendingMatch uint8, colStart, x0, x1 int, xMatch, dmaPtr, dmaData uint8, vc uint16, displayAccess bool) {
	clx := sp.collisions
	beam := sp.beam
	xPos := &sp.column.xPos
	mm0, mm1 := sp.mm0, sp.mm1
	drawn := false

	for m := set; m != 0; m &= m - 1 {
		sNum := uint8(mathbits.TrailingZeros8(m))
		mask := m & -m
		sprite := sp.sprites[sNum]
		sr := sprite.sr
		multiColor := sp.latchMmc&mask != 0
		behind := sp.latchMdp&mask != 0
		expandH := sp.latchMxe&mask != 0
		hasDmaPtr := dmaPtr&mask != 0
		hasDmaData := dmaData&mask != 0
		spriteColor := sp.mXc[sNum]

		if !hasDmaPtr && !hasDmaData {
			// FAST PATH: DMA off across [x0, x1)
			startX := x0
			if !sprite.active {
				posX := xPos[sNum&spritesMask]
				if (pendingMatch&mask) == 0 || sprite.halted || posX < x0 || posX >= x1 {
					sp.spritesActive &^= mask
					continue
				}
				startX = posX
				sprite.active = true
				sr.Start()
			}

			if sprite.halted {
				if sr.data == 0 && sr.pixel == 0 {
					sprite.active = false
				} else if px := sr.pixel; px != 0 {
					c := Select4(0, mm0, spriteColor, mm1, px)
					for x := startX; x < x1; x++ {
						if clx.arbitrateSprite(x, mask, behind) {
							beam.Draw(x, c)
							drawn = true
						}
					}
				}
			} else if !multiColor && !expandH && sr.expFlop {
				// Tight register-resident Hires unexpanded loop.
				data := sr.data
				px := sr.pixel
				for x := startX; x < x1; x++ {
					if data == 0 && px == 0 {
						sprite.active = false
						break
					}
					if int32(data) < 0 {
						px = 2
						if clx.arbitrateSprite(x, mask, behind) {
							beam.Draw(x, spriteColor)
							drawn = true
						}
					} else {
						px = 0
					}
					data <<= 1
				}
				sr.data = data
				sr.pixel = px
			} else {
				for x := startX; x < x1; x++ {
					if sr.data == 0 && sr.pixel == 0 {
						sprite.active = false
						break
					}
					if px := sr.Step(multiColor, expandH); px != 0 {
						if clx.arbitrateSprite(x, mask, behind) {
							beam.Draw(x, Select4(0, mm0, spriteColor, mm1, px))
							drawn = true
						}
					}
				}
			}

			if sprite.active {
				sp.spritesActive |= mask
			} else {
				sp.spritesActive &^= mask
			}
			continue
		}

		// SLOW PATH: DMA active on [x0, x1)
		spritePending := (pendingMatch & mask) != 0
		posX := xPos[sNum&spritesMask]
		for x := x0; x < x1; x++ {
			pxMultiColor := multiColor
			switch x - colStart {
			case dmaDeactivatePixel:
				sprite.active = sprite.active && !hasDmaData
				pxMultiColor = multiColor && !hasDmaPtr
			case dmaHaltPixel:
				sprite.halted = sprite.halted || hasDmaPtr
			case dmaLoadPixel:
				if hasDmaData {
					sr.LoadData(sprite.latch.GetData())
				}
			case dmaResumePixel:
				sprite.halted = sprite.halted && !hasDmaData
			}

			if !sprite.active {
				if spritePending && !sprite.halted && x == posX {
					sprite.active = true
					sr.Start()
				} else {
					continue
				}
			}
			if sr.data == 0 && sr.pixel == 0 {
				sprite.active = false
				continue
			}
			var pixel uint8
			if sprite.halted {
				pixel = sr.pixel
			} else {
				pixel = sr.Step(pxMultiColor, expandH)
			}
			if pixel != 0 {
				if clx.arbitrateSprite(x, mask, behind) {
					beam.Draw(x, Select4(0, mm0, spriteColor, mm1, pixel))
					drawn = true
				}
			}
		}

		if sprite.active {
			sp.spritesActive |= mask
		} else {
			sp.spritesActive &^= mask
		}
	}

	if drawn && displayAccess && vc > 0 {
		if x0 >= 32 && x0 <= 344 {
			vcIndex := (vc - 1) & 0x03ff
			sp.textBuffer.Set(vcIndex, '*')
		}
	}
}
