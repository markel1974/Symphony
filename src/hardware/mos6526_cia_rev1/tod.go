package mos6526

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// TOD represents a Time of Day (TOD) and Alarm functionality with tracking for hours, minutes, seconds, and tenths.
type TOD struct {
	*component.BaseComponent
	reflect        *TODReflect
	tod10ths       uint8 // symphony:export tod10ths represents the tenths of a second value for the Time-of-Day (TOD) clock.
	todSec         uint8 // symphony:export todSec represents the seconds value for the Time-of-Day (TOD) clock.
	todMin         uint8 // symphony:export todMin represents the minutes value for the Time-of-Day (TOD) clock.
	todHr          uint8 // symphony:export todHr represents the hour value for the Time-of-Day (TOD) clock.
	todHalt        bool  // symphony:export todHalt indicates whether the Time-of-Day (TOD) clock is halted or running.
	todShadow10ths int   // symphony:export todShadow10ths holds the shadowed value of the tenth-of-a-second register used during freeze operations.
	todShadowSec   int   // symphony:export todShadowSec holds the shadowed value of the seconds register used during freeze operations of the TOD clock.
	todShadowMin   int   // symphony:export todShadowMin holds the shadowed value of the minutes register used during freeze operations of the TOD clock.
	alm10ths       uint8 // symphony:export alm10ths represents the tenths of a second value for the alarm time.
	almSec         uint8 // symphony:export almSec represents the seconds value for the alarm time.
	almMin         uint8 // symphony:export almMin represents the minutes value for the alarm time.
	almHr          uint8 // symphony:export almHr represents the hour value for the alarm time.
}

// NewTOD creates and returns a new instance of the TOD struct with the specified Id initialized.
func NewTOD(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *TOD {
	t := &TOD{
		BaseComponent: component.NewBaseComponent(),
	}
	//t.BaseComponent.Register(factory, parent, "tod", instance, t, references.IdInternalComponent(label, instance, "TOD"))
	t.reflect = NewTODReflect(t, factory, parent, "tod", instance, references.IdInternalComponent(label, instance, "TOD"))
	return t
}

func (m *TOD) Setup() error {
	return nil
}

// Reset reinitializes the TOD registers (01:00:00.0 AM on MOS 6526), alarm registers, and control flags.
func (m *TOD) Reset() {
	m.todHalt = false
	m.tod10ths = 0
	m.todSec = 0
	m.todMin = 0
	m.todHr = 0x01
	m.todShadow10ths = -1
	m.todShadowSec = -1
	m.todShadowMin = -1
	m.alm10ths = 0
	m.almSec = 0
	m.almMin = 0
	m.almHr = 0
}

func (m *TOD) Connect() error {
	return nil
}

func (m *TOD) Internal() bool {
	return true
}

// Emulate handles the emulation process for the TOD, managing operations based on the current TOD state.
func (m *TOD) Emulate() {
	//
}

// EmulationRequired determines if emulation is necessary for the TOD. Always returns false in its current implementation.
func (m *TOD) EmulationRequired() bool {
	return false
}

// Set10ths updates the 10ths component of the time or alarm based on the `alarm` flag and provided `data`.
// If updating the time and TOD is halted, it resets the divider and unhalts TOD.
func (m *TOD) Set10ths(alarm bool, data uint8) {
	d := data & 0x0f
	if alarm {
		m.alm10ths = d
	} else {
		m.tod10ths = d
		if m.todHalt {
			//m.todDivider = 0
			m.todHalt = false
		}
	}
}

// SetSec sets the seconds value for either the TOD clock or the alarm based on the alarm flag.
func (m *TOD) SetSec(alarm bool, data uint8) {
	d := data & 0x7f
	if alarm {
		m.almSec = d
	} else {
		m.todSec = d
	}
}

// SetMin sets the minute value for either the TOD clock or the alarm based on the alarm flag.
func (m *TOD) SetMin(alarm bool, data uint8) {
	d := data & 0x7f
	if alarm {
		m.almMin = d
	} else {
		m.todMin = d
	}
}

// SetHour sets the hour for either the alarm or the time of day based on the `alarm` flag and provided `data` input.
// Replicates the MOS 6526 silicon quirk where writing BCD hour 12 (0x12) inverts the AM/PM bit (bit 7).
func (m *TOD) SetHour(alarm bool, data uint8) {
	d := data & 0x9f
	if (d & 0x1f) == 0x12 {
		d ^= 0x80
	}
	if alarm {
		m.almHr = d
	} else {
		m.todHr = d
		m.todHalt = true
	}
}

// ReadHour retrieves the current hour value from the TOD device and freezes the shadow registers state.
func (m *TOD) ReadHour() uint8 {
	v := m.todHr
	m.freeze()
	return v
}

// ReadMin retrieves the current minute value from the TOD. If a shadow minute is available, it returns the shadow value.
func (m *TOD) ReadMin() uint8 {
	if m.todShadowMin >= 0 {
		return uint8(m.todShadowMin)
	}
	return m.todMin
}

// ReadSec returns the current seconds value from the TOD, checking the shadow register if applicable.
func (m *TOD) ReadSec() uint8 {
	if m.todShadowSec >= 0 {
		return uint8(m.todShadowSec)
	}
	return m.todSec
}

// Read10ths retrieves the current 10ths value from the TOD (Time-of-Day) clock, using the shadow value if available.
func (m *TOD) Read10ths() uint8 {
	var v uint8
	if m.todShadow10ths >= 0 {
		v = uint8(m.todShadow10ths)
	} else {
		v = m.tod10ths
	}
	m.unfreeze()
	return v
}

// freeze copies the current time-of-day values (10ths, seconds, and minutes) into their respective shadow variables.
func (m *TOD) freeze() {
	m.todShadow10ths = int(m.tod10ths)
	m.todShadowSec = int(m.todSec)
	m.todShadowMin = int(m.todMin)
}

// unfreeze clears the shadow registers for tenths, seconds, and minutes, restoring real-time tracking for these values.
func (m *TOD) unfreeze() {
	m.todShadow10ths = -1
	m.todShadowSec = -1
	m.todShadowMin = -1
}

// Update processes the TOD counter, increments time fields, and checks if the alarm matches the current TOD time.
// Returns true if an alarm match occurs, otherwise false.
// The rtc parameter determines the TOD frequency divider (50Hz or 60Hz).
// Automatically handles AM/PM and 24-hour format transitions.
// Resets the divider when time fields are updated.
func (m *TOD) Update() bool {
	if m.todHalt {
		return false
	}
	//if m.todDivider > 0 {
	//	m.todDivider--
	//	return false
	//}
	// Divider (50/60 Hz)
	//if rtc {
	//	m.todDivider = 4
	//} else {
	//	m.todDivider = 5
	//}
	// 1/10 seconds
	m.tod10ths++
	if m.tod10ths > 9 {
		m.tod10ths = 0
		lo := (m.todSec & 0x0f) + 1
		hi := m.todSec >> 4
		if lo > 9 {
			lo = 0
			hi++
		}
		if hi > 5 {
			m.todSec = 0
			lo = (m.todMin & 0x0f) + 1
			hi = m.todMin >> 4
			if lo > 9 {
				lo = 0
				hi++
			}
			if hi > 5 {
				m.todMin = 0
				pm := m.todHr & 0x80
				hr := m.todHr & 0x1f
				lo = (hr & 0x0f) + 1
				hi = (hr >> 4) & 1
				if lo > 9 {
					lo = 0
					hi++
				}
				hr = (hi << 4) | lo
				// On MOS 6526 12-hour BCD clock:
				// 11:59:59.9 -> 12:00:00.0 toggles AM/PM;
				// 12:59:59.9 -> 01:00:00.0 wraps to 01 without toggling AM/PM.
				if hr == 0x12 {
					pm ^= 0x80
				} else if hr > 0x12 {
					hr = 0x01
				}
				m.todHr = pm | hr
			} else {
				m.todMin = (hi << 4) | lo
			}
		} else {
			m.todSec = (hi << 4) | lo
		}
	}
	if m.tod10ths == m.alm10ths && m.todSec == m.almSec && m.todMin == m.almMin && m.todHr == m.almHr {
		return true
	}
	return false
}
