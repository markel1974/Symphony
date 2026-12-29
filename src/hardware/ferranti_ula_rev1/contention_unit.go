// contention_unit.go — ULA contention engine: the CPU clock gating block.
//
// Computes the stall of each CPU access and gates the CPU clock while it
// counts down (design.md §5.4/§5.5). Contention model:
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

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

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
//	ModeOddHigh : C:1, C:1, C:1, C:1
//	ModeEvenHigh: C:1, C:3
//	ModeOddLow  : N:4              — no contention
//	ModeEvenLow : N:1, C:3
var ioPatterns = [4][]ioStep{
	ModeOddHigh:  {{true, 1}, {true, 1}, {true, 1}, {true, 1}},
	ModeEvenHigh: {{true, 1}, {true, 3}},
	ModeOddLow:   {{false, 4}},
	ModeEvenLow:  {{false, 1}, {true, 3}},
}

// ContentionUnit is the CPU clock gating block of the chip: it computes the
// contention delay of each CPU access, counts the resulting stall down and
// notifies the socket on every CPU stall edge. It reads the current
// position (vc, hcT) from the timing unit: there is no cached per-line
// state that could fall out of sync with the counters.
type ContentionUnit struct {
	*component.BaseComponent
	reflect      *ContentionUnitReflect
	timing       *TimingUnit
	socket       references.IFerrantiULASocket
	memDelay     [vcMax][hcMax]uint8 // symphony:export readonly memDelay[vc][hcT] is the memory contention delay table (rows for vc >= visibleLines are all zero), built at construction.
	stallRemain  uint8               // symphony:export readonly stallRemain is the number of stall T-states remaining (use the RequestStall command).
	stallPending bool                // symphony:export readonly stallPending is set while a stall is queued (consumed by the next T-state).
	cpuStalled   bool                // symphony:export readonly cpuStalled is the last CPUStall() state (socket notified on change).
}

// NewContentionUnit builds the contention table.
func NewContentionUnit(parent references.IComponent, factory references.IComponentFactory, label string, instance int, timing *TimingUnit) *ContentionUnit {
	c := &ContentionUnit{
		BaseComponent: component.NewBaseComponent(),
		timing:        timing,
	}
	c.BaseComponent.Register(factory, parent, "contention", instance, c, references.IdInternalComponent(label, instance, "ContentionUnit"))
	c.reflect = NewContentionUnitReflect(c)
	c.buildTables()
	return c
}

// Setup completes the unit configuration (the table is built at
// construction).
func (c *ContentionUnit) Setup() error {
	return nil
}

// Connect establishes runtime connections (none: the ULA wires the unit).
func (c *ContentionUnit) Connect() error {
	return nil
}

// Internal reports that the unit is an internal block of the ULA.
func (c *ContentionUnit) Internal() bool {
	return true
}

// EmulationRequired returns false: the ULA drives the unit every T-state.
func (c *ContentionUnit) EmulationRequired() bool {
	return false
}

// Emulate does nothing (see EmulationRequired).
func (c *ContentionUnit) Emulate() {
}

// Bind attaches the socket that receives the CPU stall edges.
func (c *ContentionUnit) Bind(socket references.IFerrantiULASocket) {
	c.socket = socket
}

// Reset releases a stalled CPU and clears the stall state (power-on reset).
func (c *ContentionUnit) Reset() {
	c.WarmReset()
}

// WarmReset releases a stalled CPU and clears the stall state
// (design.md §4.4: the only state a warm reset touches).
func (c *ContentionUnit) WarmReset() {
	if c.cpuStalled {
		c.socket.CPUStall(false)
	}
	c.stallRemain = 0
	c.stallPending = false
	c.cpuStalled = false
}

// ---------------------------------------------------------------------------
// CPU access requests (called by the ULA bus paths)
// ---------------------------------------------------------------------------

// RequestMem queues the memory contention stall of a CPU access to addr.
// Only $4000-$7FFF is contended: the ULA steals T-states while it fetches
// video from the RAM mapped there.
func (c *ContentionUnit) RequestMem(addr uint16) {
	if (addr & 0xC000) != 0x4000 {
		return // ROM, $8000+ : never contended
	}
	c.RequestStall(c.MemDelay())
}

// RequestIO queues the I/O contention stall of a CPU IN/OUT on port.
func (c *ContentionUnit) RequestIO(port uint16) {
	c.RequestStall(c.IODelay(PortMode(port)))
}

// ---------------------------------------------------------------------------
// CPU clock gating (design.md §5.4/§5.5)
// ---------------------------------------------------------------------------

// RequestStall queues a stall of n T-states. n==0 is a no-op. The stall is
// consumed starting from the next T-state, so the CPU clock freezes for
// exactly n T-states while the rest of the ULA keeps running.
func (c *ContentionUnit) RequestStall(n uint8) {
	if n == 0 {
		return
	}
	c.stallRemain += n
	c.stallPending = true
}

// BeginTState runs the stall countdown at the start of a T-state
// (design.md §5.5 step 1) and notifies the socket on a CPU stall edge.
func (c *ContentionUnit) BeginTState() {
	stalled := c.stallStep()
	if stalled != c.cpuStalled {
		c.cpuStalled = stalled
		c.socket.CPUStall(stalled)
	}
}

// IsCPUClockStopped reports whether the CPU clock is gated by a stall.
func (c *ContentionUnit) IsCPUClockStopped() bool {
	return c.stallPending || c.stallRemain > 0 || c.cpuStalled
}

// stallStep consumes one T-state of the pending stall and reports whether
// the CPU clock must remain stopped this T-state. The T-state where
// stallRemain transitions from 1 to 0 is still a stall T-state.
func (c *ContentionUnit) stallStep() bool {
	c.stallPending = false
	if c.stallRemain == 0 {
		return false
	}
	c.stallRemain--
	return true
}

// ---------------------------------------------------------------------------
// Delay tables
// ---------------------------------------------------------------------------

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

// PortMode classifies a port address for I/O contention: high = port in
// $4000-$7FFF (contended address on the bus), even = A0 low (ULA port).
func PortMode(port uint16) ContentionMode {
	even := (port & 1) == 0
	if (port & 0xC000) == 0x4000 {
		if even {
			return ModeEvenHigh
		}
		return ModeOddHigh
	}
	if even {
		return ModeEvenLow
	}
	return ModeOddLow
}
