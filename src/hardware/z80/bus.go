package z80

// Bus provides memory and I/O access for the Z80 CPU.
type Bus struct {
	// Read reads a byte from memory at the given address.
	Read func(uint16) uint8
	// Write writes a byte to memory at the given address.
	Write func(uint16, uint8)
	// In reads a byte from an I/O port.
	In func(uint16) uint8
	// Out writes a byte to an I/O port.
	Out func(uint16, uint8)
}

// EmptyBus returns a bus with no-op implementations (for testing).
func EmptyBus() Bus {
	return Bus{
		Read:  func(uint16) uint8 { return 0 },
		Write: func(uint16, uint8) {},
		In:    func(uint16) uint8 { return 0 },
		Out:   func(uint16, uint8) {},
	}
}