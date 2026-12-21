package mechanic

import (
	"github.com/markel1974/symphony/src/hardware/c1541_board_rev1/disk"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// Motor represents a structure for managing the state and operation of a motor in a disk drive system.
// It tracks whether the motor is active, the time required for it to spin up, and the rotation cycles during operation.
type Motor struct {
	*component.BaseComponent
	active         bool
	spinUpTime     int
	rotationCycles int
}

// NewMotor creates a new instance of the Motor component and initializes its state within a parent component hierarchy.
func NewMotor(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Motor {
	v := &Motor{
		BaseComponent:  component.NewBaseComponent(),
		active:         false,
		spinUpTime:     0,
		rotationCycles: 0,
	}
	v.BaseComponent.Register(factory, parent, "motor", instance, v, references.IdInternalComponent(label, instance, "Motor"))

	v.Reset()
	return v
}

// Setup initializes the motor's state and prepares it for operation. Returns an error if the setup cannot be completed.
func (m *Motor) Setup() error {
	return nil
}

// Connect establishes a connection for the motor, enabling interaction with its components and functionality.
func (m *Motor) Connect() error {
	return nil
}

// EmulationRequired determines if the motor requires emulation behavior, returning false if no emulation is needed.
func (m *Motor) EmulationRequired() bool {
	return false
}

// Emulate performs the motor emulation logic, simulating its behavior during the system's operation.
func (m *Motor) Emulate() {
}

// Internal returns a boolean indicating whether the motor operation is implemented as an internal component.
func (m *Motor) Internal() bool {
	return true
}

// Reset reinitializes the motor's state, setting it to inactive and clearing spin-up time and rotation cycles.
func (m *Motor) Reset() {
	m.active = false
	m.spinUpTime = 0
	m.rotationCycles = 0
}

// IsActive returns true if the motor is currently active, otherwise false.
func (m *Motor) IsActive() bool {
	return m.active
}

// SetActive sets the motor's active state. Initiates spin-up delay if activating the motor from an inactive state.
func (m *Motor) SetActive(active bool) {
	if active && !m.active {
		m.spinUpTime = motorSpinUpDelay
	}
	m.active = active
}

// SpinUp decreases the motor's spin-up time if greater than 0, returning true if the motor is still spinning up.
func (m *Motor) SpinUp() bool {
	if m.spinUpTime > 0 {
		m.spinUpTime--
		return true
	}
	return false
}

// TryRotate decrements the motor's rotation cycles and returns true if rotation is complete, otherwise returns false.
// Note: This method decrements rotationCycles even when it's already 0, which could cause underflow.
// The caller should check if rotation is needed before calling this method.
func (m *Motor) TryRotate() bool {
	if m.rotationCycles > 0 {
		m.rotationCycles--
		if m.rotationCycles > 0 {
			return false
		}
	}
	return true
}

// Rotate advances the motor's rotation cycles based on disk timing and triggers the disk to perform its rotate operation.
func (m *Motor) Rotate(disk disk.IDisk) {
	m.rotationCycles += disk.MicroSecPerByte()
	disk.Rotate()
	return
}
