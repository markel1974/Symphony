package mos6569

// TraceSnapshot is the per-cycle observation of the VIC-II's complete internal
// state, taken AFTER the current sequencer phase ran and BEFORE advancing to
// the next one. It exists so an external debugger can watch the chip's real
// behavior cycle by cycle without the hot path knowing about it.
type TraceSnapshot struct {
	Phase       uint8  // sequencer phase number of the function that just ran (SequencerData.cycle)
	Cycle       uint32 // total cycles since Reset
	Raster      uint16 // raster line currently being drawn
	RasterX     uint16 // raster X in pixels within the line
	Video       uint16 // video matrix pointer
	CycleBorder uint8  // border phase number
	ScreenX     int    // beam x of the column being drawn (-1 if none)

	// Sprites: per-sprite hardware state.
	Sprites [8]SpriteTrace

	SpriteEnable byte // $d015
	DmaFlags     byte // $d010 low nibble (sprites currently in DMA)
	SpriteMmode  byte // $d01c
	SpriteMmode2 byte // $d01c high nibble ($d01c is a single register; both read it)
	SpriteExpc   byte // $d01d
	SpriteEc     byte // $d017

	// LightPen: observable state of the light-pen trigger logic.
	Pin         uint8  // level of the light pen input pin (1 = high/idle)
	LpState     uint8  // lightPen.state
	LpX         uint16 // latched beam X ($d013)
	LpY         uint16 // latched beam Y ($d014)
	LpTriggered bool   // a trigger was already latched this frame
	LpCycle     uint64 // absolute cycle at which the pending trigger fires (lightPenMaxCycle = none)
}

// SpriteTrace is the observable state of one sprite in a TraceSnapshot.
//
// The field names are those of the previous sprite model, kept for the
// existing trace consumers: Started = pixel generator active, Exhausted =
// shift register and pixel register empty, ReloadingInCycle = shift register
// halted by the sprite DMA; Reloaded, FromFetch, LatchIndex and StartX no
// longer exist in the chip model and are always zero.
type SpriteTrace struct {
	Started          bool
	Exhausted        bool
	Reloaded         bool
	ReloadingInCycle bool
	FromFetch        bool
	DataCounter      uint16
	LatchIndex       int
	StartX           int
	Data0            int
	Data1            int
	Data2            int
}

// SetTraceHook installs a function invoked after every sequencer phase with a
// snapshot of the chip state. Passing nil disables tracing. The hook is on the
// critical path only when set; production code never sets it.
func (vic *VIC) SetTraceHook(hook func(*TraceSnapshot)) {
	vic.traceHook = hook
}

// trace emits a snapshot if a hook is installed.
func (vic *VIC) trace() {
	if vic.traceHook == nil {
		return
	}
	vic.traceHook(vic.snapshot())
}

func (vic *VIC) snapshot() *TraceSnapshot {
	video, _ := vic.graphics.GetDisplayAccess()
	s := &TraceSnapshot{
		Phase:        vic.currPhi1.cycle,
		Cycle:        uint32(vic.socketCycle()),
		Raster:       vic.rasterY,
		RasterX:      vic.rasterX,
		Video:        video,
		CycleBorder:  vic.currPhi1.cycleBorder,
		ScreenX:      vic.beam.ColumnStart(),
		SpriteEnable: vic.sprites.ReadMe(),
		DmaFlags:     vic.sprites.GetDMAFlag(0x0f),
		SpriteMmode:  vic.sprites.ReadMMc(),
		SpriteExpc:   vic.sprites.ReadMXe(),
		Pin:          vic.lightPenPin,
		LpState:      vic.lightPen.state,
		LpX:          vic.lightPen.x,
		LpY:          vic.lightPen.y,
		LpTriggered:  vic.lightPen.triggered,
		LpCycle:      vic.lightPen.triggerCycle,
	}
	for i := 0; i < 8; i++ {
		sp := vic.sprites.Sprite(i)
		st := &s.Sprites[i]
		st.Started = sp.IsActive()
		st.Exhausted = sp.sr.Empty()
		st.ReloadingInCycle = sp.isHalted()
		st.DataCounter = sp.Counter()
		st.Data0 = int(sp.latch.data[latchData0])
		st.Data1 = int(sp.latch.data[latchData1])
		st.Data2 = int(sp.latch.data[latchData2])
	}
	return s
}
