package mos6510_rev1

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	busModeNormal uint8 = iota
	busModeRDYLow
	busModeAECLow
)

// Bus connects the CPU to the memory banks and models the RDY and AEC inputs by
// switching modes: normal, RDY low (a read halts the CPU, writes go through) and
// AEC low (bus disconnected). Read returns ok=false when the access did not happen.
type Bus struct {
	*component.BaseComponent
	reflect     *BusReflect
	status      uint8
	mode        uint8
	lastAddr    uint16
	lastData    uint8
	haltedRead  bool
	realRead    func(uint16) uint8
	realWrite   func(uint16, uint8)
	setModeHalt func()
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
//
//go:nosplit
func (i *Bus) SetAECLowMode() {
	i.mode = busModeAECLow
}

// SetRDYLowMode models RDY low: a read halts the CPU, writes go through.
//
//go:nosplit
func (i *Bus) SetRDYLowMode() {
	i.mode = busModeRDYLow
}

// SetNormalMode connects reads and writes directly to the banks.
//
//go:nosplit
func (i *Bus) SetNormalMode() {
	i.mode = busModeNormal
}

// Read accesses the memory banks according to the current RDY/AEC bus mode.
//
//go:nosplit
func (i *Bus) Read(addr uint16) (uint8, bool) {
	if i.mode == busModeNormal {
		data := i.realRead(addr)
		i.lastAddr = addr
		i.lastData = data
		i.haltedRead = false
		return data, true
	}
	if i.mode == busModeRDYLow {
		i.lastAddr = addr
		i.haltedRead = true
		i.setModeHalt()
	}
	return 0, false
}

// Write writes to the memory banks when AEC is high (both normal and RDY-low modes).
//
//go:nosplit
func (i *Bus) Write(addr uint16, data uint8) {
	if i.mode != busModeAECLow {
		i.lastAddr = addr
		i.lastData = data
		i.haltedRead = false
		i.realWrite(addr, data)
	}
}

// HaltRead records the address driven by a CPU halted on RDY low and switches to OpHalt.
//
//go:nosplit
func (i *Bus) HaltRead(addr uint16) {
	i.lastAddr = addr
	i.haltedRead = true
	i.setModeHalt()
}
