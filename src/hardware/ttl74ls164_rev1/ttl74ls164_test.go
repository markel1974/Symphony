package ttl74ls164_rev1

import "testing"

type recSocket struct{ q []uint8 }

func (s *recSocket) SignalQ(q uint8) { s.q = append(s.q, q) }

func newChip() (*TTL74LS164, *recSocket) {
	c := NewTTL74LS164(nil, nil, "TEST", 0)
	s := &recSocket{}
	_ = c.Bind(s)
	return c, s
}

func shift(c *TTL74LS164, bit bool) {
	c.SetB(bit)
	c.SetCP(true)
	c.SetCP(false)
}

func TestShiftInMSBFirst(t *testing.T) {
	c, _ := newChip()
	for i := 7; i >= 0; i-- {
		shift(c, (0x52>>i)&1 == 1)
	}
	if c.Q() != 0x52 {
		t.Fatalf("Q = %#x, want 0x52", c.Q())
	}
	shift(c, true) // oldest bit falls off Q7
	if c.Q() != 0xa5 {
		t.Fatalf("Q = %#x, want 0xa5", c.Q())
	}
}

func TestSerialInputsAreANDed(t *testing.T) {
	c, _ := newChip()
	c.SetA(false)
	shift(c, true)
	if c.Q() != 0 {
		t.Fatalf("Q = %#x, want 0 with A low", c.Q())
	}
	c.SetA(true)
	shift(c, true)
	if c.Q() != 1 {
		t.Fatalf("Q = %#x, want 1 with A and B high", c.Q())
	}
}

func TestShiftOnlyOnRisingEdge(t *testing.T) {
	c, _ := newChip()
	c.SetB(true)
	c.SetCP(false) // same level
	c.SetCP(true)
	c.SetCP(true) // same level
	if c.Q() != 1 {
		t.Fatalf("Q = %#x, want 1 (one edge)", c.Q())
	}
}

func TestMasterResetAsyncAndInhibits(t *testing.T) {
	c, s := newChip()
	shift(c, true)
	shift(c, true)
	c.SetMR(false)
	if c.Q() != 0 {
		t.Fatalf("Q = %#x, want 0 with MR low", c.Q())
	}
	shift(c, true)
	if c.Q() != 0 {
		t.Fatal("register must not shift with MR low")
	}
	c.SetMR(true)
	shift(c, true)
	if c.Q() != 1 {
		t.Fatalf("Q = %#x, want 1 after MR released", c.Q())
	}
	if len(s.q) != 4 { // 1, 3, 0, 1
		t.Errorf("Q notifications %v, want 4", s.q)
	}
}
