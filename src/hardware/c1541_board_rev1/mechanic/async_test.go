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
	// InsertDisk sets diskChanged=true AFTER Reset() so that consumers
	// (e.g. the VIA2 socket) see a disk-change event even though Reset()
	// itself clears the flag.
	if !a.diskChanged {
		t.Error("diskChanged = false after InsertDisk, want true (set after Reset)")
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

func TestAsyncDataBit(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = []byte{0xff, 0xff}
	_ = a.InsertDisk(d)
	if a.DataBit() {
		t.Error("DataBit() = true with motor off, want false (no flux)")
	}
	a.SetMotor(true)
	if a.DataBit() {
		t.Error("DataBit() = true while spinning up, want false")
	}
	for a.motor.SpinUp() {
	}
	if !a.DataBit() {
		t.Error("DataBit() = false at speed over 0xff, want true")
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
	a.InsertDisk(d)

	// Write-protected disk: bit 4 set, stable across calls.
	state := a.WriteProtectionState()
	if state != 0x10 {
		t.Errorf("WriteProtectionState() = 0x%02X, want 0x10 (protected)", state)
	}
	state = a.WriteProtectionState()
	if state != 0x10 {
		t.Errorf("second WriteProtectionState() = 0x%02X, want 0x10 (protected)", state)
	}

	// Not protected: 0, stable across calls.
	d.wp = false
	state = a.WriteProtectionState()
	if state != 0 {
		t.Errorf("WriteProtectionState() = 0x%02X, want 0x00 (not protected)", state)
	}
	state = a.WriteProtectionState()
	if state != 0 {
		t.Errorf("second WriteProtectionState() = 0x%02X, want 0x00 (not protected)", state)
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

}

func TestAsyncLoadWriteRegister(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	a.WriteByte(0x77)
	a.LoadWriteRegister()
	if a.head.ud3 != 0x77 {
		t.Errorf("ud3 = %#x after LoadWriteRegister, want 0x77", a.head.ud3)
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
