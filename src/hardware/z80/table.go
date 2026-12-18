package z80

// This file builds the CPU instruction tables: the main 256-entry table,
// the CB-prefixed table and the ED-prefixed table.
//
// Every opcode in the main table has an explicit binding.  Unassigned
// slots (and the unassigned slots of the CB / ED tables) fall back to a
// NOP template created in executeInstruction, which costs 4 T-states.
//
// Binding convention (see op.go):
//   operand1 / operand2 -> template.operand1 / template.operand2
//   immediateLen        -> inst.immediate  (also mirrored into inst.offset
//                          for signed forms when fetched by fetchInstruction)
//   extra               -> template.extra (condition codes, RST targets, ...)
//
// Condition codes (extra, per conditionHolds in op_more.go):
//   0=NZ  1=Z  2=NC  3=C  4=PO  5=PE  6=P  7=M

// ----------------------------------------------------------------------
// Register index constants used by the bindings.
const (
	tRegB = iota
	tRegC
	tRegD
	tRegE
	tRegH
	tRegL
	tRegA
	tRegBC
	tRegDE
	tRegHL
	tRegSP = REG_SP // Must match REG_SP (15), not continue iota (would be 10 = REG_I).

	// Shadow register pairs (aliases of the REG_* constants in z80.go).
	tRegBCP = REG_BCP
	tRegDEP = REG_DEP
	tRegHLP = REG_HLP
)

// ----------------------------------------------------------------------
// Instruction form identifiers (used as the iType of each template).
// These are aliases of the canonical InstructionType constants so the
// table code can use the short names while the handler code uses the
// TYPE_ names.
const (
	fNone       = TYPE_NONE
	fImmN       = TYPE_IMM_N
	fImmNN      = TYPE_IMM_NN
	fOffset     = TYPE_OFFSET
	fDisp       = TYPE_DISP
	fOffsetImmN = TYPE_OFFSET_IMM_N
)

// bind adds an explicit template for op in the main table.
//
// The form argument is an InstructionType (see the fNone..fOffsetImmN
// constants).  m1/m2/extra are raw operand values stored into the int16
// template fields; immediateLen, tStates and rIncrement are cast to the
// template's own field types.
func (cpu *Z80) bind(op byte, form InstructionType, m1, m2, extra int, immediateLen int, tStates uint8, rIncrement uint, method func(*Z80, *Instruction)) {
	cpu.instructionTable[op] = &InstructionTemplate{
		iType:        form,
		operand1:     int16(m1),
		operand2:     int16(m2),
		extra:        int16(extra),
		immediateLen: immediateLen,
		rIncrement:   rIncrement,
		tStates:      tStates,
		handler:      func(inst *Instruction) { method(cpu, inst) },
	}
}

// bindCB adds a template for an entry of the CB table.  CB instructions
// never fetch operands beyond the prefix itself.
func (cpu *Z80) bindCB(op byte, m1, m2, extra int, tStates uint8, method func(*Z80, *Instruction)) {
	cpu.instructionTableCB[op] = &InstructionTemplate{
		iType:      TYPE_NONE,
		operand1:   int16(m1),
		operand2:   int16(m2),
		extra:      int16(extra),
		tStates:    tStates,
		handler:    func(inst *Instruction) { method(cpu, inst) },
		rIncrement: 1,
	}
}

// bindED adds a template for an entry of the ED table.
func (cpu *Z80) bindED(op byte, form InstructionType, m1, m2, extra int, immediateLen int, tStates uint8, rIncrement uint, method func(*Z80, *Instruction)) {
	cpu.instructionTableED[op] = &InstructionTemplate{
		iType:        form,
		operand1:     int16(m1),
		operand2:     int16(m2),
		extra:        int16(extra),
		immediateLen: immediateLen,
		rIncrement:   rIncrement,
		tStates:      tStates,
		handler:      func(inst *Instruction) { method(cpu, inst) },
	}
}

// buildInstructionTable fills the main, CB and ED instruction tables.
func (cpu *Z80) buildInstructionTable() {
	cpu.buildMainTable()
	cpu.buildCBTable()
	cpu.buildEDTable()
}

// ----------------------------------------------------------------------
// Main table.
func (cpu *Z80) buildMainTable() {
	b := cpu.bind

	// 0x00-0x07
	b(0x00, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instNOP)
	b(0x01, fImmNN, tRegBC, 0, 0, 2, 12, 1, (*Z80).instLD_RR_NN)
	b(0x02, fNone, tRegBC, 0, 0, 0, 7, 1, (*Z80).instLD_MRR_R)
	b(0x03, fNone, tRegBC, 0, 0, 0, 6, 1, (*Z80).instINC_RR)
	b(0x04, fNone, tRegB, 0, 0, 0, 4, 1, (*Z80).instINC_R)
	b(0x05, fNone, tRegB, 0, 0, 0, 4, 1, (*Z80).instDEC_R)
	b(0x06, fImmN, tRegB, 0, 0, 1, 7, 1, (*Z80).instLD_R_N)
	b(0x07, fNone, tRegA, 0, 0, 0, 4, 1, (*Z80).instRLCA)
	b(0x08, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instEX_AF_AF)
	b(0x09, fNone, tRegHL, tRegBC, 0, 0, 11, 1, (*Z80).instADD_HL_RR)
	b(0x0A, fNone, tRegBC, 0, 0, 0, 7, 1, (*Z80).instLD_R_MRR)
	b(0x0B, fNone, tRegBC, 0, 0, 0, 6, 1, (*Z80).instDEC_RR)
	b(0x0C, fNone, tRegC, 0, 0, 0, 4, 1, (*Z80).instINC_R)
	b(0x0D, fNone, tRegC, 0, 0, 0, 4, 1, (*Z80).instDEC_R)
	b(0x0E, fImmN, tRegC, 0, 0, 1, 7, 1, (*Z80).instLD_R_N)
	b(0x0F, fNone, tRegA, 0, 0, 0, 4, 1, (*Z80).instRRCA)

	// 0x10-0x17
	b(0x10, fOffset, 0, 0, 0, 1, 8, 1, (*Z80).instDJNZ)
	b(0x11, fImmNN, tRegDE, 0, 0, 2, 12, 1, (*Z80).instLD_RR_NN)
	b(0x12, fNone, tRegDE, 0, 0, 0, 7, 1, (*Z80).instLD_MRR_R)
	b(0x13, fNone, tRegDE, 0, 0, 0, 6, 1, (*Z80).instINC_RR)
	b(0x14, fNone, tRegD, 0, 0, 0, 4, 1, (*Z80).instINC_R)
	b(0x15, fNone, tRegD, 0, 0, 0, 4, 1, (*Z80).instDEC_R)
	b(0x16, fImmN, tRegD, 0, 0, 1, 7, 1, (*Z80).instLD_R_N)
	b(0x17, fNone, tRegA, 0, 0, 0, 4, 1, (*Z80).instRLA)
	b(0x18, fOffset, 0, 0, 0, 1, 12, 1, (*Z80).instJR_N)
	b(0x19, fNone, tRegHL, tRegDE, 0, 0, 11, 1, (*Z80).instADD_HL_RR)
	b(0x1A, fNone, tRegDE, 0, 0, 0, 7, 1, (*Z80).instLD_R_MRR)
	b(0x1B, fNone, tRegDE, 0, 0, 0, 6, 1, (*Z80).instDEC_RR)
	b(0x1C, fNone, tRegE, 0, 0, 0, 4, 1, (*Z80).instINC_R)
	b(0x1D, fNone, tRegE, 0, 0, 0, 4, 1, (*Z80).instDEC_R)
	b(0x1E, fImmN, tRegE, 0, 0, 1, 7, 1, (*Z80).instLD_R_N)
	b(0x1F, fNone, tRegA, 0, 0, 0, 4, 1, (*Z80).instRRA)

	// 0x20-0x27
	b(0x20, fOffset, 0, 0, 0, 1, 7, 1, (*Z80).instJR_C_N)
	b(0x21, fImmNN, tRegHL, 0, 0, 2, 12, 1, (*Z80).instLD_RR_NN)
	b(0x22, fImmNN, 0, tRegHL, 0, 2, 16, 1, (*Z80).instLD_MNN_RR)
	b(0x23, fNone, tRegHL, 0, 0, 0, 6, 1, (*Z80).instINC_RR)
	b(0x24, fNone, tRegH, 0, 0, 0, 4, 1, (*Z80).instINC_R)
	b(0x25, fNone, tRegH, 0, 0, 0, 4, 1, (*Z80).instDEC_R)
	b(0x26, fImmN, tRegH, 0, 0, 1, 7, 1, (*Z80).instLD_R_N)
	b(0x27, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instDAA)
	b(0x28, fOffset, 0, 0, 1, 1, 7, 1, (*Z80).instJR_C_N)
	b(0x29, fNone, tRegHL, tRegHL, 0, 0, 11, 1, (*Z80).instADD_HL_RR)
	b(0x2A, fImmNN, tRegHL, 0, 0, 2, 16, 1, (*Z80).instLD_RR_MNN)
	b(0x2B, fNone, tRegHL, 0, 0, 0, 6, 1, (*Z80).instDEC_RR)
	b(0x2C, fNone, tRegL, 0, 0, 0, 4, 1, (*Z80).instINC_R)
	b(0x2D, fNone, tRegL, 0, 0, 0, 4, 1, (*Z80).instDEC_R)
	b(0x2E, fImmN, tRegL, 0, 0, 1, 7, 1, (*Z80).instLD_R_N)
	b(0x2F, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instCPL)

	// 0x30-0x37
	b(0x30, fOffset, 0, 0, 2, 1, 7, 1, (*Z80).instJR_C_N)
	b(0x31, fImmNN, tRegSP, 0, 0, 2, 12, 1, (*Z80).instLD_RR_NN)
	b(0x32, fImmNN, 0, tRegA, 0, 2, 16, 1, (*Z80).instLD_MNN_R)
	b(0x33, fNone, 0, 0, 0, 0, 6, 1, (*Z80).instINC_SP)
	b(0x34, fDisp, tRegHL, 0, 0, 1, 15, 1, (*Z80).instINC_MRR)
	b(0x35, fDisp, tRegHL, 0, 0, 1, 15, 1, (*Z80).instDEC_MRR)
	b(0x36, fDisp, tRegHL, 0, 0, 1, 11, 1, (*Z80).instLD_MRR_N)
	b(0x37, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instSCF)
	b(0x38, fOffset, 0, 0, 3, 1, 7, 1, (*Z80).instJR_C_N)
	b(0x39, fNone, tRegHL, tRegSP, 0, 0, 11, 1, (*Z80).instADD_HL_RR)
	b(0x3A, fImmNN, tRegA, 0, 0, 2, 16, 1, (*Z80).instLD_R_MNN)
	b(0x3B, fNone, 0, 0, 0, 0, 6, 1, (*Z80).instDEC_SP)
	b(0x3C, fNone, tRegA, 0, 0, 0, 4, 1, (*Z80).instINC_R)
	b(0x3D, fNone, tRegA, 0, 0, 0, 4, 1, (*Z80).instDEC_R)
	b(0x3E, fImmN, tRegA, 0, 0, 1, 7, 1, (*Z80).instLD_R_N)
	b(0x3F, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instCCF)

	// 0x40-0x7F: LD r,r' block.  0x76 is HALT; rows with dst==src are
	// harmless LD r,r (still legal, just no-ops).
	for op := byte(0x40); op <= 0x7F; op++ {
		dst := (op >> 3) & 0x07
		src := op & 0x07
		if op == 0x76 {
			b(op, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instHALT)
			continue
		}
		b(op, fNone, int(dst), int(src), 0, 0, 4, 1, (*Z80).instLD_R_R)
	}

	// 0x80-0xBF: ALU r / ALU (HL) blocks.
	//   0x80+8k: ADD/ADC/SUB/SBC/AND/XOR/OR/CP r
	//   0x86+8k: same with (HL)
	for op := byte(0x80); op <= 0xBF; op++ {
		k := op & 0x07 // 0=ADD 1=ADC 2=SUB 3=SBC 4=AND 5=XOR 6=OR 7=CP
		memForm := (op & 0x38) == 0x06
		switch k {
		case 0: // ADD
			if memForm {
				b(op, fNone, tRegA, tRegHL, 0, 0, 7, 1, (*Z80).instADD_R_MRR)
			} else {
				b(op, fNone, tRegA, int(op&0x07), 0, 0, 4, 1, (*Z80).instADD_R_R)
			}
		case 1: // ADC
			if memForm {
				b(op, fNone, tRegA, tRegHL, 0, 0, 7, 1, (*Z80).instADC_R_MRR)
			} else {
				b(op, fNone, tRegA, int(op&0x07), 0, 0, 4, 1, (*Z80).instADC_R_R)
			}
		case 2: // SUB
			if memForm {
				b(op, fNone, tRegA, tRegHL, 0, 0, 7, 1, (*Z80).instSUB_R)
			} else {
				b(op, fNone, tRegA, int(op&0x07), 0, 0, 4, 1, (*Z80).instSUB_R)
			}
		case 3: // SBC
			if memForm {
				b(op, fNone, tRegA, tRegHL, 0, 0, 7, 1, (*Z80).instSBC_R_R)
			} else {
				b(op, fNone, tRegA, int(op&0x07), 0, 0, 4, 1, (*Z80).instSBC_R_R)
			}
		case 4: // AND
			if memForm {
				b(op, fNone, tRegA, tRegHL, 0, 0, 7, 1, (*Z80).instAND_R)
			} else {
				b(op, fNone, tRegA, int(op&0x07), 0, 0, 4, 1, (*Z80).instAND_R)
			}
		case 5: // XOR
			if memForm {
				b(op, fNone, tRegA, tRegHL, 0, 0, 7, 1, (*Z80).instXOR_R)
			} else {
				b(op, fNone, tRegA, int(op&0x07), 0, 0, 4, 1, (*Z80).instXOR_R)
			}
		case 6: // OR
			if memForm {
				b(op, fNone, tRegA, tRegHL, 0, 0, 7, 1, (*Z80).instOR_R)
			} else {
				b(op, fNone, tRegA, int(op&0x07), 0, 0, 4, 1, (*Z80).instOR_R)
			}
		case 7: // CP
			if memForm {
				b(op, fNone, tRegA, tRegHL, 0, 0, 7, 1, (*Z80).instCP_R)
			} else {
				b(op, fNone, tRegA, int(op&0x07), 0, 0, 4, 1, (*Z80).instCP_R)
			}
		}
	}

	// 0xC0-0xFF: control flow, immediate ALU and port I/O.
	//   RET/JP/CALL conditional rows use the extra condition code with the
	//   condition-driven handlers; unconditional rows are direct.
	//   0xC7/CF/D7/DF/E7/EF/F7/FF are RST 00h/08h/10h/18h/20h/28h/30h/38h.
	b(0xC0, fNone, 0, 0, 0, 0, 5, 1, (*Z80).instRET_C)
	b(0xC1, fNone, tRegBC, 0, 0, 0, 10, 1, (*Z80).instPOP_RR)
	b(0xC2, fImmNN, 0, 0, 0, 2, 10, 1, (*Z80).instJP_C_MNN)
	b(0xC3, fImmNN, 0, 0, 0, 2, 10, 1, (*Z80).instJP_JR)
	b(0xC4, fImmNN, 0, 0, 0, 2, 10, 1, (*Z80).instCALL_C_MNN)
	b(0xC5, fNone, tRegBC, 0, 0, 0, 11, 1, (*Z80).instPUSH_RR)
	b(0xC6, fImmN, tRegA, 0, 0, 1, 7, 1, (*Z80).instADD_R_N)
	b(0xC7, fNone, 0, 0, 0x00, 0, 11, 1, (*Z80).instRST)
	b(0xC8, fNone, 0, 0, 1, 0, 5, 1, (*Z80).instRET_C)
	b(0xC9, fNone, 0, 0, 0, 0, 10, 1, (*Z80).instRET)
	b(0xCA, fImmNN, 0, 0, 1, 2, 10, 1, (*Z80).instJP_C_MNN)
	b(0xCB, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instNOP) // prefix handled in fetchInstruction
	b(0xCC, fImmNN, 0, 0, 1, 2, 10, 1, (*Z80).instCALL_C_MNN)
	b(0xCD, fImmNN, 0, 0, 0, 2, 17, 1, (*Z80).instCALL_MNN)
	b(0xCE, fImmN, tRegA, 0, 0, 1, 7, 1, (*Z80).instADC_R_N)
	b(0xCF, fNone, 0, 0, 0x08, 0, 11, 1, (*Z80).instRST)
	b(0xD0, fNone, 0, 0, 2, 0, 5, 1, (*Z80).instRET_C)
	b(0xD1, fNone, tRegDE, 0, 0, 0, 10, 1, (*Z80).instPOP_RR)
	b(0xD2, fImmNN, 0, 0, 2, 2, 10, 1, (*Z80).instJP_C_MNN)
	b(0xD3, fImmN, 0, 0, 0, 2, 11, 1, (*Z80).instOUT_N)
	b(0xD4, fImmNN, 0, 0, 2, 2, 10, 1, (*Z80).instCALL_C_MNN)
	b(0xD5, fNone, tRegDE, 0, 0, 0, 11, 1, (*Z80).instPUSH_RR)
	b(0xD6, fImmN, tRegA, 0, 0, 1, 7, 1, (*Z80).instSUB_N)
	b(0xD7, fNone, 0, 0, 0x10, 0, 11, 1, (*Z80).instRST)
	b(0xD8, fNone, 0, 0, 3, 0, 5, 1, (*Z80).instRET_C)
	b(0xD9, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instEXX)
	b(0xDA, fImmNN, 0, 0, 3, 2, 10, 1, (*Z80).instJP_C_MNN)
	b(0xDB, fImmN, 0, 0, 0, 2, 11, 1, (*Z80).instIN_N)
	b(0xDC, fImmNN, 0, 0, 3, 2, 10, 1, (*Z80).instCALL_C_MNN)
	b(0xDD, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instNOP) // prefix handled in fetchInstruction
	b(0xDE, fImmN, tRegA, 0, 0, 1, 7, 1, (*Z80).instSBC_R_N)
	b(0xDF, fNone, 0, 0, 0x18, 0, 11, 1, (*Z80).instRST)
	b(0xE0, fNone, 0, 0, 4, 0, 5, 1, (*Z80).instRET_C)
	b(0xE1, fNone, tRegHL, 0, 0, 0, 10, 1, (*Z80).instPOP_RR)
	b(0xE2, fImmNN, 0, 0, 4, 2, 10, 1, (*Z80).instJP_C_MNN)
	b(0xE3, fNone, 0, 0, 0, 0, 19, 1, (*Z80).instEX_SP_HL)
	b(0xE4, fImmNN, 0, 0, 4, 2, 10, 1, (*Z80).instCALL_C_MNN)
	b(0xE5, fNone, tRegHL, 0, 0, 0, 11, 1, (*Z80).instPUSH_RR)
	b(0xE6, fImmN, tRegA, 0, 0, 1, 7, 1, (*Z80).instAND_N)
	b(0xE7, fNone, 0, 0, 0x20, 0, 11, 1, (*Z80).instRST)
	b(0xE8, fNone, 0, 0, 5, 0, 5, 1, (*Z80).instRET_C)
	b(0xE9, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instJP_HL)
	b(0xEA, fImmNN, 0, 0, 5, 2, 10, 1, (*Z80).instJP_C_MNN)
	b(0xEB, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instEX_DE_HL)
	b(0xEC, fImmNN, 0, 0, 5, 2, 10, 1, (*Z80).instCALL_C_MNN)
	b(0xED, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instNOP) // prefix handled in fetchInstruction
	b(0xEE, fImmN, tRegA, 0, 0, 1, 7, 1, (*Z80).instXOR_N)
	b(0xEF, fNone, 0, 0, 0x28, 0, 11, 1, (*Z80).instRST)
	b(0xF0, fNone, 0, 0, 6, 0, 5, 1, (*Z80).instRET_C)
	b(0xF1, fNone, 0, 0, 0, 0, 10, 1, (*Z80).instPOP_AF)
	b(0xF2, fImmNN, 0, 0, 6, 2, 10, 1, (*Z80).instJP_C_MNN)
	b(0xF3, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instDI)
	b(0xF4, fImmNN, 0, 0, 6, 2, 10, 1, (*Z80).instCALL_C_MNN)
	b(0xF5, fNone, 0, 0, 0, 0, 11, 1, (*Z80).instPUSH_AF)
	b(0xF6, fImmN, tRegA, 0, 0, 1, 7, 1, (*Z80).instOR_N)
	b(0xF7, fNone, 0, 0, 0x30, 0, 11, 1, (*Z80).instRST)
	b(0xF8, fNone, 0, 0, 7, 0, 5, 1, (*Z80).instRET_C)
	b(0xF9, fNone, 0, 0, 0, 0, 6, 1, (*Z80).instLD_SP_HL)
	b(0xFA, fImmNN, 0, 0, 7, 2, 10, 1, (*Z80).instJP_C_MNN)
	b(0xFB, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instEI)
	b(0xFC, fImmNN, 0, 0, 7, 2, 10, 1, (*Z80).instCALL_C_MNN)
	b(0xFD, fNone, 0, 0, 0, 0, 4, 1, (*Z80).instNOP) // prefix handled in fetchInstruction
	b(0xFE, fImmN, tRegA, 0, 0, 1, 7, 1, (*Z80).instCP_N)
	b(0xFF, fNone, 0, 0, 0x38, 0, 11, 1, (*Z80).instRST)
}
