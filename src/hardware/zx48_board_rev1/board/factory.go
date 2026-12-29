package board

import (
	"github.com/markel1974/symphony/src/references"
	"github.com/markel1974/symphony/src/registry"
)

// Identifier returns the component type identifier.
func Identifier() string {
	return "zx48_board"
}

// Factory creates ZX Spectrum 48K boards.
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

// Create builds a board with the given parent, factory and label.
func (t *Factory) Create(parent references.IComponent, factory references.IComponentFactory, label string, instance int) references.IComponent {
	return NewBoard(parent, factory, label, instance)
}

func init() {
	registry.RegisterComponentFactory(NewFactory())
}
