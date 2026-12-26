package mos6581

import (
	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	freqLO1   = 0
	freqHI1   = 1
	pwLO1     = 2
	pwHI1     = 3
	cr1       = 4 // Control Register - Voice 1
	ad1       = 5 // Attack/Decay - Voice 1
	sr1       = 6 // Sustain/Release - Voice 1
	freqLO2   = 7
	freqHI2   = 8
	pwLO2     = 9
	pwHI2     = 10
	cr2       = 11
	ad2       = 12
	sr2       = 13
	freqLO3   = 14
	freqHI3   = 15
	pwLO3     = 16
	pwHI3     = 17
	cr3       = 18
	ad3       = 19
	sr3       = 20
	fcLO      = 21 // ReadFilter Cutoff Low
	fcHI      = 22
	resFilter = 23 // Resonance and ReadFilter Control
	modeVol   = 24 // Mode and Volume
	potX      = 25 // Potentiometer X (read-only)
	potY      = 26 // Potentiometer Y (read-only)
	osc3      = 27 // Oscillator 3 / Random Number (read-only)
	env3      = 28 // Envelope 3 (read-only)
)

const (
	sidVolumeMax       = 15.0    // 0-15
	normalizedIntValue = 32767.0 // interval -1.0, 1.0
	scalingFactor      = 1024.0  // scaling factor (eq: 1 >> 10)
	divisor            = normalizedIntValue * scalingFactor
	inverseDivisor     = 1.0 / divisor
	mos6581MixerDCBias = 8000000.0 // MOS 6581 analog mixer DC offset enabling $D418 4-bit volume digis
	dcBlockerPole      = 0.9977    // ~16 Hz AC-coupling high-pass pole (C64 AUDIO OUT output capacitor)
	sidBusLatchRasters = 130       // ~8190 Phi2 cycles NMOS 6581 internal data bus capacitive hold time
)

// WriteFn defines a function type that processes an 8-bit unsigned integer as input.
type WriteFn func(reg uint8, data uint8)

// ReadFn defines a function type used to read an 8-bit value from a given 16-bit address.
type ReadFn func(reg uint8) uint8

// SID represents a Sound Interface Device, a component used to generate and handle audio synthesis in the system.
type SID struct {
	*component.BaseComponent
	label                     string
	registers                 []uint8
	cfg                       *config.Config
	reflect                   *SIDReflect
	player                    references.IAudioRender
	voices                    *Voices
	filters                   *Filters
	writes                    [RegisterCount]WriteFn
	reads                     [RegisterCount]ReadFn
	volume                    uint8   // Master volume
	busValue                  uint8   // Last value written to SID data bus (returned on write-only register reads)
	busTTL                    int     // Remaining raster lines before busValue decays to 0x00
	rastersPerFrame           int     // Raster lines per video frame (312 PAL, 263 NTSC)
	sampleBuf                 []uint8 // Buffer for sampled voices
	sampleBufIdx              int     // index in sample_buf for writing
	soundBuffer               []float32
	audioSamplesPerVolumeStep float64
	dcBlockerX1               float32
	dcBlockerY1               float32
}

// NewSID initializes and returns a new SID component instance with the given parent, factory, label, and instance number.
// It sets up the base component, registers, and reflection interface for the sound interface device.
func NewSID(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *SID {
	s := &SID{
		BaseComponent:   component.NewBaseComponent(),
		registers:       make([]uint8, RegisterCount),
		sampleBuf:       make([]uint8, SampleBufSize),
		rastersPerFrame: SampleBufHalfSize,
		player:          nil,
		cfg:             nil,
		label:           label,
	}
	s.reflect = NewSIDReflect(s, factory, parent, Identifier(), instance, references.IdIMos6581(s, label, instance))
	return s
}

// Setup initializes the SID instance by configuring settings, binding configuration changes, and setting up registers.
func (sid *SID) Setup() error {
	sid.cfg = sid.GetFactory().GetConfig()
	sid.cfg.Bind(sid.onConfigChanged)
	return nil
}

// Bind initializes the SID instance with the given socket, fragment frequency, and raster count, returning an error if any.
func (sid *SID) Bind(_ references.IMos6581Socket, fragFreq int, rasters int) error {
	if fragFreq <= 0 {
		fragFreq = 50
	}
	if rasters <= 0 {
		rasters = SampleBufHalfSize
	}
	fragSize := SampleFreq / fragFreq
	sid.rastersPerFrame = rasters
	sid.player = sid.GetFactory().GetIAudioRender()
	sid.sampleBuf = make([]uint8, rasters*2)
	sid.filters = NewFilters()
	sid.audioSamplesPerVolumeStep = float64(fragSize) / float64(rasters)
	sid.soundBuffer = make([]float32, fragSize)
	sid.voices = NewVoices(sid, sid.GetFactory(), sid.label, 0)
	sid.writes = sid.createWriteRegister()
	sid.reads = sid.createReadRegister()
	sid.Reset()
	return nil
}

// Connect establishes a connection using the SID configuration and returns an error if it fails.
func (sid *SID) Connect() error {
	return nil
}

// Internal determines if the SID instance is internal, returning true if it is, otherwise false.
func (sid *SID) Internal() bool {
	return false
}

// Emulate executes the emulation process for the SID object, simulating its behavior according to the defined parameters.
func (sid *SID) Emulate() {

}

// EmulationRequired checks whether emulation is required for the specified SID and returns a boolean result.
func (sid *SID) EmulationRequired() bool {
	return false
}

// onConfigChanged handles updates or adjustments to the configuration settings dynamically during runtime.
func (sid *SID) onConfigChanged() {
	//TODO
}

// Reset reinitializes the SID object by clearing its registers, buffers, and resetting all internal components to defaults.
func (sid *SID) Reset() {
	for x := range sid.registers {
		sid.registers[x] = 0
	}
	sid.SetPotX(0xff)
	sid.SetPotY(0xff)

	sid.volume = 0
	sid.busValue = 0
	sid.busTTL = 0
	sid.dcBlockerX1 = 0
	sid.dcBlockerY1 = 0
	sid.voices.Reset()
	sid.filters.Reset()
	sid.sampleBufIdx = 0
	for x := range sid.sampleBuf {
		sid.sampleBuf[x] = 0
	}
	for x := range sid.soundBuffer {
		sid.soundBuffer[x] = 0
	}
}

// Prepare decays the internal SID data bus latch and records the current master volume per raster line.
func (sid *SID) Prepare() {
	if sid.busTTL > 0 {
		sid.busTTL--
		if sid.busTTL == 0 {
			sid.busValue = 0
		}
	}
	if len(sid.sampleBuf) > 0 {
		// sid.volume is updated by WriteRegister when $D418 is written.
		sid.sampleBuf[sid.sampleBufIdx] = sid.volume
		sid.sampleBufIdx = (sid.sampleBufIdx + 1) % len(sid.sampleBuf)
	}
}

// Update processes the sound buffer and writes updated sound data to the audio player.
func (sid *SID) Update() {
	sid.calcSoundBuffer()
	if sid.player != nil {
		sid.player.Write(&sid.soundBuffer, len(sid.soundBuffer))
	}
}

// ReadRegister reads the value of a specified SID register identified by the provided address.
func (sid *SID) ReadRegister(addr uint16) uint8 {
	reg := uint8(addr & RegisterSize)
	return sid.reads[reg](reg)
}

// WriteRegister writes a value to a specific register within the range of the SID's addressable space.
func (sid *SID) WriteRegister(addr uint16, data uint8) {
	reg := uint8(addr & RegisterSize)
	sid.busValue = data
	sid.busTTL = sidBusLatchRasters
	if reg <= modeVol {
		sid.registers[reg] = data
	}
	sid.writes[reg](reg, data)
}

// SetPotX sets the value of the POTX (paddle) register to control the position of the X-axis paddle input.
func (sid *SID) SetPotX(pot uint8) {
	// PX7 PX6 PX5 PX4 PX3 PX2 PX1 PX0
	sid.registers[potX] = pot
}

// SetPotY sets the pot value for the Y-axis register of the SID. This value updates the corresponding SID register directly.
func (sid *SID) SetPotY(pot uint8) {
	//PY7 PY6 PY5 PY4 PY3 PY2 PY1 PY0
	sid.registers[potY] = pot
}

// calcSoundBuffer generates audio samples for the current block, applying volume changes and filtering for each voice.
func (sid *SID) calcSoundBuffer() {
	bufSize := len(sid.sampleBuf)
	halfSize := sid.rastersPerFrame
	var currentVolumeValue uint8
	var currentVolumeBufferReadIdx int
	if bufSize > 0 && halfSize > 0 {
		currentVolumeBufferReadIdx = (sid.sampleBufIdx - halfSize + bufSize) % bufSize
		currentVolumeValue = sid.sampleBuf[currentVolumeBufferReadIdx]
	} else {
		currentVolumeValue = sid.volume
	}
	nextChangeAtAudioSampleIdx := sid.audioSamplesPerVolumeStep
	volumeSteps := 0
	for idx := range sid.soundBuffer {
		if bufSize > 0 && sid.audioSamplesPerVolumeStep > 0 && float64(idx) >= nextChangeAtAudioSampleIdx && volumeSteps < halfSize-1 {
			volumeSteps++
			currentVolumeBufferReadIdx = (currentVolumeBufferReadIdx + 1) % bufSize
			currentVolumeValue = sid.sampleBuf[currentVolumeBufferReadIdx]
			nextChangeAtAudioSampleIdx += sid.audioSamplesPerVolumeStep
		}
		// Voice Mixing
		sumOutputFiltered, sumOutputNonFiltered := sid.voices.Compute()
		// Filters
		computedFilter := float32(sid.filters.Compute(sumOutputFiltered))
		mixedSignal := float32(sumOutputNonFiltered) + computedFilter
		volumeFactor := float32(currentVolumeValue) / sidVolumeMax
		rawSample := ((mixedSignal + mos6581MixerDCBias) * volumeFactor) * inverseDivisor
		acSample := rawSample - sid.dcBlockerX1 + dcBlockerPole*sid.dcBlockerY1
		sid.dcBlockerX1 = rawSample
		sid.dcBlockerY1 = acSample
		sid.soundBuffer[idx] = acSample
	}
}

// ReadDefault returns the internal SID data bus capacitive latch value for write-only ($00-$18) and unmapped ($1D-$1F) registers.
func (sid *SID) ReadDefault(_ uint8) uint8 {
	return sid.busValue
}

// readPot returns the current value of the read-only POTX/POTY registers ($19-$1A).
func (sid *SID) readPot(reg uint8) uint8 {
	return sid.registers[reg]
}

// WriteDefault is a default writing handler for SID registers that performs no operation when invoked.
func (sid *SID) WriteDefault(_ uint8, _ uint8) {
}

// WriteFiltersRegister configures filter settings for the SID voices based on the provided data value.
func (sid *SID) WriteFiltersRegister(_ uint8, data uint8) {
	sid.voices.WriteFilters(data)
	sid.filters.UpdateRes(data)
}

// WriteMasterVolumeAndFilterType updates master volume, filter type, and Voice 3 3OFF state ($D418).
func (sid *SID) WriteMasterVolumeAndFilterType(_ uint8, data uint8) {
	sid.volume = data & 0xf
	sid.voices.WriteMuteVoice3(data)
	sid.filters.UpdateType(data)
}

// createReadRegister initializes and returns an array of ReadFn functions mapped to SID register addresses.
func (sid *SID) createReadRegister() [RegisterCount]ReadFn {
	var reads [RegisterCount]ReadFn
	for idx := range reads {
		reads[idx] = sid.ReadDefault
	}
	reads[potX] = sid.readPot
	reads[potY] = sid.readPot
	reads[osc3] = sid.voices.ReadVoice2Waveform
	reads[env3] = sid.voices.ReadVoice2EgLevel
	return reads
}

// createWriteRegister initializes and returns an array of WriteFn mapped to SID register write operations.
func (sid *SID) createWriteRegister() [RegisterCount]WriteFn {
	var writes [RegisterCount]WriteFn
	for idx := range writes {
		writes[idx] = sid.WriteDefault
	}
	writes[freqLO1] = sid.voices.WriteVoice0UpdateFreqA
	writes[freqHI1] = sid.voices.WriteVoice0UpdateFreqB
	writes[pwLO1] = sid.voices.WriteVoice0UpdatePulseWidthA
	writes[pwHI1] = sid.voices.WriteVoice0UpdatePulseWidthB
	writes[cr1] = sid.voices.WriteVoice0UpdateWaveForm
	writes[ad1] = sid.voices.WriteVoice0UpdateEnvelopeGenerators
	writes[sr1] = sid.voices.WriteVoice0UpdateSustainLevel
	writes[freqLO2] = sid.voices.WriteVoice1UpdateFreqA
	writes[freqHI2] = sid.voices.WriteVoice1UpdateFreqB
	writes[pwLO2] = sid.voices.WriteVoice1UpdatePulseWidthA
	writes[pwHI2] = sid.voices.WriteVoice1UpdatePulseWidthB
	writes[cr2] = sid.voices.WriteVoice1UpdateWaveForm
	writes[ad2] = sid.voices.WriteVoice1UpdateEnvelopeGenerators
	writes[sr2] = sid.voices.WriteVoice1UpdateSustainLevel
	writes[freqLO3] = sid.voices.WriteVoice2UpdateFreqA
	writes[freqHI3] = sid.voices.WriteVoice2UpdateFreqB
	writes[pwLO3] = sid.voices.WriteVoice2UpdatePulseWidthA
	writes[pwHI3] = sid.voices.WriteVoice2UpdatePulseWidthB
	writes[cr3] = sid.voices.WriteVoice2UpdateWaveForm
	writes[ad3] = sid.voices.WriteVoice2UpdateEnvelopeGenerators
	writes[sr3] = sid.voices.WriteVoice2UpdateSustainLevel
	writes[fcLO] = sid.filters.UpdateFreqLow
	writes[fcHI] = sid.filters.UpdateFreqHigh
	writes[resFilter] = sid.WriteFiltersRegister
	writes[modeVol] = sid.WriteMasterVolumeAndFilterType
	return writes
}
