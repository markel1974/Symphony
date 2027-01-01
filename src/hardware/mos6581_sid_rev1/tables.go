package mos6581

// SampleFreq represents the standard audio sample frequency in Hz.
// Frequency denotes the clock frequency used for audio processing.
// Cycles calculate the number of clock cycles per audio sample.
// SampleBufSize defines the size of the audio sample buffer in bytes.
// RegisterCount specifies the number of registers available.
// triTableSize indicates the size of the triangular waveform lookup table.
// sawTableSize represents the size of the sawtooth waveform lookup table.
const (
	SampleFreq        = 44100
	Frequency         = 985248
	Cycles            = Frequency / SampleFreq
	SampleBufHalfSize = 0x138
	SampleBufSize     = SampleBufHalfSize * 2
	RegisterSize      = 0x1f
	RegisterCount     = RegisterSize + 1
	triTableSize      = 8192 //1 << 13 //0x1fff
	sawTableSize      = 8192
)

// egRateStep computes the 8.16 fixed-point envelope increment per audio sample
// for a given MOS 6581 rate counter period (in Phi2 clock cycles), avoiding
// integer truncation of Frequency/SampleFreq.
const egFixedOne = uint64(Frequency) << 16

// _eGTable16 holds precomputed 8.16 envelope increments per sample for the 16 SID ADSR rates.
var _eGTable16 = [16]uint32{
	uint32(egFixedOne / (uint64(SampleFreq) * 9)),
	uint32(egFixedOne / (uint64(SampleFreq) * 32)),
	uint32(egFixedOne / (uint64(SampleFreq) * 63)),
	uint32(egFixedOne / (uint64(SampleFreq) * 95)),
	uint32(egFixedOne / (uint64(SampleFreq) * 149)),
	uint32(egFixedOne / (uint64(SampleFreq) * 220)),
	uint32(egFixedOne / (uint64(SampleFreq) * 267)),
	uint32(egFixedOne / (uint64(SampleFreq) * 313)),
	uint32(egFixedOne / (uint64(SampleFreq) * 392)),
	uint32(egFixedOne / (uint64(SampleFreq) * 977)),
	uint32(egFixedOne / (uint64(SampleFreq) * 1954)),
	uint32(egFixedOne / (uint64(SampleFreq) * 3126)),
	uint32(egFixedOne / (uint64(SampleFreq) * 3906)),
	uint32(egFixedOne / (uint64(SampleFreq) * 11720)),
	uint32(egFixedOne / (uint64(SampleFreq) * 19531)),
	uint32(egFixedOne / (uint64(SampleFreq) * 31251)),
}

// _eGDRDivTable256 holds the exact MOS 6581 exponential counter prescaler (1, 2, 4, 8, 16, 30)
// indexed by the 8-bit envelope level (0..255).
var _eGDRDivTable256 [256]uint8

// _triTable8192 holds precomputed 16-bit scaled values of the 12-bit SID triangle waveform.
var _triTable8192 [triTableSize]uint16

// _sawTable8192 holds precomputed 16-bit scaled values of the 12-bit SID sawtooth waveform.
var _sawTable8192 [sawTableSize]uint16

// _nmosBus12LUT maps a 12-bit raw bitwise-AND combined waveform word (0x000..0xFFF)
// through the MOS 6581 resistive NMOS oscillator bus pull-down model to a 16-bit DAC value.
var _nmosBus12LUT [4096]uint16

// scale12To16 maps a 12-bit SID waveform DAC value (0x000..0xFFF) across the full
// 16-bit unsigned range (0x0000..0xFFFF) while preserving the upper 8 bits for OSC3 ($D41B).
func scale12To16(w12 uint16) uint16 {
	w12 &= 0x0fff
	return (w12 << 4) | (w12 >> 8)
}

// computeEGDivider returns the MOS 6581 exponential prescaler period for a given 8-bit envelope counter level.
func computeEGDivider(level uint8) uint8 {
	switch {
	case level < 0x07:
		return 30
	case level < 0x0f:
		return 16
	case level < 0x1b:
		return 8
	case level < 0x37:
		return 4
	case level < 0x5e:
		return 2
	default:
		return 1
	}
}

// computeTriangle computes the 12-bit MOS 6581 triangle waveform for a 13-bit phase index (acc[23:11]):
// bits acc[22:11] are XORed with acc[23] (MSB) to produce a full-scale 0x000..0xFFF ramp on both halves.
func computeTriangle(i int) uint16 {
	tri12 := uint16(i & 0x0fff)
	if (i>>12)&1 == 1 {
		tri12 = (^tri12) & 0x0fff
	}
	return scale12To16(tri12)
}

// computeSawtooth computes the 12-bit MOS 6581 sawtooth waveform for a 13-bit phase index (acc[23:11]):
// on real hardware the sawtooth DAC input is directly the upper 12 bits acc[23:12] of the phase accumulator.
func computeSawtooth(i int) uint16 {
	saw12 := uint16((i >> 1) & 0x0fff)
	return scale12To16(saw12)
}

// egLut calculates a value from a lookup table using the lower 4 bits of the input parameter.
func egLut(d uint8) uint32 {
	idx := d & 0xf
	return _eGTable16[idx]
}

// eGDRDivLut retrieves the exponential decay/release divider for the upper 8 bits of the 8.16 envelope level.
func eGDRDivLut(level uint32) uint8 {
	idx := (level >> 16) & 0xff
	return _eGDRDivTable256[idx]
}

// triLut computes a value by indexing into a precomputed lookup table (_triTable8192) based on the input count.
// The input count is shifted and masked to derive the index, ensuring a bounded access within the table range.
func triLut(count uint32) uint16 {
	idx := (count >> 11) & 0x1fff
	return _triTable8192[idx]
}

// sawLut retrieves a precomputed sawtooth wave value from the lookup table based on the provided count value.
func sawLut(count uint32) uint16 {
	idx := (count >> 11) & 0x1fff
	return _sawTable8192[idx]
}

// computeNMOSBus12 models the resistive ladder contention on the 12-bit MOS 6581 oscillator bus
// when multiple waveforms are selected simultaneously (residfp-style spatial pull-down decay).
// Zero bits sink current from nearby high bits with exponential distance weights (c1, c2, c3);
// bits whose net node voltage drops below the NMOS latch threshold are pulled to 0.
func computeNMOSBus12(w12 uint16) uint16 {
	var weights = [4]float64{0.0, 0.34, 0.14, 0.06}
	const threshold = 0.52

	var out12 uint16
	for b := 0; b < 12; b++ {
		if ((w12 >> uint(b)) & 1) == 0 {
			continue
		}
		// Smaller LSB drivers on the 6581 die have slightly weaker pull-up than upper MSB drivers.
		v := 1.0 - 0.09*float64(11-b)/11.0
		for d := 1; d <= 3; d++ {
			if b-d >= 0 && ((w12>>uint(b-d))&1) == 0 {
				v -= weights[d]
			}
			if b+d < 12 && ((w12>>uint(b+d))&1) == 0 {
				v -= weights[d]
			}
		}
		if v >= threshold {
			out12 |= 1 << uint(b)
		}
	}
	return scale12To16(out12)
}

// init initializes precomputed lookup tables used for waveform synthesis and efficient operations in the system.
func init() {
	for idx := range _eGDRDivTable256 {
		_eGDRDivTable256[idx] = computeEGDivider(uint8(idx))
	}
	for idx := range _triTable8192 {
		_triTable8192[idx] = computeTriangle(idx)
	}
	for idx := range _sawTable8192 {
		_sawTable8192[idx] = computeSawtooth(idx)
	}
	for idx := range _nmosBus12LUT {
		_nmosBus12LUT[idx] = computeNMOSBus12(uint16(idx))
	}
}

// NmosBusPull applies the precomputed 12-bit MOS 6581 resistive NMOS oscillator bus pull-down
// to a raw combined waveform word. On real 6581 silicon, this pull-down occurs on the shared
// 12-bit oscillator bus prior to both the waveform DAC and the $D41B (OSC3) read buffer.
//
//go:nosplit
func NmosBusPull(word uint16) uint16 {
	return _nmosBus12LUT[(word>>4)&0x0fff]
}

// PolyBlep returns the polyBLEP correction pulse for a waveform discontinuity.
//
//go:nosplit
func PolyBlep(phase, dt float64) float64 {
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
