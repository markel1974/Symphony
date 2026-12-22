package gcr

import "testing"

// TestTrackSkewDeterministicAndNotAligned verifies that each track gets a
// deterministic start angle and that adjacent tracks are not aligned.
func TestTrackSkewDeterministicAndNotAligned(t *testing.T) {
	img := testImage()
	skews := map[uint8]uint32{}
	for tr := uint8(1); tr <= 35; tr++ {
		a := NewTrack(tr, true, getTrackSectors(tr), true, false)
		b := NewTrack(tr, true, getTrackSectors(tr), true, false)
		_ = a.Load(img, 0, 0x41, 0x42, getTrackOffset(tr))
		_ = b.Load(img, 0, 0x41, 0x42, getTrackOffset(tr))
		if a.skew != b.skew {
			t.Fatalf("track %d: skew not deterministic (%d vs %d)", tr, a.skew, b.skew)
		}
		skews[tr] = a.skew
	}
	aligned := 0
	for tr := uint8(2); tr <= 35; tr++ {
		if skews[tr] == skews[tr-1] {
			aligned++
		}
	}
	if aligned > 1 {
		t.Errorf("%d adjacent track pairs share the same start angle", aligned)
	}
}

// TestBetweenTrackEqualNeighbours: when both tracks hold the same bits at the
// same angle there is no conflict and the head reads them exactly.
func TestBetweenTrackEqualNeighbours(t *testing.T) {
	d := NewDisk(false)
	for _, ht := range []uint8{2, 4} { // tracks 1 and 2
		d.SetHeadHalfTrack(ht)
		for i := 0; i < 16; i++ {
			d.Write(uint8(0xA0 + i))
			d.Rotate()
		}
	}
	d.SetHeadHalfTrack(3) // between track 1 and 2
	bt := d.currentTrack.(*betweenTrack)
	bt.cursor = 0
	for i := 0; i < 16; i++ {
		if got := d.Read(); got != uint8(0xA0+i) {
			t.Fatalf("byte %d = %#x, want %#x", i, got, 0xA0+i)
		}
		d.Rotate()
	}
}

// TestBetweenTrackConflictingBits: agreeing bits are kept, conflicting bits are random.
func TestBetweenTrackConflictingBits(t *testing.T) {
	d := NewDisk(false)
	d.SetHeadHalfTrack(2)
	d.Write(0xF0) // track 1
	d.SetHeadHalfTrack(4)
	d.currentTrack.(*Track).cursor = 0
	d.Write(0x3C) // track 2: agree on bits 0x30 (1) and 0x03 (0); conflict on 0xCC
	d.SetHeadHalfTrack(3)
	bt := d.currentTrack.(*betweenTrack)
	seen := map[uint8]bool{}
	for i := 0; i < 400; i++ {
		bt.cursor = 0
		v := d.Read()
		if v&0x30 != 0x30 || v&0x03 != 0 {
			t.Fatalf("read %#x: agreeing bits not preserved", v)
		}
		seen[v&0xCC] = true
	}
	if len(seen) < 8 {
		t.Errorf("conflicting bits look deterministic: %d distinct patterns", len(seen))
	}
}

// TestBetweenTrackSeesWrites: writes on a track are immediately visible from
// the adjacent half-track (no stored copy).
func TestBetweenTrackSeesWrites(t *testing.T) {
	d := NewDisk(false)
	d.SetHeadHalfTrack(2)
	d.Write(0x5A)
	d.SetHeadHalfTrack(4)
	d.currentTrack.(*Track).cursor = 0
	d.Write(0x5A)
	d.SetHeadHalfTrack(3)
	d.currentTrack.(*betweenTrack).cursor = 0
	if got := d.Read(); got != 0x5A {
		t.Fatalf("between read = %#x, want 0x5a after writing both neighbours", got)
	}
}

// TestBetweenTrackWriteGoesToLowerTrack: writing between tracks lands on the lower track.
func TestBetweenTrackWriteGoesToLowerTrack(t *testing.T) {
	d := NewDisk(false)
	d.SetHeadHalfTrack(5) // between track 2 and 3
	d.currentTrack.(*betweenTrack).cursor = 0
	d.Write(0x77)
	if d.tracks[2].Len() == 0 || d.tracks[2].data[0] != 0x77 {
		t.Fatal("write between tracks 2 and 3 did not land on track 2")
	}
	if d.tracks[3].Len() != 0 {
		t.Error("track 3 must not be touched")
	}
}

// TestBetweenTrackEdges: half-track 1 (track 0 is not a data track) and the last
// half-track (no upper track) must work and use the existing track for timing.
func TestBetweenTrackEdges(t *testing.T) {
	d := NewDisk(false)
	if err := d.Load(testImage()); err != nil {
		t.Fatal(err)
	}
	d.SetHeadHalfTrack(1)
	if d.TrackLen() != realTrackSizeBytesZone3 || d.MicroSecPerByte() != getMicroSecPerByte(1) {
		t.Errorf("half-track 1: len %d µs/byte %d, want track 1 values", d.TrackLen(), d.MicroSecPerByte())
	}
	last := getHalfTrackCount() - 1
	d.SetHeadHalfTrack(last)
	if d.TrackLen() != realTrackSizeBytesZone0 {
		t.Errorf("last half-track: len %d, want %d", d.TrackLen(), realTrackSizeBytesZone0)
	}
	for i := 0; i < 3*realTrackSizeBytesZone0; i++ {
		_ = d.Read()
		d.Rotate()
	}
}

// countValidHeaders reads one revolution from the current head position and
// counts the headers that decode correctly (ID $08, valid checksum, disk ID)
// for track `track` (lower) and track+1 (upper).
func countValidHeaders(d *Disk, id1, id2, track uint8) (lower, upper int) {
	n := d.TrackLen()
	buf := make([]byte, n+16)
	for i := range buf {
		buf[i] = d.Read()
		d.Rotate()
	}
	// Headers starting within one revolution only (the extra bytes just let a
	// header that straddles the wrap point be decoded once).
	for i := 1; i <= n && i+10 <= len(buf); i++ {
		if buf[i-1] != syncMarker || buf[i] == syncMarker {
			continue
		}
		h := decode5(buf[i:])
		h2 := decode5(buf[i+5:])
		if h[0] != 0x08 || h2 != [4]uint8{id2, id1, 0x0f, 0x0f} || h[1] != h[2]^h[3]^id1^id2 {
			continue
		}
		switch h[3] {
		case track:
			lower++
		case track + 1:
			upper++
		}
	}
	return lower, upper
}

// TestBetweenTrackReadabilityNearZero: on a loaded disk the head between two
// tracks must almost never decode a valid header (aligned drive => ~0%), while
// on the tracks themselves every header is decoded.
func TestBetweenTrackReadabilityNearZero(t *testing.T) {
	const id1, id2 = 0x41, 0x42
	const revolutions = 4
	d := NewDisk(false)
	if err := d.Load(testImage()); err != nil {
		t.Fatal(err)
	}
	found, attempts := 0, 0
	for tr := uint8(1); tr < 35; tr++ {
		d.SetHeadHalfTrack(tr * 2)
		if on, _ := countValidHeaders(d, id1, id2, tr); on != int(getTrackSectors(tr)) {
			t.Errorf("track %d: %d valid headers on track, want %d", tr, on, getTrackSectors(tr))
		}
		d.SetHeadHalfTrack(tr*2 + 1)
		for rev := 0; rev < revolutions; rev++ {
			lo, up := countValidHeaders(d, id1, id2, tr)
			found += lo + up
			attempts += int(getTrackSectors(tr)) + int(getTrackSectors(tr+1))
		}
	}
	pct := float64(found) * 100 / float64(attempts)
	t.Logf("between-track header readability: %.2f%% (%d/%d)", pct, found, attempts)
	if pct > 5 {
		t.Errorf("between-track readability %.2f%% too high for an aligned drive", pct)
	}
}
