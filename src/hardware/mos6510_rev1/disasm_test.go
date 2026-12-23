package mos6510_rev1

import (
	"strings"
	"testing"
)

// TestDisasmFormat checks pure formatting for representative addressing modes.
// Format takes explicit bytes, so it needs no bus and exercises the table +
// operand rendering directly. The mnemonic column is padded to a fixed width so
// 0-, 1- and 2-operand instructions line up.
func TestDisasmFormat(t *testing.T) {
	tests := []struct {
		name string
		pc   uint16
		op   uint8
		ops  []uint8
		want string
	}{
		{"implied", 0x8000, 0x18, nil, "8000: 18         CLC"},
		{"accumulator", 0x8000, 0x0a, nil, "8000: 0A         ASL"},
		{"immediate", 0x8000, 0xa9, []uint8{0x42}, "8000: A9 42      LDA #$42"},
		{"zero page", 0x8000, 0xa5, []uint8{0x10}, "8000: A5 10      LDA $10"},
		{"zero page y", 0x8000, 0xb6, []uint8{0x20}, "8000: B6 20      LDX $20,Y"},
		{"absolute", 0x8000, 0xad, []uint8{0x34, 0x12}, "8000: AD 34 12   LDA $1234"},
		{"absolute x", 0x8000, 0xbd, []uint8{0x00, 0x40}, "8000: BD 00 40   LDA $4000,X"},
		{"absolute y", 0x8000, 0xb9, []uint8{0xff, 0xff}, "8000: B9 FF FF   LDA $FFFF,Y"},
		{"indirect x", 0x8000, 0xa1, []uint8{0x30}, "8000: A1 30      LDA ($30,X)"},
		{"indirect y", 0x8000, 0xb1, []uint8{0x30}, "8000: B1 30      LDA ($30),Y"},
		{"indirect", 0x8000, 0x6c, []uint8{0x00, 0x20}, "8000: 6C 00 20   JMP ($2000)"},
		{"relative forward", 0x8000, 0x10, []uint8{0x05}, "8000: 10 05      BPL $8007"},
		{"relative backward", 0x8000, 0xf0, []uint8{0xfb}, "8000: F0 FB      BEQ $7FFD"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := disassembler{}.Format(tc.pc, tc.op, tc.ops)
			if got != tc.want {
				t.Errorf("Format() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestDisasmReadsFromBus verifies the observation path: Disasm reads the opcode
// and operand bytes from the bus at pc without disturbing the machine.
func TestDisasmReadsFromBus(t *testing.T) {
	banks := &mockBanks{data: map[uint16]uint8{
		0x8000: 0xa9, // LDA
		0x8001: 0x42, // #$42
	}}
	cpu := newTestCPU(t, banks)
	cpu.pc = 0x8000

	line := cpu.Disasm(cpu.pc)
	want := "8000: A9 42      LDA #$42"
	if line != want {
		t.Errorf("Disasm(0x8000) = %q, want %q", line, want)
	}
}

// TestDisasmDoesNotAdvancePC confirms disassembly is pure observation: pc and the
// machine state are untouched after a disasm.
func TestDisasmDoesNotAdvancePC(t *testing.T) {
	banks := &mockBanks{data: map[uint16]uint8{
		0x8000: 0xad, // LDA $1234
		0x8001: 0x34,
		0x8002: 0x12,
	}}
	cpu := newTestCPU(t, banks)
	cpu.pc = 0x8000
	cpu.sp = 0xfd

	before := cpu.pc
	_ = cpu.Disasm(cpu.pc)

	if cpu.pc != before {
		t.Errorf("pc changed by Disasm: before=%#04x after=%#04x", before, cpu.pc)
	}
	if cpu.sp != 0xfd {
		t.Errorf("sp changed by Disasm: got %#02x, want 0xfd", cpu.sp)
	}
}

// TestDisasmWrapsAtPageBoundary checks operand bytes are read with 16-bit wrap.
func TestDisasmWrapsAtPageBoundary(t *testing.T) {
	// Absolute operand straddling 0xFFFF -> 0x0000.
	banks := &mockBanks{data: map[uint16]uint8{
		0xfffe: 0xad, // LDA (absolute)
		0xffff: 0x00, // low byte
		0x0000: 0x01, // high byte (wrapped)
	}}
	cpu := newTestCPU(t, banks)
	cpu.pc = 0xfffe

	want := "FFFE: AD 00 01   LDA $0100"
	if got := cpu.Disasm(cpu.pc); got != want {
		t.Errorf("Disasm wrap = %q, want %q", got, want)
	}
}

// TestDisasmKnownOpcodes spot-checks a spread of well-known opcodes against the
// canonical 6510 map (undocumented ones included), comparing the mnemonic+operand
// portion after the byte dump.
func TestDisasmKnownOpcodes(t *testing.T) {
	cases := []struct {
		op   uint8
		ops  []uint8
		want string
	}{
		{0x68, nil, "PLA"},
		{0x4c, []uint8{0x00, 0x80}, "JMP $8000"},
		{0x20, []uint8{0x00, 0x80}, "JSR $8000"},
		{0x60, nil, "RTS"},
		{0x40, nil, "RTI"},
		{0xe8, nil, "INX"},
		{0xca, nil, "DEX"},
		{0x85, []uint8{0x00}, "STA $00"},
		{0x24, []uint8{0x00}, "BIT $00"},
		{0xc9, []uint8{0xff}, "CMP #$FF"},
		{0x6c, []uint8{0x00, 0x20}, "JMP ($2000)"}, // indirect only
		{0x02, nil, "JAM"},                         // undocumented
	}
	d := disassembler{}
	for _, c := range cases {
		got := d.Format(0, c.op, c.ops)
		// Strip everything up to and including the byte dump; the mnemonic column
		// begins after a run of spaces following the last byte.
		idx := strings.LastIndex(got, "  ")
		if idx >= 0 {
			got = strings.TrimSpace(got[idx:])
		}
		if got != c.want {
			t.Errorf("opcode %#02x: Format mnemonic = %q, want %q", c.op, got, c.want)
		}
	}
}
