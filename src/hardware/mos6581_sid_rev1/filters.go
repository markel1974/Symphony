package mos6581

import (
	"math"
)

// FilterType represents the 3-bit filter mode mask from $D418 bits 6-4 (HP | BP | LP).
type FilterType uint8

const (
	FilterNone FilterType = 0b000
	FilterLp   FilterType = 0b001 // Bit 4 of $D418 (Low-Pass)
	FilterBp   FilterType = 0b010 // Bit 5 of $D418 (Band-Pass)
	FilterHp   FilterType = 0b100 // Bit 6 of $D418 (High-Pass)

	// ResonanceSize is the 11-bit cutoff table resolution (FC = 0..2047).
	ResonanceSize        = 1 << 11
	svfOversample        = 2
	svfSampleFreq        = float64(SampleFreq * svfOversample)
	filterCalculatorMask = 0x7

	// Measured MOS 6581 (R3/R4AR) S-curve cutoff frequency bounds and Boltzmann parameters.
	mos6581CutoffMinHz = 220.0
	mos6581CutoffMaxHz = 16500.0
	mos6581CutoffMidFC = 1280.0
	mos6581CutoffSlope = 290.0

	// MOS 6581 4-bit resonance conductance bounds: k = 1/Q ranges linearly from
	// Butterworth flat (Q ≈ 0.707 at RES=0) to classic 6581 peak (Q ≈ 2.86 at RES=15).
	mos6581DampingMax = 1.4142135623730951 // RES = 0  (Q = 0.707)
	mos6581DampingMin = 0.35               // RES = 15 (Q = 2.857)

	// Normalization scale mapping internal 24-bit voice*envelope units (~8.35e6 per full voice)
	// into normalized analog headroom (~0.5 per full voice) for 6581 NMOS soft saturation.
	svfSignalNorm    = 16777216.0 // 1 << 24
	svfInvSignalNorm = 1.0 / svfSignalNorm

	// Asymmetric NMOS class-A op-amp / VCR saturation rails in normalized units.
	svfPosRail = 2.2
	svfNegRail = 2.6
)

var (
	_cutoffHzLUT   [ResonanceSize]float64
	_cutoffGLUT    [ResonanceSize]float64
	_resDampingLUT [16]float64
)

func sigmoid(x float64) float64 {
	return 1.0 / (1.0 + math.Exp(-x))
}

// calc6581CutoffHz evaluates the MOS 6581 NMOS VCR S-curve mapping 11-bit FC (0..2047) to Hz.
func calc6581CutoffHz(fc int) float64 {
	sMin := sigmoid(-mos6581CutoffMidFC / mos6581CutoffSlope)
	sMax := sigmoid((float64(ResonanceSize-1) - mos6581CutoffMidFC) / mos6581CutoffSlope)
	sVal := sigmoid((float64(fc) - mos6581CutoffMidFC) / mos6581CutoffSlope)
	u := (sVal - sMin) / (sMax - sMin)
	return mos6581CutoffMinHz + u*(mos6581CutoffMaxHz-mos6581CutoffMinHz)
}

func init() {
	for fc := 0; fc < ResonanceSize; fc++ {
		hz := calc6581CutoffHz(fc)
		_cutoffHzLUT[fc] = hz
		_cutoffGLUT[fc] = math.Tan(math.Pi * hz / svfSampleFreq)
	}
	for res := 0; res < 16; res++ {
		_resDampingLUT[res] = mos6581DampingMax - (float64(res)/15.0)*(mos6581DampingMax-mos6581DampingMin)
	}
}

// padeTanh computes a fast, smooth C^2 rational Padé approximant of tanh(u), clamped cleanly at |u| >= 3.
//
//go:nosplit
func padeTanh(u float64) float64 {
	if u >= 3.0 {
		return 1.0
	}
	if u <= -3.0 {
		return -1.0
	}
	u2 := u * u
	return u * (27.0 + u2) / (27.0 + 9.0*u2)
}

// saturate6581 applies strictly passive (|sat(x)| <= |x|) asymmetric NMOS soft saturation
// to the resonator state, preserving small-signal linearity and unconditional Lyapunov stability.
//
//go:nosplit
func saturate6581(x float64) float64 {
	if x >= 0 {
		return svfPosRail * padeTanh(x/svfPosRail)
	}
	return svfNegRail * padeTanh(x/svfNegRail)
}

// Filters implements a 2x oversampled pre-warped Zero-Delay Feedback (trapezoidal TPT)
// two-integrator-loop State-Variable Filter modeling the analog MOS 6581 multi-mode resonant filter.
type Filters struct {
	filterType     FilterType
	filterFreqHigh uint8 // Upper 8 bits of 11-bit FC ($D416)
	filterFreqLow  uint8 // Lower 3 bits of 11-bit FC ($D415 bits 2..0)
	filterRes      uint8 // 4-bit resonance 0..15 ($D417 bits 7..4)

	// Precomputed trapezoidal SVF coefficients and simultaneous output tap weights.
	k          float64
	a1, a2, a3 float64
	c0, c1, c2 float64

	// Analog integrator states and previous normalized input for 2x linear interpolation.
	ic1eq  float64
	ic2eq  float64
	prevIn float64
}

// NewFilters creates and initializes a new MOS 6581 State-Variable Filter instance.
func NewFilters() *Filters {
	f := &Filters{}
	f.Reset()
	return f
}

// Reset clears all filter registers and analog integrator states to defaults.
func (f *Filters) Reset() {
	f.filterType = FilterNone
	f.filterFreqHigh = 0
	f.filterFreqLow = 0
	f.filterRes = 0
	f.ic1eq = 0.0
	f.ic2eq = 0.0
	f.prevIn = 0.0
	f.compute()
}

// CutoffHz returns the current analog cutoff frequency in Hz corresponding to the 11-bit FC register.
func (f *Filters) CutoffHz() float64 {
	return _cutoffHzLUT[f.FilterIndex()]
}

// stepSVF advances the trapezoidal two-integrator loop by one oversampled sub-step and returns the mixed tap output.
//
//go:nosplit
func (f *Filters) stepSVF(v0 float64) float64 {
	v3 := v0 - f.ic2eq
	v1 := f.a1*f.ic1eq + f.a2*v3
	v2 := f.ic2eq + f.a2*f.ic1eq + f.a3*v3
	f.ic1eq = saturate6581(2.0*v1 - f.ic1eq)
	f.ic2eq = 2.0*v2 - f.ic2eq
	return f.c0*v0 + f.c1*v1 + f.c2*v2
}

// Compute runs the 2x oversampled analog-modeled State-Variable Filter continuously on the filtered
// voice sum and returns the decimated output of the currently enabled $D418 filter taps (LP, BP, HP).
//
//go:nosplit
func (f *Filters) Compute(outputFilter int32) float64 {
	if outputFilter == 0 && f.prevIn == 0 && math.Abs(f.ic1eq) < 1e-15 && math.Abs(f.ic2eq) < 1e-15 {
		f.ic1eq = 0
		f.ic2eq = 0
		return 0
	}
	currIn := float64(outputFilter) * svfInvSignalNorm
	midIn := 0.5 * (f.prevIn + currIn)
	f.prevIn = currIn

	y0 := f.stepSVF(midIn)
	y1 := f.stepSVF(currIn)
	if f.filterType == FilterNone {
		return 0
	}
	return 0.5 * (y0 + y1) * svfSignalNorm
}

// UpdateFreqLow updates the low 3 bits (FC2..FC0) of the 11-bit filter cutoff ($D415).
func (f *Filters) UpdateFreqLow(_ uint8, data uint8) {
	low := data & 0x07
	if low != f.filterFreqLow {
		f.filterFreqLow = low
		f.compute()
	}
}

// UpdateFreqHigh updates the upper 8 bits (FC10..FC3) of the 11-bit filter cutoff ($D416).
func (f *Filters) UpdateFreqHigh(_ uint8, data uint8) {
	if data != f.filterFreqHigh {
		f.filterFreqHigh = data
		f.compute()
	}
}

// UpdateRes updates the filter's resonance from bits 7-4 (RES3..RES0) of $D417.
func (f *Filters) UpdateRes(data uint8) {
	resonance := data >> 4
	if resonance != f.filterRes {
		f.filterRes = resonance
		f.compute()
	}
}

// UpdateType updates the active output tap switches ($D418 bits 6-4: HP, BP, LP) without disturbing the integrators.
func (f *Filters) UpdateType(data uint8) {
	v := FilterType((data >> 4) & filterCalculatorMask)
	if v != f.filterType {
		f.filterType = v
		f.compute()
	}
}

// FilterIndex returns the 11-bit (0..2047) filter cutoff index: (FC_HI << 3) | FC_LO.
func (f *Filters) FilterIndex() uint16 {
	return (uint16(f.filterFreqHigh) << 3) | uint16(f.filterFreqLow&0x07)
}

// compute updates the trapezoidal integrator gains and simultaneous output tap mix weights.
func (f *Filters) compute() {
	g := _cutoffGLUT[f.FilterIndex()]
	k := _resDampingLUT[f.filterRes&0x0f]
	f.k = k
	f.a1 = 1.0 / (1.0 + g*(g+k))
	f.a2 = g * f.a1
	f.a3 = g * f.a2

	var tapLP, tapBP, tapHP float64
	if (f.filterType & FilterLp) != 0 {
		tapLP = 1.0
	}
	if (f.filterType & FilterBp) != 0 {
		tapBP = 1.0
	}
	if (f.filterType & FilterHp) != 0 {
		tapHP = 1.0
	}
	// Exact algebraic combination of LP = v2, BP = -v1, HP = v0 - k*v1 - v2:
	// tapLP*v2 + tapBP*(-v1) + tapHP*(v0 - k*v1 - v2) = c0*v0 + c1*v1 + c2*v2
	f.c0 = tapHP
	f.c1 = -tapBP - k*tapHP
	f.c2 = tapLP - tapHP
}
