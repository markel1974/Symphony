package mos6510_rev1

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// Bus connects the CPU to the memory banks and models the RDY and AEC inputs by
// switching Read/Write: normal, RDY low (a read halts the CPU, writes go through) and
// AEC low (bus disconnected). Read returns ok=false when the access did not happen.
type Bus struct {
	*component.BaseComponent
	reflect     *BusReflect
	status      uint8
	lastAddr    uint16
	lastData    uint8
	haltedRead  bool
	realRead    func(uint16) uint8
	realWrite   func(uint16, uint8)
	setModeHalt func()
	Read        func(uint16) (uint8, bool) // Read is a function that reads a byte from a specified 16-bit memory address in the CPU's memory bank.
	Write       func(uint16, uint8)        // Write is a function that writes a byte to a specified 16-bit memory address in the CPU's memory bank.
}

// NewBus creates the bus and registers its reflection.
func NewBus(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Bus {
	p := &Bus{
		status:        0,
		BaseComponent: component.NewBaseComponent(),
	}
	p.BaseComponent.Register(factory, parent, "bus", instance, p, references.IdInternalComponent(label, instance, "Bus"))
	p.reflect = NewBusReflect(p)
	return p
}

// Setup has nothing to prepare.
func (i *Bus) Setup() error {
	return nil
}

// Bind connects the bus to the memory banks and to the CPU halt callback, in normal mode.
func (i *Bus) Bind(setModeHalt func(), banks references.IMos6510Banks) error {
	i.setModeHalt = setModeHalt
	i.realRead = banks.Read
	i.realWrite = banks.Write
	i.SetNormalMode()
	return nil
}

// Connect has nothing to connect: the bus is wired in Bind.
func (i *Bus) Connect() error {
	return nil
}

// Internal reports true: the bus is an internal part of the CPU.
func (i *Bus) Internal() bool {
	return true
}

// Emulate does nothing: the bus has no clocked state.
func (i *Bus) Emulate() {
}

// EmulationRequired reports false: the bus is not clocked.
func (i *Bus) EmulationRequired() bool {
	return false
}

// Reset returns to normal mode.
func (i *Bus) Reset() {
	i.lastAddr = 0
	i.lastData = 0
	i.haltedRead = false
	i.SetNormalMode()
}

// ReadDirect reads the banks bypassing RDY/AEC (used for the RESET vector).
func (i *Bus) ReadDirect(addr uint16) uint8 {
	return i.realRead(addr)
}

// SetAECLowMode disconnects the bus (AEC low): reads fail, writes are dropped.
func (i *Bus) SetAECLowMode() {
	// disconnecting the bus...
	i.Read = i.readAECLow
	i.Write = i.writeAECLow
}

// SetRDYLowMode models RDY low: a read halts the CPU, writes go through.
func (i *Bus) SetRDYLowMode() {
	i.Read = i.readBALow
	i.Write = i.writeNormal
}

// SetNormalMode connects reads and writes directly to the banks.
func (i *Bus) SetNormalMode() {
	//normal mode
	i.Read = i.readNormal
	i.Write = i.writeNormal
}

// readNormal reads the banks.
//
//go:nosplit
func (i *Bus) readNormal(addr uint16) (uint8, bool) {
	data := i.realRead(addr)
	i.lastAddr = addr
	i.lastData = data
	i.haltedRead = false
	return data, true
}

// writeNormal writes to the banks and records the Phi2 data bus value.
//
//go:nosplit
func (i *Bus) writeNormal(addr uint16, data uint8) {
	i.lastAddr = addr
	i.lastData = data
	i.haltedRead = false
	i.realWrite(addr, data)
}

// HaltRead records the address driven by a CPU halted on RDY low and switches to OpHalt.
//
//go:nosplit
func (i *Bus) HaltRead(addr uint16) {
	i.lastAddr = addr
	i.haltedRead = true
	i.setModeHalt()
}

// readBALow is the read with RDY low (BA low from the VIC-II on the C64): no access,
// the CPU halts while driving addr on the address bus.
//
//go:nosplit
func (i *Bus) readBALow(addr uint16) (uint8, bool) {
	i.lastAddr = addr
	i.haltedRead = true
	i.setModeHalt()
	return 0, false
}

// readAECLow is the read with the bus disconnected: no access (unlike RDY, AEC low does not enter OpHalt).
//
//go:nosplit
func (i *Bus) readAECLow(_ uint16) (uint8, bool) {
	return 0, false
}

// writeAECLow is the write with the bus disconnected: dropped.
//
//go:nosplit
func (i *Bus) writeAECLow(_ uint16, _ uint8) {
}
