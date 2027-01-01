package mos6522

import (
	"testing"
)

// testVIASocket models an external test harness wired to every pin of the 40-pin MOS 6522 DIP.
type testVIASocket struct {
	portAIn     uint8
	portBIn     uint8
	ca1         bool
	ca2In       bool
	cb1In       bool
	cb2In       bool
	pb6         bool
	praOut      uint8
	prbOut      uint8
	ddraOut     uint8
	ddrbOut     uint8
	pcrOut      uint8
	ca2Out      bool
	cb1Out      bool
	cb2Out      bool
	ca2History  []bool
	cb1History  []bool
	cb2History  []bool
	prbHistory  []uint8
	irqLine     bool
	irqTriggers int
	irqClears   int
	onCB1Edge   func(rising bool)
}

func newTestVIA(t *testing.T) (*VIA, *testVIASocket) {
	t.Helper()
	sock := &testVIASocket{
		portAIn: 0xff,
		portBIn: 0xff,
		ca1:     true,
		ca2In:   true,
		cb1In:   true,
		cb2In:   true,
		pb6:     true,
		ca2Out:  true,
		cb1Out:  true,
		cb2Out:  true,
	}
	via := NewVIA(nil, nil, "TEST_VIA", 0)
	if err := via.Setup(); err != nil {
		t.Fatalf("Setup failed: %v", err)
	}
	if err := via.Bind(sock); err != nil {
		t.Fatalf("Bind failed: %v", err)
	}
	via.Reset()
	return via, sock
}

func (s *testVIASocket) ReadPortA() uint8 { return s.portAIn }
func (s *testVIASocket) ReadPortB() uint8 { return s.portBIn }
func (s *testVIASocket) ReadCA1() bool    { return s.ca1 }
func (s *testVIASocket) ReadCA2() bool    { return s.ca2In }
func (s *testVIASocket) ReadCB1() bool    { return s.cb1In }
func (s *testVIASocket) ReadCB2() bool    { return s.cb2In }
func (s *testVIASocket) ReadPB6() bool    { return s.pb6 }

func (s *testVIASocket) WriteCA2(v bool) {
	s.ca2Out = v
	s.ca2History = append(s.ca2History, v)
}

func (s *testVIASocket) WriteCB1(v bool) {
	prev := s.cb1Out
	s.cb1Out = v
	s.cb1History = append(s.cb1History, v)
	if s.onCB1Edge != nil && prev != v {
		s.onCB1Edge(v)
	}
}

func (s *testVIASocket) WriteCB2(v bool) {
	s.cb2Out = v
	s.cb2History = append(s.cb2History, v)
}

func (s *testVIASocket) SignalPRA(v uint8) { s.praOut = v }
func (s *testVIASocket) SignalPRB(v uint8) {
	s.prbOut = v
	s.prbHistory = append(s.prbHistory, v)
}
func (s *testVIASocket) SignalDDRA(v uint8) { s.ddraOut = v }
func (s *testVIASocket) SignalDDRB(v uint8) { s.ddrbOut = v }
func (s *testVIASocket) SignalPCR(v uint8)  { s.pcrOut = v }

func (s *testVIASocket) IRQTrigger() {
	s.irqLine = true
	s.irqTriggers++
}

func (s *testVIASocket) IRQClearTrigger() {
	s.irqLine = false
	s.irqClears++
}

// TestTimer1OneShotTimingAndNoSpuriousWrap verifies:
//   - Exact N+2 Phi2 cycle countdown (latch=3 -> underflow on cycle 5 with counter=0xFFFF)
//   - Writing T1L-H ($07) clears IFR bit 6 without reloading the counter
//   - Reading T1C-L ($04) clears IFR bit 6 and deasserts /IRQ
//   - No spurious second interrupt when the counter wraps 0x0000 -> 0xFFFF 65,536 cycles later
func TestTimer1OneShotTimingAndNoSpuriousWrap(t *testing.T) {
	via, sock := newTestVIA(t)

	via.WriteByte(0x0e, 0x80|ifrT1) // Enable T1 IRQ
	via.WriteByte(0x0b, 0x00)       // One-shot mode, PB7 disabled
	via.WriteByte(0x04, 0x03)       // T1L-L = 3
	via.WriteByte(0x05, 0x00)       // T1C-H = 0 -> load 0x0003, arm one-shot

	// Expected counter sequence across N+2 = 5 Phi2 cycles: 3, 2, 1, 0, 0xFFFF (IRQ!).
	wantCounters := []uint16{3, 2, 1, 0, 0xffff}
	for i, want := range wantCounters {
		via.Emulate()
		// Read T1C-H ($05) and timer0.counter directly before $04 so we don't clear IFR prematurely.
		got := via.timer1.counter
		if got != want {
			t.Fatalf("cycle %d: T1 counter = 0x%04X, want 0x%04X", i+1, got, want)
		}
		wantIRQ := i == len(wantCounters)-1
		if sock.irqLine != wantIRQ {
			t.Fatalf("cycle %d: irqLine = %v, want %v", i+1, sock.irqLine, wantIRQ)
		}
	}

	if gotIFR := via.ReadByte(0x0d); gotIFR != (ifrIRQ | ifrT1) {
		t.Fatalf("IFR = 0x%02X, want 0x%02X", gotIFR, ifrIRQ|ifrT1)
	}

	// Verify writing T1L-H ($07) clears IFR[6] and releases /IRQ without reloading counter!
	curCounter := via.timer1.counter
	via.WriteByte(0x07, 0x12)
	if sock.irqLine {
		t.Fatalf("writing T1L-H ($07) must clear IFR[6] and deassert /IRQ")
	}
	if via.timer1.counter != curCounter {
		t.Fatalf("writing T1L-H ($07) must not reload T1 counter: got 0x%04X, want 0x%04X", via.timer1.counter, curCounter)
	}

	// Step 70,000 more cycles (wrapping past 0x0000 -> 0xFFFF again): one-shot must NEVER re-fire!
	triggersBefore := sock.irqTriggers
	for i := 0; i < 70000; i++ {
		via.Emulate()
	}
	if sock.irqTriggers != triggersBefore || sock.irqLine {
		t.Fatalf("spurious one-shot T1 re-trigger after 65536 wrap: triggers=%d (was %d)", sock.irqTriggers, triggersBefore)
	}
}

// TestTimer1FreeRunningAndPB7SquareWave verifies:
//   - Continuous reload period of exact N+2 Phi2 cycles (for N=2 -> period = 4 cycles)
//   - PB7 driven LOW on T1C-H ($05) write and toggled on every underflow when ACR[7]=1 (even with DDRB=0)
//   - PB7 one-shot pulse (ACR=0x80) returning HIGH on first underflow and staying HIGH thereafter
func TestTimer1FreeRunningAndPB7SquareWave(t *testing.T) {
	via, sock := newTestVIA(t)

	via.WriteByte(0x02, 0x00)                        // DDRB = 0x00 (all inputs — ACR[7] still overrides PB7!)
	via.WriteByte(0x0b, acrT1FreeRun|acrT1PB7Enable) // Free-running + PB7 output enabled
	via.WriteByte(0x04, 0x02)                        // T1L-L = 2 (period = 2 + 2 = 4 cycles)
	via.WriteByte(0x05, 0x00)                        // Start T1 -> PB7 immediately goes LOW

	if (via.ReadByte(0x00) & bit7) != 0 {
		t.Fatalf("PB7 must go LOW immediately upon T1C-H ($05) write")
	}
	if (sock.prbOut & bit7) != 0 {
		t.Fatalf("SignalPRB must reflect PB7 LOW upon T1C-H ($05) write")
	}

	var underflowCycles []int
	var pb7States []bool
	for c := 1; c <= 16; c++ {
		via.Emulate()
		pb7High := (via.ReadByte(0x00) & bit7) != 0
		if (via.ReadByte(0x0d) & ifrT1) != 0 {
			underflowCycles = append(underflowCycles, c)
			pb7States = append(pb7States, pb7High)
			_ = via.ReadByte(0x04) // Clear T1 flag via T1C-L read
		}
	}

	wantCycles := []int{4, 8, 12, 16}
	wantPB7 := []bool{true, false, true, false}
	if len(underflowCycles) != len(wantCycles) {
		t.Fatalf("underflow cycles = %v, want %v", underflowCycles, wantCycles)
	}
	for i := range wantCycles {
		if underflowCycles[i] != wantCycles[i] || pb7States[i] != wantPB7[i] {
			t.Fatalf("event %d: cycle=%d pb7=%v, want cycle=%d pb7=%v",
				i, underflowCycles[i], pb7States[i], wantCycles[i], wantPB7[i])
		}
	}

	// Verify one-shot PB7 pulse (ACR = 0x80): LOW for N+2 cycles, then permanently HIGH.
	via.WriteByte(0x0b, acrT1PB7Enable)
	via.WriteByte(0x04, 0x01) // N = 1 -> 3 cycles
	via.WriteByte(0x05, 0x00)
	if (via.ReadByte(0x00) & bit7) != 0 {
		t.Fatalf("one-shot PB7 must start LOW")
	}
	via.Emulate() // 1
	via.Emulate() // 0
	if (via.ReadByte(0x00) & bit7) != 0 {
		t.Fatalf("one-shot PB7 must remain LOW before underflow")
	}
	via.Emulate() // 0xFFFF -> underflow -> PB7 HIGH
	if (via.ReadByte(0x00) & bit7) == 0 {
		t.Fatalf("one-shot PB7 must return HIGH on underflow")
	}
}

// TestTimer2Phi2OneShotAndPB6PulseCounting verifies:
//   - T2 Phi2 one-shot N+2 cycle delay, T2C-L ($08) read clearing IFR[5] & /IRQ, and no wrap re-trigger
//   - T2 PB6 pulse-counting mode (ACR[5]=1) firing on the exact (N+1)-th negative PB6 transition
func TestTimer2Phi2OneShotAndPB6PulseCounting(t *testing.T) {
	via, sock := newTestVIA(t)

	via.WriteByte(0x0e, 0x80|ifrT2)
	via.WriteByte(0x08, 0x02) // T2L-L = 2
	via.WriteByte(0x09, 0x00) // T2C-H = 0 -> N+2 = 4 Phi2 cycles

	for c := 1; c <= 4; c++ {
		via.Emulate()
		want := c == 4
		if sock.irqLine != want {
			t.Fatalf("Phi2 cycle %d: irqLine = %v, want %v", c, sock.irqLine, want)
		}
	}
	_ = via.ReadByte(0x08) // Reading T2C-L must clear IFR[5] AND update /IRQ!
	if sock.irqLine {
		t.Fatalf("reading T2C-L ($08) must release /IRQ when no other flags are pending")
	}

	// Free-run 66,000 cycles: T2 must not re-fire in one-shot mode.
	before := sock.irqTriggers
	for i := 0; i < 66000; i++ {
		via.Emulate()
	}
	if sock.irqTriggers != before {
		t.Fatalf("T2 re-triggered spuriously on 16-bit wrap")
	}

	// Switch to PB6 pulse-counting mode (ACR[5]=1), latch N = 2 -> fires on 3rd (N+1) falling edge of PB6.
	sock.pb6 = true
	via.Emulate()
	via.WriteByte(0x0b, acrT2PulsePB6)
	via.WriteByte(0x08, 0x02)
	via.WriteByte(0x09, 0x00)
	via.Emulate() // Synchronous Phi2 load cycle (counter = 2, 0 PB6 edges consumed)

	for pulse := 1; pulse <= 3; pulse++ {
		// Idle cycles without falling edge must not decrement T2.
		via.Emulate()
		via.Emulate()
		if sock.irqLine {
			t.Fatalf("T2 fired early before falling edge %d", pulse)
		}
		// Falling edge on PB6 (true -> false)
		sock.pb6 = false
		via.Emulate()
		want := pulse == 3
		if sock.irqLine != want {
			t.Fatalf("PB6 falling edge %d: irqLine = %v, want %v", pulse, sock.irqLine, want)
		}
		// Rising edge (false -> true) must be ignored
		sock.pb6 = true
		via.Emulate()
	}
}

// TestPortALatchingAndHandshakeVsNoHandshake verifies:
//   - ACR[0]=0: transparent live Port A reads
//   - ACR[0]=1: Port A latched on active CA1 edge, frozen while IFR[CA1]=1 (even across subsequent CA1 edges),
//     without overwriting ORA (ReadPRA)
//   - Reading $0F (IRA_NH) returns latched data without clearing IFR[CA1], whereas $01 (IRA) clears IFR[CA1]
func TestPortALatchingAndHandshakeVsNoHandshake(t *testing.T) {
	via, sock := newTestVIA(t)

	via.WriteByte(0x03, 0x00)       // DDRA = 0x00 (all inputs)
	via.WriteByte(0x0f, 0xaa)       // ORA = 0xAA (must never be overwritten by input latching!)
	via.WriteByte(0x0b, acrPALatch) // Enable Port A latching (ACR bit 0 = 1)
	via.WriteByte(0x0c, 0x00)       // CA1 active on falling edge

	// While IFR[CA1] == 0, latch is transparent.
	sock.portAIn = 0x34
	if got := via.ReadByte(0x0f); got != 0x34 {
		t.Fatalf("transparent Port A read = 0x%02X, want 0x34", got)
	}

	// Active falling edge on CA1 latches 0x5A and sets IFR[CA1].
	sock.portAIn = 0x5a
	sock.ca1 = false
	via.Emulate()

	if via.ReadPRA() != 0xaa {
		t.Fatalf("ORA was corrupted by input latching: got 0x%02X, want 0xAA", via.ReadPRA())
	}

	// Change external pins AND trigger a second CA1 edge before CPU reads $01: latch must stay frozen at 0x5A!
	sock.portAIn = 0x99
	sock.ca1 = true
	via.Emulate()
	sock.ca1 = false
	via.Emulate()

	// Reading $0F (no handshake) returns 0x5A and leaves IFR[CA1] set!
	if got := via.ReadByte(0x0f); got != 0x5a {
		t.Fatalf("IRA_NH ($0F) = 0x%02X, want latched 0x5A", got)
	}
	if (via.ReadByte(0x0d) & ifrCA1) == 0 {
		t.Fatalf("reading $0F must NOT clear IFR[CA1]")
	}

	// Reading $01 (with handshake) returns 0x5A AND clears IFR[CA1], unfreezing the latch!
	if got := via.ReadByte(0x01); got != 0x5a {
		t.Fatalf("IRA ($01) = 0x%02X, want latched 0x5A", got)
	}
	if (via.ReadByte(0x0d) & ifrCA1) != 0 {
		t.Fatalf("reading $01 must clear IFR[CA1]")
	}
	if got := via.ReadByte(0x0f); got != 0x99 {
		t.Fatalf("after clearing IFR[CA1], Port A must follow live pins 0x99, got 0x%02X", got)
	}
}

// TestPortBLatchingAndORBOutputReadAsymmetry verifies:
//   - ACR[1]=1 enables Port B input latching on CB1 active edge
//   - Output pins (DDRB=1) ALWAYS read live ORB directly, while input pins (DDRB=0) read the frozen irbLatch
func TestPortBLatchingAndORBOutputReadAsymmetry(t *testing.T) {
	via, sock := newTestVIA(t)

	via.WriteByte(0x02, 0xf0)       // DDRB: high nibble output, low nibble input
	via.WriteByte(0x00, 0xa0)       // ORB = 0xA0
	via.WriteByte(0x0b, acrPBLatch) // ACR bit 1 = 1 (Port B latching enabled)
	via.WriteByte(0x0c, 0x00)       // CB1 falling edge

	// Falling edge on CB1 latches low nibble 0x05.
	sock.portBIn = 0x05
	sock.cb1In = false
	via.Emulate()

	// Change external pins to 0x0F, and update ORB via internal state / write:
	// Note: writing $00 clears IFR[CB1], so first verify live ORB vs latched input when ORB was 0xA0 and pins changed to 0x0F.
	sock.portBIn = 0x0f
	via.Emulate()

	// Read $00: high nibble from ORB (0xA0), low nibble from frozen irbLatch (0x05) -> 0xA5, and clears IFR[CB1]!
	if got := via.ReadByte(0x00); got != 0xa5 {
		t.Fatalf("IRB ($00) = 0x%02X, want 0xA5 (ORB 0xA0 | latched 0x05)", got)
	}
	if (via.ReadByte(0x0d) & ifrCB1) != 0 {
		t.Fatalf("reading IRB ($00) must clear IFR[CB1]")
	}
	// Next read sees live low nibble 0x0F -> 0xAF.
	if got := via.ReadByte(0x00); got != 0xaf {
		t.Fatalf("unlatched IRB ($00) = 0x%02X, want 0xAF", got)
	}
}

// TestCentralizedIRQController verifies multi-source IRQ holding, IFR/IER masking, and bit 7 semantics.
func TestCentralizedIRQController(t *testing.T) {
	via, sock := newTestVIA(t)

	// Enable both T1 and T2 interrupts; IER bit 7 must always read as 1.
	via.WriteByte(0x0e, 0x80|ifrT1|ifrT2)
	if gotIER := via.ReadByte(0x0e); gotIER != (0x80 | ifrT1 | ifrT2) {
		t.Fatalf("IER = 0x%02X, want 0x%02X", gotIER, 0x80|ifrT1|ifrT2)
	}

	via.WriteByte(0x04, 0x01)
	via.WriteByte(0x05, 0x00) // T1 fires in 3 cycles
	via.WriteByte(0x08, 0x01)
	via.WriteByte(0x09, 0x00) // T2 fires in 3 cycles

	for i := 0; i < 3; i++ {
		via.Emulate()
	}
	if !sock.irqLine {
		t.Fatalf("expected /IRQ asserted when T1 and T2 underflow")
	}

	// Reading T1C-L ($04) clears T1, but T2 is STILL pending -> /IRQ MUST remain asserted!
	_ = via.ReadByte(0x04)
	if !sock.irqLine {
		t.Fatalf("/IRQ was cleared prematurely while T2 interrupt was still active!")
	}

	// Disabling T2 in IER ($0E) without clearing IFR[5] must deassert /IRQ, and IFR bit 7 must become 0!
	via.WriteByte(0x0e, ifrT2) // bit 7 = 0 -> clear T2 enable
	if sock.irqLine {
		t.Fatalf("disabling T2 in IER must deassert /IRQ")
	}
	if gotIFR := via.ReadByte(0x0d); gotIFR != ifrT2 {
		t.Fatalf("IFR with disabled pending T2 = 0x%02X, want 0x%02X (bit 7 must be 0)", gotIFR, ifrT2)
	}

	// Re-enabling T2 in IER ($0E) while IFR[5] is still 1 must immediately re-assert /IRQ!
	via.WriteByte(0x0e, 0x80|ifrT2)
	if !sock.irqLine {
		t.Fatalf("re-enabling T2 in IER with pending IFR[5] must assert /IRQ")
	}

	// Clearing T2 via IFR ($0D) write (with bit 7 set in data, which must be ignored) must release /IRQ!
	via.WriteByte(0x0d, 0x80|ifrT2)
	if sock.irqLine || via.ReadByte(0x0d) != 0x00 {
		t.Fatalf("clearing T2 via IFR ($0D) failed: irq=%v IFR=0x%02X", sock.irqLine, via.ReadByte(0x0d))
	}
}

// TestCA2AndCB2AllPCRModes verifies input edge modes, independent interrupts,
// read/write CA2 vs write-only CB2 handshake & 1-cycle pulse modes, and manual low/high outputs.
func TestCA2AndCB2AllPCRModes(t *testing.T) {
	via, sock := newTestVIA(t)

	// 1. Independent interrupt input modes: CA2 neg independent (PCR[3:1]=001 -> 0x02), CB2 pos independent (PCR[7:5]=011 -> 0x60).
	sock.ca2In = true
	sock.cb2In = false
	via.Reset()
	via.WriteByte(0x0c, 0x62)

	sock.ca2In = false // falling edge -> IFR[CA2]
	sock.cb2In = true  // rising edge -> IFR[CB2]
	via.Emulate()
	if got := via.ReadByte(0x0d); (got & (ifrCA2 | ifrCB2)) != (ifrCA2 | ifrCB2) {
		t.Fatalf("independent CA2/CB2 flags not set: IFR=0x%02X", got)
	}
	// Accessing $01 and $00 must NOT clear independent CA2/CB2 flags!
	_ = via.ReadByte(0x01)
	_ = via.ReadByte(0x00)
	if got := via.ReadByte(0x0d); (got & (ifrCA2 | ifrCB2)) != (ifrCA2 | ifrCB2) {
		t.Fatalf("independent CA2/CB2 flags were wrongly cleared by port read: IFR=0x%02X", got)
	}
	via.WriteByte(0x0d, ifrCA2|ifrCB2)

	// 2. Handshake output modes: CA2 = 100 (0x08), CB2 = 100 (0x80), CA1/CB1 falling edge.
	sock.ca1 = true
	sock.cb1In = true
	via.Emulate()
	via.WriteByte(0x0c, 0x88)
	if !sock.ca2Out || !sock.cb2Out {
		t.Fatalf("entering handshake mode must idle CA2/CB2 HIGH")
	}

	// Reading $0F (no handshake) must NOT pull CA2 low; reading $01 MUST pull CA2 low!
	_ = via.ReadByte(0x0f)
	if !sock.ca2Out {
		t.Fatalf("reading $0F must not trigger CA2 handshake")
	}
	_ = via.ReadByte(0x01)
	if sock.ca2Out {
		t.Fatalf("reading $01 must pull CA2 LOW in handshake mode")
	}
	sock.ca1 = false // Active CA1 edge restores CA2 HIGH
	via.Emulate()
	if !sock.ca2Out {
		t.Fatalf("active CA1 edge must restore CA2 HIGH")
	}

	// Reading $00 (IRB) must NOT pull CB2 low on MOS 6522 — only WRITING $00 (ORB) pulls CB2 low!
	_ = via.ReadByte(0x00)
	if !sock.cb2Out {
		t.Fatalf("reading IRB ($00) must NOT trigger CB2 handshake output on MOS 6522")
	}
	via.WriteByte(0x00, 0x12)
	if sock.cb2Out {
		t.Fatalf("writing ORB ($00) must pull CB2 LOW in handshake mode")
	}
	sock.cb1In = false // Active CB1 edge restores CB2 HIGH
	via.Emulate()
	if !sock.cb2Out {
		t.Fatalf("active CB1 edge must restore CB2 HIGH")
	}

	// 3. Pulse output modes: CA2 = 101 (0x0A), CB2 = 101 (0xA0) -> LOW for 1 Phi2 cycle.
	via.WriteByte(0x0c, 0xaa)
	_ = via.ReadByte(0x01)
	via.WriteByte(0x00, 0x34)
	if sock.ca2Out || sock.cb2Out {
		t.Fatalf("CA2 and CB2 must go LOW immediately on pulse trigger")
	}
	via.Emulate()
	if !sock.ca2Out || !sock.cb2Out {
		t.Fatalf("CA2 and CB2 must return HIGH after 1 Phi2 cycle")
	}

	// 4. Manual output LOW (110 -> 0xCC) and HIGH (111 -> 0xEE).
	via.WriteByte(0x0c, 0xcc)
	if sock.ca2Out || sock.cb2Out {
		t.Fatalf("manual LOW failed: ca2=%v cb2=%v", sock.ca2Out, sock.cb2Out)
	}
	via.WriteByte(0x0c, 0xee)
	if !sock.ca2Out || !sock.cb2Out {
		t.Fatalf("manual HIGH failed: ca2=%v cb2=%v", sock.ca2Out, sock.cb2Out)
	}
}

// TestShiftRegisterAllModes verifies:
//   - External CB1 clock modes 3 (shift-in) and 7 (shift-out) across multiple consecutive bytes
//   - Phi2/2 internal clock modes 2 (shift-in) and 6 (shift-out) with CB1 clock output
//   - T2 8-bit rate modes 1 (shift-in), 5 (shift-out), and Mode 4 continuous free-running recirculation
func TestShiftRegisterAllModes(t *testing.T) {
	// --- 1. Mode 3: External CB1 Shift-In (2 consecutive bytes to verify re-arming on $0A read) ---
	via, sock := newTestVIA(t)
	via.WriteByte(0x0e, 0x80|ifrSR)
	via.WriteByte(0x0b, srModeInExtCB1<<2) // Mode 3

	for _, wantByte := range []uint8{0xa5, 0x3c} {
		for bit := 7; bit >= 0; bit-- {
			sock.cb1In = false
			sock.cb2In = ((wantByte >> uint(bit)) & 1) != 0
			via.Emulate()
			sock.cb1In = true // Rising edge clocks bit into SR
			via.Emulate()
		}
		if !sock.irqLine || (via.ReadByte(0x0d)&ifrSR) == 0 {
			t.Fatalf("Mode 3 failed to set IFR[SR] after 8 external CB1 clocks for 0x%02X", wantByte)
		}
		got := via.ReadByte(0x0a) // Reading SR must return byte, clear IFR[SR], and re-arm for next byte!
		if got != wantByte {
			t.Fatalf("Mode 3 shifted in 0x%02X, want 0x%02X", got, wantByte)
		}
		if sock.irqLine {
			t.Fatalf("reading SR ($0A) must clear IFR[SR] and deassert /IRQ")
		}
	}

	// --- 2. Mode 7: External CB1 Shift-Out ---
	via, sock = newTestVIA(t)
	via.WriteByte(0x0b, srModeOutExtCB1<<2) // Mode 7
	via.WriteByte(0x0a, 0xd2)               // 1101_0010
	var outByte uint8
	for i := 0; i < 8; i++ {
		sock.cb1In = false
		via.Emulate()
		sock.cb1In = true
		via.Emulate()
		outByte <<= 1
		if sock.cb2Out {
			outByte |= 1
		}
	}
	if outByte != 0xd2 || (via.ReadByte(0x0d)&ifrSR) == 0 {
		t.Fatalf("Mode 7 shifted out 0x%02X (want 0xD2), IFR=0x%02X", outByte, via.ReadByte(0x0d))
	}
	if gotRecirc := via.ReadByte(0x0a); gotRecirc != 0xd2 {
		t.Fatalf("Mode 7 must recirculate SR back to 0xD2, got 0x%02X", gotRecirc)
	}

	// --- 3. Mode 6 & Mode 2: Phi2/2 Internal CB1 Clock Shift-Out & Shift-In ---
	via, sock = newTestVIA(t)
	var sampledOnCB1Rising uint8
	var risingCount int
	sock.onCB1Edge = func(rising bool) {
		if rising {
			sampledOnCB1Rising = (sampledOnCB1Rising << 1)
			if sock.cb2Out {
				sampledOnCB1Rising |= 1
			}
			risingCount++
		}
	}
	via.WriteByte(0x0b, srModeOutPhi2<<2) // Mode 6
	via.WriteByte(0x0a, 0x96)             // Triggers 8 bits -> 16 Phi2 cycles
	for i := 0; i < 20; i++ {
		via.Emulate()
	}
	if risingCount != 8 || sampledOnCB1Rising != 0x96 || (via.ReadByte(0x0d)&ifrSR) == 0 {
		t.Fatalf("Mode 6: rising=%d data=0x%02X (want 8, 0x96), IFR=0x%02X", risingCount, sampledOnCB1Rising, via.ReadByte(0x0d))
	}

	// Mode 2: feed bits on CB1 falling edge, sampled by VIA on CB1 rising edge.
	via, sock = newTestVIA(t)
	const feedByte = uint8(0x6b)
	bitIdx := 7
	sock.onCB1Edge = func(rising bool) {
		if !rising && bitIdx >= 0 {
			sock.cb2In = ((feedByte >> uint(bitIdx)) & 1) != 0
			bitIdx--
		}
	}
	via.WriteByte(0x0b, srModeInPhi2<<2) // Mode 2
	_ = via.ReadByte(0x0a)               // Trigger 8-bit shift-in
	for i := 0; i < 16; i++ {
		via.Emulate()
	}
	if (via.ReadByte(0x0d) & ifrSR) == 0 {
		t.Fatalf("Mode 2 did not assert IFR[SR] after 16 Phi2 cycles")
	}
	// Switch to disabled before reading SR so reading $0A doesn't start a second transfer.
	via.WriteByte(0x0b, 0x00)
	if got := via.ReadByte(0x0a); got != feedByte {
		t.Fatalf("Mode 2 shifted in 0x%02X, want 0x%02X", got, feedByte)
	}

	// --- 4. Mode 5 (T2 Shift-Out) & Mode 4 (T2 Free-Running Shift-Out) ---
	via, sock = newTestVIA(t)
	var mode4Bits []bool
	sock.onCB1Edge = func(rising bool) {
		if rising {
			mode4Bits = append(mode4Bits, sock.cb2Out)
		}
	}
	via.WriteByte(0x08, 0x01)                  // T2L-L = 1 -> half-period = 3 cycles, full bit = 6 cycles
	via.WriteByte(0x09, 0x00)                  // Load T2
	via.WriteByte(0x0b, srModeOutFreeRunT2<<2) // Mode 4 (free-running)
	via.WriteByte(0x0a, 0x81)                  // 1000_0001 -> repeats indefinitely!

	for i := 0; i < 24*6+10; i++ {
		via.Emulate()
	}
	if len(mode4Bits) < 24 {
		t.Fatalf("Mode 4 produced only %d bits, expected continuous free-running >= 24 bits", len(mode4Bits))
	}
	if (via.ReadByte(0x0d) & ifrSR) != 0 {
		t.Fatalf("Mode 4 free-running must NEVER set IFR[SR]")
	}
	for b := 0; b < 3; b++ {
		var got uint8
		for k := 0; k < 8; k++ {
			got <<= 1
			if mode4Bits[b*8+k] {
				got |= 1
			}
		}
		if got != 0x81 {
			t.Fatalf("Mode 4 recirculated byte %d = 0x%02X, want 0x81", b, got)
		}
	}
}

// TestResetSynchronizesSocketOutputs verifies that VIA.Reset() restores and propagates all output lines
// (PRA, PRB/PB7, DDRA, DDRB, PCR, CA2, CB1, CB2, and /IRQ) to the bound socket even if Reset() occurs
// mid-transfer while CB1, CB2, CA2, PB7, and /IRQ are all driven LOW/active.
func TestResetSynchronizesSocketOutputs(t *testing.T) {
	via, sock := newTestVIA(t)

	// Drive every register and external line away from its reset state:
	// - DDRA/DDRB/PRA/PRB non-zero, T1 driving PB7 LOW
	// - CA2 manual LOW (PCR[3:1] = 110 -> 0x0C)
	// - SR Mode 6 (Phi2/2 shift-out) mid-bit so internal CB1 is LOW and CB2 is LOW (shifting 0x00)
	// - Pending enabled T1 interrupt asserting /IRQ
	via.WriteByte(0x03, 0xff) // DDRA
	via.WriteByte(0x01, 0x55) // ORA
	via.WriteByte(0x02, 0xff) // DDRB
	via.WriteByte(0x00, 0x7f) // ORB
	via.WriteByte(0x0c, 0x0c) // CA2 manual LOW
	via.WriteByte(0x0e, 0x80|ifrT1)
	via.WriteByte(0x0b, acrT1PB7Enable|(srModeOutPhi2<<2))
	via.WriteByte(0x04, 0x00)
	via.WriteByte(0x05, 0x00) // T1 underflows in 2 cycles, PB7 starts LOW

	via.Emulate() // Cycle 1
	via.Emulate() // Cycle 2 -> T1 underflows -> /IRQ asserted!

	// Now start an SR shift of 0x00 and step 1 Phi2 cycle so CB1 goes LOW and CB2 goes LOW!
	via.WriteByte(0x0a, 0x00)
	via.Emulate()
	if sock.cb1Out || sock.cb2Out || sock.ca2Out || !sock.irqLine {
		t.Fatalf("pre-reset setup unexpected: cb1=%v cb2=%v ca2=%v irq=%v",
			sock.cb1Out, sock.cb2Out, sock.ca2Out, sock.irqLine)
	}

	// Execute hardware Reset() mid-clock!
	via.Reset()

	if sock.ddraOut != 0 || sock.praOut != 0 || sock.ddrbOut != 0 || sock.prbOut != 0 || sock.pcrOut != 0 {
		t.Fatalf("Reset did not synchronize port/control registers to socket: ddra=%#x pra=%#x ddrb=%#x prb=%#x pcr=%#x",
			sock.ddraOut, sock.praOut, sock.ddrbOut, sock.prbOut, sock.pcrOut)
	}
	if !sock.ca2Out || !sock.cb1Out || !sock.cb2Out {
		t.Fatalf("Reset did not release control lines HIGH on socket: ca2=%v cb1=%v cb2=%v",
			sock.ca2Out, sock.cb1Out, sock.cb2Out)
	}
	if sock.irqLine {
		t.Fatalf("Reset did not clear /IRQ on socket")
	}
}

// TestPB6ContinuousSamplingNoFalseEdgeOnModeSwitch verifies that PB6 transitions occurring while
// ACR[5]=0 (Phi2 timer mode) are tracked continuously so enabling ACR[5]=1 later does not produce
// a stale negative edge.
func TestPB6ContinuousSamplingNoFalseEdgeOnModeSwitch(t *testing.T) {
	via, sock := newTestVIA(t)

	// Start in Phi2 mode (ACR[5] = 0) with PB6 HIGH, then drop PB6 LOW while still in Phi2 mode.
	sock.pb6 = true
	via.Emulate()
	sock.pb6 = false
	via.Emulate()

	// Switch T2 to PB6 pulse-counting mode (ACR[5] = 1) and load counter = 0x0000
	// (a single false negative edge would immediately underflow 0x0000 -> 0xFFFF and set IFR[5]!).
	via.WriteByte(0x0b, acrT2PulsePB6)
	via.WriteByte(0x08, 0x00)
	via.WriteByte(0x09, 0x00)
	for i := 0; i < 5; i++ {
		via.Emulate()
	}
	if via.timer2.counter != 0x0000 || (via.ReadByte(0x0d)&ifrT2) != 0 {
		t.Fatalf("spurious PB6 edge after ACR[5] mode switch: counter=0x%04X IFR=0x%02X",
			via.timer2.counter, via.ReadByte(0x0d))
	}

	// Now generate a genuine HIGH -> LOW edge on PB6: T2 must underflow immediately!
	sock.pb6 = true
	via.Emulate()
	sock.pb6 = false
	via.Emulate()
	if (via.ReadByte(0x0d) & ifrT2) == 0 {
		t.Fatalf("genuine PB6 negative edge did not trigger T2 underflow")
	}
}

// TestCB1InternalToExternalModeTransition verifies that switching ACR[4:2] from an internal SR clock mode
// (while internal CB1 is mid-cycle LOW) directly to an external CB1 mode (or disabled mode):
//  1. Releases CB1 HIGH on the socket
//  2. Re-synchronizes lastCB1 with the external CB1 pin so no false CB1 IRQ or spurious shift occurs.
func TestCB1InternalToExternalModeTransition(t *testing.T) {
	via, sock := newTestVIA(t)

	// External bus pulls CB1 LOW (or holds steady HIGH — test both!).
	// Case A: external CB1 is held LOW while internal clock was active, PCR[4]=0 (falling edge active).
	sock.cb1In = false
	via.Reset()

	via.WriteByte(0x0b, srModeOutPhi2<<2) // Mode 6 (internal Phi2/2 clock)
	via.WriteByte(0x0a, 0xaa)
	via.Emulate() // 1 half-cycle: internal cb1Out is now LOW!
	if sock.cb1Out {
		t.Fatalf("expected internal CB1 LOW after first half-cycle")
	}

	// Switch directly from Mode 6 (internal clock) to Mode 3 (external CB1 shift-in) while external cb1In == false!
	via.WriteByte(0x0b, srModeInExtCB1<<2)
	if !sock.cb1Out {
		t.Fatalf("leaving internal SR clock mode must release CB1 HIGH on the socket")
	}

	// Stepping Emulate() with external cb1In steady LOW must NOT trigger a false falling-edge IFR[CB1]!
	via.Emulate()
	via.Emulate()
	if (via.ReadByte(0x0d) & ifrCB1) != 0 {
		t.Fatalf("spurious IFR[CB1] falling edge after switching from internal to external CB1 mode")
	}

	// Case B: external CB1 is steady HIGH when switching from internal CB1 (while internal cb1Out was LOW) to Mode 3:
	// must NOT produce a spurious rising-edge shift bit!
	sock.cb1In = true
	via.WriteByte(0x0b, srModeOutPhi2<<2)
	via.WriteByte(0x0a, 0x55)
	via.Emulate() // internal cb1Out is LOW
	via.WriteByte(0x0b, srModeInExtCB1<<2)
	via.Emulate()
	via.Emulate()
	if via.shiftRegister.shiftCounter != 0 {
		t.Fatalf("spurious external CB1 rising edge shifted %d bits on mode switch, want 0", via.shiftRegister.shiftCounter)
	}
}

// TestPortATransparentLatchTracksLivePins verifies that, while input latching is disabled (ACR[0]=0),
// the internal Port A latch keeps tracking the live external pad levels across Phi2 cycles, so a read
// reflects pin changes that happened in earlier cycles (not just in the same cycle as the read).
// This is the transparent-latch behaviour restored in stepControlLines().
func TestPortATransparentLatchTracksLivePins(t *testing.T) {
	via, sock := newTestVIA(t)

	via.WriteByte(0x03, 0x00) // DDRA = 0x00 (all inputs)
	via.WriteByte(0x0b, 0x00) // ACR[0]=0: latching disabled -> transparent latch
	via.WriteByte(0x0c, 0x00) // PCR: CA1 active on falling edge (no edge will be generated here)

	// Drive live pins and step a Phi2 cycle so the transparent latch refreshes via stepControlLines().
	sock.portAIn = 0x3c
	via.Emulate()

	// Change pins again, step another cycle WITHOUT reading, then read: the latch must have
	// been refreshed by the Emulate() calls, not only by the read itself.
	sock.portAIn = 0x96
	via.Emulate()
	via.Emulate()

	// Read $0F: even if the read path did not refresh, the latch already tracked 0x96.
	if got := via.ReadByte(0x0f); got != 0x96 {
		t.Fatalf("transparent Port A read = 0x%02X, want 0x96 (live pins)", got)
	}

	// Confirm the latch is genuinely updated by stepControlLines(): change pins, step a cycle,
	// then peek the internal latch directly (without a read that could mask the refresh).
	sock.portAIn = 0x5a
	via.Emulate()
	if via.iraLatch != 0x5a {
		t.Fatalf("iraLatch after Emulate() = 0x%02X, want 0x5a (transparent latch must track live pins)", via.iraLatch)
	}
}

// TestPortBTransparentLatchTracksLivePins verifies that, while input latching is disabled (ACR[1]=0),
// the internal Port B latch keeps tracking the live external pad levels across Phi2 cycles in
// external-CB1 mode. This mirrors TestPortATransparentLatchTracksLivePins for the Port B path.
func TestPortBTransparentLatchTracksLivePins(t *testing.T) {
	via, sock := newTestVIA(t)

	via.WriteByte(0x02, 0x00) // DDRB = 0x00 (all inputs)
	via.WriteByte(0x0b, 0x00) // ACR[1]=0: latching disabled -> transparent latch
	via.WriteByte(0x0c, 0x00) // PCR: CB1 active on falling edge; SR disabled (external CB1 mode)

	// Drive live pins and step a Phi2 cycle so the transparent latch refreshes via stepControlLines().
	sock.portBIn = 0x3c
	via.Emulate()

	// Change pins, step a cycle WITHOUT reading, then peek the internal latch directly.
	sock.portBIn = 0x96
	via.Emulate()
	via.Emulate()
	if via.irbLatch != 0x96 {
		t.Fatalf("irbLatch after Emulate() = 0x%02X, want 0x96 (transparent latch must track live pins)", via.irbLatch)
	}

	// A read must reflect the tracked value.
	sock.portBIn = 0x5a
	via.Emulate()
	if got := via.ReadByte(0x00); got != 0x5a {
		t.Fatalf("transparent Port B read ($00) = 0x%02X, want 0x5a (live pins)", got)
	}
}

// TestPortBFrozenLatchNotRefreshedByLivePins verifies the complementary behaviour: when latching is
// enabled (ACR[1]=1) and an unread CB1 flag freezes the latch (IFR[CB1]=1), live Port B pin changes
// must NOT leak into irbLatch via stepControlLines(). The frozen value must survive across cycles.
func TestPortBFrozenLatchNotRefreshedByLivePins(t *testing.T) {
	via, sock := newTestVIA(t)

	via.WriteByte(0x02, 0x00)       // DDRB = 0x00 (all inputs)
	via.WriteByte(0x0b, acrPBLatch) // ACR[1]=1: latching enabled
	via.WriteByte(0x0c, 0x00)       // CB1 active on falling edge

	// Active falling edge latches 0x42 and sets IFR[CB1] (freezing the latch).
	sock.portBIn = 0x42
	sock.cb1In = false
	via.Emulate()
	if (via.ReadByte(0x0d) & ifrCB1) == 0 {
		t.Fatalf("expected IFR[CB1] set after active CB1 edge")
	}

	// With the latch frozen, live pin changes plus several Phi2 cycles must NOT touch irbLatch.
	sock.portBIn = 0xc3
	via.Emulate()
	via.Emulate()
	if via.irbLatch != 0x42 {
		t.Fatalf("irbLatch = 0x%02X while frozen, want 0x42 (frozen latch must ignore live pins)", via.irbLatch)
	}
	// A read must still return the frozen value.
	if got := via.ReadByte(0x00); got != 0x42 {
		t.Fatalf("IRB ($00) while frozen = 0x%02X, want 0x42", got)
	}
	// Reading $00 cleared IFR[CB1]; now the latch unfreezes and must track live pins again.
	sock.portBIn = 0x7e
	via.Emulate()
	if via.irbLatch != 0x7e {
		t.Fatalf("irbLatch = 0x%02X after unfreeze, want 0x7e (live pins)", via.irbLatch)
	}
}

// TestPortAIndependentLatchFreezeUnfreeze verifies that the CA1-independent-interrupt variant
// (PCR bit 0 = 1) still freezes the Port A latch on the active edge and that the transparent
// refresh resumes only after IFR[CA1] is cleared.
func TestPortAIndependentLatchFreezeUnfreeze(t *testing.T) {
	via, sock := newTestVIA(t)

	via.WriteByte(0x03, 0x00)       // DDRA = 0x00 (all inputs)
	via.WriteByte(0x0b, acrPALatch) // ACR[0]=1: latching enabled
	// PCR bit 0 = 1 -> CA1 active on RISING edge. Keep CA2 as input so $01 read does not handshake.
	via.WriteByte(0x0c, 0x01)

	// Start CA1 LOW so the subsequent HIGH is a genuine rising edge (newTestVIA/Reset leave CA1 HIGH).
	sock.ca1 = false
	sock.portAIn = 0x11
	via.Emulate() // transparent: latch tracks 0x11

	// Rising edge on CA1 latches 0x22 and sets IFR[CA1].
	sock.portAIn = 0x22
	sock.ca1 = true
	via.Emulate()
	if (via.ReadByte(0x0d) & ifrCA1) == 0 {
		t.Fatalf("expected IFR[CA1] set after rising CA1 edge")
	}

	// Frozen: live changes + cycles must not update the latch.
	sock.portAIn = 0x88
	via.Emulate()
	via.Emulate()
	if via.iraLatch != 0x22 {
		t.Fatalf("iraLatch = 0x%02X while frozen, want 0x22", via.iraLatch)
	}

	// Clear IFR[CA1] (independent mode: $01 read does NOT clear it, so clear via $0D write).
	via.WriteByte(0x0d, ifrCA1)
	sock.portAIn = 0x99
	via.Emulate()
	if via.iraLatch != 0x99 {
		t.Fatalf("iraLatch = 0x%02X after unfreeze, want 0x99 (live pins)", via.iraLatch)
	}
}
