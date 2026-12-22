package ttl74ls193_rev1

import "testing"

// recSocket records output changes; optionally wires T̅C̅U back to P̅L̅.
type recSocket struct {
	chip       *TTL74LS193
	tcuToPL    bool
	tcuLows    int
	tcuChanges int
	tcdLows    int
	qChanges   []uint8
}

func (s *recSocket) SignalQ(q uint8) {
	s.qChanges = append(s.qChanges, q)
}

func (s *recSocket) SignalTCU(level bool) {
	s.tcuChanges++
	if !level {
		s.tcuLows++
	}
	if s.tcuToPL {
		s.chip.SetPL(level)
	}
}

func (s *recSocket) SignalTCD(level bool) {
	if !level {
		s.tcdLows++
	}
}

func newChip(tcuToPL bool) (*TTL74LS193, *recSocket) {
	c := NewTTL74LS193(nil, nil, "TEST", 0)
	s := &recSocket{chip: c, tcuToPL: tcuToPL}
	_ = c.Bind(s)
	return c, s
}

func pulseUp(c *TTL74LS193) {
	c.SetCPU(true)
	c.SetCPU(false)
}

func pulseDown(c *TTL74LS193) {
	c.SetCPD(false)
	c.SetCPD(true)
}

func TestCountUpOnRisingEdgeAndWrap(t *testing.T) {
	c, _ := newChip(false)
	c.SetCPU(true) // rising edge
	if c.Q() != 1 {
		t.Fatalf("Q after rising edge = %d, want 1", c.Q())
	}
	c.SetCPU(false) // falling edge: no count
	if c.Q() != 1 {
		t.Fatalf("Q after falling edge = %d, want 1", c.Q())
	}
	for i := 0; i < 15; i++ {
		pulseUp(c)
	}
	if c.Q() != 0 {
		t.Fatalf("Q after 16 pulses = %d, want 0 (wrap)", c.Q())
	}
}

func TestTCUOnlyAtFifteenWithClockLow(t *testing.T) {
	c, s := newChip(false)
	for i := 0; i < 14; i++ {
		pulseUp(c)
	}
	if !c.TCU() || s.tcuLows != 0 {
		t.Fatal("TCU must stay high below 15")
	}
	c.SetCPU(true) // Q = 15, CPU high: TCU still high
	if c.Q() != 15 || !c.TCU() {
		t.Fatalf("Q=%d TCU=%v, want 15/high while CPU high", c.Q(), c.TCU())
	}
	c.SetCPU(false) // Q = 15, CPU low: TCU low
	if c.TCU() || s.tcuLows != 1 {
		t.Fatal("TCU must go low at Q=15 with CPU low")
	}
	c.SetCPU(true) // Q wraps to 0: TCU high
	if c.Q() != 0 || !c.TCU() {
		t.Fatalf("Q=%d TCU=%v, want 0/high after wrap", c.Q(), c.TCU())
	}
}

func TestCountDownAndTCD(t *testing.T) {
	c, s := newChip(false)
	pulseUp(c) // Q = 1, CPU low
	pulseDown(c)
	if c.Q() != 0 {
		t.Fatalf("Q = %d, want 0", c.Q())
	}
	c.SetCPD(false) // Q = 0 and CPD low: TCD low
	if c.TCD() || s.tcdLows != 1 {
		t.Fatal("TCD must go low at Q=0 with CPD low")
	}
	c.SetCPD(true) // rising edge: 0 -> 15
	if c.Q() != 15 || !c.TCD() {
		t.Fatalf("Q=%d TCD=%v, want 15/high", c.Q(), c.TCD())
	}
}

func TestAsyncParallelLoadAndMasterReset(t *testing.T) {
	c, _ := newChip(false)
	c.SetD(0x0a)
	if c.Q() != 0 {
		t.Fatal("D must not affect Q while PL is high")
	}
	c.SetPL(false)
	if c.Q() != 0x0a {
		t.Fatalf("Q = %#x, want 0xa (asynchronous load)", c.Q())
	}
	c.SetD(0x05) // PL still low: Q follows D
	if c.Q() != 0x05 {
		t.Fatalf("Q = %#x, want 0x5 (follows D while PL low)", c.Q())
	}
	c.SetCPU(true) // no count while loading
	if c.Q() != 0x05 {
		t.Fatalf("Q = %#x, counted while PL low", c.Q())
	}
	c.SetCPU(false)
	c.SetPL(true)
	c.SetMR(true) // MR overrides everything
	if c.Q() != 0 {
		t.Fatalf("Q = %#x, want 0 with MR high", c.Q())
	}
	c.SetPL(false)
	if c.Q() != 0 {
		t.Fatal("MR must override PL")
	}
	c.SetPL(true)
	c.SetMR(false)
	pulseUp(c)
	if c.Q() != 1 {
		t.Fatalf("Q = %d, want 1 after reset released", c.Q())
	}
}

// TestDividerTCUtoPLZeroDelay verifies the datasheet behavior of T̅C̅U wired
// DIRECTLY (zero delay) to P̅L̅: the asynchronous load happens during the low
// half of the clock in which Q reaches 15, so state 15 lasts only half a clock
// and the chip divides by 15-d. (On the 1541 the load path goes through two NOR
// gates whose propagation delay overlaps the next rising edge, giving 16-d:
// that delay belongs to the board wiring, see board/ue7_socket.go.)
func TestDividerTCUtoPLZeroDelay(t *testing.T) {
	for _, d := range []uint8{0, 1, 2, 3, 14} {
		c, s := newChip(true)
		c.SetD(d)
		const periods = 50
		div := 15 - int(d)
		// Align on the first terminal count.
		for s.tcuLows == 0 {
			pulseUp(c)
		}
		s.tcuLows = 0
		for i := 0; i < periods*div; i++ {
			pulseUp(c)
		}
		if s.tcuLows != periods {
			t.Errorf("d=%d: %d TCU pulses in %d clocks, want %d (divide by %d)", d, s.tcuLows, periods*div, periods, div)
		}
	}
}

func TestResetNotifiesAndClears(t *testing.T) {
	c, _ := newChip(false)
	for i := 0; i < 15; i++ {
		pulseUp(c)
	}
	c.Reset()
	if c.Q() != 0 || !c.TCU() {
		t.Fatalf("after Reset Q=%d TCU=%v, want 0/high", c.Q(), c.TCU())
	}
}

func TestSignalQOnEveryOutputChange(t *testing.T) {
	c, s := newChip(false)
	pulseUp(c)
	pulseUp(c)
	c.SetCPU(false) // no edge, no change
	c.SetD(9)
	c.SetPL(false) // async load -> 9
	c.SetPL(true)
	c.SetMR(true) // -> 0
	want := []uint8{1, 2, 9, 0}
	if len(s.qChanges) != len(want) {
		t.Fatalf("Q notifications %v, want %v", s.qChanges, want)
	}
	for i := range want {
		if s.qChanges[i] != want[i] {
			t.Fatalf("Q notifications %v, want %v", s.qChanges, want)
		}
	}
}

// TestClockCPUEquivalentToSingleEdges: batched pulses give the same Q and the
// same T̅C̅U transitions as edge-by-edge clocking, in the divider configuration.
func TestClockCPUEquivalentToSingleEdges(t *testing.T) {
	for _, d := range []uint8{0, 3, 7} {
		a, sa := newChip(false)
		b, sb := newChip(false)
		a.SetD(d)
		b.SetD(d)
		for step := 0; step < 500; step++ {
			n := 1 + step%17
			// reference: single edges, reload on carry before the next edge
			for i := 0; i < n; i++ {
				if !a.TCU() {
					a.SetPL(false)
					a.SetPL(true)
				}
				pulseUp(a)
			}
			for rem := n; rem > 0; {
				if !b.TCU() {
					b.SetPL(false)
					b.SetPL(true)
				}
				rem = b.ClockCPU(rem)
				if !b.TCU() && rem > 0 {
					continue
				}
			}
			if a.Q() != b.Q() || a.TCU() != b.TCU() {
				t.Fatalf("d=%d step %d: single Q=%d TCU=%v, batch Q=%d TCU=%v", d, step, a.Q(), a.TCU(), b.Q(), b.TCU())
			}
		}
		if sa.tcuLows != sb.tcuLows {
			t.Errorf("d=%d: %d carries single, %d batch", d, sa.tcuLows, sb.tcuLows)
		}
	}
}
