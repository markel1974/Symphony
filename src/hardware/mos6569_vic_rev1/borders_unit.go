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
	column             int    // border column of the current cycle (-1: none)
	dyTop              uint16 // Comparison values for borders logic
	dyBottom           uint16 // Comparison values for borders logic
	horizontalFlipFlop uint8
	ffBeforePx7        uint8 // horizontalFlipFlop value on pixels 0..6 of cycle 17 / cycle 55
	cycleStage         uint8 // active X-comparator pixel-7 stage in the current cycle
	verticalFlipFlop   uint8
	ec                 uint8 // VIC register - border
	columnSel          bool  // columnSel indicates whether column selection mode is enabled.
	den                bool  // den bit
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
	b.ffBeforePx7 = 0
	b.cycleStage = borderStageNone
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
	case borderStageCycle55:
		b.horizontalFlipFlop = b.ffBeforePx7
		if !b.columnSel {
			b.horizontalFlipFlop = 1
		}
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

// updateVFF evaluates the vertical border comparators without the intra-cycle
// φ2 Cycle-17 re-evaluation (used during φ1 before BeginColumn).
//
//go:nosplit
func (b *BordersUnit) updateVFF(rasterY uint16) {
	if b.dyBottom == rasterY {
		b.verticalFlipFlop = 1
	} else if b.dyTop == rasterY && b.den {
		b.verticalFlipFlop = 0
	}
}

// Column38Update updates the sequencer state for column 38 based on the horizontal and vertical flip-flop states.
// Note: on the MOS 6569, the 38-column left comparison (X=$01F, beam x=39) already occurred on pixel 7 of cycle 17.
//
//go:nosplit
func (b *BordersUnit) Column38Update(rasterY uint16) {
	b.updateVFF(rasterY)
}

// Column40Update evaluates the left horizontal border comparators in cycle 17 (beam x=32..39):
//   - CSEL=1 (40 columns): X=$018 -> beam x=32 (pixel 0 of cycle 17)
//   - CSEL=0 (38 columns): X=$01F -> beam x=39 (pixel 7 of cycle 17)
//
//go:nosplit
func (b *BordersUnit) Column40Update(rasterY uint16) {
	b.updateVFF(rasterY)
	ff := b.horizontalFlipFlop
	if b.verticalFlipFlop == 0 {
		if b.columnSel {
			ff = 0
		}
		b.horizontalFlipFlop = 0
	}
	b.ffBeforePx7 = ff
	b.cycleStage = borderStageCycle17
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

// drawPhi1 writes the φ1 half (pixels 0..3) of a border column.
// On pixels 0..3 (all < pixel 7), the active flip-flop is uniform across all 4 pixels.
//
//go:nosplit
func (b *BordersUnit) drawPhi1() {
	ff := b.horizontalFlipFlop
	if b.cycleStage != borderStageNone {
		ff = b.ffBeforePx7
	}
	if ff == 0 {
		return
	}
	offset := b.column << 3
	c := Sourced(srcEC, b.ec)
	beam := b.beam
	if offset <= beam.lineWidth-4 && offset >= beam.resolved {
		beam.pixels32[(uint(offset)&pixelsMask)>>2] = uint32(c) * 0x01010101
		if end := offset + 4; end > beam.drawnEnd {
			beam.drawnEnd = end
		}
		return
	}
	beam.Draw4(offset, c, c, c, c)
}

// drawPhi2 writes the φ2 half (pixels 4..7) of a border column.
// Pixels 4..6 share ffBefore (when cycleStage != borderStageNone), while pixel 7 uses horizontalFlipFlop.
//
//go:nosplit
func (b *BordersUnit) drawPhi2() {
	ffMain := b.horizontalFlipFlop != 0
	ffBefore := ffMain
	if b.cycleStage != borderStageNone {
		ffBefore = b.ffBeforePx7 != 0
	}
	if !ffBefore && !ffMain {
		return
	}
	offset := (b.column << 3) + phase2Pixel
	c := Sourced(srcEC, b.ec)
	beam := b.beam
	if ffBefore != ffMain {
		if ffBefore {
			beam.Draw(offset, c)
			beam.Draw(offset+1, c)
			beam.Draw(offset+2, c)
		} else {
			beam.Draw(offset+3, c)
		}
		return
	}
	if offset <= beam.lineWidth-4 && offset >= beam.resolved {
		beam.pixels32[(uint(offset)&pixelsMask)>>2] = uint32(c) * 0x01010101
		if end := offset + 4; end > beam.drawnEnd {
			beam.drawnEnd = end
		}
		return
	}
	beam.Draw4(offset, c, c, c, c)
}

// DrawColumn outputs the φ1 half (pixels 0-3) of the border column of this
// cycle, over the graphics and the sprites of the same pixels.
//
//go:nosplit
func (b *BordersUnit) DrawColumn() {
	if (b.horizontalFlipFlop|b.ffBeforePx7) != 0 && b.column >= 0 {
		b.drawPhi1()
	}
}

// Phase2 outputs the φ2 half (pixels 4-7) of the border column of the cycle,
// after the CPU access: pixel 7 sees a $D016/$D011 write of this cycle
// (SetColumnSel, UpdateVerticalFlipFlop). Called by VIC.Emulate before the
// next cycle.
//
//go:nosplit
func (b *BordersUnit) Phase2() {
	if (b.horizontalFlipFlop|b.ffBeforePx7) != 0 && b.column >= 0 {
		b.drawPhi2()
	}
}

// UpdateVerticalFlipFlop updates the vertical border flip-flop state based on the current raster Y coordinate and control flags.
//
//go:nosplit
func (b *BordersUnit) UpdateVerticalFlipFlop(rasterY uint16) {
	b.updateVFF(rasterY)
	if b.cycleStage == borderStageCycle17 && b.column >= 0 {
		b.horizontalFlipFlop = b.ffBeforePx7
		if !b.columnSel && b.verticalFlipFlop == 0 {
			b.horizontalFlipFlop = 0
		}
	}
}

// VerticalFlipFlop returns true if the vertical border flip-flop is set; otherwise, it returns false.
func (b *BordersUnit) VerticalFlipFlop() bool {
	return b.verticalFlipFlop != 0
}
