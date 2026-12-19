package z80

// Following the mos6510_rev1 design pattern: every instruction is a chain of
// micro-ops stored in cpu.next; Emulate() executes one micro-op per call.
// Each micro-op performs exactly one bus cycle (fetch, read or write) and
// then chains to the next micro-op, or back to the decoder instOpINI when the
// instruction is complete.

// MicroOp describes one opcode: its base T-state cost and the number of
// operand bytes to consume after the opcode byte.
type MicroOp struct {
	tStates int // base T-state cost (excluding extra cycles for page crosses etc.)
	bytes   int // additional operand bytes after the opcode (0 = none)
}

// opTables maps every opcode (main, CB, ED) to its micro-op descriptor.
var opTables = [3][256]MicroOp{}

func init() {
	initMainTable()
	initCBTable()
	initEDTable()
}

// tables.go — complete Z80 micro-op T-state tables.
//
// Each opcode maps to a microop{tstates, bytes} descriptor where:
//   - tstates: base T-state cost (excluding extra cycles for page crosses, etc.)
//   - bytes:   number of operand bytes to consume after the opcode byte
//
// Prefix opcodes (CB=0xCB, ED=0xED, DD=0xDD, FD=0xFD) consume 1 byte (the prefix
// itself) and dispatch to the appropriate sub-table. DD/FD act as NOP-like: the
// prefix is consumed and the following opcode executes as if it were the main set
// (IX/IY not emulated).

func initMainTable() {
	// 0x00-0x0F
	opTables[0][0x00] = MicroOp{4, 0}  // NOP
	opTables[0][0x01] = MicroOp{10, 2} // LD BC,nn
	opTables[0][0x02] = MicroOp{7, 0}  // LD (BC),A
	opTables[0][0x03] = MicroOp{6, 0}  // INC BC
	opTables[0][0x04] = MicroOp{4, 0}  // INC B
	opTables[0][0x05] = MicroOp{4, 0}  // DEC B
	opTables[0][0x06] = MicroOp{7, 1}  // LD B,n
	opTables[0][0x07] = MicroOp{4, 0}  // RLCA
	opTables[0][0x08] = MicroOp{4, 0}  // EX AF,AF'
	opTables[0][0x09] = MicroOp{11, 0} // ADD HL,BC
	opTables[0][0x0A] = MicroOp{7, 0}  // LD A,(BC)
	opTables[0][0x0B] = MicroOp{6, 0}  // DEC BC
	opTables[0][0x0C] = MicroOp{4, 0}  // INC C
	opTables[0][0x0D] = MicroOp{4, 0}  // DEC C
	opTables[0][0x0E] = MicroOp{7, 1}  // LD C,n
	opTables[0][0x0F] = MicroOp{4, 0}  // RRCA

	// 0x10-0x1F
	opTables[0][0x10] = MicroOp{8, 1}  // DJNZ e (8 T not taken, 13 T taken)
	opTables[0][0x11] = MicroOp{10, 2} // LD DE,nn
	opTables[0][0x12] = MicroOp{7, 0}  // LD (DE),A
	opTables[0][0x13] = MicroOp{6, 0}  // INC DE
	opTables[0][0x14] = MicroOp{4, 0}  // INC D
	opTables[0][0x15] = MicroOp{4, 0}  // DEC D
	opTables[0][0x16] = MicroOp{7, 1}  // LD D,n
	opTables[0][0x17] = MicroOp{4, 0}  // RLA
	opTables[0][0x18] = MicroOp{12, 1} // JR e (always taken)
	opTables[0][0x19] = MicroOp{11, 0} // ADD HL,DE
	opTables[0][0x1A] = MicroOp{7, 0}  // LD A,(DE)
	opTables[0][0x1B] = MicroOp{6, 0}  // DEC DE
	opTables[0][0x1C] = MicroOp{4, 0}  // INC E
	opTables[0][0x1D] = MicroOp{4, 0}  // DEC E
	opTables[0][0x1E] = MicroOp{7, 1}  // LD E,n
	opTables[0][0x1F] = MicroOp{4, 0}  // RRA

	// 0x20-0x2F
	opTables[0][0x20] = MicroOp{7, 1}  // JR NZ,e (7 T not taken, 12 T taken)
	opTables[0][0x21] = MicroOp{10, 2} // LD HL,nn
	opTables[0][0x22] = MicroOp{16, 2} // LD (nn),HL
	opTables[0][0x23] = MicroOp{6, 0}  // INC HL
	opTables[0][0x24] = MicroOp{4, 0}  // INC H
	opTables[0][0x25] = MicroOp{4, 0}  // DEC H
	opTables[0][0x26] = MicroOp{7, 1}  // LD H,n
	opTables[0][0x27] = MicroOp{4, 0}  // DAA
	opTables[0][0x28] = MicroOp{7, 1}  // JR Z,e (7 T not taken, 12 T taken)
	opTables[0][0x29] = MicroOp{11, 0} // ADD HL,HL
	opTables[0][0x2A] = MicroOp{16, 2} // LD HL,(nn)
	opTables[0][0x2B] = MicroOp{6, 0}  // DEC HL
	opTables[0][0x2C] = MicroOp{4, 0}  // INC L
	opTables[0][0x2D] = MicroOp{4, 0}  // DEC L
	opTables[0][0x2E] = MicroOp{7, 1}  // LD L,n
	opTables[0][0x2F] = MicroOp{4, 0}  // CPL

	// 0x30-0x3F
	opTables[0][0x30] = MicroOp{7, 1}  // JR NC,e (7 T not taken, 12 T taken)
	opTables[0][0x31] = MicroOp{10, 2} // LD SP,nn
	opTables[0][0x32] = MicroOp{16, 2} // LD (nn),A
	opTables[0][0x33] = MicroOp{6, 0}  // INC SP
	opTables[0][0x34] = MicroOp{11, 0} // INC (HL) (11 T: read-modify-write via HL)
	opTables[0][0x35] = MicroOp{11, 0} // DEC (HL) (11 T)
	opTables[0][0x36] = MicroOp{10, 1} // LD (HL),n
	opTables[0][0x37] = MicroOp{4, 0}  // SCF
	opTables[0][0x38] = MicroOp{7, 1}  // JR C,e (7 T not taken, 12 T taken)
	opTables[0][0x39] = MicroOp{11, 0} // ADD HL,SP
	opTables[0][0x3A] = MicroOp{16, 2} // LD A,(nn)
	opTables[0][0x3B] = MicroOp{6, 0}  // DEC SP
	opTables[0][0x3C] = MicroOp{4, 0}  // INC A
	opTables[0][0x3D] = MicroOp{4, 0}  // DEC A
	opTables[0][0x3E] = MicroOp{7, 1}  // LD A,n
	opTables[0][0x3F] = MicroOp{4, 0}  // CCF

	// 0x40-0x7F: LD r,r' group. Register code 6 = (HL)/(IX+d), 7 = A.
	// LD r,r' = 4 T; LD r,(HL) (src=6) and LD (HL),r (dst=6) = 7 T;
	// HALT (0x76) = 4 T.
	for op := 0x40; op <= 0x7F; op++ {
		opTables[0][op] = MicroOp{4, 0}
	}
	// LD r,(HL): src bits[2:0] == 6 -> 0x46,0x4E,0x56,0x5E,0x66,0x6E,0x7E
	for op := 0x46; op <= 0x7E; op += 8 {
		opTables[0][op] = MicroOp{7, 0}
	}
	// LD (HL),r: dst bits[5:3] == 6 -> 0x70,0x71,0x72,0x73,0x74,0x75,0x77
	for op := 0x70; op <= 0x75; op++ {
		opTables[0][op] = MicroOp{7, 0}
	}
	opTables[0][0x77] = MicroOp{7, 0} // LD (HL),A
	opTables[0][0x76] = MicroOp{4, 0} // HALT (special handling in micro-op)

	// 0x80-0xBF: ALU ops on A (4 T each, 7 T with the (HL) operand)
	for op := 0x80; op <= 0xBF; op++ {
		opTables[0][op] = MicroOp{4, 0}
	}
	for op := 0x86; op <= 0xBE; op += 8 {
		opTables[0][op] = MicroOp{7, 0} // ADD/ADC/SUB/SBC/AND/XOR/OR/CP (HL)
	}

	// 0xC0-0xFF: returns, calls, etc.
	opTables[0][0xC0] = MicroOp{5, 0}  // RET NZ (5 T not taken, 11 T taken)
	opTables[0][0xC1] = MicroOp{10, 0} // POP BC
	opTables[0][0xC2] = MicroOp{10, 2} // JP NZ,nn (10 T both cases)
	opTables[0][0xC3] = MicroOp{10, 2} // JP nn
	opTables[0][0xC4] = MicroOp{10, 2} // CALL NZ,nn (10 T not taken, 17 T taken)
	opTables[0][0xC5] = MicroOp{11, 0} // PUSH BC
	opTables[0][0xC6] = MicroOp{7, 1}  // ADD A,n
	opTables[0][0xC7] = MicroOp{11, 0} // RST 00H
	opTables[0][0xC8] = MicroOp{5, 0}  // RET Z (5 T not taken, 11 T taken)
	opTables[0][0xC9] = MicroOp{10, 0} // RET (unconditional, 10 T)
	opTables[0][0xCA] = MicroOp{10, 2} // JP Z,nn
	opTables[0][0xCB] = MicroOp{1, 0}  // CB prefix (dispatches to CB table)
	opTables[0][0xCC] = MicroOp{10, 2} // CALL Z,nn
	opTables[0][0xCD] = MicroOp{17, 2} // CALL nn
	opTables[0][0xCE] = MicroOp{7, 1}  // ADC A,n
	opTables[0][0xCF] = MicroOp{11, 0} // RST 08H

	opTables[0][0xD0] = MicroOp{5, 0}  // RET NC
	opTables[0][0xD1] = MicroOp{10, 0} // POP DE
	opTables[0][0xD2] = MicroOp{10, 2} // JP NC,nn
	opTables[0][0xD3] = MicroOp{11, 1} // OUT (n),A
	opTables[0][0xD4] = MicroOp{10, 2} // CALL NC,nn
	opTables[0][0xD5] = MicroOp{11, 0} // PUSH DE
	opTables[0][0xD6] = MicroOp{7, 1}  // SUB A,n
	opTables[0][0xD7] = MicroOp{11, 0} // RST 10H
	opTables[0][0xD8] = MicroOp{5, 0}  // RET C
	opTables[0][0xD9] = MicroOp{14, 0} // EXX (exchange with shadow registers)
	opTables[0][0xDA] = MicroOp{10, 2} // JP C,nn
	opTables[0][0xDB] = MicroOp{11, 1} // IN A,(n)
	opTables[0][0xDC] = MicroOp{10, 2} // CALL C,nn
	opTables[0][0xDD] = MicroOp{1, 0}  // DD prefix (IX, NOP-like)
	opTables[0][0xDE] = MicroOp{7, 1}  // SBC A,n
	opTables[0][0xDF] = MicroOp{11, 0} // RST 18H

	opTables[0][0xE0] = MicroOp{5, 0}  // RET PO
	opTables[0][0xE1] = MicroOp{10, 0} // POP HL
	opTables[0][0xE2] = MicroOp{10, 2} // JP PO,nn
	opTables[0][0xE3] = MicroOp{19, 0} // EX (SP),HL
	opTables[0][0xE4] = MicroOp{10, 2} // CALL PO,nn
	opTables[0][0xE5] = MicroOp{11, 0} // PUSH HL
	opTables[0][0xE6] = MicroOp{7, 1}  // AND A,n
	opTables[0][0xE7] = MicroOp{11, 0} // RST 20H
	opTables[0][0xE8] = MicroOp{5, 0}  // RET PE
	opTables[0][0xE9] = MicroOp{4, 0}  // JP (HL)
	opTables[0][0xEA] = MicroOp{10, 2} // JP PE,nn
	opTables[0][0xEB] = MicroOp{4, 0}  // EX DE,HL
	opTables[0][0xEC] = MicroOp{10, 2} // CALL PE,nn
	opTables[0][0xED] = MicroOp{1, 0}  // ED prefix (dispatches to ED table)
	opTables[0][0xEE] = MicroOp{7, 1}  // XOR A,n
	opTables[0][0xEF] = MicroOp{11, 0} // RST 28H

	opTables[0][0xF0] = MicroOp{5, 0}  // RET P/M
	opTables[0][0xF1] = MicroOp{10, 0} // POP AF
	opTables[0][0xF2] = MicroOp{10, 2} // JP P/M,nn
	opTables[0][0xF3] = MicroOp{4, 0}  // DI
	opTables[0][0xF4] = MicroOp{10, 2} // CALL P/M,nn
	opTables[0][0xF5] = MicroOp{11, 0} // PUSH AF
	opTables[0][0xF6] = MicroOp{7, 1}  // OR A,n
	opTables[0][0xF7] = MicroOp{11, 0} // RST 30H
	opTables[0][0xF8] = MicroOp{5, 0}  // RET M
	opTables[0][0xF9] = MicroOp{6, 0}  // LD SP,HL
	opTables[0][0xFA] = MicroOp{10, 2} // JP M,nn
	opTables[0][0xFB] = MicroOp{4, 0}  // EI
	opTables[0][0xFC] = MicroOp{10, 2} // CALL M,nn
	opTables[0][0xFD] = MicroOp{1, 0}  // FD prefix (IY, NOP-like)
	opTables[0][0xFE] = MicroOp{7, 1}  // CP n
	opTables[0][0xFF] = MicroOp{11, 0} // RST 38H
}

func initCBTable() {
	// CB-prefixed instructions. Register-operand forms are 8 T; (HL) forms cost
	// more: rotates 15 T, BIT 12 T, RES/SET 15 T.
	// 0x00-0x3F: RLC/RR/RL/RR/SLA/SRA/SRL/SLL
	for op := 0x00; op <= 0x3F; op++ {
		opTables[1][op] = MicroOp{8, 0}
	}
	for op := 0x06; op <= 0x3E; op += 8 {
		opTables[1][op] = MicroOp{15, 0} // rotate/shift (HL)
	}

	// 0x40-0x7F: BIT b,r (8 T reg, 12 T (HL))
	for op := 0x40; op <= 0x7F; op++ {
		opTables[1][op] = MicroOp{8, 0}
	}
	for op := 0x46; op <= 0x7E; op += 8 {
		opTables[1][op] = MicroOp{12, 0} // BIT b,(HL)
	}

	// 0x80-0xBF: RES b,r (8 T reg, 15 T (HL))
	for op := 0x80; op <= 0xBF; op++ {
		opTables[1][op] = MicroOp{8, 0}
	}
	for op := 0x86; op <= 0xBE; op += 8 {
		opTables[1][op] = MicroOp{15, 0} // RES b,(HL)
	}

	// 0xC0-0xFF: SET b,r (8 T reg, 15 T (HL))
	for op := 0xC0; op <= 0xFF; op++ {
		opTables[1][op] = MicroOp{8, 0}
	}
	for op := 0xC6; op <= 0xFE; op += 8 {
		opTables[1][op] = MicroOp{15, 0} // SET b,(HL)
	}
}

func initEDTable() {
	// ED-prefixed instruction timing from the authoritative Z80 opcode map
	// (Z80 User Manual / Zlogop.com). Every opcode that exists is listed here;
	// all undefined ED opcodes default to NOP-like with 8 T-states.
	//
	// Descriptor: microop{tstates, bytes} where tstates is the base cost of the
	// instruction (single-pass cost for repeated block ops; the executor adds
	// the extra cycles per iteration) and bytes is the number of operand bytes
	// after the opcode byte.

	// --- 12 T: IN r,(C) / OUT (C),r ---
	// IN B,(C)=0x40, IN C,(C)=0x48, IN D,(C)=0x50, IN E,(C)=0x58,
	// IN H,(C)=0x60, IN L,(C)=0x68, IN A,(C)=0x78.
	opTables[2][0x40] = MicroOp{12, 0} // IN B,(C)
	opTables[2][0x48] = MicroOp{12, 0} // IN C,(C)
	opTables[2][0x50] = MicroOp{12, 0} // IN D,(C)
	opTables[2][0x58] = MicroOp{12, 0} // IN E,(C)
	opTables[2][0x60] = MicroOp{12, 0} // IN H,(C)
	opTables[2][0x68] = MicroOp{12, 0} // IN L,(C)
	opTables[2][0x78] = MicroOp{12, 0} // IN A,(C)
	// OUT (C),B=0x41, OUT (C),C=0x49, OUT (C),D=0x51, OUT (C),E=0x59,
	// OUT (C),H=0x61, OUT (C),L=0x69, OUT (C),0=0x71, OUT (C),A=0x79.
	opTables[2][0x41] = MicroOp{12, 0} // OUT (C),B
	opTables[2][0x49] = MicroOp{12, 0} // OUT (C),C
	opTables[2][0x51] = MicroOp{12, 0} // OUT (C),D
	opTables[2][0x59] = MicroOp{12, 0} // OUT (C),E
	opTables[2][0x61] = MicroOp{12, 0} // OUT (C),H
	opTables[2][0x69] = MicroOp{12, 0} // OUT (C),L
	opTables[2][0x71] = MicroOp{12, 0} // OUT (C),0
	opTables[2][0x79] = MicroOp{12, 0} // OUT (C),A

	// --- 15 T: 16-bit ADC/SBC HL,rr ---
	opTables[2][0x42] = MicroOp{15, 0} // SBC HL,BC
	opTables[2][0x4A] = MicroOp{15, 0} // ADC HL,BC
	opTables[2][0x52] = MicroOp{15, 0} // SBC HL,DE
	opTables[2][0x5A] = MicroOp{15, 0} // ADC HL,DE
	opTables[2][0x62] = MicroOp{15, 0} // SBC HL,HL
	opTables[2][0x6A] = MicroOp{15, 0} // ADC HL,HL
	opTables[2][0x72] = MicroOp{15, 0} // SBC HL,SP
	opTables[2][0x7A] = MicroOp{15, 0} // ADC HL,SP

	// --- 20 T: LD (nn),rr / LD rr,(nn) ---
	opTables[2][0x43] = MicroOp{20, 2} // LD (nn),BC
	opTables[2][0x4B] = MicroOp{20, 2} // LD BC,(nn)
	opTables[2][0x53] = MicroOp{20, 2} // LD (nn),DE
	opTables[2][0x5B] = MicroOp{20, 2} // LD DE,(nn)
	opTables[2][0x73] = MicroOp{20, 2} // LD (nn),SP
	opTables[2][0x7B] = MicroOp{20, 2} // LD SP,(nn)

	// --- Single-opcode ED specials ---
	opTables[2][0x44] = MicroOp{16, 0} // NEG
	opTables[2][0x45] = MicroOp{14, 0} // RETN
	opTables[2][0x4D] = MicroOp{14, 0} // RETI
	opTables[2][0x46] = MicroOp{8, 0}  // IM 0
	opTables[2][0x56] = MicroOp{8, 0}  // IM 1
	opTables[2][0x66] = MicroOp{8, 0}  // IM 2
	opTables[2][0x76] = MicroOp{8, 0}  // IM 0 (alternate encoding)
	opTables[2][0x47] = MicroOp{9, 0}  // LD I,A
	opTables[2][0x4F] = MicroOp{9, 0}  // LD R,A
	opTables[2][0x57] = MicroOp{9, 0}  // LD A,I
	opTables[2][0x5F] = MicroOp{9, 0}  // LD A,R
	opTables[2][0x67] = MicroOp{18, 0} // RRD
	opTables[2][0x6F] = MicroOp{18, 0} // RLD

	// --- Block transfer/search instructions ---
	// Single-pass base costs: LDI/LDD/INI/IND/OUTI/OUTD/CPI/CPD = 16 T;
	// the repeated forms (LDIR/CPIR/...) cost 21 T per iteration and 16 T on
	// the final (BC==0) pass; the executor charges the extra cycles.
	opTables[2][0xA0] = MicroOp{16, 0} // LDI
	opTables[2][0xA1] = MicroOp{16, 0} // CPI
	opTables[2][0xA2] = MicroOp{16, 0} // INI
	opTables[2][0xA3] = MicroOp{16, 0} // OUTI
	opTables[2][0xA8] = MicroOp{16, 0} // LDD
	opTables[2][0xA9] = MicroOp{16, 0} // CPD
	opTables[2][0xAA] = MicroOp{16, 0} // IND
	opTables[2][0xAB] = MicroOp{16, 0} // OUTD
	opTables[2][0xB0] = MicroOp{21, 0} // LDIR
	opTables[2][0xB1] = MicroOp{21, 0} // CPIR
	opTables[2][0xB2] = MicroOp{21, 0} // INIR
	opTables[2][0xB3] = MicroOp{21, 0} // OTIR
	opTables[2][0xB8] = MicroOp{21, 0} // LDDR
	opTables[2][0xB9] = MicroOp{21, 0} // CPDR
	opTables[2][0xBA] = MicroOp{21, 0} // INDR
	opTables[2][0xBB] = MicroOp{21, 0} // OTDR

	// Everything else in the ED space defaults to 8 T (NOP-like).
	for op := 0x00; op <= 0xFF; op++ {
		if opTables[2][op].tStates == 0 {
			opTables[2][op] = MicroOp{8, 0}
		}
	}
}
