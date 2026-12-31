package references

import (
	"fmt"
)

// IZX48BoardConnections is the host side of the ZX Spectrum 48K board:
// VBlank is called once per frame (50 Hz), after the frame is complete.
type IZX48BoardConnections interface {
	VBlank()
}

// IZX48Board is the ZX Spectrum 48K main board: it wires the Z80, the
// Ferranti ULA, RAM, ROM, quartz, throttle and the analog audio stage, and
// runs the machine one T-state (3.5 MHz) per Emulate().
type IZX48Board interface {
	Setup() error

	Wire(conn IZX48BoardConnections) error

	Start() error

	Reset()

	Emulate()

	// SetBoardIssue selects the board issue (2, 3 or 4): EAR feedback in
	// the ULA and node voltages in the audio stage.
	SetBoardIssue(issue uint8)
}

// IdIZX48Board generates a unique identifier for a ZX Spectrum 48K board.
func IdIZX48Board(v IZX48Board, label string, instance int) string {
	return IdInternalComponent(label, instance, InterfaceName(&v))
}

// ComponentToIZX48Board converts a component to IZX48Board type.
func ComponentToIZX48Board(component IComponent) (IZX48Board, error) {
	if component == nil {
		return nil, fmt.Errorf("component IZX48Board is nil")
	}
	v, ok := component.(IZX48Board)
	if !ok {
		return nil, fmt.Errorf("component is not a IZX48Board")
	}
	return v, nil
}
