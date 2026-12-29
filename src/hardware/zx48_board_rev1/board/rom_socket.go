package board

import (
	"github.com/markel1974/symphony/src/references"
)

// RomSocket holds the 16K ROM (IC 5), mapped at $0000-$3FFF by the ULA
// while ROMCS is inactive.
type RomSocket struct {
	references.IZX48Rom
	label     string
	parent    references.IComponent
	component references.IComponent
	hwId      string
}

// NewRomSocket creates the socket for the ROM component labelled label.
func NewRomSocket(parent references.IComponent, label string) *RomSocket {
	s := &RomSocket{
		IZX48Rom: nil,
		parent:   parent,
		label:    label,
	}
	s.hwId = references.IdIZX48Rom(s.IZX48Rom, s.label, 0)
	return s
}

// HardwareId returns the hardware identifier of the ROM component.
func (s *RomSocket) HardwareId() string {
	return s.hwId
}

// Wire looks up the ROM component and binds it to the socket.
func (s *RomSocket) Wire() error {
	var err error
	s.component = s.parent.GetChildByHardwareId(s.HardwareId())
	if s.IZX48Rom, err = references.ComponentToIZX48Rom(s.component); err != nil {
		return err
	}
	return s.IZX48Rom.Bind(s)
}
