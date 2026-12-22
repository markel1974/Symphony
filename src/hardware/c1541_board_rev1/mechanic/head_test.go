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
	if head.byteReady {
		t.Error("byteReady = true, want false")
	}
	if head.latch != 0 || head.pra != 0 {
		t.Errorf("latch = %#x pra = %#x, want 0", head.latch, head.pra)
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
	head.pra = 0x42
	head.latch = 0x99
	head.byteReady = true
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
	if head.pra != 0 || head.latch != 0 || head.byteReady {
		t.Errorf("after Reset pra = %#x latch = %#x byteReady = %v, want 0/0/false", head.pra, head.latch, head.byteReady)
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

	// SYNC is a read-mode signal: never active in write mode.
	head.writing = true
	if head.HasSync() {
		t.Error("HasSync() should be false in write mode")
	}
}

// TestHeadSetWritingModeResetsSync verifies that a mode change restarts the sync detector.
func TestHeadSetWritingModeResetsSync(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	head.syncBits = 16
	head.SetWritingMode(true)
	if head.syncBits != 0 {
		t.Errorf("syncBits after mode change = %d, want 0", head.syncBits)
	}
	head.syncBits = 16
	head.SetWritingMode(true) // no change
	if head.syncBits != 16 {
		t.Errorf("syncBits without mode change = %d, want 16", head.syncBits)
	}
}

func TestHeadReadWriteSync(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = []byte{syncByte, syncByte, 0x00}

	// First sync byte: 8 one-bits, below the 10-bit threshold: it is latched
	// like any byte and generates BYTE READY.
	head.ReadWrite(d)
	if head.syncBits != 8 {
		t.Errorf("after one sync byte: syncBits = %d, want 8", head.syncBits)
	}
	if head.HasSync() {
		t.Error("HasSync() should be false after one sync byte")
	}
	if head.latch != syncByte || !head.ConsumeByteReady() {
		t.Errorf("latch = %#x, want 0xff with BYTE READY", head.latch)
	}

	// Second sync byte: 16 >= 10, SYNC active: no latch update, no BYTE READY.
	head.latch = 0x12
	head.ReadWrite(d)
	if head.syncBits != 16 {
		t.Errorf("after two sync bytes: syncBits = %d, want 16", head.syncBits)
	}
	if !head.HasSync() {
		t.Error("HasSync() should be true after two sync bytes")
	}
	if head.latch != 0x12 {
		t.Errorf("latch = %#x, want unchanged 0x12 during SYNC", head.latch)
	}
	if head.ConsumeByteReady() {
		t.Error("BYTE READY must not be generated during SYNC")
	}

	// Non-sync byte: SYNC ends, byte latched (always overwrites), BYTE READY.
	d.pos = 2
	head.ReadWrite(d)
	if head.syncBits != 0 {
		t.Errorf("after non-sync byte: syncBits = %d, want 0", head.syncBits)
	}
	if head.latch != 0 {
		t.Errorf("after non-sync byte: latch = %#x, want 0 (latch always overwritten)", head.latch)
	}
	if !head.ConsumeByteReady() {
		t.Error("BYTE READY expected after the first byte following SYNC")
	}
}

func TestHeadReadWriteWriteMode(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 10)

	head.SetWritingMode(true)
	head.WriteByte(0xAB)
	head.ReadWrite(d)
	if d.data[0] != 0xAB {
		t.Errorf("disk data[0] = %d, want 0xAB", d.data[0])
	}
	if !head.ConsumeByteReady() {
		t.Error("BYTE READY expected at every byte time in write mode")
	}
}

// TestHeadByteReadyPulse verifies the BYTE READY pulse semantics: one pulse per
// byte time, consumed once, independent of CPU reads of the latch.
func TestHeadByteReadyPulse(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = []byte{0x52, 0x54, 0xD5}

	if head.ConsumeByteReady() {
		t.Error("no BYTE READY expected before any byte time")
	}
	head.ReadWrite(d)
	if !head.ConsumeByteReady() {
		t.Error("BYTE READY expected after a byte time")
	}
	if head.ConsumeByteReady() {
		t.Error("BYTE READY must be consumed once (pulse, not level)")
	}
	// Reading the latch does not generate nor clear BYTE READY.
	_ = head.ReadByte()
	if head.ConsumeByteReady() {
		t.Error("ReadByte must not generate BYTE READY")
	}

	// Write mode: a pulse at every byte time even without new CPU stores.
	head.SetWritingMode(true)
	for i := 0; i < 3; i++ {
		head.ReadWrite(d)
		if !head.ConsumeByteReady() {
			t.Errorf("write byte time %d: BYTE READY expected", i)
		}
	}
}

func TestHeadWriteByte(t *testing.T) {
	head := NewHead(nil, nil, "TEST", 0)

	// Read mode: the Port A output latch is updated anyway.
	head.WriteByte(0x42)
	if head.pra != 0x42 {
		t.Errorf("pra = %#x, want 0x42 (latch updated in read mode)", head.pra)
	}

	// A later store replaces the earlier one (latch semantics: last value wins).
	head.SetWritingMode(true)
	head.WriteByte(0x99)
	if head.pra != 0x99 {
		t.Errorf("pra = %#x, want 0x99 (last store wins)", head.pra)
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

	if v := head.ReadByte(); v != 0 {
		t.Errorf("ReadByte() = %d, want 0 initially", v)
	}

	// Reading the latch is non-destructive (hardware Port A input latch).
	head.latch = 0xAB
	for i := 0; i < 2; i++ {
		if v := head.ReadByte(); v != 0xAB {
			t.Errorf("ReadByte() #%d = %#x, want 0xab", i, v)
		}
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
