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

	// Audio: 1-bit beeper, 4-level DAC. audioDAC is kept for inspection;
	// the actual level is recomputed in Emulate() from (ear, mic, tapeIn).
	audioDAC [8]float32
	// audioAcc accumulates the decimated fractional residue.
	audioAcc   float32
	audioCount int
	// audioPhaseAcc is the integer phase accumulator driving the exact
	// 3.5 MHz -> 44.1 kHz decimation (see AccumulateAudio).
	audioPhaseAcc uint32
	// audioBuffer holds up to one output chunk (882 samples = 20 ms @44.1k).
	audioBuffer [882]float32
	audioFill   int

	earFeedbackLUT [3][256][2]uint8
}

// NewAudioUnit creates an AudioUnit that writes rendered audio to the provided player.
func NewAudioUnit(player references.IAudioRender) *AudioUnit {
	return &AudioUnit{
		player: player,
	}
}

// Reset clears audio inputs, rebuilds feedback and DAC state, and clears pending audio accumulation.
func (u *AudioUnit) Reset() {
	u.micInput = 0
	u.earInput = 0
	u.tapeIn = 0
	u.RebuildEarFeedback()
	u.updateAudioDAC()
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
func (u *AudioUnit) RebuildEarFeedback() {
	for issue := 0; issue < 3; issue++ {
		for hi := 0; hi < 256; hi++ {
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
				u.earFeedbackLUT[issue][hi][mic] = earBit
			}
		}
	}
}

// SetMicEarIn updates microphone and EAR input levels from bits 3 and 4 of value,
// rebuilds the EAR feedback LUT (Issue 2 depends on earInput), and refreshes the audio DAC.
func (u *AudioUnit) SetMicEarIn(value uint8) {
	u.micInput = (value >> 3) & 1
	u.earInput = (value >> 4) & 1
	u.RebuildEarFeedback()
	u.updateAudioDAC()
}

// SetTapeIn sets the tape input level (logical level: 1 = tape signal present).
func (u *AudioUnit) SetTapeIn(value uint8) {
	u.tapeIn = value & 1
	u.RebuildEarFeedback()
	u.updateAudioDAC()
}

// GetTapeIn returns the current tape input level.
func (u *AudioUnit) GetTapeIn() uint8 {
	return u.tapeIn
}

// GetMicIn returns the current microphone input level.
func (u *AudioUnit) GetMicIn() uint8 {
	return u.micInput
}

// GetEarFeedback returns the precomputed EAR feedback bit for issueIdx, hi, and the current mic input.
func (u *AudioUnit) GetEarFeedback(issueIdx, hi uint8) uint8 {
	return u.earFeedbackLUT[issueIdx][hi][u.micInput]
}

// UpdateAudioDAC recomputes the DAC level from (ear, mic, tapeIn) and
// pushes any pending audio chunk to the renderer.
func (u *AudioUnit) updateAudioDAC() {
	idx := 0
	if u.earInput == 1 {
		idx |= 1
	}
	if u.micInput == 1 {
		idx |= 2
	}
	if u.tapeIn == 1 {
		idx |= 4
	}
	// 4-level DAC mapping (per design.md §4.7):
	//   none high:    0.0 (silence)
	//   one high:     +0.33
	//   two high:     +0.66
	//   three high:   +1.0
	switch idx {
	case 0:
		u.audioDAC[0] = 0.0
	case 1, 2, 4:
		u.audioDAC[idx&7] = 0.33
	case 3, 5, 6:
		u.audioDAC[idx&7] = 0.66
	default:
		u.audioDAC[7] = 1.0
	}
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
	// Current DAC level for this T-state.
	level := u.audioDAC[0]
	if u.earInput == 1 {
		level += 0.33
	}
	if u.micInput == 1 {
		level += 0.33
	}
	if u.tapeIn == 1 {
		level += 0.34
	}

	u.audioAcc += level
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
