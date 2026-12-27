package mos6526

import (
	"testing"
)

type mockCIASocket struct {
	portAIn   uint8
	portBIn   uint8
	lastPRA   uint8
	lastPRB   uint8
	lastDDRA  uint8
	lastDDRB  uint8
	spIn      bool
	spOutBits []bool
	cntLevels []bool
	irqLine   bool
	irqCount  int
}

func newMockCIASocket() *mockCIASocket {
	return &mockCIASocket{
		portAIn: 0xff,
		portBIn: 0xff,
	}
}

func (s *mockCIASocket) ReadPortA(prA, _ uint8, ddrA, _ uint8) uint8 {
	return ((prA & ddrA) | (^ddrA)) & s.portAIn
}

func (s *mockCIASocket) ReadPortB(_ uint8, prB uint8, _ uint8, ddrB uint8) uint8 {
	return ((prB & ddrB) | (^ddrB)) & s.portBIn
}

func (s *mockCIASocket) ReadSP() bool          { return s.spIn }
func (s *mockCIASocket) SignalSP(level bool)   { s.spOutBits = append(s.spOutBits, level) }
func (s *mockCIASocket) SignalPRA(prA uint8)   { s.lastPRA = prA }
func (s *mockCIASocket) SignalPRB(prB uint8)   { s.lastPRB = prB }
func (s *mockCIASocket) SignalDDRA(ddrA uint8) { s.lastDDRA = ddrA }
func (s *mockCIASocket) SignalDDRB(ddrB uint8) { s.lastDDRB = ddrB }
func (s *mockCIASocket) SignalCNT(level bool)  { s.cntLevels = append(s.cntLevels, level) }
func (s *mockCIASocket) IRQTrigger()           { s.irqLine = true; s.irqCount++ }
func (s *mockCIASocket) IRQClearTrigger()      { s.irqLine = false }

func newTestCIA(t *testing.T) (*CIA, *mockCIASocket) {
	t.Helper()
	sock := newMockCIASocket()
	cia := NewCIA(nil, nil, "test", 0)
	if err := cia.Setup(); err != nil {
		t.Fatalf("Setup failed: %v", err)
	}
	if err := cia.Bind(sock); err != nil {
		t.Fatalf("Bind failed: %v", err)
	}
	cia.Reset()
	return cia, sock
}

func readTimerA(cia *CIA) uint16 {
	lo := uint16(cia.ReadRegister(0x04))
	hi := uint16(cia.ReadRegister(0x05))
	return (hi << 8) | lo
}

func readTimerB(cia *CIA) uint16 {
	lo := uint16(cia.ReadRegister(0x06))
	hi := uint16(cia.ReadRegister(0x07))
	return (hi << 8) | lo
}

// TestTimerLatchLowOnlyAndHighAfterReset verifies:
// 1) Writing TAHI alone after Reset preserves the default 0xFF low byte (0x01FF);
// 2) Writing TALO alone updates the 16-bit latch immediately for Force Load and underflow reloads.
func TestTimerLatchLowOnlyAndHighAfterReset(t *testing.T) {
	cia, _ := newTestCIA(t)

	// After Reset, latch is 0xFFFF. Writing only TAHI=0x01 while stopped must load 0x01FF.
	cia.WriteRegister(0x05, 0x01)
	if got := readTimerA(cia); got != 0x01FF {
		t.Fatalf("after TAHI=0x01 post-reset: counter=%#04x, want 0x01FF", got)
	}

	// Write TALO=0x3E ONLY (without writing TAHI): counter stays 0x01FF until loaded,
	// while latch immediately becomes 0x013E.
	cia.WriteRegister(0x04, 0x3E)
	if got := readTimerA(cia); got != 0x01FF {
		t.Fatalf("writing TALO while stopped must not reload counter directly: got %#04x", got)
	}

	// Strobe Force Load (CRA = 0x10): after pipeline step, counter reloads 0x013E and Force Load reads back as 0.
	cia.WriteRegister(0x0E, 0x10)
	cia.Emulate() // pendingVerify -> timerLoadThenStop
	cia.Emulate() // loads timer = timerLatch (0x013E)
	if got := readTimerA(cia); got != 0x013E {
		t.Fatalf("after Force Load with TALO-only update: counter=%#04x, want 0x013E", got)
	}
	if cr := cia.ReadRegister(0x0E); (cr & crBitForceLoad) != 0 {
		t.Fatalf("Force Load strobe bit must read back as 0, got %#02x", cr)
	}
}

// TestTimerContinuousPALPeriodAndOneShot verifies:
// - PAL raster-sync timer latch = 62 ($003E) underflows every N+1 = 63 Phi2 cycles;
// - One-shot mode stops automatically and clears CRA bit 0 on underflow.
func TestTimerContinuousPALPeriodAndOneShot(t *testing.T) {
	cia, _ := newTestCIA(t)

	// Load $003E (62) and start continuous Phi2 timer.
	cia.WriteRegister(0x04, 62)
	cia.WriteRegister(0x05, 0)
	cia.WriteRegister(0x0E, 0x01)

	var underflowCycles []int
	for cyc := 1; cyc <= 300; cyc++ {
		cia.Emulate()
		if (cia.ReadRegister(0x0D) & IRQUnderflowTimerA) != 0 {
			underflowCycles = append(underflowCycles, cyc)
		}
	}
	if len(underflowCycles) < 3 {
		t.Fatalf("expected at least 3 underflows, got %v", underflowCycles)
	}
	for i := 1; i < len(underflowCycles); i++ {
		period := underflowCycles[i] - underflowCycles[i-1]
		if period != 63 {
			t.Fatalf("underflow %d->%d period=%d cycles, want 63 (latch 62 + 1)", i-1, i, period)
		}
	}

	// One-shot mode with latch = 3: must underflow once, reload 3, clear START, and stop.
	cia.Reset()
	cia.WriteRegister(0x04, 3)
	cia.WriteRegister(0x05, 0)
	cia.WriteRegister(0x0E, 0x09) // START | ONESHOT

	underflows := 0
	for cyc := 0; cyc < 30; cyc++ {
		cia.Emulate()
		if (cia.ReadRegister(0x0D) & IRQUnderflowTimerA) != 0 {
			underflows++
		}
	}
	if underflows != 1 {
		t.Fatalf("one-shot underflows=%d, want 1", underflows)
	}
	if (cia.ReadRegister(0x0E) & crBitStart) != 0 {
		t.Fatalf("one-shot mode must clear START bit after underflow")
	}
	if got := readTimerA(cia); got != 3 {
		t.Fatalf("one-shot counter after stop=%d, want reloaded latch 3", got)
	}
}

// TestICR1CycleDelayAndUnderflowAcknowledge verifies MOS 6526 old-CIA interrupt timing (VICE icr01):
// - On underflow cycle T: ICR bit 0 = 1, ICR bit 7 = 0, /IRQ not asserted yet;
// - On cycle T+1: ICR = 0x81 and /IRQ asserted;
// - Reading ICR on exact underflow cycle T suppresses /IRQ on cycle T+1 while preserving PB6 pulse.
func TestICR1CycleDelayAndUnderflowAcknowledge(t *testing.T) {
	cia, sock := newTestCIA(t)

	// Enable Timer A underflow IRQ, latch = 2, PB6 pulse output enabled (CRA = 0x03).
	cia.WriteRegister(0x0D, 0x81)
	cia.WriteRegister(0x04, 2)
	cia.WriteRegister(0x05, 0)
	cia.WriteRegister(0x0E, 0x03) // START | PBON (Pulse mode)

	// Step until Timer A underflow cycle T.
	var underflowSeen bool
	for i := 0; i < 10; i++ {
		cia.Emulate()
		if cia.icr != 0 {
			underflowSeen = true
			break
		}
	}
	if !underflowSeen {
		t.Fatalf("Timer A did not underflow")
	}

	// On cycle T: ICR bit 0 is set, bit 7 MUST NOT be set yet, and /IRQ MUST NOT be asserted yet.
	if cia.icr != IRQUnderflowTimerA {
		t.Fatalf("on underflow cycle T: icr=%#02x, want 0x01 (no bit 7 yet)", cia.icr)
	}
	if sock.irqLine {
		t.Fatalf("/IRQ must not assert until cycle T+1")
	}
	// PB6 1-cycle pulse output must be high on cycle T.
	if (cia.ReadRegister(0x01) & 0x40) == 0 {
		t.Fatalf("expected PB6 pulse high on underflow cycle T")
	}

	// Advance to cycle T+1 without reading ICR: /IRQ asserts and ICR bit 7 is set (0x81).
	cia.Emulate()
	if !sock.irqLine {
		t.Fatalf("expected /IRQ asserted on cycle T+1")
	}
	if got := cia.ReadRegister(0x0D); got != (IRQOccurred | IRQUnderflowTimerA) {
		t.Fatalf("on cycle T+1: ReadRegister(ICR)=%#02x, want 0x81", got)
	}
	if sock.irqLine {
		t.Fatalf("reading ICR must clear /IRQ line")
	}

	// Next underflow: acknowledge ICR right on underflow cycle T -> /IRQ must be suppressed on T+1!
	sock.irqCount = 0
	for i := 0; i < 10; i++ {
		cia.Emulate()
		if cia.icr != 0 {
			break
		}
	}
	// Acknowledge on cycle T: returns 0x01, PB6 pulse still high on cycle T!
	if got := cia.ReadRegister(0x0D); got != 0x01 {
		t.Fatalf("acknowledge on cycle T: ReadRegister(ICR)=%#02x, want 0x01", got)
	}
	if (cia.ReadRegister(0x01) & 0x40) == 0 {
		t.Fatalf("reading ICR on cycle T must not kill physical PB6 1-cycle pulse")
	}
	cia.Emulate() // Cycle T+1
	if sock.irqLine || sock.irqCount != 0 {
		t.Fatalf("reading ICR on cycle T must suppress /IRQ on cycle T+1")
	}
}

// TestPortBToggleModeOnStartEdge verifies PB6/PB7 Toggle Mode sets high on any 0->1 START edge
// and toggles on every underflow.
func TestPortBToggleModeOnStartEdge(t *testing.T) {
	cia, _ := newTestCIA(t)

	cia.WriteRegister(0x04, 1)
	cia.WriteRegister(0x05, 0)
	// START | PBON | OUTMODE(Toggle) = 0x07
	cia.WriteRegister(0x0E, 0x07)
	cia.Emulate() // applies crNew: START 0->1 sets toggleMode = true

	if (cia.ReadRegister(0x01) & 0x40) == 0 {
		t.Fatalf("PB6 toggle FF must start HIGH (1) on START 0->1 rising edge")
	}

	// Advance until first underflow toggles PB6 to LOW (0).
	for i := 0; i < 5; i++ {
		cia.Emulate()
		if (cia.ReadRegister(0x0D) & IRQUnderflowTimerA) != 0 {
			break
		}
	}
	if (cia.ReadRegister(0x01) & 0x40) != 0 {
		t.Fatalf("PB6 toggle FF must toggle LOW (0) after first underflow")
	}

	// Stop and restart: START 0->1 rising edge must reset PB6 toggle FF back to HIGH (1).
	cia.WriteRegister(0x0E, 0x06) // STOP (keep PBON | TOGGLE)
	cia.Emulate()
	cia.WriteRegister(0x0E, 0x07) // START 0->1
	cia.Emulate()
	if (cia.ReadRegister(0x01) & 0x40) == 0 {
		t.Fatalf("PB6 toggle FF must reset HIGH (1) on subsequent START 0->1 edge")
	}
}

// TestTimerBChainedAndCNTGating verifies Timer B counting Timer A underflows (mode 2)
// and Timer A underflows gated by CNT pin level (mode 3), plus Timer A counting CNT rising edges.
func TestTimerBChainedAndCNTGating(t *testing.T) {
	cia, _ := newTestCIA(t)

	// Timer A latch = 2 (continuous), Timer B latch = 5, mode 11 (TA underflow while CNT high: CRB = 0x61).
	cia.WriteRegister(0x04, 2)
	cia.WriteRegister(0x05, 0)
	cia.WriteRegister(0x06, 5)
	cia.WriteRegister(0x07, 0)
	cia.WriteCNTLevel(true)
	cia.WriteRegister(0x0E, 0x01)
	cia.WriteRegister(0x0F, 0x61)

	for i := 0; i < 10; i++ {
		cia.Emulate()
	}
	tbWithCNTHigh := readTimerB(cia)
	if tbWithCNTHigh >= 5 {
		t.Fatalf("expected Timer B to decrement on Timer A underflows with CNT=high, got %d", tbWithCNTHigh)
	}

	// Pull CNT low: Timer B must pause even while Timer A continues underflowing.
	cia.WriteCNTLevel(false)
	pausedVal := readTimerB(cia)
	for i := 0; i < 15; i++ {
		cia.Emulate()
	}
	if got := readTimerB(cia); got != pausedVal {
		t.Fatalf("Timer B decremented while CNT=low in mode 3: got %d, want %d", got, pausedVal)
	}

	// Switch Timer A to CNT rising-edge counting (CRA = 0x21).
	cia.Reset()
	cia.WriteRegister(0x04, 10)
	cia.WriteRegister(0x05, 0)
	cia.WriteRegister(0x0E, 0x21) // START | INMODE(CNT)
	cia.Emulate()
	cia.Emulate()

	// Without CNT edges, Timer A stays at 10.
	for i := 0; i < 10; i++ {
		cia.Emulate()
	}
	if got := readTimerA(cia); got != 10 {
		t.Fatalf("Timer A in CNT mode changed without CNT pulses: got %d, want 10", got)
	}
	// Toggle CNT false -> true 3 times.
	for p := 0; p < 3; p++ {
		cia.WriteCNTLevel(false)
		cia.WriteCNTLevel(true)
		cia.Emulate()
	}
	if got := readTimerA(cia); got != 7 {
		t.Fatalf("Timer A after 3 CNT rising edges: got %d, want 7", got)
	}
}

// TestStaleCNTPulseExpiryInWaitAndPhi2Modes verifies that CNT rising edges arriving during
// startup wait cycles or while counting Phi2 ticks expire immediately without causing a spurious
// decrement later when entering timerCount or switching to CNT count mode.
func TestStaleCNTPulseExpiryInWaitAndPhi2Modes(t *testing.T) {
	cia, _ := newTestCIA(t)

	// 1) Start in CNT mode (CRA = 0x21): inject a CNT edge during the startup wait cycle before timerCount.
	cia.WriteRegister(0x04, 10)
	cia.WriteRegister(0x05, 0)
	cia.WriteRegister(0x0E, 0x21)
	cia.Emulate() // pendingVerify -> timerWaitThenCount
	// Arrive during timerWaitThenCount: must NOT be held over into timerCount!
	cia.WriteCNTLevel(false)
	cia.WriteCNTLevel(true)
	cia.Emulate() // timerWaitThenCount -> timerCount (unconsumed cntPulse expires here)
	cia.Emulate() // first cycle in timerCount with no new CNT pulse
	if got := readTimerA(cia); got != 10 {
		t.Fatalf("stale CNT pulse from wait cycle caused spurious decrement: got %d, want 10", got)
	}

	// 2) Run in Phi2 mode while toggling CNT, then switch to CNT mode: no stale CNT pulse may remain.
	cia.Reset()
	cia.WriteRegister(0x04, 20)
	cia.WriteRegister(0x05, 0)
	cia.WriteRegister(0x0E, 0x01) // Phi2 mode
	cia.Emulate()
	cia.Emulate()
	cia.WriteCNTLevel(false)
	cia.WriteCNTLevel(true) // CNT edge while running in Phi2 mode
	cia.Emulate()           // decrements once by Phi2 (20 -> 19) and must clear cntPulse

	cia.WriteRegister(0x0E, 0x21) // switch to CNT mode while running
	cia.Emulate()                 // applies countMode = CNT (plus 1 final Phi2 tick before pendingVerify: 19 -> 18)
	afterSwitch := readTimerA(cia)
	cia.Emulate() // first cycle in CNT mode with NO new CNT pulse
	if got := readTimerA(cia); got != afterSwitch {
		t.Fatalf("stale CNT pulse from Phi2 mode caused spurious decrement after mode switch: got %d, want %d", got, afterSwitch)
	}
}

// TestTODDividerResetFreezeAnd12HourAMPM verifies:
// - Reset sets TOD to 01:00:00.0 AM (halted) and unhalting with CRA bit 7 = 0 uses the ÷6 prescaler (118,230 cycles);
// - 50 Hz mode (CRA bit 7 = 1) uses the ÷5 prescaler (98,525 Phi2 cycles);
// - 11:59:59.9 AM rolls over to 12:00:00.0 PM (0x92), and 12:59:59.9 PM rolls over to 01:00:00.0 PM (0x81) in 1 tick;
// - Writing TOD or ALARM registers to matching values triggers IRQTODAlarmEqual on the false->true equality edge;
// - Reading Hours latches Min/Sec/10ths until 10ths is read.
func TestTODDividerResetFreezeAnd12HourAMPM(t *testing.T) {
	cia, sock := newTestCIA(t)

	// Unhalt TOD after Reset with CRA bit 7 = 0 (60 Hz ÷6 prescaler = 118,230 cycles with the default 50 Hz TOD pin).
	cia.WriteRegister(0x08, 0x00)
	for i := 0; i < defaultTODDivider50Hz; i++ {
		cia.Emulate()
	}
	// At 98,525 cycles (< 118,230), 60 Hz prescaler on 50 Hz mains must NOT have ticked yet!
	if tenths := cia.ReadRegister(0x08); tenths != 0x00 {
		t.Fatalf("TOD in 60Hz prescaler mode ticked before 118,230 cycles: tenths=%#02x", tenths)
	}
	for i := defaultTODDivider50Hz; i < defaultTODDivider60Hz; i++ {
		cia.Emulate()
	}
	if tenths := cia.ReadRegister(0x08); tenths != 0x01 {
		t.Fatalf("TOD in 60Hz prescaler mode did not tick at 118,230 cycles: tenths=%#02x, want 0x01", tenths)
	}

	// Verify write-triggered TOD == ALARM edge while TOD is halted.
	cia.Reset()
	cia.WriteRegister(0x0D, 0x84) // enable TOD Alarm IRQ
	cia.WriteRegister(0x0F, 0x80) // CRB bit 7 = 1 -> write Alarm to match halted 01:00:00.0 AM
	cia.WriteRegister(0x0B, 0x01) // makes ALM == TOD (01:00:00.0) -> must fire alarm edge!
	if !sock.irqLine || (cia.ReadRegister(0x0D)&IRQTODAlarmEqual) == 0 {
		t.Fatalf("expected TOD Alarm IRQ when writing matching Alarm registers while halted")
	}
	// Re-writing matching value while already equal (true -> true) must NOT re-trigger alarm!
	cia.WriteRegister(0x08, 0x00)
	if sock.irqLine {
		t.Fatalf("unexpected duplicate TOD Alarm IRQ without leaving equality state")
	}
	cia.WriteRegister(0x0F, 0x00)

	// Select 50 Hz TOD prescaler (CRA bit 7 = 1) and set TOD to 11:59:59.9 AM.
	cia.WriteRegister(0x0E, 0x80)
	cia.WriteRegister(0x0B, 0x11) // 11 AM (halts TOD)
	cia.WriteRegister(0x0A, 0x59)
	cia.WriteRegister(0x09, 0x59)
	cia.WriteRegister(0x08, 0x09) // unhalts TOD and reloads full 98,525-cycle divider

	// Set Alarm to 12:00:00.0 PM (0x92; alarm writes do NOT flip bit 7).
	cia.WriteRegister(0x0F, 0x80)
	cia.WriteRegister(0x0B, 0x92)
	cia.WriteRegister(0x0A, 0x00)
	cia.WriteRegister(0x09, 0x00)
	cia.WriteRegister(0x08, 0x00)
	cia.WriteRegister(0x0F, 0x00)

	// At 50,000 cycles (< 98,525), TOD must still be 11:59:59.9 AM.
	for i := 0; i < 50000; i++ {
		cia.Emulate()
	}
	if tenths := cia.ReadRegister(0x08); tenths != 0x09 {
		t.Fatalf("TOD ticked too fast at 50,000 cycles: tenths=%#02x, want 0x09", tenths)
	}

	// Freeze TOD by reading Hours at 11:59:59.9 AM, then run past 98,525 cycles!
	if latchedHr := cia.ReadRegister(0x0B); latchedHr != 0x11 {
		t.Fatalf("latchedHr=%#02x, want 0x11", latchedHr)
	}
	for i := 50000; i < defaultTODDivider50Hz; i++ {
		cia.Emulate()
	}

	// Alarm at 12:00:00.0 PM must have fired!
	if !sock.irqLine || (cia.ReadRegister(0x0D)&IRQTODAlarmEqual) == 0 {
		t.Fatalf("expected TOD Alarm IRQ at 12:00:00.0 PM rollover")
	}
	// Shadow registers remain frozen at 59:59.9 until 10ths is read!
	if min := cia.ReadRegister(0x0A); min != 0x59 {
		t.Fatalf("frozen TOD_MIN=%#02x, want 0x59", min)
	}
	if tenths := cia.ReadRegister(0x08); tenths != 0x09 {
		t.Fatalf("frozen TOD_10THS=%#02x, want 0x09", tenths)
	}
	// Now unlatched: reading Hours/10ths shows 12:00:00.0 PM (0x92, 0x00)!
	if hr := cia.ReadRegister(0x0B); hr != 0x92 {
		t.Fatalf("rollover 11:59:59.9 AM -> TOD_HR=%#02x, want 0x92 (12 PM)", hr)
	}
	_ = cia.ReadRegister(0x08)

	// Advance from 12:59:59.9 PM by exactly 1 tenth -> must roll over to 01:00:00.0 PM (0x81, tenths=0x00).
	cia.tod.todMin = 0x59
	cia.tod.todSec = 0x59
	cia.tod.tod10ths = 0x09
	cia.tod.Update()
	if hr := cia.ReadRegister(0x0B); hr != 0x81 {
		t.Fatalf("rollover 12:59:59.9 PM -> TOD_HR=%#02x, want 0x81 (01 PM)", hr)
	}
	if tenths := cia.ReadRegister(0x08); tenths != 0x00 {
		t.Fatalf("rollover 12:59:59.9 PM -> TOD_10THS=%#02x, want 0x00", tenths)
	}
}

// TestTODNonBCDEqualityComparator verifies the equality-comparator (non-BCD) digit logic:
// digits $A-$F count in hex within their bit widths until hitting the exact carry value (VICE CIA/tod/bcdtest).
func TestTODNonBCDEqualityComparator(t *testing.T) {
	cia, _ := newTestCIA(t)

	// Tenths $0F increments to $00 without carry (equality == 10 is not hit).
	cia.tod.tod10ths = 0x0F
	cia.tod.todHalt = false
	cia.tod.Update()
	if tenths := cia.ReadRegister(0x08); tenths != 0x00 {
		t.Fatalf("non-BCD tenths 0x0F -> %#02x, want 0x00", tenths)
	}

	// Sec low digit $0F wraps to $00 on carry from tenths without carrying into sec high digit.
	cia.tod.todSec = 0x0F
	cia.tod.tod10ths = 0x09
	cia.tod.Update()
	if sec := cia.ReadRegister(0x09); sec != 0x00 {
		t.Fatalf("sec 0x0F after tenths carry: %#02x, want 0x00", sec)
	}
	_ = cia.ReadRegister(0x08)

	// Min $7F after one tenth carry from 59.9: low nibble $0F -> $00 (no carry at 10), high nibble stays 7 -> $70.
	cia.tod.todMin = 0x7F
	cia.tod.todSec = 0x59
	cia.tod.tod10ths = 0x09
	cia.tod.Update()
	if min := cia.ReadRegister(0x0A); min != 0x70 {
		t.Fatalf("non-BCD min 0x7F after one tenth -> %#02x, want 0x70", min)
	}
	_ = cia.ReadRegister(0x08)
}

// TestSDRSerialOutput16UnderflowsDoubleBufferAndInputCNT verifies:
// 1) Serial Output shifts 1 byte MSB-first across 16 Timer A underflows (not 8) and supports double-buffering;
// 2) Serial Input shifts 8 bits from SP on external CNT rising edges and raises IRQSDRFullOrEmpty.
func TestSDRSerialOutput16UnderflowsDoubleBufferAndInputCNT(t *testing.T) {
	cia, sock := newTestCIA(t)

	// Configure Timer A latch = 2, CRA = 0x41 (START | SPMODE=Output), enable SDR IRQ.
	cia.WriteRegister(0x0D, 0x88)
	cia.WriteRegister(0x04, 2)
	cia.WriteRegister(0x05, 0)
	cia.WriteRegister(0x0E, 0x41)
	cia.Emulate() // apply CRA

	// While SDR is idle in SP output mode, Timer A underflows must NOT toggle CNT low.
	for i := 0; i < 15; i++ {
		cia.Emulate()
	}
	if len(sock.cntLevels) != 0 || !cia.cntPinLevel {
		t.Fatalf("idle SDR must keep CNT high without toggling: levels=%v cntPin=%v", sock.cntLevels, cia.cntPinLevel)
	}

	// Queue first byte 0xA5 (1010_0101), then after a few cycles queue second byte 0x3C (0011_1100) while busy!
	cia.WriteRegister(0x0C, 0xA5)

	taUnderflows := 0
	sdrIrqs := 0
	queuedSecond := false
	for cyc := 0; cyc < 300 && sdrIrqs < 2; cyc++ {
		cia.Emulate()
		if cia.timerA.GetUnderflowOut() {
			taUnderflows++
			if taUnderflows == 5 && !queuedSecond {
				cia.WriteRegister(0x0C, 0x3C) // double-buffered while 0xA5 is mid-shift!
				queuedSecond = true
			}
		}
		if (cia.icr & IRQSDRFullOrEmpty) != 0 {
			sdrIrqs++
			if sdrIrqs == 1 && taUnderflows != 16 {
				t.Fatalf("first SDR byte completed at %d Timer A underflows, want 16", taUnderflows)
			}
			if sdrIrqs == 2 && taUnderflows != 32 {
				t.Fatalf("second double-buffered SDR byte completed at %d Timer A underflows, want 32", taUnderflows)
			}
			_ = cia.ReadRegister(0x0D)
		}
	}
	if sdrIrqs != 2 || len(sock.spOutBits) != 16 {
		t.Fatalf("expected 2 SDR completions and 16 output bits, got irqs=%d bits=%d", sdrIrqs, len(sock.spOutBits))
	}
	// Verify SignalCNT toggled false, true across all 32 active Timer A underflows and ended high (true).
	if len(sock.cntLevels) != 32 || !cia.cntPinLevel {
		t.Fatalf("expected 32 alternating CNT transitions ending high, got len=%d cntPin=%v", len(sock.cntLevels), cia.cntPinLevel)
	}
	for i, lvl := range sock.cntLevels {
		wantLvl := (i % 2) == 1 // false on odd underflows (idx 0,2,..), true on even underflows (idx 1,3,..)
		if lvl != wantLvl {
			t.Fatalf("CNT transition[%d]=%v, want %v", i, lvl, wantLvl)
		}
	}
	wantBytes := [2]uint8{0xA5, 0x3C}
	for bIdx, want := range wantBytes {
		var got uint8
		for bit := 0; bit < 8; bit++ {
			got <<= 1
			if sock.spOutBits[bIdx*8+bit] {
				got |= 1
			}
		}
		if got != want {
			t.Fatalf("transmitted byte %d = %#02x, want %#02x", bIdx, got, want)
		}
	}

	// Switch to Serial Input mode (CRA bit 6 = 0) and clock 8 bits (0xD6 = 1101_0110) via external CNT rising edges.
	cia.Reset()
	cia.WriteRegister(0x0D, 0x88)
	const rxWant = uint8(0xD6)
	for bit := 7; bit >= 0; bit-- {
		sock.spIn = ((rxWant >> uint(bit)) & 1) != 0
		cia.WriteCNTLevel(false)
		cia.WriteCNTLevel(true) // rising edge clocks SP bit in
	}
	if !sock.irqLine || (cia.ReadRegister(0x0D)&IRQSDRFullOrEmpty) == 0 {
		t.Fatalf("expected SDR IRQ after 8 external CNT rising edges in input mode")
	}
	if got := cia.ReadRegister(0x0C); got != rxWant {
		t.Fatalf("received SDR=%#02x, want %#02x", got, rxWant)
	}
}

// TestFlagPinFallingEdgeInterrupt verifies /FLAG triggers ICR bit 4 only on high->low falling edges.
func TestFlagPinFallingEdgeInterrupt(t *testing.T) {
	cia, sock := newTestCIA(t)
	cia.WriteRegister(0x0D, 0x90) // enable IRQFlagPin (0x10)

	// Idle high -> high: no interrupt.
	cia.SetFlagPin(true)
	if sock.irqLine {
		t.Fatalf("unexpected IRQ on high->high /FLAG")
	}

	// Falling edge high -> low: triggers IRQFlagPin (0x10 | 0x80 = 0x90).
	cia.SetFlagPin(false)
	if !sock.irqLine {
		t.Fatalf("expected /IRQ on /FLAG falling edge")
	}
	if got := cia.ReadRegister(0x0D); got != (IRQOccurred | IRQFlagPin) {
		t.Fatalf("ReadRegister(ICR)=%#02x, want 0x90", got)
	}

	// Rising edge low -> high: must NOT trigger IRQFlagPin.
	cia.SetFlagPin(true)
	if sock.irqLine || cia.ReadRegister(0x0D) != 0 {
		t.Fatalf("unexpected IRQ on /FLAG rising edge")
	}
}
