package mechanic

import (
	"fmt"
	"os"

	"github.com/markel1974/symphony/src/hardware/c1541_board_rev1/disk"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// Head direction constants for the stepper motor movement.
// The 1541 uses a stepper motor that can move in two directions:
// - directionInward: toward higher track numbers (toward disk center)
// - directionOutward: toward lower track numbers (toward disk edge)
const (
	directionNone    = 0  // No movement
	directionInward  = 1  // Moving toward higher tracks (disk center)
	directionOutward = -1 // Moving toward lower tracks (disk edge)
)

// Vibration simulation parameters for accurate head movement emulation.
// These model the mechanical vibrations that occur during head movement.
const (
	// vibrationDecayRate is the rate at which vibration factor decreases per emulation tick.
	// After a direction change, vibrations gradually dampen back to normal (1.0).
	vibrationDecayRate = 0.005

	// vibrationFactorMax is the maximum vibration factor (1.40 = 40% increase).
	// This represents the peak vibration level after repeated direction changes.
	vibrationFactorMax = 1.40 // 40% maximum

	// vibrationStep is the vibration increase per direction change (20%).
	// Each time the head reverses direction, vibration increases by this amount.
	vibrationStep = 0.20 // 20%
)

// notReady represents the uninitialized or inactive state for data read/write buffers.
// When dataRead or dataWrite equals notReady, the buffer is empty/available.
const (
	notReady = -1
)

// Head represents the read/write head of a disk drive, managing position, state, and data operations.
type Head struct {
	*component.BaseComponent
	defaultPos       uint8
	currentPos       uint8
	consecutiveSteps int
	direction        int
	seekTime         int
	writing          bool
	pra              uint8 // last value on VIA2 Port A: what the write shift register reloads every byte time
	dataWrite        int   // pending "new byte" marker (notReady = no new byte since last byte time); drives BYTE READY in write mode
	dataRead         int
	syncBits         int
	vibrationFactor  float64

	// The head writes a raw dump of every byte it writes to the disk, to a
	// per-track file (track<NN>.gcr, NN = physical track = currentPos>>1) in
	// the working directory. This captures exactly what the emulated 1541 ROM
	// formats onto the disk, for inspection/comparison against a reference d64.
	dumpFile  *os.File
	dumpTrack int // physical track currently being dumped; -1 = none open
}

// NewHead initializes and returns a new instance of Head with the provided default position.
// It sets up the Head struct with default values for its fields.
//
// The default position is headMinHalfStep (2), which corresponds to track 1, half-track 0.
// Track 0 is not used on the 1541, so the head starts at the first usable track.
func NewHead(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Head {
	h := &Head{
		BaseComponent:    component.NewBaseComponent(),
		defaultPos:       headMinHalfStep,
		currentPos:       headMinHalfStep,
		consecutiveSteps: 0,
		seekTime:         0,
		direction:        directionNone,
		writing:          false,
		syncBits:         0,
		dataWrite:        notReady,
		dataRead:         notReady,
		vibrationFactor:  1.0,
		dumpTrack:        -1,
	}
	h.BaseComponent.Register(factory, parent, "head", instance, h, references.IdInternalComponent(label, instance, "Head"))
	return h
}

// Connect establishes the connection for the head, preparing it for operation. Returns an error if the connection fails.
func (h *Head) Connect() error {
	return nil
}

// Internal determines if the Head operates in internal mode, returning true for internal operation status.
func (h *Head) Internal() bool {
	return true
}

// Setup prepares the Head instance for operation by initializing or configuring required state or resources.
func (h *Head) Setup() error {
	return nil
}

// EmulationRequired returns a boolean indicating whether emulation is required for the head's functionality.
func (h *Head) EmulationRequired() bool {
	return false
}

// Emulate performs the emulation sequence for the head, updating its state and interactions with the disk system.
func (h *Head) Emulate() {
}

// Reset reinitializes the head's state, resetting position, counters, direction, data states, and vibration factor.
func (h *Head) Reset() {
	h.currentPos = h.defaultPos
	h.consecutiveSteps = 0
	h.seekTime = 0
	h.direction = directionNone
	h.writing = false
	h.pra = 0
	h.syncBits = 0
	h.dataWrite = notReady
	h.dataRead = notReady
	h.vibrationFactor = 1.0
}

func (h *Head) DefaultPos() uint8 {
	return h.defaultPos
}

// SetWritingMode sets the writing mode of the Head to the specified boolean value.
func (h *Head) SetWritingMode(w bool) {
	h.writing = w
}

// closeDump closes the currently open dump file, if any, and resets the track marker.
func (h *Head) closeDump() {
	if h.dumpFile != nil {
		h.dumpFile.Close()
		h.dumpFile = nil
	}
	h.dumpTrack = -1
}

// dumpWrite appends a single written byte to the per-track dump file, lazily
// opening (or switching) the file when the head moves to a different physical
// track. The filename is track<NN>.gcr with NN = physical track number.
func (h *Head) dumpWrite(b uint8) {
	track := int(h.currentPos) >> 1
	if h.dumpFile == nil || track != h.dumpTrack {
		h.closeDump()
		f, err := os.Create(fmt.Sprintf("track%02d.gcr", track))
		if err != nil {
			return
		}
		h.dumpFile = f
		h.dumpTrack = track
	}
	_, _ = h.dumpFile.Write([]byte{b})
}

// DecayVibration reduces the vibrationFactor of the head toward a stable value, stopping at a minimum threshold of 1.0.
func (h *Head) DecayVibration() {
	// Valore di decadimento per tick di emulazione. Può essere regolato.

	if h.vibrationFactor > 1.0 {
		h.vibrationFactor -= vibrationDecayRate
		if h.vibrationFactor < 1.0 {
			h.vibrationFactor = 1.0
		}
	}
}

// WriteByte is called on every CPU write to VIA2 Port A.
//
// HARDWARE BEHAVIOR:
// Port A is a latch feeding the write shift register. The latch always holds
// the last value stored by the CPU (in any mode), and a later store simply
// replaces an earlier one. In write mode the shift register reloads the latch
// at every byte time, whether or not the CPU updated it.
//
// pra always tracks the latch. In write mode dataWrite additionally marks that
// a new byte is pending for the next byte time (used for BYTE READY).
func (h *Head) WriteByte(d uint8) {
	h.pra = d
	if h.writing {
		h.dataWrite = int(d)
	}
}

// ReadByte reads and returns the next byte from the head if data is available; returns 0 if no data is ready.
func (h *Head) ReadByte() uint8 {
	if h.dataRead == notReady {
		return 0
	}
	v := uint8(h.dataRead)
	//fmt.Printf("ReadByte %d From Track %d\n", v, j.currentPos)
	h.dataRead = notReady
	return v
}

// ReadWrite performs read or write operations with the disk based on the current writing mode of the head.
func (h *Head) ReadWrite(disk disk.IDisk) {
	if h.writing {
		// The write shift register reloads Port A every byte time and always
		// writes it: if the CPU did not store a new byte, the previous one is
		// written again (hardware-faithful continuous write).
		h.dataWrite = notReady
		h.dumpWrite(h.pra)
		disk.Write(h.pra)
	} else {
		current := disk.Read()
		if current == syncByte {
			// Each 0xFF byte represents 8 consecutive 1-bits on the disk.
			// We count bits to match the hardware's 10-bit sync threshold.
			h.syncBits += 8
			if h.HasSync() {
				return
			}
		} else {
			h.syncBits = 0
		}
		// On real 1541 hardware, the shift register always overwrites the latch
		// on Port A with each new byte, regardless of whether the previous byte
		// was read by the 6502. This ensures the CPU always sees the most recent
		// byte from the disk, even after gaps or unread bytes.
		h.dataRead = int(current)
	}
}

// ByteReady determines if the head is ready to process the next byte in either read or write mode, depending on its state.
//
// Write mode: returns true if dataWrite is notReady (buffer available for writing)
// Read mode: returns true if dataRead is not notReady (data available for reading)
func (h *Head) ByteReady() bool {
	if h.writing {
		return h.dataWrite == notReady
	}
	v := h.dataRead != notReady
	return v
}

// HasSync checks whether the sync bit counter has reached or exceeded the required synchronization threshold.
// Real hardware triggers /SYNC after 10 consecutive 1-bits on the shift register.
func (h *Head) HasSync() bool {
	return h.syncBits >= syncBits
}

// Move adjusts the head's position on the disk to the desired track (headPosRequired).
// This function simulates realistic stepper motor behavior including:
// - Seek time based on direction (inward vs outward)
// - Backlash delay when changing direction
// - Vibration effects that increase with direction changes
// - Extra settling time for consecutive steps in the same direction
//
// Returns true if the head is still moving (seekTime > 0 or position not reached),
// false if the head has reached the desired position.
//
// Timing model:
// - Base seek time: headInwardDelay (1300µs) or headOutwardDelay (1700µs) + headBaseDamping (1500µs)
// - Direction change adds: headBacklashDelay (1000µs) + polarity delay (600-900µs)
// - Consecutive steps add: (consecutiveSteps - 1) * headExtraSettlingPerStep (500µs)
// - All times are multiplied by vibrationFactor (1.0 to 1.40)
// - Maximum delay is capped at headMaxDelay (10000µs)
//
// Note: The timing constants represent half-step positions (headMinHalfStep=2 to headMaxHalfStep=71),
// which means the head can move in half-track increments for fine positioning.
func (h *Head) Move(disk disk.IDisk, headPosRequired uint8) bool {
	if h.seekTime > 0 {
		h.seekTime--
		return true
	}
	if headPosRequired == h.currentPos {
		h.consecutiveSteps = 0
		h.direction = directionNone
		return false
	}
	newPos := h.currentPos
	var direction int
	var polarity int
	var seekTime float64
	if isMovingInward := headPosRequired > h.currentPos; isMovingInward {
		newPos++
		direction = directionInward
		seekTime = headInwardDelay + headBaseDamping
		polarity = headInwardPolarityDelay
	} else {
		newPos--
		direction = directionOutward
		seekTime = headOutwardDelay + headBaseDamping
		polarity = headBackwardPolarityDelay
	}

	if h.direction != direction {
		h.consecutiveSteps = 0
		if h.direction != directionNone {
			if h.vibrationFactor += vibrationStep; h.vibrationFactor > vibrationFactorMax {
				h.vibrationFactor = vibrationFactorMax
			}
			seekTime += float64(headBacklashDelay + polarity)
		}
	}

	seekTime *= h.vibrationFactor

	if h.consecutiveSteps++; h.consecutiveSteps > 1 {
		seekTime += float64(h.consecutiveSteps-1) * headExtraSettlingPerStep
	}
	if seekTime > headMaxDelay {
		seekTime = headMaxDelay
	}

	//fmt.Printf("ASYNC MOVE HEAD OLD %d NEW %d REQ %d: %d\n", h.currentPos, newPos, headPosRequired, disk.MicroSecPerByte())
	if disk.SetHeadHalfTrack(newPos) {
		h.currentPos = newPos
		h.seekTime = int(seekTime)
		h.direction = direction
		h.dataRead = notReady
		h.syncBits = 0
	}
	return true
}
