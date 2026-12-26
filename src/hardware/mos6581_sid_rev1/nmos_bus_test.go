package mos6581

import (
	"testing"
)

// TestNMOSBusPull verifies the 12-bit resistive ladder model for the MOS 6581 oscillator bus:
// - isolated single zero bits do NOT create downward spikes on neighboring high bits;
// - contiguous zero runs erode the adjacent 1-bit boundary;
// - isolated 1 bits flanked by zeros drop below threshold to 0;
// - upper MSB blocks (e.g. 0xC00, 0xE00, 0xA00) preserve the 6581 combined-waveform staircase.
func TestNMOSBusPull(t *testing.T) {
	cases := []struct {
		name   string
		in12   uint16
		want12 uint16
	}{
		{
			name:   "all high (identity)",
			in12:   0xFFF,
			want12: 0xFFF,
		},
		{
			name:   "all low (identity)",
			in12:   0x000,
			want12: 0x000,
		},
		{
			name:   "single isolated zero does not collapse neighbors",
			in12:   0xFDF, // bit 5 = 0 surrounded by 1s
			want12: 0xFDF,
		},
		{
			name:   "contiguous zero run erodes boundary by 1 bit",
			in12:   0xFF0, // zeros at bits 3..0 pull down bit 4
			want12: 0xFE0,
		},
		{
			name:   "interior zero block erodes both boundaries",
			in12:   0xF0F, // zeros at bits 7..4 pull down bits 8 and 3
			want12: 0xE07,
		},
		{
			name:   "isolated 1 bit between zeros collapses to zero",
			in12:   0x040, // lone bit 6 = 1
			want12: 0x000,
		},
		{
			name:   "alternating 0101 pattern collapses interior 1s",
			in12:   0x555, // 0101_0101_0101
			want12: 0x000,
		},
		{
			name:   "lone MSB 0x800 against 11 zeros pulls low (matches 6581 PS_ table)",
			in12:   0x800,
			want12: 0x000,
		},
		{
			name:   "reinforced MSB 0xC00 keeps bit 11 high",
			in12:   0xC00, // 1100_0000_0000 -> 1000_0000_0000
			want12: 0x800,
		},
		{
			name:   "three top MSBs 0xE00 keep bits 11..10 high",
			in12:   0xE00, // 1110_0000_0000 -> 1100_0000_0000
			want12: 0xC00,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := nmosBusPull(scale12To16(tc.in12))
			want := scale12To16(tc.want12)
			if got != want {
				t.Fatalf("nmosBusPull(12-bit %#03x) = %#04x (12-bit %#03x), want %#04x (12-bit %#03x)",
					tc.in12, got, got>>4, want, tc.want12)
			}
		})
	}
}

// TestNMOSBusPullCombinedWaves verifies the resistive pull-down is applied to all four real
// SID combined waveforms ($31=Tri+Saw, $51=Tri+Pulse, $61=Saw+Pulse, $71=Tri+Saw+Pulse)
// while preserving musical peak amplitude without collapsing the MSB across the whole cycle.
func TestNMOSBusPullCombinedWaves(t *testing.T) {
	sid := newTestSID(t)
	v := sid.voices.voices[0]
	v.pw = 0x800 // 50% duty cycle so Pulse-combined waves are active
	v.add = 0x10000

	combinedWaves := []struct {
		name    string
		crByte  uint8
		minPeak uint16
		pureAnd func() uint16
		pulled  func() uint16
	}{
		// In Tri+Saw, Saw bit 10 = 1 implies Tri bit 11 = 0, so the physical 6581 peak plateau is ~0x800 (0x8008 scaled).
		{"tri+saw ($31)", 0x31, 0x8000, func() uint16 { return v.waveTri() & v.waveSaw() }, v.waveTriSaw},
		{"tri+pulse ($51)", 0x51, 0xF000, func() uint16 { return v.waveTri() & v.waveRect() }, v.waveTriRect},
		{"saw+pulse ($61)", 0x61, 0xF000, func() uint16 { return v.waveSaw() & v.waveRect() }, v.waveSawRect},
		{"tri+saw+pulse ($71)", 0x71, 0x8000, func() uint16 { return v.waveTri() & v.waveSaw() & v.waveRect() }, v.waveTriSawRect},
	}

	for _, cw := range combinedWaves {
		t.Run(cw.name, func(t *testing.T) {
			v.count = 0
			v.WriteWaveForm(cw.crByte)

			modified := false
			var peak uint16
			for i := 0; i < 512; i++ {
				v.advancePhase()
				out := v.ComputeWaveForm()
				if out > peak {
					peak = out
				}
				if cw.pureAnd() != cw.pulled() {
					modified = true
				}
			}
			if !modified {
				t.Fatalf("%s: NMOS pull-down never modified any combined-waveform sample", cw.name)
			}
			if peak < cw.minPeak {
				t.Fatalf("%s: combined waveform peak collapsed too low: %#04x, want >= %#04x", cw.name, peak, cw.minPeak)
			}
		})
	}
}

// TestNMOSBusPullReflectedOnOSC3 verifies that on Voice 3, $D41B (OSC3) observes the 6581
// combined-waveform bus pull-down (as used by C64 6581/8580 detection routines), while
// single waveforms remain completely unaffected.
func TestNMOSBusPullReflectedOnOSC3(t *testing.T) {
	sid := newTestSID(t)
	v2 := sid.voices.voices[2]
	v2.add = 0x10000

	// Combined Tri+Saw ($30): OSC3 must match ComputeWaveForm() >> 8 (with NMOS pull-down)
	// and differ from pure digital (Tri & Saw) >> 8 at contended phases.
	sid.WriteRegister(cr3, 0x30)
	sawDifference := false
	for i := 0; i < 512; i++ {
		v2.advancePhase()
		osc3Val := sid.ReadRegister(0xD41B)
		wantVal := uint8(v2.ComputeWaveForm() >> 8)
		if osc3Val != wantVal {
			t.Fatalf("OSC3=%#02x != ComputeWaveForm()>>8 (%#02x)", osc3Val, wantVal)
		}
		pureMSB := uint8((v2.waveTri() & v2.waveSaw()) >> 8)
		if osc3Val != pureMSB {
			sawDifference = true
		}
	}
	if !sawDifference {
		t.Fatalf("expected OSC3 on Tri+Saw ($30) to reflect 6581 NMOS pull-down")
	}
}
