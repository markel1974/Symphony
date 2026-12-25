package mos6569

import (
	"errors"

	"github.com/markel1974/symphony/src/references"
)

const (
	reflectLPXId         = "x"
	reflectLPYId         = "y"
	reflectLPStateId     = "state"
	reflectLPTriggeredId = "triggered"
)

// LightPenReflect exposes the internal state of the LightPen component for
// debugging and tracing. It follows the same hand-editable pattern as the
// other VIC reflectors.
type LightPenReflect struct {
	ref           *LightPen
	readOnlyError error
}

// NewLightPenReflect creates a new reflector for the LightPen component.
func NewLightPenReflect(r *LightPen, factory references.IComponentFactory, parent references.IComponent, identifier string, instance int, hardwareId string) *LightPenReflect {
	reflector := &LightPenReflect{
		ref:           r,
		readOnlyError: errors.New("property is read-only"),
	}
	r.BaseComponent.Register(factory, parent, identifier, instance, r, hardwareId)
	r.PropertyAdd(reflectLPXId, "X", false, reflector.getX, reflector.setX)
	r.PropertyAdd(reflectLPYId, "Y", false, reflector.getY, reflector.setY)
	r.PropertyAdd(reflectLPStateId, "State", false, reflector.getState, reflector.setState)
	r.PropertyAdd(reflectLPTriggeredId, "Triggered", false, reflector.getTriggered, reflector.setTriggered)

	_ = r.CommandAdd("SetState", "SetState(state, cycle) - ", r.SetState)
	_ = r.CommandAdd("TriggerClear", "TriggerClear() - ", r.TriggerClear)
	_ = r.CommandAdd("Trigger", "Trigger(retrigger, x, y, skipLastLine) - ", r.Trigger)
	_ = r.CommandAdd("ReadX", "ReadX() uint8 - ", r.ReadX)
	_ = r.CommandAdd("ReadY", "ReadY() uint8 - ", r.ReadY)
	_ = r.CommandAdd("Reset", "Reset() - ", r.Reset)

	return reflector
}

// getX is the generated getter for the x.
func (s *LightPenReflect) getX() uint16 {
	return s.ref.x
}

// setX is the generated setter for the x field.
func (s *LightPenReflect) setX(v uint16) error {
	s.ref.x = v
	return nil
}

// getY is the generated getter for the y.
func (s *LightPenReflect) getY() uint16 {
	return s.ref.y
}

// setY is the generated setter for the y field.
func (s *LightPenReflect) setY(v uint16) error {
	s.ref.y = v
	return nil
}

// getState is the generated getter for the state.
func (s *LightPenReflect) getState() uint8 {
	return s.ref.state
}

// setState is the generated setter for the state field.
func (s *LightPenReflect) setState(v uint8) error {
	s.ref.state = v
	return nil
}

// getTriggered is the generated getter for the triggered.
func (s *LightPenReflect) getTriggered() bool {
	return s.ref.triggered
}

// setTriggered is the generated setter for the triggered field.
func (s *LightPenReflect) setTriggered(v bool) error {
	s.ref.triggered = v
	return nil
}
