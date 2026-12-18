package z80

// buildInstructionTable builds the instruction table for a specific Z80 CPU instance.
func (cpu *Z80) buildInstructionTable() {
	// Helper to create an instruction template with a bound method
	newTemplate := func(kind InstructionType, method func(*Z80, *Instruction), immediateLen int) *InstructionTemplate {
		return &InstructionTemplate{
			kind:         kind,
			handler:      func(inst *Instruction) { method(cpu, inst) },
			immediateLen: immediateLen,
		}
	}

	// LD instructions
	// LD r,n -> 0x06, 0x0E, 0x16, 0x1E, 0x26, 0x2E, 0x36, 0x3E
	cpu.instructionTable[0x06] = newTemplate(TYPE_IMM_N, (*Z80).instLD_R_N, 1)
	cpu.instructionTable[0x0E] = newTemplate(TYPE_IMM_N, (*Z80).instLD_R_N, 1)
	cpu.instructionTable[0x16] = newTemplate(TYPE_IMM_N, (*Z80).instLD_R_N, 1)
	cpu.instructionTable[0x1E] = newTemplate(TYPE_IMM_N, (*Z80).instLD_R_N, 1)
	cpu.instructionTable[0x26] = newTemplate(TYPE_IMM_N, (*Z80).instLD_R_N, 1)
	cpu.instructionTable[0x2E] = newTemplate(TYPE_IMM_N, (*Z80).instLD_R_N, 1)
	cpu.instructionTable[0x36] = newTemplate(TYPE_IMM_N, (*Z80).instLD_R_N, 1)
	cpu.instructionTable[0x3E] = newTemplate(TYPE_IMM_N, (*Z80).instLD_R_N, 1)

	// LD r,r -> various opcodes in 0x40-0x7F range
	cpu.instructionTable[0x40] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x41] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x42] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x43] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x44] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x45] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x47] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x48] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x49] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x4A] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x4B] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x4C] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x4D] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x4E] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x4F] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)

	cpu.instructionTable[0x50] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x51] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x52] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x53] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x54] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x55] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x57] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x58] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x59] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x5A] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x5B] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x5C] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x5D] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x5E] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x5F] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)

	cpu.instructionTable[0x60] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x61] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x62] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x63] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x64] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x65] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x67] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x68] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x69] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x6A] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x6B] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x6C] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x6D] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x6E] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x6F] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)

	cpu.instructionTable[0x70] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x71] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x72] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x73] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x74] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x75] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x77] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x78] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x79] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x7A] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x7B] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x7C] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x7D] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	cpu.instructionTable[0x7E] = newTemplate(TYPE_NONE, (*Z80).instLD_R_R, 0)
	// 0x7F is HALT

	// LD A,(BC) -> 0x0A
	cpu.instructionTable[0x0A] = newTemplate(TYPE_NONE, (*Z80).instLD_R_MRR, 0)
	// LD A,(DE) -> 0x1A
	cpu.instructionTable[0x1A] = newTemplate(TYPE_NONE, (*Z80).instLD_R_MRR, 0)
	// LD (BC),A -> 0x02
	cpu.instructionTable[0x02] = newTemplate(TYPE_NONE, (*Z80).instLD_MRR_R, 0)
	// LD (DE),A -> 0x12
	cpu.instructionTable[0x12] = newTemplate(TYPE_NONE, (*Z80).instLD_MRR_R, 0)

	// LD rr,nn -> 0x01, 0x11, 0x21, 0x31
	cpu.instructionTable[0x01] = newTemplate(TYPE_IMM_NN, (*Z80).instLD_RR_NN, 2)
	cpu.instructionTable[0x11] = newTemplate(TYPE_IMM_NN, (*Z80).instLD_RR_NN, 2)
	cpu.instructionTable[0x21] = newTemplate(TYPE_IMM_NN, (*Z80).instLD_RR_NN, 2)
	cpu.instructionTable[0x31] = newTemplate(TYPE_IMM_NN, (*Z80).instLD_RR_NN, 2)

	// LD HL,(nn) -> 0x2A, LD DE,(nn) -> 0x1B, LD BC,(nn) -> 0x0B
	cpu.instructionTable[0x0B] = newTemplate(TYPE_IMM_NN, (*Z80).instLD_RR_MNN, 2)
	cpu.instructionTable[0x1B] = newTemplate(TYPE_IMM_NN, (*Z80).instLD_RR_MNN, 2)
	cpu.instructionTable[0x2A] = newTemplate(TYPE_IMM_NN, (*Z80).instLD_RR_MNN, 2)

	// PUSH/POP
	cpu.instructionTable[0xC5] = newTemplate(TYPE_NONE, (*Z80).instPUSH_RR, 0)
	cpu.instructionTable[0xD5] = newTemplate(TYPE_NONE, (*Z80).instPUSH_RR, 0)
	cpu.instructionTable[0xE5] = newTemplate(TYPE_NONE, (*Z80).instPUSH_RR, 0)
	cpu.instructionTable[0xF5] = newTemplate(TYPE_NONE, (*Z80).instPUSH_RR, 0)
	cpu.instructionTable[0xC1] = newTemplate(TYPE_NONE, (*Z80).instPOP_RR, 0)
	cpu.instructionTable[0xD1] = newTemplate(TYPE_NONE, (*Z80).instPOP_RR, 0)
	cpu.instructionTable[0xE1] = newTemplate(TYPE_NONE, (*Z80).instPOP_RR, 0)
	cpu.instructionTable[0xF1] = newTemplate(TYPE_NONE, (*Z80).instPOP_RR, 0)

	// EX (SP),HL -> 0xE3, EX DE,HL -> 0xEB
	cpu.instructionTable[0xE3] = newTemplate(TYPE_NONE, (*Z80).instEX_MRR_RR, 0)
	cpu.instructionTable[0xEB] = newTemplate(TYPE_NONE, (*Z80).instEX_RR_RR, 0)

	// ADC instructions
	cpu.instructionTable[0x8E] = newTemplate(TYPE_NONE, (*Z80).instADC_R_MRR, 0)  // ADC A,(HL)
	cpu.instructionTable[0xCE] = newTemplate(TYPE_IMM_N, (*Z80).instADC_R_N, 1)  // ADC A,n
	cpu.instructionTable[0x88] = newTemplate(TYPE_NONE, (*Z80).instADC_R_R, 0)    // ADC A,B
	cpu.instructionTable[0x89] = newTemplate(TYPE_NONE, (*Z80).instADC_R_R, 0)    // ADC A,C
	cpu.instructionTable[0x8A] = newTemplate(TYPE_NONE, (*Z80).instADC_R_R, 0)    // ADC A,D
	cpu.instructionTable[0x8B] = newTemplate(TYPE_NONE, (*Z80).instADC_R_R, 0)    // ADC A,E
	cpu.instructionTable[0x8C] = newTemplate(TYPE_NONE, (*Z80).instADC_R_R, 0)    // ADC A,H
	cpu.instructionTable[0x8D] = newTemplate(TYPE_NONE, (*Z80).instADC_R_R, 0)    // ADC A,L
	cpu.instructionTable[0x8F] = newTemplate(TYPE_NONE, (*Z80).instADC_R_R, 0)    // ADC A,A

	// ADD instructions
	cpu.instructionTable[0x86] = newTemplate(TYPE_NONE, (*Z80).instADD_R_MRR, 0)  // ADD A,(HL)
	cpu.instructionTable[0xC6] = newTemplate(TYPE_IMM_N, (*Z80).instADD_R_I, 1)  // ADD A,n

	// Note: This is a partial table. Many opcodes are not yet implemented.
	// The handlers for block transfers (CPI, CPD, etc.) and ED-prefixed instructions
	// would need to be added to a separate ED table or handled via prefix detection.
}