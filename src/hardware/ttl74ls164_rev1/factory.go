package ttl74ls164_rev1

import (
	"github.com/markel1974/symphony/src/references"
	"github.com/markel1974/symphony/src/registry"
)

// Identifier returns the unique identifier of the component: "74ls164".
func Identifier() string {
	return "74ls164"
}

// Factory creates 74LS164 components.
type Factory struct {
}

// NewFactory creates and returns a new instance of the Factory struct.
func NewFactory() *Factory {
	return &Factory{}
}

// Identifier returns the identifier of the components created by this factory.
func (t *Factory) Identifier() string {
	return Identifier()
}

// Create initializes and returns a new 74LS164 component.
func (t *Factory) Create(parent references.IComponent, factory references.IComponentFactory, label string, instance int) references.IComponent {
	return NewTTL74LS164(parent, factory, label, instance)
}

func init() {
	registry.RegisterComponentFactory(NewFactory())
}
