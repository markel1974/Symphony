package mechanic

import (
	"testing"
)

func TestNewAsync(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)

	if a.head == nil {
		t.Fatal("head is nil")
	}
	if a.motor == nil {
		t.Fatal("motor is nil")
	}
	if a.disk == nil {
		t.Fatal("disk is nil")
	}
	if a.empty == nil {
		t.Fatal("empty is nil")
	}
	if a.diskChanged {
		t.Error("diskChanged = true, want false")
	}
	if a.headPosRequired != headMinHalfStep {
		t.Errorf("headPosRequired = %d, want %d", a.headPosRequired, headMinHalfStep)
	}
}

func TestAsyncReset(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)

	// Modify state
	a.diskChanged = true
	a.headPosRequired = 50
	a.motor.active = true
	a.head.currentPos = 50

	a.Reset()

	if a.diskChanged {
		t.Error("after Reset diskChanged = true, want false")
	}
	if a.headPosRequired != headMinHalfStep {
		t.Errorf("after Reset headPosRequired = %d, want %d", a.headPosRequired, headMinHalfStep)
	}
	if a.motor.IsActive() {
		t.Error("after Reset motor should be inactive")
	}
	if a.head.currentPos != headMinHalfStep {
		t.Errorf("after Reset head.currentPos = %d, want %d", a.head.currentPos, headMinHalfStep)
	}
}

func TestAsyncInsertRemoveDisk(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.wp = true

	err := a.InsertDisk(d)
	if err != nil {
		t.Fatalf("InsertDisk() returned error: %v", err)
	}
	if a.disk != d {
		t.Error("disk not set correctly after InsertDisk")
	}
	// Note: InsertDisk sets diskChanged=true, then Reset() clears it.
	// diskChanged is only true between InsertDisk and the first WriteProtectionState call.
	if a.diskChanged {
		t.Error("diskChanged = true after InsertDisk, want false (Reset clears it)")
	}

	err = a.RemoveDisk()
	if err != nil {
		t.Fatalf("RemoveDisk() returned error: %v", err)
	}
	if a.disk != a.empty {
		t.Error("disk not set to empty after RemoveDisk")
	}
}

func TestAsyncHasDisk(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)

	// Initially has void disk which is not usable
	if a.HasDisk() {
		t.Error("HasDisk() = true with void disk, want false")
	}

	d := newStubDisk()
	d.usable = true
	a.InsertDisk(d)
	if !a.HasDisk() {
		t.Error("HasDisk() = false with usable disk, want true")
	}

	d2 := newStubDisk()
	d2.usable = false
	a.InsertDisk(d2)
	if a.HasDisk() {
		t.Error("HasDisk() = true with non-usable disk, want false")
	}
}

func TestAsyncSyncFound(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)

	// Motor off: SyncFound returns true
	a.motor.SetActive(false)
	if !a.SyncFound() {
		t.Error("SyncFound() = false with motor off, want true")
	}

	// Motor on, no sync yet
	a.motor.SetActive(true)
	a.head.syncBits = 0
	if a.SyncFound() {
		t.Error("SyncFound() = true with no sync, want false")
	}

	// Motor on, sync reached
	a.head.syncBits = syncBits
	if !a.SyncFound() {
		t.Error("SyncFound() = false with sync reached, want true")
	}
}

func TestAsyncMoveHead(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)

	// MoveHeadIn
	a.MoveHeadIn()
	if a.headPosRequired != headMinHalfStep+1 {
		t.Errorf("after MoveHeadIn headPosRequired = %d, want %d", a.headPosRequired, headMinHalfStep+1)
	}

	// MoveHeadOut
	a.MoveHeadOut()
	if a.headPosRequired != headMinHalfStep {
		t.Errorf("after MoveHeadOut headPosRequired = %d, want %d", a.headPosRequired, headMinHalfStep)
	}

	// Test bounds
	a.headPosRequired = headMaxHalfStep
	a.MoveHeadIn()
	if a.headPosRequired != headMaxHalfStep {
		t.Errorf("MoveHeadIn at max: headPosRequired = %d, want %d", a.headPosRequired, headMaxHalfStep)
	}

	a.headPosRequired = headMinHalfStep
	a.MoveHeadOut()
	if a.headPosRequired != headMinHalfStep {
		t.Errorf("MoveHeadOut at min: headPosRequired = %d, want %d", a.headPosRequired, headMinHalfStep)
	}
}

func TestAsyncWriteProtectionState(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.wp = true

	// InsertDisk calls Reset() which clears diskChanged, so the first call
	// after InsertDisk is actually the "subsequent calls" path (inverted).
	// To test the "first call after disk change" path, set diskChanged manually.
	a.InsertDisk(d)
	a.diskChanged = true
	state := a.WriteProtectionState()
	if state != 0x10 {
		t.Errorf("WriteProtectionState() = 0x%02X, want 0x10 (write protected, first call)", state)
	}

	// Second call: inverted logic (BUG?)
	state = a.WriteProtectionState()
	if state != 0 {
		t.Errorf("WriteProtectionState() = 0x%02X, want 0x00 (inverted on second call)", state)
	}
}

func TestAsyncSetWrite(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)

	a.SetWrite(true)
	if !a.head.writing {
		t.Error("head.writing = false after SetWrite(true), want true")
	}

	a.SetWrite(false)
	if a.head.writing {
		t.Error("head.writing = true after SetWrite(false), want false")
	}
}

func TestAsyncSetMotor(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)

	a.SetMotor(true)
	if !a.motor.IsActive() {
		t.Error("motor not active after SetMotor(true)")
	}

	a.SetMotor(false)
	if a.motor.IsActive() {
		t.Error("motor still active after SetMotor(false)")
	}
}

func TestAsyncEmulationRequired(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	if !a.EmulationRequired() {
		t.Error("EmulationRequired() = false, want true for Async")
	}
}

func TestAsyncInternal(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	if !a.Internal() {
		t.Error("Internal() = false, want true")
	}
}

func TestAsyncSetupConnect(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	if err := a.Setup(); err != nil {
		t.Errorf("Setup() returned error: %v", err)
	}
	if err := a.Connect(); err != nil {
		t.Errorf("Connect() returned error: %v", err)
	}
}

func TestAsyncReadWriteByte(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 100)
	a.InsertDisk(d)

	// Write mode
	a.SetWrite(true)
	a.WriteByte(0x42)
	if a.head.pra != 0x42 {
		t.Errorf("head.pra = %#x, want 0x42", a.head.pra)
	}

	// Read mode
	a.SetWrite(false)
	a.head.latch = 0x99
	v := a.ReadByte()
	if v != 0x99 {
		t.Errorf("ReadByte() = %d, want 0x99", v)
	}
}

func TestAsyncByteSyncPath(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	a.head.incoming = 0x42
	a.LatchByte()
	if a.ReadByte() != 0x42 {
		t.Errorf("ReadByte() = %#x after LatchByte, want 0x42", a.ReadByte())
	}
	a.WriteByte(0x77)
	a.LoadWriteRegister()
	if a.head.ud3 != 0x77 {
		t.Errorf("ud3 = %#x after LoadWriteRegister, want 0x77", a.head.ud3)
	}
	var got []bool
	a.SetSyncOutput(func(s bool) { got = append(got, s) })
	a.head.syncBits = 16
	a.head.updateSync()
	if len(got) != 1 || !got[0] {
		t.Errorf("sync output %v, want [true]", got)
	}
}

func TestAsyncEmulate(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 100)
	a.InsertDisk(d)

	// Motor off: Emulate should return early
	a.SetMotor(false)
	a.Emulate() // should not panic

	// Motor on but spinning up
	a.SetMotor(true)
	a.Emulate() // should not panic, motor still spinning up
}
