package ttl74ls191_rev1

// Hand-written following the symphony-generator conventions (the generator is
// not part of this repository). Regenerate from the "symphony:export" tags when
// the generator is available.

import (
	"errors"

	"github.com/markel1974/symphony/src/references"
)

const (
	reflectQId  = "q"
	reflectDId  = "d"
	reflectCPId = "cp"
	reflectCEId = "ce"
	reflectDUId = "du"
	reflectPLId = "pl"
	reflectTCId = "tc"
	reflectRCId = "rc"
)

// TTL74LS191Reflect exposes the 74LS191 pins and counter for introspection.
type TTL74LS191Reflect struct {
	ref           *TTL74LS191
	readOnlyError error
}

// NewTTL74LS191Reflect registers the component and its properties/commands.
func NewTTL74LS191Reflect(r *TTL74LS191, factory references.IComponentFactory, parent references.IComponent, identifier string, instance int, hardwareId string) *TTL74LS191Reflect {
	reflector := &TTL74LS191Reflect{
		ref:           r,
		readOnlyError: errors.New("property is read-only"),
	}
	r.BaseComponent.Register(factory, parent, identifier, instance, r, hardwareId)
	r.PropertyAdd(reflectQId, "q holds the counter outputs Q0-Q3.", true, reflector.getQ, reflector.setQ)
	r.PropertyAdd(reflectDId, "d holds the parallel data inputs D0-D3.", false, reflector.getD, reflector.setD)
	r.PropertyAdd(reflectCPId, "cp is the level of the clock input CP.", true, reflector.getCP, reflector.setCP)
	r.PropertyAdd(reflectCEId, "ce is the level of the count enable input CE (active low).", true, reflector.getCE, reflector.setCE)
	r.PropertyAdd(reflectDUId, "du is the level of the direction input D/U (low = up).", true, reflector.getDU, reflector.setDU)
	r.PropertyAdd(reflectPLId, "pl is the level of the parallel load input PL (active low).", true, reflector.getPL, reflector.setPL)
	r.PropertyAdd(reflectTCId, "tc is the level of the terminal count output TC (active high).", true, reflector.getTC, reflector.setTC)
	r.PropertyAdd(reflectRCId, "rc is the level of the ripple clock output RC (active low).", true, reflector.getRC, reflector.setRC)

	_ = r.CommandAdd("Reset", "Reset() - Reset restores the power-on state.", r.Reset)
	_ = r.CommandAdd("Q", "Q() uint8 - Q returns the counter outputs Q0-Q3.", r.Q)
	_ = r.CommandAdd("TC", "TC() bool - TC returns the level of the terminal count output.", r.TC)
	_ = r.CommandAdd("RC", "RC() bool - RC returns the level of the ripple clock output (low = ripple clock).", r.RC)
	_ = r.CommandAdd("SetD", "SetD(d) - SetD drives the parallel data inputs D0-D3.", r.SetD)

	return reflector
}

func (s *TTL74LS191Reflect) getQ() uint8        { return s.ref.q }
func (s *TTL74LS191Reflect) setQ(_ uint8) error { return s.readOnlyError }
func (s *TTL74LS191Reflect) getD() uint8        { return s.ref.d }
func (s *TTL74LS191Reflect) setD(v uint8) error { s.ref.SetD(v); return nil }
func (s *TTL74LS191Reflect) getCP() bool        { return s.ref.cp }
func (s *TTL74LS191Reflect) setCP(_ bool) error { return s.readOnlyError }
func (s *TTL74LS191Reflect) getCE() bool        { return s.ref.ce }
func (s *TTL74LS191Reflect) setCE(_ bool) error { return s.readOnlyError }
func (s *TTL74LS191Reflect) getDU() bool        { return s.ref.du }
func (s *TTL74LS191Reflect) setDU(_ bool) error { return s.readOnlyError }
func (s *TTL74LS191Reflect) getPL() bool        { return s.ref.pl }
func (s *TTL74LS191Reflect) setPL(_ bool) error { return s.readOnlyError }
func (s *TTL74LS191Reflect) getTC() bool        { return s.ref.tc }
func (s *TTL74LS191Reflect) setTC(_ bool) error { return s.readOnlyError }
func (s *TTL74LS191Reflect) getRC() bool        { return s.ref.rc }
func (s *TTL74LS191Reflect) setRC(_ bool) error { return s.readOnlyError }
