package mos6526

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// TOD represents a Time of Day (TOD) and Alarm functionality with tracking for hours, minutes, seconds, and tenths.
//
// The digits are modelled after the real silicon: each digit is a binary counter compared by
// equality (never "> 9"), so a digit written with a non-BCD value ($A-$F) keeps counting in
// hex until it wraps at its own maximum (VICE testprogs CIA/tod, tod/bcdtest).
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
	todShadowHr    int   // symphony:export todShadowHr holds the shadowed value of the hours register used during freeze operations of the TOD clock.
	alm10ths       uint8 // symphony:export alm10ths represents the tenths of a second value for the alarm time.
	almSec         uint8 // symphony:export almSec represents the seconds value for the alarm time.
	almMin         uint8 // symphony:export almMin represents the minutes value for the alarm time.
	almHr          uint8 // symphony:export almHr represents the hour value for the alarm time.
	alarmMatched   bool  // symphony:export alarmMatched holds the last TOD == ALARM comparator result, used to detect its false -> true edge.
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

// Setup performs any required initialization for the TOD component.
func (m *TOD) Setup() error {
	return nil
}

// Reset reinitializes the TOD registers (01:00:00.0 AM on MOS 6526), alarm registers, and control flags.
// The clock starts halted (the real chip stops counting after writing the hour and restarts on
// a write to 10ths), matching VICE/libsidplayfp power-up state.
func (m *TOD) Reset() {
	m.todHalt = true
	m.tod10ths = 0
	m.todSec = 0
	m.todMin = 0
	m.todHr = 0x01
	m.todShadow10ths = -1
	m.todShadowSec = -1
	m.todShadowMin = -1
	m.todShadowHr = -1
	m.alm10ths = 0
	m.almSec = 0
	m.almMin = 0
	m.almHr = 0
	m.alarmMatched = false
}

// checkAlarmEdge evaluates the combinational TOD == ALARM equality comparator and returns true
// only on a false -> true rising edge (matching MOS 6526 alarm edge-detection on both ticks and writes).
func (m *TOD) checkAlarmEdge() bool {
	eq := m.tod10ths == m.alm10ths && m.todSec == m.almSec && m.todMin == m.almMin && m.todHr == m.almHr
	triggered := !m.alarmMatched && eq
	m.alarmMatched = eq
	return triggered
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
// If updating the time while TOD is halted, it unhalts TOD so the caller can reload its divider.
func (m *TOD) Set10ths(alarm bool, data uint8) {
	d := data & 0x0f
	if alarm {
		m.alm10ths = d
	} else {
		m.tod10ths = d
		m.todHalt = false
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
// Replicates the MOS 6526 silicon quirk where writing hour 12 ($12) as the TIME inverts the
// AM/PM bit (bit 7); the alarm register does NOT flip bit 7 (VICE hour-test.prg).
// Writing the hour stops the TOD clock until 10ths is written again.
func (m *TOD) SetHour(alarm bool, data uint8) {
	d := data & 0x9f
	if !alarm && (d&0x1f) == 0x12 {
		d ^= 0x80
	}
	if alarm {
		m.almHr = d
	} else {
		m.todHr = d
		m.todHalt = true
	}
}

// ReadHour retrieves the hour value from the TOD and latches all TOD registers until 10ths is read.
// While latched, repeated hour reads return the latched value.
func (m *TOD) ReadHour() uint8 {
	if m.todShadowHr >= 0 {
		return uint8(m.todShadowHr)
	}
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
	m.todShadowHr = int(m.todHr)
}

// unfreeze clears the shadow registers for tenths, seconds, and minutes, restoring real-time tracking for these values.
func (m *TOD) unfreeze() {
	m.todShadow10ths = -1
	m.todShadowSec = -1
	m.todShadowMin = -1
	m.todShadowHr = -1
}

// Update processes the TOD counter, increments time fields with equality-comparator carries,
// and checks if the alarm matches the current TOD time.
// Returns true if an alarm match occurs, otherwise false.
// Each digit is a binary counter compared by value (VICE ciacore_inttod), so a non-BCD digit
// written by the CPU ($A-$F) counts on within its bits instead of wrapping at 9.
// Hours run 1-12 with PM (bit 7): reaching 12 flips AM/PM; 12:59:59.9 PM wraps to 01:00:00.0 PM.
func (m *TOD) Update() bool {
	if m.todHalt {
		return false
	}
	// Equality-comparator cascade:
	// each digit is a binary counter compared by value; carries happen when a digit equals its
	// maximum (tenths/sec-low/min-low at 10, sec-high/min-high at 6). Non-BCD digits ($A-$F)
	// count on within their bits until they wrap at their own maximum.
	ts := (m.tod10ths + 1) & 0x0f
	sl := m.todSec & 0x0f
	sh := (m.todSec >> 4) & 0x07
	ml := m.todMin & 0x0f
	mh := (m.todMin >> 4) & 0x07
	hl := m.todHr & 0x0f
	hh := (m.todHr >> 4) & 0x01
	pm := m.todHr & 0x80
	if ts == 10 {
		ts = 0
		sl = (sl + 1) & 0x0f
		if sl == 10 {
			sl = 0
			sh = (sh + 1) & 0x07
			if sh == 6 {
				sh = 0
				ml = (ml + 1) & 0x0f
				if ml == 10 {
					ml = 0
					mh = (mh + 1) & 0x07
					if mh == 6 {
						mh = 0
						if (hh == 1 && hl == 2) || (hh == 0 && hl == 9) {
							// 12:59:59.9 -> 01:00:00.0 (keep PM) or 09:59:59.9 -> 10:00:00.0.
							hl = hh
							hh ^= 1
						} else {
							hl = (hl + 1) & 0x0f
							if hh == 1 && hl == 2 {
								pm ^= 0x80 // 11:59:59.9 -> 12:00:00.0 flips AM/PM.
							}
						}
					}
				}
			}
		}
	}
	m.tod10ths = ts
	m.todSec = sl | sh<<4
	m.todMin = ml | mh<<4
	m.todHr = pm | hh<<4 | hl
	return m.checkAlarmEdge()
}
