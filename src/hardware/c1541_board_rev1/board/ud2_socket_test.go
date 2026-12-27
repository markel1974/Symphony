package board

import (
	"testing"

	"github.com/markel1974/symphony/src/hardware/ttl74ls164_rev1"
	"github.com/markel1974/symphony/src/hardware/ttl74ls191_rev1"
	"github.com/markel1974/symphony/src/hardware/ttl74ls193_rev1"
)

// streamHead plays a byte stream, MSB first, one bit per bit cell, like the
// mechanic's read data line (DataBit) advanced by BitCellClock.
type streamHead struct {
	data []byte
	bit  int // absolute bit position
}

func (h *streamHead) DataBit() bool {
	b := h.data[(h.bit/8)%len(h.data)]
	return (b>>(7-uint(h.bit%8)))&1 == 1
}
func (h *streamHead) BitCellClock() { h.bit++ }

type syncRecorder struct{ levels []bool }

func (r *syncRecorder) SetBlockSync(s bool) { r.levels = append(r.levels, s) }

func newUD2(t *testing.T, data IReadDataLine, out IBlockSyncInput) *UD2Socket {
	t.Helper()
	s := NewUD2Socket(nil, "TEST", data, out)
	if err := s.insert(ttl74ls164_rev1.NewTTL74LS164(nil, nil, "TEST", ud2Instance)); err != nil {
		t.Fatal(err)
	}
	return s
}

func clockUD2(s *UD2Socket, h *streamHead) {
	s.SetSerialClock(true)
	h.BitCellClock()
	s.SetSerialClock(false)
}

// TestUD2ShiftsBitsMSBFirst: after 8 cells UD2 holds the byte under the head.
func TestUD2ShiftsBitsMSBFirst(t *testing.T) {
	h := &streamHead{data: []byte{0x52}}
	s := newUD2(t, h, nil)
	for i := 0; i < 8; i++ {
		clockUD2(s, h)
	}
	if s.ReadByte() != 0x52 {
		t.Fatalf("UD2 = %#x, want 0x52", s.ReadByte())
	}
}

// TestUC2SyncAtTenOnes: SYNC is asserted exactly at the 10th consecutive 1 bit,
// released at the first 0, and never in write mode.
func TestUC2SyncAtTenOnes(t *testing.T) {
	h := &streamHead{data: []byte{0x00, 0x00, 0xff, 0xff, 0x55}}
	rec := &syncRecorder{}
	s := newUD2(t, h, rec)
	for i := 0; i < 16; i++ { // two 0x00 bytes
		clockUD2(s, h)
	}
	for i := 1; i <= 16; i++ { // sixteen 1 bits
		clockUD2(s, h)
		if want := i >= 10; s.BlockSync() != want {
			t.Fatalf("after %d one bits SYNC = %v, want %v", i, s.BlockSync(), want)
		}
	}
	clockUD2(s, h) // first bit of 0x55 is 0
	if s.BlockSync() {
		t.Fatal("SYNC must be released at the first 0 bit")
	}
	if len(rec.levels) != 2 || !rec.levels[0] || rec.levels[1] {
		t.Fatalf("SYNC line %v, want [true false]", rec.levels)
	}
	// Write mode: R/W̅ low disables UC2.
	h2 := &streamHead{data: []byte{0xff}}
	s2 := newUD2(t, h2, nil)
	s2.SetReadWrite(true)
	for i := 0; i < 16; i++ {
		clockUD2(s2, h2)
	}
	if s2.BlockSync() {
		t.Fatal("SYNC must not be asserted in write mode")
	}
}

// latchProbe emulates the board on !BYTE SYNC: latches UD2 as VIA2 Port A.
type latchProbe struct {
	ud2     *UD2Socket
	level   bool
	latched []uint8
}

func (p *latchProbe) SetByteSync(level bool) {
	if !level && p.level {
		p.latched = append(p.latched, p.ud2.ReadByte())
	}
	p.level = level
}
func (p *latchProbe) LoadWriteRegister() {}
func (p *latchProbe) SOEnabled() bool    { return true }

// TestReadChainLocksBytesAfterSync wires UE7 -> UF4 -> UE3/UD2 with real chips and
// reads a GCR-like stream: after the SYNC the bytes latched on BYTE SYNC are exactly
// the bytes following the SYNC, regardless of the bit phase before it.
func TestReadChainLocksBytesAfterSync(t *testing.T) {
	stream := []byte{0x55, 0x55, 0x55, 0xff, 0xff, 0xff, 0xff, 0xff, 0x52, 0x54, 0xd5, 0x29, 0x4b, 0x55, 0x55, 0x55}
	for skew := 0; skew < 8; skew++ { // start reading mid-byte
		h := &streamHead{data: stream, bit: skew}
		p := &latchProbe{level: true}
		ue3 := NewUE3Socket(nil, "TEST", p, p, p)
		if err := ue3.insert(ttl74ls191_rev1.NewTTL74LS191(nil, nil, "TEST", ue3Instance)); err != nil {
			t.Fatal(err)
		}
		ud2 := newUD2(t, h, ue3)
		p.ud2 = ud2
		uf4 := NewUF4Socket(nil, "TEST", ue3, ud2, h)
		if err := uf4.insert(ttl74ls193_rev1.NewTTL74LS193(nil, nil, "TEST", uf4Instance)); err != nil {
			t.Fatal(err)
		}
		ue7 := NewUE7Socket(nil, "TEST", uf4)
		if err := ue7.insert(ttl74ls193_rev1.NewTTL74LS193(nil, nil, "TEST", ue7Instance)); err != nil {
			t.Fatal(err)
		}
		ue7.SetDensity(3)
		for h.bit < skew+len(stream)*8 {
			ue7.OscillatorTick()
		}
		// Find the bytes latched after the SYNC (0xff bytes are not framed during SYNC).
		want := []uint8{0x52, 0x54, 0xd5, 0x29, 0x4b}
		idx := -1
		for i, v := range p.latched {
			if v == 0x52 {
				idx = i
				break
			}
		}
		if idx < 0 || idx+len(want) > len(p.latched) {
			t.Fatalf("skew %d: header not found in latched bytes %x", skew, p.latched)
		}
		for i, w := range want {
			if p.latched[idx+i] != w {
				t.Fatalf("skew %d: latched %x, want %x after SYNC", skew, p.latched[idx:], want)
			}
		}
	}
}
