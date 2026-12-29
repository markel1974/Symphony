// contention_unit.go — ULA contention engine.
//
// Implements the memory and I/O contention model of design.md §5.4:
//
//   - Memory contention: during the visible area (vc 0..191) the ULA steals
//     T-states from memory accesses with the classic 6,5,4,3,2,1,0,0 pattern
//     on hcT 0..127 (hcT >= 128 is never contended).
//
//   - I/O contention: the 4-T-state I/O cycle follows one of four patterns
//     selected by (highContended, evenPort): N:4, N:1 C:3, C:1×4, C:1 C:3.
//     Each contended step waits the memory delay of the T-state it lands
//     on (see IODelay).
//
// The memory delay table is precomputed at construction time so the memory
// hot path is a single table read per access, indexed by the current
// (vc, hcT) of the timing unit.

package ferranti_ula_rev1

// ContentionMode classifies an I/O access for contention purposes.
type ContentionMode uint8

// The four I/O classes of design.md §5.4 (patterns in ioPatterns):
const (
	ModeOddHigh  ContentionMode = 0 // odd port in $4000-$7FFF: C:1, C:1, C:1, C:1 (contended on every T-state)
	ModeEvenHigh ContentionMode = 1 // even (ULA) port in $4000-$7FFF: C:1, C:3
	ModeOddLow   ContentionMode = 2 // odd port outside $4000-$7FFF: N:4 (never contended)
	ModeEvenLow  ContentionMode = 3 // even (ULA) port outside $4000-$7FFF, e.g. $FE: N:1, C:3
)

// ioStep is one segment of the 4-T-state Z80 I/O cycle (design.md §5.4):
// contended steps first wait delay(t), then advance length T-states.
type ioStep struct {
	contended bool
	length    uint16
}

// ioPatterns[mode] is the hardware pattern of the §5.4 table:
//
//	ModeOddLow   (00b): N:4              — no contention
//	ModeEvenLow  (01b): N:1, C:3
//	ModeOddHigh  (10b): C:1, C:1, C:1, C:1
//	ModeEvenHigh (11b): C:1, C:3
var ioPatterns = [4][]ioStep{
	ModeOddHigh:  {{true, 1}, {true, 1}, {true, 1}, {true, 1}},
	ModeEvenHigh: {{true, 1}, {true, 3}},
	ModeOddLow:   {{false, 4}},
	ModeEvenLow:  {{false, 1}, {true, 3}},
}

// ContentionUnit owns the delay table and reads the current position
// (vc, hcT) from the timing unit: there is no cached per-line state that
// could fall out of sync with the counters.
type ContentionUnit struct {
	timing   *TimingUnit
	memDelay [vcMax][hcMax]uint8 // memDelay[vc][hcT]: memory contention delay. Rows for vc >= visibleLines are all zero.
}

// NewContentionUnit builds the contention table.
func NewContentionUnit(timing *TimingUnit) *ContentionUnit {
	c := &ContentionUnit{
		timing: timing,
	}
	c.buildTables()
	return c
}

func (c *ContentionUnit) Setup() error {
	return nil
}

// buildTables fills memDelay.
//
// Memory contention pattern (design.md §5.4): hcT 0..127 on visible lines
// uses 6,5,4,3,2,1,0,0 repeating; hcT >= 128 never contends.
func (c *ContentionUnit) buildTables() {
	// Contention pattern: 6,5,4,3,2,1,0,0 repeating every 8 T-states.
	// Use a lookup table to avoid the uint8 wraparound issue with (6 - i).
	pattern := [8]uint8{6, 5, 4, 3, 2, 1, 0, 0}

	for vc := 0; vc < visibleLines; vc++ {
		for hcT := 0; hcT < 128; hcT++ {
			c.memDelay[vc][hcT] = pattern[hcT&7]
		}
	}
}

// MemDelay returns the memory contention delay at the current T-state
// (vc, hcT). Zero outside the visible area and at hcT >= 128.
func (c *ContentionUnit) MemDelay() uint8 {
	return c.memDelay[c.timing.GetVC()][c.timing.GetHCT()]
}

// IODelay returns the total extra T-states (CPU stall) of a Z80 I/O cycle
// starting at (vc, hcT), per the §5.4 pattern of the given mode. Each
// contended step waits the memory delay of the T-state it lands on, so a
// stall pushes the following steps forward (C:1, C:3 is not a single
// lookup). The walk wraps across lines and frames.
//
// In/Out are not on the per-T-state path: the walk (at most 4 steps) is
// cheaper than a 4×312×224 precomputed table.
func (c *ContentionUnit) IODelay(mode ContentionMode) uint8 {
	vc := c.timing.GetVC()
	hcT := c.timing.GetHCT()
	t := uint32(vc)*hcMax + uint32(hcT)
	var extra uint8
	for _, s := range ioPatterns[mode] {
		if s.contended {
			d := c.memDelay[(t/hcMax)%vcMax][t%hcMax]
			extra += d
			t += uint32(d)
		}
		t += uint32(s.length)
	}
	return extra
}

// PortMode classifies a port address for I/O contention.
// highContended = port in $4000-$7FFF; evenPort = (port & 1) == 0.
func PortMode(port uint16) ContentionMode {
	high := (port & 0xC000) == 0x4000
	even := (port & 1) == 0
	switch {
	case high && !even:
		return ModeOddHigh
	case high && even:
		return ModeEvenHigh
	case !high && even:
		return ModeEvenLow
	default:
		return ModeOddLow
	}
}
