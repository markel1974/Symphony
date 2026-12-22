package board

import (
	"github.com/markel1974/symphony/src/references"
)

// ue7Instance is the instance of the 74LS193 used as programmable clock divider (UE7).
const ue7Instance = 0

// masterClockPerCycle is the number of 16 MHz crystal (Y1) periods per emulated
// 1 MHz CPU cycle (the CPU clock is the crystal divided by 16 by UD5/UC6).
const masterClockPerCycle = 16

// densityDataMask selects the density bits wired to D0-D1 (D2-D3 are grounded).
const densityDataMask = uint8(0x03)

// IEncoderClockInput is the input driven by the encoder/decoder clock trace (the
// inverted carry of the programmable divider): the CPU pin of UF4, the bit cell
// counter. level is electrical (true = high).
type IEncoderClockInput interface {
	SetEncoderClock(level bool)
}

// UE7Socket is the board wiring of the 74LS193 used as programmable
// clock divider for the read/write electronics: UE7 on the 1540/1541 long board
// (schematic 1540001), UE6 on the short board (1540049); integrated in the gate
// array on later models.
//
// WIRING:
//   - CPU (count up) <- 16 MHz crystal Y1;
//   - CPD (count down) <- tied high (only counts up);
//   - D0, D1 <- VIA2 PB5, PB6 (density / CLOCK SEL A, B); D2, D3 <- ground;
//   - T̅C̅U (carry) -> UE5c/UE5d (74LS02) -> P̅L̅: the counter reloads itself;
//   - inverted carry -> encoder/decoder clock (UF4 clock).
//
// The NOR gates also combine the bit-sync pulse of the 9602 one-shot (a "1" read
// from the disk resets the divider to keep the clock in phase with the data):
// not modeled yet, it belongs to the bit-level read path.
//
// PROPAGATION DELAY:
// At 16 MHz half a clock period (31 ns) is comparable to the delay of T̅C̅U plus
// the two NOR gates, so the reload pulse overlaps the next rising edge, which is
// swallowed (P̅L̅ low inhibits counting). The chip therefore counts d..15 plus one
// lost edge: division by 16-d = 13/14/15/16 for d = 3/2/1/0, as documented in the
// service manual. The socket models this by applying the reload one half clock
// after the carry, around the next rising edge.
type UE7Socket struct {
	chip        references.I74LS193
	label       string
	parent      references.IComponent
	component   references.IComponent
	output      IEncoderClockInput
	loadPending bool
	hwId        string
}

// NewUE7Socket creates the socket; output receives the divided clock.
func NewUE7Socket(parent references.IComponent, label string, output IEncoderClockInput) *UE7Socket {
	s := &UE7Socket{
		parent: parent,
		label:  label,
		output: output,
	}
	s.hwId = references.IdI74LS193(s.chip, s.label, ue7Instance)
	return s
}

// HardwareId returns the hardware identifier of the chip in this socket.
func (s *UE7Socket) HardwareId() string {
	return s.hwId
}

// Wire resolves the chip in the socket and connects its pins.
func (s *UE7Socket) Wire() error {
	var err error
	s.component = s.parent.GetChildByHardwareId(s.HardwareId())
	if s.chip, err = references.ComponentToI74LS193(s.component); err != nil {
		return err
	}
	return s.insert(s.chip)
}

// insert binds the chip outputs to this socket and sets the static input levels.
func (s *UE7Socket) insert(chip references.I74LS193) error {
	s.chip = chip
	if err := s.chip.Bind(s); err != nil {
		return err
	}
	s.Reset()
	return nil
}

// Reset restores the chip power-on state with the static wiring: CPD tied high,
// P̅L̅ released, MR low.
func (s *UE7Socket) Reset() {
	s.loadPending = false
	if s.chip == nil {
		return
	}
	s.chip.Reset()
	s.chip.SetCPD(true)
	s.chip.SetMR(false)
	s.chip.SetPL(true)
}

// SetDensity drives D0-D1 from VIA2 PB5-PB6 (value 0..3).
func (s *UE7Socket) SetDensity(d uint8) {
	s.chip.SetD(d & densityDataMask)
}

// OscillatorTick advances the 16 MHz crystal by one emulated CPU cycle
// (masterClockPerCycle periods on the CPU input).
//
// The 16 crystal edges of one CPU cycle are serialized: nothing else in the
// emulation runs between them, so the intermediate values of the counter are
// not observable. Only the carries matter (at most 2 per µs, 16/13 at d = 3),
// with their delayed reload. The loop therefore runs per event, not per edge:
// the chip jumps to the next carry in one call (ClockCPU), the reload edge is
// applied explicitly, and the remaining edges are applied in one more jump.
// Equivalent to 16 single edges at the outputs (see the socket tests), at a
// fraction of the cost.
func (s *UE7Socket) OscillatorTick() {
	for edges := masterClockPerCycle; edges > 0; {
		if s.loadPending {
			// Delayed reload pulse (T̅C̅U through UE5c/UE5d) overlaps this rising edge.
			s.chip.SetPL(false)
			s.chip.SetCPU(true)
			s.chip.SetPL(true)
			s.chip.SetCPU(false)
			s.loadPending = false
			edges--
			continue
		}
		edges = s.chip.ClockCPU(edges)
	}
}

// SignalTCU receives the carry output. The inverted carry is the encoder/decoder
// clock (UF4 CPU pin); a carry (falling edge) also starts the delayed reload of P̅L̅.
func (s *UE7Socket) SignalTCU(level bool) {
	if !level {
		s.loadPending = true
	}
	if s.output != nil {
		s.output.SetEncoderClock(!level)
	}
}

// SignalQ receives the counter outputs: not connected on UE7/UE6.
func (s *UE7Socket) SignalQ(_ uint8) {
}

// SignalTCD receives the borrow output: not connected (the counter only counts up).
func (s *UE7Socket) SignalTCD(_ bool) {
}
