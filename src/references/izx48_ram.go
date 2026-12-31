package references

import (
	"fmt"
)

// IZX48RamSocket is the board side of the ZX Spectrum 48K RAM.
type IZX48RamSocket interface {
}

// IZX48Ram is the 48K RAM of the ZX Spectrum (16K lower bank on the ULA
// side, 32K upper bank). The ULA routes CPU and video accesses to it with
// CPU addresses ($4000-$FFFF); it satisfies IFerrantiULARam.
type IZX48Ram interface {
	Setup() error

	Bind(socket IZX48RamSocket) error

	Connect() error

	Reset()

	Read(addr uint16) uint8

	Write(addr uint16, value uint8)

	Size() int
}

// IdIZX48Ram generates a unique identifier for the ZX Spectrum 48K RAM.
func IdIZX48Ram(v IZX48Ram, label string, instance int) string {
	return IdInternalComponent(label, instance, InterfaceName(&v))
}

// ComponentToIZX48Ram converts a component to IZX48Ram type.
func ComponentToIZX48Ram(component IComponent) (IZX48Ram, error) {
	if component == nil {
		return nil, fmt.Errorf("component IZX48Ram is nil")
	}
	v, ok := component.(IZX48Ram)
	if !ok {
		return nil, fmt.Errorf("component is not a IZX48Ram")
	}
	return v, nil
}
