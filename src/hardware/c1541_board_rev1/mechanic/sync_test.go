package mechanic

import (
	"testing"
)

func TestSyncReset(t *testing.T) {
	s := NewSync(nil, nil, "TEST", 0)
	s.motor = true
	s.diskChanged = true
	s.writing = true
	s.headPos = 30

	s.Reset()

	if s.motor {
		t.Error("motor = true after Reset, want false")
	}
	if s.diskChanged {
		t.Error("diskChanged = true after Reset, want false")
	}
	if s.writing {
		t.Error("writing = true after Reset, want false")
	}
	if s.headPos != headMinHalfStep {
		t.Errorf("headPos = %d, want %d", s.headPos, headMinHalfStep)
	}
}

func TestSyncReadByte(t *testing.T) {
	s := NewSync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = []byte{0x01, 0x02, 0x03}
	s.InsertDisk(d)

	// ReadByte should read from the disk and rotate
	val := s.ReadByte()
	if val != 0x01 {
		t.Errorf("ReadByte() = 0x%02X, want 0x01", val)
	}
	if d.rotateCalls != 1 {
		t.Errorf("disk.Rotate() calls = %d, want 1", d.rotateCalls)
	}
}

func TestSyncWriteByte(t *testing.T) {
	s := NewSync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 10)
	s.InsertDisk(d)

	s.WriteByte(0xAB)

	if d.writeCalls != 1 {
		t.Errorf("disk.Write() calls = %d, want 1", d.writeCalls)
	}
	if d.rotateCalls != 1 {
		t.Errorf("disk.Rotate() calls = %d, want 1", d.rotateCalls)
	}
}

func TestSyncSyncFound(t *testing.T) {
	s := NewSync(nil, nil, "TEST", 0)
	d := newStubDisk()
	// SyncFound() peeks at pos+1 via Next(), so put sync byte at index 1
	d.data = []byte{0x00, syncByte}
	s.InsertDisk(d)

	// Motor off: no sync
	s.SetMotor(false)
	if s.SyncFound() {
		t.Error("SyncFound() = true with motor off, want false")
	}

	// Motor on, sync byte at Next() position
	s.SetMotor(true)
	if !s.SyncFound() {
		t.Error("SyncFound() = false with sync byte, want true")
	}

	// SyncFound should not advance the cursor
	d2 := newStubDisk()
	d2.data = []byte{0x00, 0x00}
	s.InsertDisk(d2)
	s.SetMotor(true) // Reset() in InsertDisk clears motor, re-enable it
	s.SyncFound()
	if d2.nextCalls == 0 {
		t.Error("disk.Next() not called")
	}
}

func TestSyncByteReady(t *testing.T) {
	s := NewSync(nil, nil, "TEST", 0)
	s.LoadWriteRegister() // no-ops in Sync mode
	if s.DataBit() {
		t.Error("DataBit() = true in Sync mode, want false")
	}
}

func TestSyncHasDisk(t *testing.T) {
	s := NewSync(nil, nil, "TEST", 0)
	if s.HasDisk() {
		t.Error("HasDisk() = true with void disk, want false")
	}

	d := newStubDisk()
	d.usable = true
	s.InsertDisk(d)
	if !s.HasDisk() {
		t.Error("HasDisk() = false with usable disk, want true")
	}
}

func TestSyncMoveHead(t *testing.T) {
	s := NewSync(nil, nil, "TEST", 0)
	d := newStubDisk()
	s.InsertDisk(d)

	start := s.headPos

	s.MoveHeadIn()
	if s.headPos != start+1 {
		t.Errorf("after MoveHeadIn: headPos = %d, want %d", s.headPos, start+1)
	}

	s.MoveHeadOut()
	if s.headPos != start {
		t.Errorf("after MoveHeadOut: headPos = %d, want %d", s.headPos, start)
	}

	// MoveHeadOut at minimum should not go below headMinHalfStep
	s.headPos = headMinHalfStep
	s.MoveHeadOut()
	if s.headPos != headMinHalfStep {
		t.Errorf("headPos = %d after MoveHeadOut at min, want %d", s.headPos, headMinHalfStep)
	}

	// MoveHeadIn at maximum should not exceed headMaxHalfStep
	s.headPos = headMaxHalfStep
	s.MoveHeadIn()
	if s.headPos != headMaxHalfStep {
		t.Errorf("headPos = %d after MoveHeadIn at max, want %d", s.headPos, headMaxHalfStep)
	}
}

func TestSyncEmulationRequired(t *testing.T) {
	s := NewSync(nil, nil, "TEST", 0)
	if s.EmulationRequired() {
		t.Error("EmulationRequired() = true, want false (Sync mode is immediate)")
	}
}

func TestSyncWriteProtectionState(t *testing.T) {
	s := NewSync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.wp = true
	s.InsertDisk(d)

	// Write-protected disk: bit 4 set, stable across calls.
	state := s.WriteProtectionState()
	if state != 0x10 {
		t.Errorf("WriteProtectionState() = 0x%02X, want 0x10 (protected)", state)
	}
	state = s.WriteProtectionState()
	if state != 0x10 {
		t.Errorf("second WriteProtectionState() = 0x%02X, want 0x10 (protected)", state)
	}

	// Not protected: 0, stable across calls.
	d.wp = false
	state = s.WriteProtectionState()
	if state != 0 {
		t.Errorf("WriteProtectionState() = 0x%02X, want 0x00 (not protected)", state)
	}
	state = s.WriteProtectionState()
	if state != 0 {
		t.Errorf("second WriteProtectionState() = 0x%02X, want 0x00 (not protected)", state)
	}
}
