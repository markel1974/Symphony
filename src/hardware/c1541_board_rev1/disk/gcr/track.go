package gcr

import (
	"bytes"
	"math/rand"
)

// Track represents a data structure for managing a disk's track with its associated data and state.
type Track struct {
	trackIdx uint8
	valid    bool
	readable bool
	overlap  bool
	data     []uint8
	sectors  uint8
	cursor   uint32
	skew     uint32 // angular position (byte index) where sector 0 starts, see Load
	rng      *rand.Rand
}

// NewTrack initializes a new Track with the specified track index, sectors, and overlap settings, allocating its data buffer.
func NewTrack(trackIdx uint8, valid bool, sectors uint8, readable bool, overlap bool) *Track {
	t := &Track{
		trackIdx: trackIdx,
		valid:    valid,
		sectors:  sectors,
		readable: readable,
		overlap:  overlap,
		data:     nil,
		cursor:   0,
		rng:      rand.New(rand.NewSource(int64(trackIdx))),
	}
	return t
}

// Valid checks whether the track is in a valid state and returns true if valid, otherwise false.
func (t *Track) Valid() bool {
	return t.valid
}

// Readable checks if the track is in a readable state and returns true if it is, otherwise false.
func (t *Track) Readable() bool {
	return t.readable
}

// Index returns the index of the track as a uint8.
func (t *Track) Index() uint8 {
	return t.trackIdx
}

// Overlap returns true if the track overlaps with another track, otherwise false.
func (t *Track) Overlap() bool {
	return t.overlap
}

// Len returns the number of bytes stored in the track's data slice.
func (t *Track) Len() int {
	return len(t.data)
}

// Sectors returns the number of sectors in the track.
func (t *Track) Sectors() uint8 {
	return t.sectors
}

// Load builds the GCR track from a d64 image, with the same layout the 1541 ROM
// format routine produces on a real disk:
//   - sectors physically in order 0, 1, ..., n-1 (the ROM builds the headers with
//     SECT = 0..n-1 at $FC3F and writes them in sequence; interleave is a DOS
//     allocation rule, not a physical layout);
//   - after each data block an inter-sector gap of $55 computed as the ROM does
//     (see interSectorGap);
//   - the remainder of the track (tail gap) after the last sector, before sector 0;
//   - the whole track rotated by a per-track start angle (skew): the ROM formats
//     one track at a time and starts writing wherever the disk happens to be, so
//     on a real disk sector 0 of adjacent tracks is not angularly aligned. The
//     skew is pseudo-random but deterministic (seeded by the track number).
//
// diskImage is the whole d64; headerLen the image header size; id1/id2 the disk ID;
// trackOffset the index of the first sector of this track in the image.
func (t *Track) Load(diskImage []byte, headerLen uint8, id1 uint8, id2 uint8, trackOffset uint16) error {
	numSectors, _, totalTrackBytes := getTrackInfo(t.trackIdx)
	if numSectors == 0 {
		return nil
	}
	gap := createGap(interSectorGap(numSectors, totalTrackBytes))

	var trackBuffer bytes.Buffer
	trackBuffer.Grow(totalTrackBytes)
	for sectorIdx := uint8(0); sectorIdx < numSectors; sectorIdx++ {
		sectorData, err := rawSector(diskImage, headerLen, trackOffset, sectorIdx)
		if err != nil {
			sectorData = [blockBytesLen]uint8{}
		}
		gcrBlock := sector2gcr(sectorData, id1, id2, t.trackIdx, sectorIdx)
		trackBuffer.Write(gcrBlock[:])
		trackBuffer.Write(gap)
	}
	if tail := totalTrackBytes - trackBuffer.Len(); tail > 0 {
		trackBuffer.Write(createGap(tail))
	}
	layout := trackBuffer.Bytes()
	t.skew = uint32(t.rng.Intn(len(layout)))
	t.data = make([]uint8, len(layout))
	copy(t.data[t.skew:], layout)
	copy(t.data, layout[len(layout)-int(t.skew):])
	return nil
}

// Cursor returns the current cursor position of the track as an unsigned 32-bit integer.
func (t *Track) Cursor() uint32 {
	return t.cursor
}

// Enter rescales the cursor position so that the angular phase is preserved when
// switching between tracks of different byte lengths (different speed zones).
// oldCursor is the cursor position in the previous track, oldLen its data length.
// The new cursor is oldCursor/oldLen * newLen, rounded to the nearest byte. If
// rounding reaches the end of the track (pos == len(data)), the cursor wraps to 0
// because angle 2pi coincides with 0. On an empty track the cursor is forced to 0.
func (t *Track) Enter(oldCursor, oldLen uint32) {
	t.cursor = scalePos(oldCursor, oldLen, uint32(len(t.data)))
}

// Leave is a no-op placeholder. Historically the track kept a write counter that
// was reset on leave; that field no longer exists, so this method is retained only
// for interface compatibility with the older implementation.
func (t *Track) Leave() {
}

// Advance increments the cursor position within the track and wraps around to the
// start if the end is reached. On an empty track the cursor stays at 0.
func (t *Track) Advance() {
	if len(t.data) == 0 {
		t.cursor = 0
		return
	}
	t.cursor++
	if t.cursor >= uint32(len(t.data)) {
		t.cursor = 0
	}
}

// Read retrieves the byte at the current cursor position in the track's data buffer.
// Returns 0 if the track has no data (empty/unloaded track).
func (t *Track) Read() uint8 {
	if len(t.data) == 0 {
		return 0
	}
	return t.data[t.cursor]
}

// Next retrieves the value at the position immediately following the current cursor
// without advancing the cursor. Returns 0 if the track has no data.
func (t *Track) Next() uint8 {
	if len(t.data) == 0 {
		return 0
	}
	cursor := t.cursor + 1
	if cursor >= uint32(len(t.data)) {
		cursor = 0
	}
	return t.data[cursor]
}

// Write writes the specified byte of data to the current cursor position in the track.
//
// On a fresh (never-loaded) track the data buffer is empty and there is nothing
// to overwrite. Such a track is lazily materialised to its full physical length
// (in GCR bytes, per the sector geometry) filled with $00 — the "no flux
// transitions" blank state of a real formatted disk. This is what allows the
// 1541 ROM's hardware formatting routine to write headers and data onto a blank
// disk: the bytes land in the freshly allocated buffer instead of being discarded.
//
// Write does NOT advance the cursor: disk rotation is driven exclusively by the
// motor (Disk.Rotate → Track.Advance), exactly once per byte time, in both read
// and write mode. Advancing here too would place written bytes on alternate
// positions.
func (t *Track) Write(data uint8) {
	if len(t.data) == 0 {
		t.allocate()
	}
	if len(t.data) == 0 {
		// Nothing to write into (invalid track / unknown geometry).
		return
	}
	t.data[t.cursor] = data
}

// WriteWithDensity writes data at the current cursor position using the active UE7
// hardware density d (0..3), resizing the track buffer to match one 200,000 µs
// (300.0 RPM) revolution at that density if the track was unformatted or formatted
// at a different zone density.
func (t *Track) WriteWithDensity(data uint8, d uint8) {
	if !t.valid {
		return
	}
	wantSize := getTrackSizeForDensity(d)
	if wantSize <= 0 {
		return
	}
	if len(t.data) != wantSize {
		oldLen := uint32(len(t.data))
		oldBuf := t.data
		t.data = make([]uint8, wantSize)
		if oldLen > 0 {
			for i := range t.data {
				src := (uint64(i) * uint64(oldLen)) / uint64(wantSize)
				t.data[i] = oldBuf[src]
			}
			t.cursor = scalePos(t.cursor, oldLen, uint32(wantSize))
		} else {
			t.cursor = 0
		}
	}
	t.data[t.cursor] = data
}

// allocate materialises the track's data buffer to its full physical length
// (in GCR bytes) filled with $00. It is a no-op for invalid tracks (track 0),
// which physically carry no data, and for tracks with no known geometry.
func (t *Track) allocate() {
	if !t.valid {
		return
	}
	_, _, size := getTrackInfo(t.trackIdx)
	if size <= 0 {
		return
	}
	t.data = make([]uint8, size)
}
