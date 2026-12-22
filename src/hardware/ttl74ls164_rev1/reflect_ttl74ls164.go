package ttl74ls164_rev1

// Hand-written following the symphony-generator conventions (the generator is
// not part of this repository). Regenerate from the "symphony:export" tags when
// the generator is available.

import (
	"errors"

	"github.com/markel1974/symphony/src/references"
)

const (
	reflectQId  = "q"
	reflectAId  = "a"
	reflectBId  = "b"
	reflectCPId = "cp"
	reflectMRId = "mr"
)

// TTL74LS164Reflect exposes the 74LS164 pins and register for introspection.
type TTL74LS164Reflect struct {
	ref           *TTL74LS164
	readOnlyError error
}

// NewTTL74LS164Reflect registers the component and its properties/commands.
func NewTTL74LS164Reflect(r *TTL74LS164, factory references.IComponentFactory, parent references.IComponent, identifier string, instance int, hardwareId string) *TTL74LS164Reflect {
	reflector := &TTL74LS164Reflect{
		ref:           r,
		readOnlyError: errors.New("property is read-only"),
	}
	r.BaseComponent.Register(factory, parent, identifier, instance, r, hardwareId)
	r.PropertyAdd(reflectQId, "q holds the outputs Q0-Q7 (Q0 = bit 0, last bit shifted in).", true, reflector.getQ, reflector.setQ)
	r.PropertyAdd(reflectAId, "a is the level of the serial data input A.", true, reflector.getA, reflector.setA)
	r.PropertyAdd(reflectBId, "b is the level of the serial data input B.", true, reflector.getB, reflector.setB)
	r.PropertyAdd(reflectCPId, "cp is the level of the clock input CP.", true, reflector.getCP, reflector.setCP)
	r.PropertyAdd(reflectMRId, "mr is the level of the master reset input MR (active low).", true, reflector.getMR, reflector.setMR)

	_ = r.CommandAdd("Reset", "Reset() - Reset restores the power-on state.", r.Reset)
	_ = r.CommandAdd("Q", "Q() uint8 - Q returns the outputs Q0-Q7.", r.Q)

	return reflector
}

func (s *TTL74LS164Reflect) getQ() uint8        { return s.ref.q }
func (s *TTL74LS164Reflect) setQ(_ uint8) error { return s.readOnlyError }
func (s *TTL74LS164Reflect) getA() bool         { return s.ref.a }
func (s *TTL74LS164Reflect) setA(_ bool) error  { return s.readOnlyError }
func (s *TTL74LS164Reflect) getB() bool         { return s.ref.b }
func (s *TTL74LS164Reflect) setB(_ bool) error  { return s.readOnlyError }
func (s *TTL74LS164Reflect) getCP() bool        { return s.ref.cp }
func (s *TTL74LS164Reflect) setCP(_ bool) error { return s.readOnlyError }
func (s *TTL74LS164Reflect) getMR() bool        { return s.ref.mr }
func (s *TTL74LS164Reflect) setMR(_ bool) error { return s.readOnlyError }
