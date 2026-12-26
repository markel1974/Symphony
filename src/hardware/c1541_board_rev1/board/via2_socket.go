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
	Q() uint8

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
	paLatch     uint8 // Port A input latch (ACR latching on CA1 = !BYTE SYNC)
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

// Reset reinitializes the VIA2Socket's internal state by setting prbPrev to 0 and invoking the Reset method of IMos6522.
func (v *VIA2Socket) Reset() {
	v.prbPrev = 0
	v.paLatch = 0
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

// ReadPortA returns the Port A input latch.
//
// HARDWARE BEHAVIOR:
// UD2 reaches Port A through UC3 (74LS245); the ROM enables Port A latching
// (ACR = $41) with CA1 driven by !BYTE SYNC, so the CPU reads the byte latched
// at the last BYTE READY. Reading does not clear it.
func (v *VIA2Socket) ReadPortA() uint8 {
	return v.paLatch
}

// LatchPortA latches UD2 into the Port A input latch: called on the falling edge
// of !BYTE SYNC (CA1). In write mode UC3 is disabled and the latch keeps its value.
func (v *VIA2Socket) LatchPortA() {
	if v.writing || v.read == nil {
		return
	}
	v.paLatch = v.read.Q()
}

// ReadPortB reads the current state of Port B, applying control masks and the photocell state, and returns the result.
func (v *VIA2Socket) ReadPortB() uint8 {
	prb := v.ReadPRB()
	p := prb & noPhotocellControl
	photocellState := v.mec.WriteProtectionState()
	if v.read != nil && v.read.BlockSync() { // UC2 !BLOCK SYNC -> PB7 (active low)
		return (p & syncArrivedControl) | photocellState
	} else {
		return (p | dataArrivedControl) | photocellState
	}
}

// ReadCA1 returns the state of the CA1 control line as a boolean value.
func (v *VIA2Socket) ReadCA1() bool {
	return false
}

// ReadCA2 returns the state of the CA2 control line when configured as an input.
func (v *VIA2Socket) ReadCA2() bool {
	return false
}

// ReadCB1 returns the current state of the CB1 control line as a boolean value.
func (v *VIA2Socket) ReadCB1() bool {
	return false
}

// WriteCA2 receives the CA2 output line (SOE — Set Overflow Enable on C1541 VIA2).
func (v *VIA2Socket) WriteCA2(_ bool) {
}

// WriteCB1 receives the CB1 serial clock output line (unused on C1541 VIA2).
func (v *VIA2Socket) WriteCB1(_ bool) {
}

// ReadCB2 checks and returns the state of the Control Register B2 signal line as a boolean value.
func (v *VIA2Socket) ReadCB2() bool {
	return false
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
		v.density.SetDensity((prb & densityControl) >> densityShift)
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

// SignalPCR updates the Peripheral Control Register (PCR) with the specified value using the mechanic's SetWrite method.
func (v *VIA2Socket) SignalPCR(pcr uint8) {
	//Bits #1-#3: %111 = Attach Byte Ready line to overflow processor flag.
	//Whenever a data byte has been successfully read from or written to disk, V flag is set to 1.
	//Bits #5-#7: Head control; %111 = Operand (0xE0); %110 = Write (0xC0).
	hc := pcr & 0xE0
	v.writing = hc == 0xC0
	v.mec.SetWrite(v.writing)
	if v.read != nil {
		v.read.SetReadWrite(v.writing) // R/W̅ -> UC2
	}
	//NOT CONNECTED
	//if (pcr & 0x0E) == 0x0C {
	//	v.WriteCB2(false)
	//} else if (v.pcr & 0x0E) == 0x0E {
	//	v.WriteCB2(true)
	//}
}

// WriteCB2 updates or signals the CB2 control line with the provided boolean value for the VIA2Socket.
func (v *VIA2Socket) WriteCB2(_ bool) {
}

// SOEnabled reports whether VIA2 enables the BYTE READY -> CPU SO connection.
//
// HARDWARE BEHAVIOR:
// CA2 of VIA2 is the SOE (Set Overflow Enable) line. PCR bits 1-3 = %111 drive
// CA2 high, which lets the BYTE READY pulse reach the 6502 SO pin.
func (v *VIA2Socket) SOEnabled() bool {
	pcr := v.IMos6522.ReadByte(0xc)
	return (pcr & 0x0e) == 0x0e
}
