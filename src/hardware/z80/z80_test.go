package z80

import (
	"testing"
)

// ----------------------------------------------------------------------
// Test scaffolding
// ----------------------------------------------------------------------

// testMemory is a flat 64K memory used by the test bus.
type testMemory struct {
	data [65536]byte
}

func (m *testMemory) Read(addr uint16) uint8 {
	return m.data[addr]
}

func (m *testMemory) Write(addr uint16, value uint8) {
	m.data[addr] = value
}

// newTestCPU builds a Z80 wired to a fresh testMemory, with the instruction
// table built and the CPU reset. The caller loads a program into the returned
// memory and runs it with Emulate.
func newTestCPU(t *testing.T) (*Z80, *testMemory) {
	t.Helper()
	cpu := NewZ80(nil, nil, "test-cpu", 0)
	mem := &testMemory{}
	cpu.bus = &Bus{
		Read:  mem.Read,
		Write: mem.Write,
		In:    func(uint16) uint8 { return 0 },
		Out:   func(uint16, uint8) {},
	}
	cpu.buildInstructionTable()
	cpu.Reset()
	return cpu, mem
}

// run executes one Emulate cycle.
func run(cpu *Z80) {
	cpu.Emulate()
}

// ----------------------------------------------------------------------
// Creation / register access
// ----------------------------------------------------------------------

func TestZ80Creation(t *testing.T) {
	cpu := NewZ80(nil, nil, "test-cpu", 0)
	if cpu == nil {
		t.Fatal("NewZ80 returned nil")
	}
	if cpu.GetA() != 0 {
		t.Errorf("Expected A=0, got %d", cpu.GetA())
	}
	if cpu.GetF() != 0 {
		t.Errorf("Expected F=0, got %d", cpu.GetF())
	}
	if cpu.GetBC() != 0 {
		t.Errorf("Expected BC=0, got %d", cpu.GetBC())
	}
	if cpu.GetDE() != 0 {
		t.Errorf("Expected DE=0, got %d", cpu.GetDE())
	}
	if cpu.GetHL() != 0 {
		t.Errorf("Expected HL=0, got %d", cpu.GetHL())
	}
	if cpu.GetSP() != 0 {
		t.Errorf("Expected SP=0, got %d", cpu.GetSP())
	}
	if cpu.GetPC() != 0 {
		t.Errorf("Expected PC=0, got %d", cpu.GetPC())
	}
}

func TestZ80SetA(t *testing.T) {
	cpu := NewZ80(nil, nil, "test-cpu", 0)
	cpu.SetA(42)
	if cpu.GetA() != 42 {
		t.Errorf("Expected A=42, got %d", cpu.GetA())
	}
}

func TestZ80SetFlags(t *testing.T) {
	cpu := NewZ80(nil, nil, "test-cpu", 0)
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
	// Verify all 256 main opcodes are bound
	for i := 0; i < 256; i++ {
		if cpu.instructionTable[i] == nil {
			t.Errorf("Opcode 0x%02X has no template", i)
		}
	}
}

// ----------------------------------------------------------------------
// Instruction execution: 8-bit and 16-bit loads
// ----------------------------------------------------------------------

func TestLD_r_n(t *testing.T) {
	cpu, mem := newTestCPU(t)
	// LD B,0x2A; LD C,0x3B; LD D,0x4C; LD E,0x5D; LD H,0x6E; LD L,0x7F; LD A,0x12
	prog := []byte{0x06, 0x2A, 0x0E, 0x3B, 0x16, 0x4C, 0x1E, 0x5D, 0x26, 0x6E, 0x2E, 0x7F, 0x3E, 0x12}
	copy(mem.data[:], prog)
	for i := 0; i < len(prog); i++ {
		run(cpu)
	}
	if cpu.GetB() != 0x2A || cpu.GetC() != 0x3B || cpu.GetD() != 0x4C || cpu.GetE() != 0x5D {
		t.Errorf("BCDE mismatch: B=%02X C=%02X D=%02X E=%02X", cpu.GetB(), cpu.GetC(), cpu.GetD(), cpu.GetE())
	}
	if cpu.GetH() != 0x6E || cpu.GetL() != 0x7F {
		t.Errorf("HL mismatch: H=%02X L=%02X", cpu.GetH(), cpu.GetL())
	}
	if cpu.GetA() != 0x12 {
		t.Errorf("A mismatch: %02X", cpu.GetA())
	}
}

func TestLD_r_r(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0xAA)
	cpu.SetB(0x55)
	// LD A,B; LD B,C
	mem.data[0] = 0x78
	mem.data[1] = 0x41
	run(cpu)
	run(cpu)
	if cpu.GetA() != 0x55 {
		t.Errorf("LD A,B: expected A=0x55, got %02X", cpu.GetA())
	}
	if cpu.GetB() != 0x00 {
		t.Errorf("LD B,C: expected B=0x00, got %02X", cpu.GetB())
	}
}

func TestLD_rr_nn(t *testing.T) {
	cpu, mem := newTestCPU(t)
	// LD BC,0x1234; LD DE,0x5678; LD HL,0x9ABC
	prog := []byte{0x01, 0x34, 0x12, 0x11, 0x78, 0x56, 0x21, 0xBC, 0x9A}
	copy(mem.data[:], prog)
	for i := 0; i < len(prog); i++ {
		run(cpu)
	}
	if cpu.GetBC() != 0x1234 {
		t.Errorf("BC: expected 0x1234, got 0x%04X", cpu.GetBC())
	}
	if cpu.GetDE() != 0x5678 {
		t.Errorf("DE: expected 0x5678, got 0x%04X", cpu.GetDE())
	}
	if cpu.GetHL() != 0x9ABC {
		t.Errorf("HL: expected 0x9ABC, got 0x%04X", cpu.GetHL())
	}
}

func TestLD_indexed(t *testing.T) {
	cpu, mem := newTestCPU(t)
	// ED 4B: LD BC,(nn). Source at 0x4000 holds 0xEFBE.
	mem.data[0x4000] = 0xBE
	mem.data[0x4001] = 0xEF
	mem.data[0] = 0xED
	mem.data[1] = 0x4B
	mem.data[2] = 0x00
	mem.data[3] = 0x40
	run(cpu)
	run(cpu)
	if cpu.GetBC() != 0xEFBE {
		t.Errorf("LD BC,(0x4000): expected 0xEFBE, got 0x%04X", cpu.GetBC())
	}
}

func TestLD_r_HL(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetHL(0x8000)
	mem.data[0x8000] = 0x42
	// LD A,(HL); LD B,(HL)
	mem.data[0] = 0x7E
	mem.data[1] = 0x46
	run(cpu)
	run(cpu)
	if cpu.GetA() != 0x42 {
		t.Errorf("LD A,(HL): expected 0x42, got %02X", cpu.GetA())
	}
	if cpu.GetB() != 0x42 {
		t.Errorf("LD B,(HL): expected 0x42, got %02X", cpu.GetB())
	}
}

func TestPushPop(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	cpu.SetBC(0x1234)
	// PUSH BC; LD SP,0x1000; LD BC,0; POP BC
	mem.data[0] = 0xC5
	mem.data[1] = 0x31
	mem.data[2] = 0x00
	mem.data[3] = 0x10
	mem.data[4] = 0x01
	mem.data[5] = 0x00
	mem.data[6] = 0x00
	mem.data[7] = 0xC1
	run(cpu)
	run(cpu)
	run(cpu)
	run(cpu)
	run(cpu)
	run(cpu)
	run(cpu)
	run(cpu)
	if cpu.GetBC() != 0x1234 {
		t.Errorf("PUSH/POP BC: expected 0x1234, got 0x%04X", cpu.GetBC())
	}
	if cpu.GetSP() != 0xFFFE {
		t.Errorf("SP after POP: expected 0xFFFE, got 0x%04X", cpu.GetSP())
	}
}

func TestPushPopAF(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	cpu.SetA(0xAB)
	cpu.SetF(0x90)
	mem.data[0] = 0xF5 // PUSH AF
	mem.data[1] = 0xC1 // POP BC
	run(cpu)
	run(cpu)
	// The stack now holds AF (A<<8|F), so POP BC retrieves 0xAB90.
	if cpu.GetBC() != 0xAB90 {
		t.Errorf("PUSH AF then POP BC: expected 0xAB90, got 0x%04X", cpu.GetBC())
	}
}

// ----------------------------------------------------------------------
// Arithmetic and logic
// ----------------------------------------------------------------------

func TestAddHL_rr(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetHL(0x1000)
	cpu.SetDE(0x2000)
	mem.data[0] = 0x19 // ADD HL,DE
	run(cpu)
	if cpu.GetHL() != 0x3000 {
		t.Errorf("ADD HL,DE: expected 0x3000, got 0x%04X", cpu.GetHL())
	}
}

func TestIncDec8(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x00)
	// INC A; INC A; DEC A
	mem.data[0] = 0x3C
	mem.data[1] = 0x3C
	mem.data[2] = 0x3D
	for i := 0; i < 3; i++ {
		run(cpu)
	}
	if cpu.GetA() != 1 {
		t.Errorf("INC/DEC A: expected 1, got %d", cpu.GetA())
	}
}

func TestIncDec16(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetBC(0xFFFF)
	cpu.SetDE(0)
	cpu.SetHL(0)
	// INC BC; DEC BC; DEC DE; INC HL
	mem.data[0] = 0x03
	mem.data[1] = 0x0B
	mem.data[2] = 0x1B
	mem.data[3] = 0x23
	for i := 0; i < 4; i++ {
		run(cpu)
	}
	if cpu.GetBC() != 0xFFFF {
		t.Errorf("INC/DEC BC: expected 0xFFFF, got 0x%04X", cpu.GetBC())
	}
	if cpu.GetDE() != 0xFFFF {
		t.Errorf("DEC DE: expected 0xFFFF, got 0x%04X", cpu.GetDE())
	}
	if cpu.GetHL() != 1 {
		t.Errorf("INC HL: expected 1, got %d", cpu.GetHL())
	}
}

func TestAddA_r(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x50)
	cpu.SetB(0x60)
	cpu.SetF(0)
	mem.data[0] = 0x80 // ADD A,B -> 0xB0, no carry
	run(cpu)
	if cpu.GetA() != 0xB0 {
		t.Errorf("ADD A,B: expected 0xB0, got %02X", cpu.GetA())
	}
	if cpu.GetFlag(FLAG_C) {
		t.Error("ADD A,B: carry should be clear")
	}
}

func TestAddA_n_Carry(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0xFF)
	cpu.SetF(0)
	mem.data[0] = 0xC6
	mem.data[1] = 0x02
	run(cpu)
	if cpu.GetA() != 0x01 {
		t.Errorf("ADD A,n: expected 0x01, got %02X", cpu.GetA())
	}
	if !cpu.GetFlag(FLAG_C) {
		t.Error("ADD A,n: carry should be set")
	}
}

func TestSubA(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x10)
	cpu.SetB(0x20)
	cpu.SetF(0)
	mem.data[0] = 0x90 // SUB B -> 0xF0, borrow set
	run(cpu)
	if cpu.GetA() != 0xF0 {
		t.Errorf("SUB B: expected 0xF0, got %02X", cpu.GetA())
	}
	if !cpu.GetFlag(FLAG_C) {
		t.Error("SUB B: carry should be set (borrow)")
	}
}

func TestAndOrXor(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0xF0)
	cpu.SetB(0x3C)
	cpu.SetF(0)
	// AND B -> 0x30; OR B -> 0xFC; XOR B -> 0xCC
	mem.data[0] = 0xA0 // AND B
	mem.data[1] = 0xB0 // OR B
	mem.data[2] = 0xA8 // XOR B
	run(cpu)
	if cpu.GetA() != 0x30 {
		t.Errorf("AND B: expected 0x30, got %02X", cpu.GetA())
	}
	run(cpu)
	if cpu.GetA() != 0xFC {
		t.Errorf("OR B: expected 0xFC, got %02X", cpu.GetA())
	}
	run(cpu)
	if cpu.GetA() != 0xCC {
		t.Errorf("XOR B: expected 0xCC, got %02X", cpu.GetA())
	}
}

func TestCP_r(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x40)
	cpu.SetB(0x40)
	cpu.SetF(0)
	mem.data[0] = 0xB8 // CP B -> equal, Z set
	run(cpu)
	if !cpu.GetFlag(FLAG_Z) {
		t.Error("CP B: Z should be set when equal")
	}
}

func TestRLCA(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x81)
	cpu.SetF(0)
	mem.data[0] = 0x07 // RLCA
	run(cpu)
	if cpu.GetA() != 0x03 {
		t.Errorf("RLCA: expected 0x03, got %02X", cpu.GetA())
	}
	if !cpu.GetFlag(FLAG_C) {
		t.Error("RLCA: carry should be set")
	}
}

func TestRRCA(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x81)
	cpu.SetF(0)
	mem.data[0] = 0x0F // RRCA
	run(cpu)
	if cpu.GetA() != 0xC0 {
		t.Errorf("RRCA: expected 0xC0, got %02X", cpu.GetA())
	}
	if cpu.GetFlag(FLAG_C) {
		t.Error("RRCA: carry should be clear")
	}
}

func TestCPL(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x0F)
	cpu.SetF(0)
	mem.data[0] = 0x2F // CPL
	run(cpu)
	if cpu.GetA() != 0xF0 {
		t.Errorf("CPL: expected 0xF0, got %02X", cpu.GetA())
	}
}

func TestNeg(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x01)
	cpu.SetF(0)
	mem.data[0] = 0xED
	mem.data[1] = 0x44 // NEG -> A = 0xFF, carry set
	run(cpu)
	run(cpu)
	if cpu.GetA() != 0xFF {
		t.Errorf("NEG: expected 0xFF, got %02X", cpu.GetA())
	}
	if !cpu.GetFlag(FLAG_C) {
		t.Error("NEG: carry should be set")
	}
}

func TestExx(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetBC(0x1111)
	cpu.SetDE(0x2222)
	cpu.SetHL(0x3333)
	cpu.bcP = 0x4444
	cpu.deP = 0x5555
	cpu.hlP = 0x6666
	mem.data[0] = 0xD9 // EXX
	run(cpu)
	if cpu.GetBC() != 0x4444 || cpu.GetDE() != 0x5555 || cpu.GetHL() != 0x6666 {
		t.Errorf("EXX: expected BC/DE/HL = 4444/5555/6666, got %04X/%04X/%04X", cpu.GetBC(), cpu.GetDE(), cpu.GetHL())
	}
	if cpu.bcP != 0x1111 || cpu.deP != 0x2222 || cpu.hlP != 0x3333 {
		t.Errorf("EXX: shadow mismatch: %04X/%04X/%04X", cpu.bcP, cpu.deP, cpu.hlP)
	}
}

// ----------------------------------------------------------------------
// Control flow
// ----------------------------------------------------------------------

func TestJPCallRet(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	// 0x0000: JP 0x0005
	// 0x0005: CALL 0x0010
	// 0x0010: RET
	mem.data[0] = 0xC3
	mem.data[1] = 0x05
	mem.data[2] = 0x00
	mem.data[5] = 0xCD
	mem.data[6] = 0x10
	mem.data[7] = 0x00
	mem.data[0x10] = 0xC9 // RET
	run(cpu)
	if cpu.GetPC() != 0x0005 {
		t.Errorf("JP: expected PC=0x0005, got 0x%04X", cpu.GetPC())
	}
	run(cpu)
	if cpu.GetPC() != 0x0010 {
		t.Errorf("CALL: expected PC=0x0010, got 0x%04X", cpu.GetPC())
	}
	run(cpu) // RET
	if cpu.GetPC() != 0x0008 {
		t.Errorf("RET: expected PC=0x0008, got 0x%04X", cpu.GetPC())
	}
	if cpu.GetSP() != 0xFFFE {
		t.Errorf("RET: expected SP=0xFFFE, got 0x%04X", cpu.GetSP())
	}
}

func TestJP_z(t *testing.T) {
	cpu, mem := newTestCPU(t)
	// Z clear: JP Z must not jump.
	cpu.SetF(0)
	mem.data[0] = 0xCA
	mem.data[1] = 0x00
	mem.data[2] = 0x80
	run(cpu)
	if cpu.GetPC() != 3 {
		t.Errorf("JP Z (not taken): expected PC=3, got 0x%04X", cpu.GetPC())
	}
	// Z set: jump taken.
	cpu2, mem2 := newTestCPU(t)
	cpu2.SetFlagValue(FLAG_Z, true)
	mem2.data[0] = 0xCA
	mem2.data[1] = 0x00
	mem2.data[2] = 0x80
	run(cpu2)
	if cpu2.GetPC() != 0x8000 {
		t.Errorf("JP Z (taken): expected PC=0x8000, got 0x%04X", cpu2.GetPC())
	}
}

func TestJR(t *testing.T) {
	cpu, mem := newTestCPU(t)
	// JR 2 ; jump to 0x0003
	mem.data[0] = 0x18
	mem.data[1] = 0x02
	run(cpu)
	if cpu.GetPC() != 0x0003 {
		t.Errorf("JR: expected PC=3, got 0x%04X", cpu.GetPC())
	}
}

func TestDJNZ(t *testing.T) {
	cpu, mem := newTestCPU(t)
	// B=2: DJNZ twice, then falls through.
	cpu.SetB(2)
	mem.data[0] = 0x10
	mem.data[1] = 0xFE // DJNZ -2 (loop back to 0)
	mem.data[2] = 0x00 // landing pad
	run(cpu)
	run(cpu)
	if cpu.GetPC() != 3 {
		t.Errorf("DJNZ: expected PC=3 after loop, got 0x%04X", cpu.GetPC())
	}
	if cpu.GetB() != 0 {
		t.Errorf("DJNZ: expected B=0, got %d", cpu.GetB())
	}
}

func TestRST(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	// RST 0x08 at 0x0000, then RET at 0x0008.
	mem.data[0] = 0xCF
	mem.data[8] = 0xC9
	run(cpu)
	if cpu.GetPC() != 0x0008 {
		t.Errorf("RST 8: expected PC=0x0008, got 0x%04X", cpu.GetPC())
	}
	if cpu.GetSP() != 0xFFFC {
		t.Errorf("RST 8: expected SP=0xFFFC, got 0x%04X", cpu.GetSP())
	}
	run(cpu) // RET back to 0x0001
	if cpu.GetPC() != 0x0001 {
		t.Errorf("RST 8 return: expected PC=0x0001, got 0x%04X", cpu.GetPC())
	}
}

func TestHALT(t *testing.T) {
	cpu, mem := newTestCPU(t)
	mem.data[0] = 0x76 // HALT
	run(cpu)
	// No interrupts: stays halted, PC points to the next instruction.
	if cpu.GetPC() != 1 {
		t.Errorf("HALT: expected PC=1, got 0x%04X", cpu.GetPC())
	}
}

func TestR_refresh(t *testing.T) {
	cpu, mem := newTestCPU(t)
	mem.data[0] = 0x00 // NOP
	run(cpu)
	if cpu.GetR() != 1 {
		t.Errorf("R refresh: expected R=1, got %d", cpu.GetR())
	}
}

// ----------------------------------------------------------------------
// CB prefix instructions
// ----------------------------------------------------------------------

func TestCB_bit_ops(t *testing.T) {
	cpu, mem := newTestCPU(t)
	// BIT 7,A with A=0x80 -> Z clear, N clear.
	cpu.SetA(0x80)
	mem.data[0] = 0xCB
	mem.data[1] = 0x7F // BIT 7,A
	run(cpu)
	if cpu.GetFlag(FLAG_Z) {
		t.Error("BIT 7,A (A=0x80): Z should be clear")
	}
	if cpu.GetFlag(FLAG_N) {
		t.Error("BIT 7,A: N should be clear")
	}
	// BIT 7,A with A=0x00 -> Z set.
	cpu2, mem2 := newTestCPU(t)
	cpu2.SetA(0x00)
	mem2.data[0] = 0xCB
	mem2.data[1] = 0x7F
	run(cpu2)
	if !cpu2.GetFlag(FLAG_Z) {
		t.Error("BIT 7,A (A=0x00): Z should be set")
	}
}

func TestCB_SLA(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x81)
	mem.data[0] = 0xCB
	mem.data[1] = 0x27 // SLA A -> 0x02, carry set
	run(cpu)
	if cpu.GetA() != 0x02 {
		t.Errorf("SLA A: expected 0x02, got %02X", cpu.GetA())
	}
	if !cpu.GetFlag(FLAG_C) {
		t.Error("SLA A: carry should be set")
	}
}

func TestCB_SRL(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x03)
	mem.data[0] = 0xCB
	mem.data[1] = 0x3F // SRL A -> 0x01, carry set
	run(cpu)
	if cpu.GetA() != 0x01 {
		t.Errorf("SRL A: expected 0x01, got %02X", cpu.GetA())
	}
	if !cpu.GetFlag(FLAG_C) {
		t.Error("SRL A: carry should be set")
	}
}

func TestCB_RR(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x01)
	cpu.SetFlagValue(FLAG_C, true)
	mem.data[0] = 0xCB
	mem.data[1] = 0x1F // RR A -> 0x80, carry = old bit0 = 1
	run(cpu)
	if cpu.GetA() != 0x80 {
		t.Errorf("RR A: expected 0x80, got %02X", cpu.GetA())
	}
	if !cpu.GetFlag(FLAG_C) {
		t.Error("RR A: carry should be set (old bit 0)")
	}
}

func TestCB_RL(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetA(0x80)
	mem.data[0] = 0xCB
	mem.data[1] = 0x17 // RL A -> 0x01, carry = old bit7 = 1
	run(cpu)
	if cpu.GetA() != 0x01 {
		t.Errorf("RL A: expected 0x01, got %02X", cpu.GetA())
	}
	if !cpu.GetFlag(FLAG_C) {
		t.Error("RL A: carry should be set (old bit 7)")
	}
}

// ----------------------------------------------------------------------
// Interrupts
// ----------------------------------------------------------------------

func TestNMI(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	mem.data[0x0066] = 0xC9 // RET at NMI vector
	mem.data[0] = 0x00      // NOP
	run(cpu)                // NOP completes, PC=1
	cpu.TriggerNMI()
	run(cpu) // service NMI: PC -> 0x0066
	if cpu.GetPC() != 0x0066 {
		t.Errorf("NMI: expected PC=0x0066, got 0x%04X", cpu.GetPC())
	}
	if cpu.GetSP() != 0xFFFC {
		t.Errorf("NMI: expected SP=0xFFFC, got 0x%04X", cpu.GetSP())
	}
	if cpu.iff1 || cpu.iff2 {
		t.Error("NMI: iff1/iff2 should be cleared")
	}
}

func TestIRQ_IM1(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	cpu.iff1 = true
	cpu.iff2 = true
	cpu.im = 1
	mem.data[0x0038] = 0xC9 // RET at IM1 vector
	mem.data[0] = 0x00      // NOP
	run(cpu)
	cpu.TriggerIRQ()
	run(cpu) // service IRQ: PC -> 0x0038
	if cpu.GetPC() != 0x0038 {
		t.Errorf("IRQ IM1: expected PC=0x0038, got 0x%04X", cpu.GetPC())
	}
	if cpu.iff1 || cpu.iff2 {
		t.Error("IRQ IM1: iff1/iff2 should be cleared")
	}
}

func TestIRQ_IM2(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	cpu.iff1 = true
	cpu.iff2 = true
	cpu.im = 2
	cpu.i = 0x10
	cpu.a = 0x00
	// Vector table entry at 0x1000 points to 0x2000.
	mem.data[0x1000] = 0x00
	mem.data[0x1001] = 0x20
	mem.data[0x2000] = 0xC9 // RET
	mem.data[0] = 0x00      // NOP
	run(cpu)
	cpu.TriggerIRQ()
	run(cpu) // service IRQ IM2: PC -> 0x2000
	if cpu.GetPC() != 0x2000 {
		t.Errorf("IRQ IM2: expected PC=0x2000, got 0x%04X", cpu.GetPC())
	}
}

func TestIRQ_masked_when_disabled(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.iff1 = false
	cpu.im = 1
	mem.data[0] = 0x00 // NOP
	run(cpu)
	cpu.TriggerIRQ()
	run(cpu)
	if cpu.GetPC() != 1 {
		t.Errorf("Masked IRQ: expected PC=1, got 0x%04X", cpu.GetPC())
	}
	if !cpu.irqPending {
		t.Error("Masked IRQ: request should stay pending")
	}
}

func TestEIDelay(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	cpu.iff1 = false
	cpu.iff2 = false
	cpu.im = 1
	mem.data[0x0038] = 0xC9 // RET at IM1 vector
	// Program: EI at 0; IRQ asserted immediately; then NOP at 1.
	mem.data[0] = 0xFB // EI
	mem.data[1] = 0x00 // NOP
	run(cpu)           // executes EI; eiDelay set, iff1 still false
	cpu.TriggerIRQ()   // assert IRQ while EI is still in flight
	run(cpu)           // NOP executes; eiDelayFlop raises iff1 at start
	if cpu.GetPC() != 2 {
		t.Errorf("EI delay: expected PC=2 after NOP, got 0x%04X", cpu.GetPC())
	}
	if !cpu.iff1 {
		t.Error("EI delay: iff1 should be raised after the next instruction")
	}
	run(cpu) // now the IRQ is serviced
	if cpu.GetPC() != 0x0038 {
		t.Errorf("EI delay: expected IRQ serviced at 0x0038, got 0x%04X", cpu.GetPC())
	}
}

func TestHaltWakeByIRQ(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	cpu.iff1 = true
	cpu.im = 1
	mem.data[0x0038] = 0xC9 // RET at IM1 vector
	mem.data[0] = 0x76      // HALT
	run(cpu)
	if !cpu.halted {
		t.Fatal("Expected CPU to be halted")
	}
	cpu.TriggerIRQ()
	run(cpu) // IRQ wakes the halted CPU and vectors to 0x0038
	if cpu.halted {
		t.Error("Expected HALT cleared by IRQ")
	}
	if cpu.GetPC() != 0x0038 {
		t.Errorf("Halt wake: expected PC=0x0038, got 0x%04X", cpu.GetPC())
	}
}

func TestHaltWakeByNMI(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	mem.data[0x0066] = 0xC9 // RET at NMI vector
	mem.data[0] = 0x76      // HALT
	run(cpu)
	if !cpu.halted {
		t.Fatal("Expected CPU to be halted")
	}
	cpu.TriggerNMI()
	run(cpu) // NMI wakes the halted CPU
	if cpu.halted {
		t.Error("Expected HALT cleared by NMI")
	}
	if cpu.GetPC() != 0x0066 {
		t.Errorf("Halt wake: expected PC=0x0066, got 0x%04X", cpu.GetPC())
	}
}

func TestInterruptsSampledAtInstructionBoundary(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	cpu.iff1 = true
	cpu.im = 1
	mem.data[0x0038] = 0xC9 // RET at IM1 vector
	// A 3-byte instruction: LD HL,0x1234. The IRQ must be taken only after
	// the whole instruction completes, not mid-way.
	mem.data[0] = 0x21
	mem.data[1] = 0x34
	mem.data[2] = 0x12
	run(cpu)
	cpu.TriggerIRQ()
	run(cpu) // full instruction completes, then IRQ is taken
	if cpu.GetPC() != 0x0038 {
		t.Errorf("Boundary: expected PC=0x0038, got 0x%04X", cpu.GetPC())
	}
	if cpu.GetHL() != 0x1234 {
		t.Errorf("Boundary: LD HL should have completed, got 0x%04X", cpu.GetHL())
	}
}

func TestDI_blocks_IRQ(t *testing.T) {
	cpu, mem := newTestCPU(t)
	cpu.SetSP(0xFFFE)
	cpu.iff1 = true
	cpu.im = 1
	mem.data[0x0038] = 0xC9
	mem.data[0] = 0xF3 // DI
	run(cpu)
	if cpu.iff1 {
		t.Error("DI: iff1 should be cleared")
	}
	cpu.TriggerIRQ()
	run(cpu)
	if cpu.GetPC() != 1 {
		t.Errorf("DI: IRQ must not be taken, expected PC=1, got 0x%04X", cpu.GetPC())
	}
}
