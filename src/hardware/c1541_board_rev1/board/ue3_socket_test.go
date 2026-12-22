package board

import (
	"testing"

	"github.com/markel1974/symphony/src/hardware/ttl74ls191_rev1"
	"github.com/markel1974/symphony/src/hardware/ttl74ls193_rev1"
)

// ue3Probe records the UE3 socket outputs and provides the SOE line.
type ue3Probe struct {
	soe       bool
	byteSyncs int // falling edges of !BYTE SYNC
	level     bool
	loads     int
	cellsAtBS []int
	cells     int
}

func (p *ue3Probe) SetByteSync(level bool) {
	if !level && p.level {
		p.byteSyncs++
		p.cellsAtBS = append(p.cellsAtBS, p.cells)
	}
	p.level = level
}
func (p *ue3Probe) LoadWriteRegister() { p.loads++ }
func (p *ue3Probe) SOEnabled() bool    { return p.soe }
func (p *ue3Probe) BitCellClock()      { p.cells++ }

// newChain wires UE7 -> UF4 -> UE3 with real chips, as on the board.
func newChain(t *testing.T, d uint8) (*UE7Socket, *UE3Socket, *ue3Probe) {
	t.Helper()
	p := &ue3Probe{soe: true, level: true}
	ue3 := NewUE3Socket(nil, "TEST", p, p, p)
	if err := ue3.insert(ttl74ls191_rev1.NewTTL74LS191(nil, nil, "TEST", ue3Instance)); err != nil {
		t.Fatal(err)
	}
	uf4 := NewUF4Socket(nil, "TEST", ue3, nil, p)
	if err := uf4.insert(ttl74ls193_rev1.NewTTL74LS193(nil, nil, "TEST", uf4Instance)); err != nil {
		t.Fatal(err)
	}
	ue7 := NewUE7Socket(nil, "TEST", uf4)
	if err := ue7.insert(ttl74ls193_rev1.NewTTL74LS193(nil, nil, "TEST", ue7Instance)); err != nil {
		t.Fatal(err)
	}
	ue7.SetDensity(d)
	return ue7, ue3, p
}

// TestUE3ByteSyncEveryEightCells: one BYTE READY and one UD3 load every 8 bit
// cells, i.e. every 26/28/30/32 µs for density 3/2/1/0.
func TestUE3ByteSyncEveryEightCells(t *testing.T) {
	for d, usPerByte := range map[uint8]int{3: 26, 2: 28, 1: 30, 0: 32} {
		ue7, _, p := newChain(t, d)
		const bytes = 500
		for i := 0; i < bytes*usPerByte; i++ {
			ue7.OscillatorTick()
		}
		if p.byteSyncs < bytes-1 || p.byteSyncs > bytes {
			t.Errorf("d=%d: %d BYTE SYNC in %d µs, want %d", d, p.byteSyncs, bytes*usPerByte, bytes)
		}
		if p.loads < bytes-1 || p.loads > bytes {
			t.Errorf("d=%d: %d UD3 loads, want %d", d, p.loads, bytes)
		}
		for i := 1; i < len(p.cellsAtBS); i++ {
			if gap := p.cellsAtBS[i] - p.cellsAtBS[i-1]; gap != 8 {
				t.Fatalf("d=%d: %d bit cells between BYTE SYNC, want 8", d, gap)
			}
		}
	}
}

// TestUE3SOEGatesByteSync: with SOE disabled (VIA2 CA2) no BYTE SYNC is emitted,
// but UD3 is still loaded.
func TestUE3SOEGatesByteSync(t *testing.T) {
	ue7, _, p := newChain(t, 3)
	p.soe = false
	for i := 0; i < 26*50; i++ {
		ue7.OscillatorTick()
	}
	if p.byteSyncs != 0 {
		t.Errorf("%d BYTE SYNC with SOE disabled, want 0", p.byteSyncs)
	}
	if p.loads < 49 {
		t.Errorf("%d UD3 loads with SOE disabled, want ~50", p.loads)
	}
}

// TestUE3SyncHoldsAndRelocks: while SYNC is active UE3 is held at 0 (no BYTE SYNC).
// As on the board, SYNC is released on the QB edge that shifts the first 0 bit
// into UD2: that edge is ignored by UE3 (P̅L̅ still low), so the count reaches 7
// ("byte complete") 7 edges later, i.e. after 8 data bits (byte phase lock).
func TestUE3SyncHoldsAndRelocks(t *testing.T) {
	ue7, ue3, p := newChain(t, 3)
	for i := 0; i < 26*10; i++ {
		ue7.OscillatorTick()
	}
	ue3.SetBlockSync(true)
	before := p.byteSyncs
	for i := 0; i < 26*10; i++ {
		ue7.OscillatorTick()
	}
	if p.byteSyncs != before {
		t.Fatalf("%d BYTE SYNC during SYNC, want 0", p.byteSyncs-before)
	}
	if ue3.q != 0 {
		t.Fatalf("UE3 = %d during SYNC, want 0", ue3.q)
	}
	// Release on a bit cell edge (the mechanic releases SYNC from BitCellClock).
	for c := p.cells; p.cells == c; {
		ue7.OscillatorTick()
	}
	ue3.SetBlockSync(false)
	released := p.cells
	for p.byteSyncs == before {
		ue7.OscillatorTick()
	}
	if got := p.cellsAtBS[len(p.cellsAtBS)-1] - released; got != 7 {
		t.Errorf("first BYTE SYNC %d bit cells after the releasing edge, want 7 (8 data bits)", got)
	}
}
