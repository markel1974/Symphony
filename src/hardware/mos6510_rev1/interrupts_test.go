package mos6510_rev1

import (
	"testing"
)

// Interrupt latency around the instructions that change I.
//
// The 6502 polls the interrupt lines during the last cycle of each
// instruction, before the I flag written by that instruction takes effect.
// Consequences (MOS programming manual, 6502.org "Investigating interrupts"):
//   - CLI / PLP clearing I: the instruction after them still runs before a
//     pending IRQ is taken;
//   - SEI / PLP setting I: an IRQ that is pending when they execute is still
//     taken right after them.

const (
	irqTestVector = 0x3000
	irqTestCode   = 0x1000
)

// irqHarness runs a CPU on a flat RAM with a quartz that advances once per
// Emulate, so that the interrupt latency (cycles since assertion) is real.
type irqHarness struct {
	t     *testing.T
	cpu   *CPU
	banks *mockBanks
	q     *mockQuartz
}

func newIRQHarness(t *testing.T, code ...uint8) *irqHarness {
	t.Helper()
	banks := &mockBanks{data: map[uint16]uint8{
		0xfffc: irqTestCode & 0xff, 0xfffd: irqTestCode >> 8,
		0xfffe: irqTestVector & 0xff, 0xffff: irqTestVector >> 8,
	}}
	for i, b := range code {
		banks.data[irqTestCode+uint16(i)] = b
	}
	q := &mockQuartz{}
	cpu := NewCPU(nil, nil, "IRQTEST", 0)
	if err := cpu.Setup(); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if err := cpu.Bind(nil, q, banks); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	cpu.Reset()
	h := &irqHarness{t: t, cpu: cpu, banks: banks, q: q}
	// Reset() starts the 7-cycle reset sequence: run it to completion before
	// executing test code, advancing the quartz so the interrupt-latency
	// accounting (computeDistance on q.cycle) stays correct.
	for i := 0; i < 7; i++ {
		h.step()
	}
	cpu.pc = irqTestCode
	cpu.sp = 0xff
	return h
}

func (h *irqHarness) step() {
	h.cpu.Emulate()
	h.q.cycle++
}

// runUntilVector runs until PC reaches the IRQ handler and returns the
// return address pushed on the stack (the instruction the IRQ interrupted).
func (h *irqHarness) runUntilVector() uint16 {
	h.t.Helper()
	for i := 0; i < 100; i++ {
		h.step()
		if h.cpu.pc == irqTestVector && samePtr(h.cpu.next, h.cpu.instOpINI) {
			sp := uint16(h.cpu.sp)
			lo := h.banks.data[0x100+sp+2]
			hi := h.banks.data[0x100+sp+3]
			return uint16(hi)<<8 | uint16(lo)
		}
	}
	h.t.Fatalf("IRQ never taken (PC=%04X)", h.cpu.pc)
	return 0
}

// TestIRQ_CLIDelaysByOneInstruction: I set, IRQ pending for a long time,
// CLI; NOP; NOP. The NOP after CLI runs, then the IRQ: return address $1002.
func TestIRQ_CLIDelaysByOneInstruction(t *testing.T) {
	h := newIRQHarness(t, 0x58, 0xea, 0xea) // CLI, NOP, NOP
	h.cpu.iFlag = 1
	h.cpu.TriggerIRQ(1)
	for i := 0; i < 10; i++ { // long-pending IRQ, CPU not started yet
		h.q.cycle++
	}
	if got := h.runUntilVector(); got != irqTestCode+2 {
		t.Errorf("IRQ after CLI interrupted $%04X, want $%04X (one instruction after CLI)", got, irqTestCode+2)
	}
}

// TestIRQ_PLPClearDelaysByOneInstruction: same with PLP pulling I = 0.
func TestIRQ_PLPClearDelaysByOneInstruction(t *testing.T) {
	h := newIRQHarness(t, 0x28, 0xea, 0xea) // PLP, NOP, NOP
	h.cpu.sp = 0xfe
	h.banks.data[0x1ff] = 0x20 // P with I clear
	h.cpu.iFlag = 1
	h.cpu.TriggerIRQ(1)
	for i := 0; i < 10; i++ {
		h.q.cycle++
	}
	if got := h.runUntilVector(); got != irqTestCode+2 {
		t.Errorf("IRQ after PLP interrupted $%04X, want $%04X (one instruction after PLP)", got, irqTestCode+2)
	}
}

// TestIRQ_SEIStillTakesPendingIRQ: I clear, IRQ asserted while SEI is
// fetched (too late to be taken before it): it is taken right after SEI.
func TestIRQ_SEIStillTakesPendingIRQ(t *testing.T) {
	h := newIRQHarness(t, 0x78, 0xea, 0xea) // SEI, NOP, NOP
	h.cpu.iFlag = 0
	h.cpu.TriggerIRQ(1) // asserted on the opcode fetch cycle of SEI
	if got := h.runUntilVector(); got != irqTestCode+1 {
		t.Errorf("IRQ after SEI interrupted $%04X, want $%04X (right after SEI)", got, irqTestCode+1)
	}
}

// TestIRQ_CLIWithIClearDoesNotDelay: CLI with I already clear must not delay
// an IRQ that becomes recognizable at the end of CLI.
func TestIRQ_CLIWithIClearDoesNotDelay(t *testing.T) {
	h := newIRQHarness(t, 0x58, 0xea, 0xea) // CLI, NOP, NOP
	h.cpu.iFlag = 0
	h.cpu.TriggerIRQ(1) // asserted on the opcode fetch cycle of CLI
	if got := h.runUntilVector(); got != irqTestCode+1 {
		t.Errorf("IRQ after CLI (I already clear) interrupted $%04X, want $%04X (right after CLI)", got, irqTestCode+1)
	}
}
