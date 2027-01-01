package mos6569

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	// columnsMax defines the maximum number of columns used for graphical or text-based data buffers in the bgrState rendering.
	// This constant represents the horizontal resolution in character units (40 columns).
	columnsMax = 40
	// lineIndexSize is the capacity of videoMatrix/colorLine: power of two >=
	// columnsMax so the line index can be masked to a fixed-size array and the
	// compiler elides the bounds checks on these buffers.
	lineIndexSize = 64
	lineIndexMask = lineIndexSize - 1
	// rowsMax is the maximum number of rows used for video display handling and row counter operations in the bgrState logic.
	// This constant represents the vertical resolution in character units (usually 8 pixel rows per character).
	rowsMax = 7

	memoryUnitSize = 1 << 8
	// displayModeSize is the capacity of backgroundSequencer/graphicsColors: the
	// 8 display modes (ECM<<2 | BMM<<1 | MCM). Power of two so the compiler can
	// elide the bounds checks on the mode index (uint8) on these tables.
	displayModeSize = 8
	displayModeMask = displayModeSize - 1
	// pixelValueSize is the capacity of the inner dimension of _graphicsColors:
	// pixel values 0-3 of the graphics shift register. Power of two so the
	// compiler can elide the bounds check on px (uint8).
	pixelValueSize = 4
	pixelValueMask = pixelValueSize - 1
)

const (
	characterPixelWidth = 8
)

// phase2Pixel: first pixel of a beam column output in φ2, the second half of
// the cycle (8 pixels per cycle, 4 per half cycle), after the CPU bus access.
// Graphics, sprites and border generate pixels 0-3 of the column of a cycle
// in φ1 and pixels 4-7 in φ2 (VIC.Emulate): a register written by the CPU in
// a cycle is seen from pixel 4 of its column by the stages that read it there
// (mode bits, draw_graphics8; sprite bits, draw_sprites8; border comparator
// at pixel 7).
const phase2Pixel = 4

// GraphicsUnit represents the core structure handling graphical rendering and related operations in the system.
// It includes components for managing video memory, collisions, display buffer, and other graphical parameters.
// This struct encapsulates the state and behavior necessary for emulating the VIC-II's bgrState rendering process.
type GraphicsUnit struct {
	*component.BaseComponent
	reflect               *GraphicsUnitReflect
	memory                *MemoryUnit
	collisions            *CollisionsUnit
	beam                  *RasterBeam
	gfxData               uint8
	colorData             uint8
	charData              uint8
	charDataLatch         uint8
	ecmBackgroundColor    uint8
	ecmForegroundColor    uint8
	baseOffset            int                  // Offset from bitmap sprPresence
	drawnEnd              int                  // end (beam x) of the graphics pixels drawn on this line
	lineIndex             int                  // index in video matrix / color line
	pendingFakeColor      int                  // colorLine index of a Phi2 fake C-access awaiting the CPU's Phi2 bus byte (-1: none)
	videoMatrix           [lineIndexSize]uint8 // Video matrix sprPresence
	colorLine             [lineIndexSize]uint8 // Color line sprPresence
	rowCounter            uint16               // Row counter
	videoCounter          uint16               // Video counter
	videoCounterLatch     uint16               // Video counter base
	displayAccess         uint8                // Display state
	xScroll               uint16               // X scroll value
	yScroll               uint16               // Y scroll value
	displayMode           uint8                // index of current display mode
	bmm                   bool
	ecm                   bool
	prevBmm               bool  // previous cycle's BMM for 1-cycle falling-edge G-access hold
	prevEcm               bool  // previous cycle's ECM for 1-cycle falling-edge G-access hold
	addrBmm               bool  // effective BMM seen by the current cycle's φ1 G-access
	addrEcm               bool  // effective ECM seen by the current cycle's φ1 G-access
	b0c                   uint8 // VIC register - bgrState
	b1c                   uint8 // VIC register - bgrState
	b2c                   uint8 // VIC register - bgrState
	b3c                   uint8 // VIC register - bgrState
	badLineEnabler        bool  // Bad Lines enabled for this frame
	badLine               bool  // Current line is bad line
	inhibitGfx            bool  // Vertical border flip-flop state at the G-access feeding the next column
	verticalBorder        bool  // Vertical border flip-flop state during the current G-access
	sequencerFirstDmaLine uint16
	sequencerLastDmaLine  uint16
	gsr                   *GraphicsShiftRegister // pixel generator of the foreground graphics
	column                *GraphicsColumn        // the column of this cycle, completed in φ2 (Phase2)
	modeLatch             *GraphicsModeLatch     // display mode bits latched inside the cycle
	textBuffer            *TextBuffer
	colorLUT              [1 << 8]uint8
}

// NewGraphics initializes and returns a new GraphicsUnit instance with the provided VIC core, collision handler, and display buffer.
func NewGraphics(parent references.IComponent, factory references.IComponentFactory, label string, instance int, memory *MemoryUnit, collisions *CollisionsUnit, beam *RasterBeam, rasterYMax uint16, sequencerFirstDmaLine uint16, sequencerLastDmaLine uint16, textBuffer *TextBuffer) *GraphicsUnit {
	gr := &GraphicsUnit{
		BaseComponent:         component.NewBaseComponent(),
		memory:                memory,
		collisions:            collisions,
		beam:                  beam,
		sequencerFirstDmaLine: sequencerFirstDmaLine,
		sequencerLastDmaLine:  sequencerLastDmaLine,
		gfxData:               0,
		colorData:             0,
		charData:              0,
		charDataLatch:         0,
		ecmBackgroundColor:    0,
		ecmForegroundColor:    0,
		baseOffset:            0,
		lineIndex:             0,
		pendingFakeColor:      -1,
		xScroll:               0,
		yScroll:               0,
		displayMode:           0,
		b0c:                   Sourced(srcB0C, 0),
		b1c:                   Sourced(srcB1C, 0),
		b2c:                   Sourced(srcB2C, 0),
		b3c:                   Sourced(srcB3C, 0),
		videoMatrix:           [lineIndexSize]uint8{},
		colorLine:             [lineIndexSize]uint8{},
		rowCounter:            rowsMax,
		videoCounter:          0,
		videoCounterLatch:     0,
		displayAccess:         0,
		bmm:                   false,
		ecm:                   false,
		badLine:               false,
		badLineEnabler:        false,
		textBuffer:            textBuffer,
		modeLatch:             NewGraphicsModeLatch(),
		column:                NewGraphicsColumn(),
	}

	gr.gsr = NewGraphicsShiftRegister()
	gr.BaseComponent.Register(factory, parent, "graphicsUnit", instance, gr, references.IdInternalComponent(label, instance, "GraphicsUnit"))
	gr.reflect = NewGraphicsUnitReflect(gr)

	gr.reloadColorLUT()
	return gr
}

// Connect establishes the necessary connections or dependencies for the GraphicsUnit component to function properly.
// Returns an error if the initialization fails.
func (gr *GraphicsUnit) Connect() error {
	return nil
}

// EmulationRequired determines if the current bgrState configuration requires emulation for functionality.
func (gr *GraphicsUnit) EmulationRequired() bool {
	return false
}

// Emulate executes the main bgrState rendering loop, processing video memory, updating counters, and rendering components.
func (gr *GraphicsUnit) Emulate() {
}

// Internal checks and returns a boolean indicating internal state or configuration for graphical operations.
func (gr *GraphicsUnit) Internal() bool {
	return true
}

// Reset reinitializes the GraphicsUnit instance to its default state, clearing any temporary data and resetting counters.
func (gr *GraphicsUnit) Reset() {
}

// Setup initializes the GraphicsUnit instance and prepares it for rendering operations.
// (Currently empty, but kept for consistency).
func (gr *GraphicsUnit) Setup() error {
	return nil
}

// BadLine checks if the bgrState unit is in a bad line state and returns true if it is, otherwise false.
func (gr *GraphicsUnit) BadLine() bool {
	return gr.badLine
}

// BadLineVerify updates the bad line condition based on the current raster position, DEN bit, and YSCROLL value.
// The bad line condition occurs when specific raster and scroll conditions are met, enabling certain VIC behavior.
// Bad Line Condition is given at any arbitrary clock cycle, if at the
// negative edge of ø0 at the beginning of the cycle RASTER >= $30 and RASTER <= $f7
// and the lower three bits of RASTER are equal to YSCROLL,
// and if the DEN bit has been set for at least one cycle somewhere in raster line $30
// So clearing the DEN bit will normally prevent Bad Lines
func (gr *GraphicsUnit) BadLineVerify(rasterY uint16, denBit bool) {
	if (rasterY >= gr.sequencerFirstDmaLine) && (rasterY <= gr.sequencerLastDmaLine) {
		if rasterY == gr.sequencerFirstDmaLine && denBit {
			//If YSCROLL=0, a Bad Line Condition occurs in raster line $30 as soon as the DEN bit
			gr.badLineEnabler = true
			if gr.yScroll == 0 {
				gr.badLine = true
				return
			}
		}
		if gr.badLineEnabler {
			gr.badLine = gr.yScroll == (rasterY & 7)
		}
	} else {
		gr.badLineEnabler = false
		gr.badLine = false
	}
}

// ReadB0c returns the value of b0c with the high nibble set to 1 (binary 1111), effectively OR-ing the value with 0xf0.
func (gr *GraphicsUnit) ReadB0c() uint8 {
	return gr.b0c | 0xf0 // the high nibble (source) is replaced by the unconnected bits
}

// ReadB1c retrieves the `b1c` value from the GraphicsUnit struct, applies a bitwise OR with 0xf0, and returns the result.
func (gr *GraphicsUnit) ReadB1c() uint8 {
	return gr.b1c | 0xf0
}

// ReadB2c retrieves the value of the b2c property with a bitwise OR operation applied, returning uint8 result.
func (gr *GraphicsUnit) ReadB2c() uint8 {
	return gr.b2c | 0xf0
}

// ReadB3c reads the b3c property of the GraphicsUnit receiver and applies a bitwise OR operation with the value 0xf0.
func (gr *GraphicsUnit) ReadB3c() uint8 {
	return gr.b3c | 0xf0
}

// WriteB0c sets the value of the b0c field in the GraphicsUnit instance to the specified data value.
func (gr *GraphicsUnit) WriteB0c(data uint8) {
	gr.b0c = Sourced(srcB0C, data)
	gr.colorLUT[gColB0C] = gr.b0c
	if gr.gsr.VBuf()>>6 == 0b00 {
		gr.colorLUT[gColECM] = gr.b0c
	}
	gr.beam.SetColorRegister(srcB0C, gr.b0c)
}

// WriteB1c sets the value of the b1c field in the GraphicsUnit struct to the provided uint8 data.
func (gr *GraphicsUnit) WriteB1c(data uint8) {
	gr.b1c = Sourced(srcB1C, data)
	gr.colorLUT[gColB1C] = gr.b1c
	if gr.gsr.VBuf()>>6 == 0b01 {
		gr.colorLUT[gColECM] = gr.b1c
	}
	gr.beam.SetColorRegister(srcB1C, gr.b1c)
}

// WriteB2c sets the value of the b2c field with the provided data parameter.
func (gr *GraphicsUnit) WriteB2c(data uint8) {
	gr.b2c = Sourced(srcB2C, data)
	gr.colorLUT[gColB2C] = gr.b2c
	if gr.gsr.VBuf()>>6 == 0b10 {
		gr.colorLUT[gColECM] = gr.b2c
	}
	gr.beam.SetColorRegister(srcB2C, gr.b2c)
}

// WriteB3c sets the b3c property of the GraphicsUnit object to the given data value.
func (gr *GraphicsUnit) WriteB3c(data uint8) {
	gr.b3c = Sourced(srcB3C, data)
	gr.colorLUT[gColB3C] = gr.b3c
	if gr.gsr.VBuf()>>6 == 0b11 {
		gr.colorLUT[gColECM] = gr.b3c
	}
	gr.beam.SetColorRegister(srcB3C, gr.b3c)
}

// SetXScroll sets the horizontal scroll GetOffset for the bgrState rendering system to the specified value.
func (gr *GraphicsUnit) SetXScroll(xScroll uint16) {
	gr.xScroll = xScroll
}

// GetXScroll retrieves the horizontal scroll GetOffset of the bgrState rendering system.
// Returns the current value of `xScroll`.
func (gr *GraphicsUnit) GetXScroll() uint16 {
	return gr.xScroll
}

// SetYScroll sets the vertical scroll GetOffset for the bgrState rendering system to the specified value.
func (gr *GraphicsUnit) SetYScroll(yScroll uint16) {
	gr.yScroll = yScroll
}

// GetYScroll retrieves the vertical scroll GetOffset of the bgrState rendering system.
// Returns the current value of `yScroll`.
func (gr *GraphicsUnit) GetYScroll() uint16 {
	return gr.yScroll
}

// SetDisplayMode sets the current graphical display mode for the GraphicsUnit instance to the specified integer value.
func (gr *GraphicsUnit) SetDisplayMode(displayMode uint8) {
	gr.displayMode = displayMode & displayModeMask
}

// SetBmm sets the bmm property of the GraphicsUnit object to the specified boolean value.
func (gr *GraphicsUnit) SetBmm(bmm bool) {
	gr.bmm = bmm
}

// SetEcm sets the ECM (Error Correction Mode) state for the GraphicsUnit instance.
func (gr *GraphicsUnit) SetEcm(ecm bool) {
	gr.ecm = ecm
}

// GetDisplayAccess returns the current video counter and whether display access is enabled.
func (gr *GraphicsUnit) GetDisplayAccess() (uint16, bool) {
	return gr.videoCounter, gr.displayAccess != 0
}

// ResetVideoCounterLatch resets the video counter latch to zero.  This happens at the start of each frame.
func (gr *GraphicsUnit) ResetVideoCounterLatch() {
	gr.videoCounterLatch = 0
}

// UpdateVideoCounter updates the video counter to match the current video counter latch value.
func (gr *GraphicsUnit) UpdateVideoCounter() {
	gr.videoCounter = gr.videoCounterLatch
}

// ResetLineIndex resets the line index to zero. This happens at the beginning of each scanline.
func (gr *GraphicsUnit) ResetLineIndex() {
	gr.lineIndex = 0
}

// GetOffset returns the beam x of the next 8 pixels to draw.
//
//go:nosplit
func (gr *GraphicsUnit) GetOffset() int {
	return gr.baseOffset
}

// ResetOffset resets the base GetOffset of the GraphicsUnit to its default value of 0.
func (gr *GraphicsUnit) ResetOffset() {
	gr.baseOffset = 0
	gr.drawnEnd = 0
	gr.column.Reset()
}

// CommitCharData processes the character data latch and updates the ECM background color based on bits 7 and 6 of the latch.
func (gr *GraphicsUnit) CommitCharData() {
	gr.charDataLatch = gr.charData
	ecmBackgroundMode := gr.charDataLatch >> 6 //bit 7 and 6
	switch ecmBackgroundMode {
	case 0b11:
		gr.ecmBackgroundColor = gr.b3c // Background color 3.
	case 0b10:
		gr.ecmBackgroundColor = gr.b2c // Background color 2.
	case 0b01:
		gr.ecmBackgroundColor = gr.b1c // Background color 1.
	case 0b00:
		gr.ecmBackgroundColor = gr.b0c // Background color 0.
	}
}

// AcquireDisplayAccessIfBadLine sets the displayAccess flag to true if the badLine flag in the core is active.
// This gives the CPU access to video memory during "bad lines".
func (gr *GraphicsUnit) AcquireDisplayAccessIfBadLine() {
	if gr.badLine {
		gr.displayAccess = 1
	}
}

// ResetRowCounterIfBadLine resets the row counter (RC) to 0 if the badLine in the core is true.
func (gr *GraphicsUnit) ResetRowCounterIfBadLine() {
	if gr.badLine {
		gr.rowCounter = 0
	}
}

// TryAcquireDisplayAccessOnScanlineEnd updates the display access state and row counter based on the current conditions and row limit.
// This function manages the timing of when the display access is granted to the CPU and when the row counter is incremented.
// It's called at the *end* of each scanline.
func (gr *GraphicsUnit) TryAcquireDisplayAccessOnScanlineEnd() {
	if gr.rowCounter >= rowsMax {
		// If we've reached the end of a character row (8 pixel rows), latch the video counter.
		gr.videoCounterLatch = gr.videoCounter
		gr.displayAccess = 0
	}
	if gr.badLine || gr.displayAccess != 0 {
		gr.rowCounter = (gr.rowCounter + 1) & rowsMax
		gr.displayAccess = 1
	}
}

// FetchMemory retrieves memory for a given raster line (rasterY) using the display access method.
func (gr *GraphicsUnit) FetchMemory(rasterY uint16) {
	gr.verticalBorder = false
	gr.inhibitGfx = false
	if gr.displayAccess == 0 {
		gr.readGraphicsFake(rasterY)
	} else {
		gr.readGraphics(rasterY)
	}
}

// LatchVerticalBorder latches the vertical border flip-flop state at the first
// G-access of the line (cycle 16): if the vertical border is active at the
// start of the display window, all G-accesses of the line output 0 and preserve
// the character/color latches; if it turns on mid-line (after cycle 17 Phi1),
// the already-active display line finishes shifting its 40 characters.
//
//go:nosplit
func (gr *GraphicsUnit) LatchVerticalBorder(verticalBorder bool) {
	gr.verticalBorder = verticalBorder
	gr.inhibitGfx = verticalBorder
}

// FetchMemoryOnLine performs a G-access using the line's latched vertical-border inhibit state.
//
//go:nosplit
func (gr *GraphicsUnit) FetchMemoryOnLine(rasterY uint16) {
	if gr.displayAccess == 0 {
		gr.readGraphicsFake(rasterY)
	} else {
		gr.readGraphics(rasterY)
	}
}

// InhibitGraphics reports whether the last G-access occurred while the vertical border flip-flop was set.
//
//go:nosplit
func (gr *GraphicsUnit) InhibitGraphics() bool {
	return gr.inhibitGfx
}

// FetchData reads a character code from the video matrix at a calculated address based on videoCounter and base GetOffset.
func (gr *GraphicsUnit) FetchData(base uint16) {
	gr.videoMatrix[gr.lineIndex&lineIndexMask] = gr.memory.ReadByte((gr.videoCounter & 0x3ff) | base)
}

// FetchDataFake fills the video matrix with fake data when AEC is high, simulating CPU access to the address bus.
func (gr *GraphicsUnit) FetchDataFake() {
	gr.videoMatrix[gr.lineIndex&lineIndexMask] = 0xff
}

// FetchColor reads color data from color RAM for the current video address and stores it in the active color line buffer.
func (gr *GraphicsUnit) FetchColor(base uint16) {
	gr.colorLine[gr.lineIndex&lineIndexMask] = gr.memory.readColorRam((gr.videoCounter & 0x3ff) | base)
}

// FetchColorFake schedules filling the color line buffer with the low nibble of the CPU's Phi2 data bus while AEC is high.
func (gr *GraphicsUnit) FetchColorFake() {
	gr.colorLine[gr.lineIndex&lineIndexMask] = 0x0f
	gr.pendingFakeColor = gr.lineIndex
}

// CommitFakeColor resolves a pending fake color C-access from the previous cycle's Phi2 CPU data bus.
//
//go:nosplit
func (gr *GraphicsUnit) CommitFakeColor() {
	if gr.pendingFakeColor >= 0 {
		gr.colorLine[gr.pendingFakeColor&lineIndexMask] = gr.memory.ReadCpuDataBus() & colorMax
		gr.pendingFakeColor = -1
	}
}

// DrawBackground renders the background using the current display mode
// and updates the bgrState GetOffset and collision state.
func (gr *GraphicsUnit) DrawBackground() {
	// The shift register keeps shifting out the rest of the last byte (XSCROLL
	// > 0): those pixels still take part in the sprite-background collisions,
	// while the column shows the background (covered by the border on the
	// chip). Once empty it shifts only zeros.
	for x := gr.baseOffset; x < gr.baseOffset+characterPixelWidth && !gr.gsr.Empty(); x++ {
		if gr.gsr.StepPixel(multiColorPixels(gr.modeLatch.ecmBmm|gr.modeLatch.mcmDelayed, gr.gsr.CBuf()), 3)&2 != 0 {
			gr.collisions.SetForegroundAt(x)
		}
	}
	if gr.modeLatch.Cycle(gr.displayMode) {
		gr.gsr.ClearMultiColorFlipFlop()
	}

	//gr.backgroundSequencer[gr.displayMode&displayModeMask](gr.baseOffset)
	switch gr.displayMode & displayModeMask {
	case 0, 1, 3:
		gr.beam.Draw8(gr.baseOffset, gr.b0c)
	case 2:
		gr.beam.Draw8(gr.baseOffset, gr.charDataLatch&colorMax)
	case 4:
		gr.beam.Draw8(gr.baseOffset, gr.ecmBackgroundColor)
	default:
		gr.beam.Draw8(gr.baseOffset, 0)
	}

	gr.baseOffset += characterPixelWidth
	if gr.baseOffset > gr.drawnEnd {
		gr.drawnEnd = gr.baseOffset
	}
}

// NewCycle updates the effective BMM/ECM address-generator flags at the cycle
// boundary: on the MOS 6569, rising edges (0 -> 1) written in φ2 are active on
// the very next φ1 G-access, whereas falling edges (1 -> 0) stay high for one
// more φ1 G-access.
//
//go:nosplit
func (gr *GraphicsUnit) NewCycle() {
	gr.addrBmm = gr.bmm || gr.prevBmm
	gr.prevBmm = gr.bmm
	gr.addrEcm = gr.ecm || gr.prevEcm
	gr.prevEcm = gr.ecm
}

// DrawForeground generates the graphics of the beam column of this cycle:
// pixels 0-3 in φ1, pixels 4-7 in φ2 after the CPU access (Phase2), with the mode
// bits latched inside the cycle (GraphicsModeLatch). The g-access data are
// loaded into the shift register at pixel XSCROLL of the column; the pixels
// before it continue the previous byte; once that is shifted out the register
// outputs zeros, i.e. "0" pixels of the mode with the c-data loaded with it
// (first column with XSCROLL > 0, XSCROLL increased in the middle of the
// line).
//
//go:nosplit
func (gr *GraphicsUnit) DrawForeground() {
	colStart := gr.baseOffset
	xScroll := int(gr.xScroll)
	if xScroll == 0 {
		gr.column.pending = true
		gr.column.load = false
		gr.column.colStart = colStart
		gr.gsr.Load(gr.gfxData, gr.charData, gr.colorData)
		gr.reloadGsrColorLUT()
		gr.draw4NoLoad(colStart, 0)
	} else if xScroll >= phase2Pixel {
		gr.column.Update(colStart, colStart+xScroll, gr.gfxData, gr.charData, gr.colorData)
		gr.draw4NoLoad(colStart, 0)
	} else {
		gr.column.Update(colStart, colStart+xScroll, gr.gfxData, gr.charData, gr.colorData)
		gr.draw4WithLoad(colStart, colStart+xScroll)
	}

	gr.drawnEnd = colStart + xScroll + characterPixelWidth
	gr.baseOffset = colStart + characterPixelWidth
}

// DrawDrain shifts out the remaining XSCROLL pixels of the 40th character in
// Cycle 57 PAL / 59 NTSC (visible when the right border is opened), loading
// idle zeros at colStart + XSCROLL once the 40th character ends.
//
//go:nosplit
func (gr *GraphicsUnit) DrawDrain() {
	colStart := gr.baseOffset
	gr.column.UpdateDrain(colStart)
	gr.draw4NoLoad(colStart, 0)

	gr.drawnEnd = colStart + characterPixelWidth
	gr.baseOffset = colStart + characterPixelWidth
}

func (gr *GraphicsUnit) PrintText() {

}

// setCharData sets the character data and determines the foreground color in Extended Color Mode based on character code bits 7 and 6.
func (gr *GraphicsUnit) setCharData(data uint8) {
	gr.charData = data
	ecmForegroundMode := gr.charData >> 6 //bit 7 and 6
	switch ecmForegroundMode {
	case 0b11:
		gr.ecmForegroundColor = gr.b3c // Foreground color 3.
	case 0b10:
		gr.ecmForegroundColor = gr.b2c // Foreground color 2.
	case 0b01:
		gr.ecmForegroundColor = gr.b1c // Foreground color 1.
	case 0b00:
		gr.ecmForegroundColor = gr.b0c // Foreground color 0.
	}
}

// setColorData sets the color data for the GraphicsUnit object using the provided 8-bit unsigned integer value.
func (gr *GraphicsUnit) setColorData(data uint8) {
	gr.colorData = data
}

// readGraphics reads bgrState data from memory based on the current rendering mode and updates internal bgrState states.
func (gr *GraphicsUnit) readGraphics(rasterY uint16) {
	var addr uint16
	switch {
	case gr.bmm:
		// Bitmap Mode: address from video counter, bitmap base, and row counter.
		addr = ((gr.videoCounter & 0x03ff) << 3) | gr.memory.GetBitmapBase() | gr.rowCounter
	case gr.addrBmm:
		// BMM 1 -> 0 transition glitch (6569): both videoMatrix and videoCounter
		// pull the NMOS address bus low (wired-AND) for one G-access, with CB13..11 from charBase.
		addr = ((uint16(gr.videoMatrix[gr.lineIndex&lineIndexMask]) & gr.videoCounter & 0x03ff) << 3) | gr.memory.GetCharBase() | gr.rowCounter
	default:
		// Text Mode: address from video matrix character code, character base, and row counter.
		addr = (uint16(gr.videoMatrix[gr.lineIndex&lineIndexMask]) << 3) | gr.memory.GetCharBase() | gr.rowCounter
	}
	if gr.addrEcm {
		// Extended Color Mode (ECM): Mask the address to use only the lower 13 bits of the character ROM address.
		addr &= 0xf9ff
	}
	rawGfx := gr.memory.ReadByte(addr)                     // Operand the bgrState data (pixel data or character pattern).
	charData := gr.videoMatrix[gr.lineIndex&lineIndexMask] // Get the character code from the video matrix.
	colorData := gr.colorLine[gr.lineIndex&lineIndexMask]  // Get the color data from the color RAM.
	if gr.verticalBorder {
		gr.gfxData = 0
	} else {
		gr.gfxData = rawGfx
		gr.setCharData(charData)
		gr.setColorData(colorData)
	}

	if gr.rowCounter == 0 {
		// The VIC-II video counter is a 10-bit counter that wraps at 1024
		// (same mask used for the screen/color RAM accesses above); mask it
		// before indexing the text buffer so an over-counting frame cannot
		// run past the end of the buffer.
		gr.textBuffer.Set(gr.videoCounter, charData)
	}

	gr.lineIndex++    // Increment the line index to point to the next character/color data.
	gr.videoCounter++ // Increment the video counter.
}

// readGraphicsFake performs a fake read operation on memory, emulating data fetch based on ECM mode and resetting bgrState data.
func (gr *GraphicsUnit) readGraphicsFake( /*rasterY*/ _ uint16) {
	var rawGfx uint8
	switch {
	case gr.badLine:
		// MOS 6569: on the cycle a Bad Line is triggered while still in idle state
		// (displayAccess == 0), the idle G-access fetches from $38FF instead of
		// $3FFF/$39FF (VICE bug #1855 / vsp-tester).
		rawGfx = gr.memory.ReadByte(0x38ff)
	case gr.addrEcm:
		rawGfx = gr.memory.ReadByte(0x39ff) // Fake read (ECM).
	default:
		rawGfx = gr.memory.ReadByte(0x3fff) // Fake read (non-ECM).
	}
	if gr.verticalBorder {
		gr.gfxData = 0
	} else {
		gr.gfxData = rawGfx
		gr.setColorData(0) // Fake values.
		gr.setCharData(0)  // Fake values.
	}
}

// backgroundColorB0C: "0" pixels in text standard/multicolor and bitmap multicolor: $D021.
func (gr *GraphicsUnit) backgroundColorB0C() uint8 {
	return gr.b0c
}

// backgroundColorBitmapStandard: "0" pixels in hires bitmap: low nibble of the
// c-data of the previous character (black in idle state).
func (gr *GraphicsUnit) backgroundColorBitmapStandard() uint8 {
	return gr.charDataLatch & colorMax
}

// backgroundColorECM: "0" pixels in ECM: the background register selected by
// bits 6-7 of the character code.
func (gr *GraphicsUnit) backgroundColorECM() uint8 {
	return gr.ecmBackgroundColor
}

// backgroundColorInvalid: invalid modes output black.
func (gr *GraphicsUnit) backgroundColorInvalid() uint8 {
	return 0
}

// Phase2 generates the φ2 half (pixels 4-7) of the graphics column of the
// cycle, after the CPU access. Called by VIC.Emulate before the next cycle.
//
//go:nosplit
func (gr *GraphicsUnit) Phase2() {
	if gr.column.PendingAck() {
		x0 := gr.column.colStart + phase2Pixel
		mode := gr.displayMode
		ml := gr.modeLatch
		if (ml.ecmBmm|ml.mcm) == mode && ml.mcmDelayed == ml.mcm {
			if !gr.column.load {
				gr.draw4NoLoad(x0, 4)
			} else if gr.column.loadX == x0 {
				gr.gsr.Load(gr.column.gBuf, gr.column.vBuf, gr.column.cBuf)
				gr.reloadGsrColorLUT()
				gr.column.load = false
				gr.draw4NoLoad(x0, 4)
			} else {
				gr.draw4WithLoad(x0, gr.column.loadX)
			}
		} else {
			ml.Pixel4(mode)
			c0 := gr.stepPixelWithLoad(x0)
			ml.Pixel5(mode)
			c1 := gr.stepPixelWithLoad(x0 + 1)
			ml.Pixel6(mode)
			c2 := gr.stepPixelWithLoad(x0 + 2)
			if ml.Pixel7() {
				gr.gsr.ClearMultiColorFlipFlop()
			}
			c3 := gr.stepPixelWithLoad(x0 + 3)
			gr.beam.Draw4(x0, c0, c1, c2, c3)
		}
	}
	// φ2: commit the pending fake-color transition only when one is pending.
	if gr.pendingFakeColor >= 0 {
		gr.CommitFakeColor()
	}
}

// draw4NoLoad renders 4 consecutive 4-pixel-aligned beam pixels [x0..x0+3] when no GSR reload
// and no mid-cycle modeLatch transition occurs across those 4 pixels.
// fgShift is 0 for the φ1 half-column (bits 7..4 of CollisionsUnit.foreground) and 4 for φ2 (bits 3..0).
//
//go:nosplit
func (gr *GraphicsUnit) draw4NoLoad(x0 int, fgShift uint) {
	gsr := gr.gsr
	pal := &_graphicsColors[gr.modeLatch.ColorMode()&displayModeMask]
	multiColor, hiresVal := gr.modeLatch.MCMHighRes(gsr.cBuf)
	gBuf := gsr.gBuf
	// Blank / drained half-byte fast path (~75% of standard screen blocks and XSCROLL=0 drain):
	// 4 toggles of mcFlop leave mcFlop unchanged, pixel becomes 0, zero foreground collisions.
	if gBuf == 0 && (!multiColor || gsr.mcFlop || gsr.pixel == 0) {
		gsr.pixel = 0
		c0 := gr.colorLUT[pal[0]]
		gr.beam.Draw4(x0, c0, c0, c0, c0)
		return
	}
	if !multiColor {
		// Hires half-column: hiresVal is 2 or 3 (bit 1 is always set), so foreground mask is directly gBuf's top nibble.
		gr.collisions.foreground |= (gBuf & 0xf0) >> fgShift
		c0 := gr.colorLUT[pal[0]]
		c1 := gr.colorLUT[pal[hiresVal&pixelValueMask]]
		diff := c0 ^ c1
		p0 := c0 ^ (diff & -((gBuf >> 7) & 1))
		p1 := c0 ^ (diff & -((gBuf >> 6) & 1))
		p2 := c0 ^ (diff & -((gBuf >> 5) & 1))
		p3 := c0 ^ (diff & -((gBuf >> 4) & 1))
		gr.beam.Draw4(x0, p0, p1, p2, p3)
		if (gBuf & 0x10) != 0 {
			gsr.pixel = hiresVal
		} else {
			gsr.pixel = 0
		}
		gsr.gBuf = gBuf << 4
		return
	}
	// Multicolor half-column.
	cA := gr.colorLUT[pal[0]]
	cB := gr.colorLUT[pal[1]]
	cC := gr.colorLUT[pal[2]]
	cD := gr.colorLUT[pal[3]]
	if gsr.mcFlop {
		// Even XSCROLL alignment: two 2-pixel bit-pairs (bits 7..6 and bits 5..4).
		p0 := gBuf >> 6
		p1 := (gBuf >> 4) & 3
		m := gBuf & 0xa0
		gr.collisions.foreground |= (m | (m >> 1)) >> fgShift
		c0 := Select4(cA, cB, cC, cD, p0)
		c1 := Select4(cA, cB, cC, cD, p1)
		gr.beam.Draw4(x0, c0, c0, c1, c1)
		gsr.pixel = p1
		gsr.gBuf = gBuf << 4
		return
	}
	// Odd XSCROLL alignment (mcFlop == false): pixel 0 holds previous pair, pixels 1..2 take bits 6..5, pixel 3 starts bits 4..3.
	p0 := gsr.pixel & 3
	p1 := (gBuf >> 5) & 3
	p3 := (gBuf >> 3) & 3
	var fg uint8
	if (p0 & 2) != 0 {
		fg |= 0x80
	}
	if (p1 & 2) != 0 {
		fg |= 0x60
	}
	if (p3 & 2) != 0 {
		fg |= 0x10
	}
	gr.collisions.foreground |= fg >> fgShift
	c0 := Select4(cA, cB, cC, cD, p0)
	c1 := Select4(cA, cB, cC, cD, p1)
	c3 := Select4(cA, cB, cC, cD, p3)
	gr.beam.Draw4(x0, c0, c1, c1, c3)
	gsr.pixel = p3
	gsr.gBuf = gBuf << 4
}

// draw4WithLoad renders 4 pixels [x0..x0+3] with stable modeLatch where a GSR load occurs at loadX in (x0..x0+3].
//
//go:nosplit
func (gr *GraphicsUnit) draw4WithLoad(x0, loadX int) {
	gsr := gr.gsr
	ml := gr.modeLatch
	pal := &_graphicsColors[ml.ColorMode()&displayModeMask]
	multiColor, hiresVal := ml.MCMHighRes(gsr.cBuf)
	var fg uint8
	fgBit := uint8(0x80) >> uint(x0&7)
	// Pixel 0 (x0)
	if x0 == loadX {
		gsr.Load(gr.column.gBuf, gr.column.vBuf, gr.column.cBuf)
		gr.reloadGsrColorLUT()
		gr.column.load = false
		multiColor, hiresVal = ml.MCMHighRes(gsr.cBuf)
	}
	px0 := gsr.StepPixel(multiColor, hiresVal)
	if (px0 & 2) != 0 {
		fg |= fgBit
	}
	c0 := gr.colorLUT[pal[px0&pixelValueMask]]
	// Pixel 1 (x0+1)
	if x0+1 == loadX {
		gsr.Load(gr.column.gBuf, gr.column.vBuf, gr.column.cBuf)
		gr.reloadGsrColorLUT()
		gr.column.load = false
		multiColor, hiresVal = ml.MCMHighRes(gsr.cBuf)
	}
	px1 := gsr.StepPixel(multiColor, hiresVal)
	if (px1 & 2) != 0 {
		fg |= fgBit >> 1
	}
	c1 := gr.colorLUT[pal[px1&pixelValueMask]]
	// Pixel 2 (x0+2)
	if x0+2 == loadX {
		gsr.Load(gr.column.gBuf, gr.column.vBuf, gr.column.cBuf)
		gr.reloadGsrColorLUT()
		gr.column.load = false
		multiColor, hiresVal = ml.MCMHighRes(gsr.cBuf)
	}
	px2 := gsr.StepPixel(multiColor, hiresVal)
	if (px2 & 2) != 0 {
		fg |= fgBit >> 2
	}
	c2 := gr.colorLUT[pal[px2&pixelValueMask]]
	// Pixel 3 (x0+3)
	if x0+3 == loadX {
		gsr.Load(gr.column.gBuf, gr.column.vBuf, gr.column.cBuf)
		gr.reloadGsrColorLUT()
		gr.column.load = false
		multiColor, hiresVal = ml.MCMHighRes(gsr.cBuf)
	}
	px3 := gsr.StepPixel(multiColor, hiresVal)
	if (px3 & 2) != 0 {
		fg |= fgBit >> 3
	}
	c3 := gr.colorLUT[pal[px3&pixelValueMask]]
	if fg != 0 {
		gr.collisions.foreground |= fg
	}
	gr.beam.Draw4(x0, c0, c1, c2, c3)
}

//go:nosplit
func (gr *GraphicsUnit) stepPixelWithLoad(x int) uint8 {
	if gr.column.load && x == gr.column.loadX {
		gr.gsr.Load(gr.column.gBuf, gr.column.vBuf, gr.column.cBuf)
		gr.reloadGsrColorLUT()
		gr.column.load = false
	}
	multiColor, hiresVal := gr.modeLatch.MCMHighRes(gr.gsr.CBuf())
	px := gr.gsr.StepPixel(multiColor, hiresVal)
	if (px & 2) != 0 {
		gr.collisions.SetForegroundAt(x) // foreground pixel: sprite-background collisions and priority
	}
	return gr.colorLUT[_graphicsColors[gr.modeLatch.ColorMode()&displayModeMask][px&pixelValueMask]]
}

//go:nosplit
func (gr *GraphicsUnit) reloadColorLUT() {
	gr.colorLUT[gColB0C] = gr.b0c
	gr.colorLUT[gColB1C] = gr.b1c
	gr.colorLUT[gColB2C] = gr.b2c
	gr.colorLUT[gColB3C] = gr.b3c
	gr.reloadGsrColorLUT()
}

//go:nosplit
func (gr *GraphicsUnit) reloadGsrColorLUT() {
	cBuf, vBuf := gr.gsr.CBuf(), gr.gsr.VBuf()
	gr.colorLUT[gColCBuf] = cBuf & colorMax
	gr.colorLUT[gColCBufMC] = cBuf & 7
	gr.colorLUT[gColVBufL] = vBuf & colorMax
	gr.colorLUT[gColVBufH] = vBuf >> 4
	gr.colorLUT[gColECM] = gr.colorLUT[vBuf>>6]
}
