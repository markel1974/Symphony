package references

import (
	"fmt"
)

// I74LS191Socket is the board side of a 74LS191: it receives the changes of the
// chip output pins. Levels are electrical: true = high, false = low.
//
// SignalQ is called when the outputs Q0-Q3 change (q = new value, low nibble).
// SignalTC is called when TC (terminal count, active high) changes level.
// SignalRC is called when R̅C̅ (ripple clock, active low) changes level.
type I74LS191Socket interface {
	SignalQ(q uint8)

	SignalTC(level bool)

	SignalRC(level bool)
}

// I74LS191 is a 74LS191 presettable synchronous 4-bit binary up/down counter
// with a single clock, count enable, direction control and asynchronous
// parallel load (TTL datasheet behavior).
//
// Inputs (levels: true = high):
//   - SetCP:  clock, the counter changes on the LOW-to-HIGH edge if C̅E̅ is low;
//   - SetCE:  C̅E̅ count enable, active LOW;
//   - SetDU:  D/U̅ direction: low = count up, high = count down;
//   - SetPL:  P̅L̅ parallel load, active LOW, asynchronous (Q follows D while low);
//   - SetD:   D0-D3 parallel data inputs (low nibble).
//
// Outputs:
//   - Q:  Q0-Q3;
//   - TC: terminal count, high when Q == 15 counting up or Q == 0 counting down;
//   - RC: R̅C̅ ripple clock = NOT(TC AND C̅E̅ low AND CP low).
type I74LS191 interface {
	Setup() error

	Bind(socket I74LS191Socket) error

	Connect() error

	Reset()

	SetCP(level bool)

	SetCE(level bool)

	SetDU(level bool)

	SetPL(level bool)

	SetD(d uint8)

	Q() uint8

	TC() bool

	RC() bool
}

// IdI74LS191 generates a unique identifier string for an I74LS191 component based on its label, instance, and interface name.
func IdI74LS191(v I74LS191, label string, instance int) string {
	return IdInternalComponent(label, instance, InterfaceName(&v))
}

// ComponentToI74LS191 converts an IComponent to an I74LS191 instance, returning an error if the conversion fails.
func ComponentToI74LS191(component IComponent) (I74LS191, error) {
	if component == nil {
		return nil, fmt.Errorf("component I74LS191 is nil")
	}
	v, ok := component.(I74LS191)
	if !ok {
		return nil, fmt.Errorf("component is not a I74LS191")
	}
	return v, nil
}
