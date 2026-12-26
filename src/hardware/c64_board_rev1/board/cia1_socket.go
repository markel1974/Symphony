package board

import (
	"github.com/markel1974/symphony/src/common/bits"
	"github.com/markel1974/symphony/src/references"
)

// defaultLPState represents the default state value for Launchpad.
// defaultJoyState represents the default joystick state value.
// defaultKeyState represents the default keyboard state value.
const (
	// defaultLPState is the level of the VIC-side light pen input while the
	// CIA1 PB4 line is idle (high): the VIC trigger is scheduled only while
	// the physical line is low, so the idle level pushed to the VIC is 0
	// (VICE: vicii_set_light_pen(mclk, !(m & 0x10))).
	defaultLPState  = 0x00
	defaultJoyState = 0xff
	defaultKeyState = 0xff
)

const (
	// keyHoldFrames is the number of VBlank frames an injected key press is held
	// down before its matching release is applied. The C64 KERNAL samples the
	// keyboard matrix once per frame from its IRQ handler; a press and release pair
	// pushed back-to-back (e.g. by KeyboardSetCommand) would otherwise be consumed
	// within a single poll and never observed as pressed. Holding each press for
	// several frames guarantees the KERNAL sees it.
	keyHoldFrames = 6

	// typeReleaseGapFrames is the number of VBlank frames to wait after releasing
	// a key before typing the next one. Without this gap, the release and the next
	// press would happen in the same frame, and the KERNAL would only see the final
	// state (pressed), missing the falling edge. This is critical for consecutive
	// identical characters (e.g. "HELLO" -> the two L's).
	typeReleaseGapFrames = 2
)

// CIA1SocketConnection is an interface for handling external interactions like IRQ triggers for CIA-1 components.
// IRQTrigger simulates an Interrupt Request (IRQ) activation for the given event identifier.
// IRQClearTrigger simulates clearing an IRQ activation for the provided event identifier.
type CIA1SocketConnection interface {
	IRQTrigger(d uint32)
	IRQClearTrigger(d uint32)
}

// CIA1Socket represents a connector for CIA-1 chip emulation, managing keyboard, joystick, and external connections.
// IMos6526 interface provides the core logic for the connected CIA chip functionality.
// IC64Keyboard interface is used to handle input and state changes from a keyboard.
// IC64Joystick interface specifies methods to interact with joystick devices (one or more).
// ICIA1SocketConnections interface provides external event interactions like IRQ and light pen triggers.
// intrId is used to track the IRQ identification bit for events.
// prevLPState represents the prior state of the light pen (LP) input signal.
// keyMatrix is a direct lookup table representing the state of the keyboard matrix.
// revMatrix is the reversed lookup table to assist with keyboard matrix computation.
// joy1State and joy2State track the current states of two connected joysticks.
// mouseMode tracks whether the CD4066 (U28) analog multiplexer switches are closed,
// routing the joystick POT lines to the SID POTX/POTY inputs for Commodore mouse support.
type CIA1Socket struct {
	references.IMos6526
	label                     string
	parent                    references.IComponent
	component                 references.IComponent
	vicRef                    references.IMos6569
	keysRef                   references.IC64Keyboard
	joy1Ref                   references.IC64Joystick
	joy2Ref                   references.IC64Joystick
	intrId                    uint32  //
	prevLPState               uint8   // Previous state of LP line (bit 4)
	keyMatrix                 []uint8 // keyboard matrix [0: down, 1: up]
	revMatrix                 []uint8 // Reversed keyboard matrix
	joy1State                 uint8   // Joystick 1
	joy2State                 uint8   // Joystick 2
	mouseMode                 bool    // CD4066 (U28) analog switch state: true = closed (mouse mode)
	hwId                      string
	typeHoldFrames            uint32 // frames remaining to hold the currently-typed command key (0 = idle)
	typeHoldValue             uint32 // raw event value of the key currently being held
	typeGapFrames             uint32 // frames remaining for the release gap before typing the next key
	selfReadDDRB              func() uint8
	selfReadPRB               func() uint8
	selfReadPRA               func() uint8
	selfReadDDRA              func() uint8
	connectionIRQTrigger      func(uint32)
	connectionIRQClearTrigger func(uint32)
	keysReset                 func()
	joy1Reset                 func()
	joy2Reset                 func()
	joy1Poll                  func() (uint8, bool)
	joy2Poll                  func() (uint8, bool)
	keysPoll                  func() (uint32, bool)
	keysPollCommand           func() (uint32, bool)
	vicSetLightPen            func(level uint8)
}

// NewCIA1Socket creates and initializes a new instance of CIA1Socket with default state and properties.
func NewCIA1Socket(parent references.IComponent, label string, connection CIA1SocketConnection) *CIA1Socket {
	c := &CIA1Socket{
		parent:                    parent,
		label:                     label,
		connectionIRQTrigger:      connection.IRQTrigger,
		connectionIRQClearTrigger: connection.IRQClearTrigger,
		IMos6526:                  nil,
		vicRef:                    nil,
		keysRef:                   nil,
		joy1Ref:                   nil,
		joy2Ref:                   nil,
		intrId:                    intrIrqCia1Bit,
		prevLPState:               0,
		keyMatrix:                 make([]uint8, 8),
		revMatrix:                 make([]uint8, 8),
		joy1State:                 defaultJoyState,
		joy2State:                 defaultJoyState,
	}
	c.hwId = references.IdIMos6526(c.IMos6526, c.label, 0)
	return c
}

func (w *CIA1Socket) HardwareId() string {
	return w.hwId
}

// Wire initializes the CIA1Socket with the provided CIA instance, connections, keyboard, and joystick references.
// It sets up the CIA via the Bind method and returns any errors encountered during initialization.
func (w *CIA1Socket) Wire() error {
	var err error
	w.component = w.parent.GetChildByHardwareId(w.HardwareId())
	if w.IMos6526, err = references.ComponentToIMos6526(w.component); err != nil {
		return err
	}
	idVIC := references.IdIMos6569(w.vicRef, w.label, 0)
	if w.vicRef, err = references.ComponentToIMos6569(w.parent.GetChildByHardwareId(idVIC)); err != nil {
		return err
	}
	idKeys := references.IdIC64Keyboard(w.keysRef, w.label, 0)
	if w.keysRef, err = references.ComponentToIC64Keyboard(w.parent.GetChildByHardwareId(idKeys)); err != nil {
		return err
	}
	idJoy1 := references.IdIC64Joystick(w.joy1Ref, w.label, 0)
	if w.joy1Ref, err = references.ComponentToIC64Joystick(w.parent.GetChildByHardwareId(idJoy1)); err != nil {
		return err
	}
	idJoy2 := references.IdIC64Joystick(w.joy1Ref, w.label, 1)
	if w.joy2Ref, err = references.ComponentToIC64Joystick(w.parent.GetChildByHardwareId(idJoy2)); err != nil {
		return err
	}
	if err = w.IMos6526.Bind(w); err != nil {
		return err
	}
	w.selfReadDDRB = w.ReadDDRB
	w.selfReadPRB = w.ReadPRB
	w.selfReadPRA = w.ReadPRA
	w.selfReadDDRA = w.ReadDDRA
	w.keysReset = w.keysRef.Reset
	w.joy1Reset = w.joy1Ref.Reset
	w.joy2Reset = w.joy2Ref.Reset
	w.joy1Poll = w.joy1Ref.Poll
	w.joy2Poll = w.joy2Ref.Poll
	w.keysPoll = w.keysRef.Poll
	w.keysPollCommand = w.keysRef.PollCommand
	w.vicSetLightPen = w.vicRef.SetLightPen
	return nil
}

// Reset resets the internal state of the CIA1Socket and its connected components to their default values.
func (w *CIA1Socket) Reset() {
	w.keysReset()
	w.joy1Reset()
	w.joy2Reset()
	w.IMos6526.Reset()
	w.vicSetLightPen(0)
	for idx := range w.keyMatrix {
		w.keyMatrix[idx] = defaultKeyState
	}
	for idx := range w.revMatrix {
		w.revMatrix[idx] = defaultKeyState
	}
	w.joy1State = defaultJoyState
	w.joy2State = defaultJoyState
	w.prevLPState = 0
	w.mouseMode = false
	w.typeHoldFrames = 0
	w.typeHoldValue = 0
	w.typeGapFrames = 0
}

// ReadPortA reads data from port A by combining the given parameters with internal joystick states and matrices.
func (w *CIA1Socket) ReadPortA(prA uint8, prB uint8, ddrA uint8, ddrB uint8) uint8 {
	w.pollJoy2()
	w.pollKeyboard()
	ret := prA | ^ddrA
	tst := (prB | ^ddrB) & w.joy1State
	for idx, bit := range bits.Uint8s {
		if (tst & bit) == 0 {
			ret &= w.revMatrix[idx]
		}
	}
	return ret & w.joy2State
}

// ReadPortB reads the state of Port B by combining the active bits of DDRB and PRB with the joystick and key matrix states.
func (w *CIA1Socket) ReadPortB(prA uint8, prB uint8, ddrA uint8, ddrB uint8) uint8 {
	w.pollJoy1()
	w.pollKeyboard()
	ret := ^ddrB
	tst := (prA | ^ddrA) & w.joy2State
	for idx, bit := range bits.Uint8s {
		if (tst & bit) == 0 {
			ret &= w.keyMatrix[idx]
		}
	}
	return (ret | (prB & ddrB)) & w.joy1State
}

// SignalPRA handles data writing to port A based on the current state and provided parameters.
// It also re-evaluates the CD4066 (U28) multiplexer state: when PRA bits 6 and 7 are
// both high (and DDRA bits 6-7 are outputs), the analog switches close and the
// joystick POT lines are routed to the SID POTX/POTY inputs for mouse support.
func (w *CIA1Socket) SignalPRA(prA uint8) {
	w.updateMouseMode(prA)
}

// SignalDDRA updates the Code Direction Register A (DDRA) with the provided parameters.
// It also re-evaluates the CD4066 (U28) multiplexer state: the switches close only
// when DDRA bits 6-7 are outputs (set) and PRA bits 6-7 are high.
func (w *CIA1Socket) SignalDDRA(ddrA uint8) {
	prA := w.selfReadPRA()
	w.updateMouseMode2(prA, ddrA)
}

// updateMouseMode recomputes the CD4066 switch state from the current PRA value
// and the current DDRB (read via selfReadDDRA). Called from SignalPRA.
func (w *CIA1Socket) updateMouseMode(prA uint8) {
	ddrA := w.selfReadDDRA()
	w.updateMouseMode2(prA, ddrA)
}

// updateMouseMode2 recomputes the CD4066 switch state from explicit PRA and DDRA values.
// The CD4066 analog switches (U28) close when both PA6 and PA7 are configured as outputs
// (DDRA bits 6-7 = 1) and driven high (PRA bits 6-7 = 1). When closed, the joystick
// POTX/POTY lines are disconnected from the SID and the Commodore mouse takes over.
func (w *CIA1Socket) updateMouseMode2(prA uint8, ddrA uint8) {
	w.mouseMode = (prA&0xc0) == 0xc0 && (ddrA&0xc0) == 0xc0
}

// MouseModeActive returns true when the CD4066 (U28) analog multiplexer switches
// are closed (PA6 and PA7 both driven high as outputs), indicating that the
// Commodore mouse is connected and should control the SID POTX/POTY inputs.
func (w *CIA1Socket) MouseModeActive() bool {
	return w.mouseMode
}

// SignalPRB handles writing to port B by updating the light pen state based on the given port and data direction registers.
func (w *CIA1Socket) SignalPRB(prB uint8) {
	ddrB := w.selfReadDDRB()
	w.updateLightPen(prB, ddrB)
}

// SignalDDRB handles updates to the DDRB register and triggers updates to the light pen based on the PRB and DDRB values.
func (w *CIA1Socket) SignalDDRB(ddrB uint8) {
	prB := w.selfReadPRB()
	w.updateLightPen(prB, ddrB)
}

// ReadSP reads the state of the SP (Serial Port) line and returns its boolean value.
func (w *CIA1Socket) ReadSP() bool {
	return false
}

// SignalSP sets the level of the SP (Serial Port) line, typically for signaling or data output purposes.
func (w *CIA1Socket) SignalSP( /*level*/ _ bool) {
}

// SignalCNT signals the level of the CNT pin on the socket. In SP output mode
// (CRA bit 6) the chip drives the pin as a shift clock; on the C64 the CIA-1
// CNT pin is unconnected, so no external action is taken (fidelity only).
func (w *CIA1Socket) SignalCNT( /*level*/ _ bool) {
}

// IRQTrigger triggers an interrupt request (IRQ) using the associated interrupt Id managed by the connection interface.
func (w *CIA1Socket) IRQTrigger() {
	w.connectionIRQTrigger(w.intrId)
}

// IRQClearTrigger clears the interrupt request associated with the socket by invoking the IRQClearTrigger method on connections.
func (w *CIA1Socket) IRQClearTrigger() {
	w.connectionIRQClearTrigger(w.intrId)
}

// updateLightPen checks the state of the light pen line and updates the VIC
// input pin level when the state has changed. Like VICE's
// cia1_internal_lightpen_check() (c64cia1.c) the level pushed to the VIC is
// the inverse of the physical PB4 line: the VIC trigger is scheduled while the
// pin is physically low. VICE uses state != 0 to mean "pin is low/active".
func (w *CIA1Socket) updateLightPen(prB uint8, ddrB uint8) {
	// Physical PB4: 0 = pin low (active), 1 = pin high (idle; DDRB=0 input bits are pulled high).
	// Extract bit 4 and invert it: 0 (low) -> 1 (active), 1 (high) -> 0 (idle).
	pin := (((prB | ^ddrB) & w.joy1State) >> 4) & 0x01
	level := pin ^ 0x01
	if level != w.prevLPState {
		w.vicSetLightPen(level)
	}
	w.prevLPState = level
}

// pollJoy1 polls the state of the first joystick and updates its internal state if a valid response is received.
func (w *CIA1Socket) pollJoy1() {
	if joy1State, ok := w.joy1Poll(); ok {
		w.joy1State = joy1State
	}
}

// pollJoy2 polls the state of the second joystick and updates its internal state if a valid response is received.
func (w *CIA1Socket) pollJoy2() {
	if joy2State, ok := w.joy2Poll(); ok {
		w.joy2State = joy2State
	}
}

// pollKeyboard drains the physical keyboard FIFO and applies events directly to
// the key matrices (original behavior: press and release are applied as they
// arrive, so held keys and typing speed are unaffected). Injected command
// events (SetCommand) are kept in a separate queue and typed sequentially by
// VBlank (see typeNextKey), with each press held for keyHoldFrames frames so
// the C64 KERNAL keyboard scan — which samples the matrix once per frame — can
// observe it.
func (w *CIA1Socket) pollKeyboard() {
	for {
		v, ok := w.keysPoll()
		if !ok {
			break
		}
		w.applyKeyMatrix(v)
	}
}

// applyKeyMatrix applies a single key event (press or release) to the key and
// reverse matrices. shifted indicates whether the shift key modifier is part of
// the event. keyM and revM are the matrix coordinates (must be < 8).
func (w *CIA1Socket) applyKeyMatrix(v uint32) {
	pressed := (v & 0x20000) != 0
	shifted := (v & 0x10000) != 0
	keyM := uint8(v & 0xff)
	revM := uint8((v >> 8) & 0xff)
	if keyM >= 8 || revM >= 8 {
		return
	}
	if pressed {
		if shifted {
			w.keyMatrix[6] &= 0xef
			w.revMatrix[4] &= 0xbf
		}
		w.keyMatrix[keyM] &= ^(1 << revM)
		w.revMatrix[revM] &= ^(1 << keyM)
	} else {
		if shifted {
			w.keyMatrix[6] |= 0x10
			w.revMatrix[4] |= 0x40
		}
		w.keyMatrix[keyM] |= 1 << revM
		w.revMatrix[revM] |= 1 << keyM
	}
}

// typeNextKey pulls the next command event from the keyboard's command queue
// and, if it is a press, applies it to the matrix and starts a hold countdown.
// Release events are consumed without being applied here — the actual release
// is applied by typeRelease when the hold expires, so the press is visible
// across multiple frames and multi-character commands are typed sequentially.
func (w *CIA1Socket) typeNextKey() {
	for {
		v, ok := w.keysPollCommand()
		if !ok {
			return
		}
		pressed := (v & 0x20000) != 0
		if pressed {
			// Apply the press and hold it for keyHoldFrames frames.
			w.applyKeyMatrix(v)
			w.typeHoldValue = v
			w.typeHoldFrames = keyHoldFrames
			return
		}
		// A release event with no preceding held press: skip it (shouldn't
		// normally happen, but avoids applying a stray release).
	}
}

// typeRelease applies the deferred release for the currently held key and
// starts a gap before typing the next queued command event. The gap ensures
// the KERNAL sees the falling edge (release) before the rising edge (next press),
// which is critical for consecutive identical characters like "HELLO".
func (w *CIA1Socket) typeRelease() {
	// Clear the pressed bit to build the release event, then apply it.
	release := w.typeHoldValue & ^uint32(0x20000)
	w.applyKeyMatrix(release)
	w.typeHoldValue = 0
	w.typeGapFrames = typeReleaseGapFrames
}

// typeGapDone is called when the release gap expires. It resumes typing the
// next queued command event.
func (w *CIA1Socket) typeGapDone() {
	w.typeNextKey()
}

// CheckLightPen re-samples the light pen input pin from the current PRB/DDRB
// values and pushes the level to the VIC. Re-evaluates the PB4 line every
// master cycle through the keyboard/joystick machine function instead of only
// on CIA register writes. The VIC only sees actual level changes (the delta
// guard lives in updateLightPen).
func (w *CIA1Socket) CheckLightPen() {
	if w.vicSetLightPen == nil {
		return
	}
	w.updateLightPen(w.selfReadPRB(), w.selfReadDDRB())
}

// VBlank is called once per frame by the board's VBlankTrigger. It drives the
// sequential command key-typing state machine: while an injected key is held it
// counts down; when the hold expires it releases the key and waits a gap before
// typing the next queued command event. The gap ensures the KERNAL sees the
// falling edge (release) before the rising edge (next press), which is critical
// for consecutive identical characters. Physical keys are unaffected (applied
// directly in pollKeyboard).
func (w *CIA1Socket) VBlank() {
	if w.typeHoldFrames > 0 {
		w.typeHoldFrames--
		if w.typeHoldFrames == 0 {
			w.typeRelease()
		}
		return
	}
	if w.typeGapFrames > 0 {
		w.typeGapFrames--
		if w.typeGapFrames == 0 {
			w.typeGapDone()
		}
		return
	}
	// Idle: if command events are queued, start typing.
	w.typeNextKey()
}
