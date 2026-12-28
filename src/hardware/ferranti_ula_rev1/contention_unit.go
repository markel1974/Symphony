// contention_unit.go — ULA contention engine (Fase 6).
//
// Implements the memory and I/O contention model of design.md §5.4:
//
//   - Memory contention: during the visible area (vc 0..191) the ULA steals
//     T-states from memory accesses with the classic 6,5,4,3,2,1,0,0 pattern
//     on hcT 0..127 (hcT >= 128 is never contended).
//
//   - I/O contention: even port accesses in the $4000-$7FFF range are
//     delayed by the same pattern, scaled by the port class
//     (ioMode = highContended<<1 | evenPort).
//
// The delay tables are precomputed at construction time so the hot path is a
// single table read per access — no multiplication, no per-T-state branch.

package ferranti_ula_rev1

// ContentionMode classifies an I/O access for contention purposes.
type ContentionMode uint8

const (
	ModeOddHigh  ContentionMode = 0 // ModeOddHigh: odd port in the contended region — no contention.
	ModeEvenHigh ContentionMode = 1 // ModeEvenHigh: even port in the contended region — full contention.
	ModeOddLow   ContentionMode = 2 // ModeOddLow: odd port outside the contended region — no contention.
	ModeEvenLow  ContentionMode = 3 // ModeEvenLow: even port outside the contended region — no contention.
)

// ContentionUnit owns the delay tables and the per-line row pointers.
type ContentionUnit struct {
	// memDelay[vc] gives the memory contention delay for each hcT of that
	// scanline. Rows for vc >= visibleLines are all zero.
	memDelay [vcMax][hcMax]uint8

	// ioDelay[mode] gives the I/O contention delay for each hcT of a
	// scanline in the visible area, per ContentionMode.
	ioDelay [4][hcMax]uint8

	// currMemRow points at the delay row of the current scanline.
	currMemRow *[hcMax]uint8
	// currIORow points at the I/O delay row of the current scanline for
	// each mode (the row depends only on vc, shared across modes).
	currIORow *[hcMax]uint8
}

// newContentionUnit builds the contention tables.
func newContentionUnit() *ContentionUnit {
	c := &ContentionUnit{}
	c.buildTables()
	c.updateRow(0)
	return c
}

// buildTables fills memDelay and ioDelay.
//
// Memory contention pattern (design.md §5.4): hcT 0..127 on visible lines
// uses 6,5,4,3,2,1,0,0 repeating; hcT >= 128 never contends.
func (c *ContentionUnit) buildTables() {
	// Contention pattern: 6,5,4,3,2,1,0,0 repeating every 8 T-states.
	// Use a lookup table to avoid the uint8 wraparound issue with (6 - i).
	pattern := [8]uint8{6, 5, 4, 3, 2, 1, 0, 0}

	for vc := 0; vc < vcMax; vc++ {
		if vc < visibleLines {
			for hcT := 0; hcT < hcMax; hcT++ {
				if hcT < 128 {
					c.memDelay[vc][hcT] = pattern[hcT&7]
				}
			}
		}
	}
	// I/O contention: even ports in $4000-$7FFF contend with the same
	// pattern; other modes never contend.
	for mode := 0; mode < 4; mode++ {
		if ContentionMode(mode) == ModeEvenHigh {
			for hcT := 0; hcT < hcMax; hcT++ {
				if hcT < 128 {
					c.ioDelay[mode][hcT] = pattern[hcT&7]
				}
			}
		}
	}
}

// updateRow repoints currMemRow/currIORow at the current scanline.
// Called on every vc advance (hcT wrap) and on reset.
func (c *ContentionUnit) updateRow(vc uint16) {
	c.currMemRow = &c.memDelay[vc]
	c.currIORow = &c.ioDelay[ModeEvenHigh]
}

// MemDelay returns the memory contention delay for the current scanline at
// the given hcT. Zero outside the visible area and at hcT >= 128.
func (c *ContentionUnit) MemDelay(hcT uint16) uint8 {
	return c.currMemRow[hcT]
}

// IODelay returns the I/O contention delay for the given mode and hcT on
// the current scanline. Returns 0 during vertical blank (vc >= visibleLines).
func (c *ContentionUnit) IODelay(mode ContentionMode, vc uint16, hcT uint16) uint8 {
	// No I/O contention during vertical blank
	if vc >= visibleLines {
		return 0
	}
	return c.ioDelay[mode][hcT]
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
