package mos6510_rev1

import (
	"github.com/markel1974/symphony/src/references"
	"github.com/markel1974/symphony/src/registry"
)

// Identifier returns the component type name, "mos6510".
func Identifier() string {
	return "mos6510"
}

// Factory creates MOS 6510 CPU components.
type Factory struct {
}

// NewFactory returns a new Factory.
func NewFactory() *Factory {
	return &Factory{}
}

// Identifier returns the component type name, "mos6510".
func (t *Factory) Identifier() string {
	return Identifier()
}

// Create returns a new CPU with the given parent, label and instance.
func (t *Factory) Create(parent references.IComponent, factory references.IComponentFactory, label string, instance int) references.IComponent {
	return NewCPU(parent, factory, label, instance)
}

func init() {
	registry.RegisterComponentFactory(NewFactory())
}
