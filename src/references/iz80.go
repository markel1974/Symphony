package references

import (
	"fmt"
)

// IZ80 defines an interface for emulating a Z80 CPU and managing its operations and interactions.
type IZ80 interface {
	Setup() error

	Bind(socket IZ80Socket, quartz IQuartz, bus IZ80Bus) error

	Connect() error

	Reset()

	Emulate()

	// Interrupt request lines driven by the board. /INT is level
	// triggered: TriggerIRQ asserts it, ClearIRQ releases it (a request
	// still pending when the line is released is lost, as on the chip).
	// /NMI is edge triggered and latched.
	TriggerIRQ()
	ClearIRQ()
	TriggerNMI()

	GetA() uint8
	SetA(v uint8)
	GetF() uint8
	SetF(v uint8)

	GetB() uint8
	GetC() uint8
	GetD() uint8
	GetE() uint8
	GetH() uint8
	GetL() uint8

	GetBC() uint16
	GetDE() uint16
	GetHL() uint16

	GetSP() uint16
	GetPC() uint16
	GetI() uint8
	GetR() uint8

	SetSP(v uint16)
	SetPC(v uint16)
	SetI(v uint8)
	SetR(v uint8)
}

// IZ80Bus is the Z80 system bus as seen by the CPU: memory cycles
// (/MREQ), I/O cycles (/IORQ, IN/OUT) and the interrupt acknowledge cycle
// (/M1 + /IORQ), which returns the byte the peripheral places on the data
// bus (IM0 opcode, IM2 vector low byte; ignored in IM1).
type IZ80Bus interface {
	Read(addr uint16) uint8
	Write(addr uint16, value uint8)
	In(port uint16) uint8
	Out(port uint16, value uint8)
	InterruptAcknowledge(addr uint16) uint8
}

// IZ80Socket provides an interface for facilitating communication and interaction with the Z80 CPU.
type IZ80Socket interface {
}

// IdIZ80 generates a unique identifier for an IZ80 component using its label, instance index, and reference identity.
func IdIZ80(v IZ80, label string, instance int) string {
	return IdInternalComponent(label, instance, InterfaceName(&v))
}

// ComponentToIZ80 converts a given IComponent to an IZ80 type, returning an error if the conversion is invalid or the component is nil.
func ComponentToIZ80(component IComponent) (IZ80, error) {
	if component == nil {
		return nil, fmt.Errorf("component IZ80 is nil")
	}
	v, ok := component.(IZ80)
	if !ok {
		return nil, fmt.Errorf("component is not a IZ80")
	}
	return v, nil
}
