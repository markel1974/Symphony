package board

import (
	"github.com/markel1974/symphony/src/references"
)

// uf4Instance is the instance of the 74LS193 used as bit cell counter (UF4).
const uf4Instance = 1

// IUF4OutputsInput receives the outputs Q0-Q3 of UF4 (UE3 clock and gates).
type IUF4OutputsInput interface {
	SetUF4Outputs(q uint8)
}

// ISerialClockInput is the clock input of the read shift register UD2 (UF4 QB).
type ISerialClockInput interface {
	SetSerialClock(level bool)
}

// IBitCellClockInput receives the bit cell clock: one call per rising edge of
// UF4 QB, i.e. one bit cell (4 encoder/decoder clock pulses). It advances the
// head to the next bit cell and clocks the write path (UD3, still in the head).
type IBitCellClockInput interface {
	BitCellClock()
}

// UF4Socket is the board wiring of the second 74LS193, UF4 on the
// 1540/1541 long board (schematic 1540001): a straight binary counter clocked by
// the encoder/decoder clock that produces the bit cells.
//
// WIRING:
//   - CPU (count up) <- inverted carry of UE7/UE6 (encoder/decoder clock);
//   - CPD <- tied high; P̅L̅ <- tied high (never loads); D0-D3 unused;
//   - MR (clear) <- read pulse of the 9602 one-shot: every "1" read from the disk
//     clears UF4 (and UE7), re-aligning the bit cells to the data (data separator).
//     In write mode the 9602 is disabled. The byte-level disk model has no flux
//     pulses, so MR stays low for now (bit-level read path, Action 0);
//   - QA, QB -> UE3 (74LS191) clock and gates UF3B/UF3C (UD3 load, BYTE SYNC);
//   - QB -> bit cell clock (UE3, UD2, UD3): one rising edge every 4 clock pulses;
//   - QC, QD -> UE5a (74LS02) NOR -> read data bit ("1" only in the first cell
//     after a flux pulse): used by the bit-level read path (Action 0).
type UF4Socket struct {
	chip      references.I74LS193
	label     string
	parent    references.IComponent
	component references.IComponent
	counter   IUF4OutputsInput
	serial    ISerialClockInput
	output    IBitCellClockInput
	qb        bool
	hwId      string
}

// NewUF4Socket creates the socket; counter receives the UF4 outputs (UE3 and its
// gates), output the bit cell clock (read/write shift registers).
func NewUF4Socket(parent references.IComponent, label string, counter IUF4OutputsInput, serial ISerialClockInput, output IBitCellClockInput) *UF4Socket {
	s := &UF4Socket{
		parent:  parent,
		label:   label,
		counter: counter,
		serial:  serial,
		output:  output,
	}
	s.hwId = references.IdI74LS193(s.chip, s.label, uf4Instance)
	return s
}

// HardwareId returns the hardware identifier of the chip in this socket.
func (s *UF4Socket) HardwareId() string {
	return s.hwId
}

// Wire resolves the chip in the socket and connects its pins.
func (s *UF4Socket) Wire() error {
	var err error
	s.component = s.parent.GetChildByHardwareId(s.HardwareId())
	if s.chip, err = references.ComponentToI74LS193(s.component); err != nil {
		return err
	}
	return s.insert(s.chip)
}

// insert binds the chip outputs to this socket and sets the static input levels.
func (s *UF4Socket) insert(chip references.I74LS193) error {
	s.chip = chip
	if err := s.chip.Bind(s); err != nil {
		return err
	}
	s.Reset()
	return nil
}

// Reset restores the chip power-on state with the static wiring: CPD and P̅L̅
// tied high, MR low (no read pulses), D0-D3 unused (0).
func (s *UF4Socket) Reset() {
	if s.chip == nil {
		return
	}
	s.chip.Reset()
	s.chip.SetD(0)
	s.chip.SetCPD(true)
	s.chip.SetPL(true)
	s.chip.SetMR(false)
	s.qb = s.chip.Q()&uf4QB != 0
}

// SetEncoderClock drives the CPU pin from the encoder/decoder clock trace.
func (s *UF4Socket) SetEncoderClock(level bool) {
	if s.chip == nil {
		return // not inserted yet (UE7 is wired before UF4)
	}
	s.chip.SetCPU(level)
}

// SignalQ receives the counter outputs. On a QB edge the order follows the
// propagation on the board: UE3 counts with the SYNC level before the edge,
// UD2 shifts in the bit of the cell just read (UC2 may then change SYNC), and
// finally the head moves on to the next bit cell.
func (s *UF4Socket) SignalQ(q uint8) {
	if s.counter != nil {
		s.counter.SetUF4Outputs(q)
	}
	qb := q&uf4QB != 0
	if s.serial != nil {
		s.serial.SetSerialClock(qb)
	}
	if qb && !s.qb && s.output != nil {
		s.output.BitCellClock()
	}
	s.qb = qb
}

// SignalTCU receives the carry output: not connected on UF4.
func (s *UF4Socket) SignalTCU(_ bool) {
}

// SignalTCD receives the borrow output: not connected on UF4.
func (s *UF4Socket) SignalTCD(_ bool) {
}
