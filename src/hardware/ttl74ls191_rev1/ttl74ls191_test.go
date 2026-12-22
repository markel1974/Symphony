package ttl74ls191_rev1

import "testing"

type recSocket struct {
	q       []uint8
	tcHighs int
	rcLows  int
}

func (s *recSocket) SignalQ(q uint8) { s.q = append(s.q, q) }
func (s *recSocket) SignalTC(level bool) {
	if level {
		s.tcHighs++
	}
}
func (s *recSocket) SignalRC(level bool) {
	if !level {
		s.rcLows++
	}
}

func newChip() (*TTL74LS191, *recSocket) {
	c := NewTTL74LS191(nil, nil, "TEST", 0)
	s := &recSocket{}
	_ = c.Bind(s)
	return c, s
}

func clock(c *TTL74LS191) {
	c.SetCP(true)
	c.SetCP(false)
}

func TestCountUpOnRisingEdge(t *testing.T) {
	c, s := newChip()
	c.SetCP(true)
	if c.Q() != 1 {
		t.Fatalf("Q after rising edge = %d, want 1", c.Q())
	}
	c.SetCP(false)
	c.SetCP(false) // same level: no edge
	if c.Q() != 1 {
		t.Fatalf("Q after falling edge = %d, want 1", c.Q())
	}
	for i := 0; i < 15; i++ {
		clock(c)
	}
	if c.Q() != 0 {
		t.Fatalf("Q after 16 clocks = %d, want 0 (wrap)", c.Q())
	}
	if len(s.q) != 16 {
		t.Errorf("%d Q notifications, want 16", len(s.q))
	}
}

func TestCountDownAndDirection(t *testing.T) {
	c, _ := newChip()
	c.SetDU(true) // down
	clock(c)
	if c.Q() != 15 {
		t.Fatalf("Q after down count from 0 = %d, want 15", c.Q())
	}
	c.SetDU(false)
	clock(c)
	if c.Q() != 0 {
		t.Fatalf("Q after up count from 15 = %d, want 0", c.Q())
	}
}

func TestCountEnable(t *testing.T) {
	c, _ := newChip()
	c.SetCE(true) // disabled
	clock(c)
	clock(c)
	if c.Q() != 0 {
		t.Fatalf("Q = %d with CE high, want 0", c.Q())
	}
	c.SetCE(false)
	clock(c)
	if c.Q() != 1 {
		t.Fatalf("Q = %d with CE low, want 1", c.Q())
	}
}

func TestAsyncParallelLoad(t *testing.T) {
	c, _ := newChip()
	clock(c)
	clock(c)
	c.SetD(0x0c)
	c.SetPL(false)
	if c.Q() != 0x0c {
		t.Fatalf("Q = %#x, want 0xc (asynchronous load)", c.Q())
	}
	clock(c) // no count while loading
	if c.Q() != 0x0c {
		t.Fatalf("Q = %#x, counted while PL low", c.Q())
	}
	c.SetD(0)
	if c.Q() != 0 {
		t.Fatal("Q must follow D while PL low")
	}
	c.SetPL(true)
	clock(c)
	if c.Q() != 1 {
		t.Fatalf("Q = %d after load released, want 1", c.Q())
	}
}

func TestTerminalCountAndRippleClock(t *testing.T) {
	c, s := newChip()
	for i := 0; i < 14; i++ {
		clock(c)
	}
	if c.TC() || s.tcHighs != 0 {
		t.Fatal("TC must be low below 15 counting up")
	}
	c.SetCP(true) // Q = 15, CP high: TC high, RC high
	if !c.TC() || !c.RC() {
		t.Fatalf("Q=%d TC=%v RC=%v, want TC high and RC high while CP high", c.Q(), c.TC(), c.RC())
	}
	c.SetCP(false) // CP low with TC: RC low
	if c.RC() || s.rcLows != 1 {
		t.Fatal("RC must go low with TC high, CE low and CP low")
	}
	c.SetCE(true) // disable: RC high again
	if !c.RC() {
		t.Fatal("RC must be high with CE high")
	}
	c.SetCE(false)
	c.SetDU(true) // down at 15: not terminal
	if c.TC() {
		t.Fatal("TC must be low at 15 counting down")
	}
}

func TestResetClearsAndNotifies(t *testing.T) {
	c, s := newChip()
	clock(c)
	clock(c)
	c.Reset()
	if c.Q() != 0 || s.q[len(s.q)-1] != 0 {
		t.Fatalf("after Reset Q=%d last notification %d, want 0", c.Q(), s.q[len(s.q)-1])
	}
}
