package board

import (
	"github.com/markel1974/symphony/src/references"
)

// ULASocket holds the Ferranti ULA (IC 1). On Wire it attaches the memory
// devices behind the ULA routing and connects the ULA output lines to the
// board (the board implements IFerrantiULASocket).
//
// Wire order: after the RAM and ROM sockets.
type ULASocket struct {
	references.IFerrantiULA
	parent references.IComponent
	lines  references.IFerrantiULASocket
	ram    *RamSocket
	rom    *RomSocket
	hwId   string
}

// NewULASocket creates the ULA socket; lines receives the ULA outputs.
func NewULASocket(parent references.IComponent, label string, lines references.IFerrantiULASocket, ram *RamSocket, rom *RomSocket) *ULASocket {
	s := &ULASocket{parent: parent, lines: lines, ram: ram, rom: rom}
	s.hwId = references.IdIFerrantiULA(s.IFerrantiULA, label, 0)
	return s
}

// HardwareId returns the hardware identifier of the ULA component.
func (s *ULASocket) HardwareId() string {
	return s.hwId
}

// Wire looks up the ULA, attaches RAM and ROM (the components themselves,
// not the sockets: no indirection on the memory path) and binds the ULA
// output lines.
func (s *ULASocket) Wire() error {
	var err error
	if s.IFerrantiULA, err = references.ComponentToIFerrantiULA(s.parent.GetChildByHardwareId(s.hwId)); err != nil {
		return err
	}
	s.IFerrantiULA.SetRAM(s.ram.IZX48Ram)
	s.IFerrantiULA.SetROM(s.rom.IZX48Rom)
	return s.IFerrantiULA.Bind(s.lines)
}
