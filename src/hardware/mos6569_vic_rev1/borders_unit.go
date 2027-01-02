package mos6569

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// borderWidth: pixels of a border column (one cycle).
const borderWidth = 8

// Border cycle stages for intra-cycle Phi2 $D016/$D011 updates on pixel 7
// comparators (X=$01F at beam x=39 in cycle 17, X=$14F at beam x=343 in cycle 55).
const (
	borderStageNone uint8 = iota
	borderStageCycle17
	borderStageCycle55
)

// BordersUnit is a type responsible for managing and updating border data, configurations, and states for a display system.
type BordersUnit struct {
	*component.BaseComponent
	reflect            *BordersUnitReflect
	beam               *RasterBeam
	horizontalFlipFlop uint8
	verticalFlipFlop   uint8
	column             int    // border column of the current cycle (-1: none)
	cycleStage         uint8  // active X-comparator pixel-7 stage in the current cycle
	ffBeforePx7        uint8  // horizontalFlipFlop value on pixels 0..6 of cycle 17 / cycle 55
	columnSel          bool   // columnSel indicates whether column selection mode is enabled.
	dyTop              uint16 // Comparison values for borders logic
	dyBottom           uint16 // Comparison values for borders logic
	ec                 uint8  // VIC register - border
	den                bool   // den bit

	// Precomputed masks for φ1 (p0=0) and φ2 (p0=4) halves.
	// Each is a 4-bit mask of which pixels have the border flip-flop set.
	// Recomputed when horizontalFlipFlop, ffBeforePx7, or cycleStage change.
	maskPhase1 uint8
	maskPhase2 uint8
	masksDirty bool
}

// NewBorder initializes and returns a new BordersUnit object using the provided VIC core and display buffer interface.
// It configures left, right, center, and sequencer states based on display buffer properties.
func NewBorder(parent references.IComponent, factory references.IComponentFactory, label string, instance int, beam *RasterBeam, displayX int) *BordersUnit {
	gr := &BordersUnit{
		BaseComponent:      component.NewBaseComponent(),
		beam:               beam,
		ec:                 0,
		horizontalFlipFlop: 0,
		verticalFlipFlop:   0,
		dyTop:              0,
		dyBottom:           0,
		columnSel:          false,
		den:                false,
		column:             -1,
	}
	gr.BaseComponent.Register(factory, parent, "borderUnit", instance, gr, references.IdInternalComponent(label, instance, "BorderUnit"))
	gr.reflect = NewBordersUnitReflect(gr)
	return gr
}

// Setup initializes the BordersUnit instance and prepares it for operation. It returns an error if the setup fails.
func (b *BordersUnit) Setup() error {
	return nil
}

// Connect establishes the necessary connections or associations for the BordersUnit instance and returns an error if it fails.
func (b *BordersUnit) Connect() error {
	return nil
}

// EmulationRequired checks if emulation is required for the BordersUnit instance, always returning false.
func (b *BordersUnit) EmulationRequired() bool {
	return false
}

// Emulate performs the main emulation logic for the BordersUnit instance, processing updates and managing its internal state.
func (b *BordersUnit) Emulate() {
}

// Internal returns true if the internal border logic is currently active.
func (b *BordersUnit) Internal() bool {
	return true
}

// Reset clears and reinitializes the internal state of the BordersUnit instance, preparing it for further operations.
func (b *BordersUnit) Reset() {
}

// ReadEc returns the `ec` field of the BordersUnit structure combined with the binary OR operation to add a `0xf0` bitmask.
func (b *BordersUnit) ReadEc() uint8 {
	return b.ec | 0xf0
}

// WriteEc sets the value of the ec field in the BordersUnit object using the provided uint8 data.
func (b *BordersUnit) WriteEc(data uint8) {
	b.ec = data
	b.beam.SetColorRegister(srcEC, data)
}

// NewCycle starts a cycle: no column sampled yet.
//
//go:nosplit
func (b *BordersUnit) NewCycle() {
	b.column = -1
	b.cycleStage = borderStageNone
	b.masksDirty = true
}

// SetColumnSel sets the column selection mode to the specified state, enabling or disabling related behaviors.
// When called during Phi2 of cycle 17 (X=$01F, beam x=39) or cycle 55 (X=$14F, beam x=343),
// pixel 7 of that cycle has not been reached yet and is re-evaluated with the new CSEL state.
//
//go:nosplit
func (b *BordersUnit) SetColumnSel(columnSel bool) {
	b.columnSel = columnSel
	switch b.cycleStage {
	case borderStageCycle17:
		b.horizontalFlipFlop = b.ffBeforePx7
		if !b.columnSel && b.verticalFlipFlop == 0 {
			b.horizontalFlipFlop = 0
		}
		b.masksDirty = true
	case borderStageCycle55:
		b.horizontalFlipFlop = b.ffBeforePx7
		if !b.columnSel {
			b.horizontalFlipFlop = 1
		}
		b.masksDirty = true
	}
}

// SetDYTop sets the top comparison value for the vertical border logic, used in determining vertical flip-flop behavior.
func (b *BordersUnit) SetDYTop(top uint16) {
	b.dyTop = top
}

// SetDYBottom sets the bottom comparison value for the vertical border logic to the provided value.
func (b *BordersUnit) SetDYBottom(bottom uint16) {
	b.dyBottom = bottom
}

// Column38Update updates the sequencer state for column 38 based on the horizontal and vertical flip-flop states.
// Note: on the MOS 6569, the 38-column left comparison (X=$01F, beam x=39) already occurred on pixel 7 of cycle 17.
//
//go:nosplit
func (b *BordersUnit) Column38Update(rasterY uint16) {
	b.UpdateVerticalFlipFlop(rasterY)
}

// Column40Update evaluates the left horizontal border comparators in cycle 17 (beam x=32..39):
//   - CSEL=1 (40 columns): X=$018 -> beam x=32 (pixel 0 of cycle 17)
//   - CSEL=0 (38 columns): X=$01F -> beam x=39 (pixel 7 of cycle 17)
//
//go:nosplit
func (b *BordersUnit) Column40Update(rasterY uint16) {
	b.UpdateVerticalFlipFlop(rasterY)
	if b.columnSel && b.verticalFlipFlop == 0 {
		b.horizontalFlipFlop = 0
	}
	b.ffBeforePx7 = b.horizontalFlipFlop
	b.cycleStage = borderStageCycle17
	if !b.columnSel && b.verticalFlipFlop == 0 {
		b.horizontalFlipFlop = 0
	}
	b.masksDirty = true
}

// Column55Apply evaluates the 38-column right border comparator in cycle 55 (X=$14F -> beam x=343, pixel 7 of cycle 55).
//
//go:nosplit
func (b *BordersUnit) Column55Apply() {
	b.ffBeforePx7 = b.horizontalFlipFlop
	b.cycleStage = borderStageCycle55
	if !b.columnSel {
		b.horizontalFlipFlop = 1
	}
	b.masksDirty = true
}

// Column38Apply updates the sequence state for the mid-right border bit in cycle 56.
// Note: on the MOS 6569, X=$14F (beam x=343) already occurred on pixel 7 of cycle 55.
func (b *BordersUnit) Column38Apply() {
}

// Column40Apply evaluates the 40-column right border comparator in cycle 57 (X=$158 -> beam x=352, pixel 0 of cycle 57).
//
//go:nosplit
func (b *BordersUnit) Column40Apply() {
	if b.columnSel {
		b.horizontalFlipFlop = 1
	}
	b.masksDirty = true
}

// SetDen sets the value of the den property in the BordersUnit instance.
func (b *BordersUnit) SetDen(den bool) {
	b.den = den
}

// GetDen returns the value of the den property from the BordersUnit receiver.
func (b *BordersUnit) GetDen() bool {
	return b.den
}

// BeginColumn records the border column of this cycle (column idx of the line, beam x = idx * 8).
//
//go:nosplit
func (b *BordersUnit) BeginColumn(idx uint8) {
	b.column = int(idx)
}

// flipFlopAt returns the main border flip-flop at pixel p of the column of
// this cycle: in cycles 17/55 the 38-column comparator switches it at pixel 7.
//
//	func (b *BordersUnit) flipFlopAt(p int) uint8 {
//		if p < borderWidth-1 && (b.cycleStage == borderStageCycle17 || b.cycleStage == borderStageCycle55) {
//			return b.ffBeforePx7
//		}
//		return b.horizontalFlipFlop
//	}
//

// getMask returns the 4-bit border flip-flop mask for pixels [p0, p0+4).
// Uses precomputed masks for fast lookup. Recomputes lazily if state changed.
//
//go:nosplit
func (b *BordersUnit) getMask(p0 int) uint8 {
	if b.masksDirty {
		b.recomputeMasks()
		b.masksDirty = false
	}
	if p0 == 0 {
		return b.maskPhase1
	}
	return b.maskPhase2
}

// recomputeMasks recomputes the precomputed border masks for φ1 and φ2 halves.
// Call this whenever horizontalFlipFlop, ffBeforePx7, or cycleStage changes.
//
//go:nosplit
func (b *BordersUnit) recomputeMasks() {
	isStage17Or55 := b.cycleStage == borderStageCycle17 || b.cycleStage == borderStageCycle55
	ffBefore := b.ffBeforePx7
	ffMain := b.horizontalFlipFlop

	// Phase 1: pixels 0,1,2,3 (all < 7)
	if isStage17Or55 {
		b.maskPhase1 = ffBefore | (ffBefore << 1) | (ffBefore << 2) | (ffBefore << 3)
	} else {
		b.maskPhase1 = ffMain | (ffMain << 1) | (ffMain << 2) | (ffMain << 3)
	}

	// Phase 2: pixels 4,5,6,7 (only 4,5,6 < 7; pixel 7 uses ffMain)
	if isStage17Or55 {
		b.maskPhase2 = ffBefore | (ffBefore << 1) | (ffBefore << 2) | ffMain
	} else {
		b.maskPhase2 = ffMain | (ffMain << 1) | (ffMain << 2) | ffMain
	}
}

// draw4 outputs the border over the pixels [p0, p1) of the column of this
// cycle where the main border flip-flop is set. The pixels carry $D020 into
// the color resolution stage of the beam.
//
//go:nosplit
func (b *BordersUnit) draw(mask uint8, p0 int) {
	base := b.column * borderWidth
	offset := base + p0
	c := Sourced(srcEC, b.ec)
	if mask == 0xf { // FAST: bordo completamente chiuso
		b.beam.Draw4(offset, c, c, c, c)
		return
	}
	// SLOW: transizione di bordo (solo 1..3 pixel attivi)
	if mask&1 != 0 {
		b.beam.Draw(offset, c)
	}
	if mask&2 != 0 {
		b.beam.Draw(offset+1, c)
	}
	if mask&4 != 0 {
		b.beam.Draw(offset+2, c)
	}
	if mask&8 != 0 {
		b.beam.Draw(offset+3, c)
	}
}

// DrawColumn outputs the φ1 half (pixels 0-3) of the border column of this
// cycle, over the graphics and the sprites of the same pixels.
//
//go:nosplit
func (b *BordersUnit) DrawColumn() {
	if b.column < 0 {
		return
	}
	if mask := b.getMask(0); mask > 0 {
		b.draw(mask, 0)
	}
}

// Phase2 outputs the φ2 half (pixels 4-7) of the border column of the cycle,
// after the CPU access: pixel 7 sees a $D016/$D011 write of this cycle
// (SetColumnSel, UpdateVerticalFlipFlop). Called by VIC.Emulate before the
// next cycle.
//
//go:nosplit
func (b *BordersUnit) Phase2() {
	if b.column < 0 {
		return
	}
	if mask := b.getMask(phase2Pixel); mask > 0 {
		b.draw(mask, phase2Pixel)
	}
}

// UpdateVerticalFlipFlop updates the vertical border flip-flop state based on the current raster Y coordinate and control flags.
//
//go:nosplit
func (b *BordersUnit) UpdateVerticalFlipFlop(rasterY uint16) {
	// The border unit: vertical border comparators are active every cycle.
	if b.dyBottom == rasterY {
		b.verticalFlipFlop = 1
	} else if b.dyTop == rasterY && b.den {
		b.verticalFlipFlop = 0
	}
	if b.cycleStage == borderStageCycle17 && b.column >= 0 {
		b.horizontalFlipFlop = b.ffBeforePx7
		if !b.columnSel && b.verticalFlipFlop == 0 {
			b.horizontalFlipFlop = 0
		}
		b.masksDirty = true
	}
}

// VerticalFlipFlop returns true if the vertical border flip-flop is set; otherwise, it returns false.
func (b *BordersUnit) VerticalFlipFlop() bool {
	return b.verticalFlipFlop != 0
}
