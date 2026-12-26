package mos6581

import (
	"math"
	"testing"
)

// TestPolyBlep verifies the band-limited Sawtooth correction stays continuous and bounded.
func TestPolyBlep(t *testing.T) {
	cases := []struct {
		name string
		dt   float64
	}{
		{"low freq", 0.001},
		{"mid freq", 0.05},
		{"high freq", 0.2},
		{"very high freq", 0.45},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const n = 200000
			var maxAbs float64
			for i := 0; i < n; i++ {
				phase := float64(i) / n
				v := 2*phase - 1 + polyBlep(phase, tc.dt)
				if v < -1.0001 || v > 1.0001 {
					t.Fatalf("phase %v: value %v outside [-1,1]", phase, v)
				}
				if math.Abs(v) > maxAbs {
					maxAbs = math.Abs(v)
				}
			}
			if maxAbs > 1.0001 {
				t.Fatalf("max absolute value %v exceeds 1", maxAbs)
			}
		})
	}
}

// TestPolyBlepEndpoints verifies band-limited continuity across both Sawtooth wrap
// and Pulse falling (0.0) + rising (pwPhase) discontinuities.
func TestPolyBlepEndpoints(t *testing.T) {
	for _, dt := range []float64{0.001, 0.05, 0.2} {
		end := 2*1.0 - 1 + polyBlep(1.0, dt)
		start := 2*0.0 - 1 + polyBlep(0.0, dt)
		if math.Abs(end-start) > 1e-9 {
			t.Fatalf("dt %v: band-limited saw not continuous at wrap: %v -> %v", dt, end, start)
		}

		// Pulse wave rising edge (-1 -> +1) continuity right across relative phase 1.0 -> 0.0.
		justBefore := -1.0 - polyBlep(1.0, dt)
		justAfter := +1.0 - polyBlep(0.0, dt)
		if math.Abs(justBefore-justAfter) > 1e-9 {
			t.Fatalf("dt %v: band-limited pulse not continuous at rising edge: %v -> %v", dt, justBefore, justAfter)
		}
	}
}

// TestPolyBlepReducesInBandAliasingDFT measures actual non-harmonic aliased spectral energy
// on high-pitched Sawtooth ($21) and Pulse ($41) notes, proving PolyBLEP strongly suppresses aliasing.
func TestPolyBlepReducesInBandAliasingDFT(t *testing.T) {
	const N = 2048
	// Choose a high SID pitch ($7333 ≈ 1,730.8 Hz, non-integer period at 44.1 kHz so aliased harmonics land between harmonic bins).
	const sidFreq = uint16(0x7333)
	f0 := float64(sidFreq) * float64(Frequency) / 16777216.0

	// Measure total energy at 20 in-band non-harmonic test frequencies (halfway between harmonics k+0.5).
	measureAliasedEnergy := func(samples []float64) float64 {
		var energy float64
		for k := 1; k <= 10; k++ {
			fTest := (float64(k) + 0.5) * f0
			if fTest >= float64(SampleFreq)*0.45 {
				break
			}
			omega := 2.0 * math.Pi * fTest / float64(SampleFreq)
			var re, im float64
			for n, x := range samples {
				// Hann window to prevent spectral leakage from true harmonics into k+0.5 midpoints.
				w := 0.5 * (1.0 - math.Cos(2.0*math.Pi*float64(n)/float64(N-1)))
				xw := x * w
				re += xw * math.Cos(omega*float64(n))
				im -= xw * math.Sin(omega*float64(n))
			}
			energy += re*re + im*im
		}
		return energy
	}

	for _, tc := range []struct {
		name   string
		crByte uint8
		pw     uint16
	}{
		{"Sawtooth ($21)", 0x21, 0x800},
		{"Pulse 31% ($41)", 0x41, 0x500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sid := newTestSID(t)
			v := sid.voices.voices[0]
			v.WriteFreqA(uint8(sidFreq & 0xFF))
			v.WriteFreqB(uint8(sidFreq >> 8))
			v.WritePulseWidthA(uint8(tc.pw & 0xFF))
			v.WritePulseWidthB(uint8(tc.pw >> 8))
			v.WriteWaveForm(tc.crByte)

			naiveBuf := make([]float64, N)
			blepBuf := make([]float64, N)
			for n := 0; n < N; n++ {
				v.advancePhase()
				raw := float64(int16(v.ComputeWaveForm() ^ 0x8000))
				naiveBuf[n] = raw
				blepBuf[n] = raw + v.sawPulseCorrection()
			}

			eNaive := measureAliasedEnergy(naiveBuf)
			eBlep := measureAliasedEnergy(blepBuf)
			// Expect at least 10x (10 dB) reduction in non-harmonic aliased bin power.
			if eBlep >= eNaive*0.10 {
				t.Fatalf("%s: insufficient aliasing suppression: naive=%e blep=%e (ratio=%.3f)",
					tc.name, eNaive, eBlep, eBlep/eNaive)
			}
		})
	}
}

// TestSawPulseCorrectionPWZeroAndTriSawNoSpike verifies:
// - Pulse wave with PW=0 (constant DC high) emits zero PolyBLEP correction;
// - Tri+Saw ($31) emits zero PolyBLEP wrap spike (Triangle already brings wrap smoothly to 0).
func TestSawPulseCorrectionPWZeroAndTriSawNoSpike(t *testing.T) {
	sid := newTestSID(t)
	v := sid.voices.voices[0]
	v.WriteFreqB(0x40)

	// Pulse with PW = 0: constant DC, correction must always be 0.
	v.pw = 0
	v.WriteWaveForm(0x41)
	for i := 0; i < 200; i++ {
		v.advancePhase()
		if c := v.sawPulseCorrection(); c != 0 {
			t.Fatalf("Pulse PW=0 emitted non-zero PolyBLEP correction at count=%#x: %v", v.count, c)
		}
	}

	// Tri+Saw ($31): correction must always be 0.
	v.WriteWaveForm(0x31)
	for i := 0; i < 200; i++ {
		v.advancePhase()
		if c := v.sawPulseCorrection(); c != 0 {
			t.Fatalf("Tri+Saw emitted spurious PolyBLEP spike at count=%#x: %v", v.count, c)
		}
	}
}

// TestSawPulseCorrectionAudioRange renders a high-frequency Sawtooth ($21) through the full
// SID pipeline and checks normalized samples stay bounded in [-1, 1] with audible output.
func TestSawPulseCorrectionAudioRange(t *testing.T) {
	sid := newTestSID(t)
	sid.WriteRegister(freqLO1, 0x00)
	sid.WriteRegister(freqHI1, 0x20)
	sid.WriteRegister(cr1, 0x21)     // Sawtooth ($20) + Gate ($01)
	sid.WriteRegister(ad1, 0x00)     // fastest attack
	sid.WriteRegister(sr1, 0xF0)     // max sustain
	sid.WriteRegister(modeVol, 0x0F) // max volume, no filter

	sid.Update()
	if len(sid.soundBuffer) == 0 {
		t.Fatal("no samples rendered")
	}
	var peak float64
	for i, s := range sid.soundBuffer {
		a := math.Abs(float64(s))
		if a > 1.0 {
			t.Fatalf("sample %d = %v outside normalized [-1, 1] range", i, s)
		}
		if a > peak {
			peak = a
		}
	}
	if peak < 0.1 {
		t.Fatalf("expected audible Sawtooth peak >= 0.1, got %v", peak)
	}
}

// TestDigitalReadUnchanged verifies PolyBLEP is audio-path only:
// reading $D41B (OSC3) on Sawtooth ($20) returns the exact unsmoothed upper 8 bits.
func TestDigitalReadUnchanged(t *testing.T) {
	sid := newTestSID(t)
	v2 := sid.voices.voices[2]
	sid.WriteRegister(freqHI3, 0x30)
	sid.WriteRegister(cr3, 0x20) // Sawtooth ($20), no gate, no test

	corrFired := false
	for i := 0; i < 100; i++ {
		v2.advancePhase()
		if v2.sawPulseCorrection() != 0 {
			corrFired = true
		}
		raw := v2.ComputeWaveForm()
		digital := sid.voices.ReadVoice2Waveform(osc3)
		if uint16(digital) != raw>>8 {
			t.Fatalf("digital OSC3 read %#02x != raw>>8 %#02x", digital, raw>>8)
		}
	}
	if !corrFired {
		t.Fatal("expected PolyBLEP correction to fire at wrap during Sawtooth sweep")
	}
}
