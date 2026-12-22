package ttl74ls193_rev1

// Hand-written following the symphony-generator conventions (the generator is
// not part of this repository). Regenerate from the "symphony:export" tags when
// the generator is available.

import (
	"errors"

	"github.com/markel1974/symphony/src/references"
)

const (
	reflectQId   = "q"
	reflectDId   = "d"
	reflectCPUId = "cpu"
	reflectCPDId = "cpd"
	reflectPLId  = "pl"
	reflectMRId  = "mr"
	reflectTCUId = "tcu"
	reflectTCDId = "tcd"
)

// TTL74LS193Reflect exposes the 74LS193 pins and counter for introspection.
type TTL74LS193Reflect struct {
	ref           *TTL74LS193
	readOnlyError error
}

// NewTTL74LS193Reflect registers the component and its properties/commands.
func NewTTL74LS193Reflect(r *TTL74LS193, factory references.IComponentFactory, parent references.IComponent, identifier string, instance int, hardwareId string) *TTL74LS193Reflect {
	reflector := &TTL74LS193Reflect{
		ref:           r,
		readOnlyError: errors.New("property is read-only"),
	}
	r.BaseComponent.Register(factory, parent, identifier, instance, r, hardwareId)
	r.PropertyAdd(reflectQId, "q holds the counter outputs Q0-Q3.", true, reflector.getQ, reflector.setQ)
	r.PropertyAdd(reflectDId, "d holds the parallel data inputs D0-D3.", false, reflector.getD, reflector.setD)
	r.PropertyAdd(reflectCPUId, "cpu is the level of the count-up clock input CPU.", true, reflector.getCPU, reflector.setCPU)
	r.PropertyAdd(reflectCPDId, "cpd is the level of the count-down clock input CPD.", true, reflector.getCPD, reflector.setCPD)
	r.PropertyAdd(reflectPLId, "pl is the level of the parallel load input PL (active low).", true, reflector.getPL, reflector.setPL)
	r.PropertyAdd(reflectMRId, "mr is the level of the master reset input MR (active high).", true, reflector.getMR, reflector.setMR)
	r.PropertyAdd(reflectTCUId, "tcu is the level of the terminal count up output TCU (active low).", true, reflector.getTCU, reflector.setTCU)
	r.PropertyAdd(reflectTCDId, "tcd is the level of the terminal count down output TCD (active low).", true, reflector.getTCD, reflector.setTCD)

	_ = r.CommandAdd("Reset", "Reset() - Reset restores the power-on state.", r.Reset)
	_ = r.CommandAdd("Q", "Q() uint8 - Q returns the counter outputs Q0-Q3.", r.Q)
	_ = r.CommandAdd("TCU", "TCU() bool - TCU returns the level of the TCU output (low = terminal count up).", r.TCU)
	_ = r.CommandAdd("TCD", "TCD() bool - TCD returns the level of the TCD output (low = terminal count down).", r.TCD)
	_ = r.CommandAdd("SetD", "SetD(d) - SetD drives the parallel data inputs D0-D3.", r.SetD)

	return reflector
}

func (s *TTL74LS193Reflect) getQ() uint8         { return s.ref.q }
func (s *TTL74LS193Reflect) setQ(_ uint8) error  { return s.readOnlyError }
func (s *TTL74LS193Reflect) getD() uint8         { return s.ref.d }
func (s *TTL74LS193Reflect) setD(v uint8) error  { s.ref.SetD(v); return nil }
func (s *TTL74LS193Reflect) getCPU() bool        { return s.ref.cpu }
func (s *TTL74LS193Reflect) setCPU(_ bool) error { return s.readOnlyError }
func (s *TTL74LS193Reflect) getCPD() bool        { return s.ref.cpd }
func (s *TTL74LS193Reflect) setCPD(_ bool) error { return s.readOnlyError }
func (s *TTL74LS193Reflect) getPL() bool         { return s.ref.pl }
func (s *TTL74LS193Reflect) setPL(_ bool) error  { return s.readOnlyError }
func (s *TTL74LS193Reflect) getMR() bool         { return s.ref.mr }
func (s *TTL74LS193Reflect) setMR(_ bool) error  { return s.readOnlyError }
func (s *TTL74LS193Reflect) getTCU() bool        { return s.ref.tcu }
func (s *TTL74LS193Reflect) setTCU(_ bool) error { return s.readOnlyError }
func (s *TTL74LS193Reflect) getTCD() bool        { return s.ref.tcd }
func (s *TTL74LS193Reflect) setTCD(_ bool) error { return s.readOnlyError }
