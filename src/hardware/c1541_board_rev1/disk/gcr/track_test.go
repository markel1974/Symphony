package gcr

import "testing"

// TestTrackWriteDoesNotAdvanceCursor verifies that Write stores the byte at the
// current position without moving the cursor (rotation belongs to the motor).
func TestTrackWriteDoesNotAdvanceCursor(t *testing.T) {
	tr := NewTrack(1, true, zone3Sectors, true, false)
	tr.Write(0xAA)
	if tr.Cursor() != 0 {
		t.Fatalf("cursor after Write = %d, want 0", tr.Cursor())
	}
	if got := tr.Read(); got != 0xAA {
		t.Fatalf("Read after Write = %#x, want 0xaa", got)
	}
}

// TestDiskWriteRotateIsContiguous emulates the write path of the drive
// (head writes, then motor rotates once per byte time) and checks that the
// written bytes land on consecutive positions with no holes.
func TestDiskWriteRotateIsContiguous(t *testing.T) {
	d := NewDisk(false)
	if !d.SetHeadHalfTrack(2) { // track 1
		t.Fatal("SetHeadHalfTrack(2) failed")
	}
	payload := []uint8{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x52, 0x54, 0xD5, 0x29, 0x4B}
	for _, b := range payload {
		d.Write(b)
		d.Rotate()
	}
	tr := d.currentTrack.(*Track)
	if tr.Len() != realTrackSizeBytesZone3 {
		t.Fatalf("track len = %d, want %d", tr.Len(), realTrackSizeBytesZone3)
	}
	if tr.Cursor() != uint32(len(payload)) {
		t.Fatalf("cursor = %d, want %d (one advance per byte)", tr.Cursor(), len(payload))
	}
	for i, b := range payload {
		if tr.data[i] != b {
			t.Fatalf("data[%d] = %#x, want %#x", i, tr.data[i], b)
		}
	}
	if tr.data[len(payload)] != 0x00 {
		t.Fatalf("data[%d] = %#x, want untouched 0x00", len(payload), tr.data[len(payload)])
	}
}

// TestTrackWriteWrapsWithRotation checks that writing a full revolution plus
// one byte wraps around and overwrites position 0.
func TestTrackWriteWrapsWithRotation(t *testing.T) {
	tr := NewTrack(35, true, zone0Sectors, true, false)
	tr.Write(0x11)
	tr.Advance()
	for i := 1; i < realTrackSizeBytesZone0; i++ {
		tr.Write(0x55)
		tr.Advance()
	}
	if tr.Cursor() != 0 {
		t.Fatalf("cursor after full revolution = %d, want 0", tr.Cursor())
	}
	if tr.Read() != 0x11 {
		t.Fatalf("data[0] = %#x, want 0x11", tr.Read())
	}
	tr.Write(0x22)
	if tr.Read() != 0x22 {
		t.Fatalf("data[0] after wrap write = %#x, want 0x22", tr.Read())
	}
}
