package ferranti_ula_rev1

import "testing"

// TestAudioUnit_InitialState verifies initial state of audio unit.
func TestAudioUnit_InitialState(t *testing.T) {
	a := NewAudioUnit(nil)
	if a.micInput != 0 || a.earInput != 0 || a.tapeIn != 0 {
		t.Errorf("initial inputs not zero: mic=%d ear=%d tape=%d", a.micInput, a.earInput, a.tapeIn)
	}
	if a.audioFill != 0 {
		t.Errorf("audioFill not zero: got %d", a.audioFill)
	}
}

// TestAudioUnit_SetMicEarIn verifies setting mic and ear inputs.
func TestAudioUnit_SetMicEarIn(t *testing.T) {
	a := NewAudioUnit(nil)

	// Set mic=1, ear=0 (bit 3 high).
	a.SetMicEarIn(0x08)
	if a.micInput != 1 || a.earInput != 0 {
		t.Errorf("after SetMicEarIn(0x08): mic=%d ear=%d, want 1,0", a.micInput, a.earInput)
	}

	// Set mic=0, ear=1 (bit 4 high).
	a.SetMicEarIn(0x10)
	if a.micInput != 0 || a.earInput != 1 {
		t.Errorf("after SetMicEarIn(0x10): mic=%d ear=%d, want 0,1", a.micInput, a.earInput)
	}

	// Set both mic=1, ear=1.
	a.SetMicEarIn(0x18)
	if a.micInput != 1 || a.earInput != 1 {
		t.Errorf("after SetMicEarIn(0x18): mic=%d ear=%d, want 1,1", a.micInput, a.earInput)
	}
}

// TestAudioUnit_SetTapeIn verifies setting tape input.
func TestAudioUnit_SetTapeIn(t *testing.T) {
	a := NewAudioUnit(nil)

	a.SetTapeIn(1)
	if a.tapeIn != 1 {
		t.Errorf("after SetTapeIn(1): got %d, want 1", a.tapeIn)
	}

	a.SetTapeIn(0)
	if a.tapeIn != 0 {
		t.Errorf("after SetTapeIn(0): got %d, want 0", a.tapeIn)
	}

	// Only bit 0 should be used.
	a.SetTapeIn(0xFE)
	if a.tapeIn != 0 {
		t.Errorf("after SetTapeIn(0xFE): got %d, want 0 (bit 0 only)", a.tapeIn)
	}

	a.SetTapeIn(0xFF)
	if a.tapeIn != 1 {
		t.Errorf("after SetTapeIn(0xFF): got %d, want 1 (bit 0 only)", a.tapeIn)
	}
}

// TestAudioUnit_EarFeedbackLUT_Issue2 verifies Issue 2 EAR feedback
// (design.md §3.1: bit 6 = EAR OR MIC, i.e. (PortFE & 0x18) != 0, with
// TAPE_IN also pulling the line high). Exhaustive over (ear, mic, tape).
func TestAudioUnit_EarFeedbackLUT_Issue2(t *testing.T) {
	for ear := uint8(0); ear < 2; ear++ {
		for mic := uint8(0); mic < 2; mic++ {
			for tape := uint8(0); tape < 2; tape++ {
				a := NewAudioUnit(nil)
				a.SetBoardIssue(2)
				a.earInput, a.micInput, a.tapeIn = ear, mic, tape
				a.rebuildEarFeedback()
				want := uint8(0)
				if ear == 1 || mic == 1 || tape == 1 {
					want = 0x40
				}
				if got := a.GetEarFeedback(); got != want {
					t.Errorf("Issue2 ear=%d mic=%d tape=%d: got 0x%02X, want 0x%02X",
						ear, mic, tape, got, want)
				}
			}
		}
	}
}

// TestAudioUnit_EarFeedbackLUT_Issue34 verifies Issue 3/4 EAR feedback (ear OR tapeIn).
func TestAudioUnit_EarFeedbackLUT_Issue34(t *testing.T) {
	a := NewAudioUnit(nil)
	a.SetBoardIssue(3)

	// Issue 3/4: EAR bit set if ear OR tapeIn.
	// ear=1, tape=0: EAR bit set.
	a.earInput = 1
	a.tapeIn = 0
	a.rebuildEarFeedback()
	if a.GetEarFeedback() != 0x40 {
		t.Errorf("Issue3 ear=1 tape=0: got 0x%02X, want 0x40", a.GetEarFeedback())
	}

	// ear=0, tape=1: EAR bit set.
	a.earInput = 0
	a.tapeIn = 1
	a.rebuildEarFeedback()
	if a.GetEarFeedback() != 0x40 {
		t.Errorf("Issue3 ear=0 tape=1: got 0x%02X, want 0x40", a.GetEarFeedback())
	}

	// ear=0, tape=0: no EAR bit.
	a.earInput = 0
	a.tapeIn = 0
	a.rebuildEarFeedback()
	if a.GetEarFeedback() != 0x00 {
		t.Errorf("Issue3 ear=0 tape=0: got 0x%02X, want 0x00", a.GetEarFeedback())
	}
}

// TestAudioUnit_GetGetters verifies getter methods.
func TestAudioUnit_Getters(t *testing.T) {
	a := NewAudioUnit(nil)

	a.micInput = 1
	a.earInput = 0
	a.tapeIn = 1

	if a.GetMicIn() != 1 {
		t.Errorf("GetMicIn: got %d, want 1", a.GetMicIn())
	}
	if a.GetTapeIn() != 1 {
		t.Errorf("GetTapeIn: got %d, want 1", a.GetTapeIn())
	}
}

// TestAudioUnit_AccumulateAudio_Basic verifies basic audio accumulation.
// The integer phase accumulator emits the first sample after 80 T-states
// (79*44100 = 3483900 < 3500000; 80*44100 = 3528000 >= 3500000).
func TestAudioUnit_AccumulateAudio_Basic(t *testing.T) {
	a := NewAudioUnit(nil)
	a.SetMicEarIn(0x10) // EAR only: level = 0.33
	a.audioAcc = 0
	a.audioCount = 0
	a.audioFill = 0
	a.audioPhaseAcc = 0

	// 79 T-states: phase = 3483900 < 3500000, no sample yet.
	for i := 0; i < 79; i++ {
		a.AccumulateAudio()
	}
	if a.audioFill != 0 {
		t.Errorf("audioFill after 79 T-states: got %d, want 0 (phase below threshold)", a.audioFill)
	}

	// 80th T-state: phase = 3528000 >= 3500000, one sample emitted.
	a.AccumulateAudio()
	if a.audioFill != 1 {
		t.Errorf("audioFill after 80 T-states: got %d, want 1", a.audioFill)
	}
	if a.audioCount != 0 {
		t.Errorf("audioCount after 80 T-states: got %d, want 0 (reset)", a.audioCount)
	}

	// Sample should be approximately 0.33 (box-averaged over 80 T-states).
	sample := a.audioBuffer[0]
	if sample < 0.3 || sample > 0.36 {
		t.Errorf("sample value: got %.3f, want ~0.33", sample)
	}
}

// TestAudioUnit_AccumulateAudio_ExactRate verifies the integer phase
// accumulator produces exactly the right mean sample rate: 5000 T-states
// inject 5000*44100 = 220500000 phase units = exactly 63 * 3500000, so
// exactly 63 samples are emitted (63/5000 * 3.5MHz = 44100 Hz exactly).
func TestAudioUnit_AccumulateAudio_ExactRate(t *testing.T) {
	a := NewAudioUnit(nil)
	a.audioFill = 0
	a.audioPhaseAcc = 0

	for i := 0; i < 5000; i++ {
		a.AccumulateAudio()
	}
	if a.audioFill != 63 {
		t.Errorf("samples after 5000 T-states: got %d, want 63 (exact 44100 Hz)", a.audioFill)
	}
	if a.audioPhaseAcc != 0 {
		t.Errorf("phase accumulator not exactly drained: got %d, want 0", a.audioPhaseAcc)
	}
}

// TestAudioUnit_AccumulateAudio_Flush verifies audio flush at 882 samples.
func TestAudioUnit_AccumulateAudio_Flush(t *testing.T) {
	a := NewAudioUnit(&nopAudioRender{})
	a.SetMicEarIn(0x10)
	a.audioFill = 881 // one sample away from flush
	a.audioPhaseAcc = 0

	// Accumulate 80 T-states: the first sample brings fill to 882 -> flush.
	for i := 0; i < 80; i++ {
		a.AccumulateAudio()
	}

	// audioFill should be reset to 0 after flush.
	if a.audioFill != 0 {
		t.Errorf("audioFill after flush: got %d, want 0", a.audioFill)
	}
}

// TestAudioUnit_AccumulateAudio_MultipleInputs verifies accumulation with multiple inputs.
func TestAudioUnit_AccumulateAudio_MultipleInputs(t *testing.T) {
	a := NewAudioUnit(nil)

	// ear=1, mic=1, tape=0: level = 0.33 + 0.33 = 0.66
	a.SetMicEarIn(0x18)
	a.SetTapeIn(0)

	// Accumulate 80 T-states (first sample window).
	for i := 0; i < 80; i++ {
		a.AccumulateAudio()
	}

	sample := a.audioBuffer[0]
	if sample < 0.63 || sample > 0.69 {
		t.Errorf("sample with ear+mic: got %.3f, want ~0.66", sample)
	}
}

// TestAudioUnit_Reset verifies reset clears all state.
func TestAudioUnit_Reset(t *testing.T) {
	a := NewAudioUnit(nil)

	// Set some state.
	a.micInput = 1
	a.earInput = 1
	a.tapeIn = 1
	a.audioFill = 100
	a.audioCount = 50
	a.audioAcc = 1.23
	a.audioPhaseAcc = 12345

	// Reset.
	a.Reset()

	// All should be cleared.
	if a.micInput != 0 || a.earInput != 0 || a.tapeIn != 0 {
		t.Errorf("inputs not cleared after Reset")
	}
	if a.audioFill != 0 || a.audioCount != 0 || a.audioAcc != 0 {
		t.Errorf("audio state not cleared after Reset")
	}
	if a.audioPhaseAcc != 0 {
		t.Errorf("phase accumulator not cleared after Reset: got %d", a.audioPhaseAcc)
	}
}
