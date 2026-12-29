// Package board emulates the ZX Spectrum 48K main board (Issue 2/3/4).
//
// The board wires the chips as on the PCB:
//
//   - Z80A: its system bus is the ULA (memory routing, contention, port
//     $FE, floating bus, interrupt acknowledge).
//   - Ferranti ULA: RAM and ROM behind its routing; its output lines (the
//     IFerrantiULASocket, implemented by the board) go to the CPU (/INT),
//     the board audio stage (EAR/MIC/TAPE node) and the host (VBlank).
//   - Quartz (3.5 MHz T-state counter) and real-time throttle.
//   - Audio stage: the analog section between ULA pin 28 and the speaker
//     is part of the board itself (audio_stage.go), not a socketed chip.
//
// Clock: Emulate() is one T-state of the 3.5 MHz clock shared by CPU and
// ULA. The ULA gates the CPU clock during contention (IsCPUClockStopped):
// while gated the Z80 is not clocked, everything else keeps running.
package board

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	// cpuClockHz is the 48K CPU/ULA clock (14 MHz crystal / 4).
	cpuClockHz = 3500000
	// frameIntervalMs is one PAL frame (69888 T-states at 3.5 MHz, ~50 Hz).
	frameIntervalMs = 20
	// defaultIssue is the board issue at power-on.
	defaultIssue = 3
)

// Board is the ZX Spectrum 48K main board.
type Board struct {
	*component.BaseComponent
	ramSocket      *RamSocket
	romSocket      *RomSocket
	quartzSocket   *QuartzSocket
	throttleSocket *ThrottleSocket
	ulaSocket      *ULASocket
	cpuSocket      *CPUSocket
	sockets        []references.ISocket
	connections    references.IZX48BoardConnections
	audio          *audioStage // EAR/MIC/TAPE node -> speaker -> IAudioRender

	// Hot path: the wired components, resolved once in Connect so the
	// per-T-state loop calls them without going through the sockets.
	cpu    references.IZ80
	ula    references.IFerrantiULA
	quartz references.IQuartz
}

// NewBoard creates the board and its sockets. The sockets are wired in
// dependency order: memory before the ULA, ULA and quartz before the CPU.
func NewBoard(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Board {
	s := &Board{
		BaseComponent: component.NewBaseComponent(),
	}
	s.BaseComponent.Register(factory, parent, Identifier(), instance, s, references.IdIZX48Board(s, label, instance))

	s.ramSocket = NewRamSocket(s, label)
	s.romSocket = NewRomSocket(s, label)
	s.quartzSocket = NewQuartzSocket(s, label, cpuClockHz)
	s.throttleSocket = NewThrottleSocket(s, label, frameIntervalMs)
	s.ulaSocket = NewULASocket(s, label, s, s.ramSocket, s.romSocket)
	s.cpuSocket = NewCPUSocket(s, label, s.ulaSocket, s.quartzSocket)

	s.sockets = []references.ISocket{
		s.ramSocket,
		s.romSocket,
		s.quartzSocket,
		s.throttleSocket,
		s.ulaSocket,
		s.cpuSocket,
	}
	s.audio = newAudioStage(s.GetFactory().GetIAudioRender())
	return s
}

// Setup prepares the board (the sockets are wired in Connect).
func (s *Board) Setup() error {
	return nil
}

// Connect wires every socket in dependency order and resolves the hot
// path references.
func (s *Board) Connect() error {
	for _, c := range s.sockets {
		if err := c.Wire(); err != nil {
			return err
		}
	}
	s.cpu = s.cpuSocket.IZ80
	s.ula = s.ulaSocket.IFerrantiULA
	s.quartz = s.quartzSocket.IQuartz
	return nil
}

// Wire attaches the host connections (VBlank).
func (s *Board) Wire(conn references.IZX48BoardConnections) error {
	s.connections = conn
	return nil
}

// Start applies the power-on configuration and resets the machine.
func (s *Board) Start() error {
	s.SetBoardIssue(defaultIssue)
	s.reset()
	return nil
}

// Internal reports that the board is not an internal helper.
func (s *Board) Internal() bool {
	return false
}

// EmulationRequired returns true: the board drives the clock.
func (s *Board) EmulationRequired() bool {
	return true
}

// Reset is the component reset; the machine reset is performed by Start.
func (s *Board) Reset() {
}

// reset is the power-on reset. The audio stage goes first: the ULA reset
// reports the idle EAR/MIC/TAPE node, which starts the stage timeline.
func (s *Board) reset() {
	s.audio.reset()
	s.cpuSocket.Reset()
	s.ulaSocket.Reset()
}

// SetBoardIssue selects the board issue (2, 3 or 4): EAR feedback read on
// port $FE (ULA) and node voltages (audio stage).
func (s *Board) SetBoardIssue(issue uint8) {
	s.ulaSocket.SetBoardIssue(issue)
	s.audio.setIssue(issue)
}

// Emulate runs one T-state of the 3.5 MHz clock.
//
// Order within the T-state: the CPU first, so its bus cycle sees the ULA
// counters of this T-state (the position the contention tables are
// indexed by), then the ULA slot (which advances the counters), then the
// quartz. A stall of n T-states requested by an access freezes the CPU
// for exactly the next n T-states.
//
//go:nosplit
func (s *Board) Emulate() {
	if !s.ula.IsCPUClockStopped() {
		s.cpu.Emulate()
	}
	s.ula.Emulate()
	s.quartz.Emulate()
}

// ---------------------------------------------------------------------------
// ULA output lines (references.IFerrantiULASocket)
// ---------------------------------------------------------------------------

// IRQTrigger  the ULA pulls /INT low (start of the 32 T-state pulse).
func (s *Board) IRQTrigger() {
	s.cpu.TriggerIRQ()
}

// IRQClear  the ULA releases /INT.
func (s *Board) IRQClear() {
	s.cpu.ClearIRQ()
}

// CPUStall reports the CPU clock gating edges. The board needs no action:
// Emulate polls IsCPUClockStopped every T-state, which also covers a stall
// requested in the current T-state (before its first edge).
func (s *Board) CPUStall(bool) {
}

// VBlank frame complete. The host gets the frame, then the throttle paces
// the emulation to real time.
func (s *Board) VBlank() {
	s.connections.VBlank()
	s.throttleSocket.Update()
}

// AudioOut drives the board audio stage with the EAR/MIC/TAPE node.
func (s *Board) AudioOut(t uint64, ear, mic, tape bool) {
	s.audio.pinLevel(t, ear, mic, tape)
}
