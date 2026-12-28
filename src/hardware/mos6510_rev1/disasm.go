package mos6510_rev1

import (
	"fmt"
	"strings"
)

// addressingMode enumerates the 6510 addressing modes used by the disassembler.
type addressingMode int

const (
	modeImplied addressingMode = iota
	modeAccumulator
	modeImmediate
	modeZeroPage
	modeZeroPageX
	modeZeroPageY
	modeAbsolute
	modeAbsoluteX
	modeAbsoluteY
	modeIndirectX
	modeIndirectY
	modeRelative
	modeIndirect
)

// opcodeInfo describes a single 6510 opcode: its mnemonic, addressing mode and the
// number of operand bytes that follow the opcode byte in memory (0, 1 or 2).
type opcodeInfo struct {
	mnemonic string
	mode     addressingMode
	operands int
}

// opInfoTable is the complete 256-entry MOS 6510 opcode table. Index == opcode byte.
// Undocumented opcodes use the pseudo-mnemonics common disassemblers report. This
// table is for observation only and never drives execution.
var opInfoTable = [256]opcodeInfo{
	/* 0x00 */ {"BRK", modeImplied, 0},
	/* 0x01 */ {"ORA", modeIndirectX, 1},
	/* 0x02 */ {"JAM", modeImplied, 0},
	/* 0x03 */ {"SLO", modeIndirectX, 1},
	/* 0x04 */ {"NOP", modeZeroPage, 1},
	/* 0x05 */ {"ORA", modeZeroPage, 1},
	/* 0x06 */ {"ASL", modeZeroPage, 1},
	/* 0x07 */ {"SLO", modeZeroPage, 1},
	/* 0x08 */ {"PHP", modeImplied, 0},
	/* 0x09 */ {"ORA", modeImmediate, 1},
	/* 0x0A */ {"ASL", modeAccumulator, 0},
	/* 0x0B */ {"ANC", modeImmediate, 1},
	/* 0x0C */ {"NOP", modeAbsolute, 2},
	/* 0x0D */ {"ORA", modeAbsolute, 2},
	/* 0x0E */ {"ASL", modeAbsolute, 2},
	/* 0x0F */ {"SLO", modeAbsolute, 2},
	/* 0x10 */ {"BPL", modeRelative, 1},
	/* 0x11 */ {"ORA", modeIndirectY, 1},
	/* 0x12 */ {"JAM", modeImplied, 0},
	/* 0x13 */ {"SLO", modeIndirectY, 1},
	/* 0x14 */ {"NOP", modeZeroPageX, 1},
	/* 0x15 */ {"ORA", modeZeroPageX, 1},
	/* 0x16 */ {"ASL", modeZeroPageX, 1},
	/* 0x17 */ {"SLO", modeZeroPageX, 1},
	/* 0x18 */ {"CLC", modeImplied, 0},
	/* 0x19 */ {"ORA", modeAbsoluteY, 2},
	/* 0x1A */ {"NOP", modeImplied, 0},
	/* 0x1B */ {"SLO", modeAbsoluteY, 2},
	/* 0x1C */ {"NOP", modeAbsoluteX, 2},
	/* 0x1D */ {"ORA", modeAbsoluteX, 2},
	/* 0x1E */ {"ASL", modeAbsoluteX, 2},
	/* 0x1F */ {"SLO", modeAbsoluteX, 2},
	/* 0x20 */ {"JSR", modeAbsolute, 2},
	/* 0x21 */ {"AND", modeIndirectX, 1},
	/* 0x22 */ {"JAM", modeImplied, 0},
	/* 0x23 */ {"RLA", modeIndirectX, 1},
	/* 0x24 */ {"BIT", modeZeroPage, 1},
	/* 0x25 */ {"AND", modeZeroPage, 1},
	/* 0x26 */ {"ROL", modeZeroPage, 1},
	/* 0x27 */ {"RLA", modeZeroPage, 1},
	/* 0x28 */ {"PLP", modeImplied, 0},
	/* 0x29 */ {"AND", modeImmediate, 1},
	/* 0x2A */ {"ROL", modeAccumulator, 0},
	/* 0x2B */ {"ANC", modeImmediate, 1},
	/* 0x2C */ {"BIT", modeAbsolute, 2},
	/* 0x2D */ {"AND", modeAbsolute, 2},
	/* 0x2E */ {"ROL", modeAbsolute, 2},
	/* 0x2F */ {"RLA", modeAbsolute, 2},
	/* 0x30 */ {"BMI", modeRelative, 1},
	/* 0x31 */ {"AND", modeIndirectY, 1},
	/* 0x32 */ {"JAM", modeImplied, 0},
	/* 0x33 */ {"RLA", modeIndirectY, 1},
	/* 0x34 */ {"NOP", modeZeroPageX, 1},
	/* 0x35 */ {"AND", modeZeroPageX, 1},
	/* 0x36 */ {"ROL", modeZeroPageX, 1},
	/* 0x37 */ {"RLA", modeZeroPageX, 1},
	/* 0x38 */ {"SEC", modeImplied, 0},
	/* 0x39 */ {"AND", modeAbsoluteY, 2},
	/* 0x3A */ {"NOP", modeImplied, 0},
	/* 0x3B */ {"RLA", modeAbsoluteY, 2},
	/* 0x3C */ {"NOP", modeAbsoluteX, 2},
	/* 0x3D */ {"AND", modeAbsoluteX, 2},
	/* 0x3E */ {"ROL", modeAbsoluteX, 2},
	/* 0x3F */ {"RLA", modeAbsoluteX, 2},
	/* 0x40 */ {"RTI", modeImplied, 0},
	/* 0x41 */ {"ORA", modeIndirectX, 1},
	/* 0x42 */ {"NOP", modeImmediate, 1},
	/* 0x43 */ {"SLO", modeIndirectX, 1},
	/* 0x44 */ {"NOP", modeZeroPage, 1},
	/* 0x45 */ {"ORA", modeZeroPage, 1},
	/* 0x46 */ {"ASL", modeZeroPage, 1},
	/* 0x47 */ {"SLO", modeZeroPage, 1},
	/* 0x48 */ {"PHA", modeImplied, 0},
	/* 0x49 */ {"ORA", modeImmediate, 1},
	/* 0x4A */ {"ASL A", modeAccumulator, 0},
	/* 0x4B */ {"ANC", modeImmediate, 1},
	/* 0x4C */ {"JMP", modeAbsolute, 2},
	/* 0x4D */ {"ORA", modeAbsolute, 2},
	/* 0x4E */ {"ASL", modeAbsolute, 2},
	/* 0x4F */ {"SLO", modeAbsolute, 2},
	/* 0x50 */ {"BVC", modeRelative, 1},
	/* 0x51 */ {"ORA", modeIndirectY, 1},
	/* 0x52 */ {"JAM", modeImplied, 0},
	/* 0x53 */ {"SLO", modeIndirectY, 1},
	/* 0x54 */ {"NOP", modeZeroPageX, 1},
	/* 0x55 */ {"ORA", modeZeroPageX, 1},
	/* 0x56 */ {"ASL", modeZeroPageX, 1},
	/* 0x57 */ {"SLO", modeZeroPageX, 1},
	/* 0x58 */ {"CLI", modeImplied, 0},
	/* 0x59 */ {"ORA", modeAbsoluteY, 2},
	/* 0x5A */ {"NOP", modeImplied, 0},
	/* 0x5B */ {"SLO", modeAbsoluteY, 2},
	/* 0x5C */ {"NOP", modeAbsoluteX, 2},
	/* 0x5D */ {"ORA", modeAbsoluteX, 2},
	/* 0x5E */ {"ASL", modeAbsoluteX, 2},
	/* 0x5F */ {"SLO", modeAbsoluteX, 2},
	/* 0x60 */ {"RTS", modeImplied, 0},
	/* 0x61 */ {"ORA", modeIndirectX, 1},
	/* 0x62 */ {"JAM", modeImplied, 0},
	/* 0x63 */ {"SLO", modeIndirectX, 1},
	/* 0x64 */ {"NOP", modeZeroPage, 1},
	/* 0x65 */ {"ORA", modeZeroPage, 1},
	/* 0x66 */ {"ROR", modeZeroPage, 1},
	/* 0x67 */ {"SLO", modeZeroPage, 1},
	/* 0x68 */ {"PLA", modeImplied, 0},
	/* 0x69 */ {"ORA", modeImmediate, 1},
	/* 0x6A */ {"ROR", modeAccumulator, 0},
	/* 0x6B */ {"ANC", modeImmediate, 1},
	/* 0x6C */ {"JMP", modeIndirect, 2},
	/* 0x6D */ {"ORA", modeAbsolute, 2},
	/* 0x6E */ {"ROR", modeAbsolute, 2},
	/* 0x6F */ {"SLO", modeAbsolute, 2},
	/* 0x70 */ {"BVS", modeRelative, 1},
	/* 0x71 */ {"ORA", modeIndirectY, 1},
	/* 0x72 */ {"JAM", modeImplied, 0},
	/* 0x73 */ {"SLO", modeIndirectY, 1},
	/* 0x74 */ {"NOP", modeZeroPageX, 1},
	/* 0x75 */ {"ORA", modeZeroPageX, 1},
	/* 0x76 */ {"ROR", modeZeroPageX, 1},
	/* 0x77 */ {"SLO", modeZeroPageX, 1},
	/* 0x78 */ {"SEI", modeImplied, 0},
	/* 0x79 */ {"ORA", modeAbsoluteY, 2},
	/* 0x7A */ {"NOP", modeImplied, 0},
	/* 0x7B */ {"SLO", modeAbsoluteY, 2},
	/* 0x7C */ {"NOP", modeAbsoluteX, 2},
	/* 0x7D */ {"ORA", modeAbsoluteX, 2},
	/* 0x7E */ {"ROR", modeAbsoluteX, 2},
	/* 0x7F */ {"SLO", modeAbsoluteX, 2},
	/* 0x80 */ {"NOP", modeImmediate, 1},
	/* 0x81 */ {"STA", modeIndirectX, 1},
	/* 0x82 */ {"NOP", modeImmediate, 1},
	/* 0x83 */ {"SAX", modeIndirectX, 1},
	/* 0x84 */ {"STY", modeZeroPage, 1},
	/* 0x85 */ {"STA", modeZeroPage, 1},
	/* 0x86 */ {"STX", modeZeroPage, 1},
	/* 0x87 */ {"SAX", modeZeroPage, 1},
	/* 0x88 */ {"DEY", modeImplied, 0},
	/* 0x89 */ {"NOP", modeImmediate, 1},
	/* 0x8A */ {"TXA", modeImplied, 0},
	/* 0x8B */ {"XAA", modeImmediate, 1},
	/* 0x8C */ {"STY", modeAbsolute, 2},
	/* 0x8D */ {"STA", modeAbsolute, 2},
	/* 0x8E */ {"STX", modeAbsolute, 2},
	/* 0x8F */ {"SAX", modeAbsolute, 2},
	/* 0x90 */ {"BCC", modeRelative, 1},
	/* 0x91 */ {"STA", modeIndirectY, 1},
	/* 0x92 */ {"JAM", modeImplied, 0},
	/* 0x93 */ {"SHS", modeIndirectY, 1},
	/* 0x94 */ {"STY", modeZeroPageX, 1},
	/* 0x95 */ {"STA", modeZeroPageX, 1},
	/* 0x96 */ {"STX", modeZeroPageY, 1},
	/* 0x97 */ {"SAX", modeZeroPageY, 1},
	/* 0x98 */ {"TYA", modeImplied, 0},
	/* 0x99 */ {"STA", modeAbsoluteY, 2},
	/* 0x9A */ {"TXS", modeImplied, 0},
	/* 0x9B */ {"SHS", modeAbsoluteY, 2},
	/* 0x9C */ {"SHY", modeAbsoluteX, 2},
	/* 0x9D */ {"STA", modeAbsoluteX, 2},
	/* 0x9E */ {"SHX", modeAbsoluteY, 2},
	/* 0x9F */ {"SHX", modeAbsolute, 2},
	/* 0xA0 */ {"LDY", modeImmediate, 1},
	/* 0xA1 */ {"LDA", modeIndirectX, 1},
	/* 0xA2 */ {"LDX", modeImmediate, 1},
	/* 0xA3 */ {"LAX", modeIndirectX, 1},
	/* 0xA4 */ {"LDY", modeZeroPage, 1},
	/* 0xA5 */ {"LDA", modeZeroPage, 1},
	/* 0xA6 */ {"LDX", modeZeroPage, 1},
	/* 0xA7 */ {"LAX", modeZeroPage, 1},
	/* 0xA8 */ {"TAY", modeImplied, 0},
	/* 0xA9 */ {"LDA", modeImmediate, 1},
	/* 0xAA */ {"TAX", modeImplied, 0},
	/* 0xAB */ {"XTX", modeImmediate, 1},
	/* 0xAC */ {"LDY", modeAbsolute, 2},
	/* 0xAD */ {"LDA", modeAbsolute, 2},
	/* 0xAE */ {"LDX", modeAbsolute, 2},
	/* 0xAF */ {"LAX", modeAbsolute, 2},
	/* 0xB0 */ {"BCS", modeRelative, 1},
	/* 0xB1 */ {"LDA", modeIndirectY, 1},
	/* 0xB2 */ {"JAM", modeImplied, 0},
	/* 0xB3 */ {"LAX", modeIndirectY, 1},
	/* 0xB4 */ {"LDY", modeZeroPageX, 1},
	/* 0xB5 */ {"LDA", modeZeroPageX, 1},
	/* 0xB6 */ {"LDX", modeZeroPageY, 1},
	/* 0xB7 */ {"LAX", modeZeroPageY, 1},
	/* 0xB8 */ {"CLV", modeImplied, 0},
	/* 0xB9 */ {"LDA", modeAbsoluteY, 2},
	/* 0xBA */ {"TSX", modeImplied, 0},
	/* 0xBB */ {"LAS", modeAbsoluteY, 2},
	/* 0xBC */ {"LDY", modeAbsoluteX, 2},
	/* 0xBD */ {"LDA", modeAbsoluteX, 2},
	/* 0xBE */ {"LDX", modeAbsoluteY, 2},
	/* 0xBF */ {"LAX", modeAbsoluteY, 2},
	/* 0xC0 */ {"CPY", modeImmediate, 1},
	/* 0xC1 */ {"CMP", modeIndirectX, 1},
	/* 0xC2 */ {"NOP", modeImmediate, 1},
	/* 0xC3 */ {"DCP", modeIndirectX, 1},
	/* 0xC4 */ {"CPY", modeZeroPage, 1},
	/* 0xC5 */ {"CMP", modeZeroPage, 1},
	/* 0xC6 */ {"DEC", modeZeroPage, 1},
	/* 0xC7 */ {"DCP", modeZeroPage, 1},
	/* 0xC8 */ {"INY", modeImplied, 0},
	/* 0xC9 */ {"CMP", modeImmediate, 1},
	/* 0xCA */ {"DEX", modeImplied, 0},
	/* 0xCB */ {"AXS", modeImmediate, 1},
	/* 0xCC */ {"CPY", modeAbsolute, 2},
	/* 0xCD */ {"CMP", modeAbsolute, 2},
	/* 0xCE */ {"DEC", modeAbsolute, 2},
	/* 0xCF */ {"DCP", modeAbsolute, 2},
	/* 0xD0 */ {"BNE", modeRelative, 1},
	/* 0xD1 */ {"CMP", modeIndirectY, 1},
	/* 0xD2 */ {"JAM", modeImplied, 0},
	/* 0xD3 */ {"DCP", modeIndirectY, 1},
	/* 0xD4 */ {"NOP", modeZeroPageX, 1},
	/* 0xD5 */ {"CMP", modeZeroPageX, 1},
	/* 0xD6 */ {"DEC", modeZeroPageX, 1},
	/* 0xD7 */ {"DCP", modeZeroPageX, 1},
	/* 0xD8 */ {"CLD", modeImplied, 0},
	/* 0xD9 */ {"CMP", modeAbsoluteY, 2},
	/* 0xDA */ {"NOP", modeImplied, 0},
	/* 0xDB */ {"DCP", modeAbsoluteY, 2},
	/* 0xDC */ {"NOP", modeAbsoluteX, 2},
	/* 0xDD */ {"CMP", modeAbsoluteX, 2},
	/* 0xDE */ {"DEC", modeAbsoluteX, 2},
	/* 0xDF */ {"DCP", modeAbsoluteX, 2},
	/* 0xE0 */ {"CPX", modeImmediate, 1},
	/* 0xE1 */ {"SBC", modeIndirectX, 1},
	/* 0xE2 */ {"NOP", modeImmediate, 1},
	/* 0xE3 */ {"ISB", modeIndirectX, 1},
	/* 0xE4 */ {"CPX", modeZeroPage, 1},
	/* 0xE5 */ {"SBC", modeZeroPage, 1},
	/* 0xE6 */ {"INC", modeZeroPage, 1},
	/* 0xE7 */ {"ISB", modeZeroPage, 1},
	/* 0xE8 */ {"INX", modeImplied, 0},
	/* 0xE9 */ {"SBC", modeImmediate, 1},
	/* 0xEA */ {"NOP", modeImplied, 0},
	/* 0xEB */ {"SBC", modeImmediate, 1},
	/* 0xEC */ {"CPX", modeAbsolute, 2},
	/* 0xED */ {"SBC", modeAbsolute, 2},
	/* 0xEE */ {"INC", modeAbsolute, 2},
	/* 0xEF */ {"ISB", modeAbsolute, 2},
	/* 0xF0 */ {"BEQ", modeRelative, 1},
	/* 0xF1 */ {"SBC", modeIndirectY, 1},
	/* 0xF2 */ {"JAM", modeImplied, 0},
	/* 0xF3 */ {"ISB", modeIndirectY, 1},
	/* 0xF4 */ {"NOP", modeZeroPageX, 1},
	/* 0xF5 */ {"SBC", modeZeroPageX, 1},
	/* 0xF6 */ {"INC", modeZeroPageX, 1},
	/* 0xF7 */ {"ISB", modeZeroPageX, 1},
	/* 0xF8 */ {"SED", modeImplied, 0},
	/* 0xF9 */ {"SBC", modeAbsoluteY, 2},
	/* 0xFA */ {"NOP", modeImplied, 0},
	/* 0xFB */ {"ISB", modeAbsoluteY, 2},
	/* 0xFC */ {"NOP", modeAbsoluteX, 2},
	/* 0xFD */ {"SBC", modeAbsoluteX, 2},
	/* 0xFE */ {"INC", modeAbsoluteX, 2},
	/* 0xFF */ {"ISB", modeAbsoluteX, 2},
}

// disassembler decodes 6510 instructions from raw bytes. It holds no CPU state;
// Format is pure and the CPU.Disasm method supplies bytes read from the bus.
type disassembler struct{}

// Format renders one instruction as "PC: BYTES    MNEMONIC OPERAND".
// pc is the address of the opcode byte; ops are the operand bytes that follow.
func (d disassembler) Format(pc uint16, op uint8, ops []uint8) string {
	info := opInfoTable[op]

	var b strings.Builder
	fmt.Fprintf(&b, "%04X: %02X", pc, op)
	for _, o := range ops {
		fmt.Fprintf(&b, " %02X", o)
	}
	// Pad so the mnemonic column lines up for 0, 1 and 2 operand bytes.
	pad := 9 - len(ops)*3
	if pad < 0 {
		pad = 0
	}
	b.WriteString(strings.Repeat(" ", pad))

	b.WriteString(info.mnemonic)
	if len(ops) > 0 {
		b.WriteString(" ")
		if info.mode == modeRelative {
			// Branch target = address of the next instruction + signed offset.
			target := uint16(int(pc)+2) + uint16(int(int8(ops[0])))
			fmt.Fprintf(&b, "$%04X", target)
		} else {
			b.WriteString(formatOperand(info.mode, ops))
		}
	}
	return b.String()
}

// formatOperand renders the operand portion of an instruction per its mode.
func formatOperand(mode addressingMode, ops []uint8) string {
	if len(ops) == 0 {
		return ""
	}
	// 16-bit operand modes need two bytes; treat a short slice as 0x00 high byte.
	var hi uint16
	if len(ops) > 1 {
		hi = uint16(ops[1])
	}
	switch mode {
	case modeImmediate:
		return fmt.Sprintf("#$%02X", ops[0])
	case modeZeroPage:
		return fmt.Sprintf("$%02X", ops[0])
	case modeZeroPageX:
		return fmt.Sprintf("$%02X,X", ops[0])
	case modeZeroPageY:
		return fmt.Sprintf("$%02X,Y", ops[0])
	case modeAbsolute:
		return fmt.Sprintf("$%04X", uint16(ops[0])|hi<<8)
	case modeAbsoluteX:
		return fmt.Sprintf("$%04X,X", uint16(ops[0])|hi<<8)
	case modeAbsoluteY:
		return fmt.Sprintf("$%04X,Y", uint16(ops[0])|hi<<8)
	case modeIndirectX:
		return fmt.Sprintf("($%02X,X)", ops[0])
	case modeIndirectY:
		return fmt.Sprintf("($%02X),Y", ops[0])
	case modeIndirect:
		return fmt.Sprintf("($%04X)", uint16(ops[0])|hi<<8)
	case modeRelative:
		// Relative operands are a signed offset from the next instruction.
		return fmt.Sprintf("%+03d", int8(ops[0]))
	default:
		return ""
	}
}

// Disasm decodes the instruction at addr by reading the opcode and its operand
// bytes from the bus (via ReadDirect, which bypasses RDY/AEC so the peek does not
// disturb the machine). It is observation-only: no CPU state is modified.
func (cpu *CPU) Disasm(addr uint16) string {
	op := cpu.bus.ReadDirect(addr)
	info := opInfoTable[op]

	ops := make([]uint8, info.operands)
	for n := 0; n < info.operands; n++ {
		ops[n] = cpu.bus.ReadDirect(addr + uint16(n) + 1)
	}
	return disassembler{}.Format(addr, op, ops)
}
