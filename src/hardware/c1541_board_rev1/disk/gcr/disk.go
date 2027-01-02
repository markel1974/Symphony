package gcr

import (
	"fmt"
	"log"
	"math/rand"
)

// ITrack is what the head sees at a given half-track position: either a
// physical track (even half-track) or the space between two tracks (odd
// half-track). Disk drives the head through this interface.
type ITrack interface {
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

// Disk represents a storage medium comprising multiple tracks that can store and manage data.
// It maintains the current track and indicates whether the disk is usable.
//
// tracks holds the physical tracks (index = track number, 0 = unused). The head
// positions are half-tracks: even half-tracks are physical tracks, odd half-tracks
// are the space between two tracks (betweenTrack), computed live from the two
// neighbours instead of being stored.

//https://www.pagetable.com/?p=1070

type Disk struct {
	tracks       []*Track
	halfTracks   []ITrack
	currentTrack ITrack
	usable       bool
	wp           bool
	writeDensity uint8
	hasDensity   bool
}

// NewDisk initializes a new Disk instance with tracks and sets it as usable with the start track as the current track.
func NewDisk(wp bool) *Disk {
	halfTrackStart := getHalfTrackStart()
	halfTrackCount := getHalfTrackCount()
	g := &Disk{
		wp:         wp,
		tracks:     make([]*Track, halfTrackCount/2),
		halfTracks: make([]ITrack, halfTrackCount),
		usable:     true,
	}
	for idx := range g.tracks {
		trackIdx := uint8(idx)
		valid := trackIdx*2 >= halfTrackStart
		g.tracks[idx] = NewTrack(trackIdx, valid, getTrackSectors(trackIdx), valid, false)
	}
	// Read noise between tracks: random, but deterministic per disk instance.
	rng := rand.New(rand.NewSource(1541))
	for idx := range g.halfTracks {
		trackIdx := idx >> 1
		if idx&1 == 0 {
			g.halfTracks[idx] = g.tracks[trackIdx]
			continue
		}
		var upper *Track
		if trackIdx+1 < len(g.tracks) {
			upper = g.tracks[trackIdx+1]
		}
		g.halfTracks[idx] = NewBetweenTrack(g.tracks[trackIdx], upper, rng)
	}
	g.currentTrack = g.halfTracks[halfTrackStart]
	return g
}

func (e *Disk) WriteProtected() bool {
	return e.wp
}

// Load initializes the Disk by reading from the provided image data and loading each track with its sectors and metadata.
func (g *Disk) Load(image []byte) error {
	const bamTrackIdx = 18
	const bamSectorIdx = 0
	if uint(len(image)) < getImageSize() {
		return fmt.Errorf("invalid disk data length")
	}
	hLen := uint8(0)
	if (image[0] == 0x43) && (image[1] == 0x1) && (image[2] == 0x41) && (image[3] == 0x64) {
		hLen = 64
	}
	// Disk ID fallback used only when the BAM cannot be read (corrupt/truncated image).
	// Deterministic values in the full 0..254 range, so that loading the same image
	// always yields the same result. Real images get id1/id2 from the BAM below.
	id1 := uint8(0x00)
	id2 := uint8(0x00)
	if bam, err := rawSector(image, hLen, getTrackOffset(bamTrackIdx), bamSectorIdx); err == nil {
		id1 = bam[162]
		id2 = bam[163]
	}
	for _, track := range g.tracks {
		if !track.Valid() {
			continue
		}
		trIdx := track.Index()
		trOffset := getTrackOffset(trIdx)
		trEndBytes := (int(trOffset)+int(getTrackSectors(trIdx)))*blockBytesLen + int(hLen)
		if trIdx > standardMaxTrack && trEndBytes > len(image) {
			// Standard 35-track image: physical tracks 36-42 exist as unformatted blank media ($00 = no flux).
			track.allocate()
			continue
		}
		if err := track.Load(image, hLen, id1, id2, trOffset); err != nil {
			return err
		}
	}
	g.currentTrack = g.halfTracks[getHalfTrackStart()]
	return nil
}

// Usable returns the usability status of the disk. A disk is marked usable at
// construction and remains usable as long as Load() succeeds; Load() failure
// (e.g. invalid image length) prevents the disk from being handed back to the
// caller by the factory, so in practice usable is always true for returned disks.
func (g *Disk) Usable() bool {
	return g.usable
}

// SetHeadHalfTrack moves the disk head to the specified half-track position and
// reports whether the position is valid. The index is expressed in half-steps
// (two per physical track). Out-of-range indices (>= number of half-tracks) are
// rejected: it logs an error and returns false, leaving the head unchanged.
func (g *Disk) SetHeadHalfTrack(halfTrack uint8) bool {
	if halfTrack >= uint8(len(g.halfTracks)) {
		log.Printf("invalid half track: %d", halfTrack)
		return false
	}
	//Simulate all track rotation. The cursor phase is preserved across tracks of
	//different byte lengths (speed zones) so the angular position is continuous.
	oldCursor := g.currentTrack.Cursor()
	oldLen := uint32(g.currentTrack.Len())
	g.currentTrack.Leave()
	g.currentTrack = g.halfTracks[halfTrack]
	g.currentTrack.Enter(oldCursor, oldLen)
	return true
}

// TrackLen returns the length of the current track's data in bytes.
func (g *Disk) TrackLen() int {
	return g.currentTrack.Len()
}

// MicroSecPerByte returns the number of microseconds required to process a single byte for the current track.
func (g *Disk) MicroSecPerByte() int {
	return getMicroSecPerByte(g.currentTrack.Index())
}

// TrackSectors returns the number of sectors in the current track of the disk.
func (g *Disk) TrackSectors() uint8 {
	return g.currentTrack.Sectors()
}

// Rotate advances the cursor of the current track to the next position, simulating the rotation of the disk.
func (g *Disk) Rotate() {
	g.currentTrack.Advance()
}

// Read returns the current byte at the cursor position of the current track.
func (g *Disk) Read() uint8 {
	return g.currentTrack.Read()
}

// Next retrieves the value at the next position of the current track's cursor without advancing it.
func (g *Disk) Next() uint8 {
	return g.currentTrack.Next()
}

// SetWriteDensity records the active UE7 hardware density (0..3 from VIA2 PB5-PB6)
// so writing onto an unformatted or differently-zoned track sizes one 300-RPM revolution accurately.
func (g *Disk) SetWriteDensity(d uint8) {
	g.writeDensity = d & 0x03
	g.hasDensity = true
}

// Write writes the specified byte of data to the current position in the current track of the disk.
func (g *Disk) Write(data uint8) {
	if g.hasDensity {
		if tr, ok := g.currentTrack.(*Track); ok {
			tr.WriteWithDensity(data, g.writeDensity)
			return
		}
	}
	g.currentTrack.Write(data)
}
