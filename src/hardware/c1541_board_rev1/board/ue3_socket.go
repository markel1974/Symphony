package board

import (
	"github.com/markel1974/symphony/src/references"
)

// ue3Instance is the instance of the 74LS191 used as bit counter (UE3).
const ue3Instance = 0

// UF4 outputs used by the UE3 gates.
const (
	uf4QA = uint8(0x01) // UF4 QA
	uf4QB = uint8(0x02) // UF4 QB: bit cell clock
)

// ue3ByteComplete selects UE3 Q0-Q2 (Q3 is not connected): all high = count 7.
const ue3ByteComplete = uint8(0x07)

// IByteSyncOutput receives the !BYTE SYNC line (UF3C output, active low): the
// BYTE READY signal, wired to the 6502 SO pin and to VIA2 CA1.
type IByteSyncOutput interface {
	SetByteSync(level bool)
}

// IWriteRegisterLoad is the LOAD input of UD3 (74LS165), driven by UF3B.
type IWriteRegisterLoad interface {
	LoadWriteRegister()
}

// ISOELine reads the SOE line (VIA2 CA2, Set Overflow Enable).
type ISOELine interface {
	SOEnabled() bool
}

// UE3Socket is the board wiring of the 74LS191 used as bit counter, UE3 on the
// 1540/1541 long board (schematic 1540001): it counts the bit cells and locks
// the bytes onto the data after every SYNC.
//
// WIRING:
//   - CP (pin 14) <- UF4 QB (bit cell clock);
//   - C̅E̅ (pin 4), D/U̅ (pin 5) <- ground: always counting up;
//   - P̅L̅ (pin 11) <- !BLOCK SYNC (UC2 74LS133, active only when reading);
//     D0-D2 <- ground, D3 not connected: while SYNC is active the counter is held
//     at 0, and it restarts at the first 0 bit (byte phase lock);
//   - Q0, Q1, Q2 -> UF3A (74LS10) NAND -> UC1E (74LS14) inverter = "byte complete"
//     (count 7); Q3, TC, R̅C̅ not connected.
//
// GATES (combinational, modeled here until extracted as chips):
//   - UF3B = NAND(byte complete, UF4 QA, UF4 QB) -> UD3 LOAD (active low): Port A
//     is loaded into the write shift register when UE3 = 7 and UF4 = 3, 7, 11, 15;
//   - UC5B = NOR(UF4 QB) = NOT QB;
//   - UF3C = NAND(byte complete, UC5B, SOE) -> !BYTE SYNC (active low) -> 6502 SO
//     and VIA2 CA1: BYTE READY, half a bit cell after the 8th bit, only if VIA2
//     enables SOE (CA2).
//
// SOE changes are seen at the next UF4 output change (less than 1 µs later).
type UE3Socket struct {
	chip      references.I74LS191
	label     string
	parent    references.IComponent
	component references.IComponent
	byteSync  IByteSyncOutput
	ud3       IWriteRegisterLoad
	soe       ISOELine
	uf4Q      uint8 // UF4 outputs Q0-Q3
	q         uint8 // UE3 outputs Q0-Q3
	ud3Load   bool  // UF3B output level (low = load)
	byteReady bool  // UF3C output level (low = BYTE SYNC)
	hwId      string
}

// NewUE3Socket creates the socket. byteSync receives !BYTE SYNC, ud3 the UD3 load,
// soe provides the SOE line level.
func NewUE3Socket(parent references.IComponent, label string, byteSync IByteSyncOutput, ud3 IWriteRegisterLoad, soe ISOELine) *UE3Socket {
	s := &UE3Socket{
		parent:    parent,
		label:     label,
		byteSync:  byteSync,
		ud3:       ud3,
		soe:       soe,
		ud3Load:   true,
		byteReady: true,
	}
	s.hwId = references.IdI74LS191(s.chip, s.label, ue3Instance)
	return s
}

// HardwareId returns the hardware identifier of the chip in this socket.
func (s *UE3Socket) HardwareId() string {
	return s.hwId
}

// Wire resolves the chip in the socket and connects its pins.
func (s *UE3Socket) Wire() error {
	var err error
	s.component = s.parent.GetChildByHardwareId(s.HardwareId())
	if s.chip, err = references.ComponentToI74LS191(s.component); err != nil {
		return err
	}
	return s.insert(s.chip)
}

// insert binds the chip outputs to this socket and sets the static input levels.
func (s *UE3Socket) insert(chip references.I74LS191) error {
	s.chip = chip
	if err := s.chip.Bind(s); err != nil {
		return err
	}
	s.Reset()
	return nil
}

// Reset restores the chip power-on state with the static wiring: C̅E̅ and D/U̅
// grounded, D0-D3 grounded, P̅L̅ released (no SYNC).
func (s *UE3Socket) Reset() {
	if s.chip == nil {
		return
	}
	s.chip.Reset()
	s.chip.SetCE(false)
	s.chip.SetDU(false)
	s.chip.SetD(0)
	s.chip.SetPL(true)
	s.q = s.chip.Q()
	s.evaluate()
}

// SetUF4Outputs receives the outputs of UF4: QB clocks UE3, QA and QB feed the gates.
func (s *UE3Socket) SetUF4Outputs(q uint8) {
	if s.chip == nil {
		return // not inserted yet
	}
	s.uf4Q = q
	s.chip.SetCP(q&uf4QB != 0)
	s.evaluate()
}

// SetBlockSync drives P̅L̅ from the SYNC line (!BLOCK SYNC: low while SYNC is active).
func (s *UE3Socket) SetBlockSync(sync bool) {
	if s.chip == nil {
		return // not inserted yet
	}
	s.chip.SetPL(!sync)
	s.evaluate()
}

// UpdateSOE re-evaluates the combinational UF3C gate when the SOE line (VIA2 CA2) changes.
func (s *UE3Socket) UpdateSOE() {
	if s.chip == nil {
		return
	}
	s.evaluate()
}

// SignalQ receives the counter outputs Q0-Q3.
func (s *UE3Socket) SignalQ(q uint8) {
	s.q = q
	s.evaluate()
}

// SignalTC receives the terminal count output: not connected on UE3.
func (s *UE3Socket) SignalTC(_ bool) {
}

// SignalRC receives the ripple clock output: not connected on UE3.
func (s *UE3Socket) SignalRC(_ bool) {
}

// evaluate computes the gates UF3A/UC1E, UF3B, UC5B, UF3C and propagates their
// output changes.
func (s *UE3Socket) evaluate() {
	complete := s.q&ue3ByteComplete == ue3ByteComplete // UF3A + UC1E
	qa := s.uf4Q&uf4QA != 0
	qb := s.uf4Q&uf4QB != 0

	load := !(complete && qa && qb) // UF3B
	if load != s.ud3Load {
		s.ud3Load = load
		if !load && s.ud3 != nil {
			s.ud3.LoadWriteRegister()
		}
	}

	soe := s.soe != nil && s.soe.SOEnabled()
	ready := !(complete && !qb && soe) // UF3C (UC5B = NOT QB)
	if ready != s.byteReady {
		s.byteReady = ready
		if s.byteSync != nil {
			s.byteSync.SetByteSync(ready)
		}
	}
}
