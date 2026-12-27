package ttl74ls164_rev1

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// TTL74LS164 emulates a 74LS164: 8-bit serial-in parallel-out shift register.
// The serial data is the AND of inputs A and B; on the LOW-to-HIGH edge of CP
// it enters Q0 while Q0-Q6 shift into Q1-Q7. M̅R̅ (active low) clears all outputs
// asynchronously and inhibits shifting.
//
// The chip is generic: it only knows its own pins. Its role on a board is defined
// by the wiring in the board socket (e.g. on the 1541, UD2 is the read shift
// register fed by the data separator).
//
// Pin levels are electrical: true = high, false = low.
type TTL74LS164 struct {
	*component.BaseComponent
	socket references.I74LS164Socket
	q      uint8 // symphony:export q holds the outputs Q0-Q7 (Q0 = bit 0, last bit shifted in).
	a      bool  // symphony:export a is the level of the serial data input A.
	b      bool  // symphony:export b is the level of the serial data input B.
	cp     bool  // symphony:export cp is the level of the clock input CP.
	mr     bool  // symphony:export mr is the level of the master reset input M̅R̅ (active low).
	qOut   uint8 // last Q value notified to the socket
}

// NewTTL74LS164 creates a 74LS164 and registers it in the component hierarchy.
func NewTTL74LS164(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *TTL74LS164 {
	c := &TTL74LS164{
		BaseComponent: component.NewBaseComponent(),
	}
	c.BaseComponent.Register(factory, parent, Identifier(), instance, c, references.IdI74LS164(c, label, instance))
	NewTTL74LS164Reflect(c)
	c.powerOn()
	return c
}

// powerOn sets the idle input levels (A, B high, CP low, M̅R̅ high) and cleared
// outputs, without notifying the socket (not bound yet).
func (c *TTL74LS164) powerOn() {
	c.q = 0
	c.a = true
	c.b = true
	c.cp = false
	c.mr = true
	c.qOut = c.q
}

// Setup prepares the component for operation.
func (c *TTL74LS164) Setup() error {
	return nil
}

// Bind connects the chip output pins to the board socket.
func (c *TTL74LS164) Bind(socket references.I74LS164Socket) error {
	c.socket = socket
	return nil
}

// Connect establishes runtime connections (none required).
func (c *TTL74LS164) Connect() error {
	return nil
}

// Internal reports that the chip is a board component, not an internal helper.
func (c *TTL74LS164) Internal() bool {
	return false
}

// EmulationRequired returns false: the chip is driven through its input pins.
func (c *TTL74LS164) EmulationRequired() bool {
	return false
}

// Emulate does nothing (see EmulationRequired).
func (c *TTL74LS164) Emulate() {
}

// Reset restores the power-on state and notifies the socket of output changes.
func (c *TTL74LS164) Reset() {
	c.q = 0
	c.a = true
	c.b = true
	c.cp = false
	c.mr = true
	c.update()
}

// SetA drives the serial data input A.
func (c *TTL74LS164) SetA(level bool) {
	c.a = level
}

// SetB drives the serial data input B.
func (c *TTL74LS164) SetB(level bool) {
	c.b = level
}

// SetCP drives the clock input: on the LOW-to-HIGH edge the register shifts
// and Q0 takes A·B, unless M̅R̅ is active.
func (c *TTL74LS164) SetCP(level bool) {
	if level == c.cp {
		return
	}
	if level && c.mr {
		c.q <<= 1
		if c.a && c.b {
			c.q |= 1
		}
	}
	c.cp = level
	c.update()
}

// SetMR drives the master reset input (active low, asynchronous).
func (c *TTL74LS164) SetMR(level bool) {
	c.mr = level
	c.update()
}

// Q returns the outputs Q0-Q7.
func (c *TTL74LS164) Q() uint8 {
	return c.q
}

// update applies the asynchronous reset and notifies output changes.
func (c *TTL74LS164) update() {
	if !c.mr {
		c.q = 0
	}
	if c.q != c.qOut {
		c.qOut = c.q
		if c.socket != nil {
			c.socket.SignalQ(c.q)
		}
	}
}
