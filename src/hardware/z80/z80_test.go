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

func TestZ80MicroopTables(t *testing.T) {
	// The main table must be fully populated by init().
	for i, m := range opTables[0] {
		if m.tstates == 0 {
			t.Errorf("main opcode 0x%02X has zero t-states", i)
		}
	}
	// CB table: 0x06 is RLC (HL) — the (HL) memory form costs 15 T-states, not
	// the 8 T of a register form. 0 operand bytes (CB instructions have no
	// operand after the prefix).
	if opTables[1][0x06].tstates != 15 || opTables[1][0x06].bytes != 0 {
		t.Errorf("CB 0x06 expected {15,0}, got %+v", opTables[1][0x06])
	}
	// A register form (e.g. 0x00 RLC B) is 8 T-states.
	if opTables[1][0x00].tstates != 8 {
		t.Errorf("CB 0x00 expected 8, got %+v", opTables[1][0x00])
	}
	// ED table: 0x40 (IN B,(C)) is 12 T-states, 0 operand bytes (ED instructions
	// have no operand after the prefix; port address comes from BC, not an
	// immediate).
	if opTables[2][0x40].tstates != 12 || opTables[2][0x40].bytes != 0 {
		t.Errorf("ED 0x40 expected {12,0}, got %+v", opTables[2][0x40])
	}
}

// newTestCPU builds a CPU wired to a flat 64K RAM array with a trivial bus.
func newTestCPU(mem []byte) *Z80 {
	cpu := NewZ80(nil, nil, "test-cpu", 0)
	cpu.bus = &Bus{
		Read:  func(addr uint16) uint8 { return mem[addr] },
		Write: func(addr uint16, value uint8) { mem[addr] = value },
	}
	cpu.Reset()
	return cpu
}

func TestZ80LDBN(t *testing.T) {
	mem := make([]byte, 65536)
	mem[0] = 0x06 // LD B, 0x2A
	mem[1] = 0x2A
	cpu := newTestCPU(mem)

	// The first Emulate() runs the dispatcher (fetches opcode, dispatches).
	// The second runs the executor micro-op chain (fetches operand, sets B).
	cpu.Emulate()
	cpu.Emulate()
	if cpu.GetB() != 0x2A {
		t.Errorf("Expected B=0x2A, got 0x%02X", cpu.GetB())
	}
	if cpu.pc != 2 {
		t.Errorf("Expected PC=2, got %d", cpu.pc)
	}
}

func TestZ80Nops(t *testing.T) {
	mem := make([]byte, 65536)
	mem[0] = 0x00 // NOP
	cpu := newTestCPU(mem)
	cpu.Emulate()
	if cpu.pc != 1 {
		t.Errorf("Expected PC=1 after NOP, got %d", cpu.pc)
	}
}
