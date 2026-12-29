package z80

import (
	"testing"

	"github.com/markel1974/symphony/src/references"
)

// systemBus is a real in-memory system bus: 64K RAM plus a log of the I/O
// and interrupt acknowledge cycles.
type systemBus struct {
	mem   [0x10000]uint8
	outs  []ioCycle
	ins   []uint16
	inVal uint8
	acks  int
	ackV  uint8
}

type ioCycle struct {
	port  uint16
	value uint8
}

func (b *systemBus) Read(addr uint16) uint8         { return b.mem[addr] }
func (b *systemBus) Write(addr uint16, value uint8) { b.mem[addr] = value }
func (b *systemBus) In(port uint16) uint8 {
	b.ins = append(b.ins, port)
	return b.inVal
}
func (b *systemBus) Out(port uint16, value uint8) {
	b.outs = append(b.outs, ioCycle{port, value})
}
func (b *systemBus) InterruptAcknowledge(uint16) uint8 {
	b.acks++
	return b.ackV
}

// newBoundCPU builds a CPU bound to bus through the IZ80 interface, as a
// board does.
func newBoundCPU(t *testing.T, bus *systemBus) references.IZ80 {
	t.Helper()
	cpu := NewZ80(nil, nil, "test-cpu", 0)
	if err := cpu.Setup(); err != nil {
		t.Fatal(err)
	}
	var c references.IZ80 = cpu
	if err := c.Bind(nil, nil, bus); err != nil {
		t.Fatal(err)
	}
	return c
}

func run(c references.IZ80, tStates int) {
	for i := 0; i < tStates; i++ {
		c.Emulate()
	}
}

// TestBind_IOReachesSystemBus verifies IN/OUT go to the bound bus (they
// used to be swallowed by the no-op handlers installed by Setup).
func TestBind_IOReachesSystemBus(t *testing.T) {
	bus := &systemBus{inVal: 0x1F}
	copy(bus.mem[:], []uint8{
		0x3E, 0x5A, // LD A,$5A
		0xD3, 0xFE, // OUT ($FE),A   port = A<<8 | n = $5AFE
		0xDB, 0xFE, // IN A,($FE)    port = $5AFE
		0x76, // HALT
	})
	c := newBoundCPU(t, bus)
	run(c, 100)

	if len(bus.outs) != 1 || bus.outs[0] != (ioCycle{0x5AFE, 0x5A}) {
		t.Errorf("OUT cycles: %+v, want [{$5AFE $5A}]", bus.outs)
	}
	if len(bus.ins) != 1 || bus.ins[0] != 0x5AFE {
		t.Errorf("IN cycles: %X, want [$5AFE]", bus.ins)
	}
	if c.GetA() != 0x1F {
		t.Errorf("A after IN: $%02X, want $1F (value from the bus)", c.GetA())
	}
}

// TestBind_IM2VectorFromAcknowledge verifies an IM2 interrupt raised
// through the IZ80 interface reads its vector from InterruptAcknowledge:
// with the idle Spectrum bus ($FF) and I=$80 the handler address is read
// from $80FF.
func TestBind_IM2VectorFromAcknowledge(t *testing.T) {
	bus := &systemBus{ackV: 0xFF}
	copy(bus.mem[:], []uint8{
		0x3E, 0x80, // LD A,$80
		0xED, 0x47, // LD I,A
		0xED, 0x5E, // IM 2
		0xFB, // EI
		0x76, // HALT
	})
	bus.mem[0x80FF], bus.mem[0x8100] = 0x40, 0x00 // vector -> $0040
	copy(bus.mem[0x40:], []uint8{
		0x3E, 0x33, // LD A,$33
		0xD3, 0xFE, // OUT ($FE),A
		0x76, // HALT
	})
	c := newBoundCPU(t, bus)
	run(c, 50) // reach the HALT
	if len(bus.outs) != 0 {
		t.Fatalf("handler ran before the interrupt: %+v", bus.outs)
	}

	c.TriggerIRQ()
	run(c, 32) // /INT pulse length on the Spectrum
	c.ClearIRQ()
	run(c, 100)

	if bus.acks != 1 {
		t.Errorf("acknowledge cycles: %d, want 1", bus.acks)
	}
	if len(bus.outs) != 1 || bus.outs[0].value != 0x33 {
		t.Errorf("handler OUT: %+v, want one OUT of $33", bus.outs)
	}
}

// TestBind_IRQLostWhenReleased verifies /INT is level triggered: a request
// released while interrupts are disabled is not serviced later.
func TestBind_IRQLostWhenReleased(t *testing.T) {
	bus := &systemBus{}
	copy(bus.mem[:], []uint8{
		0xF3,       // DI
		0x00, 0x00, // NOP NOP
		0xFB,       // EI
		0x18, 0xFE, // JR $ (spin)
	})
	bus.mem[0x38] = 0xD3 // IM0/IM1 handler would OUT: must never run
	c := newBoundCPU(t, bus)
	run(c, 4) // DI executed
	c.TriggerIRQ()
	run(c, 4)
	c.ClearIRQ()
	run(c, 200)
	if bus.acks != 0 || len(bus.outs) != 0 {
		t.Errorf("released request serviced: acks=%d outs=%+v", bus.acks, bus.outs)
	}
}
