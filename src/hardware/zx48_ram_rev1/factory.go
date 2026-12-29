package zx48_ram_rev1

import (
	"github.com/markel1974/symphony/src/references"
	"github.com/markel1974/symphony/src/registry"
)

// Identifier returns the component type identifier.
func Identifier() string {
	return "zx48_ram"
}

// Factory creates ZX Spectrum 48K RAM components.
type Factory struct {
}

// NewFactory creates a new Factory.
func NewFactory() *Factory {
	return &Factory{}
}

// Identifier returns a string that uniquely identifies the factory.
func (t *Factory) Identifier() string {
	return Identifier()
}

// Create builds a RAM component with the given parent, factory and label.
func (t *Factory) Create(parent references.IComponent, factory references.IComponentFactory, label string, instance int) references.IComponent {
	return NewRam(parent, factory, label, instance)
}

func init() {
	registry.RegisterComponentFactory(NewFactory())
}
