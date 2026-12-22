package gcr

import "testing"

// TestInterSectorGapMatchesROM checks the ROM formula (capacity - n*358) / n
// against the values observed on real 1541-formatted disks (8-9 / 17-19 / 12-13 / 9-10).
func TestInterSectorGapMatchesROM(t *testing.T) {
	cases := []struct {
		track uint8
		gap   int
		tail  int
	}{
		{1, 8, 90}, {17, 8, 90},
		{18, 17, 91}, {24, 17, 91},
		{25, 12, 78}, {30, 12, 78},
		{31, 9, 76}, {35, 9, 76},
	}
	for _, c := range cases {
		n, _, size := getTrackInfo(c.track)
		gap := interSectorGap(n, size)
		if gap != c.gap {
			t.Errorf("track %d: gap = %d, want %d", c.track, gap, c.gap)
		}
		if gap < 4 {
			t.Errorf("track %d: gap %d < 4 would make the ROM abort the format", c.track, gap)
		}
		tail := size - int(n)*(gcrSectorLen+gap)
		if tail != c.tail {
			t.Errorf("track %d: tail = %d, want %d", c.track, tail, c.tail)
		}
	}
	if interSectorGap(0, 7692) != 0 {
		t.Error("interSectorGap with 0 sectors must be 0")
	}
}

// testImage builds a d64 image where each sector's bytes encode (track, sector).
func testImage() []byte {
	img := make([]byte, getImageSize())
	for tr := uint8(1); tr <= 35; tr++ {
		off := int(getTrackOffset(tr))
		for s := 0; s < int(getTrackSectors(tr)); s++ {
			base := (off + s) * blockBytesLen
			for i := 0; i < blockBytesLen; i++ {
				img[base+i] = uint8(int(tr)*7 + s*13 + i)
			}
		}
	}
	// BAM disk ID (track 18 sector 0, offsets 162/163).
	bam := int(getTrackOffset(18)) * blockBytesLen
	img[bam+162] = 0x41
	img[bam+163] = 0x42
	return img
}

func decode5(b []byte) [4]uint8 {
	var src [5]uint8
	copy(src[:], b)
	return conv5to4(src)
}

// TestTrackLoadLayout verifies the physical layout produced by Track.Load on every
// track: sectors in order 0..n-1, header contents, gaps, tail and data round trip.
func TestTrackLoadLayout(t *testing.T) {
	img := testImage()
	const id1, id2 = 0x41, 0x42
	for tr := uint8(1); tr <= 35; tr++ {
		track := NewTrack(tr, true, getTrackSectors(tr), true, false)
		if err := track.Load(img, 0, id1, id2, getTrackOffset(tr)); err != nil {
			t.Fatalf("track %d: Load: %v", tr, err)
		}
		n, _, size := getTrackInfo(tr)
		if track.Len() != size {
			t.Fatalf("track %d: len = %d, want %d", tr, track.Len(), size)
		}
		gap := interSectorGap(n, size)
		// Undo the per-track start angle: sector 0 starts at track.skew.
		d := make([]byte, 0, size)
		d = append(d, track.data[track.skew:]...)
		d = append(d, track.data[:track.skew]...)
		pos := 0
		for s := uint8(0); s < n; s++ {
			for i := 0; i < syncLen; i++ {
				if d[pos+i] != syncMarker {
					t.Fatalf("track %d sector %d: header sync byte %d = %#x", tr, s, i, d[pos+i])
				}
			}
			pos += syncLen
			h := decode5(d[pos:])
			if h[0] != 0x08 || h[2] != s || h[3] != tr || h[1] != s^tr^id1^id2 {
				t.Fatalf("track %d: header at sector slot %d = %#v, want $08,chk,%d,%d", tr, s, h, s, tr)
			}
			h2 := decode5(d[pos+5:])
			if h2 != [4]uint8{id2, id1, 0x0f, 0x0f} {
				t.Fatalf("track %d sector %d: header id part = %#v", tr, s, h2)
			}
			pos += headerLen
			for i := 0; i < gapHeaderLen; i++ {
				if d[pos+i] != gapByte {
					t.Fatalf("track %d sector %d: header gap byte %d = %#x", tr, s, i, d[pos+i])
				}
			}
			pos += gapHeaderLen
			for i := 0; i < syncLen; i++ {
				if d[pos+i] != syncMarker {
					t.Fatalf("track %d sector %d: data sync byte %d = %#x", tr, s, i, d[pos+i])
				}
			}
			pos += syncLen
			first := decode5(d[pos:])
			base := (int(getTrackOffset(tr)) + int(s)) * blockBytesLen
			if first[0] != 0x07 || first[1] != img[base] || first[2] != img[base+1] || first[3] != img[base+2] {
				t.Fatalf("track %d sector %d: data block start = %#v", tr, s, first)
			}
			pos += gcrDataLen
			for i := 0; i < gap; i++ {
				if d[pos+i] != gapByte {
					t.Fatalf("track %d sector %d: inter-sector gap byte %d = %#x", tr, s, i, d[pos+i])
				}
			}
			pos += gap
		}
		for i := pos; i < size; i++ {
			if d[i] != gapByte {
				t.Fatalf("track %d: tail byte %d = %#x, want $55", tr, i, d[i])
			}
		}
	}
}
