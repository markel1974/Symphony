package ferranti_ula_rev1

import (
	"testing"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// newTestULAWithBank returns a ULA with 128K optionally enabled.
func newTestULAWithBank(t *testing.T, bank128 bool) *ULA {
	u := newTestULA()
	if bank128 {
		u.Set128K(true)
	}
	return u
}

// runToVC advances the ULA until vc >= target.
func runToVC(u *ULA, target int) {
	for u.timing.vc < uint16(target) {
		u.Emulate()
	}
}

// ---------------------------------------------------------------------------
// Test: Memory contention should only apply to $4000-$7FFF (design.md §5.4)
// ---------------------------------------------------------------------------

func TestContendedRAM_OnlyInTargetRange(t *testing.T) {
	// Test that contention is applied for addresses in $4000-$7FFF
	// and not for other addresses.
	tests := []struct {
		name        string
		addr        uint16
		expectDelay bool
	}{
		{"low ROM $0000", 0x0000, false},
		{"low RAM $2000", 0x2000, false},
		{"contended $4000", 0x4000, true},
		{"contended $5FFF", 0x5FFF, true},
		{"contended $7FFF", 0x7FFF, true},
		{"uncontended $8000", 0x8000, false},
		{"uncontended $C000", 0xC000, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fresh ULA for each test case to avoid state leakage
			u := newTestULA()

			// Set up a position where contention would normally apply
			// (T-state 0 in a contended scanline)
			u.timing.hcT = 0
			u.timing.vc = 100

			// Perform a read
			u.Read(tt.addr)

			// Check if a stall was requested
			stalled := u.timing.stallPending || u.timing.stallRemain > 0

			if stalled != tt.expectDelay {
				t.Errorf("Read($%04X): expected stall=%v, got stall=%v",
					tt.addr, tt.expectDelay, stalled)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Test: I/O contention should be blanked during vertical blank
// ---------------------------------------------------------------------------

func TestIODelay_BlankingDuringVBlank(t *testing.T) {
	u := newTestULA()

	// Position ULA in vertical blank (vc >= 192)
	u.timing.vc = 200
	u.timing.hcT = 0

	// Get I/O delay for a port during blanking
	// Should return 0 (no contention) because we're in vblank
	delay := u.contention.IODelay(ModeEvenHigh, u.timing.vc, u.timing.hcT)

	if delay != 0 {
		t.Errorf("IODelay during vblank should be 0, got %d", delay)
	}
}

// ---------------------------------------------------------------------------
// Test: 128K mode should not contended inactive banks
// ---------------------------------------------------------------------------

func TestContendedRAM_128KInactiveBank(t *testing.T) {
	u := newTestULAWithBank(t, true)

	// Set bank 1 as active
	u.SetBank(1)

	// Position in contended region with contention T-state
	u.timing.hcT = 0 // T-state 0 has highest contention
	u.timing.vc = 100

	// Test reads from different memory regions
	tests := []struct {
		name        string
		addr        uint16
		expectDelay bool
		reason      string
	}{
		{
			"active bank 1 at $4000",
			0x4000,
			true,
			"Bank 1 is active, should be contended",
		},
		{
			"inactive bank 0 at $C000",
			0xC000,
			false,
			"Bank 0 is inactive in 128K mode, should not be contended",
		},
		{
			"ROM at $0000",
			0x0000,
			false,
			"ROM is never contended",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fresh ULA for each test case to avoid state leakage
			u := newTestULA()
			u.Set128K(true)
			u.SetBank(1) // Bank 1 is active

			u.timing.hcT = 0
			u.timing.vc = 100

			u.Read(tt.addr)

			stalled := u.timing.stallPending || u.timing.stallRemain > 0

			if stalled != tt.expectDelay {
				t.Errorf("Read($%04X): expected stall=%v (%s), got stall=%v",
					tt.addr, tt.expectDelay, tt.reason, stalled)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Test: Early/Late timing configuration
// ---------------------------------------------------------------------------

func TestTimingInterrupt_EarlyVsLate(t *testing.T) {
	// Test that early timing interrupts 1 T-state earlier

	// Calculate T-state for vc=248, hcT=0 (late interrupt)
	const hcMax = 224
	const interruptLine = 248
	const lateTState = interruptLine*hcMax + 0  // 55552
	const earlyTState = interruptLine*hcMax + 1 // 55553

	// Test early timing: should trigger at 55553 T-states
	u := newTestULA()
	u.SetEarlyTiming(true)

	// Run to just before early interrupt
	for i := 0; i < earlyTState; i++ {
		u.Emulate()
	}

	// At earlyTState-1, early should not have triggered yet
	if u.timing.intActive {
		t.Errorf("Early timing should not have triggered at %d T-states", earlyTState-1)
	}

	// One more T-state should trigger early interrupt
	u.Emulate()

	if !u.timing.intActive {
		t.Errorf("Early timing should trigger at %d T-states", earlyTState)
	}

	// Test late timing: should trigger at 55552 T-states
	u2 := newTestULA()
	u2.SetEarlyTiming(false)

	// Run to just before late interrupt
	for i := 0; i < lateTState; i++ {
		u2.Emulate()
	}

	// At lateTState-1, late should not have triggered yet
	if u2.timing.intActive {
		t.Errorf("Late timing should not have triggered at %d T-states", lateTState-1)
	}

	// One more T-state should trigger late interrupt
	u2.Emulate()

	if !u2.timing.intActive {
		t.Errorf("Late timing should trigger at %d T-states", lateTState)
	}
}

func TestTimingInterrupt_LateTiming(t *testing.T) {
	// Test late timing (default)
	u := newTestULA()
	u.SetEarlyTiming(false)

	// Calculate T-state for vc=248, hcT=0 (late interrupt)
	const hcMax = 224
	const interruptLine = 248
	const lateTState = interruptLine * hcMax // 55552

	// Run to just before the late interrupt point
	for i := 0; i < lateTState; i++ {
		u.Emulate()
	}

	// At lateTState-1, late should not have triggered yet
	if u.timing.intActive {
		t.Errorf("Late timing should not have triggered at %d T-states", lateTState-1)
	}

	// At 55552 T-states (vc=248, hcT=0), late should trigger
	u.Emulate()

	if !u.timing.intActive {
		t.Errorf("Late timing should trigger at %d T-states", lateTState)
	}
}

// ---------------------------------------------------------------------------
// Test: I/O contention mode classification
// ---------------------------------------------------------------------------

func TestIODelay_PortModeClassification(t *testing.T) {
	tests := []struct {
		name     string
		port     uint16
		expected ContentionMode
	}{
		{"port $FE (even, low region)", 0xFE, ModeEvenLow},
		{"port $EF (odd, low region)", 0xEF, ModeOddLow},
		{"port $FB (odd, low region)", 0xFB, ModeOddLow},
		{"port $4000 (even, high region)", 0x4000, ModeEvenHigh},
		{"port $4001 (odd, high region)", 0x4001, ModeOddHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mode := PortMode(tt.port)

			if mode != tt.expected {
				t.Errorf("PortMode($%04X) = %d, expected %d", tt.port, mode, tt.expected)
			}
		})
	}
}
