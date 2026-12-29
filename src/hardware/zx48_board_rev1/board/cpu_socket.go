package board

import (
	"github.com/markel1974/symphony/src/references"
)

// CPUSocket holds the Z80A (IC 2). The ULA is the CPU system bus, as on
// the board: every memory, I/O and interrupt acknowledge cycle goes
// through it (routing, contention, port $FE, floating bus).
//
// Wire order: after the ULA and quartz sockets.
type CPUSocket struct {
	references.IZ80
	parent references.IComponent
	ula    *ULASocket
	quartz *QuartzSocket
	hwId   string
}

// NewCPUSocket creates the CPU socket.
func NewCPUSocket(parent references.IComponent, label string, ula *ULASocket, quartz *QuartzSocket) *CPUSocket {
	s := &CPUSocket{parent: parent, ula: ula, quartz: quartz}
	s.hwId = references.IdIZ80(s.IZ80, label, 0)
	return s
}

// HardwareId returns the hardware identifier of the CPU component.
func (s *CPUSocket) HardwareId() string {
	return s.hwId
}

// Wire looks up the CPU and binds it to the ULA as system bus.
func (s *CPUSocket) Wire() error {
	var err error
	if s.IZ80, err = references.ComponentToIZ80(s.parent.GetChildByHardwareId(s.hwId)); err != nil {
		return err
	}
	return s.IZ80.Bind(s, s.quartz.IQuartz, s.ula.IFerrantiULA)
}
