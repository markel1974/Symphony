package board

import "math"

// rc_node.go — audio stage: analog model of the EAR/MIC/TAPE node and the speaker
// network, driven by edges.
//
// The ULA reports the node state only when it changes (plus a per-frame
// sync), with the absolute T-state of the change. Between two reports the
// node voltage x is constant, so the first-order RC response of the
// network has a closed form:
//
//	y(t) = x + (y0 - x) * e^(-t/tau)
//	∫0..dt y = x*dt + (y0 - x) * tau * (1 - e^(-dt/tau))
//
// Each output sample is the exact mean of y(t) over its window (79.365...
// T-states at 44.1 kHz), edges placed at their exact T-state inside the
// window. Work is proportional to edges + samples, not to T-states, and
// there is no numeric drift: window k ends at (k+1) * period from the
// origin.
//
// Compared with the previous box average of the raw square wave, the RC
// low-pass attenuates the content above its cutoff before sampling, so far
// less of the beeper harmonics fold back into the audible band.

const (
	// sampleRate is the output rate (IAudioRender).
	sampleRate = 44100.0
	// lowPassHz is the cutoff of the RC low-pass modelling the speaker
	// network. Tunable: a reasonable value, not a measurement.
	lowPassHz = 8000.0
	// tapeVolts is the contribution of a high tape input to the node.
	// Tunable approximation: the real amplitude depends on the player.
	tapeVolts = 0.5
)

// nodeVolts[profile][ear<<1|mic] is the node voltage for each EAR/MIC
// output state. Reference values as published for the 48K boards
// (profile 0 = Issue 2, profile 1 = Issue 3/4); to be confirmed against
// measurements.
var nodeVolts = [2][4]float64{
	{0.39, 0.73, 3.66, 3.79}, // Issue 2
	{0.34, 0.66, 3.56, 3.70}, // Issue 3 / 4
}

// rcNode turns timed node states into box-averaged RC samples (volts),
// delivered to emit.
type rcNode struct {
	emit    func(v float64) // receives every completed sample (volts)
	profile int             // index into nodeVolts
	tau     float64         // RC time constant, T-states
	period  float64         // T-states per output sample

	started bool    // the first PinLevel fixes the time origin
	origin  uint64  // absolute T-state of the time origin
	pos     float64 // time rendered so far (T-states from origin)
	n       uint64  // samples completed since origin
	next    float64 // end of the current sample window
	x       float64 // node voltage (constant until the next report)
	y       float64 // RC output state
	acc     float64 // ∫y over the current window so far
}

// newRCNode builds a node with the default network (Issue 3/4 profile).
func newRCNode(emit func(v float64)) *rcNode {
	return &rcNode{
		emit:    emit,
		profile: 1,
		tau:     float64(cpuClockHz) / (2 * math.Pi * lowPassHz),
		period:  float64(cpuClockHz) / sampleRate,
	}
}

// reset forgets the time origin: the next report starts a new timeline.
func (r *rcNode) reset() {
	r.started = false
	r.pos, r.n, r.next = 0, 0, r.period
	r.x, r.y, r.acc = 0, 0, 0
}

// setIssue selects the voltage profile (Issue 2 vs Issue 3/4); it applies
// from the next report.
func (r *rcNode) setIssue(issue uint8) {
	r.profile = 1
	if issue == 2 {
		r.profile = 0
	}
}

// volts maps a node state to its voltage.
func (r *rcNode) volts(ear, mic, tape bool) float64 {
	idx := 0
	if ear {
		idx |= 2
	}
	if mic {
		idx |= 1
	}
	v := nodeVolts[r.profile][idx]
	if tape {
		v += tapeVolts
	}
	return v
}

// pinLevel renders the network up to absolute T-state t with the previous
// node voltage, then applies the new state. The first report (or a report
// going back in time, i.e. a new timeline) sets the origin with the
// network settled at the new voltage, so there is no start-up click.
func (r *rcNode) pinLevel(t uint64, ear, mic, tape bool) {
	v := r.volts(ear, mic, tape)
	if !r.started || t < r.origin || float64(t-r.origin) < r.pos {
		r.reset()
		r.started = true
		r.origin = t
		r.x, r.y = v, v
		return
	}
	r.advance(float64(t - r.origin))
	r.x = v
}

// advance integrates the network up to time to (T-states from origin),
// completing every sample window it crosses.
func (r *rcNode) advance(to float64) {
	for to >= r.next {
		r.integrate(r.next - r.pos)
		r.emit(r.acc / r.period)
		r.acc = 0
		r.pos = r.next
		r.n++
		r.next = float64(r.n+1) * r.period
	}
	r.integrate(to - r.pos)
	r.pos = to
}

// integrate advances the RC state by dt T-states at constant x,
// accumulating the exact integral of the output.
func (r *rcNode) integrate(dt float64) {
	if dt <= 0 {
		return
	}
	e := math.Exp(-dt / r.tau)
	d := r.y - r.x
	r.acc += r.x*dt + d*r.tau*(1-e)
	r.y = r.x + d*e
}
