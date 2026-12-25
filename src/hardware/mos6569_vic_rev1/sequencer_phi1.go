package mos6569

// SequencerPhi1 drives the φ1 half of each VIC-II clock cycle (before the CPU φ2 bus window).
type SequencerPhi1 struct {
	data []*SequencerData
}

// NewSequencerPhi1Pal constructs the 63-cycle PAL φ1 circular sequencer.
func NewSequencerPhi1Pal(vic *VIC, borderFirstCycle uint8) *SequencerPhi1 {
	seq := &SequencerPhi1{data: make([]*SequencerData, 0, 63)}
	seq.add(vic.phi1Sprite3DMAPhase1AndInit)
	seq.add(vic.phi1Sprite3DMAPhase2AndVBlank)
	seq.add(vic.phi1Sprite4DMAPhase1)
	seq.add(vic.phi1Sprite4DMAPhase2)
	seq.add(vic.phi1Sprite5DMAPhase1)
	seq.add(vic.phi1Sprite5DMAPhase2)
	seq.add(vic.phi1Sprite6DMAPhase1)
	seq.add(vic.phi1Sprite6DMAPhase2)
	seq.add(vic.phi1Sprite7DMAPhase1)
	seq.add(vic.phi1Sprite7DMAPhase2)
	seq.add(vic.phi1Refresh)
	seq.add(vic.phi1SetupBadLineCheck)
	seq.add(vic.phi1SetupRasterXReset)
	seq.add(vic.phi1SetupVCounterLoad)
	seq.add(vic.phi1SetupRCounterCheckAndSpritePipe1)
	seq.add(vic.phi1DisplayFirstFetchAndSpritePipe2)
	seq.add(vic.phi1DisplayMainFetchC40)
	seq.add(vic.phi1DisplayMainFetchC38)
	for i := 0; i < drawLoopCycles; i++ {
		seq.add(vic.phi1DisplayMainFetch)
	}
	seq.add(vic.phi1DMASetupAndTeardownLastFetch)
	seq.add(vic.phi1TeardownIdle)
	seq.add(vic.phi1TeardownCommitSpriteFlags)
	seq.add(vic.phi1Sprite0DMAPhase1AndScanLineEnd)
	seq.add(vic.phi1Sprite0DMAPhase2)
	seq.add(vic.phi1Sprite1DMAPhase1)
	seq.add(vic.phi1Sprite1DMAPhase2)
	seq.add(vic.phi1Sprite2DMAPhase1)
	seq.add(vic.phi1Sprite2DMAPhase2AndTeardownFinal)
	finalizeSequencerRing(seq.data, borderFirstCycle)
	return seq
}

// NewSequencerPhi1Ntsc constructs the 65-cycle NTSC φ1 circular sequencer.
func NewSequencerPhi1Ntsc(vic *VIC, borderFirstCycle uint8) *SequencerPhi1 {
	seq := &SequencerPhi1{data: make([]*SequencerData, 0, 65)}
	seq.add(vic.phi1Sprite3DMAPhase1AndInit)
	seq.add(vic.phi1Sprite3DMAPhase2AndVBlank)
	seq.add(vic.phi1Sprite4DMAPhase1)
	seq.add(vic.phi1Sprite4DMAPhase2)
	seq.add(vic.phi1Sprite5DMAPhase1)
	seq.add(vic.phi1Sprite5DMAPhase2)
	seq.add(vic.phi1Sprite6DMAPhase1)
	seq.add(vic.phi1Sprite6DMAPhase2)
	seq.add(vic.phi1Sprite7DMAPhase1)
	seq.add(vic.phi1Sprite7DMAPhase2)
	seq.add(vic.phi1Refresh)
	seq.add(vic.phi1SetupBadLineCheck)
	seq.add(vic.phi1SetupRasterXReset)
	seq.add(vic.phi1SetupVCounterLoad)
	seq.add(vic.phi1SetupRCounterCheckAndSpritePipe1)
	seq.add(vic.phi1DisplayFirstFetchAndSpritePipe2)
	seq.add(vic.phi1DisplayMainFetchC40)
	seq.add(vic.phi1DisplayMainFetchC38)
	for i := 0; i < drawLoopCycles; i++ {
		seq.add(vic.phi1DisplayMainFetch)
	}
	seq.add(vic.phi1DMASetupAndTeardownLastFetch)
	// The two extra NTSC cycles are refresh cycles.
	seq.add(vic.phi1Refresh)
	seq.add(vic.phi1Refresh)
	seq.add(vic.phi1TeardownIdle)
	seq.add(vic.phi1TeardownCommitSpriteFlags)
	seq.add(vic.phi1Sprite0DMAPhase1AndScanLineEnd)
	seq.add(vic.phi1Sprite0DMAPhase2)
	seq.add(vic.phi1Sprite1DMAPhase1)
	seq.add(vic.phi1Sprite1DMAPhase2)
	seq.add(vic.phi1Sprite2DMAPhase1)
	seq.add(vic.phi1Sprite2DMAPhase2AndTeardownFinal)
	finalizeSequencerRing(seq.data, borderFirstCycle)
	return seq
}

// add appends a new sequencer node wrapping fn to the φ1 sequence.
func (seq *SequencerPhi1) add(fn func()) {
	seq.data = append(seq.data, NewSequencerData(fn))
}

// Start returns the first cycle node (cycle 1) of the φ1 sequencer.
func (seq *SequencerPhi1) Start() *SequencerData {
	return seq.data[0]
}

// Len returns the number of cycles per scan-line in the φ1 sequencer.
func (seq *SequencerPhi1) Len() int {
	return len(seq.data)
}

// phi1Sprite3DMAPhase1AndInit: Cycle 1 φ1 — horizontal blanking start, raster line increment,
// Sprite 3 pointer fetch (φ1) and scheduling of Sprite 3 byte 0 (φ2).
//
//go:nosplit
func (vic *VIC) phi1Sprite3DMAPhase1AndInit() {
	vic.sprites.Prepare()
	vic.LightPenTrigger()
	if vic.rasterY >= vic.rasterYMax {
		vic.vBlankNextCycle = true
	} else {
		vic.rasterY++
		vic.borders.UpdateVerticalFlipFlop(vic.rasterY)
		vic.interrupts.VerifyRasterY(vic.rasterY)
		vic.graphics.BadLineVerify(vic.rasterY, vic.borders.GetDen())
		vic.drawLine = (vic.rasterY >= vic.firstDisplayedLine) && (vic.rasterY <= vic.lastDisplayedLine)
	}
	vic.sprites.DMAPointerCycle(3)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite3) != 0 {
		vic.sprites.ActivateSprite(3)
		vic.sprites.ReadPtr(vic.memory.GetMatrixBase())
	}
	vic.sprites.Phase2AccessStart(3, 0, vic.aecLow)
	vic.sprites.StepHBlank(-96)
	if vic.sprites.GetDMAFlag(bitSprite3|bitSprite4) == 0 {
		vic.ClearBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite3DMAPhase2AndVBlank: Cycle 2 φ1 — VBlank trigger if scheduled, Sprite 3 byte 1 fetch (φ1)
// and scheduling of Sprite 3 byte 2 (φ2), BA assertion for Sprite 5.
//
//go:nosplit
func (vic *VIC) phi1Sprite3DMAPhase2AndVBlank() {
	if vic.vBlankNextCycle {
		vic.vBlankNextCycle = false
		vic.lightPen.frameStart = true
		vic.LightPenTrigger()
		vic.beam.ResetLineOffset()
		vic.graphics.ResetVideoCounterLatch()
		vic.memory.ResetRefreshCounter()

		vic.rasterY = 0
		vic.borders.UpdateVerticalFlipFlop(vic.rasterY)
		vic.interrupts.VerifyRasterY(vic.rasterY)
		vic.graphics.BadLineVerify(vic.rasterY, vic.borders.GetDen())
		vic.drawLine = (vic.rasterY >= vic.firstDisplayedLine) && (vic.rasterY <= vic.lastDisplayedLine)

		vic.socketVBlank()
	}
	vic.lightPenTick()
	vic.graphics.ResetOffset()
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite3) != 0 {
		vic.sprites.ActivateSprite(3)
		vic.sprites.ReadData(1)
	} else {
		vic.sprites.IdleData(3, vic.memory.ReadIdle())
	}
	vic.sprites.Phase2AccessStart(3, 2, vic.aecLow)
	vic.sprites.DMADataCycle(3)
	vic.sprites.StepHBlank(-88)
	if vic.sprites.GetDMAFlag(bitSprite5) != 0 {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite4DMAPhase1: Cycle 3 φ1 — Sprite 4 pointer fetch (φ1) and scheduling of byte 0 (φ2).
//
//go:nosplit
func (vic *VIC) phi1Sprite4DMAPhase1() {
	vic.sprites.DMAPointerCycle(4)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite4) != 0 {
		vic.sprites.ActivateSprite(4)
		vic.sprites.ReadPtr(vic.memory.GetMatrixBase())
	}
	vic.sprites.Phase2AccessStart(4, 0, vic.aecLow)
	vic.sprites.StepHBlank(-80)
	if vic.sprites.GetDMAFlag(bitSprite4|bitSprite5) == 0 {
		vic.ClearBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite4DMAPhase2: Cycle 4 φ1 — Sprite 4 byte 1 fetch (φ1) and scheduling of byte 2 (φ2), BA for Sprite 6.
//
//go:nosplit
func (vic *VIC) phi1Sprite4DMAPhase2() {
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite4) != 0 {
		vic.sprites.ActivateSprite(4)
		vic.sprites.ReadData(1)
	} else {
		vic.sprites.IdleData(4, vic.memory.ReadIdle())
	}
	vic.sprites.Phase2AccessStart(4, 2, vic.aecLow)
	vic.sprites.DMADataCycle(4)
	vic.sprites.StepHBlank(-72)
	if vic.sprites.GetDMAFlag(bitSprite6) != 0 {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite5DMAPhase1: Cycle 5 φ1 — Sprite 5 pointer fetch (φ1) and scheduling of byte 0 (φ2).
//
//go:nosplit
func (vic *VIC) phi1Sprite5DMAPhase1() {
	vic.sprites.DMAPointerCycle(5)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite5) != 0 {
		vic.sprites.ActivateSprite(5)
		vic.sprites.ReadPtr(vic.memory.GetMatrixBase())
	}
	vic.sprites.Phase2AccessStart(5, 0, vic.aecLow)
	vic.sprites.StepHBlank(-64)
	if vic.sprites.GetDMAFlag(bitSprite5|bitSprite6) == 0 {
		vic.ClearBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite5DMAPhase2: Cycle 6 φ1 — Sprite 5 byte 1 fetch (φ1) and scheduling of byte 2 (φ2), BA for Sprite 7.
//
//go:nosplit
func (vic *VIC) phi1Sprite5DMAPhase2() {
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite5) != 0 {
		vic.sprites.ActivateSprite(5)
		vic.sprites.ReadData(1)
	} else {
		vic.sprites.IdleData(5, vic.memory.ReadIdle())
	}
	vic.sprites.Phase2AccessStart(5, 2, vic.aecLow)
	vic.sprites.DMADataCycle(5)
	vic.sprites.StepHBlank(-56)
	if vic.sprites.GetDMAFlag(bitSprite7) != 0 {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite6DMAPhase1: Cycle 7 φ1 — Sprite 6 pointer fetch (φ1) and scheduling of byte 0 (φ2).
//
//go:nosplit
func (vic *VIC) phi1Sprite6DMAPhase1() {
	vic.sprites.DMAPointerCycle(6)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite6) != 0 {
		vic.sprites.ActivateSprite(6)
		vic.sprites.ReadPtr(vic.memory.GetMatrixBase())
	}
	vic.sprites.Phase2AccessStart(6, 0, vic.aecLow)
	vic.sprites.StepHBlank(-48)
	if vic.sprites.GetDMAFlag(bitSprite6|bitSprite7) == 0 {
		vic.ClearBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite6DMAPhase2: Cycle 8 φ1 — Sprite 6 byte 1 fetch (φ1) and scheduling of byte 2 (φ2).
//
//go:nosplit
func (vic *VIC) phi1Sprite6DMAPhase2() {
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite6) != 0 {
		vic.sprites.ActivateSprite(6)
		vic.sprites.ReadData(1)
	} else {
		vic.sprites.IdleData(6, vic.memory.ReadIdle())
	}
	vic.sprites.Phase2AccessStart(6, 2, vic.aecLow)
	vic.sprites.DMADataCycle(6)
	vic.sprites.StepHBlank(-40)
	vic.rasterX += 8
}

// phi1Sprite7DMAPhase1: Cycle 9 φ1 — Sprite 7 pointer fetch (φ1) and scheduling of byte 0 (φ2).
//
//go:nosplit
func (vic *VIC) phi1Sprite7DMAPhase1() {
	vic.sprites.DMAPointerCycle(7)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite7) != 0 {
		vic.sprites.ActivateSprite(7)
		vic.sprites.ReadPtr(vic.memory.GetMatrixBase())
	}
	vic.sprites.Phase2AccessStart(7, 0, vic.aecLow)
	vic.sprites.StepHBlank(-32)
	if vic.sprites.GetDMAFlag(bitSprite7) == 0 {
		vic.ClearBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite7DMAPhase2: Cycle 10 φ1 — Sprite 7 byte 1 fetch (φ1) and scheduling of byte 2 (φ2).
//
//go:nosplit
func (vic *VIC) phi1Sprite7DMAPhase2() {
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite7) != 0 {
		vic.sprites.ActivateSprite(7)
		vic.sprites.ReadData(1)
	} else {
		vic.sprites.IdleData(7, vic.memory.ReadIdle())
	}
	vic.sprites.Phase2AccessStart(7, 2, vic.aecLow)
	vic.sprites.DMADataCycle(7)
	vic.sprites.StepHBlank(-24)
	vic.rasterX += 8
}

// phi1Refresh: Cycle 11 φ1 (and extra NTSC refresh cycles 56-57) — DRAM refresh access, BA cleared.
//
//go:nosplit
func (vic *VIC) phi1Refresh() {
	vic.graphics.AcquireDisplayAccessIfBadLine()
	vic.ClearBALow()
	vic.memory.AccessRefresh()
	if vic.currPhi1.cycle < 13 {
		vic.sprites.StepHBlank(-16)
	}
	vic.rasterX += 8
}

// phi1SetupBadLineCheck: Cycle 12 φ1 — DRAM refresh access and first Bad Line BA assertion check.
//
//go:nosplit
func (vic *VIC) phi1SetupBadLineCheck() {
	vic.memory.AccessRefresh()
	vic.graphics.AcquireDisplayAccessIfBadLine()
	vic.sprites.StepHBlank(-8)
	if vic.graphics.BadLine() {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1SetupRasterXReset: Cycle 13 φ1 — left border start, DRAM refresh access, rasterX reset.
//
//go:nosplit
func (vic *VIC) phi1SetupRasterXReset() {
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnBackground()
	vic.memory.AccessRefresh()
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.graphics.BadLine() {
		vic.SetBALow()
	}
	vic.rasterX = 0xfffc
	vic.rasterX += 8
}

// phi1SetupVCounterLoad: Cycle 14 φ1 — DRAM refresh access, VC loaded from VCBASE, RC reset on Bad Line.
//
//go:nosplit
func (vic *VIC) phi1SetupVCounterLoad() {
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnBackground()
	vic.memory.AccessRefresh()
	vic.graphics.AcquireDisplayAccessIfBadLine()
	vic.graphics.ResetRowCounterIfBadLine()
	if vic.graphics.BadLine() {
		vic.SetBALow()
	}
	vic.graphics.UpdateVideoCounter()
	vic.rasterX += 8
}

// phi1SetupRCounterCheckAndSpritePipe1: Cycle 15 φ1 — final DRAM refresh access, sprite Y-expansion
// counter check, VMLI reset (the C-access of cycle 15 runs in SequencerPhi2).
//
//go:nosplit
func (vic *VIC) phi1SetupRCounterCheckAndSpritePipe1() {
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnBackground()
	vic.memory.AccessRefresh()
	vic.graphics.AcquireDisplayAccessIfBadLine()
	vic.sprites.TryIncrementCounterBase()
	vic.graphics.ResetLineIndex()
	if vic.graphics.BadLine() {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1DisplayFirstFetchAndSpritePipe2: Cycle 16 φ1 — first G-access, sprite MCBASE commit
// (the second C-access runs in SequencerPhi2).
//
//go:nosplit
func (vic *VIC) phi1DisplayFirstFetchAndSpritePipe2() {
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnBackground()
	vic.graphics.LatchVerticalBorder(vic.borders.VerticalFlipFlop())
	vic.graphics.FetchMemoryOnLine(vic.rasterY)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	vic.sprites.CommitIncrementCounterBase()
	if vic.graphics.BadLine() {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1DisplayMainFetchC40: Cycle 17 φ1 — left horizontal border comparators, φ1 pixels 0-3 of first
// display column, second G-access (C-access and φ2 pixels 4-7 run in SequencerPhi2).
//
//go:nosplit
func (vic *VIC) phi1DisplayMainFetchC40() {
	vic.borders.Column40Update(vic.rasterY)
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnDisplay()
	vic.graphics.FetchMemoryOnLine(vic.rasterY)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.graphics.BadLine() {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1DisplayMainFetchC38: Cycle 18 φ1 — φ1 pixels 0-3 of second display column, third G-access
// (C-access and φ2 pixels 4-7 run in SequencerPhi2).
//
//go:nosplit
func (vic *VIC) phi1DisplayMainFetchC38() {
	vic.borders.Column38Update(vic.rasterY)
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnDisplay()
	vic.graphics.FetchMemoryOnLine(vic.rasterY)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.graphics.BadLine() {
		vic.SetBALow()
	}
	vic.graphics.CommitCharData()
	vic.rasterX += 8
}

// phi1DisplayMainFetch: Cycles 19..54 φ1 — φ1 pixels 0-3 of display column and G-access
// (C-access and φ2 pixels 4-7 run in SequencerPhi2).
//
//go:nosplit
func (vic *VIC) phi1DisplayMainFetch() {
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnDisplay()
	vic.graphics.FetchMemoryOnLine(vic.rasterY)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.graphics.BadLine() {
		vic.SetBALow()
	}
	vic.graphics.CommitCharData()
	vic.rasterX += 8
}

// phi1DMASetupAndTeardownLastFetch: Cycle 55 φ1 — 38-col right border comparator, φ1 pixels 0-3,
// 40th G-access, first sprite DMA check, BA for Sprite 0.
//
//go:nosplit
func (vic *VIC) phi1DMASetupAndTeardownLastFetch() {
	vic.borders.Column55Apply()
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnDisplay()
	vic.graphics.FetchMemoryOnLine(vic.rasterY)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	vic.sprites.dmaStartedCycle55 = 0
	vic.sprites.UpdateDMA(vic.rasterY)
	if vic.sprites.GetDMAFlag(bitSprite0) != 0 {
		vic.SetBALow()
	} else {
		vic.ClearBALow()
	}
	vic.graphics.CommitCharData()
	vic.rasterX += 8
}

// phi1TeardownIdle: Cycle 56 φ1 (58 NTSC) — φ1 pixels 0-3 of 40th display column, idle access,
// sprite Y-expansion toggle and second sprite DMA check.
//
//go:nosplit
func (vic *VIC) phi1TeardownIdle() {
	vic.borders.Column38Apply()
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnDisplay()
	vic.memory.AccessIdle()
	vic.graphics.AcquireDisplayAccessIfBadLine()
	vic.sprites.UpdateYExpansion()
	vic.sprites.UpdateDMA(vic.rasterY)
	if vic.sprites.GetDMAFlag(bitSprite0) != 0 {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1TeardownCommitSpriteFlags: Cycle 57 φ1 (59 NTSC) — 40-col right border comparator,
// sprite flags commit, φ1 right-border column, idle access, BA for Sprite 1.
//
//go:nosplit
func (vic *VIC) phi1TeardownCommitSpriteFlags() {
	vic.borders.Column40Apply()
	vic.sprites.CommitSpriteFlags()
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnBackground()
	vic.memory.AccessIdle()
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite1) != 0 {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite0DMAPhase1AndScanLineEnd: Cycle 58 φ1 (60 NTSC) — Sprite 0 display check and pointer fetch (φ1),
// scheduling of Sprite 0 byte 0 (φ2), RC/display-state end-of-scanline transition.
//
//go:nosplit
func (vic *VIC) phi1Sprite0DMAPhase1AndScanLineEnd() {
	vic.sprites.DMAPointerCycle(0)
	vic.sprites.PrepareSpriteFlags(vic.rasterY)
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnBackground()
	if vic.sprites.GetDMAFlag(bitSprite0) != 0 {
		vic.sprites.ActivateSprite(0)
		vic.sprites.ReadPtr(vic.memory.GetMatrixBase())
	}
	vic.sprites.Phase2AccessStart(0, 0, vic.aecLow)
	vic.graphics.TryAcquireDisplayAccessOnScanlineEnd()
	vic.rasterX += 8
}

// phi1Sprite0DMAPhase2: Cycle 59 φ1 (61 NTSC) — Sprite 0 byte 1 fetch (φ1), scheduling of byte 2 (φ2),
// φ1 right-border column, BA for Sprite 2.
//
//go:nosplit
func (vic *VIC) phi1Sprite0DMAPhase2() {
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite0) != 0 {
		vic.sprites.ActivateSprite(0)
		vic.sprites.ReadData(1)
	} else {
		vic.sprites.IdleData(0, vic.memory.ReadIdle())
	}
	vic.sprites.Phase2AccessStart(0, 2, vic.aecLow)
	vic.sprites.DMADataCycle(0)
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnBackground()
	if vic.sprites.GetDMAFlag(bitSprite2) != 0 {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite1DMAPhase1: Cycle 60 φ1 (62 NTSC) — last visible right-border column φ1,
// Sprite 1 pointer fetch (φ1) and scheduling of byte 0 (φ2).
//
//go:nosplit
func (vic *VIC) phi1Sprite1DMAPhase1() {
	vic.sprites.DMAPointerCycle(1)
	vic.borders.BeginColumn(vic.currPhi1.cycleBorder)
	vic.drawColumnBackground()
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite1) != 0 {
		vic.sprites.ActivateSprite(1)
		vic.sprites.ReadPtr(vic.memory.GetMatrixBase())
	} else {
		vic.memory.AccessIdle()
	}
	vic.sprites.Phase2AccessStart(1, 0, vic.aecLow)
	if vic.sprites.GetDMAFlag(bitSprite1|bitSprite2) == 0 {
		vic.ClearBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite1DMAPhase2: Cycle 61 φ1 (63 NTSC) — Sprite 1 byte 1 fetch (φ1) and scheduling of byte 2 (φ2),
// HBLANK offscreen step, BA for Sprite 3.
//
//go:nosplit
func (vic *VIC) phi1Sprite1DMAPhase2() {
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite1) != 0 {
		vic.sprites.ActivateSprite(1)
		vic.sprites.ReadData(1)
	} else {
		vic.sprites.IdleData(1, vic.memory.ReadIdle())
	}
	vic.sprites.Phase2AccessStart(1, 2, vic.aecLow)
	vic.sprites.DMADataCycle(1)
	vic.sprites.StepOffscreen(0)
	if vic.sprites.GetDMAFlag(bitSprite3) != 0 {
		vic.SetBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite2DMAPhase1: Cycle 62 φ1 (64 NTSC) — Sprite 2 pointer fetch (φ1) and scheduling of byte 0 (φ2),
// HBLANK offscreen step.
//
//go:nosplit
func (vic *VIC) phi1Sprite2DMAPhase1() {
	vic.sprites.DMAPointerCycle(2)
	vic.graphics.AcquireDisplayAccessIfBadLine()
	if vic.sprites.GetDMAFlag(bitSprite2) != 0 {
		vic.sprites.ActivateSprite(2)
		vic.sprites.ReadPtr(vic.memory.GetMatrixBase())
	}
	vic.sprites.Phase2AccessStart(2, 0, vic.aecLow)
	vic.sprites.StepOffscreen(8)
	if vic.sprites.GetDMAFlag(bitSprite2|bitSprite3) == 0 {
		vic.ClearBALow()
	}
	vic.rasterX += 8
}

// phi1Sprite2DMAPhase2AndTeardownFinal: Cycle 63 φ1 (65 NTSC) — vertical flip-flop check, Sprite 2 byte 1 fetch (φ1)
// and scheduling of byte 2 (φ2), HBLANK offscreen step, scanline commit, BA for Sprite 4.
//
//go:nosplit
func (vic *VIC) phi1Sprite2DMAPhase2AndTeardownFinal() {
	vic.graphics.AcquireDisplayAccessIfBadLine()
	vic.borders.UpdateVerticalFlipFlop(vic.rasterY)
	if vic.sprites.GetDMAFlag(bitSprite2) != 0 {
		vic.sprites.ActivateSprite(2)
		vic.sprites.ReadData(1)
	} else {
		vic.sprites.IdleData(2, vic.memory.ReadIdle())
	}
	vic.sprites.Phase2AccessStart(2, 2, vic.aecLow)
	vic.sprites.DMADataCycle(2)
	if vic.sprites.GetDMAFlag(bitSprite4) != 0 {
		vic.SetBALow()
	}
	vic.sprites.StepOffscreen(16)
	vic.beam.EndLine(vic.drawLine)
	vic.lightPenTick()
	vic.socketLastCycle()
	vic.rasterX += 8
}
