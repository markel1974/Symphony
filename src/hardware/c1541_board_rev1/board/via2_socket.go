package board

import (
	"github.com/markel1974/symphony/src/hardware/c1541_board_rev1/mechanic"
	"github.com/markel1974/symphony/src/references"
)

// headControl defines bitmask [0,1] used for head step direction management; controls upward or downward movement.
const headControl = uint8(0x3)

// motorControl is a constant used to represent motor control functionality. Bit [2] toggles motor state: 0 = Off; 1 = On.
const motorControl = uint8(0x4)

// ledControl represents the bit mask for controlling the LED; 0 means Off and 1 means On.
const ledControl = uint8(0x8)

// photocellControl represents the control code for managing photocell-related operations in the system.
const photocellControl = uint8(0x10)

// densityControl selects PB5-PB6 (density / CLOCK SEL A, B), wired to D0-D1 of the
// programmable clock divider (74LS193, UE7/UE6).
const densityControl = uint8(0x60)

// densityShift aligns PB5-PB6 to D0-D1.
const densityShift = 5

// IDensityInput is the D0-D1 input of the programmable clock divider.
type IDensityInput interface {
	SetDensity(d uint8)
}

// IReadElectronics is the read path seen by VIA2: the read shift register UD2
// (through UC3 to Port A), the SYNC line (UC2 -> PB7) and the R/W̅ line (CB2).
type IReadElectronics interface {
	ReadByte() uint8

	BlockSync() bool

	SetReadWrite(write bool)
}

// dataArrivedControl defines a bitmask used to indicate the arrival of data in specific operations or controls.
const dataArrivedControl = uint8(0x80)

// noPhotocellControl is the bitwise complement of photocellControl, used to disable photocell control functionality.
const noPhotocellControl = ^photocellControl

// syncArrivedControl is the bitwise NOT of dataArrivedControl, used as a mask to determine sync state in data operations.
const syncArrivedControl = ^dataArrivedControl

// IVIA2SocketConnections represents an interface for managing socket communication specific to VIA2 interactions.
// LEDTrigger is responsible for controlling LED signals, accepting an 8-bit unsigned integer as an argument.
// IRQClearTrigger clears the IRQ (Interrupt Request) signal, taking a 32-bit unsigned integer as input.
// IRQTrigger triggers the IRQ signal, taking a 32-bit unsigned integer as an input parameter.
type IVIA2SocketConnections interface {
	LedActivity(bool2 bool)

	IRQClearTrigger(uint32)

	IRQTrigger(uint32)

	SOEChanged()
}

// VIA2Socket represents a data and signal interface between a VIA chip and a socket, utilizing a mechanic component for operations.
type VIA2Socket struct {
	references.IMos6522
	label       string
	parent      references.IComponent
	component   references.IComponent
	mec         mechanic.IMechanic
	density     IDensityInput
	read        IReadElectronics
	connections IVIA2SocketConnections
	paLatch     uint8 // Port A input latch updated on every !BYTE SYNC falling edge
	soe         bool  // CA2 output/pull-up level (SOE -> UF3C, idle high)
	writing     bool  // CB2 low: head in write mode (UC3 disabled)
	intrId      uint32
	prbPrev     uint8
	hwId        string
}

// NewVIA2Socket initializes a new VIA2Socket with the provided connections and mechanic, configuring IRQ and initial state.
func NewVIA2Socket(parent references.IComponent, label string, connections IVIA2SocketConnections, mec mechanic.IMechanic, density IDensityInput, read IReadElectronics) *VIA2Socket {
	v := &VIA2Socket{
		IMos6522:    nil,
		parent:      parent,
		label:       label,
		mec:         mec,
		density:     density,
		read:        read,
		connections: connections,
		paLatch:     0,
		soe:         true,
		intrId:      intrIrqVIA2Bit,
		prbPrev:     0,
	}
	v.hwId = references.IdIMos6522(v.IMos6522, v.label, 1)
	return v
}

func (v *VIA2Socket) HardwareId() string {
	return v.hwId
}

// Wire initializes the VIA2Socket by configuring its IMos6522 component and applying its configuration settings.
func (v *VIA2Socket) Wire() error {
	var err error
	v.component = v.parent.GetChildByHardwareId(v.HardwareId())
	if v.IMos6522, err = references.ComponentToIMos6522(v.component); err != nil {
		return err
	}
	if err = v.IMos6522.Bind(v); err != nil {
		return err
	}
	return nil
}

// Reset reinitializes the VIA2Socket's internal state and invokes the Reset method of IMos6522.
func (v *VIA2Socket) Reset() {
	v.prbPrev = 0
	v.paLatch = 0
	v.soe = true
	v.writing = false
	v.IMos6522.Reset()
}

// LedActivity triggers an LED indication based on the provided byte data, utilizing the established socket connections.
func (v *VIA2Socket) LedActivity(led bool) {
	v.connections.LedActivity(led)
}

// IRQClearTrigger clears the interrupt request (IRQ) signal associated with the current VIA2Socket instance.
func (v *VIA2Socket) IRQClearTrigger() {
	v.connections.IRQClearTrigger(v.intrId)
}

// IRQTrigger triggers an interrupt request (IRQ) for the associated connection using the stored interrupt Id.
func (v *VIA2Socket) IRQTrigger() {
	v.connections.IRQTrigger(v.intrId)
}

// ReadPortA returns the byte seen on VIA2 PA0-PA7:
//   - In write mode (CB2 low), UC3 (74LS245) is disabled and floating pins pull high ($FF).
//   - When ACR bit 0 = 1 (latched mode, used by CBM DOS, JiffyDOS, and alignment tools),
//     returns paLatch captured on the latest !BYTE SYNC falling edge.
//   - When ACR bit 0 = 0 (transparent mode, used by cycle-counted fastloaders with SOE disabled),
//     returns the live UD2 shift-register outputs directly.
func (v *VIA2Socket) ReadPortA() uint8 {
	if v.writing {
		return 0xff
	}
	if (v.ReadACR() & 0x01) != 0 {
		return v.paLatch
	}
	return v.read.ReadByte()
}

// LatchPortA captures UD2 into paLatch on every falling edge of !BYTE SYNC.
func (v *VIA2Socket) LatchPortA() {
	if v.writing {
		return
	}
	v.paLatch = v.read.ReadByte()
}

// ReadPortB reads the current state of Port B, applying the UC1F (74LS14) write-protect
// photocell inverter on PB4 (1 = writable, 0 = write-protected) and UC2 !BLOCK SYNC on PB7.
func (v *VIA2Socket) ReadPortB() uint8 {
	prb := v.ReadPRB()
	p := prb & noPhotocellControl
	photocellState := (v.mec.WriteProtectionState() ^ photocellControl) & photocellControl
	if v.read.BlockSync() { // UC2 !BLOCK SYNC -> PB7 (active low)
		return (p & syncArrivedControl) | photocellState
	}
	return (p | dataArrivedControl) | photocellState
}

// ReadCA1 returns false so VIA2's internal IFR[CA1] latch freeze does not lock Port A across skipped bytes.
func (v *VIA2Socket) ReadCA1() bool {
	return false
}

// ReadCA2 returns the pulled-up state of CA2 when configured as an input (SOE floats high into UF3C 74LS10).
func (v *VIA2Socket) ReadCA2() bool {
	return true
}

// ReadCB1 returns the current state of the CB1 control line as a boolean value.
func (v *VIA2Socket) ReadCB1() bool {
	return true
}

// WriteCA2 receives the CA2 line (SOE — Set Overflow Enable on C1541 VIA2).
// Both manual-high (PCR[3:1]=111, $EE) and input/pulled-high modes (PCR[3]=0, e.g. $E0) hold CA2 high.
func (v *VIA2Socket) WriteCA2(level bool) {
	if v.soe == level {
		return
	}
	v.soe = level
	if v.connections != nil {
		v.connections.SOEChanged()
	}
}

// WriteCB1 receives the CB1 serial clock output line (unused on C1541 VIA2).
func (v *VIA2Socket) WriteCB1(_ bool) {
}

// ReadCB2 returns the pulled-up state of CB2 when configured as an input (R/W̅ floats high = read mode).
func (v *VIA2Socket) ReadCB2() bool {
	return true
}

// ReadPB6 reads the state of the PB6 pin from the VIA2Socket and returns a boolean value indicating its state.
func (v *VIA2Socket) ReadPB6() bool {
	return false
}

// SignalPRA writes the provided value to the Peripheral Register A (PRA) using the mechanic's WriteByte function.
func (v *VIA2Socket) SignalPRA(pra uint8) {
	v.mec.WriteByte(pra)
}

// SignalPRB updates the PRB register and triggers actions based on the change in its bits compared to the previous value.
// Bits [0,1]: Controls head step direction; increasing or decreasing the value moves the head up or down respectively.
// Bit [2]: Controls motor state; 0 = Off, 1 = On.
// Bit [3]: Controls LED state; 0 = Off, 1 = On.
// Bit [4]: Indicates write protect status; 0 = Disk protected, 1 = Disk not protected (not fully implemented).
// Bits [5-6]: Represents data density levels (not fully implemented).
// Bit [7]: Indicates whether SYNC or data bytes are being read (not fully implemented).
func (v *VIA2Socket) SignalPRB(prb uint8) {
	prevPrb := v.prbPrev
	v.prbPrev = prb
	m := prevPrb ^ prb

	//bit [0,1]
	//Head step direction.
	//Decrease value (%00-%11-%10-%01-%00...) to move head downwards
	//Increase value (%00-%01-%10-%11-%00...) to move head upwards
	if (m & headControl) != 0 {
		if (prevPrb & headControl) == ((prb + 1) & headControl) {
			v.mec.MoveHeadOut()
		} else if (prevPrb & headControl) == ((prb - 1) & headControl) {
			v.mec.MoveHeadIn()
		}
	}
	//bit [2]
	//Motor control; 0 = Off; 1 = On.
	if (m & motorControl) != 0 {
		motorOn := (prb & motorControl) != 0
		v.mec.SetMotor(motorOn)
		//fmt.Println("TODO - MOTOR", motorOn)
	}
	//bit [3]
	//LED control; 0 = Off; 1 = On.
	if (m & ledControl) != 0 {
		led := false
		if (prb & ledControl) != 0 {
			led = true
		}
		v.connections.LedActivity(led)
	}
	//bit [4]
	//Write protect photocell status; 0 = Write protect tab covered, disk protected; 1 = Tab uncovered, disk not protected.
	//if (m & photocellControl) != 0 {
	//photocell := (data & photocellControl) != 0
	//fmt.Println("TODO - PHOTOCELL", photocell)
	//}
	//bit [5-6]:
	//Code density; %00 = Lowest; %11 = Highest. Wired to D0-D1 of the programmable
	//clock divider (74LS193): divide by 16-d => bit cell 4.00/3.75/3.50/3.25 µs.
	if (m & densityControl) != 0 {
		d := (prb & densityControl) >> densityShift
		v.density.SetDensity(d)
		if v.mec != nil {
			v.mec.SetDensity(d)
		}
	}
	//Bit [7]
	//0 = SYNC marks are being currently read from disk; 1 = Code bytes are being read.
	//if (m & dataArrivedControl) != 0 {
	//sync := (prb & syncControl) != 0
	//fmt.Println("TODO - DATA ARRIVED", !sync)
	//} else {
	//sync := (prb & syncControl) != 0
	//fmt.Println("TODO - SYNC ARRIVED", !sync)
	//}
}

// SignalDDRA updates the Code Direction Register A (DDRA) with specified values, affecting the VIA port configuration.
func (v *VIA2Socket) SignalDDRA(_ uint8) {

}

// SignalDDRB writes data to the Code Direction Register B (DDRB) of the VIA2Socket, configuring the I/O port direction.
func (v *VIA2Socket) SignalDDRB(_ uint8) {

}

// SignalPCR receives PCR updates; actual CA2 (SOE) and CB2 (R/W̅) pin states are driven via WriteCA2 and WriteCB2.
func (v *VIA2Socket) SignalPCR(_ uint8) {
}

// WriteCB2 receives the CB2 line (R/W̅ head mode: high = read, low = write).
func (v *VIA2Socket) WriteCB2(level bool) {
	writing := !level
	if v.writing == writing {
		return
	}
	v.writing = writing
	v.mec.SetWrite(writing)
	v.read.SetReadWrite(writing) // R/W̅ -> UC2
}

// SOEnabled reports whether VIA2 enables the BYTE READY -> CPU SO / VIA2 CA1 gate (UF3C).
func (v *VIA2Socket) SOEnabled() bool {
	return v.soe
}
