package board

import (
	"github.com/markel1974/symphony/src/references"
)

// ud2Instance is the instance of the 74LS164 used as read shift register (UD2).
const ud2Instance = 0

// ue4Mask keeps the two bits of the UE4A/UE4B extension of the read shift register.
const ue4Mask = uint8(0x03)

// IReadDataLine is the serial data line of the data separator (UE5A output):
// the bit of the current bit cell read from the disk.
type IReadDataLine interface {
	DataBit() bool
}

// IBlockSyncInput receives the SYNC line (true = SYNC active, i.e. !BLOCK SYNC low).
type IBlockSyncInput interface {
	SetBlockSync(sync bool)
}

// UD2Socket is the board wiring of the 74LS164 used as read shift register, UD2
// on the 1540/1541 long board (schematic 1540001), together with the SYNC
// detector it feeds.
//
// WIRING:
//   - A (pin 1) <- VCC;
//   - B (pin 2) <- serial data, UE5A (74LS02) NOR of UF4 QC/QD: the data separator
//     output. In the byte-level disk model the mechanic drives this line with the
//     bits of the byte under the head, MSB first, one per bit cell;
//   - CP (pin 8) <- UF4 QB (bit cell clock);
//   - M̅R̅ (pin 9) <- VCC (never cleared);
//   - Q0-Q7 -> UC3 (74LS245) -> VIA2 Port A (read latch), and -> UC2.
//
// GATES / FLIP-FLOPS (modeled here until extracted as chips):
//   - UE4A/UE4B (74LS74): two flip-flops clocked by QB that extend UD2 to 10 bits
//     (they take Q7 and then their own output);
//   - UC2 (74LS133, 13-input NAND): 8 inputs from UD2, 2 from UE4, R/W̅ (high only
//     when reading), 2 tied high -> !BLOCK SYNC: low when the last 10 bits read
//     are all 1 in read mode. It drives UE3 P̅L̅ (byte phase lock) and VIA2 PB7.
type UD2Socket struct {
	chip      references.I74LS164
	label     string
	parent    references.IComponent
	component references.IComponent
	data      IReadDataLine
	syncOut   IBlockSyncInput
	q         uint8 // UD2 outputs Q0-Q7
	ue4       uint8 // UE4A/UE4B: bit 0 = UE4A (older Q7), bit 1 = UE4B
	cp        bool  // clock level (UF4 QB)
	writing   bool  // R/W̅ line low (write mode): UC2 disabled
	sync      bool  // SYNC active (!BLOCK SYNC low)
	hwId      string
}

// NewUD2Socket creates the socket. data drives the serial input, syncOut receives
// the SYNC line (UE3 P̅L̅).
func NewUD2Socket(parent references.IComponent, label string, data IReadDataLine, syncOut IBlockSyncInput) *UD2Socket {
	s := &UD2Socket{
		parent:  parent,
		label:   label,
		data:    data,
		syncOut: syncOut,
	}
	s.hwId = references.IdI74LS164(s.chip, s.label, ud2Instance)
	return s
}

// HardwareId returns the hardware identifier of the chip in this socket.
func (s *UD2Socket) HardwareId() string {
	return s.hwId
}

// Wire resolves the chip in the socket and connects its pins.
func (s *UD2Socket) Wire() error {
	var err error
	s.component = s.parent.GetChildByHardwareId(s.HardwareId())
	if s.chip, err = references.ComponentToI74LS164(s.component); err != nil {
		return err
	}
	return s.insert(s.chip)
}

// insert binds the chip outputs to this socket and sets the static input levels.
func (s *UD2Socket) insert(chip references.I74LS164) error {
	s.chip = chip
	if err := s.chip.Bind(s); err != nil {
		return err
	}
	s.Reset()
	return nil
}

// Reset restores the chip power-on state with the static wiring: A and M̅R̅ high.
func (s *UD2Socket) Reset() {
	if s.chip == nil {
		return
	}
	s.chip.Reset()
	s.chip.SetA(true)
	s.chip.SetMR(true)
	s.q = s.chip.Q()
	s.ue4 = 0
	s.cp = false
	s.evaluate()
}

// SetSerialClock drives CP from UF4 QB. On the rising edge UE4A/B take the
// previous Q7 and UE4A, and UD2 shifts in the serial data of the cell just read.
func (s *UD2Socket) SetSerialClock(level bool) {
	if s.chip == nil || level == s.cp {
		return
	}
	s.cp = level
	if level {
		s.ue4 = ((s.ue4 << 1) | (s.q >> 7)) & ue4Mask
		s.chip.SetB(s.data != nil && s.data.DataBit())
	}
	s.chip.SetCP(level)
	s.evaluate()
}

// SetReadWrite drives the R/W̅ input of UC2 (write = true: R/W̅ low, SYNC disabled).
func (s *UD2Socket) SetReadWrite(write bool) {
	s.writing = write
	s.evaluate()
}

// Q returns the UD2 outputs (seen through UC3 by VIA2 Port A).
func (s *UD2Socket) Q() uint8 {
	return s.q
}

// BlockSync reports the SYNC line (true = SYNC active), read by VIA2 PB7.
func (s *UD2Socket) BlockSync() bool {
	return s.sync
}

// SignalQ receives the UD2 outputs Q0-Q7.
func (s *UD2Socket) SignalQ(q uint8) {
	s.q = q
	s.evaluate()
}

// evaluate computes UC2 and propagates SYNC line changes.
func (s *UD2Socket) evaluate() {
	sync := !s.writing && s.q == 0xff && s.ue4 == ue4Mask
	if sync == s.sync {
		return
	}
	s.sync = sync
	if s.syncOut != nil {
		s.syncOut.SetBlockSync(sync)
	}
}
