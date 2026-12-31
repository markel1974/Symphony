package references

import (
	"fmt"
)

// IZX48RomSocket is the board side of the ZX Spectrum 48K ROM.
type IZX48RomSocket interface {
}

// IZX48Rom is the 16K ROM of the ZX Spectrum 48K, mapped at $0000-$3FFF by
// the ULA while ROMCS is inactive; it satisfies IFerrantiULARom.
type IZX48Rom interface {
	Setup() error

	Bind(socket IZX48RomSocket) error

	Connect() error

	Reset()

	Read(addr uint16) uint8
}

// IdIZX48Rom generates a unique identifier for the ZX Spectrum 48K ROM.
func IdIZX48Rom(v IZX48Rom, label string, instance int) string {
	return IdInternalComponent(label, instance, InterfaceName(&v))
}

// ComponentToIZX48Rom converts a component to IZX48Rom type.
func ComponentToIZX48Rom(component IComponent) (IZX48Rom, error) {
	if component == nil {
		return nil, fmt.Errorf("component IZX48Rom is nil")
	}
	v, ok := component.(IZX48Rom)
	if !ok {
		return nil, fmt.Errorf("component is not a IZX48Rom")
	}
	return v, nil
}
