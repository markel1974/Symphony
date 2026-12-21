package disk

// IDisk represents an interface for disk operations, allowing reading, writing,
// loading images, and managing track state.
//
// Implementations must tolerate an empty/blank disk: when a track carries no data
// (e.g. track 0, which holds 0 sectors on the real 1541), Read/Next return 0,
// Write is a no-op, and Rotate leaves the cursor at 0 rather than panicking.
//
// WriteProtected reports the write-protect state of the disk.
//
// Load initializes the disk by loading image data and setting up tracks and
// sectors. It returns an error if the image is too short or otherwise invalid;
// in that case the disk must not be considered usable.
//
// Read retrieves the current byte from the disk at the cursor position of the
// active track (0 on an empty track).
//
// Write writes a byte value to the current position on the active track of the
// disk (ignored on an empty track).
//
// Next retrieves the byte value at the next position without advancing the track
// cursor (0 on an empty track).
//
// SetHeadHalfTrack updates the disk head to a specified half-track position. The
// half-track index is expressed in half-steps (two per physical track). Passing an
// out-of-range index (>= the number of half-tracks) must be rejected: it returns
// false and leaves the current head position unchanged. Callers in the mechanic
// layer additionally clamp the requested position to a valid range, so out-of-range
// values are not normally reached in practice.
//
// TrackLen provides the length of the current track's data in bytes (0 on an empty
// track).
//
// TrackSectors returns the total number of sectors present in the current disk
// track (0 on an empty track, e.g. track 0).
//
// MicroSecPerByte calculates and returns the time required to process one byte on
// the current track in microseconds.
//
// Rotate simulates disk rotation by advancing the track's cursor to the next
// position; on an empty track the cursor stays at 0.
//
// Usable reports whether the disk is functional. Disks returned by the factory are
// always usable because a failed Load() prevents them from being handed back.
type IDisk interface {
	WriteProtected() bool

	Load(image []byte) error

	Read() uint8

	Write(uint8)

	Next() uint8

	SetHeadHalfTrack(uint8) bool

	TrackLen() int

	TrackSectors() uint8

	MicroSecPerByte() int

	Rotate()

	Usable() bool
}
