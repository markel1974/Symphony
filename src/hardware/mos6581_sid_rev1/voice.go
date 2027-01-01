package mos6581

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// WaveFormType represents the type of waveform used in a synthesizer voice.
//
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
//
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
	reflect   *VoiceReflect
	number    uint8  // number represents the numerical identifier of the voice in the synthesizer.
	wave      int    // Selected waveform
	egState   int    // Current state of EG
	modBy     *Voice // Voice that modulates this one
	modTo     *Voice // Voice that is modulated by this one
	count     uint32 // Counter for waveform generator, 8.16 fixed
	add       uint32 // Added to the counter in every frame
	freq      uint16 // SID frequency value
	pw        uint16 // SID pulse-width value
	aAdd      uint32 // EG parameters
	dSub      uint32 // dSub is the decrement value for the decay phase of the envelope generator.
	sLevel    uint32 // sLevel represents the sustain level of the envelope generator.
	rSub      uint32 // rSub is the decrement value for the release phase of the envelope generator.
	egLevel   uint32 // Current EG level, 8.16 fixed
	egRem     uint32 // Remainder accumulator for exponential decay/release division
	gate      uint8  // EG gate bit
	ring      uint8  // Ring modulation bit
	test      uint8  // Test bit
	filter    uint8  // Flag: Voice filtered
	sync      uint8  // Hard sync bit (CR bit 1): when set on this voice, modBy's overflow resets this voice's counter
	noiseLFSR uint32
	mute      bool
}

// NewVoice creates and initializes a new Voice instance with the specified number and default parameters.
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
	v.BaseComponent.Register(factory, parent, "voice", instance, v, references.IdInternalComponent(label, instance, "Voice"))
	v.reflect = NewVoiceReflect(v)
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
//
//go:nosplit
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
//
//go:nosplit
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
//
//go:nosplit
func (v *Voice) applySync() {
	if v.modTo != nil && v.modTo.sync != 0 {
		v.modTo.count = 0
	}
}

// isSilentWave reports whether the selected waveform index produces no AC audio output.
//
//go:nosplit
func (v *Voice) isSilentWave() bool {
	return v.wave == WaveNone || v.wave > WaveNoise
}

// ComputeCount updates the count value for a Voice instance based on test, noise bit-19 edges, and hard sync.
//
//go:nosplit
func (v *Voice) ComputeCount() {
	if v.advancePhase() {
		v.applySync()
	}
}

// ComputeEnvelopeGenerators evaluates and progresses the envelope generators based on the current state.
// On real MOS 6581 hardware, the TEST bit only controls the oscillator/LFSR and never freezes the ADSR envelope.
//
//go:nosplit
func (v *Voice) ComputeEnvelopeGenerators() {
	switch v.egState {
	case EgAttack:
		v.egLevel += v.aAdd
		if v.egLevel > Max24BitValue {
			v.egLevel = Max24BitValue
			v.egRem = 0
			v.egState = EgDecay
		}
	case EgDecay:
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
	case EgRelease:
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
	default: // EgIdle
		v.egLevel = 0
		v.egRem = 0
	}
}

// ComputeWaveForm generates and returns a waveform value based on the current wave index and test mode of the voice.
//
//go:nosplit
func (v *Voice) ComputeWaveForm() uint16 {
	if v.test != 0 {
		switch v.wave {
		case WaveTri:
			return v.waveTri()
		case WaveSaw:
			return v.waveSaw()
		case WaveRect:
			return 0xffff
		case WaveTriSaw:
			return NmosBusPull(v.waveTri() & v.waveSaw())
		case WaveTriRect:
			return NmosBusPull(v.waveTri())
		case WaveSawRect:
			return NmosBusPull(v.waveSaw())
		case WaveTriSawRect:
			return NmosBusPull(v.waveTri() & v.waveSaw())
		case WaveNoise:
			return v.waveNoise()
		default:
			return 0x0000
		}
	}
	switch v.wave {
	case WaveTri:
		return v.waveTri()
	case WaveSaw:
		return v.waveSaw()
	case WaveRect:
		return v.waveRect()
	case WaveTriSaw:
		return NmosBusPull(v.waveTri() & v.waveSaw())
	case WaveTriRect:
		return NmosBusPull(v.waveTri() & v.waveRect())
	case WaveSawRect:
		return NmosBusPull(v.waveSaw() & v.waveRect())
	case WaveTriSawRect:
		return NmosBusPull(v.waveTri() & v.waveSaw() & v.waveRect())
	case WaveNoise:
		return v.waveNoise()
	default:
		return 0x0000
	}
}

// waveTri generates a triangular waveform based on the current count and modulation ring settings.
//
//go:nosplit
func (v *Voice) waveTri() uint16 {
	if v.ring != 0 && v.modBy != nil {
		count := v.count ^ (v.modBy.count & 0x800000)
		return triLut(count)
	}
	return triLut(v.count)
}

// waveSaw generates a sawtooth waveform based on the current count value and returns its corresponding uint16 value.
//
//go:nosplit
func (v *Voice) waveSaw() uint16 {
	return sawLut(v.count)
}

// waveRect generates a rectangular waveform by comparing the upper 12 bits of the 24-bit counter with the 12-bit pulse width threshold.
//
//go:nosplit
func (v *Voice) waveRect() uint16 {
	if (v.count >> 12) >= uint32(v.pw) {
		return 0xffff
	}
	return 0x0000
}

// waveNoise extracts the 8 hardware output tap bits (20, 18, 14, 11, 9, 5, 2, 0) from the 23-bit noise LFSR
// without mutating LFSR state (LFSR stepping is driven by accumulator bit 19 in advancePhase).
//
//go:nosplit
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

// sawPulseCorrection returns the PolyBLEP anti-aliasing correction for the audio path
// of waveforms with hard step discontinuities (Sawtooth, Pulse, and Saw+Pulse), expressed
// in signed 16-bit DAC units. It is applied only during audio mixing so digital reads from
// $D41B (OSC3) continue to observe the exact unsmoothed digital oscillator bits.
//
//go:nosplit
func (v *Voice) sawPulseCorrection() float64 {
	if v.test != 0 || v.add == 0 {
		return 0
	}
	dt := float64(v.add) / 16777216.0
	if dt <= 0 || dt >= 0.5 {
		return 0
	}
	phase := float64(v.count) / 16777216.0
	var c float64
	switch v.wave {
	case WaveSaw:
		// Sawtooth has a single falling discontinuity (+1 -> -1) at phase wrap (0.0).
		c = PolyBlep(phase, dt)
	case WaveRect:
		// When PW == 0, (count >> 12) >= 0 is always true (constant +1 DC, no edges).
		if v.pw == 0 {
			return 0
		}
		// Falling edge (+1 -> -1) at phase = 0.0 and rising edge (-1 -> +1) at pwPhase.
		pwPhase := float64(v.pw) / 4096.0
		relPhase := phase - pwPhase
		if relPhase < 0.0 {
			relPhase += 1.0
		}
		c = PolyBlep(phase, dt) - PolyBlep(relPhase, dt)
	case WaveSawRect:
		// Falling edge (+1 -> -1) at phase = 0.0.
		c = PolyBlep(phase, dt)
		if v.pw > 0 {
			// Rising edge at pwPhase jumps from -1 up to ~2pwPhase - 1 (step height 2pwPhase).
			pwPhase := float64(v.pw) / 4096.0
			relPhase := phase - pwPhase
			if relPhase < 0.0 {
				relPhase += 1.0
			}
			c -= pwPhase * PolyBlep(relPhase, dt)
		}
	default:
		return 0
	}
	return c * 32768.0
}
