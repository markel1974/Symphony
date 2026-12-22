package mechanic

import (
	"github.com/markel1974/symphony/src/hardware/c1541_board_rev1/disk"
	"github.com/markel1974/symphony/src/hardware/c1541_board_rev1/disk/void"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// Async represents the main drive mechanism handler with realistic timing simulation.
// This mode emulates the physical behavior of the 1541 disk drive including:
// - Motor spin-up delay (300ms)
// - Head seek time with direction-dependent delays
// - Vibration effects during head movement
// - Backlash simulation on direction changes
// - Consecutive step settling time
//
// This provides the most accurate emulation of the original hardware behavior.
type Async struct {
	*component.BaseComponent
	empty           disk.IDisk
	disk            disk.IDisk
	diskChanged     bool
	headPosRequired uint8
	head            *Head
	motor           *Motor
}

// NewAsync creates and initializes a new Async instance with a parent component, factory, label, and instance number.
func NewAsync(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Async {
	voidDisk := void.NewVoidDisk()
	j := &Async{
		BaseComponent: component.NewBaseComponent(),
		empty:         voidDisk,
		disk:          voidDisk,
		diskChanged:   false,
	}
	j.BaseComponent.Register(factory, parent, "async", instance, j, references.IdInternalComponent(label, instance, "Async"))

	j.motor = NewMotor(j, j.GetFactory(), label, 0)
	j.head = NewHead(j, j.GetFactory(), label, 0)
	j.headPosRequired = j.head.DefaultPos()

	return j
}

// Connect initializes a connection for the Async object, preparing it for operations. Returns an error if connection fails.
func (j *Async) Connect() error {
	return nil
}

// Internal indicates if the component operates in an internal state. Returns true when i n internal mode.
func (j *Async) Internal() bool {
	return true
}

// Reset reinitializes the Mechanic's state, clearing data, resetting counters, and updating the disk head position.
func (j *Async) Reset() {
	j.diskChanged = false
	j.headPosRequired = headMinHalfStep // Use constant instead of hardcoded 2
	j.motor.Reset()
	j.head.Reset()
	j.disk.SetHeadHalfTrack(j.headPosRequired)
}

// Setup resets the Mechanic state to its default values and ensures proper initialization.
func (j *Async) Setup() error {
	j.Reset()
	return nil
}

// InsertDisk inserts a new disk into the Mechanic, resets its state, and marks the disk as changed. Returns an error if any occurs.
func (j *Async) InsertDisk(d disk.IDisk) error {
	j.diskChanged = true
	j.Reset()
	j.disk = d
	return nil
}

// RemoveDisk removes the currently inserted disk by replacing it with a void disk, effectively resetting the drive state.
func (j *Async) RemoveDisk() error {
	return j.InsertDisk(j.empty)
}

// SetWrite sets the writing state of the Mechanic object. When true, the Mechanic operates in writing mode.
func (j *Async) SetWrite(w bool) {
	j.head.SetWritingMode(w)
}

// EmulationRequired returns true if the Mechanic is currently emulating disk operations
func (j *Async) EmulationRequired() bool {
	return true
}

// Emulate performs the main emulation logic for the Mechanic, handling motor operation, head movement, and disk I/O.
// The disk rotates continuously at 300 RPM, even during head seeking (like real hardware).
func (j *Async) Emulate() {
	if !j.motor.IsActive() {
		return
	}
	if j.motor.SpinUp() {
		return
	}

	// Disk ALWAYS rotates, even during head movement (hardware-faithful behavior)
	if j.motor.TryRotate() {
		j.head.ReadWrite(j.disk)
		j.motor.Rotate(j.disk)
	}

	// Head movement (seek) happens independently of disk rotation
	j.head.Move(j.disk, j.headPosRequired)
	j.head.DecayVibration()
}

// WriteByte loads the VIA2 Port A latch, which the head writes to disk every byte time in write mode.
func (j *Async) WriteByte(data uint8) {
	j.head.WriteByte(data)
}

// ReadByte retrieves the next byte of data from the Mechanic if the motor is active. Returns 0 if the motor is off.
func (j *Async) ReadByte() uint8 {
	return j.head.ReadByte()
}

// ConsumeByteReady reports (and clears) a pending BYTE READY pulse: one per byte
// time while the disk rotates, in both read and write mode (none during SYNC).
func (j *Async) ConsumeByteReady() bool {
	return j.head.ConsumeByteReady()
}

// SyncFound checks if the mechanic has detected a synchronization state based on motor status and sync counter value.
//
// When the motor is inactive, returns true (no sync required when not spinning).
// When the motor is active, checks if the head has detected the required number of sync bytes.
func (j *Async) SyncFound() bool {
	if !j.motor.IsActive() {
		return true
	}
	return j.head.HasSync()
}

// SetMotor controls the state of the motor. Enables spin-up delay if turning on from an off state.
func (j *Async) SetMotor(m bool) {
	j.motor.SetActive(m)
}

// HasDisk checks if a usable disk is currently inserted into the mechanic and returns true if so, or false otherwise.
func (j *Async) HasDisk() bool {
	return j.disk.Usable()
}

// WriteProtectionState returns the write protection status as seen on VIA2 Port B bit 4.
//
// HARDWARE BEHAVIOR:
// The 1541 uses a photocell sensor to detect the write-protect tab on the disk.
// - Tab covered (write-protected): photocell blocked, signal is LOW (0)
// - Tab uncovered (not protected): photocell exposed, signal is HIGH (1)
//
// However, the VIA2 Port B bit 4 is read through an inverting buffer in the
// real hardware, so the signal seen by the CPU is INVERTED:
// - Write-protected: bit 4 = 1 (0x10)
// - Not protected: bit 4 = 0
//
// IMPLEMENTATION NOTE:
// This implementation has a dual behavior that appears inconsistent:
// - First call after disk change: returns wp if write-protected (correct)
// - Subsequent calls: returns wp if NOT write-protected (inverted)
//
// This may be intentional to handle some hardware timing or state machine
// requirement, but it looks like a bug. The behavior should be consistent.
//
// Returns:
//   - 0x10 if the disk is write-protected (on first call after change)
//   - 0x00 if the disk is not write-protected (on first call after change)
//   - INVERTED on subsequent calls until disk changes again
func (j *Async) WriteProtectionState() uint8 {
	const wp = 0x10
	if !j.diskChanged {
		// BUG?: This path returns INVERTED logic
		if !j.disk.WriteProtected() {
			return wp
		}
		return 0
	}
	// First call after disk change: correct logic
	j.diskChanged = false
	if j.disk.WriteProtected() {
		return wp
	}
	return 0
}

// MoveHeadOut moves the head outward by decrementing the position if it is greater than the minimum limit (2).
func (j *Async) MoveHeadOut() {
	if j.headPosRequired <= headMinHalfStep {
		return
	}
	j.headPosRequired--
}

// MoveHeadIn increments the head position by one step unless it is already at or beyond the maximum position.
func (j *Async) MoveHeadIn() {
	if j.headPosRequired >= headMaxHalfStep {
		return
	}
	j.headPosRequired++
}
