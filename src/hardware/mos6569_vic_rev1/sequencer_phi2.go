package mos6569

// SequencerPhi2 drives the complementary φ2 half of each VIC-II clock cycle.
// Because CPU.Emulate runs after VIC.Emulate on every master clock cycle,
// node k of SequencerPhi2 completes φ2 of cycle k at the start of the next
// VIC.Emulate call (immediately after cycle k's CPU φ2 window), followed by
// the cycle k -> k+1 boundary transition.
type SequencerPhi2 struct {
	boot  *SequencerData
	data  []*SequencerData
	first *SequencerData
}

// NewSequencerPhi2Pal constructs the 63-cycle PAL φ2 circular sequencer.
func NewSequencerPhi2Pal(vic *VIC, borderFirstCycle uint8) *SequencerPhi2 {
	seq := &SequencerPhi2{data: make([]*SequencerData, 0, 63)}
	// Cycles 1..10: Sprite 3..7 DMA in HBLANK.
	for i := 0; i < 10; i++ {
		seq.add(vic.phi2SpriteHBlank)
	}
	// Cycles 11..12: DRAM refresh in HBLANK.
	seq.add(vic.phi2RefreshHBlank)
	seq.add(vic.phi2RefreshHBlank)
	// Cycles 13..14: visible left border + DRAM refresh.
	seq.add(vic.phi2BorderBackground)
	seq.add(vic.phi2BorderBackground)
	// Cycles 15..16: visible left border + φ2 C-access.
	seq.add(vic.phi2CAccessBorder)
	seq.add(vic.phi2CAccessBorder)
	// Cycles 17..54 (C40, C38, 36x MainFetch): visible display window + φ2 C-access.
	seq.add(vic.phi2CAccessDisplay)
	seq.add(vic.phi2CAccessDisplay)
	for i := 0; i < drawLoopCycles; i++ {
		seq.add(vic.phi2CAccessDisplay)
	}
	// Cycles 55..57: last two visible display columns + 40th character XSCROLL drain (no C-access).
	seq.add(vic.phi2DisplayTeardown)
	seq.add(vic.phi2DisplayTeardown)
	seq.add(vic.phi2DisplayTeardown)
	// Cycles 58..60: Sprite 0..1 DMA in visible right border.
	seq.add(vic.phi2SpriteBorder)
	seq.add(vic.phi2SpriteBorder)
	seq.add(vic.phi2SpriteBorder)
	// Cycles 61..63: Sprite 1..2 DMA in HBLANK.
	seq.add(vic.phi2SpriteHBlank)
	seq.add(vic.phi2SpriteHBlank)
	seq.add(vic.phi2SpriteHBlank)

	seq.finalize(vic, borderFirstCycle)
	return seq
}

// NewSequencerPhi2Ntsc constructs the 65-cycle NTSC φ2 circular sequencer.
func NewSequencerPhi2Ntsc(vic *VIC, borderFirstCycle uint8) *SequencerPhi2 {
	seq := &SequencerPhi2{data: make([]*SequencerData, 0, 65)}
	// Cycles 1..10: Sprite 3..7 DMA in HBLANK.
	for i := 0; i < 10; i++ {
		seq.add(vic.phi2SpriteHBlank)
	}
	// Cycles 11..12: DRAM refresh in HBLANK.
	seq.add(vic.phi2RefreshHBlank)
	seq.add(vic.phi2RefreshHBlank)
	// Cycles 13..14: left border + DRAM refresh.
	seq.add(vic.phi2BorderBackground)
	seq.add(vic.phi2BorderBackground)
	// Cycles 15..16: left border + φ2 C-access.
	seq.add(vic.phi2CAccessBorder)
	seq.add(vic.phi2CAccessBorder)
	// Cycles 17..54: display window + φ2 C-access.
	seq.add(vic.phi2CAccessDisplay)
	seq.add(vic.phi2CAccessDisplay)
	for i := 0; i < drawLoopCycles; i++ {
		seq.add(vic.phi2CAccessDisplay)
	}
	// Cycle 55: last G-access display column.
	seq.add(vic.phi2DisplayTeardown)
	// Cycles 56..57: two extra NTSC refresh cycles.
	seq.add(vic.phi2RefreshHBlank)
	seq.add(vic.phi2RefreshHBlank)
	// Cycle 58: 40th display column teardown.
	seq.add(vic.phi2DisplayTeardown)
	// Cycle 59: right border commit sprite flags + 40th character XSCROLL drain.
	seq.add(vic.phi2DisplayTeardown)
	// Cycles 60..62: Sprite 0..1 DMA in visible right border.
	seq.add(vic.phi2SpriteBorder)
	seq.add(vic.phi2SpriteBorder)
	seq.add(vic.phi2SpriteBorder)
	// Cycles 63..65: Sprite 1..2 DMA in HBLANK.
	seq.add(vic.phi2SpriteHBlank)
	seq.add(vic.phi2SpriteHBlank)
	seq.add(vic.phi2SpriteHBlank)

	seq.finalize(vic, borderFirstCycle)
	return seq
}

func (seq *SequencerPhi2) add(fn func()) {
	node := NewSequencerData(fn)
	seq.data = append(seq.data, node)
	if len(seq.data) == 1 {
		seq.first = node
	}
}

func (seq *SequencerPhi2) finalize(vic *VIC, borderFirstCycle uint8) {
	finalizeSequencerRing(seq.data, seq.first, borderFirstCycle)
	seq.boot = &SequencerData{
		fn:          vic.phi2Boot,
		next:        seq.first,
		cycle:       0,
		cycleBorder: 0xff,
	}
}

// Start returns the initial entry node of the φ2 sequencer (the one-shot power-on
// node whose next pointer enters cycle 1 φ2, keeping φ2 and φ1 synchronized one
// half-cycle apart across CPU.Emulate).
func (seq *SequencerPhi2) Start() *SequencerData {
	return seq.boot
}

// Len returns the number of cycles per scanline in the φ2 ring.
func (seq *SequencerPhi2) Len() int {
	return len(seq.data)
}

// phi2CAccess performs the φ2 video-matrix and color-RAM C-access on Bad Lines
// (real read when AEC is low, or $FF + CPU φ2 data bus low nibble when AEC is high).
//
//go:nosplit
func (vic *VIC) phi2CAccess() {
	if vic.baLow {
		if vic.aecLow {
			base := vic.memory.GetMatrixBase()
			vic.graphics.FetchData(base)
			vic.graphics.FetchColor(base)
		} else {
			vic.graphics.FetchDataFake()
			vic.graphics.FetchColorFake()
		}
	}
}

// phi2CycleBoundary completes the transition from the finished φ2 phase into the
// upcoming cycle's φ1 phase: delayed AEC assertion, collision commit, per-cycle
// column/beam/border reset, and light-pen tick.
//
//go:nosplit
func (vic *VIC) phi2CycleBoundary() {
	if vic.baLow && !vic.aecLow {
		if vic.socketCycle() >= vic.aecLowNextCycle {
			vic.aecLow = true
			vic.socketAECLow(true)
		}
	}
	vic.collisions.CommitSprite()
	vic.collisions.CommitBackground()
	vic.collisions.NewColumn()
	vic.graphics.NewCycle()
	vic.beam.NewCycle()
	vic.borders.NewCycle()
	vic.lightPenTick()
}

// phi2Boot runs once on the very first VIC.Emulate call after power-on (before
// cycle 1 φ1 has executed), initializing the cycle boundary for cycle 1.
//
//go:nosplit
func (vic *VIC) phi2Boot() {
	vic.collisions.Phase2PreviousComplete(vic.busPhi2)
	vic.busPhi2 = 0xff
	vic.phi2CycleBoundary()
}

// phi2SpriteHBlank completes φ2 of an HBLANK sprite DMA cycle (cycles 1..10 and 61..63 PAL / 63..65 NTSC):
// collision clear countdown, φ2 sprite s-access (byte 0 or 2), φ2 HBLANK sprite pixels 4..7, and cycle boundary.
//
//go:nosplit
func (vic *VIC) phi2SpriteHBlank() {
	vic.collisions.Phase2PreviousComplete(vic.busPhi2)
	vic.sprites.Phase2PreviousComplete(vic.busPhi2)
	vic.busPhi2 = 0xff
	vic.sprites.Phase2()
	vic.phi2CycleBoundary()
}

// phi2SpriteBorder completes φ2 of a visible right-border sprite DMA cycle (cycles 58..60 PAL / 60..62 NTSC):
// collision clear countdown, φ2 sprite s-access, φ2 sprite & border pixels 4..7, and cycle boundary.
//
//go:nosplit
func (vic *VIC) phi2SpriteBorder() {
	vic.collisions.Phase2PreviousComplete(vic.busPhi2)
	vic.sprites.Phase2PreviousComplete(vic.busPhi2)
	vic.busPhi2 = 0xff
	vic.sprites.Phase2()
	vic.borders.Phase2()
	vic.phi2CycleBoundary()
}

// phi2RefreshHBlank completes φ2 of an HBLANK DRAM refresh cycle (cycles 11..12, plus NTSC 56..57):
// collision clear countdown, φ2 HBLANK sprite pixels 4..7, and cycle boundary.
//
//go:nosplit
func (vic *VIC) phi2RefreshHBlank() {
	vic.collisions.Phase2PreviousComplete(vic.busPhi2)
	vic.busPhi2 = 0xff
	vic.sprites.Phase2()
	vic.phi2CycleBoundary()
}

// phi2BorderBackground completes φ2 of a visible border/background cycle without C-access or foreground
// graphics (cycles 13..14 and 57 PAL / 59 NTSC): φ2 sprite & border pixels 4..7 and cycle boundary.
//
//go:nosplit
func (vic *VIC) phi2BorderBackground() {
	vic.collisions.Phase2PreviousComplete(vic.busPhi2)
	vic.busPhi2 = 0xff
	vic.sprites.Phase2()
	vic.borders.Phase2()
	vic.phi2CycleBoundary()
}

// phi2CAccessBorder completes φ2 of cycles 15..16 (visible left border with φ2 C-access):
// C-access + fake-color bus commit, φ2 sprite & border pixels 4..7, and cycle boundary.
//
//go:nosplit
func (vic *VIC) phi2CAccessBorder() {
	vic.collisions.Phase2PreviousComplete(vic.busPhi2)
	vic.busPhi2 = 0xff
	vic.phi2CAccess()
	vic.graphics.Phase2()
	vic.sprites.Phase2()
	vic.borders.Phase2()
	vic.phi2CycleBoundary()
}

// phi2CAccessDisplay completes φ2 of cycles 17..54 (main display window with φ2 C-access):
// C-access + fake-color bus commit, φ2 foreground graphics, sprite & border pixels 4..7, and cycle boundary.
//
//go:nosplit
func (vic *VIC) phi2CAccessDisplay() {
	vic.collisions.Phase2PreviousComplete(vic.busPhi2)
	vic.busPhi2 = 0xff
	vic.phi2CAccess()
	vic.graphics.Phase2()
	vic.sprites.Phase2()
	vic.borders.Phase2()
	vic.phi2CycleBoundary()
}

// phi2DisplayTeardown completes φ2 of cycles 55..56 PAL (55 and 58 NTSC):
// φ2 foreground graphics, sprite & border pixels 4..7 (no C-access), and cycle boundary.
//
//go:nosplit
func (vic *VIC) phi2DisplayTeardown() {
	vic.collisions.Phase2PreviousComplete(vic.busPhi2)
	vic.busPhi2 = 0xff
	vic.graphics.Phase2()
	vic.sprites.Phase2()
	vic.borders.Phase2()
	vic.phi2CycleBoundary()
}
