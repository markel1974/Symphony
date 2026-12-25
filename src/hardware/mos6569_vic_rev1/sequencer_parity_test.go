package mos6569

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"testing"
)

type ntscTestSocket struct {
	testSocket
}

func (s *ntscTestSocket) ScreenFreq() int  { return 60 }
func (s *ntscTestSocket) TotalRaster() int { return 263 }

// cycleStateDigest runs a scene for 2 frames while hashing the internal
// observable state of the VIC-II after EVERY single clock cycle (TraceSnapshot,
// BA/AEC lines, border flip-flops, collision registers, and final frame pixels),
// and verifying that currPhi1 and currPhi2 advance in strict lockstep.
func cycleStateDigest(t *testing.T, setup func(h *vicHarness), perCycle func(h *vicHarness, cyc int)) (stateHash, frameHash string) {
	t.Helper()
	h := newVICHarness(t)
	h.setupScreen(7)
	setup(h)

	hasher := sha256.New()
	var buf [64]byte

	record := func(s *TraceSnapshot) {
		buf[0] = s.Phase
		binary.LittleEndian.PutUint32(buf[1:5], s.Cycle)
		binary.LittleEndian.PutUint16(buf[5:7], s.Raster)
		binary.LittleEndian.PutUint16(buf[7:9], s.RasterX)
		binary.LittleEndian.PutUint16(buf[9:11], s.Video)
		buf[11] = s.CycleBorder
		binary.LittleEndian.PutUint32(buf[12:16], uint32(int32(s.ScreenX)))
		buf[16] = s.SpriteEnable
		buf[17] = s.DmaFlags
		buf[18] = s.SpriteMmode
		buf[19] = s.SpriteExpc
		buf[20] = s.Pin
		buf[21] = s.LpState
		binary.LittleEndian.PutUint16(buf[22:24], s.LpX)
		binary.LittleEndian.PutUint16(buf[24:26], s.LpY)
		var flags uint8
		if s.LpTriggered {
			flags |= 1
		}
		if h.vic.baLow {
			flags |= 2
		}
		if h.vic.aecLow {
			flags |= 4
		}
		if h.vic.borders.VerticalFlipFlop() {
			flags |= 8
		}
		flags |= (h.vic.borders.horizontalFlipFlop & 1) << 4
		buf[26] = flags
		buf[27] = h.vic.collisions.spr2SprClx
		buf[28] = h.vic.collisions.spr2BgrClx
		binary.LittleEndian.PutUint64(buf[29:37], s.LpCycle)
		hasher.Write(buf[:37])

		for i := 0; i < 8; i++ {
			sp := &s.Sprites[i]
			var sf uint8
			if sp.Started {
				sf |= 1
			}
			if sp.Exhausted {
				sf |= 2
			}
			if sp.ReloadingInCycle {
				sf |= 4
			}
			buf[0] = sf
			binary.LittleEndian.PutUint16(buf[1:3], sp.DataCounter)
			buf[3] = uint8(sp.Data0)
			buf[4] = uint8(sp.Data1)
			buf[5] = uint8(sp.Data2)
			hasher.Write(buf[:6])
		}
	}

	totalCycles := 2 * 63 * palTotalRasterLines
	for c := 0; c < totalCycles; c++ {
		wantCycle := uint8(c%63) + 1
		h.vic.Emulate()
		s := h.vic.snapshot()
		s.Phase = h.vic.currPhi2.cycle
		s.CycleBorder = h.vic.currPhi2.cycleBorder
		record(s)
		// After cycle `wantCycle`'s φ1 ran, currPhi2 must point to `wantCycle`'s φ2
		// and currPhi1 must point to the next cycle's φ1.
		if h.vic.currPhi2.cycle != wantCycle {
			t.Fatalf("cycle %d: currPhi2.cycle = %d, want %d", c, h.vic.currPhi2.cycle, wantCycle)
		}
		wantNextPhi1 := (wantCycle % 63) + 1
		if h.vic.currPhi1.cycle != wantNextPhi1 {
			t.Fatalf("cycle %d: currPhi1.cycle = %d, want %d", c, h.vic.currPhi1.cycle, wantNextPhi1)
		}
		if perCycle != nil {
			perCycle(h, c)
		}
		h.socket.cycle++
	}
	return hex.EncodeToString(hasher.Sum(nil)[:8]), h.frameHash()
}

func ntscCycleStateDigest(t *testing.T) (stateHash, frameHash string) {
	t.Helper()
	frame := &testFrame{}
	base := newVICHarness(t)
	factory := &testFactory{frame: frame, cfg: base.vic.cfg}
	socket := &ntscTestSocket{}
	vic := NewVIC(nil, factory, "TEST_NTSC", 0)
	if err := vic.Setup(); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if err := vic.Bind(socket); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	h := &vicHarness{t: t, vic: vic, socket: &socket.testSocket, frame: frame}
	h.setupScreen(11)
	allSprites(h)
	h.w(0x1d, 0x3c)
	h.w(0x1c, 0x5a)

	hasher := sha256.New()
	var buf [16]byte
	for c := 0; c < 2*65*263; c++ {
		wantCycle := uint8(c%65) + 1
		vic.Emulate()
		s := vic.snapshot()
		buf[0] = vic.currPhi2.cycle
		binary.LittleEndian.PutUint16(buf[1:3], s.Raster)
		binary.LittleEndian.PutUint16(buf[3:5], s.RasterX)
		binary.LittleEndian.PutUint16(buf[5:7], s.Video)
		buf[7] = vic.currPhi2.cycleBorder
		buf[8] = h.vic.collisions.spr2SprClx
		buf[9] = h.vic.collisions.spr2BgrClx
		hasher.Write(buf[:10])
		if vic.currPhi2.cycle != wantCycle {
			t.Fatalf("ntsc cycle %d: currPhi2.cycle = %d, want %d", c, vic.currPhi2.cycle, wantCycle)
		}
		if vic.currPhi1.cycle != (wantCycle%65)+1 {
			t.Fatalf("ntsc cycle %d: currPhi1.cycle = %d, want %d", c, vic.currPhi1.cycle, (wantCycle%65)+1)
		}
		socket.cycle++
	}
	return hex.EncodeToString(hasher.Sum(nil)[:8]), h.frameHash()
}

// Baseline per-cycle internal state digests recorded prior to splitting
// Sequencer into SequencerPhi1 and SequencerPhi2.
var baselineCycleDigests = map[string][2]string{
	"text-standard":              {"ed5807eaacdceacf", "eb7cbf58215cffb8"},
	"text-standard-expanded":     {"2e4fc889ecd81d1d", "429cf92f66d781d9"},
	"text-multicolor-sprites-mc": {"6563d41731a5ade1", "5b347d86a8c45cca"},
	"mc-expanded-priority":       {"42fd683404b15cb8", "dd768f20e490cb97"},
	"bitmap-standard-priority":   {"ec030b551932b424", "3e94abe0c630f7ed"},
	"bitmap-multicolor-scroll":   {"ea50817222d84d4d", "ce0241a179e53ffc"},
	"ecm-38col-yscroll":          {"3894b3e214c8e8a3", "89359bde3f12bd9f"},
	"xscroll-7-all-expanded":     {"5ffedc78bc1cd7c3", "b669998ea0ae8a18"},
	"dynamic-stress":             {"588620d4303e6c46", "2615960bb2027d99"},
	"ntsc-65cycle":               {"83e985ed4bff0a7e", "038156e02251efd2"},
}

func TestDoubleSequencerCycleParity(t *testing.T) {
	for _, sc := range goldenScenes {
		t.Run(sc.name, func(t *testing.T) {
			sh, fh := cycleStateDigest(t, sc.setup, nil)
			want := baselineCycleDigests[sc.name]
			if sh != want[0] || fh != want[1] {
				t.Errorf("state=%s frame=%s, want state=%s frame=%s", sh, fh, want[0], want[1])
			}
		})
	}

	t.Run("dynamic-stress", func(t *testing.T) {
		sh, fh := cycleStateDigest(t, func(h *vicHarness) {
			allSprites(h)
			h.w(0x1d, 0x55)
			h.w(0x1c, 0xaa)
			h.w(0x17, 0x33)
		}, func(h *vicHarness, cyc int) {
			switch cyc % 97 {
			case 11:
				h.w(0x20, uint8(cyc))
				h.w(0x21, uint8(cyc>>2))
			case 23:
				h.w(0x16, uint8(cyc)&0x1f)
			case 37:
				h.w(0x11, 0x18|uint8(cyc&7))
			case 53:
				h.w(0x1b, uint8(cyc))
				h.w(0x1c, uint8(cyc>>1))
				h.w(0x1d, uint8(cyc>>2))
			case 71:
				_ = h.r(0x1e)
				_ = h.r(0x1f)
			case 89:
				h.vic.SetLightPen(uint8((cyc >> 7) & 1))
			}
		})
		want := baselineCycleDigests["dynamic-stress"]
		if sh != want[0] || fh != want[1] {
			t.Errorf("state=%s frame=%s, want state=%s frame=%s", sh, fh, want[0], want[1])
		}
	})

	t.Run("ntsc-65cycle", func(t *testing.T) {
		sh, fh := ntscCycleStateDigest(t)
		want := baselineCycleDigests["ntsc-65cycle"]
		if sh != want[0] || fh != want[1] {
			t.Errorf("state=%s frame=%s, want state=%s frame=%s", sh, fh, want[0], want[1])
		}
	})
}
