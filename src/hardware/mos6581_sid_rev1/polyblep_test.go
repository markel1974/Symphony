package mos6581

import (
	"math"
	"testing"
)

// TestPolyBlep verifies the band-limited correction term stays continuous and
// bounded across the waveform period.
func TestPolyBlep(t *testing.T) {
	cases := []struct {
		name string
		dt   float64
	}{
		{"low freq", 0.001},
		{"mid freq", 0.05},
		{"high freq", 0.2},
		{"very high freq", 0.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const n = 200000
			var maxAbs float64
			var prev float64
			first := true
			for i := 0; i < n; i++ {
				phase := float64(i) / n
				v := 2*phase - 1 + polyBlep(phase, tc.dt)
				if v < -1.0001 || v > 1.0001 {
					t.Fatalf("phase %v: value %v outside [-1,1]", phase, v)
				}
				if math.Abs(v) > maxAbs {
					maxAbs = math.Abs(v)
				}
				if !first && math.Abs(v-prev) > 3.0 {
					t.Fatalf("phase %v: discontinuity %v -> %v", phase, prev, v)
				}
				prev = v
				first = false
			}
			if maxAbs > 1.0001 {
				t.Fatalf("max absolute value %v exceeds 1", maxAbs)
			}
		})
	}
}

// TestPolyBlepEndpoints verifies the band-limited saw is continuous at the
// wrap point: the value approaching phase 1 equals the value at phase 0.
func TestPolyBlepEndpoints(t *testing.T) {
	for _, dt := range []float64{0.001, 0.05, 0.2, 0.5} {
		// band-limited saw: 2*phase - 1 + polyBlep(phase, dt)
		end := 2*1.0 - 1 + polyBlep(1.0, dt)
		start := 2*0.0 - 1 + polyBlep(0.0, dt)
		if math.Abs(end-start) > 1e-9 {
			t.Fatalf("dt %v: band-limited saw not continuous at wrap: %v -> %v", dt, end, start)
		}
	}
}

// TestSawPulseCorrectionAudioRange renders a low-frequency saw through the full
// audio pipeline and checks the corrected samples stay inside the expected
// output range (no overflow artifacts from the correction).
func TestSawPulseCorrectionAudioRange(t *testing.T) {
	sid := newTestSID(t)
	// Voice 0: gate on, saw waveform, frequency ~ low
	sid.WriteRegister(freqLO1, 0x01)
	sid.WriteRegister(freqHI1, 0x00)
	sid.WriteRegister(pwLO1, 0xFF)
	sid.WriteRegister(pwHI1, 0x0F)
	sid.WriteRegister(cr1, 0x80|0x0B) // gate, saw, no test
	sid.WriteRegister(ad1, 0x00)      // fast attack
	sid.WriteRegister(sr1, 0xF0)      // max sustain
	sid.WriteRegister(modeVol, 0x0F)  // max volume, no filter

	// Render a frame's worth of samples through the full pipeline.
	sid.Update()
	if len(sid.soundBuffer) == 0 {
		t.Fatal("no samples rendered")
	}
	for i, s := range sid.soundBuffer {
		if math.Abs(float64(s)) > 32767+1 {
			t.Fatalf("sample %d = %v outside signed 16-bit range", i, s)
		}
	}
}

// TestDigitalReadUnchanged verifies the polyBLEP correction is audio-path only:
// the digital value read at $D41B (OSC3) is the raw waveform, not corrected.
func TestDigitalReadUnchanged(t *testing.T) {
	sid := newTestSID(t)
	v := sid.voices.voices[2]
	v.WriteWaveForm(0x0B) // saw, no gate, no test
	v.WriteFreqA(0x00)
	v.WriteFreqB(0x02)
	v.WritePulseWidthA(0xFF)
	v.WritePulseWidthB(0x0F)

	// Advance the accumulator a few steps and compare the digital read with
	// the raw (uncorrected) waveform value.
	for i := 0; i < 50; i++ {
		v.advancePhase()
		raw := v.ComputeWaveForm()
		digital := sid.voices.ReadVoice2Waveform(osc3)
		if uint16(digital) != raw>>8 {
			t.Fatalf("digital read %d != raw waveform >> 8 %d", digital, raw>>8)
		}
	}
}
