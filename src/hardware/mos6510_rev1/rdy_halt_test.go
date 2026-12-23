package mos6510_rev1

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// RDY/HALT tests.
//
// The 6510 (like the 6502) has the RDY input pin. When RDY is low, the CPU
// halts on its next read cycle: the bus is suspended (no access happens), the
// micro-op whose read failed is saved and re-executed when RDY returns high.
// Writes are NOT stopped by RDY, as on the real 6510. Interrupts are
// recognized only while RDY is high.
//
// The tests drive the pin through the CPU's public API (SetRDYLow) and verify
// the internal halt state plus the observable effect on a running program.

const (
	rdyTestCode   = 0x1000
	rdyTestVector = 0x3000
)

// rdyHarness runs a CPU on a flat RAM with a mock quartz, starting at the
// reset vector after the 7-cycle reset sequence.
type rdyHarness struct {
	t     *testing.T
	cpu   *CPU
	banks *mockBanks
	q     *mockQuartz
}

func newRDYHarness(t *testing.T, code ...uint8) *rdyHarness {
	t.Helper()
	banks := &mockBanks{data: map[uint16]uint8{
		0xfffc: rdyTestCode & 0xff, 0xfffd: rdyTestCode >> 8,
	}}
	for i, b := range code {
		banks.data[rdyTestCode+uint16(i)] = b
	}
	q := &mockQuartz{}
	cpu := NewCPU(nil, nil, "RDYTEST", 0)
	if err := cpu.Setup(); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if err := cpu.Bind(nil, q, banks); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	cpu.Reset()
	h := &rdyHarness{t: t, cpu: cpu, banks: banks, q: q}
	// Run the 7-cycle reset sequence to completion.
	h.runSteps(7)
	assert.True(t, samePtr(h.cpu.next, h.cpu.instOpINI), "after reset, next must be the opcode fetch")
	return h
}

// step advances one clock cycle.
func (h *rdyHarness) step() {
	h.cpu.Emulate()
	h.q.Emulate()
}

// runSteps advances cycles without checking for JAM (used for the reset
// sequence, where the CPU cannot be jammed).
func (h *rdyHarness) runSteps(cycles int) {
	h.t.Helper()
	for i := 0; i < cycles; i++ {
		h.step()
	}
}

// runToINI steps until the CPU reaches the next instruction boundary (the
// opcode fetch), or fails after bound cycles. It reports the cycles used.
func (h *rdyHarness) runToINI(bound int) int {
	h.t.Helper()
	for i := 0; i < bound; i++ {
		h.step()
		if samePtr(h.cpu.next, h.cpu.instOpINI) {
			return i + 1
		}
		if h.cpu.Jammed() {
			return i + 1
		}
	}
	h.t.Fatalf("CPU did not reach INI in %d cycles (PC=%04X)", bound, h.cpu.pc)
	return bound
}

// TestRDY_LowHaltsOnRead: with RDY low, the read of the opcode fetch fails and
// the CPU halts: next becomes OpHalt and the INI micro-op is saved in
// savedNext. The halted micro-op re-runs when RDY returns high.
func TestRDY_LowHaltsOnRead(t *testing.T) {
	h := newRDYHarness(t, 0xa9, 0x42, 0x02) // LDA #$42, JAM
	iniPtr := h.cpu.instOpINI

	h.cpu.SetRDYLow(true)
	h.step()

	assert.True(t, h.cpu.rdyLow)
	assert.True(t, samePtr(h.cpu.next, h.cpu.instOpHalt), "next must be OpHalt while halted")
	assert.NotNil(t, h.cpu.savedNext, "savedNext must hold the halted micro-op")
	assert.Equal(t, reflect.ValueOf(h.cpu.savedNext).Pointer(), reflect.ValueOf(iniPtr).Pointer(),
		"the halted micro-op must be the INI opcode fetch")

	// While halted, cycles do nothing: no bus access, no state change.
	h.step()
	h.step()
	assert.Equal(t, uint16(rdyTestCode), h.cpu.pc, "PC must not advance while halted")
	assert.Equal(t, uint8(0), h.cpu.a, "A must not change while halted")
}

// TestRDY_HighResumesSavedMicroOp: when RDY returns high, the saved micro-op
// is restored and executed again (the instruction resumes where it left off,
// it is not restarted from a fresh fetch).
func TestRDY_HighResumesSavedMicroOp(t *testing.T) {
	h := newRDYHarness(t, 0xa9, 0x42, 0xea, 0x02) // LDA #$42, NOP, JAM

	h.cpu.SetRDYLow(true)
	h.step() // halt on the opcode fetch
	assert.NotNil(t, h.cpu.savedNext)

	h.cpu.SetRDYLow(false)
	assert.False(t, h.cpu.rdyLow)
	assert.Nil(t, h.cpu.savedNext, "savedNext must be cleared when RDY returns high")
	assert.True(t, samePtr(h.cpu.next, h.cpu.instOpINI), "next must be the saved micro-op again")

	// The instruction now completes: LDA #$42 (2 cycles), NOP (2), JAM (locks).
	h.runSteps(6)
	assert.Equal(t, uint8(0x42), h.cpu.a)
	assert.True(t, h.cpu.Jammed(), "program must end in JAM")
}

// TestRDY_ResumesMidInstruction: RDY is pulled low during the operand read of
// LDA #$42 (after the opcode fetch). The operand read is the one that fails:
// the operand-read micro-op is saved and repeated when RDY returns high, so
// the instruction still completes correctly.
func TestRDY_ResumesMidInstruction(t *testing.T) {
	h := newRDYHarness(t, 0xa9, 0x42, 0x02) // LDA #$42, JAM

	h.step() // T1: fetch the LDA opcode, PC -> $1001
	assert.Equal(t, uint16(rdyTestCode+1), h.cpu.pc)

	h.cpu.SetRDYLow(true)
	h.step() // the operand read fails: halt
	assert.NotNil(t, h.cpu.savedNext)
	assert.Equal(t, uint16(rdyTestCode+1), h.cpu.pc, "PC must not advance while halted")

	h.cpu.SetRDYLow(false)
	h.step() // the saved operand-read micro-op re-executes
	assert.Equal(t, uint8(0x42), h.cpu.a, "LDA must complete with the saved operand read")
}

// TestRDY_WritesGoThrough: with RDY low, writes are NOT stopped (6510
// behavior: SetRDYLowMode keeps Write = realWrite). A store completes even
// while reads halt the CPU.
func TestRDY_WritesGoThrough(t *testing.T) {
	h := newRDYHarness(t, 0xa9, 0x77, 0x8d, 0x00, 0x20, 0x02) // LDA #$77, STA $2000, JAM

	h.cpu.SetRDYLow(true)
	// The bus is in RDY low mode: reads fail, writes go through.
	v, ok := h.cpu.bus.Read(0x2000)
	assert.False(t, ok, "read with RDY low must fail")
	assert.Equal(t, uint8(0), v)

	h.cpu.bus.Write(0x2000, 0x99)
	assert.Equal(t, uint8(0x99), h.banks.data[0x2000], "write with RDY low must go through")

	h.cpu.SetRDYLow(false)
}

// TestRDY_NoInterruptWhileLow: interrupts are recognized only if RDY is high
// (OpINI checks rdyLow before the fetch). With an IRQ pending and RDY
// low, the CPU halts instead of vectoring to the IRQ handler; raising RDY
// lets the IRQ be served.
func TestRDY_NoInterruptWhileLow(t *testing.T) {
	h := newRDYHarness(t, 0xa9, 0x42, 0x02) // LDA #$42, JAM
	// Point the IRQ vector at a marker routine (I is set by reset, so the
	// IRQ must be enabled first; we do not need to run it: we only check that
	// it is NOT taken while RDY is low).
	h.banks.data[0xfffe] = rdyTestVector & 0xff
	h.banks.data[0xffff] = rdyTestVector >> 8
	h.cpu.iFlag = 0
	h.cpu.TriggerIRQ(1)

	h.cpu.SetRDYLow(true)
	// Run several cycles: the CPU halts at INI, the IRQ is not taken.
	h.runSteps(5)
	assert.True(t, h.cpu.rdyLow)
	assert.NotNil(t, h.cpu.savedNext, "CPU must be halted, not vectoring")
	assert.Equal(t, uint16(rdyTestCode), h.cpu.pc, "PC must not move to the IRQ vector")
	assert.NotEqual(t, uint16(rdyTestVector), h.cpu.pc)

	// RDY high: the halted INI runs and now takes the pending IRQ. The IRQ
	// sequence is 7 cycles; the CPU must leave the code page (PC != $1000) and
	// fetch the handler (the IRQ sequence pushes flags/PC and jumps to the
	// vector, so the handler is already being executed).
	h.cpu.SetRDYLow(false)
	h.runSteps(10)
	assert.NotEqual(t, uint16(rdyTestCode), h.cpu.pc, "the pending IRQ must be served once RDY is high")
	assert.GreaterOrEqual(t, h.cpu.pc, uint16(rdyTestVector), "the CPU must fetch the IRQ vector")
}

// TestRDY_RepeatedHalts: several RDY low/high cycles in a row work
// correctly: the CPU halts, resumes, halts again, resumes again, and the
// program still completes with the expected final state.
func TestRDY_RepeatedHalts(t *testing.T) {
	h := newRDYHarness(t, 0xa9, 0x11, 0xa9, 0x22, 0xa9, 0x33, 0x02) // LDA #$11/$22/$33, JAM

	h.runSteps(2) // LDA #$11 completes
	assert.Equal(t, uint8(0x11), h.cpu.a)

	// Halt/resume twice while running the next LDA.
	for i := 0; i < 2; i++ {
		h.cpu.SetRDYLow(true)
		h.runSteps(3)
		h.cpu.SetRDYLow(false)
		h.runSteps(2)
	}

	// Finish the program.
	h.runSteps(8)
	assert.Equal(t, uint8(0x33), h.cpu.a, "A must hold the last LDA operand")
	assert.True(t, h.cpu.Jammed())
}

// TestRDY_HaltDuringReset: RDY low during the 7-cycle RESET sequence halts
// the sequence itself (the reset reads use bus.Read, honouring RDY). The
// sequence resumes and completes when RDY returns high.
func TestRDY_HaltDuringReset(t *testing.T) {
	banks := &mockBanks{data: map[uint16]uint8{
		0xfffc: rdyTestCode & 0xff, 0xfffd: rdyTestCode >> 8,
		rdyTestCode: 0x02, // JAM at the end of the reset handler
	}}
	cpu := NewCPU(nil, nil, "RDYRST", 0)
	if err := cpu.Setup(); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if err := cpu.Bind(nil, &mockQuartz{}, banks); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	cpu.Reset()

	cpu.SetRDYLow(true)
	cpu.Emulate() // the first reset dummy read fails: halt
	assert.True(t, samePtr(cpu.next, cpu.instOpHalt), "RESET must halt with RDY low")
	assert.NotNil(t, cpu.savedNext)
	sp, pc := cpu.sp, cpu.pc
	cpu.Emulate() // extra cycles do nothing
	assert.Equal(t, sp, cpu.sp)
	assert.Equal(t, pc, cpu.pc)

	cpu.SetRDYLow(false)
	assert.True(t, samePtr(cpu.next, cpu.instOpRESET), "the reset sequence must resume at T1")
	assert.Nil(t, cpu.savedNext)
	for i := 0; i < 7; i++ {
		cpu.Emulate()
	}
	assert.Equal(t, uint16(rdyTestCode), cpu.pc, "the reset sequence must complete")
	assert.True(t, samePtr(cpu.next, cpu.instOpINI))
	assert.Equal(t, uint8(1), cpu.iFlag)
}
