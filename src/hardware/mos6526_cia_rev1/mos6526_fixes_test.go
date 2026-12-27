package mos6526

import "testing"

// TestWriteICREnablePendingSource1CycleDelay verifies that enabling the mask of an already
// pending source asserts /IRQ one cycle later, not on the write cycle.
func TestWriteICREnablePendingSource1CycleDelay(t *testing.T) {
	cia, sock := newTestCIA(t)

	cia.SetFlagPin(false) // latch ICR bit 4 with the mask disabled
	if sock.irqLine {
		t.Fatalf("/IRQ must not assert while the source is masked")
	}

	cia.WriteRegister(0x0D, 0x90) // enable /FLAG source
	if sock.irqLine {
		t.Fatalf("/IRQ must not assert on the ICR write cycle")
	}
	cia.Emulate()
	if !sock.irqLine {
		t.Fatalf("expected /IRQ asserted one cycle after the ICR write")
	}
	if got := cia.ReadRegister(0x0D); got != (IRQOccurred | IRQFlagPin) {
		t.Fatalf("ReadRegister(ICR)=%#02x, want 0x90", got)
	}

	// Reading ICR between the write and the next cycle suppresses the delayed /IRQ.
	cia.SetFlagPin(true)
	cia.WriteRegister(0x0D, 0x10) // disable
	cia.SetFlagPin(false)
	cia.WriteRegister(0x0D, 0x90) // enable again with source pending
	_ = cia.ReadRegister(0x0D)
	cia.Emulate()
	if sock.irqLine {
		t.Fatalf("reading ICR before the delayed cycle must suppress /IRQ")
	}
}

// TestTODHourLatchedWhileFrozen verifies that while the TOD is latched (after reading hours),
// repeated hour reads return the latched value until 10ths is read.
func TestTODHourLatchedWhileFrozen(t *testing.T) {
	cia, _ := newTestCIA(t)

	cia.tod.todHalt = false
	cia.tod.todHr = 0x11
	cia.tod.todMin = 0x59
	cia.tod.todSec = 0x59
	cia.tod.tod10ths = 0x09

	if hr := cia.ReadRegister(0x0B); hr != 0x11 {
		t.Fatalf("first hour read=%#02x, want 0x11", hr)
	}
	cia.tod.Update() // 11:59:59.9 AM -> 12:00:00.0 PM while latched
	if hr := cia.ReadRegister(0x0B); hr != 0x11 {
		t.Fatalf("latched hour read=%#02x, want 0x11", hr)
	}
	if tenths := cia.ReadRegister(0x08); tenths != 0x09 {
		t.Fatalf("latched 10ths read=%#02x, want 0x09", tenths)
	}
	if hr := cia.ReadRegister(0x0B); hr != 0x92 {
		t.Fatalf("unlatched hour read=%#02x, want 0x92", hr)
	}
	_ = cia.ReadRegister(0x08)
}

// TestSDRWriteInInputModeDoesNotTransmit verifies that an SDR write in input mode does not queue
// a byte that would be transmitted after switching to output mode.
func TestSDRWriteInInputModeDoesNotTransmit(t *testing.T) {
	cia, sock := newTestCIA(t)

	cia.WriteRegister(0x0C, 0xA5) // input mode (CRA bit 6 = 0)
	if got := cia.ReadRegister(0x0C); got != 0xA5 {
		t.Fatalf("SDR=%#02x, want 0xA5", got)
	}

	cia.WriteRegister(0x04, 2)
	cia.WriteRegister(0x05, 0)
	cia.WriteRegister(0x0E, 0x41) // START | SPMODE=Output
	for i := 0; i < 100; i++ {
		cia.Emulate()
	}
	if len(sock.spOutBits) != 0 || len(sock.cntLevels) != 0 {
		t.Fatalf("input-mode SDR write was transmitted: bits=%d cnt=%d", len(sock.spOutBits), len(sock.cntLevels))
	}
}
