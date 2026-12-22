package references

import (
	"fmt"
)

// I74LS193Socket is the board side of a 74LS193: it receives the changes of the
// chip output pins. Levels are electrical: true = high, false = low.
//
// SignalQ is called when the outputs Q0-Q3 change (q = new value, low nibble).
// SignalTCU is called when TC̅U (terminal count up, active low) changes level.
// SignalTCD is called when TC̅D (terminal count down, active low) changes level.
type I74LS193Socket interface {
	SignalQ(q uint8)

	SignalTCU(level bool)

	SignalTCD(level bool)
}

// I74LS193 is a 74LS193 synchronous 4-bit up/down binary counter with
// asynchronous parallel load and master reset (TTL datasheet behavior).
//
// Inputs (levels: true = high):
//   - SetCPU: count-up clock, the counter increments on the LOW-to-HIGH edge;
//   - SetCPD: count-down clock, the counter decrements on the LOW-to-HIGH edge;
//   - SetPL:  P̅L̅ parallel load, active LOW, asynchronous (Q follows D while low);
//   - SetMR:  MR master reset, active HIGH, asynchronous (Q = 0 while high, overrides P̅L̅);
//   - SetD:   D0-D3 parallel data inputs (low nibble).
//
// Outputs:
//   - Q:   Q0-Q3;
//   - TCU: T̅C̅U = NOT(Q == 15 AND CPU low);
//   - TCD: T̅C̅D = NOT(Q == 0 AND CPD low).
type I74LS193 interface {
	Setup() error

	Bind(socket I74LS193Socket) error

	Connect() error

	Reset()

	SetCPU(level bool)

	// ClockCPU applies up to n complete pulses (LOW-HIGH-LOW) on CPU in one call
	// and returns the pulses not applied: it stops right after the pulse in which
	// T̅C̅U or T̅C̅D changed, so the socket can react between pulses (e.g. a reload).
	// Equivalent to n SetCPU(true)/SetCPU(false) pairs except that Q is notified
	// once at the end of the batch. CPU must be low.
	ClockCPU(n int) int

	SetCPD(level bool)

	SetPL(level bool)

	SetMR(level bool)

	SetD(d uint8)

	Q() uint8

	TCU() bool

	TCD() bool
}

// IdI74LS193 generates a unique identifier string for an I74LS193 component based on its label, instance, and interface name.
func IdI74LS193(v I74LS193, label string, instance int) string {
	return IdInternalComponent(label, instance, InterfaceName(&v))
}

// ComponentToI74LS193 converts an IComponent to an I74LS193 instance, returning an error if the conversion fails.
func ComponentToI74LS193(component IComponent) (I74LS193, error) {
	if component == nil {
		return nil, fmt.Errorf("component I74LS193 is nil")
	}
	v, ok := component.(I74LS193)
	if !ok {
		return nil, fmt.Errorf("component is not a I74LS193")
	}
	return v, nil
}
