package ttl74ls191_rev1

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// TTL74LS191 emulates a 74LS191: presettable synchronous 4-bit binary up/down
// counter with a single clock (CP), count enable (C̅E̅, active low), direction
// (D/U̅: low = up) and asynchronous parallel load (P̅L̅, active low).
//
// The chip is generic: it only knows its own pins. Its role on a board is defined
// by the wiring in the board socket (e.g. on the 1541, UE3 counts the bit cells
// and is held at 0 by the SYNC detector, locking the bytes onto the data).
//
// Pin levels are electrical: true = high, false = low.
type TTL74LS191 struct {
	*component.BaseComponent
	socket references.I74LS191Socket
	q      uint8 // symphony:export q holds the counter outputs Q0-Q3.
	d      uint8 // symphony:export d holds the parallel data inputs D0-D3.
	cp     bool  // symphony:export cp is the level of the clock input CP.
	ce     bool  // symphony:export ce is the level of the count enable input C̅E̅ (active low).
	du     bool  // symphony:export du is the level of the direction input D/U̅ (low = up).
	pl     bool  // symphony:export pl is the level of the parallel load input P̅L̅ (active low).
	tc     bool  // symphony:export tc is the level of the terminal count output TC (active high).
	rc     bool  // symphony:export rc is the level of the ripple clock output R̅C̅ (active low).
	qOut   uint8 // last Q value notified to the socket
}

// NewTTL74LS191 creates a 74LS191 and registers it in the component hierarchy.
func NewTTL74LS191(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *TTL74LS191 {
	c := &TTL74LS191{
		BaseComponent: component.NewBaseComponent(),
	}
	c.BaseComponent.Register(factory, parent, Identifier(), instance, c, references.IdI74LS191(c, label, instance))
	NewTTL74LS191Reflect(c)
	c.powerOn()
	return c
}

// powerOn sets the idle input levels (CP low, C̅E̅ low = enabled, D/U̅ low = up,
// P̅L̅ high) and a cleared counter, without notifying the socket (not bound yet).
func (c *TTL74LS191) powerOn() {
	c.q = 0
	c.d = 0
	c.cp = false
	c.ce = false
	c.du = false
	c.pl = true
	c.qOut = c.q
	c.tc = c.calcTC()
	c.rc = c.calcRC()
}

// Setup prepares the component for operation.
func (c *TTL74LS191) Setup() error {
	return nil
}

// Bind connects the chip output pins to the board socket.
func (c *TTL74LS191) Bind(socket references.I74LS191Socket) error {
	c.socket = socket
	return nil
}

// Connect establishes runtime connections (none required).
func (c *TTL74LS191) Connect() error {
	return nil
}

// Internal reports that the chip is a board component, not an internal helper.
func (c *TTL74LS191) Internal() bool {
	return false
}

// EmulationRequired returns false: the chip has no clock of its own, it is
// driven through its input pins by the board.
func (c *TTL74LS191) EmulationRequired() bool {
	return false
}

// Emulate does nothing (see EmulationRequired).
func (c *TTL74LS191) Emulate() {
}

// Reset restores the power-on state (counter cleared, idle inputs) and notifies
// the socket of output changes.
func (c *TTL74LS191) Reset() {
	c.q = 0
	c.cp = false
	c.ce = false
	c.du = false
	c.pl = true
	c.update()
}

// SetCP drives the clock input: on the LOW-to-HIGH edge the counter counts in
// the direction set by D/U̅, if C̅E̅ is low and P̅L̅ is not active.
func (c *TTL74LS191) SetCP(level bool) {
	if level == c.cp {
		return
	}
	if level && !c.ce && c.pl {
		if c.du {
			c.q = (c.q - 1) & 0x0f
		} else {
			c.q = (c.q + 1) & 0x0f
		}
	}
	c.cp = level
	c.update()
}

// SetCE drives the count enable input (active low).
func (c *TTL74LS191) SetCE(level bool) {
	c.ce = level
	c.update()
}

// SetDU drives the direction input (low = up, high = down).
func (c *TTL74LS191) SetDU(level bool) {
	c.du = level
	c.update()
}

// SetPL drives the parallel load input (active low, asynchronous).
func (c *TTL74LS191) SetPL(level bool) {
	c.pl = level
	c.update()
}

// SetD drives the parallel data inputs D0-D3 (low nibble of d).
func (c *TTL74LS191) SetD(d uint8) {
	c.d = d & 0x0f
	c.update()
}

// Q returns the counter outputs Q0-Q3.
func (c *TTL74LS191) Q() uint8 {
	return c.q
}

// TC returns the level of the terminal count output (high = terminal count).
func (c *TTL74LS191) TC() bool {
	return c.tc
}

// RC returns the level of the ripple clock output (low = ripple clock).
func (c *TTL74LS191) RC() bool {
	return c.rc
}

// calcTC computes TC: Q == 15 counting up, or Q == 0 counting down.
func (c *TTL74LS191) calcTC() bool {
	if c.du {
		return c.q == 0
	}
	return c.q == 0x0f
}

// calcRC computes R̅C̅ = NOT(TC · C̅E̅ low · CP low).
func (c *TTL74LS191) calcRC() bool {
	return !(c.tc && !c.ce && !c.cp)
}

// update applies the asynchronous parallel load and propagates output changes
// to the socket. The socket may react by driving inputs again: outputs are
// re-evaluated from the current state after each notification.
func (c *TTL74LS191) update() {
	if !c.pl {
		c.q = c.d
	}
	if c.q != c.qOut {
		c.qOut = c.q
		if c.socket != nil {
			c.socket.SignalQ(c.q)
		}
	}
	if t := c.calcTC(); t != c.tc {
		c.tc = t
		if c.socket != nil {
			c.socket.SignalTC(t)
		}
	}
	if r := c.calcRC(); r != c.rc {
		c.rc = r
		if c.socket != nil {
			c.socket.SignalRC(r)
		}
	}
}
