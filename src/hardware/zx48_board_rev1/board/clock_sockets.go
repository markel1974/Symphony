package board

import (
	"github.com/markel1974/symphony/src/references"
)

// QuartzSocket holds the board crystal. The 48K board divides a 14 MHz
// crystal down to the 3.5 MHz CPU/ULA clock: the quartz counts those
// T-states (one per board Emulate()).
type QuartzSocket struct {
	references.IQuartz
	parent references.IComponent
	hz     uint64
	hwId   string
}

// NewQuartzSocket creates the socket for a quartz running at hz.
func NewQuartzSocket(parent references.IComponent, label string, hz uint64) *QuartzSocket {
	s := &QuartzSocket{parent: parent, hz: hz}
	s.hwId = references.IdIQuartz(s.IQuartz, label, 0)
	return s
}

// HardwareId returns the hardware identifier of the quartz component.
func (s *QuartzSocket) HardwareId() string {
	return s.hwId
}

// Wire looks up the quartz and sets its frequency.
func (s *QuartzSocket) Wire() error {
	var err error
	if s.IQuartz, err = references.ComponentToIQuartz(s.parent.GetChildByHardwareId(s.hwId)); err != nil {
		return err
	}
	return s.IQuartz.Bind(s, s.hz)
}

// ThrottleSocket holds the real-time throttle, paced once per frame.
type ThrottleSocket struct {
	references.IThrottle
	parent        references.IComponent
	frameInterval int64
	hwId          string
}

// NewThrottleSocket creates the socket for a throttle pacing frames of
// frameInterval milliseconds.
func NewThrottleSocket(parent references.IComponent, label string, frameInterval int64) *ThrottleSocket {
	s := &ThrottleSocket{parent: parent, frameInterval: frameInterval}
	s.hwId = references.IdIThrottle(s.IThrottle, label, 0)
	return s
}

// HardwareId returns the hardware identifier of the throttle component.
func (s *ThrottleSocket) HardwareId() string {
	return s.hwId
}

// Wire looks up the throttle and sets the frame interval.
func (s *ThrottleSocket) Wire() error {
	var err error
	if s.IThrottle, err = references.ComponentToIThrottle(s.parent.GetChildByHardwareId(s.hwId)); err != nil {
		return err
	}
	return s.IThrottle.Bind(s, s.frameInterval)
}
