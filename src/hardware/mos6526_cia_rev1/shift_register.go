package mos6526

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// ShiftRegister represents an 8-bit shift register component with bit counter and custom socket signaling logic.
type ShiftRegister struct {
	*component.BaseComponent
	reflect        *ShiftRegisterReflect
	register       uint8 // symphony:export register represents the 8-bit storage of the shift register, used for data shifting and processing.
	counter        uint8 // symphony:export counter represents the remaining bits to be shifted in the 8-bit shift register during operation.
	pendingData    uint8 // symphony:export pendingData holds the next output byte written to SDR while a byte is still being shifted out (double buffer).
	hasPending     bool  // symphony:export hasPending indicates whether pendingData holds a byte waiting to be shifted out.
	inBits         uint8 // symphony:export inBits counts the bits shifted in from SP in input mode (a byte is complete at 8).
	outClockPhase  bool  // symphony:export outClockPhase tracks the CNT output clock phase in output mode (true after a falling edge, false after a rising edge).
	socketReadSP   func() bool
	socketSignalSP func(bool)
}

// NewShiftRegister creates and initializes a new ShiftRegister instance, registering it with the provided factory and parent component.
func NewShiftRegister(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *ShiftRegister {
	s := &ShiftRegister{
		BaseComponent: component.NewBaseComponent(),
	}
	//s.BaseComponent.Register(factory, parent, "shiftRegister", instance, s, references.IdInternalComponent(label, instance, "ShiftRegister"))
	s.reflect = NewShiftRegisterReflect(s, factory, parent, "shiftRegister", instance, references.IdInternalComponent(label, instance, "ShiftRegister"))
	return s
}

// Setup initializes the ShiftRegister component and prepares it for use. It returns an error if initialization fails.
func (v *ShiftRegister) Setup() error {
	return nil
}

// Connect establishes the necessary connections for the ShiftRegister component and prepares it for operation.
func (v *ShiftRegister) Connect() error {
	return nil
}

// EmulationRequired determines if the ShiftRegister requires emulation, always returning false as no emulation is needed.
func (v *ShiftRegister) EmulationRequired() bool {
	return false
}

// Emulate performs the core emulation logic for the shift register, managing bit shifts and invoking communication sockets.
func (v *ShiftRegister) Emulate() {
}

// Internal determines whether the ShiftRegister operates in internal mode, returning true if it does.
func (v *ShiftRegister) Internal() bool {
	return true
}

// Initialize initializes the ShiftRegister by assigning the provided socketReadSP and socketSignalSP functions.
func (v *ShiftRegister) Initialize(socketReadSP func() bool, socketSignalSP func(bool)) {
	v.socketReadSP = socketReadSP
	v.socketSignalSP = socketSignalSP
}

// Get returns the current value of the shift register stored in register.
func (v *ShiftRegister) Get() uint8 {
	return v.register
}

// Counter returns the current value of the shift counter (counter).
func (v *ShiftRegister) Counter() uint8 {
	return v.counter
}

// Set updates the shift register with the provided data and resets the shift counter to 8 bits.
func (v *ShiftRegister) Set(data uint8) {
	v.register = data
	v.counter = 8
	v.outClockPhase = false
}

// QueueOutput loads or double-buffers an outgoing byte for Serial Output mode.
func (v *ShiftRegister) QueueOutput(data uint8, spOutputMode bool) {
	if spOutputMode && v.counter == 0 {
		v.Set(data)
		v.hasPending = false
		return
	}
	v.pendingData = data
	v.hasPending = true
}

// EnsureOutputStarted promotes any pending SDR byte into the active shift register when CRA enters output mode.
func (v *ShiftRegister) EnsureOutputStarted() {
	if v.counter == 0 && v.hasPending {
		v.Set(v.pendingData)
		v.hasPending = false
	}
}

// Reset resets the shift register and its counter to their initial state (zero).
func (v *ShiftRegister) Reset() {
	v.register = 0
	v.counter = 0
	v.pendingData = 0
	v.hasPending = false
	v.inBits = 0
	v.outClockPhase = false
}

// StepOutputOnTimerA advances Serial Output mode on a Timer A underflow.
// On MOS 6526, while actively shifting, Timer A underflows toggle the CNT output clock
// (falling edge on odd underflows driving SP, rising edge on even underflows latching the bit),
// so 1 bit takes 2 Timer A underflows (16 underflows per byte). When idle, active is false and CNT stays high.
func (v *ShiftRegister) StepOutputOnTimerA() (active bool, cntLevel bool, byteDone bool) {
	if v.counter == 0 {
		if !v.hasPending {
			return false, true, false
		}
		v.Set(v.pendingData)
		v.hasPending = false
	}
	v.outClockPhase = !v.outClockPhase
	if v.outClockPhase {
		// Odd Timer A underflow: CNT falling edge (false), drive MSB onto SP and shift left.
		msbIsSet := (v.register & 0x80) != 0
		if v.socketSignalSP != nil {
			v.socketSignalSP(msbIsSet)
		}
		v.register <<= 1
		return true, false, false
	}
	// Even Timer A underflow: CNT rising edge (true), complete current bit.
	v.counter--
	if v.counter == 0 {
		if v.hasPending {
			v.Set(v.pendingData)
			v.hasPending = false
		}
		return true, true, true
	}
	return true, true, false
}

// StepInputOnCNTRising samples one serial input bit from SP on an external CNT rising edge (CRA bit 6 = 0).
// Returns the completed byte and true once 8 bits have been shifted in.
func (v *ShiftRegister) StepInputOnCNTRising() (uint8, bool) {
	var bit bool
	if v.socketReadSP != nil {
		bit = v.socketReadSP()
	}
	v.register <<= 1
	if bit {
		v.register |= 1
	}
	v.inBits++
	if v.inBits == 8 {
		v.inBits = 0
		return v.register, true
	}
	return 0, false
}

// Handle processes a single bit in the shift register based on the SP mode and decrements the shift counter.
// It returns true if all bits have been processed; otherwise, it returns false.
func (v *ShiftRegister) Handle(spMode bool) bool {
	if v.counter == 0 {
		return false
	}

	// Check Timer A mode (input or output)
	if spMode {
		// Send the most significant bit (MSB) to SP pin
		// (bit 7 of our shift register)
		msbIsSet := (v.register & 0x80) != 0
		v.socketSignalSP(msbIsSet)
		// Shift bits left to prepare for next one
		v.register <<= 1
	} else {
		// Operand bit from SP pin
		bit := v.socketReadSP()
		// Shift bits left
		v.register <<= 1
		// Insert new bit at the end (at LSB, bit 0)
		if bit {
			v.register |= 1
		}
	}
	v.counter--
	// If we have finished shifting all 8 bits...
	if v.counter == 0 {
		return true
	}
	return false
}
