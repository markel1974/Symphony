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

// Head represents the read/write head of a disk drive, managing position, state, and data operations.
type Head struct {
	*component.BaseComponent
	defaultPos       uint8
	currentPos       uint8
	consecutiveSteps int
	direction        int
	seekTime         int
	writing          bool
	pra              uint8      // VIA2 Port A output: data the CPU stores for writing
	ud3              uint8      // write shift register UD3 (74LS165): loaded from Port A by UF3B, written every byte time
	incoming         uint8      // read shift register UD2 (74LS164): byte under the head in the current byte time
	latch            uint8      // VIA2 Port A input latch: UD2 latched by BYTE SYNC (CA1, ACR latch enable)
	syncBits         int        // consecutive 1-bits seen by the SYNC detector (UC2)
	syncOut          bool       // last level of the SYNC line notified (true = SYNC active)
	onSync           func(bool) // SYNC line output (!BLOCK SYNC -> UE3 P̅L̅), nil if not connected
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
	h.ud3 = 0
	h.incoming = 0
	h.latch = 0
	h.syncBits = 0
	h.vibrationFactor = 1.0
	h.updateSync()
}

func (h *Head) DefaultPos() uint8 {
	return h.defaultPos
}

// SetWritingMode sets the writing mode of the Head to the specified boolean value.
// On a mode change the sync detector restarts: in write mode the read shift
// register is not fed by the disk, so no SYNC can be detected.
func (h *Head) SetWritingMode(w bool) {
	if w != h.writing {
		h.syncBits = 0
	}
	h.writing = w
	h.updateSync()
}

// SetSyncOutput connects the SYNC line output (true = SYNC active). On the board
// it drives P̅L̅ of UE3 (74LS191) through !BLOCK SYNC.
func (h *Head) SetSyncOutput(out func(sync bool)) {
	h.onSync = out
	h.syncOut = h.HasSync()
}

// updateSync notifies the SYNC line output when its level changes.
func (h *Head) updateSync() {
	s := h.HasSync()
	if s == h.syncOut {
		return
	}
	h.syncOut = s
	if h.onSync != nil {
		h.onSync(s)
	}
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
// Port A holds the last value stored by the CPU (in any mode); a later store
// simply replaces an earlier one. It reaches the disk only when UF3B loads it
// into the write shift register UD3 (see LoadWriteRegister).
func (h *Head) WriteByte(d uint8) {
	h.pra = d
}

// ReadByte returns the VIA2 Port A input latch.
//
// HARDWARE BEHAVIOR:
// VIA2 has Port A latching enabled (ACR bit 0, set by the ROM: ACR = $41), with
// CA1 driven by !BYTE SYNC: the CPU reads the byte latched at the last BYTE
// SYNC. Reading does not clear it.
func (h *Head) ReadByte() uint8 {
	return h.latch
}

// LatchByte latches the read shift register UD2 into the VIA2 Port A input
// latch: called on BYTE SYNC (CA1). In write mode the read path (UC3 74LS245)
// is disabled and the latch is not updated.
func (h *Head) LatchByte() {
	if !h.writing {
		h.latch = h.incoming
	}
}

// LoadWriteRegister loads Port A into the write shift register UD3: called by
// UF3B (UE3 count 7 and UF4 QA·QB), half a bit cell before BYTE SYNC. The byte
// is written to disk in the following byte time: the first BYTE READY after a
// store means "loaded into UD3", the second means "written".
func (h *Head) LoadWriteRegister() {
	h.ud3 = h.pra
}

// ReadWrite performs the disk I/O of one byte time (8 bit cells).
//
// HARDWARE BEHAVIOR:
//   - Write mode: UD3 shifts its content out to the disk every byte time; if the
//     CPU did not store a new byte, UF3B reloads the previous Port A value, so
//     the previous byte is written again.
//   - Read mode: the byte under the head is shifted into UD2 and seen by the SYNC
//     detector (UC2): 10 or more consecutive 1-bits assert SYNC, which holds the
//     bit counter UE3 at 0 (byte phase lock). Byte framing and BYTE READY come
//     from UE3, not from here.
func (h *Head) ReadWrite(disk disk.IDisk) {
	if h.writing {
		h.dumpWrite(h.ud3)
		disk.Write(h.ud3)
		return
	}
	current := disk.Read()
	if current == syncByte {
		// Each 0xFF byte represents 8 consecutive 1-bits on the disk.
		// We count bits to match the hardware's 10-bit sync threshold.
		h.syncBits += 8
	} else {
		h.syncBits = 0
	}
	h.incoming = current
	h.updateSync()
}

// HasSync reports whether the SYNC line is active: the sync bit counter has
// reached the 10 consecutive 1-bits threshold and the head is in read mode.
func (h *Head) HasSync() bool {
	return !h.writing && h.syncBits >= syncBits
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
		h.syncBits = 0
		h.updateSync()
	}
	return true
}
