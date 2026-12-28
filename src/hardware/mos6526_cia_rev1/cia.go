package mos6526

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	RegisterSize  = 0xf
	RegisterCount = RegisterSize + 1
)

const (
	// Default clock relation between Phi2 and the external TOD input pin; the actual value is
	// board dependent and is set through the todPinCycles property.
	defaultPhi2Hz       = 985_248
	defaultTODPinHz     = 50
	defaultTODPinCycles = defaultPhi2Hz / defaultTODPinHz // 19,705 Phi2 cycles per TOD pin pulse

	// CRA bit 7 selects the CIA's internal TOD prescaler applied to the TOD pin pulses:
	//   - CRA bit 7 = 1 (50 Hz mode): ÷5 prescaler -> 5 pulses per 1/10 s (exact 0.100 s with a 50 Hz TOD pin)
	//   - CRA bit 7 = 0 (60 Hz mode): ÷6 prescaler -> 6 pulses per 1/10 s (exact 0.100 s with a 60 Hz TOD pin)
	todPrescaler50Hz = 5
	todPrescaler60Hz = 6

	// Default Phi2 cycles per 1/10 s TOD tick with the default TOD pin period.
	defaultTODDivider50Hz = defaultTODPinCycles * todPrescaler50Hz // 98,525 (CRA bit 7 = 1)
	defaultTODDivider60Hz = defaultTODPinCycles * todPrescaler60Hz // 118,230 (CRA bit 7 = 0)
)

// IRQUnderflowTimerA represents the IRQ flag for underflow on Timer A.
// IRQUnderflowTimerB represents the IRQ flag for underflow on Timer B.
// IRQTODAlarmEqual represents the IRQ flag for Time-of-Day alarm match.
// IRQSDRFullOrEmpty represents the IRQ flag for SDR full or empty condition.
// IRQFlagPin represents the IRQ flag for the external flag pin.
// IRQOccurred represents the IRQ flag indicating an interrupt has occurred.
const (
	IRQUnderflowTimerA = 0x1
	IRQUnderflowTimerB = 0x2
	IRQTODAlarmEqual   = 0x4
	IRQSDRFullOrEmpty  = 0x8
	IRQFlagPin         = 0x10
	IRQOccurred        = 0x80
)

//https://web.archive.org/web/20181126000922if_/http://archive.6502.org/datasheets/mos_6526_cia_recreated.pdf
//https://emudev.de/q00-c64/cias-timers-keyboard-and-more/

// CIA represents the Complex Interface Adapter, a chip used for I/O operations and timers.
type CIA struct {
	*component.BaseComponent
	reflect               *CIAReflect
	tod                   *TOD
	timerA                *Timer
	timerB                *Timer
	shiftRegister         *ShiftRegister
	reads                 [RegisterCount]func() uint8
	writes                [RegisterCount]func(uint8)
	prA                   uint8 // symphony:export prA represents the current state of the port A register for the CIA component.
	prB                   uint8 // symphony:export prB represents the current state of the port B register for the CIA component.
	ddrA                  uint8 // symphony:export ddrA represents the Code Direction Register for port A, used to configure input/output direction of each bit.
	ddrB                  uint8 // symphony:export ddrB represents the Code Direction Register for Port B, used to configure input/output for the CIA port B pins.
	sdr                   uint8 // symphony:export sdr holds the contents of the Serial Code Register (SDR), used for serial communication operations in the CIA chip.
	icr                   uint8 // symphony:export icr holds the Interrupt Control Register value, managing interrupt flags and statuses for the CIA component.
	irqMask               uint8 // symphony:export irqMask defines the interrupt control mask used to enable or disable specific interrupt sources within the CIA.
	timerAIrqCycle        bool  // symphony:export timerAIrqCycle indicates whether an interrupt request should be triggered in the next cycle for Timer A.
	timerBIrqCycle        bool  // symphony:export timerBIrqCycle indicates if Timer B's interrupt request will be triggered in the next emulation cycle.
	icrIrqCycle           bool  // symphony:export icrIrqCycle indicates an ICR mask write enabled a pending source: /IRQ asserts in the next emulation cycle.
	todClockDivider       int   // symphony:export todClockDivider determines the number of cycles before updating the internal Time of Day (TOD) clock.
	todPinCycles          int   // symphony:export todPinCycles is the number of Phi2 cycles between two pulses on the external TOD input pin (board dependent).
	cntPinLevel           bool  // symphony:export cntPinLevel holds the current level of the CNT pin (true = high), used to detect rising edges.
	flagPinLevel          bool  // symphony:export flagPinLevel holds the current level of the active-low /FLAG input pin (true = high), used to detect falling edges.
	label                 string
	socketReadPortA       func(uint8, uint8, uint8, uint8) uint8
	socketReadPortB       func(uint8, uint8, uint8, uint8) uint8
	socketSignalPRA       func(uint8)
	socketSignalPRB       func(uint8)
	socketSignalDDRA      func(uint8)
	socketSignalDDRB      func(uint8)
	socketSignalCNT       func(bool)
	socketIRQTrigger      func()
	socketIRQClearTrigger func()
}

// NewCIA creates and initializes a new instance of CIA, registering it with the provided factory, parent, and instance Id.
func NewCIA(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *CIA {
	m := &CIA{
		BaseComponent: component.NewBaseComponent(),
		tod:           nil,
		timerA:        nil,
		timerB:        nil,
		todPinCycles:  defaultTODPinCycles,
		label:         label,
	}
	m.BaseComponent.Register(factory, parent, Identifier(), instance, m, references.IdIMos6526(m, label, instance))
	m.reflect = NewCIAReflect(m)
	return m
}

// Setup initializes the CIA component, creating TOD and Timer instances, binding timer underflow signals, and setting the socket.
func (m *CIA) Setup() error {
	m.tod = NewTOD(m, m.GetFactory(), m.label, 0)
	m.timerA = NewTimer(m, m.GetFactory(), m.label, 0)
	m.timerA.UnderflowSignal().Bind(m.timerAUnderflowSlot)
	m.timerB = NewTimer(m, m.GetFactory(), m.label, 1)
	m.timerB.UnderflowSignal().Bind(m.timerBUnderflowSlot)
	m.shiftRegister = NewShiftRegister(m, m.GetFactory(), m.label, 0)
	return nil
}

func (m *CIA) Bind(socket references.IMos6526Socket) error {
	//m.socketSignalSP = socket.SignalSP
	//m.socketReadSP = socket.ReadSP
	m.socketReadPortA = socket.ReadPortA
	m.socketReadPortB = socket.ReadPortB
	m.socketSignalPRA = socket.SignalPRA
	m.socketSignalPRB = socket.SignalPRB
	m.socketSignalDDRA = socket.SignalDDRA
	m.socketSignalDDRB = socket.SignalDDRB
	m.socketSignalCNT = socket.SignalCNT
	m.socketIRQTrigger = socket.IRQTrigger
	m.socketIRQClearTrigger = socket.IRQClearTrigger

	m.shiftRegister.Initialize(socket.ReadSP, socket.SignalSP)
	m.reads = m.createReadRegister()
	m.writes = m.createWriteRegister()
	return nil
}

// Connect establishes the necessary connections for the CIA component and prepares it for operation.
func (m *CIA) Connect() error {
	return nil
}

// Internal returns a fixed boolean value, used as a placeholder or representation of internal state.
func (m *CIA) Internal() bool {
	return false
}

// Emulate performs one emulation cycle, updating internal state, timers, and their interactions without triggering IRQs.
//
//go:nosplit
func (m *CIA) Emulate() {
	if m.timerAIrqCycle {
		m.timerAIrqCycle = false //next cycle trigger
		m.irqTrigger()
	}
	if m.timerBIrqCycle {
		m.timerBIrqCycle = false //next cycle trigger
		m.irqTrigger()
	}
	if m.icrIrqCycle {
		m.icrIrqCycle = false //next cycle trigger
		m.irqTrigger()
	}
	//m.timerAIrqCycle = false
	//m.timerBIrqCycle = false
	m.timerA.Emulate()
	m.timerB.SetUnderflowIn(m.timerA.GetUnderflowOut())
	m.timerB.Emulate()

	m.todClockDivider--
	if m.todClockDivider <= 0 {
		m.todClockDivider = m.currentTODDivider()
		if m.tod.Update() {
			m.icr |= IRQTODAlarmEqual
			m.irqTrigger()
		}
	}
}

// currentTODDivider returns the Phi2 cycle period per 1/10s TOD tick: the TOD pin period multiplied by
// the internal prescaler selected by CRA bit 7 (÷5 in 50 Hz mode, ÷6 in 60 Hz mode).
func (m *CIA) currentTODDivider() int {
	if m.timerA != nil && m.timerA.GetRTC() {
		return m.todPinCycles * todPrescaler50Hz
	}
	return m.todPinCycles * todPrescaler60Hz
}

// EmulationRequired returns true indicating that emulation is necessary for this CIA instance.
func (m *CIA) EmulationRequired() bool {
	return true
}

// timerAUnderflowSlot handles the underflow event of Timer A by clocking SDR output (when in SP output mode)
// and scheduling the 1-cycle delayed Timer A underflow IRQ.
func (m *CIA) timerAUnderflowSlot() {
	if (m.timerA.ReadCR() & crBitSPMode) != 0 {
		// In SP output mode, active shift transmissions toggle CNT low on odd underflows
		// and high on even underflows, propagating CNT internally to Timer B and externally to the socket.
		if active, cntLevel, byteDone := m.shiftRegister.StepOutputOnTimerA(); active {
			rising := !m.cntPinLevel && cntLevel
			m.cntPinLevel = cntLevel
			m.timerA.SetCNTLevel(cntLevel)
			m.timerB.SetCNTLevel(cntLevel)
			if rising {
				m.timerB.SetCNTPulse()
			}
			m.socketSignalCNT(cntLevel)
			if byteDone {
				m.icr |= IRQSDRFullOrEmpty
				m.irqTrigger()
			}
		}
	}
	m.timerAIrqCycle = true
	m.icr |= IRQUnderflowTimerA
}

// timerBUnderflowSlot handles the underflow event for Timer B, sets the IRQ flag, and triggers an interrupt request.
func (m *CIA) timerBUnderflowSlot() {
	m.timerBIrqCycle = true
	m.icr |= IRQUnderflowTimerB
}

// Reset reinitializes the internal state of the CIA by resetting all registers, timers, and the time of day (TOD) clock.
func (m *CIA) Reset() {
	m.prA = 0
	m.prB = 0
	m.ddrA = 0
	m.ddrB = 0
	m.sdr = 0
	m.icr = 0
	m.irqMask = 0
	m.timerAIrqCycle = false
	m.timerBIrqCycle = false
	m.icrIrqCycle = false
	m.cntPinLevel = true
	m.flagPinLevel = true
	m.timerA.Reset()
	m.timerB.Reset()
	m.timerA.SetCNTLevel(true)
	m.timerB.SetCNTLevel(true)
	m.tod.Reset()
	if m.shiftRegister != nil {
		m.shiftRegister.Reset()
	}
	m.todClockDivider = m.currentTODDivider()
}

// ReadPRA returns the current value of the port A register (PRA) of the CIA.
func (m *CIA) ReadPRA() uint8 {
	return m.prA
}

// ReadPRB returns the current value of the port B register (PRB) of the CIA.
func (m *CIA) ReadPRB() uint8 {
	return m.prB
}

// ReadDDRA reads the value of the Code Direction Register A (DDRA), which determines input/output configuration for port A.
func (m *CIA) ReadDDRA() uint8 {
	return m.ddrA
}

// ReadDDRB reads and returns the current value of the data direction register B (DDRB) in the CIA.
func (m *CIA) ReadDDRB() uint8 {
	return m.ddrB
}

// ReadSDR retrieves and returns the current value of the sdr field from the CIA instance.
func (m *CIA) ReadSDR() uint8 {
	return m.sdr
}

// ReadRegister reads the value of the specified register from the CIA based on the provided address.
func (m *CIA) ReadRegister(addr uint16) uint8 {
	reg := uint8(addr & 0x0f) // Cast to uint8 ensures range [0,15], compiler can prove < RegisterCount
	return m.reads[reg]()
}

// WriteRegister writes data to the specified address within the CIA, updating registers or triggering system operations.
func (m *CIA) WriteRegister(addr uint16, data uint8) {
	reg := uint8(addr & 0x0f) // Cast to uint8 ensures range [0,15], compiler can prove < RegisterCount
	m.writes[reg](data)
}

// WriteCNTLevel sets the CNT pin state for both timers and triggers a CNT rising-edge pulse on false -> true transitions.
func (m *CIA) WriteCNTLevel(level bool) {
	rising := !m.cntPinLevel && level
	m.cntPinLevel = level
	m.timerA.SetCNTLevel(level)
	m.timerB.SetCNTLevel(level)
	if rising {
		m.WriteCNTPulse()
	}
}

// WriteCNTPulse delivers a positive edge on the CNT line to Timer A, Timer B, and (in serial input mode) the SDR shift register.
func (m *CIA) WriteCNTPulse() {
	m.timerA.SetCNTPulse()
	m.timerB.SetCNTPulse()
	if (m.timerA.ReadCR() & crBitSPMode) == 0 {
		if data, done := m.shiftRegister.StepInputOnCNTRising(); done {
			m.sdr = data
			m.icr |= IRQSDRFullOrEmpty
			m.irqTrigger()
		}
	}
}

// SetFlagPin sets the external active-low /FLAG input pin level; a falling edge (true -> false) latches ICR bit 4.
func (m *CIA) SetFlagPin(level bool) {
	falling := m.flagPinLevel && !level
	m.flagPinLevel = level
	if falling {
		m.TriggerFlag()
	}
}

// TriggerFlag latches a /FLAG pin interrupt event (ICR bit 4) and evaluates IRQ assertion.
func (m *CIA) TriggerFlag() {
	m.icr |= IRQFlagPin
	m.irqTrigger()
}

// irqTrigger checks active interrupts against the current IRQ mask and triggers an IRQ if conditions are met.
func (m *CIA) irqTrigger() {
	mask := m.irqMask & 0x1f
	if (m.icr & mask) != 0 {
		m.icr |= IRQOccurred
		m.socketIRQTrigger()
	}
}

// irqUpdateMask updates the interrupt mask based on the provided data byte.
// Bits [0..4] determine the mask, and bit 7 specifies whether to set or clear the mask bits.
func (m *CIA) irqUpdateMask(data uint8) {
	//Bit 0: 1 = Interrupt release through timer A underflow
	//Bit 1: 1 = Interrupt release through timer B underflow
	//Bit 2: 1 = Interrupt release if clock=alarm
	//Bit 3: 1 = Interrupt release if a complete byte has been received/sent.
	//Bit 4: 1 = Interrupt release if a positive slope occurs at the FLAG-Pin.
	//Bit 5..6: unused
	//Bit 7: source bit.
	//     0 = set bits 0..4 are clearing the according mask bit.
	//     1 = set bits 0..4 are setting the according mask bit.
	//If all 5 bits [0..4] are cleared, there will be no change to the mask.
	if bits := data & 0x1f; bits != 0 {
		//Bit 7: source bit.
		// 1 = set bits 0..4 are setting the according mask bit.
		// 0 = set bits 0..4 are clearing the according mask bit.
		if (data & 0x80) != 0 {
			//set bits 0..4 are setting the according mask bit.
			m.irqMask |= bits //data & 0x7f
		} else {
			//set bits 0..4 are clearing the according mask bit.
			m.irqMask &= ^bits //^data
		}
	}
}

// ReadPortA reads the current state of port A by considering its data direction and peripheral registers.
func (m *CIA) ReadPortA() uint8 {
	return m.socketReadPortA(m.prA, m.prB, m.ddrA, m.ddrB)
}

// ReadPortB reads and returns the current value of Port B, including modifications based on timers with PB output enabled.
func (m *CIA) ReadPortB() uint8 {
	ret := m.socketReadPortB(m.prA, m.prB, m.ddrA, m.ddrB)
	// TA/TB output to PB enabled
	if m.timerA.HasPBOn() {
		if m.timerA.ToggleModeApply(m.timerA.GetUnderflowOut()) {
			ret |= 0x40
		} else {
			ret &= 0xbf
		}
	}
	if m.timerB.HasPBOn() {
		if m.timerB.ToggleModeApply(m.timerB.GetUnderflowOut()) {
			ret |= 0x80
		} else {
			ret &= 0x7f
		}
	}
	return ret
}

// ReadICR reads the current ICR value, resets pending flags (including in-flight 1-cycle timer IRQ triggers), and clears /IRQ.
func (m *CIA) ReadICR() uint8 {
	icr := m.icr
	m.icr = 0
	m.timerAIrqCycle = false
	m.timerBIrqCycle = false
	m.icrIrqCycle = false
	if icr != 0 {
		m.socketIRQClearTrigger()
	}
	return icr
}

// WritePRA writes the given data to the prA register and triggers the socketSignalPRA with the updated value.
func (m *CIA) WritePRA(data uint8) {
	m.prA = data
	m.socketSignalPRA(m.prA)
}

// WritePRB sets the prB field to the provided data value and triggers socketSignalPRB with the updated prB value.
func (m *CIA) WritePRB(data uint8) {
	m.prB = data
	m.socketSignalPRB(m.prB)
}

// WriteDDRA updates the data direction register A and triggers the associated socket signal with the new value.
func (m *CIA) WriteDDRA(data uint8) {
	m.ddrA = data
	m.socketSignalDDRA(m.ddrA)
}

// WriteDDRB writes an 8-bit data value to the DDRB register and triggers the socketSignalDDRB function with the updated value.
func (m *CIA) WriteDDRB(data uint8) {
	m.ddrB = data
	m.socketSignalDDRB(m.ddrB)
}

// WriteSDR writes an 8-bit value to the SDR (Serial Data Register). In output mode the byte is queued
// or starts shifting; in input mode the write only updates the register (no transmission is started).
func (m *CIA) WriteSDR(data uint8) {
	m.sdr = data
	spOut := (m.timerA.ReadCR()&crBitSPMode) != 0 || (m.timerA.crNewPending && (m.timerA.crNew&crBitSPMode) != 0)
	if spOut {
		m.shiftRegister.QueueOutput(data, spOut)
	}
}

// WriteICR writes the given data to the Interrupt Control Register (ICR) mask. If the new mask enables
// an already pending source, /IRQ asserts one cycle later (same 1-cycle delay as the timer IRQs).
func (m *CIA) WriteICR(data uint8) {
	m.irqUpdateMask(data)
	if (m.icr & m.irqMask & 0x1f) != 0 {
		m.icrIrqCycle = true
	}
}

// WriteControlRegisterTimerA sets the control register for Timer A with the given data and determines the counting mode.
func (m *CIA) WriteControlRegisterTimerA(data uint8) {
	//00 = Timer counts system cycles
	//01 = Timer counts positive slope at CNT-pin
	countMode := uint8(0)
	if (data & crBitInMode) != 0 {
		countMode = 1
	}
	wasSPOut := (m.timerA.ReadCR() & crBitSPMode) != 0
	wasRTC := m.timerA.GetRTC()
	m.timerA.SetControlRegister(data, countMode)
	if (data & crBitSPMode) != 0 {
		m.shiftRegister.EnsureOutputStarted()
	} else if wasSPOut && !m.cntPinLevel {
		// Releasing SP output mode restores the pulled-up CNT line to high.
		m.cntPinLevel = true
		m.timerA.SetCNTLevel(true)
		m.timerB.SetCNTLevel(true)
		m.socketSignalCNT(true)
	}
	nowRTC := (data & crBitTODIn) != 0
	if nowRTC != wasRTC {
		if divider50Hz := m.todPinCycles * todPrescaler50Hz; nowRTC && m.todClockDivider > divider50Hz {
			m.todClockDivider = divider50Hz
		}
	}
}

// WriteControlRegisterTimerB sets the control register for timer B based on the provided data and count mode settings.
func (m *CIA) WriteControlRegisterTimerB(data uint8) {
	//00 = Timer counts System cycle
	//01 = Timer counts positive slope on CNT-pin
	//10 = Timer counts underflow of timer A
	//11 = Timer counts underflow of timer A if the CNT-pin is high
	//crBitInMode | crBitSPMode
	countMode := (data >> 5) & 0x3
	m.timerB.SetControlRegister(data, countMode)
}

// checkTODAlarmOnWrite raises IRQTODAlarmEqual if a register write caused TOD == ALARM to transition false -> true.
func (m *CIA) checkTODAlarmOnWrite() {
	if m.tod.checkAlarmEdge() {
		m.icr |= IRQTODAlarmEqual
		m.irqTrigger()
	}
}

// WriteTOD10ths writes the 10ths component of the Time-of-Day (TOD) clock using the provided data.
func (m *CIA) WriteTOD10ths(data uint8) {
	wasHalted := m.tod.todHalt
	alarm := m.timerB.GetRTC()
	m.tod.Set10ths(alarm, data)
	if !alarm && wasHalted && !m.tod.todHalt {
		m.todClockDivider = m.currentTODDivider()
	}
	m.checkTODAlarmOnWrite()
}

// WriteTODSec sets the seconds value of the Time of Day (TOD) clock using the provided data parameter.
func (m *CIA) WriteTODSec(data uint8) {
	m.tod.SetSec(m.timerB.GetRTC(), data)
	m.checkTODAlarmOnWrite()
}

// WriteTODMin updates the minute value of the TOD clock using the provided data and RTC configuration.
func (m *CIA) WriteTODMin(data uint8) {
	m.tod.SetMin(m.timerB.GetRTC(), data)
	m.checkTODAlarmOnWrite()
}

// WriteTODHour updates the TOD hour value using the provided data and the RTC configuration from Timer B.
func (m *CIA) WriteTODHour(data uint8) {
	m.tod.SetHour(m.timerB.GetRTC(), data)
	m.checkTODAlarmOnWrite()
}

// createReadRegister initializes and returns an array of functions to read various registers of the CIA chip.
func (m *CIA) createReadRegister() [RegisterCount]func() uint8 {
	var reads [RegisterCount]func() uint8
	reads[0x00] = m.ReadPortA
	reads[0x01] = m.ReadPortB
	reads[0x02] = m.ReadDDRA
	reads[0x03] = m.ReadDDRB
	reads[0x04] = m.timerA.ReadTimerLow
	reads[0x05] = m.timerA.ReadTimerHigh
	reads[0x06] = m.timerB.ReadTimerLow
	reads[0x07] = m.timerB.ReadTimerHigh
	reads[0x08] = m.tod.Read10ths
	reads[0x09] = m.tod.ReadSec
	reads[0x0a] = m.tod.ReadMin
	reads[0x0b] = m.tod.ReadHour
	reads[0x0c] = m.ReadSDR
	reads[0x0d] = m.ReadICR
	reads[0x0e] = m.timerA.ReadCR
	reads[0x0f] = m.timerB.ReadCR
	return reads
}

// createWriteRegister initializes an array of functions to handle writing to specific VIA registers.
func (m *CIA) createWriteRegister() [RegisterCount]func(uint8) {
	var writes [RegisterCount]func(uint8)
	writes[0x00] = m.WritePRA
	writes[0x01] = m.WritePRB
	writes[0x02] = m.WriteDDRA
	writes[0x03] = m.WriteDDRB
	writes[0x04] = m.timerA.WriteTimerLow
	writes[0x05] = m.timerA.WriteTimerHigh
	writes[0x06] = m.timerB.WriteTimerLow
	writes[0x07] = m.timerB.WriteTimerHigh
	writes[0x08] = m.WriteTOD10ths
	writes[0x09] = m.WriteTODSec
	writes[0x0a] = m.WriteTODMin
	writes[0x0b] = m.WriteTODHour
	writes[0x0c] = m.WriteSDR
	writes[0x0d] = m.WriteICR
	writes[0x0e] = m.WriteControlRegisterTimerA
	writes[0x0f] = m.WriteControlRegisterTimerB
	return writes
}
