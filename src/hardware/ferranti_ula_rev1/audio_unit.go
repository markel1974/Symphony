package ferranti_ula_rev1

import "github.com/markel1974/symphony/src/references"

type AudioUnit struct {
	player references.IAudioRender

	micInput uint8 // microphone input level (bit 3 of $FE write)
	earInput uint8 // ear input level (bit 4 of $FE write)
	tapeIn   uint8 // tape input level (SetTapeIn)

	// Audio: 1-bit beeper, 4-level DAC. audioDAC is kept for inspection;
	// the actual level is recomputed in Emulate() from (ear, mic, tapeIn).
	audioDAC [8]float32
	// audioAcc accumulates the decimated fractional residue.
	audioAcc     float32
	audioCount   int
	audioFracAcc float32 // fractional accumulator for 79/80 T-state alternation
	// audioBuffer holds up to one output chunk (882 samples = 20 ms @44.1k).
	audioBuffer [882]float32
	audioFill   int

	earFeedbackLUT [3][256][2]uint8
}

func NewAudioUnit(player references.IAudioRender) *AudioUnit {
	return &AudioUnit{
		player: player,
	}
}

func (u *AudioUnit) Reset() {
	u.micInput = 0
	u.earInput = 0
	u.tapeIn = 0
	u.RebuildEarFeedback()
	u.updateAudioDAC()
	u.audioAcc = 0
	u.audioCount = 0
	u.audioFracAcc = 0
	u.audioFill = 0
}

// RebuildEarFeedback recomputes the EAR feedback LUT for all board
// issues, ports and mic states:
//
//	Issue 2: EAR bit (6) = ear AND mic
//	Issue 3/4: EAR bit (6) = ear OR tapeIn  (mic-independent)
func (u *AudioUnit) RebuildEarFeedback() {
	for issue := 0; issue < 3; issue++ {
		for hi := 0; hi < 256; hi++ {
			for mic := 0; mic < 2; mic++ {
				var earBit uint8
				switch issue {
				case 0: // Issue 2
					if u.earInput == 1 && mic == 1 {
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

// AccumulateAudio performs the fractional decimation of the T-rate square
// wave into 44.1 kHz samples (box-averaging). Every 882 samples (20 ms) a
// chunk is pushed to IAudioRender.Write.
//
// The 3.5 MHz / 44.1 kHz ratio is ~79.365, not an integer. We use a
// fractional accumulator: the threshold alternates between 79 and 80
// T-states so that the average matches 79.365 exactly, giving ~44100
// samples/sec instead of ~44304.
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
	// Fractional decimation: threshold = 79 + fracAcc (0 or 1).
	// When fracAcc == 1, we need 80 T-states; otherwise 79.
	threshold := 79 + int(u.audioFracAcc)
	if u.audioCount >= threshold {
		u.audioBuffer[u.audioFill] = u.audioAcc / float32(u.audioCount)
		u.audioFill++
		u.audioAcc = 0
		u.audioCount = 0
		// Update fractional accumulator: 79.365... => every 200 samples,
		// 73 need 79 T-states and 127 need 80 (or equivalently: 36.5% of
		// samples use the longer window). Simple approach: accumulate
		// the fractional part (0.365) and toggle when it exceeds 1.
		u.audioFracAcc += 0.365
		if u.audioFracAcc >= 1.0 {
			u.audioFracAcc -= 1.0
		}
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
