package board

import (
	"github.com/markel1974/symphony/src/references"
)

// RamSocket holds the 48K RAM (lower 16K shared with the ULA video fetch,
// upper 32K). The ULA routes CPU and video accesses to it with CPU
// addresses ($4000-$FFFF).
type RamSocket struct {
	references.IZX48Ram
	label     string
	parent    references.IComponent
	component references.IComponent
	hwId      string
}

// NewRamSocket creates the socket for the RAM component labelled label.
func NewRamSocket(parent references.IComponent, label string) *RamSocket {
	s := &RamSocket{
		IZX48Ram: nil,
		parent:   parent,
		label:    label,
	}
	s.hwId = references.IdIZX48Ram(s.IZX48Ram, s.label, 0)
	return s
}

// HardwareId returns the hardware identifier of the RAM component.
func (s *RamSocket) HardwareId() string {
	return s.hwId
}

// Wire looks up the RAM component and binds it to the socket.
func (s *RamSocket) Wire() error {
	var err error
	s.component = s.parent.GetChildByHardwareId(s.HardwareId())
	if s.IZX48Ram, err = references.ComponentToIZX48Ram(s.component); err != nil {
		return err
	}
	return s.IZX48Ram.Bind(s)
}
