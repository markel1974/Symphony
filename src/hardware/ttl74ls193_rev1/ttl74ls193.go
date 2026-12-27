package ttl74ls193_rev1

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// TTL74LS193 emulates a 74LS193: synchronous 4-bit up/down binary counter with
// asynchronous parallel load (P̅L̅, active low) and master reset (MR, active high).
//
// The chip is generic: it only knows its own pins. Its role on a board is defined
// by the wiring in the board socket (e.g. on the 1541, UE7 divides the 16 MHz
// crystal by 16-d, with d = density selected by the ROM through VIA2 PB5-PB6).
//
// Pin levels are electrical: true = high, false = low.
type TTL74LS193 struct {
	*component.BaseComponent
	socket references.I74LS193Socket
	q      uint8 // symphony:export q holds the counter outputs Q0-Q3.
	d      uint8 // symphony:export d holds the parallel data inputs D0-D3.
	cpu    bool  // symphony:export cpu is the level of the count-up clock input CPU.
	cpd    bool  // symphony:export cpd is the level of the count-down clock input CPD.
	pl     bool  // symphony:export pl is the level of the parallel load input P̅L̅ (active low).
	mr     bool  // symphony:export mr is the level of the master reset input MR (active high).
	tcu    bool  // symphony:export tcu is the level of the terminal count up output T̅C̅U (active low).
	tcd    bool  // symphony:export tcd is the level of the terminal count down output T̅C̅D (active low).
	qOut   uint8 // last Q value notified to the socket
}

// NewTTL74LS193 creates a 74LS193 and registers it in the component hierarchy.
func NewTTL74LS193(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *TTL74LS193 {
	c := &TTL74LS193{
		BaseComponent: component.NewBaseComponent(),
	}
	c.BaseComponent.Register(factory, parent, Identifier(), instance, c, references.IdI74LS193(c, label, instance))
	NewTTL74LS193Reflect(c)
	c.powerOn()
	return c
}

// powerOn sets the idle input levels (CPU low, CPD high, P̅L̅ high, MR low) and a
// cleared counter, without notifying the socket (not bound yet).
func (c *TTL74LS193) powerOn() {
	c.q = 0
	c.d = 0
	c.cpu = false
	c.cpd = true
	c.pl = true
	c.mr = false
	c.qOut = c.q
	c.tcu = c.calcTCU()
	c.tcd = c.calcTCD()
}

// Setup prepares the component for operation.
func (c *TTL74LS193) Setup() error {
	return nil
}

// Bind connects the chip output pins to the board socket.
func (c *TTL74LS193) Bind(socket references.I74LS193Socket) error {
	c.socket = socket
	return nil
}

// Connect establishes runtime connections (none required).
func (c *TTL74LS193) Connect() error {
	return nil
}

// Internal reports that the chip is a board component, not an internal helper.
func (c *TTL74LS193) Internal() bool {
	return false
}

// EmulationRequired returns false: the chip has no clock of its own, it is
// driven through its input pins by the board.
func (c *TTL74LS193) EmulationRequired() bool {
	return false
}

// Emulate does nothing (see EmulationRequired).
func (c *TTL74LS193) Emulate() {
}

// Reset restores the power-on state and notifies the socket of output changes.
func (c *TTL74LS193) Reset() {
	c.q = 0
	c.cpu = false
	c.cpd = true
	c.pl = true
	c.mr = false
	c.update()
}

// SetCPU drives the count-up clock input: the counter increments on the
// LOW-to-HIGH edge, if neither P̅L̅ nor MR is active.
func (c *TTL74LS193) SetCPU(level bool) {
	if level == c.cpu {
		return
	}
	if level && c.pl && !c.mr {
		c.q = (c.q + 1) & 0x0f
	}
	c.cpu = level
	c.update()
}

// ClockCPU applies up to n complete pulses (LOW-HIGH-LOW) on the count-up clock
// in one call and returns the pulses not applied.
//
// The edges are serialized: nothing else happens between them, so the
// intermediate counter values are not observable and the counter can be
// advanced arithmetically. The batch stops right after the pulse in which an
// output used for cascading/reloading (T̅C̅U, T̅C̅D) changes, so that the socket
// can react before the next pulse (e.g. T̅C̅U wired to P̅L̅ through gates). Q is
// notified once, at the end of the batch: sockets that need every Q value must
// clock with SetCPU.
//
// Fallback to edge-by-edge clocking when the counter does not count freely
// (P̅L̅ low, MR high) or when T̅C̅D may change (CPD low), and when CPU is high.
func (c *TTL74LS193) ClockCPU(n int) int {
	if n <= 0 {
		return 0
	}
	if c.cpu || !c.pl || c.mr || !c.cpd {
		c.SetCPU(true)
		c.SetCPU(false)
		return n - 1
	}
	if c.q == 0x0f {
		// 15 -> 0: T̅C̅U goes high on this rising edge.
		c.q = 0
		c.update()
		return n - 1
	}
	if k := int(0x0f - c.q); n < k {
		c.q += uint8(n)
		c.update()
		return 0
	} else {
		// Reach 15: T̅C̅U goes low at the end of the pulse (CPU low).
		c.q = 0x0f
		c.update()
		return n - k
	}
}

// SetCPD drives the count-down clock input: the counter decrements on the
// LOW-to-HIGH edge, if neither P̅L̅ nor MR is active.
func (c *TTL74LS193) SetCPD(level bool) {
	if level == c.cpd {
		return
	}
	if level && c.pl && !c.mr {
		c.q = (c.q - 1) & 0x0f
	}
	c.cpd = level
	c.update()
}

// SetPL drives the parallel load input (active low, asynchronous).
func (c *TTL74LS193) SetPL(level bool) {
	c.pl = level
	c.update()
}

// SetMR drives the master reset input (active high, asynchronous).
func (c *TTL74LS193) SetMR(level bool) {
	c.mr = level
	c.update()
}

// SetD drives the parallel data inputs D0-D3 (low nibble of d).
func (c *TTL74LS193) SetD(d uint8) {
	c.d = d & 0x0f
	c.update()
}

// Q returns the counter outputs Q0-Q3.
func (c *TTL74LS193) Q() uint8 {
	return c.q
}

// TCU returns the level of the T̅C̅U output (low = terminal count up).
func (c *TTL74LS193) TCU() bool {
	return c.tcu
}

// TCD returns the level of the T̅C̅D output (low = terminal count down).
func (c *TTL74LS193) TCD() bool {
	return c.tcd
}

// calcTCU computes T̅C̅U = NOT(Q0·Q1·Q2·Q3·C̅P̅U).
func (c *TTL74LS193) calcTCU() bool {
	return !(c.q == 0x0f && !c.cpu)
}

// calcTCD computes T̅C̅D = NOT(Q̅0·Q̅1·Q̅2·Q̅3·C̅P̅D).
func (c *TTL74LS193) calcTCD() bool {
	return !(c.q == 0 && !c.cpd)
}

// update applies the asynchronous inputs (MR overrides P̅L̅) and propagates
// output changes to the socket. The socket may react by driving inputs again
// (e.g. T̅C̅U wired to P̅L̅): outputs are re-evaluated from the current state
// after each notification, so nested updates stay consistent.
func (c *TTL74LS193) update() {
	if c.mr {
		c.q = 0
	} else if !c.pl {
		c.q = c.d
	}
	if c.q != c.qOut {
		c.qOut = c.q
		if c.socket != nil {
			c.socket.SignalQ(c.q)
		}
	}
	if t := c.calcTCU(); t != c.tcu {
		c.tcu = t
		if c.socket != nil {
			c.socket.SignalTCU(t)
		}
	}
	if t := c.calcTCD(); t != c.tcd {
		c.tcd = t
		if c.socket != nil {
			c.socket.SignalTCD(t)
		}
	}
}
