package board

import (
	"math"

	"github.com/markel1974/symphony/src/references"
)

// output_chain.go — audio stage: output conditioning between the analog model and the
// host: DC blocking (the node sits between ~0.3 V and ~3.8 V), gain to the
// float32 [-1, 1] range and chunking for IAudioRender.

const (
	// chunkSamples is one output chunk: 20 ms at 44.1 kHz (one PAL frame).
	chunkSamples = 882
	// dcBlockHz is the cutoff of the one-pole DC blocker (coupling).
	dcBlockHz = 20.0
	// outputGain maps the worst-case swing after DC blocking (~±3.8 V)
	// into [-1, 1].
	outputGain = 0.25
)

// outputChain conditions the samples and pushes full chunks to the player.
type outputChain struct {
	player references.IAudioRender

	hpA       float64 // DC blocker coefficient
	hpPrevIn  float64
	hpPrevOut float64
	primed    bool // the first sample primes the blocker (no thump)

	buf  [chunkSamples]float32
	fill int
}

// newOutputChain builds the chain for the given player.
func newOutputChain(player references.IAudioRender) *outputChain {
	rc := 1 / (2 * math.Pi * dcBlockHz)
	dt := 1 / sampleRate
	return &outputChain{
		player: player,
		hpA:    rc / (rc + dt),
	}
}

// reset clears the blocker state and drops the partial chunk.
func (o *outputChain) reset() {
	o.hpPrevIn, o.hpPrevOut, o.primed = 0, 0, false
	o.fill = 0
}

// push conditions one sample (volts) and flushes a full chunk.
func (o *outputChain) push(v float64) {
	if !o.primed {
		o.hpPrevIn, o.primed = v, true
	}
	out := o.hpA * (o.hpPrevOut + v - o.hpPrevIn)
	o.hpPrevIn, o.hpPrevOut = v, out

	o.buf[o.fill] = float32(out * outputGain)
	o.fill++
	if o.fill == chunkSamples {
		chunk := o.buf[:]
		o.player.Write(&chunk, chunkSamples)
		o.fill = 0
	}
}
