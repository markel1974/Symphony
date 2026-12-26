package mos6581

import (
	"math"
	"testing"

	"github.com/markel1974/symphony/src/config"
)

type testClockSocket struct {
	cycle uint64
}

func (s *testClockSocket) Cycle() uint64 { return s.cycle }

type mockAudioPlayer struct {
	chunks [][]float32
}

func (m *mockAudioPlayer) Setup(_ *config.Config) error { return nil }
func (m *mockAudioPlayer) Write(buf *[]float32, samples int) {
	cp := make([]float32, samples)
	copy(cp, (*buf)[:samples])
	m.chunks = append(m.chunks, cp)
}

// newTestVoices builds a Voices instance without a real component factory.
func newTestVoices(t *testing.T) *Voices {
	t.Helper()
	return NewVoices(nil, nil, "test", 0)
}

// newTestSID builds a SID wired with real voices, filters, buffers, and dispatch tables.
func newTestSID(t *testing.T) *SID {
	t.Helper()
	sid := NewSID(nil, nil, "test", 0)
	sid.rastersPerFrame = SampleBufHalfSize
	sid.sampleBuf = make([]uint8, SampleBufSize)
	fragSize := SampleFreq / 50
	sid.audioSamplesPerVolumeStep = float64(fragSize) / float64(SampleBufHalfSize)
	sid.soundBuffer = make([]float32, fragSize)
	sid.voices = NewVoices(sid, nil, "test", 0)
	sid.filters = NewFilters()
	sid.writes = sid.createWriteRegister()
	sid.reads = sid.createReadRegister()
	sid.Reset()
	return sid
}

// TestUpdateResUsesUpperNibble verifies MOS 6581 $D417: bits 7-4 are RES3..RES0,
// while bits 3-0 are filter routing bits (FILTEX, FILT3..FILT1).
func TestUpdateResUsesUpperNibble(t *testing.T) {
	f := NewFilters()

	f.UpdateRes(0x50)
	if f.filterRes != 0x05 {
		t.Fatalf("UpdateRes(0x50): expected filterRes=0x05, got %#x", f.filterRes)
	}

	// Changing low nibble (filter routing) must not alter resonance.
	f.UpdateRes(0x57)
	if f.filterRes != 0x05 {
		t.Fatalf("UpdateRes(0x57): expected filterRes to stay 0x05, got %#x", f.filterRes)
	}

	f.UpdateRes(0xF0)
	if f.filterRes != 0x0F {
		t.Fatalf("UpdateRes(0xF0): expected filterRes=0x0F, got %#x", f.filterRes)
	}
}

// TestFilterCutoff11BitEncoding verifies $D415 (bits 2-0 = FC_LO) and $D416 (bits 7-0 = FC_HI)
// combine into the 11-bit cutoff (FC_HI << 3) | (FC_LO & 0x07), and Reset clears both bytes and mutes FilterNone.
func TestFilterCutoff11BitEncoding(t *testing.T) {
	sid := newTestSID(t)

	// Upper 5 bits of $D415 are unused and must be ignored.
	sid.WriteRegister(fcLO, 0xFD) // low 3 bits = 5
	sid.WriteRegister(fcHI, 0x80) // 128 << 3 = 1024
	if got, want := sid.filters.FilterIndex(), uint16((0x80<<3)|5); got != want {
		t.Fatalf("FilterIndex: got %d (%#x), want %d (%#x)", got, got, want, want)
	}

	sid.WriteRegister(fcLO, 0x07)
	sid.WriteRegister(fcHI, 0xFF)
	if got, want := sid.filters.FilterIndex(), uint16(2047); got != want {
		t.Fatalf("max FilterIndex: got %d, want %d", got, want)
	}

	// At Reset / FilterNone (LP=BP=HP=0), a voice routed to the filter must not pass unfiltered.
	sid.Reset()
	if sid.filters.FilterIndex() != 0 {
		t.Fatalf("FilterIndex after Reset: got %d, want 0", sid.filters.FilterIndex())
	}
	if out := sid.filters.Compute(100000); out != 0 {
		t.Fatalf("Filters.Compute with FilterNone after Reset: got %v, want 0", out)
	}
}

// TestNotchFilterZeroAtCutoff verifies LP+HP (Notch) mode has unity passband gain at DC
// and deep rejection right at the physical 6581 cutoff frequency f.CutoffHz().
func TestNotchFilterZeroAtCutoff(t *testing.T) {
	f := NewFilters()
	f.UpdateFreqLow(0, 0x00)
	f.UpdateFreqHigh(0, 0x60) // ~2.8 kHz
	f.UpdateType(uint8(FilterLp|FilterHp) << 4)

	// Steady DC input (1000) must settle to exact unity gain (1000).
	var dcOut float64
	for i := 0; i < 2000; i++ {
		dcOut = f.Compute(1000)
	}
	if math.Abs(dcOut-1000) > 1.0 {
		t.Fatalf("Notch filter DC gain out=%v, expected 1000", dcOut)
	}

	// Sine wave at f.CutoffHz() must be deeply attenuated by the LP+HP notch null.
	f.Reset()
	f.UpdateFreqHigh(0, 0x60)
	f.UpdateType(uint8(FilterLp|FilterHp) << 4)
	omega0 := 2.0 * math.Pi * f.CutoffHz() / float64(SampleFreq)
	var notchPeak float64
	for i := 0; i < 3000; i++ {
		sample := int32(math.Round(1000.0 * math.Cos(omega0*float64(i))))
		y := f.Compute(sample)
		if i > 1500 && math.Abs(y) > notchPeak {
			notchPeak = math.Abs(y)
		}
	}
	if notchPeak > 15.0 {
		t.Fatalf("Notch filter failed to reject cutoff frequency %.1f Hz: peak=%v, expected < 15", f.CutoffHz(), notchPeak)
	}
}

// TestSVFModesAndSimultaneousTapAdditivity verifies LP, BP, HP frequency selectivity and proves
// that combined modes (e.g. LP|BP|HP) equal the exact sum of the simultaneous physical integrator taps.
func TestSVFModesAndSimultaneousTapAdditivity(t *testing.T) {
	measurePeak := func(mode FilterType, freqHz float64, res uint8) float64 {
		f := NewFilters()
		f.UpdateFreqHigh(0, 0x58) // ~2.3 kHz cutoff
		f.UpdateRes(res << 4)
		f.UpdateType(uint8(mode) << 4)
		omega := 2.0 * math.Pi * freqHz / float64(SampleFreq)
		var peak float64
		for i := 0; i < 3000; i++ {
			s := int32(math.Round(10000.0 * math.Sin(omega*float64(i))))
			y := math.Abs(f.Compute(s))
			if i > 1500 && y > peak {
				peak = y
			}
		}
		return peak
	}

	// LP passes 200 Hz (~10000) and attenuates 14 kHz strongly.
	if lpLow, lpHigh := measurePeak(FilterLp, 200, 0), measurePeak(FilterLp, 14000, 0); lpLow < 9000 || lpHigh > 1000 {
		t.Fatalf("unexpected LP response: 200Hz=%v, 14kHz=%v", lpLow, lpHigh)
	}
	// HP attenuates 200 Hz strongly and passes 14 kHz.
	if hpLow, hpHigh := measurePeak(FilterHp, 200, 0), measurePeak(FilterHp, 14000, 0); hpLow > 500 || hpHigh < 8000 {
		t.Fatalf("unexpected HP response: 200Hz=%v, 14kHz=%v", hpLow, hpHigh)
	}

	// Resonance boost at cutoff: RES=15 must boost BP peak by > 3x compared to RES=0.
	refF := NewFilters()
	refF.UpdateFreqHigh(0, 0x58)
	fc := refF.CutoffHz()
	bpRes0 := measurePeak(FilterBp, fc, 0)
	bpRes15 := measurePeak(FilterBp, fc, 15)
	if bpRes15 < bpRes0*3.0 {
		t.Fatalf("expected strong 6581 resonance boost at %.1f Hz: res0=%v res15=%v", fc, bpRes0, bpRes15)
	}

	// Verify LP|BP|HP is the exact sum of LP + BP + HP from the same two-integrator state.
	fLP, fBP, fHP, fAll := NewFilters(), NewFilters(), NewFilters(), NewFilters()
	for _, flt := range []*Filters{fLP, fBP, fHP, fAll} {
		flt.UpdateFreqHigh(0, 0x70)
		flt.UpdateRes(0x80)
	}
	fLP.UpdateType(uint8(FilterLp) << 4)
	fBP.UpdateType(uint8(FilterBp) << 4)
	fHP.UpdateType(uint8(FilterHp) << 4)
	fAll.UpdateType(uint8(FilterLp|FilterBp|FilterHp) << 4)

	for i := 0; i < 500; i++ {
		in := int32(5000.0 * math.Sin(0.25*float64(i)))
		sumTaps := fLP.Compute(in) + fBP.Compute(in) + fHP.Compute(in)
		combined := fAll.Compute(in)
		if math.Abs(sumTaps-combined) > 1e-4 {
			t.Fatalf("sample %d: LP+BP+HP (%v) != combined tap (%v)", i, sumTaps, combined)
		}
	}
}

// TestSVFNonLinearSaturationStability verifies unconditional stability (no NaN/Inf/runaway)
// under maximum 3-voice full-scale drive, RES=15, and rapid full-range cutoff sweeps.
func TestSVFNonLinearSaturationStability(t *testing.T) {
	f := NewFilters()
	f.UpdateRes(0xF0) // max resonance (RES=15)
	f.UpdateType(uint8(FilterLp|FilterBp) << 4)

	const threeVoicesMax = int32(3 * 32767 * 255) // ~2.5e7
	for i := 0; i < 10000; i++ {
		// Sweep cutoff rapidly across full 11-bit range while driving square-wave extremes.
		fc := i % ResonanceSize
		f.UpdateFreqLow(0, uint8(fc&0x07))
		f.UpdateFreqHigh(0, uint8(fc>>3))
		in := threeVoicesMax
		if (i/12)%2 == 1 {
			in = -threeVoicesMax
		}
		y := f.Compute(in)
		if math.IsNaN(y) || math.IsInf(y, 0) || math.Abs(y) > float64(threeVoicesMax)*5.0 {
			t.Fatalf("SVF instability at step %d (fc=%d): y=%v", i, fc, y)
		}
	}
}

// TestModeVol3OFFAndFilterModes verifies $D418:
//   - bits 5 (BP) and 6 (HP) enable filters and NEVER mute Voice 1 or Voice 2;
//   - bit 7 (3OFF) disconnects Voice 3 only on its direct non-filtered path,
//     keeps Voice 3 audible when routed through the filter (FILT3=1), and
//     keeps Voice 3's oscillator running for OSC3 ($D41B) and Sync/RingMod.
func TestModeVol3OFFAndFilterModes(t *testing.T) {
	sid := newTestSID(t)

	// Enable LP + BP + HP + 3OFF + max volume: 0xFF.
	sid.WriteRegister(modeVol, 0xFF)
	if sid.voices.voices[0].ReadIsMuted() || sid.voices.voices[1].ReadIsMuted() {
		t.Fatalf("BP/HP bits in $D418 must never mute Voice 1 or Voice 2")
	}
	if !sid.voices.voices[2].ReadIsMuted() {
		t.Fatalf("bit 7 (3OFF) in $D418 must set mute on Voice 3")
	}
	if sid.volume != 0x0F {
		t.Fatalf("expected volume=0x0F, got %#x", sid.volume)
	}

	// Set Voice 3 to Sawtooth at non-zero frequency, sustain=max, gate=1, 3OFF=1, FILT3=0.
	sid.WriteRegister(freqHI3, 0x20)
	sid.WriteRegister(sr3, 0xF0)
	sid.WriteRegister(cr3, 0x21) // Sawtooth + Gate
	sid.voices.voices[2].egLevel = Max24BitValue

	filtered, nonFiltered := sid.voices.Compute()
	if filtered != 0 || nonFiltered != 0 {
		t.Fatalf("3OFF=1 with FILT3=0 must mute Voice 3 direct output: got filtered=%d nonFiltered=%d", filtered, nonFiltered)
	}
	if sid.voices.voices[2].count == 0 {
		t.Fatalf("Voice 3 oscillator must keep advancing even when 3OFF=1")
	}

	// Routing Voice 3 to the filter (FILT3=1, $D417 bit 2) bypasses 3OFF on real MOS 6581.
	sid.WriteRegister(resFilter, 0x04)
	filtered, nonFiltered = sid.voices.Compute()
	if filtered == 0 || nonFiltered != 0 {
		t.Fatalf("3OFF=1 with FILT3=1 must still route Voice 3 to filter: got filtered=%d nonFiltered=%d", filtered, nonFiltered)
	}

	// Clearing bit 7 unmutes Voice 3 direct path.
	sid.WriteRegister(resFilter, 0x00)
	sid.WriteRegister(modeVol, 0x6F) // HP + BP + vol 15, 3OFF=0
	if sid.voices.voices[2].ReadIsMuted() {
		t.Fatalf("3OFF=0 must clear Voice 3 mute")
	}
}

// TestWriteRegisterBusLatchAndReadOnlyRegisters verifies MOS 6581 register bus semantics:
//   - reading write-only ($00-$18) or unmapped ($1D-$1F) registers returns the last written bus byte,
//     which decays to 0x00 after sidBusLatchRasters raster lines;
//   - CPU writes to read-only POTX/POTY ($19-$1A) do not overwrite paddle positions.
func TestWriteRegisterBusLatchAndReadOnlyRegisters(t *testing.T) {
	sid := newTestSID(t)
	sid.SetPotX(0x42)
	sid.SetPotY(0x99)

	// Address mirroring ($D400+$20+cr3 -> cr3).
	sid.WriteRegister(0xD420+cr3, 0x11)
	if sid.registers[cr3] != 0x11 {
		t.Fatalf("expected registers[cr3]=0x11, got %#x", sid.registers[cr3])
	}
	// Reading a different write-only register returns the SID bus latch (0x11), not 0x00.
	if got := sid.ReadRegister(0xD400 + freqLO1); got != 0x11 {
		t.Fatalf("expected write-only read to return bus latch 0x11, got %#x", got)
	}

	// Writing to POTX ($D419) updates the bus latch to 0xAA, but MUST NOT overwrite POTX (0x42).
	sid.WriteRegister(0xD419, 0xAA)
	if got := sid.ReadRegister(0xD419); got != 0x42 {
		t.Fatalf("POTX overwritten by CPU write: got %#x, want 0x42", got)
	}
	if got := sid.ReadRegister(0xD41A); got != 0x99 {
		t.Fatalf("POTY mismatch: got %#x, want 0x99", got)
	}
	if got := sid.ReadRegister(0xD41D); got != 0xAA {
		t.Fatalf("unmapped $D41D should return bus latch 0xAA, got %#x", got)
	}

	// After sidBusLatchCycles (0x2000 = 8192 Phi2 cycles), the capacitive bus latch decays to 0x00.
	rastersToDecay := int(sidBusLatchCycles/palCyclesPerRaster) + 1
	for i := 0; i < rastersToDecay; i++ {
		sid.Prepare()
	}
	if got := sid.ReadRegister(0xD400 + cr3); got != 0x00 {
		t.Fatalf("expected bus latch to decay to 0x00, got %#x", got)
	}
}

// TestVoice0EGDispatch verifies writes to AD1 reach Voice 1's envelope generator.
func TestVoice0EGDispatch(t *testing.T) {
	sid := newTestSID(t)

	v := sid.voices.voices[0]
	sid.WriteRegister(ad1, 0xF0)
	if v.aAdd != egLut(0xF) || v.dSub != egLut(0) {
		t.Fatalf("WriteRegister(ad1, 0xF0): got aAdd=%#x dSub=%#x, want %#x / %#x",
			v.aAdd, v.dSub, egLut(0xF), egLut(0))
	}

	sid.WriteRegister(ad1, 0x23)
	if v.aAdd != egLut(0x2) || v.dSub != egLut(0x3) {
		t.Fatalf("WriteRegister(ad1, 0x23): got aAdd=%#x dSub=%#x, want %#x / %#x",
			v.aAdd, v.dSub, egLut(0x2), egLut(0x3))
	}
}

// TestHardSyncDirectionMatchesDatasheet verifies MOS 6581 Hard Sync routing:
// - CR1 SYNC=1 syncs Voice 1 to Voice 3 overflow;
// - CR2 SYNC=1 syncs Voice 2 to Voice 1 overflow;
// - CR3 SYNC=1 syncs Voice 3 to Voice 2 overflow.
func TestHardSyncDirectionMatchesDatasheet(t *testing.T) {
	vs := newTestVoices(t)

	// Enable SYNC on Voice 2 (voices[1]): Voice 1 (voices[0]) is its modulator.
	vs.WriteVoice1UpdateWaveForm(0, 0x03) // Gate=1, Sync=1 on Voice 2
	if vs.voices[1].sync != 1 || vs.voices[0].sync != 0 || vs.voices[2].sync != 0 {
		t.Fatalf("unexpected sync flags: v0=%d v1=%d v2=%d", vs.voices[0].sync, vs.voices[1].sync, vs.voices[2].sync)
	}

	// Below overflow boundary (count+add == Max24BitValue): Voice 2 must NOT reset.
	vs.voices[0].count = Max24BitValue - 1
	vs.voices[0].add = 1
	vs.voices[1].count = 0x123456
	vs.voices[2].count = 0x654321
	vs.voices[0].ComputeCount()
	if vs.voices[1].count != 0x123456 {
		t.Fatalf("Voice 2 should not reset at Max24BitValue without overflow, got %#x", vs.voices[1].count)
	}

	// Overflow Voice 1 (count+add > Max24BitValue): Voice 2 resets to 0, Voice 3 is untouched.
	vs.voices[0].count = Max24BitValue
	vs.voices[0].add = 2
	vs.voices[0].ComputeCount()
	if vs.voices[1].count != 0 {
		t.Fatalf("Voice 2 counter should reset to 0 on Voice 1 overflow, got %#x", vs.voices[1].count)
	}
	if vs.voices[2].count != 0x654321 {
		t.Fatalf("Voice 3 counter must remain untouched, got %#x", vs.voices[2].count)
	}
	if vs.voices[0].count != 1 {
		t.Fatalf("Voice 1 counter should wrap to 1, got %#x", vs.voices[0].count)
	}

	// Enable SYNC solely on Voice 1 (voices[0]): Voice 3 (voices[2]) overflow must reset Voice 1.
	vs.WriteVoice1UpdateWaveForm(0, 0x01) // clear Voice 2 sync
	vs.WriteVoice0UpdateWaveForm(0, 0x03) // set Voice 1 sync
	vs.voices[0].count = 0xABCDEF
	vs.voices[2].count = Max24BitValue
	vs.voices[2].add = 1
	vs.voices[2].ComputeCount()
	if vs.voices[0].count != 0 {
		t.Fatalf("Voice 1 counter should reset to 0 on Voice 3 overflow, got %#x", vs.voices[0].count)
	}
}

// TestSyncWithoutModulatedTargetDoesNotPanic verifies standalone Voice safety.
func TestSyncWithoutModulatedTargetDoesNotPanic(t *testing.T) {
	v := &Voice{sync: 1, count: Max24BitValue, add: 1}
	v.ComputeCount()
}

// TestWaveformsFullScaleAndZeroCentered verifies Triangle and Sawtooth span the full 16-bit
// range [0x0000, 0xFFFF] with near-zero DC mean, rather than half-scale or half-wave rectified.
func TestWaveformsFullScaleAndZeroCentered(t *testing.T) {
	var triMin, sawMin uint16 = 0xFFFF, 0xFFFF
	var triMax, sawMax uint16 = 0, 0
	var triSum, sawSum int64

	for i := 0; i < triTableSize; i++ {
		tv := _triTable8192[i]
		sv := _sawTable8192[i]
		if tv < triMin {
			triMin = tv
		}
		if tv > triMax {
			triMax = tv
		}
		if sv < sawMin {
			sawMin = sv
		}
		if sv > sawMax {
			sawMax = sv
		}
		triSum += int64(int16(tv ^ 0x8000))
		sawSum += int64(int16(sv ^ 0x8000))
	}

	if triMin != 0x0000 || triMax != 0xFFFF {
		t.Fatalf("Triangle range = [%#x, %#x], want [0x0000, 0xFFFF]", triMin, triMax)
	}
	if sawMin != 0x0000 || sawMax != 0xFFFF {
		t.Fatalf("Sawtooth range = [%#x, %#x], want [0x0000, 0xFFFF]", sawMin, sawMax)
	}
	// Second half of Sawtooth must ramp above 0x8000 (not collapse to 0).
	if _sawTable8192[6000] <= 0x8000 {
		t.Fatalf("Sawtooth second half collapsed: _sawTable8192[6000]=%#x", _sawTable8192[6000])
	}
	if triMean := math.Abs(float64(triSum) / float64(triTableSize)); triMean > 1.0 {
		t.Fatalf("Triangle signed DC mean = %v, want ~0", triMean)
	}
	if sawMean := math.Abs(float64(sawSum) / float64(sawTableSize)); sawMean > 1.0 {
		t.Fatalf("Sawtooth signed DC mean = %v, want ~0", sawMean)
	}
}

// TestNoiseLFSRClockedByBit19AndReadPure verifies Noise pitch depends on voice frequency
// and reading $D41B (OSC3) has no LFSR side effects.
func TestNoiseLFSRClockedByBit19AndReadPure(t *testing.T) {
	sid := newTestSID(t)
	v2 := sid.voices.voices[2]

	// Select Noise on Voice 3 with frequency = 0: LFSR must NOT advance.
	sid.WriteRegister(cr3, 0x80)
	initialLFSR := v2.noiseLFSR
	for i := 0; i < 100; i++ {
		v2.ComputeCount()
	}
	if v2.noiseLFSR != initialLFSR {
		t.Fatalf("Noise LFSR advanced with freq=0: got %#x, want %#x", v2.noiseLFSR, initialLFSR)
	}

	// Reading OSC3 ($D41B) repeatedly must not mutate noiseLFSR.
	oscA := sid.ReadRegister(0xD41B)
	oscB := sid.ReadRegister(0xD41B)
	if oscA != oscB || v2.noiseLFSR != initialLFSR {
		t.Fatalf("ReadRegister($D41B) mutated noise LFSR: oscA=%#x oscB=%#x lfsr=%#x", oscA, oscB, v2.noiseLFSR)
	}

	// With non-zero frequency, crossing bit 19 (0x080000) advances noiseLFSR.
	sid.WriteRegister(freqHI3, 0x40)
	for i := 0; i < 20; i++ {
		v2.ComputeCount()
	}
	if v2.noiseLFSR == initialLFSR {
		t.Fatalf("Noise LFSR did not advance with freq=$4000")
	}

	// WaveNone ($00) on Voice 3 must read 0x00 on OSC3 ($D41B), not 0x80.
	sid.WriteRegister(cr3, 0x00)
	if got := sid.ReadRegister(0xD41B); got != 0x00 {
		t.Fatalf("OSC3 with WaveNone: got %#x, want 0x00", got)
	}
}

// TestADSRSustainRaiseAndTestBitHardRestart verifies:
// 1) Raising Sustain while in EgDecay does NOT pop egLevel upward;
// 2) Setting TEST=1 does NOT freeze ADSR progression (Hard Restart CR=$08 drains envelope);
// 3) Pulse + TEST=1 outputs steady 0xFFFF regardless of modulator MSB.
func TestADSRSustainRaiseAndTestBitHardRestart(t *testing.T) {
	sid := newTestSID(t)
	v0 := sid.voices.voices[0]

	// Attack=0, Decay=0, Sustain=0: trigger note and let it decay to 0 while Gate=1.
	sid.WriteRegister(ad1, 0x00)
	sid.WriteRegister(sr1, 0x00)
	sid.WriteRegister(cr1, 0x41) // Pulse + Gate
	for i := 0; i < 1000; i++ {
		v0.ComputeEnvelopeGenerators()
	}
	if v0.egState != EgDecay || v0.egLevel != 0 {
		t.Fatalf("expected decayed sustain=0 state (EgDecay, egLevel=0), got state=%d level=%#x", v0.egState, v0.egLevel)
	}

	// Raise Sustain to 0xF while Gate=1: egLevel must stay 0, NOT jump to 0xFFFFFF!
	sid.WriteRegister(sr1, 0xF0)
	v0.ComputeEnvelopeGenerators()
	if v0.egLevel != 0 {
		t.Fatalf("raising Sustain during EgDecay caused volume pop: egLevel=%#x, want 0", v0.egLevel)
	}

	// Attack up to full volume, then write CR=$48 (Pulse + TEST=1, Gate=0 -> Hard Restart).
	v0.egLevel = Max24BitValue
	v0.egState = EgDecay
	sid.WriteRegister(sr1, 0x00) // fastest release
	sid.WriteRegister(cr1, 0x48) // Pulse + TEST=1, Gate=0

	// Pulse test output must be steady 0xFFFF regardless of Voice 3's MSB.
	sid.voices.voices[2].count = 0x000000
	if got := v0.ComputeWaveForm(); got != 0xFFFF {
		t.Fatalf("Pulse+TEST with modBy MSB=0: got %#x, want 0xFFFF", got)
	}
	sid.voices.voices[2].count = 0x800000
	if got := v0.ComputeWaveForm(); got != 0xFFFF {
		t.Fatalf("Pulse+TEST with modBy MSB=1: got %#x, want 0xFFFF", got)
	}

	// ADSR must release all the way to 0 even while TEST=1!
	for i := 0; i < 5000; i++ {
		v0.ComputeEnvelopeGenerators()
	}
	if v0.egLevel != 0 || v0.egState != EgIdle {
		t.Fatalf("ADSR failed to release while TEST=1: state=%d level=%#x", v0.egState, v0.egLevel)
	}
}

// TestD418VolumeDigiProducesAudioWhenVoicesSilent verifies MOS 6581 $D418 4-bit digi
// modulation produces non-zero AC-coupled audio even with all three voices silent.
func TestD418VolumeDigiProducesAudioWhenVoicesSilent(t *testing.T) {
	sid := newTestSID(t)

	// Silent frame at volume=0 must produce exact zeros.
	for r := 0; r < SampleBufHalfSize; r++ {
		sid.Prepare()
	}
	sid.Update()
	for i, s := range sid.soundBuffer {
		if s != 0 {
			t.Fatalf("silent frame sample[%d]=%v, want 0", i, s)
		}
	}

	// Modulate $D418 between 0x0F and 0x00 every 8 raster lines with all voices idle.
	for r := 0; r < SampleBufHalfSize; r++ {
		if (r/8)%2 == 0 {
			sid.WriteRegister(modeVol, 0x0F)
		} else {
			sid.WriteRegister(modeVol, 0x00)
		}
		sid.Prepare()
	}
	sid.Update()

	var peak float32
	for _, s := range sid.soundBuffer {
		a := float32(math.Abs(float64(s)))
		if a > peak {
			peak = a
		}
	}
	if peak < 0.05 || peak > 0.5 {
		t.Fatalf("expected audible 6581 $D418 digi peak in [0.05, 0.5], got %v", peak)
	}
}

// TestLazyCatchUpMidFrameRegisterWrites verifies that mid-frame register changes are synthesized
// at their exact cycle position within the video frame rather than deferred to VBlank.
func TestLazyCatchUpMidFrameRegisterWrites(t *testing.T) {
	clock := &testClockSocket{}
	player := &mockAudioPlayer{}
	sid := NewSID(nil, nil, "test", 0)
	if err := sid.Bind(clock, 50, 312); err != nil {
		t.Fatalf("Bind failed: %v", err)
	}
	sid.player = player

	// First half of PAL frame (9828 cycles -> 441 samples): completely silent (volume = 0).
	clock.cycle = sid.cyclesPerFrame / 2

	// At exact mid-frame, start Voice 1 Pulse (50% duty, max sustain, fastest attack) at max volume.
	sid.WriteRegister(freqHI1, 0x10)
	sid.WriteRegister(pwHI1, 0x08)
	sid.WriteRegister(ad1, 0x00)
	sid.WriteRegister(sr1, 0xF0)
	sid.WriteRegister(modeVol, 0x0F)
	sid.WriteRegister(cr1, 0x41)

	// Advance to VBlank (19656 cycles -> 882 samples total).
	clock.cycle = sid.cyclesPerFrame
	sid.Update()

	if len(player.chunks) != 1 || len(player.chunks[0]) != 882 {
		t.Fatalf("expected 1 chunk of 882 samples, got %d chunks", len(player.chunks))
	}
	chunk := player.chunks[0]
	for i := 0; i < 441; i++ {
		if chunk[i] != 0 {
			t.Fatalf("first half sample[%d]=%v, expected silence (0) before mid-frame write", i, chunk[i])
		}
	}
	var secondHalfPeak float32
	for i := 441; i < 882; i++ {
		a := float32(math.Abs(float64(chunk[i])))
		if a > secondHalfPeak {
			secondHalfPeak = a
		}
	}
	if secondHalfPeak < 0.05 {
		t.Fatalf("second half peak=%v, expected audible tone after mid-frame write", secondHalfPeak)
	}
}

// TestLazyCatchUpMidFrameOSC3AndENV3Reads verifies that CPU reads of $D41B (OSC3) and $D41C (ENV3)
// advance Voice 3's oscillator and envelope on-demand mid-frame without waiting for VBlank.
func TestLazyCatchUpMidFrameOSC3AndENV3Reads(t *testing.T) {
	clock := &testClockSocket{}
	sid := NewSID(nil, nil, "test", 0)
	if err := sid.Bind(clock, 50, 312); err != nil {
		t.Fatalf("Bind failed: %v", err)
	}

	// Voice 3: Sawtooth, freq=$2000, fastest attack (AD=$00), max sustain (SR=$F0), Gate=1.
	sid.WriteRegister(freqHI3, 0x20)
	sid.WriteRegister(ad3, 0x00)
	sid.WriteRegister(sr3, 0xF0)
	sid.WriteRegister(cr3, 0x21)

	osc0 := sid.ReadRegister(0xD41B)
	env0 := sid.ReadRegister(0xD41C)

	// Advance 1000 clock cycles mid-frame (no Update / no Prepare).
	clock.cycle += 1000
	osc1 := sid.ReadRegister(0xD41B)
	env1 := sid.ReadRegister(0xD41C)

	if osc1 == osc0 {
		t.Fatalf("OSC3 ($D41B) stayed frozen mid-frame: osc0=%#x osc1=%#x", osc0, osc1)
	}
	if env1 <= env0 {
		t.Fatalf("ENV3 ($D41C) did not attack mid-frame: env0=%#x env1=%#x", env0, env1)
	}
}

// TestLazyCatchUpDriftFreeAndSubRasterDigi verifies:
// 1) High-rate sub-raster (< 63 cycles) digi writes on $D418 are captured by lazy catch-up;
// 2) Arbitrary irregular mid-frame accesses across 10 PAL frames emit exact 10x882 sample chunks with zero drift.
func TestLazyCatchUpDriftFreeAndSubRasterDigi(t *testing.T) {
	clock := &testClockSocket{}
	player := &mockAudioPlayer{}
	sid := NewSID(nil, nil, "test", 0)
	if err := sid.Bind(clock, 50, 312); err != nil {
		t.Fatalf("Bind failed: %v", err)
	}
	sid.player = player

	const frames = 10
	for f := uint64(0); f < frames; f++ {
		frameStart := f * sid.cyclesPerFrame
		// Perform sub-raster $D418 writes every 25 cycles (2.5x faster than a 63-cycle raster line!).
		for offset := uint64(0); offset < sid.cyclesPerFrame; offset += 25 {
			clock.cycle = frameStart + offset
			if (offset/25)%2 == 0 {
				sid.WriteRegister(modeVol, 0x0F)
			} else {
				sid.WriteRegister(modeVol, 0x00)
			}
		}
		clock.cycle = (f + 1) * sid.cyclesPerFrame
		sid.Update()
	}

	if len(player.chunks) != frames {
		t.Fatalf("expected %d drift-free chunks, got %d", frames, len(player.chunks))
	}
	if sid.soundWritePos != 0 || sid.cycleAcc != 0 {
		t.Fatalf("residual drift after %d exact frames: soundWritePos=%d cycleAcc=%d",
			frames, sid.soundWritePos, sid.cycleAcc)
	}
}
