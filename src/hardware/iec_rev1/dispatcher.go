package iec_rev1

import (
	"fmt"

	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// cpuClkIn represents the IEC signal for CPU clock input (Bit 7).
// cpuDataIn represents the IEC signal for CPU data input (Bit 6).
// cpuDataOut represents the IEC signal for CPU data output (Bit 5).
// cpuClkOut represents the IEC signal for CPU clock output (Bit 4).
// cpuAtnOut represents the IEC signal for CPU attention output (Bit 3).
const (
	// IEC Signals  (CPU - input).
	cpuClkIn  = 0x80 // Bit 7: CLK (input)
	cpuDataIn = 0x40 // Bit 6: DATA (input)

	//  IEC Signals (CPU - output).
	cpuDataOut = 0x20 // Bit 5: DATA (output)
	cpuClkOut  = 0x10 // Bit 4: CLK (output)
	cpuAtnOut  = 0x08 // Bit 3: ATN (output)
)

// BusNum defines the maximum number of peripherals or devices that can be supported by the dispatcher bus system.
const (
	BusNum = 32

	// Clock-domain ratio between the PAL C64 host bus (985,248 Hz) and 1 MHz IEC drives (C1541: 16 MHz / 16 = 1,000,000 Hz).
	palC64ClockHz    = 985_248
	iecDeviceClockHz = 1_000_000
	iecExtraClockHz  = iecDeviceClockHz - palC64ClockHz
)

// Dispatcher represents a hardware communication interface for managing CPU and peripheral interactions.
type Dispatcher struct {
	*component.BaseComponent
	cfg             *config.Config
	socket          references.IIecSocket
	atn             bool
	cpuPort         uint8
	cpuBus          uint8
	peripheralBus   uint8
	peripheralPrev  uint8
	peripheralsPort uint8
	peripheralsData []uint16
	virtualDrives   []references.IIecDevice
	emulation       []func()
	clockAcc        uint32
}

// NewDispatcher initializes a new Dispatcher instance with the given parent component, factory, and instance number.
// It sets up base component properties, allocates memory for peripheral data, and initializes the LED signal.
func NewDispatcher(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Dispatcher {
	c := &Dispatcher{
		BaseComponent:   component.NewBaseComponent(),
		peripheralsData: make([]uint16, BusNum),
		virtualDrives:   nil,
		peripheralBus:   0xff,
		peripheralPrev:  0xff,
	}
	c.BaseComponent.Register(factory, parent, Identifier(), instance, c, references.IdIIec(c, label, instance))
	return c
}

// Setup initializes the Dispatcher component, configures drives based on the provided configuration, and prepares devices.
func (c *Dispatcher) Setup() error {
	c.cfg = c.GetFactory().GetConfig()
	return nil
}

func (c *Dispatcher) Bind(socket references.IIecSocket) error {
	c.socket = socket
	return nil
}

func (c *Dispatcher) Connect() error {
	return nil
}

func (c *Dispatcher) CreatePeripherals() error {
	for deviceId, d := range c.cfg.Drives() {
		if err := c.AddPeripheral(d.GetKind(), uint8(deviceId)); err != nil {
			return err
		}
	}
	return nil
}

func (c *Dispatcher) Internal() bool {
	return false
}

// Emulate advances all active 1 MHz IEC peripherals relative to the PAL C64 Phi2 clock (1,000,000 : 985,248)
// using an exact integer Bresenham accumulator with zero cumulative drift.
// Peripheral bus writes committed during cycle k become visible to the C64 CPU on cycle k+1,
// matching the 1-cycle Phi2 + 7406 open-collector propagation symmetry of C64 -> 1541 writes.
func (c *Dispatcher) Emulate() {
	c.peripheralPrev = c.peripheralBus
	l := len(c.emulation)
	if l == 0 {
		return
	}
	extra := false
	c.clockAcc += iecExtraClockHz
	if c.clockAcc >= palC64ClockHz {
		c.clockAcc -= palC64ClockHz
		extra = true
	}
	if l == 1 {
		fn := c.emulation[0]
		fn()
		if extra {
			fn()
		}
		return
	}
	for _, vd := range c.emulation {
		vd()
	}
	if extra {
		for _, vd := range c.emulation {
			vd()
		}
	}
}

func (c *Dispatcher) EmulationRequired() bool {
	return true
}

// Reset iterates through all virtual drives and resets those that are in a ready state.
func (c *Dispatcher) Reset() {
	c.clockAcc = 0
	c.peripheralBus = 0xff
	c.peripheralPrev = 0xff
	for _, vd := range c.virtualDrives {
		if vd.Ready() {
			vd.Reset()
		}
	}
	c.peripheralPrev = c.peripheralBus
}

// AddPeripheral adds a new peripheral to the dispatcher with the given kind, options, and device Id.
func (c *Dispatcher) AddPeripheral(kind string, deviceId uint8) error {
	deviceNumber := deviceId + 8
	label := kind //kind + "_" + fmt.Sprint(deviceNumber)
	device, err := c.GetFactory().Create(c, label, kind, int(deviceNumber))
	if err != nil {
		return err
	}
	vd, ok := device.(references.IIecDevice)
	if !ok {
		return fmt.Errorf("device %s is not an IEC device", kind)
	}
	if err = vd.Setup(); err != nil {
		return err
	}
	if err = vd.Bind(c, deviceId, deviceNumber); err != nil {
		return err
	}
	if err = vd.Connect(); err != nil {
		return err
	}
	c.virtualDrives = append(c.virtualDrives, vd)
	//c.updatePorts()
	c.rebuildEmulation()
	return nil
}

// RemovePeripheral removes a peripheral identified by the given device Id from the dispatcher.
func (c *Dispatcher) RemovePeripheral(deviceId uint8) {
	deviceNumber := deviceId + 8
	for x, v := range c.virtualDrives {
		if v.GetDeviceNumber() == deviceNumber {
			v.Shutdown()
			c.virtualDrives = append(c.virtualDrives[:x], c.virtualDrives[x+1:]...)
			//c.updatePorts()
		}
	}
	c.rebuildEmulation()
}

func (c *Dispatcher) rebuildEmulation() {
	c.emulation = nil
	for _, v := range c.virtualDrives {
		if v.EmulationRequired() {
			c.emulation = append(c.emulation, v.Emulate)
		}
	}
}

func (c *Dispatcher) LedActivity(deviceNumber uint8, led bool) {
	c.socket.LedActivity(deviceNumber, led)
}

// CpuWrite updates the CPU bus and synchronizes ports and peripherals based on the provided data.
func (c *Dispatcher) CpuWrite(data uint8) {
	c.cpuBus = c.buildCpuBus(^data)
	//DebugCpuWrite(^c.cpuBus)
	c.updatePorts()
	c.notifyCpuWrite()
}

// CpuRead returns the current value of the CPU port (combining C64's live outputs with the Phi2-registered peripheral bus).
func (c *Dispatcher) CpuRead() uint8 {
	return c.cpuBus & c.peripheralPrev
}

// PeripheralRead returns the current value from the peripherals port as a uint8.
func (c *Dispatcher) PeripheralRead() uint8 {
	return c.peripheralsPort
}

// PeripheralWrite updates the data for a specific peripheral device and triggers the port update mechanism.
func (c *Dispatcher) PeripheralWrite(deviceNumber uint8, data uint16) {
	c.peripheralsData[deviceNumber] = data
	//DebugPeripheralWrite(c.peripheralBus[deviceNumber])
	c.updatePorts()
}

// buildCpuBus processes the given data and constructs a CPU bus value by combining specific signal bits.
func (c *Dispatcher) buildCpuBus(data uint8) uint8 {
	clkIn := (data << 2) & cpuClkIn
	dataIn := (data << 2) & cpuDataIn
	clkOut := (data << 1) & cpuClkOut
	ret := clkIn | dataIn | clkOut
	return ret
}

// buildPeripheralBus computes the peripheral bus signal based on the given cpuBus and data values.
// It applies bitwise operations to manipulate the input signals to generate the resulting bus configuration.
// The function uses specific input flags (cpuClkIn, cpuDataIn) to correctly modify and combine signals.
// Returns the newly computed peripheral bus value as uint8.
func (c *Dispatcher) buildPeripheralBus(cpuBus uint8, d uint16) uint8 {
	data := uint8(d & 0xff)
	busClockIn := uint8(0xff)
	sidecar := d & 0xff00
	//sidecar handling
	if (sidecar & references.IECSidecarEnabled) != 0 {
		if (sidecar & references.IECSidecarAtnAEnabled) != 0 {
			atnA := uint8(sidecar>>8) & references.IECAtnABit
			nAtnA := ^atnA
			res := nAtnA ^ cpuBus
			busClockIn = (res << 3) & cpuClkIn
		}
		if (sidecar & references.IECSidecarDrop) != 0 {
			return 0xff
		}
	}
	dataIn := (data << 3) & cpuDataIn //0x40 bit 7
	clockIn := (data << 6) & busClockIn
	ret := dataIn | clockIn
	return ret
}

// updatePorts updates the state of the CPU and peripherals ports based on the current bus and peripheral data values.
func (c *Dispatcher) updatePorts() {
	pCombined := uint8(0xff)
	for _, vd := range c.virtualDrives {
		unit := vd.GetDeviceNumber()
		pData := c.peripheralsData[unit]
		pBus := c.buildPeripheralBus(c.cpuBus, pData)
		pCombined &= pBus
	}
	c.peripheralBus = pCombined
	c.cpuPort = c.cpuBus & pCombined
	bp7 := (c.cpuPort >> 4) & 0x04
	bp8 := c.cpuPort >> 7
	bb5 := (c.cpuBus << 3) & cpuClkIn
	value := bp7 | bp8 | bb5
	c.peripheralsPort = value
}

// notifyCpuWrite checks if the attention (ATN) signal has changed and notifies all virtual drives of the new ATN state.
func (c *Dispatcher) notifyCpuWrite() {
	if newAtn := (c.cpuBus & cpuClkOut) != 0; newAtn != c.atn {
		for _, vd := range c.virtualDrives {
			vd.AtnStateChanged(newAtn)
		}
		c.atn = newAtn
	}
}
