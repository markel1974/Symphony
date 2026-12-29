package ferranti_ula_rev1

import "github.com/markel1974/symphony/src/references"

// Decimator constants for the exact 3.5 MHz -> 44.1 kHz conversion:
// per T-state the phase accumulator gains 44100; when it reaches 3500000
// one sample is emitted and the threshold is subtracted. 3500000/44100 =
// 79.365... T-states per sample, so the mean output rate is exactly
// 44100 Hz with zero numeric drift (integer-only).
const (
	audioPhaseInc = 44100
	audioPhaseMax = 3500000
)

// AudioUnit manages beeper audio state, tape and port input levels, EAR feedback, and sample rendering.
type AudioUnit struct {
	player references.IAudioRender

	micInput uint8 // microphone input level (bit 3 of $FE write)
	earInput uint8 // ear input level (bit 4 of $FE write)
	tapeIn   uint8 // tape input level (SetTapeIn)

	// audioLevel is the analog level of the 1-bit beeper DAC for the
	// current (ear, mic, tapeIn), precomputed on every input change so the
	// per-T-state accumulator does no arithmetic on it (design.md §5.5).
	audioLevel float32
	// audioAcc accumulates the decimated fractional residue.
	audioAcc   float32
	audioCount int
	// audioPhaseAcc is the integer phase accumulator driving the exact
	// 3.5 MHz -> 44.1 kHz decimation (see AccumulateAudio).
	audioPhaseAcc uint32
	// audioBuffer holds up to one output chunk (882 samples = 20 ms @44.1k).
	audioBuffer [882]float32
	audioFill   int

	// earFeedbackLUT[issue][mic]: bit 6 of port $FE reads. It does not
	// depend on the port high byte, so no 256-entry dimension.
	earFeedbackLUT [3][2]uint8

	boardIssue uint8 // 2, 3 or 4 (port $1F bit 6 EAR source)
}

// NewAudioUnit creates an AudioUnit that writes rendered audio to the provided player.
func NewAudioUnit(player references.IAudioRender) *AudioUnit {
	return &AudioUnit{
		player:     player,
		boardIssue: 4,
	}
}

func (u *AudioUnit) Setup() error {
	u.rebuildEarFeedback()
	return nil
}

// Reset clears audio inputs, rebuilds feedback and DAC state, and clears pending audio accumulation.
func (u *AudioUnit) Reset() {
	u.micInput = 0
	u.earInput = 0
	u.tapeIn = 0
	u.rebuildEarFeedback()
	u.updateAudioLevel()
	u.audioAcc = 0
	u.audioCount = 0
	u.audioPhaseAcc = 0
	u.audioFill = 0
}

// RebuildEarFeedback recomputes the EAR feedback LUT for all board
// issues, ports and mic states:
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

// SetMicEarIn updates microphone and EAR input levels from bits 3 and 4 of value,
// rebuilds the EAR feedback LUT (Issue 2 depends on earInput), and refreshes the audio DAC.
func (u *AudioUnit) SetMicEarIn(value uint8) {
	u.micInput = (value >> 3) & 1
	u.earInput = (value >> 4) & 1
	u.rebuildEarFeedback()
	u.updateAudioLevel()
}

// SetTapeIn sets the tape input level (logical level: 1 = tape signal present).
func (u *AudioUnit) SetTapeIn(value uint8) {
	u.tapeIn = value & 1
	u.rebuildEarFeedback()
	u.updateAudioLevel()
}

func (u *AudioUnit) SetBoardIssue(issue uint8) {
	u.boardIssue = issue
	u.rebuildEarFeedback()
}

// GetTapeIn returns the current tape input level.
func (u *AudioUnit) GetTapeIn() uint8 {
	return u.tapeIn
}

// GetMicIn returns the current microphone input level.
func (u *AudioUnit) GetMicIn() uint8 {
	return u.micInput
}

// GetEarFeedback returns the precomputed EAR feedback bit (bit 6) for the
// board issue index (0 = Issue 2, 1 = Issue 3, 2 = Issue 4) and the current
// mic input.
func (u *AudioUnit) GetEarFeedback() uint8 {
	// EAR feedback in bit 6 (board issue dependent, LUT-driven).
	// LUT index: issue 2 -> 0, issue 3 -> 1, issue 4 -> 2 (clamped).
	issueIdx := u.boardIssue
	if issueIdx < 2 {
		issueIdx = 2
	} else if issueIdx > 4 {
		issueIdx = 4
	}
	return u.earFeedbackLUT[issueIdx-2][u.micInput]
}

// updateAudioLevel recomputes the DAC level from (ear, mic, tapeIn):
// 4-level mapping (design.md §4.7): ear +0.33, mic +0.33, tape +0.34.
func (u *AudioUnit) updateAudioLevel() {
	var level float32
	if u.earInput == 1 {
		level += 0.33
	}
	if u.micInput == 1 {
		level += 0.33
	}
	if u.tapeIn == 1 {
		level += 0.34
	}
	u.audioLevel = level
}

// AccumulateAudio performs the decimation of the T-rate square wave into
// 44.1 kHz samples (box-averaging). Every 882 samples (20 ms) a chunk is
// pushed to IAudioRender.Write.
//
// The 3.5 MHz / 44.1 kHz ratio is ~79.365, not an integer. We use an
// integer phase accumulator: +44100 per T-state, and on reaching 3500000 a
// sample is emitted and 3500000 is subtracted. This yields an exact mean
// frequency (79 or 80 T-states per sample in the correct ratio) with no
// floating-point drift.
func (u *AudioUnit) AccumulateAudio() {
	u.audioAcc += u.audioLevel
	u.audioCount++
	// Integer phase accumulation: the sample window ends when the phase reaches 3500000 (79.365... T-states of the 3.5 MHz clock).
	u.audioPhaseAcc += audioPhaseInc
	if u.audioPhaseAcc >= audioPhaseMax {
		u.audioPhaseAcc -= audioPhaseMax
		u.audioBuffer[u.audioFill] = u.audioAcc / float32(u.audioCount)
		u.audioFill++
		u.audioAcc = 0
		u.audioCount = 0
		if u.audioFill >= 882 {
			u.flushAudio()
		}
	}
}

// FlushAudio pushes the accumulated audio chunk to the renderer.
func (u *AudioUnit) flushAudio() {
	if u.audioFill > 0 {
		buf := u.audioBuffer[:u.audioFill]
		u.player.Write(&buf, len(buf))
	}
	u.audioFill = 0
}
