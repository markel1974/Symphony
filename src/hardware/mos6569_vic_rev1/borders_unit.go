package mos6569

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// borderWidth defines the width of each border segment in pixels.
// borderCountMax determines the maximum number of border segments that can fit horizontally on the display.
// borderCount specifies the predefined number of border segments currently being used.
const (
	borderWidth = 8
	borderCount = 4
)

// Border bit constants represent various positions within a layout or grid, using increasing iota values.
const (
	borderBitLeft = iota
	borderBitMidLeft
	borderBitCenter
	borderBitMidRight
	borderBitRight
)

// sequencerLength defines the size of the sequencer array, calculated as 2^5, providing 32 possible states.
const (
	borderSequencerMax   = 1 << 5
	borderSequencerCount = 1 << 8
	borderColorCount     = 1 << 8
)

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
	colors             [borderColorCount * borderWidth]uint8 // border color of every pixel of the line
	mask               [borderColorCount * borderWidth]uint8 // border active flag (0/1) of every pixel of the line
	displayWidth       int
	acquired           int   // column whose color was sampled in the current cycle (-1: none)
	cycleStage         uint8 // active X-comparator pixel-7 stage in the current cycle
	ffBeforePx7        uint8 // horizontalFlipFlop value on pixels 0..6 of cycle 17 / cycle 55
	left               []int
	midLeft            int
	center             []int
	midRight           int
	right              []int
	sequencer          [borderSequencerCount][]func()
	sequencerState     uint8
	columnSel          bool   // columnSel indicates whether column selection mode is enabled.
	dyTop              uint16 // Comparison values for borders logic
	dyBottom           uint16 // Comparison values for borders logic
	ec                 uint8  // VIC register - border
	den                bool   // den bit
}

// NewBorder initializes and returns a new BordersUnit object using the provided VIC core and display buffer interface.
// It configures left, right, center, and sequencer states based on display buffer properties.
func NewBorder(parent references.IComponent, factory references.IComponentFactory, label string, instance int, beam *RasterBeam, displayX int) *BordersUnit {
	borderCountMax := displayX / borderWidth
	gr := &BordersUnit{
		BaseComponent:      component.NewBaseComponent(),
		beam:               beam,
		displayWidth:       displayX,
		ec:                 0,
		horizontalFlipFlop: 0,
		verticalFlipFlop:   0,
		sequencerState:     0,
		dyTop:              0,
		dyBottom:           0,
		columnSel:          false,
		den:                false,
		acquired:           -1,
	}
	for x := 0; x < borderCount; x++ {
		gr.left = append(gr.left, x)
	}
	for x := borderCount - 1; x >= 0; x-- {
		gr.right = append(gr.right, (borderCountMax-1)-x)
	}
	gr.midLeft = gr.left[len(gr.left)-1] + 1
	gr.midRight = gr.right[0] - 1
	for x := gr.midLeft + 1; x < gr.midRight; x++ {
		gr.center = append(gr.center, x)
	}
	gr.sequencer = gr.createSequencer()
	//gr.BaseComponent.Register(factory, parent, "borderUnit", instance, gr, references.IdInternalComponent(label, instance, "BorderUnit"))
	gr.reflect = NewBordersUnitReflect(gr, factory, parent, "borderUnit", instance, references.IdInternalComponent(label, instance, "BorderUnit"))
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
	// the column of this cycle was sampled before the CPU write: on the chip
	// the new color is output from pixel colorWriteDelay of the cycle
	if b.acquired >= 0 {
		base := b.acquired * borderWidth
		for x := base + colorWriteDelay; x < base+borderWidth; x++ {
			b.colors[x] = data & colorMax
		}
	}
}

// NewCycle starts a cycle: no column sampled yet.
//
//go:nosplit
func (b *BordersUnit) NewCycle() {
	b.acquired = -1
	b.cycleStage = borderStageNone
}

// SetColumnSel sets the column selection mode to the specified state, enabling or disabling related behaviors.
// When called during Phi2 of cycle 17 (X=$01F, beam x=39) or cycle 55 (X=$14F, beam x=343),
// pixel 7 of that cycle has not been reached yet and is re-evaluated with the new CSEL state.
func (b *BordersUnit) SetColumnSel(columnSel bool) {
	b.columnSel = columnSel
	switch b.cycleStage {
	case borderStageCycle17:
		b.horizontalFlipFlop = b.ffBeforePx7
		if !b.columnSel && b.verticalFlipFlop == 0 {
			b.horizontalFlipFlop = 0
		}
		if b.acquired >= 0 {
			b.mask[b.acquired*borderWidth+borderWidth-1] = b.horizontalFlipFlop
		}
	case borderStageCycle55:
		b.horizontalFlipFlop = b.ffBeforePx7
		if !b.columnSel {
			b.horizontalFlipFlop = 1
		}
		if b.acquired >= 0 {
			b.mask[b.acquired*borderWidth+borderWidth-1] = b.horizontalFlipFlop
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

// ColumnInitialize resets and updates the sequencerState based on the horizontalFlipFlop value for the left border bit.
func (b *BordersUnit) ColumnInitialize() {
	const bitNumber = borderBitLeft
	b.sequencerState &^= 1 << bitNumber
	b.sequencerState |= b.horizontalFlipFlop << bitNumber
}

// Column38Update updates the sequencer state for column 38 based on the horizontal and vertical flip-flop states.
// Note: on the MOS 6569, the 38-column left comparison (X=$01F, beam x=39) already occurred on pixel 7 of cycle 17.
func (b *BordersUnit) Column38Update(rasterY uint16) {
	b.UpdateVerticalFlipFlop(rasterY)
	const bitNumber = borderBitCenter
	b.sequencerState &^= 1 << bitNumber
	b.sequencerState |= b.horizontalFlipFlop << bitNumber
}

// Column40Update evaluates the left horizontal border comparators in cycle 17 (beam x=32..39):
//   - CSEL=1 (40 columns): X=$018 -> beam x=32 (pixel 0 of cycle 17)
//   - CSEL=0 (38 columns): X=$01F -> beam x=39 (pixel 7 of cycle 17)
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
	const bitNumber = borderBitMidLeft
	b.sequencerState &^= 1 << bitNumber
	b.sequencerState |= b.ffBeforePx7 << bitNumber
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
	const bitNumber = borderBitMidRight
	b.sequencerState &^= 1 << bitNumber
	b.sequencerState |= b.horizontalFlipFlop << bitNumber
}

// Column40Apply evaluates the 40-column right border comparator in cycle 57 (X=$158 -> beam x=352, pixel 0 of cycle 57).
func (b *BordersUnit) Column40Apply() {
	if b.columnSel {
		b.horizontalFlipFlop = 1
	}
	const bitNumber = borderBitRight
	b.sequencerState &^= 1 << bitNumber
	b.sequencerState |= b.horizontalFlipFlop << bitNumber
}

// SetDen sets the value of the den property in the BordersUnit instance.
func (b *BordersUnit) SetDen(den bool) {
	b.den = den
}

// GetDen returns the value of the den property from the BordersUnit receiver.
func (b *BordersUnit) GetDen() bool {
	return b.den
}

// AcquireColor samples the border color and per-pixel border flip-flop mask for the 8 pixels of column idx.
func (b *BordersUnit) AcquireColor(idx uint8) {
	base := int(idx) * borderWidth
	c := b.ec & colorMax
	ff06 := b.horizontalFlipFlop
	if b.cycleStage == borderStageCycle17 || b.cycleStage == borderStageCycle55 {
		ff06 = b.ffBeforePx7
	}
	for x := base; x < base+borderWidth-1; x++ {
		b.colors[x] = c
		b.mask[x] = ff06
	}
	last := base + borderWidth - 1
	b.colors[last] = c
	b.mask[last] = b.horizontalFlipFlop
	b.acquired = int(idx)
}

// drawColumn paints border column v with the colors of its pixels.
//
//go:nosplit
func (b *BordersUnit) drawColumn(v int) {
	base := v * borderWidth
	for x := base; x < base+borderWidth; x++ {
		b.beam.Draw(x, b.colors[x])
	}
}

// UpdateVerticalFlipFlop updates the vertical border flip-flop state based on the current raster Y coordinate and control flags.
func (b *BordersUnit) UpdateVerticalFlipFlop(rasterY uint16) {
	// 3.9. The border unit: vertical border comparators are active every cycle.
	if b.dyBottom == rasterY {
		b.verticalFlipFlop = 1
	} else if b.dyTop == rasterY && b.den {
		b.verticalFlipFlop = 0
	}
	if b.cycleStage == borderStageCycle17 && b.acquired >= 0 {
		b.horizontalFlipFlop = b.ffBeforePx7
		if !b.columnSel && b.verticalFlipFlop == 0 {
			b.horizontalFlipFlop = 0
		}
		b.mask[b.acquired*borderWidth+borderWidth-1] = b.horizontalFlipFlop
	}
}

// VerticalFlipFlop returns true if the vertical border flip-flop is set; otherwise, it returns false.
func (b *BordersUnit) VerticalFlipFlop() bool {
	return b.verticalFlipFlop != 0
}

// Draw paints every pixel of the line where the main border flip-flop was active.
func (b *BordersUnit) Draw() {
	for x := 0; x < b.displayWidth; x++ {
		if b.mask[x] != 0 {
			b.beam.Draw(x, b.colors[x])
		}
	}
}

// drawLeft iterates over the left border indices, calculates offsets, and applies corresponding colors using setMulti8.
func (b *BordersUnit) drawLeft() {
	for _, v := range b.left {
		b.drawColumn(v)
	}
}

// drawMidLeft updates the border area corresponding to midLeft by setting the appropriate color and offset values.
func (b *BordersUnit) drawMidLeft() {
	b.drawColumn(b.midLeft)
}

// drawCenter processes the center border segments by calculating their offsets and applying corresponding colors.
func (b *BordersUnit) drawCenter() {
	for _, v := range b.center {
		b.drawColumn(v)
	}
}

// drawMidRight calculates the offset for the mid-right border and updates its color using the setMulti8 function.
func (b *BordersUnit) drawMidRight() {
	b.drawColumn(b.midRight)
}

// drawRight renders the right-hand border by iterating over the `right` field and setting appropriate color values.
func (b *BordersUnit) drawRight() {
	for _, v := range b.right {
		b.drawColumn(v)
	}
}

// drawEmpty clears or bypasses border drawing by executing no operations during the rendering process.
func (b *BordersUnit) drawEmpty() {

}

// createSequencer initializes and returns a 2D slice of function sequences for border rendering based on state bits.
func (b *BordersUnit) createSequencer() [borderSequencerCount][]func() {
	const left = 1 << borderBitLeft
	const midLeft = 1 << borderBitMidLeft
	const center = 1 << borderBitCenter
	const midRight = 1 << borderBitMidRight
	const right = 1 << borderBitRight

	var sequencer [borderSequencerCount][]func()
	for idx := range sequencer {
		x := uint8(idx)
		var data []func() = nil
		if x >= borderSequencerMax {
			data = append(data, b.drawEmpty)
		} else {
			if (x & left) == left {
				data = append(data, b.drawLeft)
			}
			if (x & midLeft) == midLeft {
				data = append(data, b.drawMidLeft)
			}
			if (x & center) == center {
				data = append(data, b.drawCenter)
			}
			if (x & midRight) == midRight {
				data = append(data, b.drawMidRight)
			}
			if (x & right) == right {
				data = append(data, b.drawRight)
			}
			if data == nil {
				data = append(data, b.drawEmpty)
			}
		}
		sequencer[x] = data
	}
	return sequencer
}
