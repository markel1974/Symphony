package mechanic

import "github.com/markel1974/symphony/src/hardware/c1541_board_rev1/disk"

// see
// http://www.baltissen.org/newhtm/1541c.htm
// https://sta.c64.org/cbm1541mem.html
// https://c64os.com/post/howdoes1541work
// https://www.pagetable.com/?p=1070 (GCR encoding)

// The 1541 disk drive uses a stepper motor for head positioning with the following characteristics:
// - Seek time: approximately 3ms per track (documentation technical reference)
// - Movement mode: Full-step operation (1 track per step)
// - Maximum speed: ~333 tracks/second (1 / 0.003)
// - Track density: 35 tracks (0-35), with half-track positions for fine positioning
// - GCR encoding: Group Coded Recording for data storage

// Hardware timing parameters for emulation accuracy:
const (
	// syncByte represents the synchronization marker byte (0xFF) used to detect
	// the start of a data field on the disk. The 1541 ROM searches for consecutive
	// 0xFF bytes to synchronize with the disk data stream.
	syncByte = 0xff

	// syncBits represents the number of consecutive sync bits required
	// before considering the head synchronized with the disk data stream.
	// Real hardware (74LS133 / Gate Array) triggers /SYNC after 10 consecutive
	// 1-bits (approximately 1.25 bytes). Since we work at byte granularity,
	// we count 8 bits per 0xFF byte and require 10 bits total.
	syncBits = 10

	// bitCellsPerByte is the number of bit cells per byte of the track (the bits
	// shifted by UD2/UD3 for one byte). The bit cell clock is QB of UF4 (74LS193), i.e.
	// 4 pulses of the encoder/decoder clock 16 MHz / (16-d) from UE7: one bit cell
	// = 3.25/3.50/3.75/4.00 µs and one byte = 26/28/30/32 µs for d = 3/2/1/0.
	bitCellsPerByte = 8

	// motorSpinUpDelay specifies the time in microseconds required for the
	// drive motor to reach operational speed after being activated.
	// The 1541 motor takes approximately 300ms to stabilize.
	motorSpinUpDelay = 300_000 // 300ms

	// headMinHalfStep represents the minimum half-track position (track 1, half-track 0).
	// Track 0 is not used on the 1541, so the head starts at half-track 2 (track 1).
	headMinHalfStep = 2

	// headMaxHalfStep represents the maximum half-track position (track 35, half-track 1).
	// The 1541 supports 35 tracks (0-35), with half-track positions up to 71.
	headMaxHalfStep = 71

	// Head movement timing parameters (in microseconds) for accurate seek simulation.
	// These values model the physical behavior of the stepper motor mechanism.

	// headBaseDamping is the base settling time applied to all head movements
	// to account for mechanical vibration after the motor stops.
	headBaseDamping = 1500

	// headBacklashDelay is additional delay when the head changes direction.
	// This models the mechanical backlash (play) in the stepper mechanism.
	headBacklashDelay = 1000

	// headInwardDelay is the base seek time for moving toward higher track numbers
	// (toward the center of the disk).
	headInwardDelay = 1300

	// headOutwardDelay is the base seek time for moving toward lower track numbers
	// (toward the edge of the disk). This is typically slower than inward movement.
	headOutwardDelay = 1700

	// headExtraSettlingPerStep adds additional settling time for each consecutive
	// step in the same direction. This models the increased inertia when moving
	// multiple tracks in sequence.
	headExtraSettlingPerStep = 500

	// headMaxDelay is the maximum allowed seek time, preventing excessive delays
	// even under extreme conditions (high vibration, many consecutive steps).
	headMaxDelay = 10000

	// headInwardPolarityDelay is additional delay when moving inward after
	// a direction change. This models the polarity reversal in the stepper motor.
	headInwardPolarityDelay = 900

	// headBackwardPolarityDelay is additional delay when moving outward after
	// a direction change. This models the polarity reversal in the stepper motor.
	headBackwardPolarityDelay = 600
)

type IMechanic interface {
	Reset()

	Setup() error

	InsertDisk(d disk.IDisk) error

	RemoveDisk() error

	SetWrite(w bool)

	EmulationRequired() bool

	Emulate()

	// BitCellClock receives one bit cell clock (rising edge of UF4 QB). Byte
	// timing of the read/write electronics derives from it.
	BitCellClock()

	ReadByte() uint8

	WriteByte(data uint8)

	SyncFound() bool

	// SetSyncOutput connects the SYNC line output (true = SYNC active, read mode
	// only): on the board it drives P̅L̅ of UE3 (74LS191) through !BLOCK SYNC.
	SetSyncOutput(out func(sync bool))

	// LatchByte latches the read shift register into the VIA2 Port A input latch
	// (on BYTE SYNC, CA1).
	LatchByte()

	// LoadWriteRegister loads VIA2 Port A into the write shift register UD3
	// (UF3B: UE3 count 7 and UF4 QA·QB).
	LoadWriteRegister()

	SetMotor(m bool)

	HasDisk() bool

	WriteProtectionState() uint8

	MoveHeadOut()

	MoveHeadIn()
}
