package mos6581

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// WaveFormType represents the type of waveform used in a synthesizer voice.

// WaveNone represents no waveform.
// WaveTri represents a triangle waveform.
// WaveSaw represents a sawtooth waveform.
// WaveTriSaw represents a combination of triangle and sawtooth waveforms.
// WaveRect represents a rectangular waveform.
// WaveTriRect represents a combination of triangle and rectangular waveforms.
// WaveSawRect represents a combination of sawtooth and rectangular waveforms.
// WaveTriSawRect represents a combination of triangle, sawtooth, and rectangular waveforms.
// WaveNoise represents a noise waveform.
const (
	WaveNone = iota
	WaveTri
	WaveSaw
	WaveTriSaw
	WaveRect
	WaveTriRect
	WaveSawRect
	WaveTriSawRect
	WaveNoise
)

// DefaultNoiseLFSR represents the default value for a 24-bit Linear Feedback Shift Register (LFSR).
// Max24BitValue is the maximum value that can be represented in 24 bits.
const (
	DefaultNoiseLFSR = 0x7FFFFF
	Max24BitValue    = 0xFFFFFF
)

// EGState represents the state of an envelope generator in a synthesized voice module.

// EgIdle represents the idle state in the envelope generator.
// EgAttack represents the attack state in the envelope generator.
// EgDecay represents the decay state in the envelope generator.
// EgRelease represents the release state in the envelope generator.
const (
	EgIdle = iota
	EgAttack
	EgDecay
	EgRelease
)

// Voice represents a synthesizer voice with properties for waveform, modulation, frequency, and envelope generation.
type Voice struct {
	*component.BaseComponent
	reflect      *VoiceReflect
	number       uint8  // number represents the numerical identifier of the voice in the synthesizer.
	wave         int    // Selected waveform
	egState      int    // Current state of EG
	modBy        *Voice // Voice that modulates this one
	modTo        *Voice // Voice that is modulated by this one
	count        uint32 // Counter for waveform generator, 8.16 fixed
	add          uint32 // Added to the counter in every frame
	freq         uint16 // SID frequency value
	pw           uint16 // SID pulse-width value
	aAdd         uint32 // EG parameters
	dSub         uint32 // dSub is the decrement value for the decay phase of the envelope generator.
	sLevel       uint32 // sLevel represents the sustain level of the envelope generator.
	rSub         uint32 // rSub is the decrement value for the release phase of the envelope generator.
	egLevel      uint32 // Current EG level, 8.16 fixed
	egRem        uint32 // Remainder accumulator for exponential decay/release division
	gate         uint8  // EG gate bit
	ring         uint8  // Ring modulation bit
	test         uint8  // Test bit
	filter       uint8  // Flag: Voice filtered
	sync         uint8  // Hard sync bit (CR bit 1): when set on this voice, modBy's overflow resets this voice's counter
	noiseLFSR    uint32
	mute         bool
	waveForm     []func() uint16
	waveFormTest []func() uint16
	eg           []func()
}

// NewVoice creates and initializes a new Voice instance with the specified number and default parameters.
// It sets up envelope generation, waveform generation, and test waveforms for the voice.
func NewVoice(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Voice {
	v := &Voice{
		BaseComponent: component.NewBaseComponent(),
		number:        uint8(instance),
		wave:          0,
		egState:       0,
		modBy:         nil,
		modTo:         nil,
		count:         0,
		add:           0,
		freq:          0,
		pw:            0,
		aAdd:          0,
		dSub:          0,
		sLevel:        0,
		rSub:          0,
		egLevel:       0,
		gate:          0,
		ring:          0,
		test:          0,
		filter:        0,
		sync:          0,
		noiseLFSR:     DefaultNoiseLFSR,
		mute:          false,
	}
	v.reflect = NewVoiceReflect(v, factory, parent, "voice", instance, references.IdInternalComponent(label, instance, "Voice"))
	v.eg = v.buildEnvelopeGenerator()
	v.waveForm = v.buildWaveForm()
	v.waveFormTest = v.buildWaveFormTest()
	return v
}

// Setup initializes the Voice instance and prepares it for operation, returning an error if the setup fails.
func (v *Voice) Setup() error {
	return nil
}

// Connect establishes a connection to the voice service and returns an error if the connection fails.
func (v *Voice) Connect() error {
	return nil
}

// EmulationRequired determines if emulation is required for the voice instance and returns a boolean value.
func (v *Voice) EmulationRequired() bool {
	return false
}

// Emulate triggers the simulated behavior or action specific to the Voice instance.
func (v *Voice) Emulate() {
}

// Internal checks if the voice instance is configured for internal usage and returns a boolean result.
func (v *Voice) Internal() bool {
	return true
}

// Reset reinitializes all properties of the Voice object to their default states.
func (v *Voice) Reset() {
	v.wave = WaveNone
	v.egState = EgIdle
	v.add = 0
	v.count = 0
	v.pw = 0
	v.freq = 0
	v.sLevel = 0
	v.egLevel = 0
	v.egRem = 0
	v.rSub = egLut(0)
	v.dSub = egLut(0)
	v.aAdd = egLut(0)
	v.test = 0
	v.ring = 0
	v.gate = 0
	v.sync = 0
	v.filter = 0
	v.noiseLFSR = DefaultNoiseLFSR
	v.mute = false
}

// JoinVoice links the current Voice instance to another Voice instance by assigning modBy and modTo properties.
func (v *Voice) JoinVoice(modBy *Voice, modTo *Voice) {
	v.modBy = modBy
	v.modTo = modTo
}

// ReadIsMuted checks if the voice is currently in a muted state and returns true if muted, otherwise false.
func (v *Voice) ReadIsMuted() bool {
	return v.mute
}

// ReadEgLevel returns the current envelope generator level of the Voice as uint32.
func (v *Voice) ReadEgLevel() uint32 {
	return v.egLevel
}

// ReadFilter returns the filter value associated with the Voice instance as an unsigned 8-bit integer.
func (v *Voice) ReadFilter() uint8 {
	return v.filter
}

func (v *Voice) WriteMute(m bool) {
	v.mute = m
}

// WriteFilter sets the filter value for the Voice instance.
func (v *Voice) WriteFilter(f uint8) {
	v.filter = f
}

// WriteFreqA updates the lower 8 bits of the frequency value and recalculates the additive frequency increment.
func (v *Voice) WriteFreqA(data uint8) {
	v.freq = (v.freq & 0xff00) | uint16(data)
	v.add = uint32(float64(v.freq) * Frequency / SampleFreq)
}

// WriteFreqB updates the high byte of the frequency value and recalculates the added value based on the updated frequency.
func (v *Voice) WriteFreqB(data uint8) {
	v.freq = (v.freq & 0xff) | (uint16(data) << 8)
	v.add = uint32(float64(v.freq) * Frequency / SampleFreq)
}

// WritePulseWidthA updates the lower 8 bits of the pulse width (pw) with the provided 8-bit data value.
func (v *Voice) WritePulseWidthA(data uint8) {
	v.pw = (v.pw & 0x0f00) | uint16(data)
}

// WritePulseWidthB updates the high nibble of the pulse width value using the provided 8-bit data.
func (v *Voice) WritePulseWidthB(data uint8) {
	v.pw = (v.pw & 0xff) | ((uint16(data) & 0xf) << 8)
}

// WriteWaveForm updates the waveform type and state flags based on the provided data byte.
// It adjusts gate, sync, ring, and test flags and manages the envelope generator's state accordingly.
func (v *Voice) WriteWaveForm(data uint8) {
	v.wave = int(data>>4) & 0xf
	gate := uint8(0)
	ring := uint8(0)
	test := uint8(0)
	sync := uint8(0)
	if (data & 1) != 0 {
		gate = 1
	}
	if (data & 2) != 0 {
		sync = 1
	}
	if (data & 4) != 0 {
		ring = 1
	}
	if (data & 8) != 0 {
		test = 1
	}
	if gate != v.gate {
		if gate != 0 {
			v.egState = EgAttack
			v.egRem = 0
		} else {
			if v.egState != EgIdle {
				v.egState = EgRelease
			}
		}
	}
	v.gate = gate
	v.sync = sync
	v.ring = ring
	if test != v.test {
		v.test = test
		if v.test != 0 {
			v.count = 0
			v.noiseLFSR = DefaultNoiseLFSR
		}
	}
}

// WriteEnvelopeGenerators updates the envelope generator parameters based on the provided data.
// The method computes attack and decay values using the egLut function and updates the relevant fields.
func (v *Voice) WriteEnvelopeGenerators(data uint8) {
	v.aAdd = egLut(data >> 4)
	v.dSub = egLut(data)
}

// WriteSustainLevel adjusts the sustain level and release sublevel of the voice based on the provided data value.
func (v *Voice) WriteSustainLevel(data uint8) {
	v.sLevel = (uint32(data) >> 4) * 0x111111
	v.rSub = egLut(data)
}

// stepNoiseLFSR clocks the 23-bit SID noise LFSR once using feedback taps at bits 22 and 17.
func (v *Voice) stepNoiseLFSR() {
	var feedback uint32
	if v.test != 0 {
		feedback = 1
	} else {
		msb := (v.noiseLFSR >> 22) & 1
		tapBit := (v.noiseLFSR >> 17) & 1
		feedback = msb ^ tapBit
	}
	v.noiseLFSR = ((v.noiseLFSR << 1) | feedback) & DefaultNoiseLFSR
}

// advancePhase advances the 24-bit phase accumulator and clocks the noise LFSR on every
// 0 -> 1 transition of accumulator bit 19 (0x080000). It reports whether the 24-bit accumulator overflowed.
func (v *Voice) advancePhase() bool {
	if v.test == 0 {
		prev := v.count
		next := prev + v.add
		steps := ((prev + 0x080000 + v.add) >> 20) - ((prev + 0x080000) >> 20)
		for i := uint32(0); i < steps; i++ {
			v.stepNoiseLFSR()
		}
		overflow := next > Max24BitValue
		v.count = next & Max24BitValue
		return overflow
	}
	v.count &= Max24BitValue
	return false
}

// applySync resets the modulated target voice's phase accumulator if that target voice has SYNC enabled.
func (v *Voice) applySync() {
	if v.modTo != nil && v.modTo.sync != 0 {
		v.modTo.count = 0
	}
}

// isSilentWave reports whether the selected waveform index produces no AC audio output.
func (v *Voice) isSilentWave() bool {
	return v.wave == WaveNone || v.wave > WaveNoise
}

// ComputeCount updates the count value for a Voice instance based on test, noise bit-19 edges, and hard sync.
func (v *Voice) ComputeCount() {
	if v.advancePhase() {
		v.applySync()
	}
}

// ComputeEnvelopeGenerators evaluates and progresses the envelope generators based on the current state.
// On real MOS 6581 hardware, the TEST bit only controls the oscillator/LFSR and never freezes the ADSR envelope.
func (v *Voice) ComputeEnvelopeGenerators() {
	v.eg[v.egState]()
}

// ComputeWaveForm generates and returns a waveform value based on the current wave index and test mode of the voice.
func (v *Voice) ComputeWaveForm() uint16 {
	idx := v.wave
	if v.test != 0 {
		return v.waveFormTest[idx]()
	}
	return v.waveForm[idx]()
}

// buildEnvelopeGenerator constructs the envelope generator functions and initializes them for attack, decay, release, and idle states.
func (v *Voice) buildEnvelopeGenerator() []func() {
	eg := make([]func(), 0xf)
	defaultFn := func() {}
	for x := range eg {
		eg[x] = defaultFn
	}
	eg[EgAttack] = func() {
		v.egLevel += v.aAdd
		if v.egLevel > Max24BitValue {
			v.egLevel = Max24BitValue
			v.egRem = 0
			v.egState = EgDecay
		}
	}
	eg[EgDecay] = func() {
		if v.egLevel <= v.sLevel {
			// Hold current level if already at or below sustain (never jump upward when SR is raised).
			return
		}
		div := uint32(eGDRDivLut(v.egLevel))
		num := v.dSub + v.egRem
		step := num / div
		v.egRem = num % div
		if step >= v.egLevel || v.egLevel-step <= v.sLevel {
			v.egLevel = v.sLevel
			v.egRem = 0
		} else {
			v.egLevel -= step
		}
	}
	eg[EgRelease] = func() {
		div := uint32(eGDRDivLut(v.egLevel))
		num := v.rSub + v.egRem
		step := num / div
		v.egRem = num % div
		if step >= v.egLevel {
			v.egLevel = 0
			v.egRem = 0
			v.egState = EgIdle
		} else {
			v.egLevel -= step
		}
	}
	eg[EgIdle] = func() {
		v.egLevel = 0
		v.egRem = 0
	}
	return eg
}

// buildWaveFormTest initializes and returns a slice of functions used to generate different waveform test patterns for a voice.
func (v *Voice) buildWaveFormTest() []func() uint16 {
	waveFormTest := make([]func() uint16, 0xf+1)
	zeroFn := func() uint16 {
		return 0x0000
	}
	for x := range waveFormTest {
		waveFormTest[x] = zeroFn
	}
	waveFormTest[WaveTri] = v.waveTriTest
	waveFormTest[WaveSaw] = v.waveSawTest
	waveFormTest[WaveRect] = v.waveRectTest
	waveFormTest[WaveTriSaw] = func() uint16 { return v.waveTriTest() & v.waveSawTest() }
	waveFormTest[WaveTriRect] = func() uint16 { return v.waveTriTest() & v.waveRectTest() }
	waveFormTest[WaveSawRect] = func() uint16 { return v.waveSawTest() & v.waveRectTest() }
	waveFormTest[WaveTriSawRect] = func() uint16 { return v.waveTriTest() & v.waveSawTest() & v.waveRectTest() }
	waveFormTest[WaveNoise] = v.waveNoiseTest
	return waveFormTest
}

// buildWaveForm initializes and returns a slice of waveform generator functions for different wave types.
func (v *Voice) buildWaveForm() []func() uint16 {
	waveForm := make([]func() uint16, 0xf+1)
	defaultFn := func() uint16 {
		return 0x0000
	}
	for x := range waveForm {
		waveForm[x] = defaultFn
	}
	waveForm[WaveTri] = v.waveTri
	waveForm[WaveSaw] = v.waveSaw
	waveForm[WaveRect] = v.waveRect
	waveForm[WaveTriSaw] = v.waveTriSaw
	waveForm[WaveTriRect] = v.waveTriRect
	waveForm[WaveSawRect] = v.waveSawRect
	waveForm[WaveTriSawRect] = v.waveTriSawRect
	waveForm[WaveNoise] = v.waveNoise
	return waveForm
}

// waveTri generates a triangular waveform based on the current count and modulation ring settings.
func (v *Voice) waveTri() uint16 {
	if v.ring != 0 && v.modBy != nil {
		count := v.count ^ (v.modBy.count & 0x800000)
		return triLut(count)
	}
	return triLut(v.count)
}

// waveSaw generates a sawtooth waveform based on the current count value and returns its corresponding uint16 value.
func (v *Voice) waveSaw() uint16 {
	return sawLut(v.count)
}

// waveRect generates a rectangular waveform by comparing the upper 12 bits of the 24-bit counter with the 12-bit pulse width threshold.
func (v *Voice) waveRect() uint16 {
	if (v.count >> 12) >= uint32(v.pw) {
		return 0xffff
	}
	return 0x0000
}

// nmosBusPull models the analog interaction of the real 6581 oscillator bus.
// On silicon, the waveforms of a voice are ANDed on a shared NMOS transistor
// bus, not with an ideal digital gate: when a bit of the bus is pulled to zero,
// the same transistor drags the two adjacent bits down with it, which is the
// source of the 6581's characteristic "nasal/thin" combined-wave timbre.
//
// The effect is modelled on the raw 16-bit waveform word as a single-pass
// pull-down: each zero bit clears itself plus the bits immediately on either
// side (the kernel spreads the contention outward exactly once, the way a
// single bus transaction would). The digital waveform read from $D41B (OSC3)
// is deliberately left untouched: only the audio path is affected.
func nmosBusPull(word uint16) uint16 {
	zeros := ^word & 0xffff
	// Kernel [1,1,1]: a zero bit pulls itself and its two neighbours low.
	mask := zeros | (zeros << 1) | (zeros >> 1)
	return word & (^mask) & 0xffff
}

// waveTriSaw generates a combination waveform by bitwise ANDing triangle and sawtooth waveforms.
func (v *Voice) waveTriSaw() uint16 {
	return nmosBusPull(v.waveTri() & v.waveSaw())
}

// waveTriRect combines the outputs of waveTri and waveRect methods using a bitwise AND operation and returns the result.
func (v *Voice) waveTriRect() uint16 {
	return nmosBusPull(v.waveTri() & v.waveRect())
}

// waveSawRect combines waveSaw and waveRect result with a bitwise AND operation and return the resulting value.
func (v *Voice) waveSawRect() uint16 {
	return nmosBusPull(v.waveSaw() & v.waveRect())
}

// waveTriSawRect generates a combined wave by applying a bitwise AND operation on tri, saw, and rect waveforms.
func (v *Voice) waveTriSawRect() uint16 {
	return nmosBusPull(v.waveTri() & v.waveSaw() & v.waveRect())
}

// waveNoise extracts the 8 hardware output tap bits (20, 18, 14, 11, 9, 5, 2, 0) from the 23-bit noise LFSR
// without mutating LFSR state (LFSR stepping is driven by accumulator bit 19 in advancePhase).
func (v *Voice) waveNoise() uint16 {
	lfsr := v.noiseLFSR
	out8 := (((lfsr >> 20) & 1) << 7) |
		(((lfsr >> 18) & 1) << 6) |
		(((lfsr >> 14) & 1) << 5) |
		(((lfsr >> 11) & 1) << 4) |
		(((lfsr >> 9) & 1) << 3) |
		(((lfsr >> 5) & 1) << 2) |
		(((lfsr >> 2) & 1) << 1) |
		(lfsr & 1)
	return scale12To16(uint16(out8) << 4)
}

// waveTriTest evaluates the triangle waveform while TEST holds the voice accumulator at 0 (still allowing ring modulation).
func (v *Voice) waveTriTest() uint16 {
	return v.waveTri()
}

// waveSawTest evaluates the sawtooth waveform while TEST holds the voice accumulator at 0.
func (v *Voice) waveSawTest() uint16 {
	return v.waveSaw()
}

// waveRectTest returns 0xFFFF: on real MOS 6581 hardware, TEST=1 forces the pulse waveform output latch high.
func (v *Voice) waveRectTest() uint16 {
	return 0xffff
}

// waveNoiseTest returns the current noise DAC output from the LFSR state when TEST=1.
func (v *Voice) waveNoiseTest() uint16 {
	return v.waveNoise()
}

// sawPulseCorrection returns the PolyBLEP correction for the audio path of a
// saw/pulse oscillator, expressed in the same signed 16-bit DAC units used by
// ComputeWaveForm outputs (0x8000 = silence). It is applied on top of the naive
// waveform when synthesizing samples so that sharp saw/pulse edges are smoothed
// before the analog mixer/filter path; the digital waveform read from $D41B
// (ComputeWaveForm) is left untouched.
//
// The correction only fires when the voice oscillator wraps its 24-bit phase
// accumulator within the current audio sample, and only for waveforms with
// hard transitions: saw, pulse, and every combination that includes them.
//
// The accumulator is a 16.8 fixed-point ramp: one full turn spans 2^24 counts,
// and add is the per-sample step (freq * Frequency / SampleFreq), so the phase
// width of one sample is dt = add / 2^24. When bit 19's 0->1 transition (the
// wrap detector, same expression advancePhase uses) fires, the naive saw/pulse
// jumps by two full scales; the quadratic polyBLEP pulse centered on that jump
// removes the aliasing while keeping the wave continuous.
func (v *Voice) sawPulseCorrection() float64 {
	if v.test != 0 {
		return 0
	}
	switch v.wave {
	case WaveSaw, WaveRect, WaveTriSaw, WaveSawRect, WaveTriSawRect:
	default:
		return 0
	}
	// Number of accumulator wraps crossed this sample: each wrap is one
	// 0->1 transition of bit 19 and one discontinuity to correct.
	wraps := ((v.count + 0x080000 + v.add) >> 20) - ((v.count + 0x080000) >> 20)
	if wraps == 0 {
		return 0
	}
	dt := float64(v.add) / 16777216.0
	if dt <= 0 || dt >= 1 {
		return 0
	}
	// Phase at the moment of the last wrap: the wrap lands exactly on
	// accumulator 0, so subtracting the wrapped turns from the current
	// count leaves the fractional phase reached after the wrap.
	phase := float64((v.count-uint32(wraps)*0x01000000)&Max24BitValue) / 16777216.0
	c := polyBlep(phase, dt)
	// Scale from normalized [-1, 1] to signed 16-bit DAC units.
	return c * 32768.0
}

// polyBlep returns the polyBLEP correction pulse for a waveform discontinuity.
//
// The naive sawtooth (2*phase - 1) jumps down by 2 when the phase wraps from
// 1 back to 0. A band-limited version replaces that jump with a smooth
// quadratic transition spanning one sample on each side of the wrap, passing
// through zero at the discontinuity. The correction c added to the naive wave
// is:
//
//	phase in [0, dt):    c = (1 - phase/dt)^2       (+1 at the edge, decaying to 0)
//	phase in (1-dt, 1]:  c = -((phase - (1-dt))/dt)^2  (0 growing to -1)
//
// so that band = naive + c is continuous: band(0) = band(1) = 0. The polynomial
// has zero derivative at the outer boundary of each half, giving the classic
// polyBLEP shape. dt is the phase width of one sample (frequency / sample rate).
func polyBlep(phase, dt float64) float64 {
	if phase < dt {
		x := phase / dt
		y := 1.0 - x
		return y * y
	}
	if phase > 1.0-dt {
		x := (phase - 1.0 + dt) / dt
		return -x * x
	}
	return 0.0
}
