package mos6522

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	bit0 = 0x01
	bit1 = 0x02
	bit2 = 0x04
	bit3 = 0x08
	bit4 = 0x10
	bit5 = 0x20
	bit6 = 0x40
	bit7 = 0x80
)

// IFR / IER interrupt source bitmasks.
const (
	ifrCA2  = bit0 // 0x01: CA2 active edge
	ifrCA1  = bit1 // 0x02: CA1 active edge
	ifrSR   = bit2 // 0x04: Shift Register 8 bits completed
	ifrCB2  = bit3 // 0x08: CB2 active edge
	ifrCB1  = bit4 // 0x10: CB1 active edge
	ifrT2   = bit5 // 0x20: Timer 2 one-shot underflow
	ifrT1   = bit6 // 0x40: Timer 1 underflow
	ifrIRQ  = bit7 // 0x80: Any enabled interrupt active ((IFR & IER & 0x7F) != 0)
	ifrMask = 0x7f
)

// ACR configuration bitmasks.
const (
	acrPALatch     = bit0 // 0x01: Port A input latching enable (on CA1 active edge)
	acrPBLatch     = bit1 // 0x02: Port B input latching enable (on CB1 active edge)
	acrT2PulsePB6  = bit5 // 0x20: Timer 2 counts negative pulses on PB6 (0 = timed interrupt on Phi2)
	acrT1FreeRun   = bit6 // 0x40: Timer 1 continuous free-running mode (0 = one-shot)
	acrT1PB7Enable = bit7 // 0x80: Timer 1 output on PB7 enable
)

const (
	RegisterSize  = 0xf
	RegisterCount = RegisterSize + 1
)

// VIA emulates the MOS 6522 Versatile Interface Adapter at Phi2 cycle accuracy.
type VIA struct {
	*component.BaseComponent
	timer1                *Timer
	timer2                *Timer
	shiftRegister         *ShiftRegister
	reflect               *VIAReflect
	socketReadPortA       func() uint8
	socketReadPortB       func() uint8
	socketReadPB6         func() bool
	socketReadCA1         func() bool
	socketReadCA2         func() bool
	socketWriteCA2        func(bool)
	socketReadCB1         func() bool
	socketWriteCB1        func(bool)
	socketReadCB2         func() bool
	socketWriteCB2        func(bool)
	socketSignalPRA       func(uint8)
	socketSignalPRB       func(uint8)
	socketSignalDDRA      func(uint8)
	socketSignalDDRB      func(uint8)
	socketSignalPCR       func(uint8)
	socketIRQTrigger      func()
	socketIRQClearTrigger func()
	reads                 [RegisterCount]func() uint8
	writes                [RegisterCount]func(uint8)
	pra                   uint8 // symphony:export pra represents Output Register A (ORA) driving Port A pins configured as outputs.
	ddra                  uint8 // symphony:export ddra represents Data Direction Register A configuring Port A pins (0=input, 1=output).
	prb                   uint8 // symphony:export prb represents Output Register B (ORB) driving Port B pins configured as outputs.
	ddrb                  uint8 // symphony:export ddrb represents Data Direction Register B configuring Port B pins (0=input, 1=output).
	iraLatch              uint8 // symphony:export iraLatch holds the 8-bit Port A input latch captured on an active CA1 transition.
	irbLatch              uint8 // symphony:export irbLatch holds the 8-bit Port B input latch captured on an active CB1 transition.
	acr                   uint8 // symphony:export acr represents the Auxiliary Control Register configuring latching, SR, T2, and T1 modes.
	pcr                   uint8 // symphony:export pcr represents the Peripheral Control Register configuring CA1, CA2, CB1, and CB2 lines.
	ifr                   uint8 // symphony:export ifr holds bits 0..6 of the Interrupt Flag Register (bit 7 is derived dynamically).
	ier                   uint8 // symphony:export ier holds bits 0..6 of the Interrupt Enable Register.
	irqAsserted           bool  // symphony:export irqAsserted tracks whether the open-drain /IRQ output is currently asserted low.
	t1PB7                 bool  // symphony:export t1PB7 holds Timer 1's internal PB7 flip-flop output state (driven onto PB7 when ACR[7]=1).
	lastCA1               bool  // symphony:export lastCA1 indicates the previous Phi2 cycle level of CA1.
	lastCA2               bool  // symphony:export lastCA2 indicates the previous Phi2 cycle level of CA2.
	ca2Out                bool  // symphony:export ca2Out holds the current CA2 output latch level when PCR[3]=1.
	ca2PulsePending       bool  // symphony:export ca2PulsePending reports whether a CA2 pulse is pending.
	lastCB1               bool  // symphony:export lastCB1 indicates the previous Phi2 cycle level of CB1.
	lastCB2               bool  // symphony:export lastCB2 indicates the previous Phi2 cycle level of CB2.
	cb2Out                bool  // symphony:export cb2Out holds the current CB2 output latch level when PCR[7]=1 and SR is disabled.
	cb2PulsePending       bool  // symphony:export cb2PulsePending reports whether a CB2 pulse is pending.
	lastPB6               bool  // symphony:export lastPB6 indicates the previous Phi2 cycle level of PB6.
}

// NewVIA initializes and registers a new MOS 6522 VIA component and its internal Timer 1, Timer 2, and ShiftRegister subcomponents.
func NewVIA(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *VIA {
	v := &VIA{
		BaseComponent: component.NewBaseComponent(),
		t1PB7:         true,
		ca2Out:        true,
		cb2Out:        true,
	}
	v.BaseComponent.Register(factory, parent, Identifier(), instance, v, references.IdIMos6522(v, label, instance))
	v.reflect = NewVIAReflect(v)
	v.timer1 = NewTimer(v, v.GetFactory(), label, 0)
	v.timer2 = NewTimer(v, v.GetFactory(), label, 1)
	v.shiftRegister = NewShiftRegister(v, v.GetFactory(), label, 0)
	return v
}

// Setup prepares the VIA component for operation.
func (v *VIA) Setup() error {
	return nil
}

// Bind connects the VIA to its board socket and initializes register handlers and pin state trackers.
func (v *VIA) Bind(socket references.IMos6522Socket) error {
	v.socketIRQTrigger = socket.IRQTrigger
	v.socketIRQClearTrigger = socket.IRQClearTrigger
	v.socketReadPortA = socket.ReadPortA
	v.socketReadPortB = socket.ReadPortB
	v.socketReadPB6 = socket.ReadPB6
	v.socketReadCA1 = socket.ReadCA1
	v.socketReadCA2 = socket.ReadCA2
	v.socketWriteCA2 = socket.WriteCA2
	v.socketReadCB1 = socket.ReadCB1
	v.socketWriteCB1 = socket.WriteCB1
	v.socketReadCB2 = socket.ReadCB2
	v.socketWriteCB2 = socket.WriteCB2
	v.socketSignalPRA = socket.SignalPRA
	v.socketSignalPRB = socket.SignalPRB
	v.socketSignalDDRA = socket.SignalDDRA
	v.socketSignalDDRB = socket.SignalDDRB
	v.socketSignalPCR = socket.SignalPCR
	v.shiftRegister.Initialize(socket.ReadCB2, socket.WriteCB2, socket.WriteCB1)
	v.reads = v.createReadRegister()
	v.writes = v.createWriteRegister()
	v.sampleControlPinLevels()
	return nil
}

// Connect establishes runtime connections for the VIA component.
func (v *VIA) Connect() error {
	return nil
}

// Internal reports that VIA is a top-level board chip.
func (v *VIA) Internal() bool {
	return false
}

func (v *VIA) sampleControlPinLevels() {
	if v.socketReadCA1 != nil {
		v.lastCA1 = v.socketReadCA1()
	} else {
		v.lastCA1 = false
	}
	if v.socketReadCA2 != nil {
		v.lastCA2 = v.socketReadCA2()
	} else {
		v.lastCA2 = false
	}
	if v.socketReadCB1 != nil {
		v.lastCB1 = v.socketReadCB1()
	} else {
		v.lastCB1 = false
	}
	if v.socketReadCB2 != nil {
		v.lastCB2 = v.socketReadCB2()
	} else {
		v.lastCB2 = false
	}
	if v.socketReadPB6 != nil {
		v.lastPB6 = v.socketReadPB6()
	} else {
		v.lastPB6 = false
	}
}

// Reset restores all internal registers, timers, shift register, control outputs, and /IRQ line
// to their hardware reset state and synchronizes every external pin/register signal with the socket.
func (v *VIA) Reset() {
	v.pra = 0
	v.ddra = 0
	v.prb = 0
	v.ddrb = 0
	v.iraLatch = 0
	v.irbLatch = 0
	v.acr = 0
	v.pcr = 0
	v.ifr = 0
	v.ier = 0
	v.t1PB7 = true
	v.ca2Out = true
	v.cb2Out = true
	v.ca2PulsePending = false
	v.cb2PulsePending = false
	v.irqAsserted = false

	v.timer1.Reset()
	v.timer2.Reset()
	// ShiftRegister.Reset() also releases CB1 and CB2 high via socket callbacks.
	v.shiftRegister.Reset()

	// Synchronize all external socket lines with the post-reset high-impedance / cleared state.
	if v.socketSignalDDRA != nil {
		v.socketSignalDDRA(0)
	}
	if v.socketSignalPRA != nil {
		v.socketSignalPRA(0)
	}
	if v.socketSignalDDRB != nil {
		v.socketSignalDDRB(0)
	}
	if v.socketSignalPRB != nil {
		v.socketSignalPRB(0)
	}
	if v.socketSignalPCR != nil {
		v.socketSignalPCR(0)
	}
	if v.socketWriteCA2 != nil {
		v.socketWriteCA2(true)
	}
	if v.socketIRQClearTrigger != nil {
		v.socketIRQClearTrigger()
	}

	// Sample external input pins after releasing all outputs so edge detectors start in sync.
	v.sampleControlPinLevels()
	v.iraLatch = v.readPortAPins()
	v.irbLatch = v.readExternalPortB()
}

// setIFR sets one or more interrupt flags in IFR (bits 0..6) and re-evaluates the /IRQ output line.
//
//go:nosplit
func (v *VIA) setIFR(mask uint8) {
	v.ifr |= mask & ifrMask
	v.updateIRQ()
}

// clearIFR clears one or more interrupt flags in IFR (bits 0..6) and re-evaluates the /IRQ output line.
//
//go:nosplit
func (v *VIA) clearIFR(mask uint8) {
	v.ifr &^= mask & ifrMask
	v.updateIRQ()
}

// updateIRQ centrally computes /IRQ = ((IFR & IER & 0x7F) != 0) and notifies the socket on transitions.
//
//go:nosplit
func (v *VIA) updateIRQ() {
	active := (v.ifr & v.ier & ifrMask) != 0
	if active == v.irqAsserted {
		return
	}
	v.irqAsserted = active
	if active {
		if v.socketIRQTrigger != nil {
			v.socketIRQTrigger()
		}
	} else {
		if v.socketIRQClearTrigger != nil {
			v.socketIRQClearTrigger()
		}
	}
}

// effectivePRBOutput returns ORB combined with Timer 1's PB7 output flip-flop when ACR[7]=1.
//
//go:nosplit
func (v *VIA) effectivePRBOutput() uint8 {
	out := v.prb
	if (v.acr & acrT1PB7Enable) != 0 {
		if v.t1PB7 {
			out |= bit7
		} else {
			out &^= bit7
		}
	}
	return out
}

//go:nosplit
func (v *VIA) signalEffectivePRB() {
	if v.socketSignalPRB != nil {
		v.socketSignalPRB(v.effectivePRBOutput())
	}
}

// ReadByte reads a byte from VIA register addr & 0x0F.
func (v *VIA) ReadByte(addr uint16) uint8 {
	reg := addr & RegisterSize
	return v.reads[reg]()
}

// WriteByte writes a byte to VIA register addr & 0x0F.
func (v *VIA) WriteByte(addr uint16, data uint8) {
	reg := addr & RegisterSize
	v.writes[reg](data)
}

// Emulate executes a single Phi2 cycle of the MOS 6522 VIA:
//  1. Control lines & port input latches (CA1, CA2, CB1, CB2, 1-cycle pulses)
//  2. Timer 1 (Phi2 clock, one-shot / free-running reload, PB7 output flip-flop, IFR[6])
//  3. Timer 2 (Phi2 or negative-edge PB6 clock, one-shot IFR[5], 8-bit T2L-L reload in SR T2 modes)
//  4. Shift Register & internal CB1 serial clock generator across all 8 ACR modes
//
//go:nosplit
func (v *VIA) Emulate() {
	extCB1Rising := v.stepControlLines()
	// Always sample PB6 every Phi2 cycle when bound so switching ACR[5] from Phi2 to PB6 mode never sees stale lastPB6 state.
	pb6Falling := false
	if v.socketReadPB6 != nil {
		currentPB6 := v.socketReadPB6()
		pb6Falling = v.lastPB6 && !currentPB6
		v.lastPB6 = currentPB6
	}
	// Timer 2 clock selection: Phi2 (ACR[5]=0) or falling edge on PB6 (ACR[5]=1).
	t2ClockPulse := (v.acr&acrT2PulsePB6) == 0 || pb6Falling
	v.timer2.SetClockPulse(t2ClockPulse)
	v.timer1.Emulate()
	v.timer2.Emulate()
	// Timer 1 underflow handling.
	if v.timer1.Underflow() {
		freeRun := (v.acr & acrT1FreeRun) != 0
		shouldFire := freeRun || v.timer1.Armed()
		v.timer1.SetArmed(freeRun)
		if freeRun {
			v.timer1.Load()
		}
		if shouldFire {
			if freeRun {
				v.t1PB7 = !v.t1PB7
			} else {
				v.t1PB7 = true
			}
			if (v.acr & acrT1PB7Enable) != 0 {
				v.signalEffectivePRB()
			}
			v.setIFR(ifrT1)
		}
	}
	// Timer 2 16-bit one-shot underflow handling (fires once per T2C-H write).
	if v.timer2.Underflow() && v.timer2.Armed() {
		v.timer2.SetArmed(false)
		v.setIFR(ifrT2)
	}
	// Shift Register & T2 8-bit low-byte rate generator.
	srMode := v.srMode()
	t2LowTick := false
	if IsT2ClockMode(srMode) && v.timer2.LowUnderflow() {
		t2LowTick = true
		v.timer2.LoadLow()
	}
	if srMode != srModeDisabled {
		if v.shiftRegister.Step(srMode, t2LowTick, extCB1Rising) {
			v.setIFR(ifrSR)
		}
	}
}

// EmulationRequired reports that VIA requires per-Phi2-cycle stepping.
func (v *VIA) EmulationRequired() bool {
	return true
}

// createWriteRegister builds the 16 register write handlers ($00..$0F).
func (v *VIA) createWriteRegister() [RegisterCount]func(uint8) {
	var writes [RegisterCount]func(uint8)
	// $00 ORB: updates Output Register B, clears CB1/CB2 flags, and triggers CB2 handshake/pulse output.
	writes[0x0] = v.WriteORB
	// $01 ORA (with handshake): updates Output Register A, clears CA1/CA2 flags, and triggers CA2 handshake/pulse output.
	writes[0x1] = v.WriteORA
	// $02 DDRB: updates Data Direction Register B.
	writes[0x2] = v.WriteDDRB
	// $03 DDRA: updates Data Direction Register A.
	writes[0x3] = v.WriteDDRA
	// $04 T1C-L: writes T1 low-order latch only (no counter load, no IFR change).
	writes[0x4] = v.timer1.SetLatchLow
	// $05 T1C-H: writes T1 high-order latch, loads T1 counter, arms T1, drives PB7 low (when ACR[7]=1), and clears IFR[6].
	writes[0x5] = v.WriteT1CounterHigh
	// $06 T1L-L: writes T1 low-order latch only.
	writes[0x6] = v.timer1.SetLatchLow
	// $07 T1L-H: writes T1 high-order latch AND clears T1 interrupt flag (IFR bit 6) without reloading T1 counter.
	writes[0x7] = v.WriteT1LowHigh
	// $08 T2L-L: writes T2 8-bit low-order latch only.
	writes[0x8] = v.timer2.SetLatchLow
	// $09 T2C-H: loads T2 counter with (data << 8) | T2L-L, arms T2 one-shot interrupt, and clears IFR[5].
	writes[0x9] = v.WriteT2CounterHigh
	// $0A SR: writes Shift Register, clears IFR[2], and triggers/arms shifting when ACR[4:2] != 0.
	writes[0xa] = v.WriteSR
	// $0B ACR: updates Auxiliary Control Register (latching, SR mode, T2 clock, T1 mode & PB7 output enable).
	writes[0xb] = v.WriteACR
	// $0C PCR: updates Peripheral Control Register and drives CA2/CB2 output modes.
	writes[0xc] = v.WritePCR
	// $0D IFR: writing 1s to bits 0..6 clears the corresponding interrupt flags and re-evaluates /IRQ.
	writes[0xd] = v.WriteIFR
	// $0E IER: bit 7 = 1 enables selected bits 0..6; bit 7 = 0 disables selected bits 0..6; re-evaluates /IRQ.
	writes[0xe] = v.WriteIER
	// $0F ORA_NH (no handshake): updates Output Register A without clearing CA1/CA2 flags or pulsing CA2.
	writes[0xf] = v.WriteORANH
	return writes
}

// createReadRegister builds the 16 register read handlers ($00..$0F).
func (v *VIA) createReadRegister() [RegisterCount]func() uint8 {
	var reads [RegisterCount]func() uint8
	// $00 IRB: reads ORB for output pins, latched/live pins for input pins (plus T1 PB7 if ACR[7]=1), and clears CB1/CB2 flags.
	reads[0x0] = v.ReadORB
	// $01 IRA (with handshake): reads latched/live Port A pads, then clears CA1/CA2 flags and triggers CA2 handshake/pulse.
	reads[0x1] = v.ReadPortAPads
	reads[0x2] = v.ReadDDRB
	reads[0x3] = v.ReadDDRA
	// $04 T1C-L: clears T1 interrupt flag (IFR[6]), updates /IRQ, and returns T1 low-order counter.
	reads[0x4] = v.ReadT1CounterLow
	reads[0x5] = v.timer1.CounterHigh
	reads[0x6] = v.timer1.LatchLow
	reads[0x7] = v.timer1.LatchHigh
	// $08 T2C-L: clears T2 interrupt flag (IFR[5]), updates /IRQ, and returns T2 low-order counter.
	reads[0x8] = v.ReadT2CounterLow
	reads[0x9] = v.timer2.CounterHigh
	// $0A SR: clears SR interrupt flag (IFR[2]), updates /IRQ, triggers shifting when ACR[4:2] != 0, and returns SR.
	reads[0xa] = v.ReadSR
	reads[0xb] = v.ReadACR
	reads[0xc] = v.ReadPCR
	// $0D IFR: bit 7 is 1 iff ((IFR & IER & 0x7F) != 0).
	reads[0xd] = v.ReadIFF
	// $0E IER: bit 7 always reads as 1 on MOS 6522.
	reads[0xe] = v.ReadIER
	// $0F IRA_NH (no handshake): reads latched/live Port A pads without clearing CA1/CA2 flags or pulsing CA2.
	reads[0xf] = v.ReadPortAValue
	return reads
}

// ReadORB $00 IRB: reads ORB for output pins, latched/live pins for input pins (plus T1 PB7 if ACR[7]=1), and clears CB1/CB2 flags.
func (v *VIA) ReadORB() uint8 {
	val := v.readPortBValue()
	v.onPortBHandshakeAccess(false)
	return val
}

// ReadPortAPads $01 IRA (with handshake): reads latched/live Port A pads, then clears CA1/CA2 flags and triggers CA2 handshake/pulse.
func (v *VIA) ReadPortAPads() uint8 {
	val := v.ReadPortAValue()
	v.onPortAHandshakeAccess()
	return val
}

// ReadDDRA returns Data Direction Register A (DDRA).
func (v *VIA) ReadDDRA() uint8 {
	return v.ddra
}

// ReadDDRB returns Data Direction Register B (DDRB).
func (v *VIA) ReadDDRB() uint8 {
	return v.ddrb
}

// ReadPRA returns Output Register A (ORA).
func (v *VIA) ReadPRA() uint8 {
	return v.pra
}

// ReadPRB returns Output Register B (ORB).
func (v *VIA) ReadPRB() uint8 {
	return v.prb
}

// ReadACR returns the Auxiliary Control Register (ACR).
func (v *VIA) ReadACR() uint8 {
	return v.acr
}

// ReadPCR returns the Peripheral Control Register (PCR).
func (v *VIA) ReadPCR() uint8 {
	return v.pcr
}

// ReadT1CounterLow $04 T1C-L: clears T1 interrupt flag (IFR[6]), updates /IRQ, and returns T1 low-order counter.
func (v *VIA) ReadT1CounterLow() uint8 {
	v.clearIFR(ifrT1)
	return v.timer1.CounterLow()
}

// ReadT2CounterLow $08 T2C-L: clears T2 interrupt flag (IFR[5]), updates /IRQ, and returns T2 low-order counter.
func (v *VIA) ReadT2CounterLow() uint8 {
	v.clearIFR(ifrT2)
	return v.timer2.CounterLow()
}

// ReadSR $0A SR: clears SR interrupt flag (IFR[2]), updates /IRQ, triggers shifting when ACR[4:2] != 0, and returns SR.
func (v *VIA) ReadSR() uint8 {
	val := v.shiftRegister.Get()
	v.clearIFR(ifrSR)
	v.shiftRegister.Trigger(v.srMode())
	return val
}

// ReadIFF $0D IFR: bit 7 is 1 iff ((IFR & IER & 0x7F) != 0).
func (v *VIA) ReadIFF() uint8 {
	flags := v.ifr & ifrMask
	if (flags & v.ier) != 0 {
		return flags | ifrIRQ
	}
	return flags
}

// ReadIER $0E IER: bit 7 always reads as 1 on MOS 6522.
func (v *VIA) ReadIER() uint8 {
	return (v.ier & ifrMask) | bit7
}

// WriteORB $00 ORB: updates Output Register B, clears CB1/CB2 flags, and triggers CB2 handshake/pulse output.
func (v *VIA) WriteORB(data uint8) {
	v.prb = data
	v.signalEffectivePRB()
	v.onPortBHandshakeAccess(true)
}

// WriteORA $01 ORA (with handshake): updates Output Register A, clears CA1/CA2 flags, and triggers CA2 handshake/pulse output.
func (v *VIA) WriteORA(data uint8) {
	v.pra = data
	if v.socketSignalPRA != nil {
		v.socketSignalPRA(v.pra)
	}
	v.onPortAHandshakeAccess()
}

// WriteDDRB $02 DDRB: updates Data Direction Register B.
func (v *VIA) WriteDDRB(data uint8) {
	v.ddrb = data
	if v.socketSignalDDRB != nil {
		v.socketSignalDDRB(v.ddrb)
	}
}

// WriteDDRA $03 DDRA: updates Data Direction Register A.
func (v *VIA) WriteDDRA(data uint8) {
	v.ddra = data
	if v.socketSignalDDRA != nil {
		v.socketSignalDDRA(v.ddra)
	}
}

// WriteT1CounterHigh $05 T1C-H: writes T1 high-order latch, loads T1 counter, arms T1, drives PB7 low (when ACR[7]=1), and clears IFR[6].
func (v *VIA) WriteT1CounterHigh(data uint8) {
	v.timer1.SetLatchHigh(data)
	v.timer1.Load()
	v.timer1.Arm()
	prevPB7 := v.t1PB7
	v.t1PB7 = false
	if (v.acr&acrT1PB7Enable) != 0 && prevPB7 {
		v.signalEffectivePRB()
	}
	v.clearIFR(ifrT1)
}

// WriteT1LowHigh $07 T1L-H: writes T1 high-order latch AND clears T1 interrupt flag (IFR bit 6) without reloading T1 counter.
func (v *VIA) WriteT1LowHigh(data uint8) {
	v.timer1.SetLatchHigh(data)
	v.clearIFR(ifrT1)
}

// WriteT2CounterHigh $09 T2C-H: loads T2 counter with (data << 8) | T2L-L, arms T2 one-shot interrupt, and clears IFR[5].
func (v *VIA) WriteT2CounterHigh(data uint8) {
	v.timer2.SetLatchHigh(data)
	v.timer2.Load()
	v.timer2.Arm()
	v.clearIFR(ifrT2)
}

// WriteSR $0A SR: writes Shift Register, clears IFR[2], and triggers/arms shifting when ACR[4:2] != 0.
func (v *VIA) WriteSR(data uint8) {
	v.shiftRegister.Set(data)
	v.clearIFR(ifrSR)
	v.shiftRegister.Trigger(v.srMode())
}

// WriteIFR $0D IFR: writing 1s to bits 0..6 clears the corresponding interrupt flags and re-evaluates /IRQ.
func (v *VIA) WriteIFR(data uint8) {
	v.clearIFR(data)
}

// WriteIER $0E IER: bit 7 = 1 enables selected bits 0..6; bit 7 = 0 disables selected bits 0..6; re-evaluates /IRQ.
func (v *VIA) WriteIER(data uint8) {
	if (data & bit7) != 0 {
		v.ier |= data & ifrMask
	} else {
		v.ier &^= data & ifrMask
	}
	v.updateIRQ()
}

// WriteORANH $0F ORA_NH (no handshake): updates Output Register A without clearing CA1/CA2 flags or pulsing CA2.
func (v *VIA) WriteORANH(data uint8) {
	v.pra = data
	if v.socketSignalPRA != nil {
		v.socketSignalPRA(v.pra)
	}
}

// WriteACR $0B ACR: updates Auxiliary Control Register (latching, SR mode, T2 clock, T1 mode & PB7 output enable).
func (v *VIA) WriteACR(data uint8) {
	oldACR := v.acr
	oldSRMode := (oldACR >> 2) & 0x07
	v.acr = data
	newSRMode := v.srMode()
	if oldSRMode != newSRMode {
		wasInternalCB1 := IsInternalClockMode(oldSRMode)
		nowInternalCB1 := IsInternalClockMode(newSRMode)
		v.shiftRegister.OnModeChange(oldSRMode, newSRMode)
		if wasInternalCB1 && !nowInternalCB1 {
			// Re-synchronize the external CB1 edge detector immediately after releasing internal CB1 drive.
			if v.socketReadCB1 != nil {
				v.lastCB1 = v.socketReadCB1()
			} else {
				v.lastCB1 = true
			}
		}
		if oldSRMode != srModeDisabled && newSRMode == srModeDisabled {
			v.applyPCRControlOutputs(v.ca2Mode(), v.cb2Mode(), true)
		}
	}
	if (oldACR & acrT1PB7Enable) != (data & acrT1PB7Enable) {
		v.signalEffectivePRB()
	}
}

// WritePCR $0C PCR: updates Peripheral Control Register and drives CA2/CB2 output modes.
func (v *VIA) WritePCR(data uint8) {
	prevCA2Mode := v.ca2Mode()
	prevCB2Mode := v.cb2Mode()
	v.pcr = data
	if v.socketSignalPCR != nil {
		v.socketSignalPCR(v.pcr)
	}
	v.applyPCRControlOutputs(prevCA2Mode, prevCB2Mode, false)
}
