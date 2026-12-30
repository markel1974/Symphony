package dynamic_throttle_rev1

import (
	"time"

	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	lagThreshold   = 2 * 1_000_000 // 2ms
	adjustmentStep = 100_000       // 0.1ms
)

// DynamicThrottle dynamically regulates task execution intervals to maintain a desired frame rate or time spacing.
type DynamicThrottle struct {
	*component.BaseComponent
	frameInterval          int64
	prev                   int64
	counter                uint64
	lagAccumulator         int64
	idealFrameInterval     int64
	idealFrameIntervalHalf int64
	currentBracket         int
}

// NewDynamicThrottle creates a new instance of DynamicThrottle.
func NewDynamicThrottle(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *DynamicThrottle {
	d := &DynamicThrottle{
		BaseComponent: component.NewBaseComponent(),
		prev:          time.Now().UnixNano(),
	}
	d.BaseComponent.Register(factory, parent, Identifier(), instance, d, references.IdIThrottle(d, label, instance))
	return d
}

func (s *DynamicThrottle) Setup() error {
	return nil
}

func (s *DynamicThrottle) Bind(_ references.IThrottleSocket, frameDistanceMs int64) error {
	s.idealFrameInterval = frameDistanceMs * 1_000_000
	s.idealFrameIntervalHalf = s.idealFrameInterval / 2
	s.frameInterval = s.idealFrameInterval
	return nil
}

func (s *DynamicThrottle) Internal() bool {
	return false
}

func (s *DynamicThrottle) Connect() error {
	return nil
}

func (s *DynamicThrottle) Emulate() {
}

func (s *DynamicThrottle) EmulationRequired() bool {
	return false
}

func (s *DynamicThrottle) Reset() {
}

// Counter returns the number of completed frame throttling intervals.
func (s *DynamicThrottle) Counter() uint64 {
	return s.counter
}

// Update advances the frame counter and performs platform-appropriate pacing.
func (s *DynamicThrottle) Update() {
	s.updatePlatform()
}
