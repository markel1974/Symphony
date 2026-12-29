package ferranti_ula_rev1

import "testing"

// TestAudioUnit_InitialState verifies initial state of audio unit.
func TestAudioUnit_InitialState(t *testing.T) {
	a := newTestULA().audio
	if a.micInput != 0 || a.earInput != 0 || a.tapeIn != 0 {
		t.Errorf("initial inputs not zero: mic=%d ear=%d tape=%d", a.micInput, a.earInput, a.tapeIn)
	}
}

// TestAudioUnit_SetMicEarIn verifies setting mic and ear inputs.
func TestAudioUnit_SetMicEarIn(t *testing.T) {
	a := newTestULA().audio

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
	a := newTestULA().audio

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
				a := newTestULA().audio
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
	a := newTestULA().audio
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
	a := newTestULA().audio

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

// newAudioWithSocket returns a ULA and the socket recording its AudioOut
// notifications.
func newAudioWithSocket() (*ULA, *fakeIntSocket) {
	u := newTestULA()
	sock := &fakeIntSocket{}
	u.Bind(sock)
	return u, sock
}

// TestAudioUnit_NotifiesOnChangeOnly verifies AudioOut fires only when the
// EAR/MIC/TAPE node changes: $FE writes that only touch the border bits
// (every border change goes through the same path) report nothing.
func TestAudioUnit_NotifiesOnChangeOnly(t *testing.T) {
	u, sock := newAudioWithSocket()
	a := u.audio

	steps := []struct {
		apply func()
		what  string
		want  []audioEvent // events added by the step
	}{
		{func() { a.SetMicEarIn(0x10) }, "EAR on", []audioEvent{{0, true, false, false}}},
		{func() { a.SetMicEarIn(0x17) }, "border bits only", nil},
		{func() { a.SetMicEarIn(0x08) }, "EAR off, MIC on", []audioEvent{{0, false, true, false}}},
		{func() { a.SetTapeIn(1) }, "tape on", []audioEvent{{0, false, true, true}}},
		{func() { a.SetTapeIn(0xFF) }, "tape unchanged", nil},
		{func() { a.SetBoardIssue(2) }, "issue change (not a node change)", nil},
	}
	for _, s := range steps {
		before := len(sock.audio)
		s.apply()
		got := sock.audio[before:]
		if len(got) != len(s.want) {
			t.Fatalf("%s: %d AudioOut calls, want %d (%v)", s.what, len(got), len(s.want), got)
		}
		for i := range got {
			if got[i] != s.want[i] {
				t.Errorf("%s: got %+v, want %+v", s.what, got[i], s.want[i])
			}
		}
	}
}

// TestAudioUnit_TimestampsAreTStates verifies AudioOut carries the absolute
// T-state at which the port write happens.
func TestAudioUnit_TimestampsAreTStates(t *testing.T) {
	u, sock := newAudioWithSocket()
	for i := 0; i < 1234; i++ {
		u.Emulate()
	}
	u.Out(0x00FE, 0x10)
	if len(sock.audio) != 1 || sock.audio[0].t != 1234 || !sock.audio[0].ear {
		t.Fatalf("AudioOut after 1234 T-states: %+v, want one EAR event at t=1234", sock.audio)
	}
}

// TestAudioUnit_SyncOncePerFrame verifies the audio path does no
// per-T-state work: with a constant node only the per-frame sync reaches
// the socket, at the frame wrap.
func TestAudioUnit_SyncOncePerFrame(t *testing.T) {
	u, sock := newAudioWithSocket()
	frame := uint64(vcMax * hcMax)
	for i := uint64(0); i < 2*frame; i++ {
		u.Emulate()
	}
	if len(sock.audio) != 2 {
		t.Fatalf("AudioOut calls over 2 frames: %d, want 2 (one sync per frame)", len(sock.audio))
	}
	for i, ev := range sock.audio {
		if want := uint64(i+1) * frame; ev.t != want {
			t.Errorf("sync %d at t=%d, want %d", i, ev.t, want)
		}
	}
}

// TestAudioUnit_Reset verifies Reset releases the node, reports it, and
// keeps the absolute clock monotonic.
func TestAudioUnit_Reset(t *testing.T) {
	u, sock := newAudioWithSocket()
	a := u.audio
	for i := 0; i < 500; i++ {
		u.Emulate()
	}
	a.SetMicEarIn(0x18)
	a.SetTapeIn(1)

	u.Reset()

	if a.micInput != 0 || a.earInput != 0 || a.tapeIn != 0 {
		t.Errorf("inputs not cleared after Reset: mic=%d ear=%d tape=%d", a.micInput, a.earInput, a.tapeIn)
	}
	last := sock.audio[len(sock.audio)-1]
	if (last != audioEvent{500, false, false, false}) {
		t.Errorf("node after Reset: got %+v, want idle at t=500", last)
	}
	if c := u.timing.GetClock(); c != 500 {
		t.Errorf("clock after Reset: %d, want 500 (monotonic)", c)
	}
}
