package mechanic

import (
	"github.com/markel1974/symphony/src/hardware/c1541_board_rev1/disk"
	"github.com/markel1974/symphony/src/hardware/c1541_board_rev1/disk/void"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// Sync represents a simplified drive mechanism that emulates disk operations without
// realistic timing simulation. This mode is used when accurate timing emulation is not
// required (e.g., for debugging, testing, or when performance is prioritized).
//
// Key differences from Async:
// - No spin-up delay for motor
// - No seek time simulation for head movement
// - Immediate read/write operations
// - SyncFound() checks for sync byte pattern directly on disk
type Sync struct {
	*component.BaseComponent
	void        disk.IDisk
	disk        disk.IDisk
	diskChanged bool
	motor       bool
	headPos     uint8
	writing     bool
}

// NewSync creates a new instance of Mechanic, initializing its state and factory dependencies.
func NewSync(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Sync {
	voidDisk := void.NewVoidDisk()
	j := &Sync{
		BaseComponent: component.NewBaseComponent(),
		void:          voidDisk,
		disk:          voidDisk,
		diskChanged:   false,
		motor:         false,
		headPos:       2,
		writing:       false,
	}
	j.BaseComponent.Register(factory, parent, "sync", instance, j, references.IdInternalComponent(label, instance, "Sync"))
	return j
}

// Connect establishes a connection to the drive mechanism and prepares it for operation. Returns an error if the operation fails.
func (j *Sync) Connect() error {
	return nil
}

// Internal returns true if the Sync mechanism is in an internal operational state.
func (j *Sync) Internal() bool {
	return true
}

// Reset restores the Mechanic to its initial state, clearing all internal state and resetting properties to their defaults.
func (j *Sync) Reset() {
	j.diskChanged = false
	j.motor = false
	j.headPos = headMinHalfStep // Use constant instead of hardcoded 2
	j.writing = false
	j.updateHeadPos(j.headPos)
}

// Setup initializes the Mechanic instance by invoking the init method with the provided file path.
func (j *Sync) Setup() error {
	j.Reset()
	return nil
}

// InsertDisk initializes the Mechanic object by resetting its state and inserting a disk from the provided file path.
func (j *Sync) InsertDisk(d disk.IDisk) error {
	j.diskChanged = true
	j.Reset()
	j.disk = d
	return nil
}

func (j *Sync) RemoveDisk() error {
	return j.InsertDisk(j.void)
}

func (j *Sync) SetWrite(w bool) {
	j.writing = w
}

// EmulationRequired returns false because the Sync mechanism does not
// perform timing-based emulation (it operates immediately without simulation).
func (j *Sync) EmulationRequired() bool {
	return false
}

// Emulate advances the disk's rotation and reads data while checking synchronization with the sync byte.
// Note: In Sync mode, Emulate() is a no-op because operations are performed
// immediately in ReadByte(), WriteByte(), and SyncFound().
func (j *Sync) Emulate() {
}

// BitCellClock is ignored: Sync mode has no timing.
func (j *Sync) BitCellClock() {
}

// ReadByte reads a byte from the current disk, rotates the disk, and returns the read value.
func (j *Sync) ReadByte() uint8 {
	data := j.disk.Read()
	j.disk.Rotate()
	return data
}

// WriteByte writes a single byte to the disk and rotates the disk to the next position.
func (j *Sync) WriteByte(data uint8) {
	j.disk.Write(data)
	j.disk.Rotate()
}

// SyncFound checks if the disk drive's current position aligns to a synchronization byte sequence and returns true if found.
//
// This method has no side effects: it peeks at the disk data without advancing the cursor.
// When the motor is off, no sync can be found (returns false).
func (j *Sync) SyncFound() bool {
	if !j.motor {
		return false // No sync when motor is off
	}
	// Peek at the next byte without advancing (using Next() instead of Rotate+Read)
	if j.disk.Next() == syncByte {
		return true
	}
	return false
}

// SetSyncOutput is ignored: Sync mode has no read electronics timing.
func (j *Sync) SetSyncOutput(_ func(sync bool)) {
}

// LatchByte is ignored: in Sync mode ReadByte reads the disk directly.
func (j *Sync) LatchByte() {
}

// LoadWriteRegister is ignored: in Sync mode WriteByte writes the disk directly.
func (j *Sync) LoadWriteRegister() {
}

// SetMotor toggles the motor state, resets the data to 0, and clears the sync status.
func (j *Sync) SetMotor(m bool) {
	j.motor = m
}

// HasDisk returns true if a usable disk is present, otherwise false.
func (j *Sync) HasDisk() bool {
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
func (j *Sync) WriteProtectionState() uint8 {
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

// MoveHeadOut decreases the `headPosRequired` of the Mechanic by one step, ensuring it doesn't go below the minimum allowable position.
func (j *Sync) MoveHeadOut() {
	if j.headPos <= headMinHalfStep {
		return
	}
	j.updateHeadPos(j.headPos - 1)
}

// MoveHeadIn increments the head position of the Mechanic unless it has reached the maximum limit (headHalfStep).
func (j *Sync) MoveHeadIn() {
	if j.headPos >= headMaxHalfStep {
		return
	}
	j.updateHeadPos(j.headPos + 1)
}

// updateHeadPos adjusts the disk head position by setting the half-track and recalculating rotation intervals.
func (j *Sync) updateHeadPos(headPos uint8) bool {
	if j.disk.SetHeadHalfTrack(headPos) {
		j.headPos = headPos
		return true
	}
	return false
}
