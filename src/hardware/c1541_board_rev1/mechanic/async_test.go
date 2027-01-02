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

	// Motor at speed: Emulate performs head move (seek) and vibration decay
	for a.motor.SpinUp() {
	}
	a.head.vibrationFactor = 2.0
	a.head.currentPos = headMinHalfStep
	a.headPosRequired = headMinHalfStep + 1
	a.Emulate()
	if a.head.currentPos != headMinHalfStep+1 {
		t.Errorf("after Emulate with motor at speed: head.currentPos = %d, want %d", a.head.currentPos, headMinHalfStep+1)
	}
	if a.head.vibrationFactor >= 2.0 {
		t.Errorf("vibrationFactor = %f after Emulate, want < 2.0 (decay)", a.head.vibrationFactor)
	}
}

func TestAsyncBitCellClock(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = []byte{0x11, 0x22, 0x33, 0x44}
	d.usable = true
	a.InsertDisk(d)

	// Motor off: no rotation
	a.SetMotor(false)
	a.bitCells = 0
	for i := 0; i < bitCellsPerByte; i++ {
		a.BitCellClock()
	}
	if d.rotateCalls != 0 {
		t.Errorf("rotateCalls = %d with motor off, want 0", d.rotateCalls)
	}

	// Motor spinning up: no rotation
	a.SetMotor(true)
	for i := 0; i < bitCellsPerByte; i++ {
		a.BitCellClock()
	}
	if d.rotateCalls != 0 {
		t.Errorf("rotateCalls = %d while spinning up, want 0", d.rotateCalls)
	}

	// Motor at speed: one byte per bitCellsPerByte cells
	for a.motor.SpinUp() {
	}
	a.bitCells = 0
	for i := 0; i < bitCellsPerByte; i++ {
		a.BitCellClock()
	}
	if d.rotateCalls != 1 {
		t.Errorf("rotateCalls = %d after %d bit cells, want 1", d.rotateCalls, bitCellsPerByte)
	}
	// NOTE: ByteTime does not advance the read cursor via Next(): it only
	// resets readLoaded. The byte under the head is loaded lazily by Read()
	// inside DataBit(), and the cursor advances via Rotate(). So no reads
	// are expected from the clock alone.
	if a.bitCells != 0 {
		t.Errorf("bitCells = %d after a full byte, want 0", a.bitCells)
	}

	// Another full byte
	for i := 0; i < bitCellsPerByte; i++ {
		a.BitCellClock()
	}
	if d.rotateCalls != 2 {
		t.Errorf("rotateCalls = %d after two bytes, want 2", d.rotateCalls)
	}

	// Partial byte: fewer than bitCellsPerByte cells, no rotation
	a.bitCells = 0
	for i := 0; i < bitCellsPerByte-1; i++ {
		a.BitCellClock()
	}
	if d.rotateCalls != 2 {
		t.Errorf("rotateCalls = %d after partial byte, want 2", d.rotateCalls)
	}
	if a.bitCells != bitCellsPerByte-1 {
		t.Errorf("bitCells = %d, want %d", a.bitCells, bitCellsPerByte-1)
	}
}

func TestAsyncWriteProtected(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 10)
	a.InsertDisk(d)

	// The write-protect tab is sensed and reported to the CPU through VIA2
	// Port B bit 4 (inverting buffer): 0x10 when protected, 0 when not.
	d.wp = true
	if s := a.WriteProtectionState(); s != 0x10 {
		t.Errorf("WriteProtectionState() = 0x%02x on write-protected disk, want 0x10", s)
	}
	d.wp = false
	if s := a.WriteProtectionState(); s != 0 {
		t.Errorf("WriteProtectionState() = 0x%02x on writable disk, want 0", s)
	}

	// Write path: the CPU store reaches Port A (PRA), UF3B loads it into the
	// write shift register UD3 and the byte reaches the disk at byte time.
	// Note: write protection is report-only at this level — on the real board
	// the drive firmware refuses write commands on protected media; the
	// hardware path itself is not gated by the photocell.
	a.SetWrite(true)
	a.WriteByte(0x55)
	a.LoadWriteRegister()
	a.SetMotor(true)
	for a.motor.SpinUp() {
	}
	a.bitCells = 0
	for i := 0; i < bitCellsPerByte; i++ {
		a.BitCellClock()
	}
	if d.writeCalls != 1 {
		t.Errorf("disk.Write() calls = %d after byte time, want 1", d.writeCalls)
	}
	if d.data[0] != 0x55 {
		t.Errorf("byte written at byte time = 0x%02x, want 0x55", d.data[0])
	}
}

// TestAsyncSeekDuringSpinUp verifies that head stepper movement executes concurrently
// with the 300 ms spindle motor spin-up (as relied upon by 1541 DOS / JiffyDOS jobs
// after the motor turns off during interactive trainer/menu screens, e.g. Turrican 3).
func TestAsyncSeekDuringSpinUp(t *testing.T) {
	a := NewAsync(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 100)
	a.InsertDisk(d)

	// Start with motor off at Track 6 (half-track 12), then activate motor (300 ms spin-up)
	// and step 54 half-steps inward to Track 33 (half-track 66) every 4.5 ms during spin-up.
	a.head.currentPos = 12
	a.headPosRequired = 12
	a.SetMotor(true)

	for step := 0; step < 54; step++ {
		a.MoveHeadIn()
		for tick := 0; tick < 4500; tick++ {
			a.Emulate()
		}
	}

	if a.head.currentPos != 66 {
		t.Fatalf("head.currentPos after seek during spin-up = %d, want 66 (Track 33.0)", a.head.currentPos)
	}
}
