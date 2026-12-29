package mos6569

import (
	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// https://www.cebix.net/VIC-Article.txt
// https://www.oxyron.de/html/registers_vic2.html

// go build -gcflags="-m" .

const (
	// RegisterCount is the size of the register space: the chip decodes only the
	// address lines A0-A5, so the 47 registers repeat every 64 bytes.
	RegisterCount = 1 << 6
	registerMask  = RegisterCount - 1
)

// VIC represents a versatile interface controller for managing video output and graphical resources in a system.
// It encapsulates configurations, bgrState components, collision detection, and rendering capabilities for the display.
type VIC struct {
	*component.BaseComponent
	reflect    *VICReflect
	cfg        *config.Config
	memory     *MemoryUnit
	interrupts *Interrupts
	collisions *CollisionsUnit
	sprites    *SpritesUnit
	graphics   *GraphicsUnit
	borders    *BordersUnit
	lightPen   *LightPen
	beam       *RasterBeam

	traceHook func(*TraceSnapshot)

	currPhi1 *SequencerData
	currPhi2 *SequencerData
	label    string
	reads    [RegisterCount]func() uint8
	writes   [RegisterCount]func(uint8)

	socketCycle     func() uint64
	socketBALow     func(bool)
	socketAECLow    func(bool)
	socketLastCycle func()
	socketVBlank    func()

	row25YStart        uint16
	row25YStop         uint16
	row24YStart        uint16
	row24YStop         uint16
	firstDisplayedLine uint16
	lastDisplayedLine  uint16

	cr1 uint8 // VIC register
	cr2 uint8 // VIC register

	rasterX         uint16 // Current raster x position
	rasterY         uint16 // Current raster y position
	rasterYMax      uint16
	baLow           bool   // BA Line
	aecLow          bool   // AEC Line
	aecLowNextCycle uint64 // aecLowNextCycle represents the counter for the next cycle in the AEC low-level operation.
	vBlankNextCycle bool   // vBlankNextCycle indicates whether the next cycle will trigger a vertical blanking interval (vBlank) in the display.
	drawLine        bool
	busPhi2         uint8 // VIC internal data bus in φ2: a CPU access to a VIC register drives it, $FF otherwise (VICE last_bus_phi2)
	lightPenPin     uint8 // Level of the light pen input pin (1 = high/idle), sampled by LightPenTrigger (CIA1 PB4 on the C64)
	textBuffer      *TextBuffer
}

// NewVIC creates and initializes a new VIC instance with default configuration and registers it with the parent component.
func NewVIC(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *VIC {
	vic := &VIC{
		BaseComponent:   component.NewBaseComponent(),
		cr1:             0,
		cr2:             0,
		rasterX:         0,
		rasterY:         0,
		baLow:           false,
		aecLowNextCycle: 0,
		aecLow:          false,
		label:           label,
	}
	vic.BaseComponent.Register(factory, parent, Identifier(), instance, vic, references.IdIMos6569(vic, label, instance))
	vic.reflect = NewVICReflect(vic)
	return vic
}

// Setup initializes the VIC instance by retrieving and assigning its configuration from the factory.
func (vic *VIC) Setup() error {
	vic.cfg = vic.GetFactory().GetConfig()
	return nil
}

// Bind initializes the VIC chip by connecting it to the provided MOS 6569 socket and setting up its components.
// It configures internal structures like sequencers, memory, collisions, bgrState, sprites, and borders.
// Returns an error if any component setup fails during initialization.
func (vic *VIC) Bind(socket references.IMos6569Socket) error {
	displayBuffer := vic.GetFactory().GetIDisplayBuffer()

	vic.socketCycle = socket.Cycle
	vic.socketLastCycle = socket.LastCycle
	vic.socketBALow = socket.BALow
	vic.socketAECLow = socket.AECLow
	vic.socketVBlank = socket.VBlank

	var sequencer *Sequencer
	if socket.TotalRaster() > 300 {
		sequencer = NewSequencerPal(vic)
	} else {
		sequencer = NewSequencerNtsc(vic)
	}
	vic.textBuffer = NewTextBuffer() //(int(sequencer.GetRasterYMax()), columnsMax)

	vic.currPhi1 = sequencer.StartPhi1()
	vic.currPhi2 = sequencer.StartPhi2()
	vic.rasterYMax = sequencer.GetRasterYMax()
	vic.rasterY = vic.rasterYMax
	vic.row25YStart = sequencer.GetRow25YStart()
	vic.row25YStop = sequencer.GetRow25YStop()
	vic.row24YStart = sequencer.GetRow24YStart()
	vic.row24YStop = sequencer.GetRow24YStop()
	vic.firstDisplayedLine = sequencer.GetFirstDisplayedLine()
	vic.lastDisplayedLine = sequencer.GetLastDisplayedLine()

	vic.beam = NewBeam(vic, vic.GetFactory(), vic.label, 0, displayBuffer, sequencer.GetLineWidth(), "")
	vic.memory = NewMemory(vic, vic.GetFactory(), vic.label, 0, socket.ReadRam, socket.ReadColorRam, socket.ReadCharRom, socket.ReadCpuDataBus)
	vic.interrupts = NewInterrupts(vic, vic.GetFactory(), vic.label, 0, socket.IRQTrigger, socket.IRQClearTrigger)
	vic.collisions = NewCollisions(vic, vic.GetFactory(), vic.label, 0, vic.interrupts.Emit)
	vic.graphics = NewGraphics(vic, vic.GetFactory(), vic.label, 0, vic.memory, vic.collisions, vic.beam, vic.rasterYMax, sequencer.GetFirstDmaLine(), sequencer.GetLastDmaLine(), vic.textBuffer)
	vic.sprites = NewSprites(vic, vic.GetFactory(), vic.label, 0, vic.memory, vic.collisions, vic.beam, sequencer.GetLineWidth(), sequencer.GetSpriteXLimit(), vic.textBuffer)
	vic.borders = NewBorder(vic, vic.GetFactory(), vic.label, 0, vic.beam, sequencer.GetLineWidth())
	vic.lightPen = NewLightPen(vic, vic.GetFactory(), vic.label, 0, vic.interrupts.Emit)
	vic.borders.SetDYTop(sequencer.GetRow24YStart())
	vic.borders.SetDYBottom(sequencer.GetRow24YStop())
	vic.vBlankNextCycle = false
	vic.drawLine = false
	vic.busPhi2 = 0xff
	vic.cfg.Bind(vic.configChanged)

	if err := vic.beam.Setup(); err != nil {
		return err
	}
	if err := vic.memory.Setup(); err != nil {
		return err
	}
	if err := vic.interrupts.Setup(); err != nil {
		return err
	}
	if err := vic.collisions.Setup(); err != nil {
		return err
	}
	if err := vic.graphics.Setup(); err != nil {
		return err
	}
	if err := vic.sprites.Setup(); err != nil {
		return err
	}
	if err := vic.borders.Setup(); err != nil {
		return err
	}
	if err := vic.lightPen.Setup(); err != nil {
		return err
	}
	vic.reads = vic.createReadRegister()
	vic.writes = vic.createWriteRegister()

	return nil
}

// Connect establishes a connection using the VIC instance and returns an error if the connection fails.
func (vic *VIC) Connect() error {
	return nil
}

// Internal determines internal functionality status and returns a boolean indicating its state.
func (vic *VIC) Internal() bool {
	return false
}

// Reset reinitializes the VIC instance to its default state by resetting its internal readiness flag.
func (vic *VIC) Reset() {
	//vic.core.ready = false
}

// GetText retrieves the current text data as a byte slice from the VIC's bgrState system.
func (vic *VIC) GetText() []byte {
	return vic.textBuffer.Retrieve()
}

// GetTextString returns the textual content of the VIC object as a string. It is a wrapper around the GetText method.
func (vic *VIC) GetTextString() string {
	return string(vic.GetText())
}

// GetVASignal returns the last byte stored in the VIC instance.
func (vic *VIC) GetVASignal() uint8 {
	return vic.memory.GetLastByte()
}

// configChanged handles updates to the VIC configuration and applies necessary changes to its state.
func (vic *VIC) configChanged() {
}

// Emulate executes exactly one VIC-II clock cycle by coordinating the
// complementary φ2 and φ1 sequencers in lockstep.
//
//go:nosplit
func (vic *VIC) Emulate() {
	vic.currPhi2.fn()
	vic.currPhi1.fn()
	//trace is disabled
	//vic.trace()
	vic.currPhi2 = vic.currPhi2.next
	vic.currPhi1 = vic.currPhi1.next
}

// EmulationRequired returns true if emulation is required for the current VIC (Video Interface Controller) state.
func (vic *VIC) EmulationRequired() bool {
	return true
}

// GetBALow returns the state of the baLow variable, indicating whether the BA low condition is active.
func (vic *VIC) GetBALow() bool {
	return vic.baLow
}

// SetBALow sets the BA (bus-available) signal to low and schedules the AEC signal to be low after 3 cycles if not already set.
func (vic *VIC) SetBALow() {
	if vic.baLow {
		return
	}
	vic.baLow = true
	vic.aecLowNextCycle = vic.socketCycle() + 3
	vic.socketBALow(true)
}

// ClearBALow resets the BA low and AEC low flags in the VIC instance and updates the corresponding socket states.
func (vic *VIC) ClearBALow() {
	if vic.baLow {
		vic.baLow = false
		vic.socketBALow(false)
	}
	if vic.aecLow {
		vic.aecLow = false
		vic.socketAECLow(false)
	}
}

// GetAECLow retrieves the current state of the AEC low flag for the VIC instance. Returns true if enabled, false otherwise.
func (vic *VIC) GetAECLow() bool {
	return vic.aecLow
}

// ChangedVA updates the VIC's virtual address base and triggers the memory pointer update process.
func (vic *VIC) ChangedVA(newVA uint8) {
	vic.memory.SetCIAVABase(newVA)
}

// LightPenTrigger handles triggering the light pen functionality based on the current raster position.
//
// It follows VICE vicii_set_light_pen(): the input is sampled every master
// cycle and the trigger is latched one master cycle later, when the beam has
// already moved to the next X position. The trigger itself is fired from the
// sequencer when the scheduled cycle is reached (TriggerPending).
func (vic *VIC) LightPenTrigger() {
	vic.lightPen.SetState(vic.lightPenState(), vic.socketCycle())
}

// SetLightPen sets the level of the light pen input pin (0 = idle/high, 1 = active/low).
// The board wires CIA1 PB4 to this pin; on an active transition, the trigger is
// scheduled one master cycle later at the current master clock cycle.
func (vic *VIC) SetLightPen(level uint8) {
	vic.lightPenPin = level
	if vic.lightPen != nil && vic.socketCycle != nil {
		vic.lightPen.SetState(level, vic.socketCycle())
	}
}

// lightPenState returns the level of the light pen input pin (1 = high/idle).
func (vic *VIC) lightPenState() uint8 {
	return vic.lightPenPin
}

// comparatorRasterY returns the active raster line seen by the 6569 raster IRQ
// comparator during CPU φ2 writes: in cycle 63 φ2 (currPhi1.cycle == 1), the
// internal raster counter is already transitioning to the next line.
//
//go:nosplit
func (vic *VIC) comparatorRasterY() uint16 {
	if vic.currPhi1.cycle == 1 && vic.rasterY < vic.rasterYMax {
		return vic.rasterY + 1
	}
	return vic.rasterY
}

// ReadRasterY returns the current raster Y position as an 8-bit unsigned integer.
func (vic *VIC) ReadRasterY() uint8 {
	return uint8(vic.rasterY)
}

// WriteCR1 updates the control register CR1 and adjusts various graphical and border settings based on the given data.
func (vic *VIC) WriteCR1(data uint8) {
	vic.cr1 = data
	vic.graphics.SetYScroll(uint16(vic.cr1) & 7)
	if rowSel := (vic.cr1 & 0x8) != 0; rowSel {
		vic.borders.SetDYTop(vic.row25YStart)
		vic.borders.SetDYBottom(vic.row25YStop)
	} else {
		vic.borders.SetDYTop(vic.row24YStart)
		vic.borders.SetDYBottom(vic.row24YStop)
	}
	vic.borders.SetDen((vic.cr1 & 0x10) != 0)
	// In cycle 63 Phi2 (vic.currPhi1.cycle == 1), the 6569 internal raster counter
	// is already transitioning to the next line, so cycle 1 Phi1 will evaluate
	// UpdateVerticalFlipFlop against rasterY+1.
	if vic.currPhi1.cycle != 1 {
		vic.borders.UpdateVerticalFlipFlop(vic.rasterY)
	}
	vic.graphics.SetBmm((vic.cr1 & 0x20) != 0)
	vic.graphics.SetEcm((vic.cr1 & 0x40) != 0)
	//rst8 := (vic.cr1 & 0x80) != 0
	displayMode := ((vic.cr1 & 0x60) | (vic.cr2 & 0x10)) >> 4 //cr1 bit 5-6 (BMM|ECM)| cr2 bit 4 (MCM)
	vic.graphics.SetDisplayMode(displayMode)
	vic.interrupts.WriteRasterHigh(vic.comparatorRasterY(), (uint16(vic.cr1)&0x80)<<1)

	vic.graphics.BadLineVerify(vic.rasterY, vic.borders.GetDen())
}

// ReadCR1 reads the CR1 register, combining specific raster and control bits, and returns the resulting 8-bit value.
func (vic *VIC) ReadCR1() uint8 {
	return uint8((uint16(vic.cr1) & 0x7f) | ((vic.rasterY & 0x100) >> 1))
}

// WriteCR2 updates the CR2 register and adjusts associated bgrState settings like XScroll, column selection, and display mode.
func (vic *VIC) WriteCR2(data uint8) {
	vic.cr2 = data
	vic.graphics.SetXScroll(uint16(vic.cr2) & 7)
	vic.borders.SetColumnSel((vic.cr2 & 0x8) != 0)
	displayMode := ((vic.cr1 & 0x60) | (vic.cr2 & 0x10)) >> 4 //cr1 bit 5-6 (BMM|ECM)| cr2 bit 4 (MCM)
	vic.graphics.SetDisplayMode(displayMode)
}

// ReadCR2 reads the CR2 register value, applies a bitwise OR with 0xC0, and returns the result as an 8-bit unsigned integer.
func (vic *VIC) ReadCR2() uint8 {
	return vic.cr2 | 0xc0
}

// ReadRegister reads a register at the given address and returns the corresponding 8-bit value.
//
//go:nosplit
func (vic *VIC) ReadRegister(addr uint16) uint8 {
	data := vic.reads[addr&registerMask]()
	vic.busPhi2 = data
	return data
}

// WriteRegister writes data to a register at the specified address, handling various control and memory settings.
//
//go:nosplit
func (vic *VIC) WriteRegister(addr uint16, data uint8) {
	vic.busPhi2 = data
	vic.writes[addr&registerMask](data)
}

// createReadRegister initializes an array of functions for reading VIC-II registers based on their respective indices.
// Each register is mapped to a specific read function, or defaults to returning 0xff if unconnected.
func (vic *VIC) createReadRegister() [RegisterCount]func() uint8 {
	var reads [RegisterCount]func() uint8
	var unconnected = func() uint8 {
		return 0xff
	}
	for idx := range reads {
		reads[idx] = unconnected
	}
	reads[0x00] = vic.sprites.ReadMXx0
	reads[0x01] = vic.sprites.ReadMXy0
	reads[0x02] = vic.sprites.ReadMXx1
	reads[0x03] = vic.sprites.ReadMXy1
	reads[0x04] = vic.sprites.ReadMXx2
	reads[0x05] = vic.sprites.ReadMXy2
	reads[0x06] = vic.sprites.ReadMXx3
	reads[0x07] = vic.sprites.ReadMXy3
	reads[0x08] = vic.sprites.ReadMXx4
	reads[0x09] = vic.sprites.ReadMXy4
	reads[0x0a] = vic.sprites.ReadMXx5
	reads[0x0b] = vic.sprites.ReadMXy5
	reads[0x0c] = vic.sprites.ReadMXx6
	reads[0x0d] = vic.sprites.ReadMXy6
	reads[0x0e] = vic.sprites.ReadMXx7
	reads[0x0f] = vic.sprites.ReadMXy7
	reads[0x10] = vic.sprites.ReadMX8
	reads[0x11] = vic.ReadCR1              // Control register 1
	reads[0x12] = vic.ReadRasterY          // Raster counter
	reads[0x13] = vic.lightPen.ReadX       // Light pen X
	reads[0x14] = vic.lightPen.ReadY       // Light pen Y
	reads[0x15] = vic.sprites.ReadMe       // Sprite enabled
	reads[0x16] = vic.ReadCR2              // Control register 2
	reads[0x17] = vic.sprites.ReadMYe      // Sprite Y expansion
	reads[0x18] = vic.memory.GetVABase     // MemoryUnit pointers
	reads[0x19] = vic.interrupts.ReadLatch // IRQ latch
	reads[0x1a] = vic.interrupts.ReadMask  // IRQ mask
	reads[0x1b] = vic.sprites.ReadMDp      // Sprite data priority
	reads[0x1c] = vic.sprites.ReadMMc      // Sprite multicolor
	reads[0x1d] = vic.sprites.ReadMXe      // Sprite X expansion
	reads[0x1e] = vic.collisions.RetrieveSprite2Sprite
	reads[0x1f] = vic.collisions.RetrieveSprite2Background
	reads[0x20] = vic.borders.ReadEc
	reads[0x21] = vic.graphics.ReadB0c
	reads[0x22] = vic.graphics.ReadB1c
	reads[0x23] = vic.graphics.ReadB2c
	reads[0x24] = vic.graphics.ReadB3c
	reads[0x25] = vic.sprites.ReadMM0
	reads[0x26] = vic.sprites.ReadMM1
	reads[0x27] = vic.sprites.ReadMXc0
	reads[0x28] = vic.sprites.ReadMXc1
	reads[0x29] = vic.sprites.ReadMXc2
	reads[0x2a] = vic.sprites.ReadMXc3
	reads[0x2b] = vic.sprites.ReadMXc4
	reads[0x2c] = vic.sprites.ReadMXc5
	reads[0x2d] = vic.sprites.ReadMXc6
	reads[0x2e] = vic.sprites.ReadMXc7
	return reads
}

// createWriteRegister initializes an array of functions for writing data to various VIC-II registers.
func (vic *VIC) createWriteRegister() [RegisterCount]func(uint8) {
	var writes [RegisterCount]func(uint8)
	var unconnected = func(uint8) {}
	for idx := range writes {
		writes[idx] = unconnected
	}
	writes[0x00] = vic.sprites.WriteMXx0
	writes[0x01] = vic.sprites.WriteMXy0
	writes[0x02] = vic.sprites.WriteMXx1
	writes[0x03] = vic.sprites.WriteMXy1
	writes[0x04] = vic.sprites.WriteMXx2
	writes[0x05] = vic.sprites.WriteMXy2
	writes[0x06] = vic.sprites.WriteMXx3
	writes[0x07] = vic.sprites.WriteMXy3
	writes[0x08] = vic.sprites.WriteMXx4
	writes[0x09] = vic.sprites.WriteMXy4
	writes[0x0a] = vic.sprites.WriteMXx5
	writes[0x0b] = vic.sprites.WriteMXy5
	writes[0x0c] = vic.sprites.WriteMXx6
	writes[0x0d] = vic.sprites.WriteMXy6
	writes[0x0e] = vic.sprites.WriteMXx7
	writes[0x0f] = vic.sprites.WriteMXy7
	writes[0x10] = vic.sprites.WriteMX8
	writes[0x11] = vic.WriteCR1                                                                      // Control register 1
	writes[0x12] = func(data uint8) { vic.interrupts.WriteRasterLow(vic.comparatorRasterY(), data) } // Raster counter low
	writes[0x13] = vic.lightPen.WriteX                                                               // Light pen X
	writes[0x14] = vic.lightPen.WriteY                                                               // Light pen Y
	writes[0x15] = vic.sprites.WriteMe                                                               // Sprite enabled
	writes[0x16] = vic.WriteCR2                                                                      // Control register 2
	writes[0x17] = vic.sprites.WriteMYe                                                              // Sprite Y expansion
	writes[0x18] = vic.memory.SetVABase                                                              // MemoryUnit pointers
	writes[0x19] = vic.interrupts.WriteLatch                                                         // IRQ Latch
	writes[0x1a] = vic.interrupts.WriteMask                                                          // IRQ mask
	writes[0x1b] = vic.sprites.WriteMDp                                                              // Sprite data priority
	writes[0x1c] = vic.sprites.WriteMMc                                                              // Sprite Color
	writes[0x1d] = vic.sprites.WriteMXe                                                              // Sprite X expansion
	writes[0x1e] = vic.collisions.SetSprite                                                          // Sprite-sprite collision
	writes[0x1f] = vic.collisions.SetBackground                                                      // Sprite-background collision
	writes[0x20] = vic.borders.WriteEc
	writes[0x21] = vic.graphics.WriteB0c
	writes[0x22] = vic.graphics.WriteB1c
	writes[0x23] = vic.graphics.WriteB2c
	writes[0x24] = vic.graphics.WriteB3c
	writes[0x25] = vic.sprites.WriteMM0
	writes[0x26] = vic.sprites.WriteMM1
	writes[0x27] = vic.sprites.WriteMXc0
	writes[0x28] = vic.sprites.WriteMXc1
	writes[0x29] = vic.sprites.WriteMXc2
	writes[0x2a] = vic.sprites.WriteMXc3
	writes[0x2b] = vic.sprites.WriteMXc4
	writes[0x2c] = vic.sprites.WriteMXc5
	writes[0x2d] = vic.sprites.WriteMXc6
	writes[0x2e] = vic.sprites.WriteMXc7
	return writes
}

// drawColumnBackground generates the φ1 half of the beam column of this
// cycle: background, then sprites, then border (φ2: SequencerPhi2).
//
//go:nosplit
func (vic *VIC) drawColumnBackground() {
	x0 := vic.graphics.GetOffset()
	vic.beam.BeginColumn(x0)
	vic.graphics.DrawBackground()
	vc, da := vic.graphics.GetDisplayAccess()
	vic.sprites.DrawColumn(vc, da, x0)
	vic.borders.DrawColumn()
}

// drawColumnDrain generates the φ1 half of Cycle 57 PAL / 59 NTSC, shifting
// out any remaining XSCROLL pixels of the 40th character when the right border
// is opened (φ2: SequencerPhi2).
//
//go:nosplit
func (vic *VIC) drawColumnDrain() {
	x0 := vic.graphics.GetOffset()
	vic.beam.BeginColumn(x0)
	if vic.graphics.InhibitGraphics() {
		vic.graphics.DrawBackground()
	} else {
		vic.graphics.DrawDrain()
	}
	vc, da := vic.graphics.GetDisplayAccess()
	vic.sprites.DrawColumn(vc, da, x0)
	vic.borders.DrawColumn()
}

// drawColumnDisplay generates the φ1 half of the beam column of this cycle:
// graphics (background when the vertical border inhibited the g-access,
// foreground otherwise), then sprites, then border (φ2: SequencerPhi2).
//
//go:nosplit
func (vic *VIC) drawColumnDisplay() {
	x0 := vic.graphics.GetOffset()
	vic.beam.BeginColumn(x0)
	if vic.graphics.InhibitGraphics() {
		vic.graphics.DrawBackground()
	} else {
		vic.graphics.DrawForeground()
	}
	vc, da := vic.graphics.GetDisplayAccess()
	vic.sprites.DrawColumn(vc, da, x0)
	vic.borders.DrawColumn()
}

// lightPenTick samples the light-pen input pin and, when a trigger is pending,
// latches the beam position.
//
//go:nosplit
func (vic *VIC) lightPenTick() {
	vic.LightPenTrigger()
	if vic.lightPen.frameStart {
		// the trigger is cleared and, while the pen is held down, a retrigger fires with the beam at the left edge.
		vic.lightPen.frameStart = false
		vic.lightPen.TriggerClear()
		if vic.lightPenState() != 0 {
			vic.lightPen.SetXExtraBits(vic.lightPen.ColorLatency())
			vic.lightPen.Trigger(true, 0xd1, 0, false)
		}
		return
	}
	if vic.lightPen.TriggerPending(vic.socketCycle()) {
		skipLastLine := vic.rasterY == vic.rasterYMax
		y := vic.rasterY
		if vic.currPhi1.cycle == 1 && !skipLastLine {
			y++
		}
		vic.lightPen.Trigger(false, uint16(vic.rasterX)/2, y, skipLastLine)
	}
}
