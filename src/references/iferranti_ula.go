package references

import (
	"fmt"
)

// IFerrantiULA defines the interface for the Ferranti ULA (ZX Spectrum Uncommitted Logic Array).
// The ULA is the core chip of the ZX Spectrum, handling memory contention, video generation,
// keyboard scanning, and audio output.
type IFerrantiULA interface {
	// Lifecycle methods
	Setup() error
	Connect() error

	// Board wiring: the socket receives the ULA output lines (/INT, CPU
	// clock gating, VBlank, EAR/MIC/TAPE node); RAM and ROM are the memory
	// devices behind the ULA routing (the RAM sees CPU addresses).
	Bind(socket IFerrantiULASocket) error
	SetRAM(ram IFerrantiULARam)
	SetROM(rom IFerrantiULARom)
	SetExternalIO(extIO IFerrantiULAExternalIO)
	Reset()
	WarmReset()
	EmulationRequired() bool
	Emulate()

	// Bus interface (called by Z80 CPU)
	Read(addr uint16) uint8
	Write(addr uint16, value uint8)

	// Direct bus access (bypass contention)
	ReadDirect(addr uint16) uint8
	WriteDirect(addr uint16, value uint8)

	// I/O interface (IN/OUT instructions)
	In(port uint16) uint8
	Out(port uint16, value uint8)
	InterruptAcknowledge(vector uint16) uint8

	// CPU control signals
	IsCPUClockStopped() bool
	IsIRQActive() bool

	// Hardware input signals
	SetROMCS(active bool)
	SetKeyRow(row uint8, value uint8)
	SetKey(keyIndex uint8, pressed bool)
	SetTapeIn(value uint8)

	// Configuration
	SetEarlyTiming(early bool)
	SetBoardIssue(issue uint8)

	// Write triggers (for memory-mapped devices)
	SetWriteTrigger(addr uint16, trigger func(uint8))
	RemoveRamTrigger(addr uint16)
}

// IFerrantiULASocket provides socket interface for ULA communication.
//
// AudioOut reports the state of the EAR/MIC/TAPE node (ULA pin 28) at the
// absolute T-state t (monotonic, ULA clock): ear and mic are the levels the
// ULA drives (port $FE bits 4 and 3), tape is the cassette input sharing the
// node. It is called on every change and at least once per frame (frame
// wrap) so the downstream analog stage can advance time; no per-T-state
// call. The analog response (voltages, filtering, resampling) belongs to the
// board audio stage.
type IFerrantiULASocket interface {
	IRQTrigger()
	IRQClear()
	CPUStall(stall bool)
	VBlank()
	AudioOut(t uint64, ear, mic, tape bool)
}

// IFerrantiULARom represents a ROM device connected to the ULA.
type IFerrantiULARom interface {
	Read(addr uint16) uint8
}

// IFerrantiULARam represents a RAM device connected to the ULA.
type IFerrantiULARam interface {
	Read(addr uint16) uint8
	Write(addr uint16, value uint8)
	Size() int
}

// IFerrantiULAExternalIO represents external I/O devices (e.g., DivIDE, Multiface).
type IFerrantiULAExternalIO interface {
	IORead(port uint16) (uint8, bool)
	IOWrite(port uint16, value uint8) bool
}

// IdIFerrantiULA generates a unique identifier for a Ferranti ULA component.
func IdIFerrantiULA(v IFerrantiULA, label string, instance int) string {
	return IdInternalComponent(label, instance, InterfaceName(&v))
}

// ComponentToIFerrantiULA converts a component to IFerrantiULA type.
func ComponentToIFerrantiULA(component IComponent) (IFerrantiULA, error) {
	if component == nil {
		return nil, fmt.Errorf("component IFerrantiULA is nil")
	}
	v, ok := component.(IFerrantiULA)
	if !ok {
		return nil, fmt.Errorf("component is not a IFerrantiULA")
	}
	return v, nil
}
