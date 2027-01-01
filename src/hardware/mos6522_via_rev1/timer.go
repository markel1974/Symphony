package mos6522

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// defaultViaTimeout is the post-underflow counter value (0x0000 -> 0xffff).
const defaultViaTimeout = 0xffff

// Timer represents a MOS 6522 16-bit down-counter with latch, 1-cycle synchronous load
// (yielding the hardware N+2 Phi2 period and N+1 PB6 pulse count), one-shot arming latch,
// and 8-bit low-byte reload support for Timer 2 shift-register clock generation.
type Timer struct {
	*component.BaseComponent
	counter       uint16 // symphony:export counter is a 16-bit register used for counting cycles or steps in the Timer's operation.
	latch         uint16 // symphony:export latch is a 16-bit register used to store a predefined value for reloading the counter during Timer operations.
	clockPulse    bool   // symphony:export clockPulse indicates whether the timer's clock signal is active during the current emulation cycle.
	loadSignal    bool   // symphony:export loadSignal indicates a flag to signal reloading the counter from the latch value in the Timer.
	loadLowSignal bool   // symphony:export loadLowSignal reloads only the low 8 bits of the counter from T2L-L on the next cycle.
	underflow     bool   // symphony:export underflow indicates whether the timer has wrapped from 0x0000 to 0xffff during the current cycle.
	lowUnderflow  bool   // symphony:export lowUnderflow indicates whether the low 8 bits of the counter wrapped from 0x00 to 0xff during the current cycle.
	armed         bool   // symphony:export armed tracks whether the one-shot interrupt latch is armed for the next 16-bit underflow.
	reflect       *TimerReflect
}

// NewTimer initializes a new Timer instance, registers it with the specified factory, and sets default counter values.
func NewTimer(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Timer {
	t := &Timer{
		BaseComponent: component.NewBaseComponent(),
		counter:       defaultViaTimeout,
		latch:         defaultViaTimeout,
		clockPulse:    true,
	}
	t.BaseComponent.Register(factory, parent, "timer", instance, t, references.IdInternalComponent(label, instance, "Timer"))
	t.reflect = NewTimerReflect(t)
	return t
}

// Setup initializes the Timer with necessary configurations and ensures it is ready for operation.
func (t *Timer) Setup() error {
	return nil
}

// Connect establishes connections or dependencies required by the Timer instance.
func (t *Timer) Connect() error {
	return nil
}

// EmulationRequired determines whether the timer is driven directly by the board scheduler (false: driven by VIA.Emulate).
func (t *Timer) EmulationRequired() bool {
	return false
}

// Internal returns true indicating an internal VIA subcircuit.
func (t *Timer) Internal() bool {
	return true
}

// Reset restores the Timer to power-on state: free-running downward from 0xffff, unarmed (no IRQ until T1C-H/T2C-H is loaded).
func (t *Timer) Reset() {
	t.counter = defaultViaTimeout
	t.latch = defaultViaTimeout
	t.clockPulse = true
	t.loadSignal = false
	t.loadLowSignal = false
	t.underflow = false
	t.lowUnderflow = false
	t.armed = false
}

// Load schedules a full 16-bit counter load from the latch on the next Phi2 cycle (inhibiting decrement on that cycle).
//
//go:nosplit
func (t *Timer) Load() {
	t.loadSignal = true
	t.loadLowSignal = false
}

// LoadLow schedules an 8-bit low-byte counter reload from the low latch on the next Phi2 cycle (used by T2 in SR modes 1, 4, 5).
//
//go:nosplit
func (t *Timer) LoadLow() {
	if !t.loadSignal {
		t.loadLowSignal = true
	}
}

// Arm enables interrupt generation for the next underflow (set when T1C-H or T2C-H is written).
func (t *Timer) Arm() {
	t.armed = true
}

// SetArmed sets the one-shot arming latch explicitly.
//
//go:nosplit
func (t *Timer) SetArmed(armed bool) {
	t.armed = armed
}

// Armed reports whether the timer's interrupt latch is armed.
//
//go:nosplit
func (t *Timer) Armed() bool {
	return t.armed
}

// CounterLow returns the lower byte (bits 0-7) of the 16-bit counter.
func (t *Timer) CounterLow() uint8 {
	return uint8(t.counter)
}

// CounterHigh returns the upper byte (bits 8-15) of the 16-bit counter.
func (t *Timer) CounterHigh() uint8 {
	return uint8(t.counter >> 8)
}

// LatchLow returns the low byte (bits 0-7) of the latch.
func (t *Timer) LatchLow() uint8 {
	return uint8(t.latch)
}

// LatchHigh returns the high byte (bits 8-15) of the latch.
func (t *Timer) LatchHigh() uint8 {
	return uint8(t.latch >> 8)
}

// SetClockPulse updates the clock pulse input for the current Phi2 cycle.
//
//go:nosplit
func (t *Timer) SetClockPulse(clockPulse bool) {
	t.clockPulse = clockPulse
}

// SetLatchHigh updates the high byte of the latch, retaining the low byte unchanged.
func (t *Timer) SetLatchHigh(data uint8) {
	t.latch = (t.latch & 0x00ff) | (uint16(data) << 8)
}

// SetLatchLow updates the low byte of the latch without altering the high byte.
// symphony:export
func (t *Timer) SetLatchLow(data uint8) {
	t.latch = (t.latch & 0xff00) | uint16(data)
}

// Emulate executes one Phi2 cycle of the timer.
// A synchronous load cycle transfers the latch into the counter and inhibits decrement for that Phi2 cycle,
// producing an exact N+2 Phi2 cycle period (and N+1 negative PB6 pulses in T2 pulse-counting mode).
//
//go:nosplit
func (t *Timer) Emulate() {
	t.underflow = false
	t.lowUnderflow = false
	if t.loadSignal {
		t.counter = t.latch
		t.loadSignal = false
		t.loadLowSignal = false
		return
	}
	if t.loadLowSignal {
		t.counter = (t.counter & 0xff00) | (t.latch & 0x00ff)
		t.loadLowSignal = false
		return
	}
	if !t.clockPulse {
		return
	}
	prevLowZero := (t.counter & 0x00ff) == 0
	t.counter--
	if prevLowZero {
		t.lowUnderflow = true
	}
	if t.counter == defaultViaTimeout {
		t.underflow = true
	}
}

// Underflow returns true if the 16-bit counter wrapped from 0x0000 to 0xffff on the current cycle.
//
//go:nosplit
func (t *Timer) Underflow() bool {
	return t.underflow
}

// LowUnderflow returns true if the low 8-bit counter wrapped from 0x00 to 0xff on the current cycle.
//
//go:nosplit
func (t *Timer) LowUnderflow() bool {
	return t.lowUnderflow
}
