package references

import (
	"fmt"
)

// I74LS164Socket is the board side of a 74LS164: it receives the changes of the
// chip output pins.
//
// SignalQ is called when the outputs Q0-Q7 change (q = new value, Q0 = bit 0).
type I74LS164Socket interface {
	SignalQ(q uint8)
}

// I74LS164 is a 74LS164 8-bit serial-in parallel-out shift register with
// gated serial inputs and asynchronous master reset (TTL datasheet behavior).
//
// Inputs (levels: true = high):
//   - SetA, SetB: serial data inputs, ANDed (data = A·B);
//   - SetCP: clock, on the LOW-to-HIGH edge Q0 <- A·B and Qn <- Qn-1;
//   - SetMR: M̅R̅ master reset, active LOW, asynchronous (Q = 0 while low).
//
// Outputs: Q0-Q7 (Q0 = last bit shifted in).
type I74LS164 interface {
	Setup() error

	Bind(socket I74LS164Socket) error

	Connect() error

	Reset()

	SetA(level bool)

	SetB(level bool)

	SetCP(level bool)

	SetMR(level bool)

	Q() uint8
}

// IdI74LS164 generates a unique identifier string for an I74LS164 component based on its label, instance, and interface name.
func IdI74LS164(v I74LS164, label string, instance int) string {
	return IdInternalComponent(label, instance, InterfaceName(&v))
}

// ComponentToI74LS164 converts an IComponent to an I74LS164 instance, returning an error if the conversion fails.
func ComponentToI74LS164(component IComponent) (I74LS164, error) {
	if component == nil {
		return nil, fmt.Errorf("component I74LS164 is nil")
	}
	v, ok := component.(I74LS164)
	if !ok {
		return nil, fmt.Errorf("component is not a I74LS164")
	}
	return v, nil
}
