package mos6569

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	// columnsMax defines the maximum number of columns used for graphical or text-based data buffers in the bgrState rendering.
	// This constant represents the horizontal resolution in character units (40 columns).
	columnsMax = 40
	// rowsMax is the maximum number of rows used for video display handling and row counter operations in the bgrState logic.
	// This constant represents the vertical resolution in character units (usually 8 pixel rows per character).
	rowsMax = 7

	memoryUnitSize = 1 << 8
)

const (
	characterPixelWidth = 8
)

// graphicsTailPixel: first pixel (beam x, from the start of the column) of the
// graphics generated after the CPU access of the cycle: on the chip the mode
// bits are latched from pixel 4 (VICE draw_graphics8). The sprites split the
// column at the same pixel (spriteTailPixel).
const graphicsTailPixel = 4

// GraphicsColumnTail: the beam column whose pixels from graphicsTailPixel on
// are generated after the CPU access of the cycle, with the g-access data to
// load into the shift register at beam x loadX (column start + XSCROLL).
type GraphicsColumnTail struct {
	pending  bool
	colStart int  // beam x of the column
	load     bool // the data below have not been loaded yet
	loadX    int  // beam x of the load (column start + XSCROLL)
	gBuf     uint8
	vBuf     uint8
	cBuf     uint8
}

func NewGraphicsColumnTail() *GraphicsColumnTail {
	return &GraphicsColumnTail{}
}

// Update starts the column at colStart with the data to load at loadX.
func (t *GraphicsColumnTail) Update(colStart, loadX int, gBuf, vBuf, cBuf uint8) {
	t.pending = true
	t.colStart = colStart
	t.load = true
	t.loadX = loadX
	t.gBuf = gBuf
	t.vBuf = vBuf
	t.cBuf = cBuf
}

// Reset clears any pending graphics column tail.
func (t *GraphicsColumnTail) Reset() {
	t.pending = false
	t.load = false
}

// PendingAck reports whether a tail is pending and clears the pending state.
func (t *GraphicsColumnTail) PendingAck() bool {
	if !t.pending {
		return false
	}
	t.pending = false
	return true
}

// GraphicsModeLatch: the display mode bits as seen by the pixel generator
// (6569, VICE draw_graphics8 with color_latency): MCM and the rising edges of
// ECM/BMM are latched before pixel 4 of a cycle, the falling edges of ECM/BMM
// before pixel 6; before pixel 7, if MCM has just risen the multicolor
// flip-flop of the shift register is cleared, and the delayed MCM (mcmDelayed,
// which decides multicolor or hires pixels) takes the new value. Bits as in
// displayMode: bit 0 MCM, bit 1 BMM, bit 2 ECM.
type GraphicsModeLatch struct {
	ecmBmm     uint8 // bits 1-2
	mcm        uint8 // bit 0
	mcmDelayed uint8 // bit 0
}

// Pixel4 latches MCM and the rising edges of ECM/BMM.
func (m *GraphicsModeLatch) Pixel4(mode uint8) {
	m.mcm = mode & 1
	m.ecmBmm |= mode & 6
}

// Pixel6 latches the falling edges of ECM/BMM.
func (m *GraphicsModeLatch) Pixel6(mode uint8) {
	m.ecmBmm &= mode & 6
}

// Pixel7 updates the delayed MCM; it reports whether MCM has just risen
// (the multicolor flip-flop must be cleared).
func (m *GraphicsModeLatch) Pixel7() bool {
	rose := m.mcm != 0 && m.mcmDelayed == 0
	m.mcmDelayed = m.mcm
	return rose
}

// Cycle applies the three latches of a whole cycle at once (columns drawn
// without the pixel generator).
func (m *GraphicsModeLatch) Cycle(mode uint8) bool {
	m.Pixel4(mode)
	m.Pixel6(mode)
	return m.Pixel7()
}

// ColorMode returns the mode used to select the pixel colors.
func (m *GraphicsModeLatch) ColorMode() uint8 {
	return m.ecmBmm | m.mcm
}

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
	baseOffset            int     // Offset from bitmap sprPresence
	drawnEnd              int     // end (beam x) of the graphics pixels drawn on this line
	lineIndex             int     // index in video matrix / color line
	pendingFakeColor      int     // colorLine index of a Phi2 fake C-access awaiting the CPU's Phi2 bus byte (-1: none)
	videoMatrix           []uint8 // Video matrix sprPresence
	colorLine             []uint8 // Color line sprPresence
	rowCounter            uint16  // Row counter
	videoCounter          uint16  // Video counter
	videoCounterLatch     uint16  // Video counter base
	displayAccess         uint8   // Display state
	xScroll               uint16  // X scroll value
	yScroll               uint16  // Y scroll value
	displayMode           uint8   // index of current display mode
	bmm                   bool
	ecm                   bool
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
	tail                  *GraphicsColumnTail    // pixels of the last column generated after the CPU access
	modeLatch             GraphicsModeLatch      // display mode bits latched inside the cycle
	gsrLeft               int                    // pixels of the loaded graphics byte not yet output
	backgroundSequencer   []func(int)
	backgroundColor       []func() uint8 // color of the "0" pixels of each display mode (same index as backgroundSequencer)
	memoryRead            [memoryUnitSize]func(uint16)
	textBuffer            *TextBuffer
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
		b0c:                   sourced(srcB0C, 0),
		b1c:                   sourced(srcB1C, 0),
		b2c:                   sourced(srcB2C, 0),
		b3c:                   sourced(srcB3C, 0),
		videoMatrix:           make([]uint8, columnsMax),
		colorLine:             make([]uint8, columnsMax),
		rowCounter:            rowsMax,
		videoCounter:          0,
		videoCounterLatch:     0,
		displayAccess:         0,
		bmm:                   false,
		ecm:                   false,
		badLine:               false,
		badLineEnabler:        false,
		textBuffer:            textBuffer,
		tail:                  NewGraphicsColumnTail(),
	}
	for x := range gr.memoryRead {
		gr.memoryRead[x] = gr.readGraphics
	}
	gr.memoryRead[0] = gr.readGraphicsFake

	gr.gsr = NewGraphicsShiftRegister()

	// backgroundSequencer is a sequence of functions for rendering backgrounds based on the current display mode of GraphicsUnit.
	gr.backgroundColor = []func() uint8{
		gr.backgroundColorB0C,            // text standard
		gr.backgroundColorB0C,            // text multicolor
		gr.backgroundColorBitmapStandard, // bitmap standard
		gr.backgroundColorB0C,            // bitmap multicolor
		gr.backgroundColorECM,            // text ECM
		gr.backgroundColorInvalid,
		gr.backgroundColorInvalid,
		gr.backgroundColorInvalid,
	}
	gr.backgroundSequencer = []func(int){
		gr.drawBackgroundTextStandard,
		gr.drawBackgroundTextMulticolor,
		gr.drawBackgroundBitmapStandard,
		gr.drawBackgroundBitmapMulticolor,
		gr.drawBackgroundTextECM,
		gr.drawBackgroundInvalid,
		gr.drawBackgroundInvalid,
		gr.drawBackgroundInvalid,
	}
	//gr.BaseComponent.Register(factory, parent, "graphicsUnit", instance, gr, references.IdInternalComponent(label, instance, "GraphicsUnit"))
	gr.reflect = NewGraphicsUnitReflect(gr, factory, parent, "graphicsUnit", instance, references.IdInternalComponent(label, instance, "GraphicsUnit"))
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
	gr.b0c = sourced(srcB0C, data)
	gr.beam.Patch(srcB0C, gr.b0c)
}

// WriteB1c sets the value of the b1c field in the GraphicsUnit struct to the provided uint8 data.
func (gr *GraphicsUnit) WriteB1c(data uint8) {
	gr.b1c = sourced(srcB1C, data)
	gr.beam.Patch(srcB1C, gr.b1c)
}

// WriteB2c sets the value of the b2c field with the provided data parameter.
func (gr *GraphicsUnit) WriteB2c(data uint8) {
	gr.b2c = sourced(srcB2C, data)
	gr.beam.Patch(srcB2C, gr.b2c)
}

// WriteB3c sets the b3c property of the GraphicsUnit object to the given data value.
func (gr *GraphicsUnit) WriteB3c(data uint8) {
	gr.b3c = sourced(srcB3C, data)
	gr.beam.Patch(srcB3C, gr.b3c)
}

// SetXScroll sets the horizontal scroll offset for the bgrState rendering system to the specified value.
func (gr *GraphicsUnit) SetXScroll(xScroll uint16) {
	gr.xScroll = xScroll
}

// GetXScroll retrieves the horizontal scroll offset of the bgrState rendering system.
// Returns the current value of `xScroll`.
func (gr *GraphicsUnit) GetXScroll() uint16 {
	return gr.xScroll
}

// SetYScroll sets the vertical scroll offset for the bgrState rendering system to the specified value.
func (gr *GraphicsUnit) SetYScroll(yScroll uint16) {
	gr.yScroll = yScroll
}

// GetYScroll retrieves the vertical scroll offset of the bgrState rendering system.
// Returns the current value of `yScroll`.
func (gr *GraphicsUnit) GetYScroll() uint16 {
	return gr.yScroll
}

// SetDisplayMode sets the current graphical display mode for the GraphicsUnit instance to the specified integer value.
func (gr *GraphicsUnit) SetDisplayMode(displayMode uint8) {
	gr.displayMode = displayMode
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

// offset returns the beam x of the next 8 pixels to draw.
//
//go:nosplit
func (gr *GraphicsUnit) offset() int {
	return gr.baseOffset
}

// ResetOffset resets the base offset of the GraphicsUnit to its default value of 0.
func (gr *GraphicsUnit) ResetOffset() {
	gr.baseOffset = 0
	gr.drawnEnd = 0
	gr.tail.Reset()
	gr.gsrLeft = 0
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
	gr.memoryRead[gr.displayAccess](rasterY)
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
	gr.memoryRead[gr.displayAccess](rasterY)
}

// InhibitGraphics reports whether the last G-access occurred while the vertical border flip-flop was set.
//
//go:nosplit
func (gr *GraphicsUnit) InhibitGraphics() bool {
	return gr.inhibitGfx
}

// FetchData reads a character code from the video matrix at a calculated address based on videoCounter and base offset.
func (gr *GraphicsUnit) FetchData(base uint16) {
	gr.videoMatrix[gr.lineIndex] = gr.memory.ReadByte((gr.videoCounter & 0x3ff) | base)
}

// FetchDataFake fills the video matrix with fake data when AEC is high, simulating CPU access to the address bus.
func (gr *GraphicsUnit) FetchDataFake() {
	gr.videoMatrix[gr.lineIndex] = 0xff
}

// FetchColor reads color data from color RAM for the current video address and stores it in the active color line buffer.
func (gr *GraphicsUnit) FetchColor(base uint16) {
	gr.colorLine[gr.lineIndex] = gr.memory.readColorRam((gr.videoCounter & 0x3ff) | base)
}

// FetchColorFake schedules filling the color line buffer with the low nibble of the CPU's Phi2 data bus while AEC is high.
func (gr *GraphicsUnit) FetchColorFake() {
	gr.colorLine[gr.lineIndex] = 0x0f
	gr.pendingFakeColor = gr.lineIndex
}

// CommitFakeColor resolves a pending fake color C-access from the previous cycle's Phi2 CPU data bus.
//
//go:nosplit
func (gr *GraphicsUnit) CommitFakeColor() {
	if gr.pendingFakeColor >= 0 {
		gr.colorLine[gr.pendingFakeColor] = gr.memory.ReadCpuDataBus() & colorMax
		gr.pendingFakeColor = -1
	}
}

// DrawBackground renders the background using the current display mode
// and updates the bgrState offset and collision state.
func (gr *GraphicsUnit) DrawBackground() {
	gr.flushTail()
	// The shift register keeps shifting out the rest of the last byte (XSCROLL
	// > 0): those pixels still take part in the sprite-background collisions,
	// while the column shows the background (covered by the border on the
	// chip).
	for x := gr.baseOffset; gr.gsrLeft > 0; x++ {
		gr.gsrLeft--
		if gr.gsr.StepPixel(multiColorPixels(gr.modeLatch.ecmBmm|gr.modeLatch.mcmDelayed, gr.gsr.CBuf()), 3)&2 != 0 {
			gr.collisions.SetForegroundAt(x)
		}
	}
	if gr.modeLatch.Cycle(gr.displayMode) {
		gr.gsr.ClearMultiColorFlop()
	}
	gr.backgroundSequencer[gr.displayMode](gr.baseOffset)
	gr.baseOffset += characterPixelWidth
	if gr.baseOffset > gr.drawnEnd {
		gr.drawnEnd = gr.baseOffset
	}
	gr.collisions.IncrementBackgroundOffset()
}

// DrawForeground generates the graphics of the beam column of this cycle:
// pixels 0-3 now, pixels 4-7 after the CPU access (flushTail), with the mode
// bits latched inside the cycle (GraphicsModeLatch). The g-access data are
// loaded into the shift register at pixel XSCROLL of the column; the pixels
// before it continue the previous byte, or, if it is exhausted (first column
// with XSCROLL > 0, XSCROLL increased in the middle of the line), are "0"
// pixels of the mode (background color).
func (gr *GraphicsUnit) DrawForeground() {
	gr.flushTail()
	colStart := gr.baseOffset
	gr.tail.Update(colStart, colStart+int(gr.xScroll), gr.gfxData, gr.charData, gr.colorData)
	gr.drawPixels(colStart, colStart+graphicsTailPixel)
	gr.drawnEnd = colStart + int(gr.xScroll) + characterPixelWidth
	gr.baseOffset += characterPixelWidth
	gr.collisions.IncrementBackgroundOffset()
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
	if gr.bmm {
		// Bitmap Mode: Calculate the address based on the video counter, bitmap base address, and row counter.
		addr = ((gr.videoCounter & 0x03ff) << 3) | gr.memory.GetBitmapBase() | gr.rowCounter
	} else {
		// Text Mode: Calculate the address based on the character code from the video matrix, character base address, and row counter.
		addr = (uint16(gr.videoMatrix[gr.lineIndex]) << 3) | gr.memory.GetCharBase() | gr.rowCounter
	}
	if gr.ecm {
		// Extended Color Mode (ECM): Mask the address to use only the lower 13 bits of the character ROM address.
		addr &= 0xf9ff
	}
	rawGfx := gr.memory.ReadByte(addr)       // Operand the bgrState data (pixel data or character pattern).
	charData := gr.videoMatrix[gr.lineIndex] // Get the character code from the video matrix.
	colorData := gr.colorLine[gr.lineIndex]  // Get the color data from the color RAM.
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
	if gr.ecm {
		rawGfx = gr.memory.ReadByte(0x39ff) // Fake read (ECM).
	} else {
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

// drawBackgroundTextStandard draws 8 background pixels in text standard mode.
func (gr *GraphicsUnit) drawBackgroundTextStandard(offset int) {
	gr.drawDefault(offset, gr.backgroundColorB0C())
}

// drawBackgroundTextMulticolor draws 8 background pixels in text multicolor mode.
func (gr *GraphicsUnit) drawBackgroundTextMulticolor(offset int) {
	gr.drawDefault(offset, gr.backgroundColorB0C())
}

// drawBackgroundBitmapMulticolor draws 8 background pixels in bitmap multicolor mode.
func (gr *GraphicsUnit) drawBackgroundBitmapMulticolor(offset int) {
	gr.drawDefault(offset, gr.backgroundColorB0C())
}

// drawBackgroundBitmapStandard draws 8 background pixels in hires bitmap mode:
// the color of the 8x8 block comes from the *previous* character's data.
func (gr *GraphicsUnit) drawBackgroundBitmapStandard(offset int) {
	gr.drawDefault(offset, gr.backgroundColorBitmapStandard())
}

// drawBackgroundTextECM draws 8 background pixels in ECM.
func (gr *GraphicsUnit) drawBackgroundTextECM(offset int) {
	gr.drawDefault(offset, gr.backgroundColorECM())
}

// drawBackgroundInvalid draws 8 black pixels (invalid modes).
func (gr *GraphicsUnit) drawBackgroundInvalid(offset int) {
	gr.drawDefault(offset, gr.backgroundColorInvalid())
}

// drawDefault sets a color value from the _colors array into the display buffer at the specified offset.
func (gr *GraphicsUnit) drawDefault(offset int, a uint8) {
	gr.beam.Draw8(offset, a)
}

// pixelColor resolves a color source of graphicsColors (with the source of the
// color register in the high nibble, for RasterBeam.Patch).
//
//go:nosplit
func (gr *GraphicsUnit) pixelColor(src uint8) uint8 {
	switch src {
	case gColB0C:
		return gr.b0c
	case gColB1C:
		return gr.b1c
	case gColB2C:
		return gr.b2c
	case gColCBuf:
		return gr.gsr.CBuf() & colorMax
	case gColCBufMC:
		return gr.gsr.CBuf() & 7
	case gColVBufL:
		return gr.gsr.VBuf() & colorMax
	case gColVBufH:
		return gr.gsr.VBuf() >> 4
	case gColECM:
		// ECM: the background register selected by bits 6-7 of the
		// character latched with the graphics data, read now (VICE
		// COL_D02X_EXT: the register, not its value, is latched).
		switch gr.gsr.VBuf() >> 6 {
		case 0b11:
			return gr.b3c
		case 0b10:
			return gr.b2c
		case 0b01:
			return gr.b1c
		default:
			return gr.b0c
		}
	default:
		return 0
	}
}

// drawPixels generates the graphics pixels [x0, x1) of the column of the tail.
//
//go:nosplit
func (gr *GraphicsUnit) drawPixels(x0, x1 int) {
	t := gr.tail
	m := &gr.modeLatch
	for x := x0; x < x1; x++ {
		switch x - t.colStart {
		case 4:
			m.Pixel4(gr.displayMode)
		case 6:
			m.Pixel6(gr.displayMode)
		case 7:
			if m.Pixel7() {
				gr.gsr.ClearMultiColorFlop()
			}
		}
		if t.load && x == t.loadX {
			gr.gsr.Load(t.gBuf, t.vBuf, t.cBuf)
			gr.gsrLeft = characterPixelWidth
			t.load = false
		}
		mode := m.ColorMode()
		if gr.gsrLeft == 0 {
			gr.beam.Draw(x, gr.backgroundColor[mode]())
			continue
		}
		gr.gsrLeft--
		// multicolor (bit pairs) with the delayed MCM and BMM or bit 3 of the
		// color nibble; otherwise hires, value 2 or 3 (VICE: 2 while MCM is
		// latched but the delayed MCM is still 0, the $D023 glitch).
		bmmOrMc := m.ecmBmm&2 != 0 || gr.gsr.CBuf()&8 != 0
		var px uint8
		switch {
		case m.mcmDelayed != 0 && bmmOrMc:
			px = gr.gsr.StepPixel(true, 3)
		case m.mcmDelayed == 0 && bmmOrMc:
			px = gr.gsr.StepPixel(false, 2)
		default:
			px = gr.gsr.StepPixel(false, 3)
		}
		if px&2 != 0 {
			// foreground pixel: sprite-background collisions and priority
			gr.collisions.SetForegroundAt(x)
		}
		gr.beam.Draw(x, gr.pixelColor(graphicsColors[mode][px]))
	}
}

// flushTail generates the pending pixels 4-7 of the column of the previous cycle.
//
//go:nosplit
func (gr *GraphicsUnit) flushTail() {
	if !gr.tail.PendingAck() {
		return
	}
	gr.drawPixels(gr.tail.colStart+graphicsTailPixel, gr.tail.colStart+characterPixelWidth)
}
