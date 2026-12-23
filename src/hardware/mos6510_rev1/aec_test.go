package mos6510_rev1

import (
	"testing"
)

// AEC (Address Enable Clear) tests.
//
// On the real 6510 the AEC pin is driven by the CIA: when AEC goes low the
// CPU is disconnected from the bus (a peripheral owns it), reads fail and
// writes are dropped. The model exposes AEC as one of the two input pins
// (RDY and AEC); SetAECLow drives it through the bus mode switch.
//
// Unlike RDY, AEC low does not halt the CPU on a read: the read simply fails
// (no access), and the CPU keeps executing.

const (
	aecTestCode = 0x1000
)

// aecHarness runs a CPU on a flat RAM, starting at the reset vector after the
// 7-cycle reset sequence, mirroring the RDY harness.
type aecHarness struct {
	t     *testing.T
	cpu   *CPU
	banks *mockBanks
	q     *mockQuartz
}

func newAECHarness(t *testing.T, code ...uint8) *aecHarness {
	t.Helper()
	banks := &mockBanks{data: map[uint16]uint8{
		0xfffc: aecTestCode & 0xff, 0xfffd: aecTestCode >> 8,
	}}
	for i, b := range code {
		banks.data[aecTestCode+uint16(i)] = b
	}
	q := &mockQuartz{}
	cpu := NewCPU(nil, nil, "AECTest", 0)
	if err := cpu.Setup(); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if err := cpu.Bind(nil, q, banks); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	cpu.Reset()
	h := &aecHarness{t: t, cpu: cpu, banks: banks, q: q}
	// Run the 7-cycle reset sequence to completion.
	h.runSteps(7)
	return h
}

// step advances one clock cycle.
func (h *aecHarness) step() {
	h.cpu.Emulate()
	h.q.Emulate()
}

// runSteps advances n clock cycles.
func (h *aecHarness) runSteps(n int) {
	for i := 0; i < n; i++ {
		h.step()
	}
}

// TestAEC_LowBusDisconnectedReadsFail verifies that with AEC low the bus is
// disconnected: any read returns 0x00 with ok=false, no matter the RAM content.
func TestAEC_LowBusDisconnectedReadsFail(t *testing.T) {
	h := newAECHarness(t)
	h.cpu.SetAECLow(true)

	// Put a known value in the RAM; with AEC low the CPU must not see it.
	h.banks.data[0x0200] = 0x42

	v, ok := h.cpu.bus.Read(0x0200)
	if v != 0x00 || ok {
		t.Errorf("Read(0x0200) with AEC low = (%#04x, %v), want (0x00, false): bus disconnected", v, ok)
	}

	// The raw RAM still holds the value: the disconnect is only on the bus.
	if raw := h.banks.data[0x0200]; raw != 0x42 {
		t.Errorf("RAM at 0x0200 = %#04x, want 0x42 (raw RAM intact)", raw)
	}
}

// TestAEC_LowWritesDropped verifies that with AEC low writes are dropped: the
// RAM is untouched.
func TestAEC_LowWritesDropped(t *testing.T) {
	h := newAECHarness(t)
	h.cpu.SetAECLow(true)

	h.cpu.bus.Write(0x0300, 0xAA)
	if raw := h.banks.data[0x0300]; raw != 0x00 {
		t.Errorf("RAM at 0x0300 after write with AEC low = %#04x, want 0x00 (write dropped)", raw)
	}
}

// TestAEC_LowNoHaltOnRead verifies that AEC low does NOT halt the CPU (unlike
// RDY): the read fails but the CPU keeps running the saved micro-op.
func TestAEC_LowNoHaltOnRead(t *testing.T) {
	// LDA $0200 abs (AD 00 02), then NOP.
	h := newAECHarness(t, 0xAD, 0x00, 0x02, 0xEA)
	h.cpu.SetAECLow(true)

	// Fetch the opcode (read fails, returns 0): the CPU does not halt, it
	// keeps fetching. Run a few cycles: no halt state must appear.
	h.runSteps(5)
	if h.cpu.savedNext != nil {
		t.Errorf("savedNext = non-nil, want nil: AEC low must not halt the CPU")
	}
	// The bus read function is still the disconnected one.
	if v, ok := h.cpu.bus.Read(0x0200); v != 0x00 || ok {
		t.Errorf("Read with AEC low = (%#04x, %v), want (0x00, false)", v, ok)
	}
}

// TestAEC_HighRestoresNormalBus verifies that driving AEC high... note that
// SetAECLow(false) only clears the flag; the bus mode must be restored with
// SetNormalMode (as the real pin does: AEC high reconnects the bus). Here we
// verify the model's contract: after SetAECLow(false) + SetNormalMode the bus
// is connected again.
func TestAEC_HighRestoresNormalBus(t *testing.T) {
	h := newAECHarness(t, 0xAD, 0x00, 0x02, 0xEA)
	h.cpu.SetAECLow(true)
	if v, ok := h.cpu.bus.Read(0x0200); v != 0x00 || ok {
		t.Fatalf("Read with AEC low = (%#04x, %v), want (0x00, false)", v, ok)
	}

	h.cpu.SetAECLow(false)
	h.cpu.bus.SetNormalMode()
	h.banks.data[0x0200] = 0x11
	v, ok := h.cpu.bus.Read(0x0200)
	if v != 0x11 || !ok {
		t.Errorf("Read after AEC high = (%#04x, %v), want (0x11, true)", v, ok)
	}
}

// TestAEC_ReadDirectBypassesDisconnect verifies that ReadDirect (used for the
// RESET vector) bypasses the AEC disconnect and sees the real RAM.
func TestAEC_ReadDirectBypassesDisconnect(t *testing.T) {
	h := newAECHarness(t)
	h.cpu.SetAECLow(true)
	h.banks.data[0x0500] = 0x77

	if v := h.cpu.bus.ReadDirect(0x0500); v != 0x77 {
		t.Errorf("ReadDirect(0x0500) with AEC low = %#04x, want 0x77 (direct path bypasses disconnect)", v)
	}
}

// TestAEC_ProgramFetchNoProgressWhileLow verifies the end-to-end effect: with
// AEC low the opcode fetch never completes (read fails, ok=false), so the CPU
// makes no progress — it repeats the same micro-op without advancing PC and
// without executing the program. The CPU is NOT locked (AEC low does not halt
// the clock, it just disconnects the bus), but nothing runs until AEC returns
// high and the bus is reconnected.
func TestAEC_ProgramFetchNoProgressWhileLow(t *testing.T) {
	// Program: LDA $0200 abs (AD 00 02). With AEC low the fetch at $1000
	// fails (ok=false), so InstOpINI returns without side effect and the CPU
	// repeats it. PC must not move.
	h := newAECHarness(t, 0xAD, 0x00, 0x02)
	h.cpu.SetAECLow(true)

	pc0 := h.cpu.pc
	h.runSteps(12)
	if h.cpu.pc != pc0 {
		t.Errorf("PC after 12 cycles with AEC low = $%04x, want $%04x (no progress while bus disconnected)", h.cpu.pc, pc0)
	}
	// The CPU is not jammed: AEC low is not a lock.
	if h.cpu.Jammed() {
		t.Errorf("Jammed() = true, want false: AEC low does not lock the CPU, it disconnects the bus")
	}
	// The program was not executed: the LDA operand was not fetched, A stays 0.
	if h.cpu.a != 0x00 {
		t.Errorf("A = $%02x, want $00: the program must not execute while AEC is low", h.cpu.a)
	}
}

// TestAEC_NoAccessWhileLow verifies that with AEC low no bus access happens at
// all: the RAM is never written by the CPU (all writes dropped, all reads
// disconnected). This is the strongest statement of the "bus disconnected"
// semantics.
func TestAEC_NoAccessWhileLow(t *testing.T) {
	// Program: LDA #$42 (A9 42), STA $0300 (8D 00 03), JAM (02). With AEC low
	// the fetch fails, so the CPU never reaches the STA: the RAM is untouched.
	h := newAECHarness(t, 0xA9, 0x42, 0x8D, 0x00, 0x03, 0x02)
	h.cpu.SetAECLow(true)

	// Pre-fill RAM with known values so we can detect any write.
	h.banks.data[0x0300] = 0xEE

	h.runSteps(12)

	// With AEC low, the STA must have been dropped: RAM still 0xEE.
	if raw := h.banks.data[0x0300]; raw != 0xEE {
		t.Errorf("RAM at 0x0300 = %#04x, want 0xEE: STA must be dropped while AEC is low", raw)
	}
	// No progress: PC is still the reset vector.
	if h.cpu.pc != aecTestCode {
		t.Errorf("PC = $%04x, want $%04x: no progress while AEC is low", h.cpu.pc, aecTestCode)
	}
}
