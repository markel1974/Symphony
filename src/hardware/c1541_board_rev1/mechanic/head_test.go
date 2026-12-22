package mechanic

import (
	"testing"

	"github.com/markel1974/symphony/src/hardware/c1541_board_rev1/disk"
)

// stubDisk is a minimal disk.IDisk implementation for testing.
type stubDisk struct {
	data        []byte
	pos         int
	headPos     uint8
	wp          bool
	usable      bool
	microSecPB  int
	rotateCalls int
	writeCalls  int
	nextCalls   int
	setTrackRet bool
}

func newStubDisk() *stubDisk {
	return &stubDisk{
		usable:      true,
		microSecPB:  32,
		setTrackRet: true,
	}
}

func (s *stubDisk) WriteProtected() bool    { return s.wp }
func (s *stubDisk) Load(image []byte) error { s.data = image; s.pos = 0; return nil }
func (s *stubDisk) Read() uint8             { return s.readAt(s.pos) }
func (s *stubDisk) TrackLen() int           { return len(s.data) }
func (s *stubDisk) TrackSectors() uint8     { return 0 }
func (s *stubDisk) MicroSecPerByte() int    { return s.microSecPB }
func (s *stubDisk) Usable() bool            { return s.usable }
func (s *stubDisk) SetHeadHalfTrack(pos uint8) bool {
	if s.setTrackRet {
		s.headPos = pos
	}
	return s.setTrackRet
}

func (s *stubDisk) Write(b uint8) {
	s.writeCalls++
	if s.pos >= 0 && s.pos < len(s.data) {
		s.data[s.pos] = b
	}
}

func (s *stubDisk) Next() uint8 {
	s.nextCalls++
	return s.readAt(s.pos + 1)
}

func (s *stubDisk) Rotate() {
	s.rotateCalls++
	s.pos = (s.pos + 1) % len(s.data)
}

func (s *stubDisk) readAt(i int) uint8 {
	if i < 0 || i >= len(s.data) {
		return 0
	}
	return s.data[i]
}

// Verify stubDisk implements disk.IDisk.
var _ disk.IDisk = (*stubDisk)(nil)

func TestNewHead(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)

	if head.defaultPos != headMinHalfStep {
		t.Errorf("defaultPos = %d, want %d", head.defaultPos, headMinHalfStep)
	}
	if head.currentPos != headMinHalfStep {
		t.Errorf("currentPos = %d, want %d", head.currentPos, headMinHalfStep)
	}
	if head.consecutiveSteps != 0 {
		t.Errorf("consecutiveSteps = %d, want 0", head.consecutiveSteps)
	}
	if head.seekTime != 0 {
		t.Errorf("seekTime = %d, want 0", head.seekTime)
	}
	if head.direction != directionNone {
		t.Errorf("direction = %d, want directionNone", head.direction)
	}
	if head.syncBits != 0 {
		t.Errorf("syncBits = %d, want 0", head.syncBits)
	}
	if head.dataWrite != notReady {
		t.Errorf("dataWrite = %d, want notReady", head.dataWrite)
	}
	if head.dataRead != notReady {
		t.Errorf("dataRead = %d, want notReady", head.dataRead)
	}
	if head.vibrationFactor != 1.0 {
		t.Errorf("vibrationFactor = %f, want 1.0", head.vibrationFactor)
	}
}

func TestHeadReset(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)

	// Modify fields to non-default values
	head.currentPos = 50
	head.syncBits = 15
	head.dataWrite = 0x42
	head.dataRead = 0x99
	head.vibrationFactor = 1.2
	head.direction = directionInward
	head.seekTime = 100

	head.Reset()

	if head.currentPos != headMinHalfStep {
		t.Errorf("after Reset currentPos = %d, want %d", head.currentPos, headMinHalfStep)
	}
	if head.syncBits != 0 {
		t.Errorf("after Reset syncBits = %d, want 0", head.syncBits)
	}
	if head.dataWrite != notReady {
		t.Errorf("after Reset dataWrite = %d, want notReady", head.dataWrite)
	}
	if head.dataRead != notReady {
		t.Errorf("after Reset dataRead = %d, want notReady", head.dataRead)
	}
	if head.vibrationFactor != 1.0 {
		t.Errorf("after Reset vibrationFactor = %f, want 1.0", head.vibrationFactor)
	}
	if head.direction != directionNone {
		t.Errorf("after Reset direction = %d, want directionNone", head.direction)
	}
	if head.seekTime != 0 {
		t.Errorf("after Reset seekTime = %d, want 0", head.seekTime)
	}
}

func TestHeadDefaultPos(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	pos := head.DefaultPos()
	if pos != headMinHalfStep {
		t.Errorf("DefaultPos() = %d, want %d", pos, headMinHalfStep)
	}
}

func TestHeadHasSync(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)

	if head.HasSync() {
		t.Error("HasSync() should be false when syncBits < syncBits")
	}

	head.syncBits = syncBits
	if !head.HasSync() {
		t.Error("HasSync() should be true when syncBits == syncBits")
	}

	head.syncBits = syncBits + 5
	if !head.HasSync() {
		t.Error("HasSync() should be true when syncBits > syncBits")
	}
}

func TestHeadReadWriteSync(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = []byte{syncByte, syncByte, 0x00}

	// First sync byte: syncBits += 8, not >= syncBits yet.
	// HasSync() is false so ReadWrite does NOT return early: dataRead gets 0xFF.
	head.ReadWrite(d)
	if head.syncBits != 8 {
		t.Errorf("after one sync byte: syncBits = %d, want 8", head.syncBits)
	}
	if head.HasSync() {
		t.Error("HasSync() should be false after one sync byte")
	}
	if head.dataRead != int(syncByte) {
		t.Errorf("dataRead = %d, want %d (sync byte read into dataRead)", head.dataRead, syncByte)
	}

	// Second sync byte: syncBits += 8 => 16 >= 10, HasSync() true, early return.
	// dataRead keeps the 0xFF value from the previous call.
	head.ReadWrite(d)
	if head.syncBits != 16 {
		t.Errorf("after two sync bytes: syncBits = %d, want 16", head.syncBits)
	}
	if !head.HasSync() {
		t.Error("HasSync() should be true after two sync bytes")
	}

	// Non-sync byte (0x00): resets syncBits; dataRead is always overwritten
	// with the new byte (matching real hardware behavior where the shift register
	// always overwrites the latch on Port A).
	// Advance the stub position so Read() returns 0x00.
	d.pos = 2
	head.ReadWrite(d)
	if head.syncBits != 0 {
		t.Errorf("after non-sync byte: syncBits = %d, want 0", head.syncBits)
	}
	// dataRead should now be 0x00 (the new byte), not 0xFF (the old byte)
	if head.dataRead != 0 {
		t.Errorf("after non-sync byte: dataRead = %d, want 0 (latch always overwritten)", head.dataRead)
	}
}

func TestHeadReadWriteWriteMode(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 10)

	head.SetWritingMode(true)
	head.WriteByte(0xAB)
	if head.dataWrite != 0xAB {
		t.Errorf("dataWrite = %d, want 0xAB", head.dataWrite)
	}

	head.ReadWrite(d)
	if head.dataWrite != notReady {
		t.Errorf("after ReadWrite in write mode: dataWrite = %d, want notReady", head.dataWrite)
	}
	if d.data[0] != 0xAB {
		t.Errorf("disk data[0] = %d, want 0xAB", d.data[0])
	}
}

func TestHeadByteReady(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)

	// Read mode: not ready initially
	if head.ByteReady() {
		t.Error("ByteReady() should be false initially in read mode")
	}

	head.dataRead = 0x42
	if !head.ByteReady() {
		t.Error("ByteReady() should be true when dataRead is set")
	}

	// Write mode: ready when buffer is empty
	head.SetWritingMode(true)
	head.dataRead = notReady
	if !head.ByteReady() {
		t.Error("ByteReady() should be true in write mode when buffer empty")
	}

	head.dataWrite = 0x55
	if head.ByteReady() {
		t.Error("ByteReady() should be false in write mode when buffer occupied")
	}
}

func TestHeadWriteByte(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)

	// Read mode: the Port A latch is updated, but no byte is pending.
	head.WriteByte(0x42)
	if head.pra != 0x42 {
		t.Errorf("pra = %#x, want 0x42 (latch updated in read mode)", head.pra)
	}
	if head.dataWrite != notReady {
		t.Errorf("dataWrite = %d, want notReady (not in write mode)", head.dataWrite)
	}

	head.SetWritingMode(true)
	head.WriteByte(0x42)
	if head.dataWrite != 0x42 {
		t.Errorf("dataWrite = %d, want 0x42", head.dataWrite)
	}

	// A later store replaces the earlier one (latch semantics: last value wins).
	head.WriteByte(0x99)
	if head.dataWrite != 0x99 || head.pra != 0x99 {
		t.Errorf("dataWrite = %#x pra = %#x, want 0x99 (last store wins)", head.dataWrite, head.pra)
	}
}

// TestHeadContinuousWrite verifies that in write mode the head writes the Port A
// latch at every byte time, repeating the last value when the CPU does not store
// a new one (hardware shift register reload).
func TestHeadContinuousWrite(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 8)

	head.SetWritingMode(true)
	head.WriteByte(0xFF)
	for i := 0; i < 5; i++ { // 5 byte times, CPU stores only once
		head.ReadWrite(d)
		d.Rotate()
	}
	head.WriteByte(0x55)
	head.ReadWrite(d)
	d.Rotate()
	head.ReadWrite(d) // no new store: 0x55 repeated
	d.Rotate()

	want := []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x55, 0x55, 0x00}
	for i, b := range want {
		if d.data[i] != b {
			t.Errorf("disk data[%d] = %#x, want %#x", i, d.data[i], b)
		}
	}
	if d.writeCalls != 7 {
		t.Errorf("disk.Write() calls = %d, want 7 (one per byte time)", d.writeCalls)
	}
}

// TestHeadWriteUsesLatchLoadedInReadMode verifies that a value stored to Port A
// before switching to write mode is the one written at the first byte time.
func TestHeadWriteUsesLatchLoadedInReadMode(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 4)

	head.WriteByte(0xFF) // read mode
	head.SetWritingMode(true)
	head.ReadWrite(d)
	if d.data[0] != 0xFF {
		t.Errorf("disk data[0] = %#x, want 0xff (latch loaded before write mode)", d.data[0])
	}
}

func TestHeadReadByte(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)

	// No data ready
	v := head.ReadByte()
	if v != 0 {
		t.Errorf("ReadByte() = %d, want 0 when no data", v)
	}

	head.dataRead = 0xAB
	v = head.ReadByte()
	if v != 0xAB {
		t.Errorf("ReadByte() = %d, want 0xAB", v)
	}
	if head.dataRead != notReady {
		t.Errorf("after ReadByte dataRead = %d, want notReady", head.dataRead)
	}
}

func TestHeadDecayVibration(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)

	if head.vibrationFactor != 1.0 {
		t.Fatalf("initial vibrationFactor = %f, want 1.0", head.vibrationFactor)
	}

	head.vibrationFactor = 1.2
	head.DecayVibration()
	if head.vibrationFactor >= 1.2 {
		t.Errorf("vibrationFactor after decay = %f, want < 1.2", head.vibrationFactor)
	}

	// Decay below 1.0 should clamp to 1.0
	head.vibrationFactor = 1.0 + vibrationDecayRate/2
	head.DecayVibration()
	if head.vibrationFactor != 1.0 {
		t.Errorf("vibrationFactor = %f, want 1.0 (clamped)", head.vibrationFactor)
	}
}

func TestHeadMoveInward(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 100)

	// Move from default (2) to 10
	moving := head.Move(d, 10)
	if !moving {
		t.Error("Move() should return true when head is moving")
	}
	if head.currentPos != 3 {
		t.Errorf("currentPos = %d, want 3 (one step inward)", head.currentPos)
	}
	if head.direction != directionInward {
		t.Errorf("direction = %d, want directionInward", head.direction)
	}
	if head.seekTime <= 0 {
		t.Errorf("seekTime = %d, want > 0", head.seekTime)
	}

	// Continue moving until reached
	for head.Move(d, 10) {
	}
	if head.currentPos != 10 {
		t.Errorf("final currentPos = %d, want 10", head.currentPos)
	}
	if head.direction != directionNone {
		t.Errorf("direction = %d, want directionNone after reaching target", head.direction)
	}
}

func TestHeadMoveOutward(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	head.currentPos = 20
	d := newStubDisk()
	d.data = make([]byte, 100)

	moving := head.Move(d, 10)
	if !moving {
		t.Error("Move() should return true when head is moving")
	}
	if head.currentPos != 19 {
		t.Errorf("currentPos = %d, want 19 (one step outward)", head.currentPos)
	}
	if head.direction != directionOutward {
		t.Errorf("direction = %d, want directionOutward", head.direction)
	}
}

func TestHeadMoveAtDestination(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	head.currentPos = 10
	d := newStubDisk()
	d.data = make([]byte, 100)

	moving := head.Move(d, 10)
	if moving {
		t.Error("Move() should return false when already at destination")
	}
	if head.direction != directionNone {
		t.Errorf("direction = %d, want directionNone", head.direction)
	}
}

func TestHeadMoveSeekTimeDecrements(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 100)

	// Start a move
	head.Move(d, 20)
	seekTimeAfterFirst := head.seekTime

	// Next call should decrement seekTime and return true
	moving := head.Move(d, 20)
	if !moving {
		t.Error("Move() should return true while seekTime > 0")
	}
	if head.seekTime != seekTimeAfterFirst-1 {
		t.Errorf("seekTime = %d, want %d", head.seekTime, seekTimeAfterFirst-1)
	}
}

func TestHeadMoveVibrationOnDirectionChange(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	head.currentPos = 10
	head.direction = directionInward
	head.vibrationFactor = 1.0
	d := newStubDisk()
	d.data = make([]byte, 100)

	// Move outward (direction change)
	head.Move(d, 5)
	if head.vibrationFactor <= 1.0 {
		t.Errorf("vibrationFactor = %f, want > 1.0 after direction change", head.vibrationFactor)
	}
}

func TestHeadMoveVibrationCap(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	head.vibrationFactor = vibrationFactorMax - vibrationStep/2
	d := newStubDisk()
	d.data = make([]byte, 100)

	// Simulate direction change
	head.currentPos = 10
	head.direction = directionInward
	head.Move(d, 5) // direction change outward

	if head.vibrationFactor > vibrationFactorMax {
		t.Errorf("vibrationFactor = %f, want <= %f", head.vibrationFactor, vibrationFactorMax)
	}
}

func TestHeadMoveSetTrackFailure(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	head.currentPos = 10
	d := newStubDisk()
	d.setTrackRet = false

	moving := head.Move(d, 20)
	if !moving {
		t.Error("Move() should return true even when SetHeadHalfTrack fails")
	}
	if head.currentPos != 10 {
		t.Errorf("currentPos = %d, want 10 (unchanged on failure)", head.currentPos)
	}
}

func TestHeadEmulateNoop(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	head.Emulate() // should not panic or change state
}

func TestHeadSetupConnect(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	if err := head.Setup(); err != nil {
		t.Errorf("Setup() returned error: %v", err)
	}
	if err := head.Connect(); err != nil {
		t.Errorf("Connect() returned error: %v", err)
	}
	if head.EmulationRequired() {
		t.Error("EmulationRequired() should be false for Head")
	}
	if !head.Internal() {
		t.Error("Internal() should be true for Head")
	}
}
