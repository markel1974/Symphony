package z80

import (
	"testing"
)

func TestZ80Creation(t *testing.T) {
	cpu := NewZ80(nil, nil, "test-cpu", 0)
	if cpu == nil {
		t.Fatal("NewZ80 returned nil")
	}
	if cpu.a != 0 {
		t.Errorf("Expected a=0, got %d", cpu.a)
	}
	if cpu.f != 0 {
		t.Errorf("Expected f=0, got %d", cpu.f)
	}
	if cpu.bc != 0 {
		t.Errorf("Expected bc=0, got %d", cpu.bc)
	}
	if cpu.de != 0 {
		t.Errorf("Expected de=0, got %d", cpu.de)
	}
	if cpu.hl != 0 {
		t.Errorf("Expected hl=0, got %d", cpu.hl)
	}
	if cpu.sp != 0 {
		t.Errorf("Expected sp=0, got %d", cpu.sp)
	}
	if cpu.pc != 0 {
		t.Errorf("Expected pc=0, got %d", cpu.pc)
	}
}

func TestZ80SetA(t *testing.T) {
	cpu := NewZ80(nil, nil, "test-cpu", 0)
	cpu.SetA(0x42)
	if cpu.GetA() != 0x42 {
		t.Errorf("Expected GetA()=0x42, got 0x%02X", cpu.GetA())
	}
}

func TestZ80SetFlags(t *testing.T) {
	cpu := NewZ80(nil, nil, "test-cpu", 0)
	// FLAG_C = 0 (bit 0)
	cpu.SetFlagValue(FLAG_C, true)
	if !cpu.GetFlag(FLAG_C) {
		t.Error("Expected FLAG_C to be set")
	}
	cpu.SetFlagValue(FLAG_C, false)
	if cpu.GetFlag(FLAG_C) {
		t.Error("Expected FLAG_C to be cleared")
	}
}

func TestZ80InstructionTable(t *testing.T) {
	cpu := NewZ80(nil, nil, "test-cpu", 0)
	cpu.buildInstructionTable()
	// Verify that some common opcodes have templates
	if cpu.instructionTable[0x06] == nil {
		t.Error("Expected opcode 0x06 (LD B,n) to have a template")
	}
	if cpu.instructionTable[0x3E] == nil {
		t.Error("Expected opcode 0x3E (LD A,n) to have a template")
	}
	// Note: 0xC9 (RET) is not yet implemented in the instruction table
}
