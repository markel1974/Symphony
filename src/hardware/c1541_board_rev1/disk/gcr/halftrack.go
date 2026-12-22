package gcr

import "math/rand"

// headTrack is what the head sees at a given half-track position: either a
// physical track (even half-track) or the space between two tracks (odd
// half-track). Disk drives the head through this interface.
type headTrack interface {
	Cursor() uint32
	Len() int
	Enter(oldCursor, oldLen uint32)
	Leave()
	Advance()
	Read() uint8
	Next() uint8
	Write(data uint8)
	Sectors() uint8
	Index() uint8
}

// betweenTrack models the head positioned exactly between two physical tracks
// (odd half-track N-1/2, between track N-1 = lower and track N = upper).
//
// HARDWARE BEHAVIOR:
// The head gap covers half of each adjacent track and picks up both signals at
// about half amplitude. Where the two tracks have the same flux state the bit is
// read reliably; where only one of them has a flux transition the half-amplitude
// pulse may or may not trigger the read amplifier. The result is a stream that is
// almost always undecodable, with an occasional intact header from either track.
// On a correctly aligned drive the readability between tracks should be close to 0.
//
// Model:
//   - no buffer of its own: every read is computed live from the two adjacent
//     tracks at the same angular position (scaled when the tracks belong to
//     different speed zones), so writes on a track are immediately visible here;
//   - per bit: equal bits are read as they are, different bits are read as random;
//   - a missing/unformatted track contributes "no flux" (0 bits).
//
// Writing with the head between tracks (used only by copy protections) is
// approximated by writing on the lower track (the upper one if the lower track
// does not exist). A full model belongs to the bit-level disk (Action 0).
type betweenTrack struct {
	lower  *Track // track N-1 (may be invalid/empty, e.g. track 0)
	upper  *Track // track N (nil beyond the last track)
	cursor uint32
	rng    *rand.Rand
}

// newBetweenTrack creates the view of the space between lower and upper.
func newBetweenTrack(lower, upper *Track, rng *rand.Rand) *betweenTrack {
	return &betweenTrack{lower: lower, upper: upper, rng: rng}
}

// ref returns the track that defines the length, timing and sector count of this
// position: the lower track if it carries data, otherwise the upper one.
func (b *betweenTrack) ref() *Track {
	if b.lower != nil && b.lower.Valid() && b.lower.Len() > 0 {
		return b.lower
	}
	if b.upper != nil && b.upper.Len() > 0 {
		return b.upper
	}
	if b.lower != nil && b.lower.Valid() {
		return b.lower
	}
	if b.upper != nil {
		return b.upper
	}
	return b.lower
}

// writeTarget returns the track written when the head is between tracks.
func (b *betweenTrack) writeTarget() *Track {
	if b.lower != nil && b.lower.Valid() {
		return b.lower
	}
	return b.upper
}

// Len returns the number of byte positions per revolution at this position.
func (b *betweenTrack) Len() int {
	if r := b.ref(); r != nil {
		return r.Len()
	}
	return 0
}

// Cursor returns the angular position in bytes of the reference track.
func (b *betweenTrack) Cursor() uint32 {
	return b.cursor
}

// Index returns the track index used for timing (bytes per revolution).
func (b *betweenTrack) Index() uint8 {
	if r := b.ref(); r != nil {
		return r.Index()
	}
	return 0
}

// Sectors returns the sector count of the reference track.
func (b *betweenTrack) Sectors() uint8 {
	if r := b.ref(); r != nil {
		return r.Sectors()
	}
	return 0
}

// Enter preserves the angular phase when the head arrives here (see Track.Enter).
func (b *betweenTrack) Enter(oldCursor, oldLen uint32) {
	b.cursor = scalePos(oldCursor, oldLen, uint32(b.Len()))
}

// Leave is a no-op (interface compatibility with Track).
func (b *betweenTrack) Leave() {}

// Advance moves the angular position by one byte, wrapping at the end.
func (b *betweenTrack) Advance() {
	n := uint32(b.Len())
	if n == 0 {
		b.cursor = 0
		return
	}
	b.cursor++
	if b.cursor >= n {
		b.cursor = 0
	}
}

// byteAt returns the byte of track t at the angular position pos/n
// (0 = no flux if the track has no data).
func byteAt(t *Track, pos, n uint32) uint8 {
	if t == nil || t.Len() == 0 || n == 0 {
		return 0
	}
	idx := scalePos(pos, n, uint32(t.Len()))
	return t.data[idx]
}

// mix combines the two adjacent tracks at angular position pos.
func (b *betweenTrack) mix(pos uint32) uint8 {
	n := uint32(b.Len())
	if n == 0 {
		return 0
	}
	lo := byteAt(b.lower, pos, n)
	up := byteAt(b.upper, pos, n)
	diff := lo ^ up
	if diff == 0 {
		return lo
	}
	return (lo & up) | (uint8(b.rng.Intn(256)) & diff)
}

// Read returns the byte seen by the head at the current position.
func (b *betweenTrack) Read() uint8 {
	return b.mix(b.cursor)
}

// Next returns the byte seen at the next position, without advancing.
func (b *betweenTrack) Next() uint8 {
	n := uint32(b.Len())
	if n == 0 {
		return 0
	}
	return b.mix((b.cursor + 1) % n)
}

// Write writes on the lower track (approximation, see type comment) at the
// same angular position.
func (b *betweenTrack) Write(data uint8) {
	t := b.writeTarget()
	if t == nil {
		return
	}
	if t.Len() == 0 {
		t.allocate()
	}
	n := uint32(b.Len())
	if t.Len() == 0 || n == 0 {
		return
	}
	t.data[scalePos(b.cursor, n, uint32(t.Len()))] = data
}

// scalePos maps position pos on a revolution of oldLen bytes to the same angle
// on a revolution of newLen bytes (rounded, wrapping 2pi to 0).
func scalePos(pos, oldLen, newLen uint32) uint32 {
	if oldLen == 0 || newLen == 0 {
		return 0
	}
	if oldLen == newLen {
		return pos % newLen
	}
	p := (uint64(pos)*uint64(newLen) + uint64(oldLen)/2) / uint64(oldLen)
	if p >= uint64(newLen) {
		p = 0
	}
	return uint32(p)
}
