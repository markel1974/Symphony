package mos6522

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// MOS 6522 Shift Register operating modes (ACR bits 4..2).
const (
	srModeDisabled     = 0 // 000: Shift register disabled
	srModeInT2         = 1 // 001: Shift in under control of Timer 2 (low 8-bit rate)
	srModeInPhi2       = 2 // 010: Shift in under control of Phi2 (Phi2 / 2 shift clock on CB1)
	srModeInExtCB1     = 3 // 011: Shift in under control of external CB1 clock
	srModeOutFreeRunT2 = 4 // 100: Shift out free-running at Timer 2 rate (continuous recirculation, no IFR[2])
	srModeOutT2        = 5 // 101: Shift out under control of Timer 2 (low 8-bit rate)
	srModeOutPhi2      = 6 // 110: Shift out under control of Phi2 (Phi2 / 2 shift clock on CB1)
	srModeOutExtCB1    = 7 // 111: Shift out under control of external CB1 clock
)

// ShiftRegister emulates the MOS 6522 8-bit serial-to-parallel / parallel-to-serial shift register
// together with its internal CB1 serial clock generator and modulo-8 bit counter across all 8 ACR modes.
type ShiftRegister struct {
	*component.BaseComponent
	shiftCounter uint8 // symphony:export shiftCounter tracks the number of shifted bits (0..8) in the current byte transfer.
	sr           uint8 // symphony:export sr represents the internal 8-bit shift register data storage.
	active       bool  // symphony:export active indicates whether the internal shift clock generator is running.
	cb1Out       bool  // symphony:export cb1Out holds the current level of the internally generated CB1 shift clock (idles high).
	cb2Out       bool  // symphony:export cb2Out holds the last serial data bit driven onto CB2 in shift-out modes.
	reflect      *ShiftRegisterReflect
	readCB2      func() bool
	writeCB2     func(bool)
	writeCB1     func(bool)
}

// NewShiftRegister creates and registers a new ShiftRegister internal component.
func NewShiftRegister(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *ShiftRegister {
	s := &ShiftRegister{
		BaseComponent: component.NewBaseComponent(),
		cb1Out:        true,
		cb2Out:        true,
	}
	s.BaseComponent.Register(factory, parent, "shiftRegister", instance, s, references.IdInternalComponent(label, instance, "ShiftRegister"))
	s.reflect = NewShiftRegisterReflect(s)
	return s
}

// Setup prepares the ShiftRegister component.
func (s *ShiftRegister) Setup() error {
	return nil
}

// Connect establishes runtime connections for the ShiftRegister.
func (s *ShiftRegister) Connect() error {
	return nil
}

// EmulationRequired returns false (stepped explicitly by VIA.Emulate).
func (s *ShiftRegister) EmulationRequired() bool {
	return false
}

// Emulate is a no-op placeholder satisfying IComponent.
func (s *ShiftRegister) Emulate() {
}

// Internal reports that ShiftRegister is an internal subcomponent of VIA.
func (s *ShiftRegister) Internal() bool {
	return true
}

// Initialize binds the CB1 clock output and CB2 serial data input/output callbacks.
func (s *ShiftRegister) Initialize(readCB2 func() bool, writeCB2 func(bool), writeCB1 func(bool)) {
	s.readCB2 = readCB2
	s.writeCB2 = writeCB2
	s.writeCB1 = writeCB1
}

// Reset clears the shift register, bit counter, and active clock state,
// and synchronizes CB1/CB2 idle-high levels with the socket if bound.
func (s *ShiftRegister) Reset() {
	s.shiftCounter = 0
	s.sr = 0
	s.active = false
	s.cb1Out = true
	s.cb2Out = true
	if s.writeCB1 != nil {
		s.writeCB1(true)
	}
	if s.writeCB2 != nil {
		s.writeCB2(true)
	}
}

// Get returns the current 8-bit shift register value.
func (s *ShiftRegister) Get() uint8 {
	return s.sr
}

// Set writes an 8-bit value into the shift register.
func (s *ShiftRegister) Set(data uint8) {
	s.sr = data
}

// IsInternalClockMode reports whether srMode drives CB1 internally (modes 1, 2, 4, 5, 6).
//
//go:nosplit
func IsInternalClockMode(srMode uint8) bool {
	switch srMode {
	case srModeInT2, srModeInPhi2, srModeOutFreeRunT2, srModeOutT2, srModeOutPhi2:
		return true
	default:
		return false
	}
}

// IsT2ClockMode reports whether srMode uses Timer 2's 8-bit low counter as its shift rate (modes 1, 4, 5).
//
//go:nosplit
func IsT2ClockMode(srMode uint8) bool {
	return srMode == srModeInT2 || srMode == srModeOutFreeRunT2 || srMode == srModeOutT2
}

// Trigger arms a new 8-bit (or free-running Mode 4) transfer when CPU reads or writes SR ($0A).
func (s *ShiftRegister) Trigger(srMode uint8) {
	s.shiftCounter = 0
	if srMode == srModeDisabled {
		s.active = false
		return
	}
	if IsInternalClockMode(srMode) {
		s.active = true
		if !s.cb1Out {
			s.cb1Out = true
			if s.writeCB1 != nil {
				s.writeCB1(true)
			}
		}
	}
}

// OnModeChange handles ACR[4:2] transitions, releasing CB1 high whenever leaving an internal clock mode.
func (s *ShiftRegister) OnModeChange(oldMode, newMode uint8) {
	wasInternal := IsInternalClockMode(oldMode)
	nowInternal := IsInternalClockMode(newMode)

	if wasInternal && !nowInternal {
		// Leaving internal clock mode (into disabled mode 0 or external CB1 modes 3/7):
		// stop internal clock generator and release CB1 line high on the socket.
		s.active = false
		s.cb1Out = true
		if s.writeCB1 != nil {
			s.writeCB1(true)
		}
	}

	if newMode == srModeDisabled {
		s.active = false
		s.shiftCounter = 0
		return
	}

	if oldMode == srModeDisabled || (wasInternal != nowInternal) {
		s.shiftCounter = 0
		if nowInternal {
			s.cb1Out = true
			if s.writeCB1 != nil {
				s.writeCB1(true)
			}
		}
	}
}

// Step advances the shift register according to srMode and the current cycle's clock sources.
// Returns true when an 8-bit transfer completes and IFR bit 2 (SR interrupt flag) must be set.
// Note: Mode 4 (free-running shift out at T2 rate) recirculates continuously and never asserts IFR bit 2.
//
//go:nosplit
func (s *ShiftRegister) Step(srMode uint8, t2LowTick bool, extCB1Rising bool) bool {
	if srMode == srModeDisabled {
		return false
	}

	shiftIn := (srMode & 0x04) == 0

	// External CB1 clock modes (Mode 3 = shift in, Mode 7 = shift out).
	if srMode == srModeInExtCB1 || srMode == srModeOutExtCB1 {
		if !extCB1Rising || s.shiftCounter >= 8 {
			return false
		}
		if shiftIn {
			s.shiftBitIn()
		} else {
			s.shiftBitOut()
		}
		s.shiftCounter++
		return s.shiftCounter == 8
	}

	// Internal clock modes (1, 2, 4, 5, 6): gated by active trigger from SR ($0A) read/write.
	if !s.active {
		return false
	}

	halfClockTick := false
	switch srMode {
	case srModeInT2, srModeOutFreeRunT2, srModeOutT2:
		halfClockTick = t2LowTick
	case srModeInPhi2, srModeOutPhi2:
		halfClockTick = true // Toggles CB1 every Phi2 cycle -> full bit period = 2 Phi2 cycles (Phi2 / 2).
	}
	if !halfClockTick {
		return false
	}

	if s.cb1Out {
		// First half-cycle: CB1 falling edge (HIGH -> LOW).
		// In shift-out modes (4, 5, 6), MSB is shifted out onto CB2 and recirculated into bit 0 on the falling edge.
		s.cb1Out = false
		if s.writeCB1 != nil {
			s.writeCB1(false)
		}
		if !shiftIn {
			s.shiftBitOut()
		}
		return false
	}

	// Second half-cycle: CB1 rising edge (LOW -> HIGH).
	// In shift-in modes (1, 2), CB2 is sampled into bit 0 on the rising edge.
	s.cb1Out = true
	if s.writeCB1 != nil {
		s.writeCB1(true)
	}
	if shiftIn {
		s.shiftBitIn()
	}

	if srMode == srModeOutFreeRunT2 {
		// Mode 4 recirculates indefinitely without halting at 8 bits or setting IFR bit 2.
		s.shiftCounter = (s.shiftCounter + 1) & 0x07
		return false
	}

	s.shiftCounter++
	if s.shiftCounter >= 8 {
		s.active = false
		return true
	}
	return false
}

// Handle preserves backwards-compatible reflect command invocation for a single immediate shift step.
func (s *ShiftRegister) Handle(shiftIn bool) bool {
	if s.shiftCounter >= 8 {
		return false
	}
	if shiftIn {
		s.shiftBitIn()
	} else {
		s.shiftBitOut()
	}
	s.shiftCounter++
	return s.shiftCounter == 8
}

//go:nosplit
func (s *ShiftRegister) shiftBitIn() {
	inBit := uint8(0)
	if s.readCB2 != nil && s.readCB2() {
		inBit = 1
	}
	s.sr = (s.sr << 1) | inBit
}

//go:nosplit
func (s *ShiftRegister) shiftBitOut() {
	msb := (s.sr & 0x80) != 0
	// On MOS 6522 silicon (Fig. 17), all shift-out modes recirculate SR[7] back into SR[0].
	recirc := uint8(0)
	if msb {
		recirc = 1
	}
	s.sr = (s.sr << 1) | recirc
	s.cb2Out = msb
	if s.writeCB2 != nil {
		s.writeCB2(msb)
	}
}
