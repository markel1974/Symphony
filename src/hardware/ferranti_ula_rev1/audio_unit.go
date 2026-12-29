package ferranti_ula_rev1

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// AudioUnit is the EAR/MIC/TAPE interface block of the chip (pin 28): it
// latches the EAR and MIC levels written to port $FE, receives the tape
// input, computes the EAR feedback read back in bit 6 of port $FE and
// reports the node state on the socket (AudioOut).
//
// On the chip the audio output is a pin level, nothing more: the node
// voltages, the analog response of the speaker network and the resampling
// to the host rate belong to the board audio stage. The unit
// therefore does no per-T-state work: it notifies the socket only when the
// node changes, plus once per frame (Sync) so the analog stage can advance
// time during silence.
type AudioUnit struct {
	*component.BaseComponent
	reflect *AudioUnitReflect
	timing  *TimingUnit
	socket  references.IFerrantiULASocket

	micInput uint8 // symphony:export readonly micInput is the MIC output level (bit 3 of a $FE write; feedback LUT and AudioOut follow it).
	earInput uint8 // symphony:export readonly earInput is the EAR output level (bit 4 of a $FE write; feedback LUT and AudioOut follow it).
	tapeIn   uint8 // symphony:export tapeIn is the tape input level (SetTapeIn).

	// earFeedbackLUT[issue][mic]: bit 6 of port $FE reads. It does not
	// depend on the port high byte, so no 256-entry dimension.
	earFeedbackLUT [3][2]uint8 // symphony:export readonly earFeedbackLUT[issue][mic] is the EAR feedback bit 6 of port $FE reads, derived from the board issue.
	boardIssue     uint8       // symphony:export boardIssue is the board issue: 2, 3 or 4 (port $FE bit 6 EAR source).
}

// NewAudioUnit creates the unit; time stamps come from the timing unit.
func NewAudioUnit(parent references.IComponent, factory references.IComponentFactory, label string, instance int, timing *TimingUnit) *AudioUnit {
	u := &AudioUnit{
		BaseComponent: component.NewBaseComponent(),
		timing:        timing,
		boardIssue:    4,
	}
	u.BaseComponent.Register(factory, parent, "audio", instance, u, references.IdInternalComponent(label, instance, "AudioUnit"))
	u.reflect = NewAudioUnitReflect(u)
	return u
}

// Setup builds the EAR feedback LUT.
func (u *AudioUnit) Setup() error {
	u.rebuildEarFeedback()
	return nil
}

// Connect establishes runtime connections (none: the ULA wires the unit).
func (u *AudioUnit) Connect() error {
	return nil
}

// Internal reports that the unit is an internal block of the ULA.
func (u *AudioUnit) Internal() bool {
	return true
}

// EmulationRequired returns false: the ULA drives the unit every T-state.
func (u *AudioUnit) EmulationRequired() bool {
	return false
}

// Emulate does nothing (see EmulationRequired).
func (u *AudioUnit) Emulate() {
}

// Bind attaches the socket that receives the node state (AudioOut).
func (u *AudioUnit) Bind(socket references.IFerrantiULASocket) {
	u.socket = socket
}

// Reset releases EAR, MIC and the tape input, rebuilds the feedback LUT and
// reports the idle node to the socket.
func (u *AudioUnit) Reset() {
	u.micInput = 0
	u.earInput = 0
	u.tapeIn = 0
	u.rebuildEarFeedback()
	u.notify()
}

// rebuildEarFeedback recomputes the EAR feedback LUT for all board issues
// and mic states:
//
//	Issue 2: EAR bit (6) = ear OR mic OR tapeIn  (design.md §3.1:
//	         (PortFE & 0x18) != 0 in assenza di TAPE_IN)
//	Issue 3/4: EAR bit (6) = ear OR tapeIn  (mic-independent)
func (u *AudioUnit) rebuildEarFeedback() {
	for issue := 0; issue < 3; issue++ {
		for mic := 0; mic < 2; mic++ {
			var earBit uint8
			switch issue {
			case 0: // Issue 2
				if u.earInput == 1 || mic == 1 || u.tapeIn == 1 {
					earBit = 0x40
				}
			default: // Issue 3 / 4
				if u.earInput == 1 || u.tapeIn == 1 {
					earBit = 0x40
				}
			}
			u.earFeedbackLUT[issue][mic] = earBit
		}
	}
}

// SetMicEarIn latches the MIC and EAR output levels from bits 3 and 4 of a
// port $FE write. Every $FE write lands here (border changes too): the
// feedback LUT is rebuilt and the socket notified only when the node
// actually changes.
func (u *AudioUnit) SetMicEarIn(value uint8) {
	mic := (value >> 3) & 1
	ear := (value >> 4) & 1
	if mic == u.micInput && ear == u.earInput {
		return
	}
	u.micInput = mic
	u.earInput = ear
	u.rebuildEarFeedback()
	u.notify()
}

// SetTapeIn sets the tape input level (1 = tape signal present).
func (u *AudioUnit) SetTapeIn(value uint8) {
	tape := value & 1
	if tape == u.tapeIn {
		return
	}
	u.tapeIn = tape
	u.rebuildEarFeedback()
	u.notify()
}

// SetBoardIssue selects the board issue (2, 3 or 4) for the EAR feedback.
func (u *AudioUnit) SetBoardIssue(issue uint8) {
	u.boardIssue = issue
	u.rebuildEarFeedback()
}

// Sync reports the (unchanged) node state at the current T-state; called
// once per frame so the analog stage advances time even without edges.
func (u *AudioUnit) Sync() {
	u.notify()
}

// notify reports the node state at the current absolute T-state.
func (u *AudioUnit) notify() {
	u.socket.AudioOut(u.timing.GetClock(), u.earInput == 1, u.micInput == 1, u.tapeIn == 1)
}

// GetTapeIn returns the current tape input level.
func (u *AudioUnit) GetTapeIn() uint8 {
	return u.tapeIn
}

// GetMicIn returns the current microphone output level.
func (u *AudioUnit) GetMicIn() uint8 {
	return u.micInput
}

// GetEarFeedback returns the precomputed EAR feedback bit (bit 6) for the
// current board issue and mic output.
func (u *AudioUnit) GetEarFeedback() uint8 {
	// LUT index: issue 2 -> 0, issue 3 -> 1, issue 4 -> 2 (clamped).
	issueIdx := u.boardIssue
	if issueIdx < 2 {
		issueIdx = 2
	} else if issueIdx > 4 {
		issueIdx = 4
	}
	return u.earFeedbackLUT[issueIdx-2][u.micInput]
}
