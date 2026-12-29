package board

import (
	"math"
	"testing"
)

// The audio sink (audioSink) is shared with board_test.go.

// newRecordingNode returns a node whose samples (volts) are collected.
func newRecordingNode() (*rcNode, *[]float64) {
	var got []float64
	return newRCNode(func(v float64) { got = append(got, v) }), &got
}

// ---------------------------------------------------------------------------
// RC node
// ---------------------------------------------------------------------------

// TestRCNode_ExactSampleRate verifies one second of T-states yields exactly
// 44100 samples, from two reports only (no per-T-state work).
func TestRCNode_ExactSampleRate(t *testing.T) {
	r, got := newRecordingNode()
	r.pinLevel(0, false, false, false)
	r.pinLevel(cpuClockHz+1, false, false, false)
	if len(*got) != int(sampleRate) {
		t.Fatalf("samples in 1 s: %d, want %d", len(*got), int(sampleRate))
	}
}

// TestRCNode_StepResponse checks the samples after a step against the
// closed-form mean of the RC response over each window.
func TestRCNode_StepResponse(t *testing.T) {
	r, got := newRecordingNode()
	r.pinLevel(0, false, false, false) // settled at V0
	r.pinLevel(0, true, false, false)  // step to V1 at t=0
	r.pinLevel(uint64(10*r.period)+1, true, false, false)

	v0, v1 := nodeVolts[1][0], nodeVolts[1][2]
	P, tau := r.period, r.tau
	for k := 0; k < 10; k++ {
		a, b := float64(k)*P, float64(k+1)*P
		// mean of v1 + (v0-v1) e^(-t/tau) over [a, b]
		want := v1 + (v0-v1)*tau/P*(math.Exp(-a/tau)-math.Exp(-b/tau))
		if d := math.Abs((*got)[k] - want); d > 1e-9 {
			t.Errorf("sample %d: got %.12f, want %.12f", k, (*got)[k], want)
		}
	}
}

// TestRCNode_EdgeInsideWindow verifies an edge is placed at its exact
// T-state inside the sample window (instantaneous network).
func TestRCNode_EdgeInsideWindow(t *testing.T) {
	r, got := newRecordingNode()
	r.tau = 1e-9 // instantaneous: the sample is the plain window mean
	r.pinLevel(0, false, false, false)
	r.pinLevel(20, true, false, false)
	r.pinLevel(100, true, false, false)

	v0, v1 := nodeVolts[1][0], nodeVolts[1][2]
	want := (20*v0 + (r.period-20)*v1) / r.period
	if len(*got) != 1 || math.Abs((*got)[0]-want) > 1e-9 {
		t.Fatalf("window with edge at T=20: got %v, want [%.9f]", *got, want)
	}
}

// TestRCNode_IssueProfiles verifies the settled node voltage of every
// EAR/MIC/TAPE state for both profiles.
func TestRCNode_IssueProfiles(t *testing.T) {
	for _, issue := range []uint8{2, 3, 4} {
		profile := 1
		if issue == 2 {
			profile = 0
		}
		for state := 0; state < 8; state++ {
			ear, mic, tape := state&4 != 0, state&2 != 0, state&1 != 0
			r, got := newRecordingNode()
			r.tau = 1e-9
			r.setIssue(issue)
			r.pinLevel(0, ear, mic, tape)
			r.pinLevel(200, ear, mic, tape)

			idx := 0
			if ear {
				idx |= 2
			}
			if mic {
				idx |= 1
			}
			want := nodeVolts[profile][idx]
			if tape {
				want += tapeVolts
			}
			if math.Abs((*got)[0]-want) > 1e-9 {
				t.Errorf("issue %d ear=%v mic=%v tape=%v: got %.4f V, want %.4f V", issue, ear, mic, tape, (*got)[0], want)
			}
		}
	}
}

// TestRCNode_NewTimeline verifies a report going back in time starts a new
// timeline instead of producing samples.
func TestRCNode_NewTimeline(t *testing.T) {
	r, got := newRecordingNode()
	r.pinLevel(1000, false, false, false)
	r.pinLevel(500, true, false, false)
	if len(*got) != 0 || r.origin != 500 || r.pos != 0 {
		t.Fatalf("after backwards report: %d samples, origin=%d pos=%v; want 0, 500, 0", len(*got), r.origin, r.pos)
	}
	r.pinLevel(500+uint64(r.period)+1, true, false, false)
	if len(*got) != 1 {
		t.Fatalf("new timeline: %d samples, want 1", len(*got))
	}
}

// ---------------------------------------------------------------------------
// Output chain
// ---------------------------------------------------------------------------

// TestOutputChain_DCBlockAndChunks verifies a constant node is blocked to
// silence and the output is delivered in 882-sample chunks.
func TestOutputChain_DCBlockAndChunks(t *testing.T) {
	p := &audioSink{}
	o := newOutputChain(p)
	for i := 0; i < 3*chunkSamples+10; i++ {
		o.push(3.56)
	}
	if len(p.chunks) != 3 || o.fill != 10 {
		t.Fatalf("chunks=%d fill=%d, want 3 and 10", len(p.chunks), o.fill)
	}
	for i, c := range p.chunks {
		if len(c) != chunkSamples {
			t.Errorf("chunk %d: %d samples, want %d", i, len(c), chunkSamples)
		}
		for j, s := range c {
			if s != 0 {
				t.Fatalf("chunk %d sample %d: %v, want 0 (primed DC blocker)", i, j, s)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Audio stage
// ---------------------------------------------------------------------------

// TestAudioStage_SquareWave drives the stage as the board does (the ULA
// AudioOut edges plus the per-frame sync) with a 1 kHz beeper tone for one
// second: 50 chunks, centred, with the tone's energy.
func TestAudioStage_SquareWave(t *testing.T) {
	p := &audioSink{}
	a := newAudioStage(p)

	const half = 1750 // T-states: 1 kHz square wave
	ear := false
	next, sync := uint64(0), uint64(tStatesPerFrame)
	for next <= cpuClockHz {
		for sync < next { // per-frame sync between edges
			a.pinLevel(sync, ear, false, false)
			sync += tStatesPerFrame
		}
		a.pinLevel(next, ear, false, false)
		ear = !ear
		next += half
	}

	if len(p.chunks) != 50 {
		t.Fatalf("chunks in 1 s: %d, want 50", len(p.chunks))
	}
	var sum, sq float64
	n := 0
	for _, c := range p.chunks[5:] { // skip the DC blocker settling
		for _, v := range c {
			sum += float64(v)
			sq += float64(v) * float64(v)
			n++
		}
	}
	mean, rms := sum/float64(n), math.Sqrt(sq/float64(n))
	if math.Abs(mean) > 0.01 {
		t.Errorf("mean %.4f, want ~0 (DC blocked)", mean)
	}
	if rms < 0.2 || rms > 1 {
		t.Errorf("rms %.4f, want a clear tone in (0.2, 1)", rms)
	}
}

// TestAudioStage_IssueProfile verifies SetBoardIssue reaches the stage.
func TestAudioStage_IssueProfile(t *testing.T) {
	a := newAudioStage(&audioSink{})
	a.setIssue(2)
	if a.node.profile != 0 {
		t.Errorf("issue 2: profile %d, want 0", a.node.profile)
	}
	a.setIssue(3)
	if a.node.profile != 1 {
		t.Errorf("issue 3: profile %d, want 1", a.node.profile)
	}
}
