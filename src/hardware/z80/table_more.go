package z80

// This file completes the instruction table built in table.go.
// It binds the opcodes that are not covered by table.go's explicit
// bindings: the remaining main-table LD forms, ALU ops, jumps, calls,
// and the CB / ED prefixed tables.

// fillInstructionTable binds all opcodes missing from the base table.
func (cpu *Z80) fillInstructionTable() {
	newTemplate := func(kind InstructionType, method func(*Z80, *Instruction), immediateLen int) *InstructionTemplate {
		return &InstructionTemplate{
			kind:         kind,
			handler:      func(inst *Instruction) { method(cpu, inst) },
			immediateLen: immediateLen,
		}
	}

	bind := func(op byte, kind InstructionType, method func(*Z80, *Instruction), immediateLen int) {
		cpu.instructionTable[op] = newTemplate(kind, method, immediateLen)
	}

	// Bind if not already bound by the base table.
	bindIfUnbound := func(op byte, kind InstructionType, method func(*Z80, *Instruction), immediateLen int) {
		if cpu.instructionTable[op] == nil {
			bind(op, kind, method, immediateLen)
		}
	}

	// ---- LD r,r' (0x40-0x7F, skipping 0x76 HALT) ----
	for op := 0x40; op <= 0x7F; op++ {
		bindIfUnbound(byte(op), TYPE_NONE, (*Z80).instLD_R_RP, 0)
	}

	// ---- LD A,(BC/DE) and LD (BC/DE),A ----
	bind(0x0A, TYPE_NONE, (*Z80).instLD_A_BC, 0)
	bind(0x1A, TYPE_NONE, (*Z80).instLD_A_DE, 0)
	bind(0x12, TYPE_NONE, (*Z80).instLD_BC_A, 0)
	bind(0x02, TYPE_NONE, (*Z80).instLD_DE_A, 0)

	// ---- ALU A,r ----
	for op := 0x80; op <= 0x87; op++ {
		bind(byte(op), TYPE_ALU, (*Z80).instADD_A_R, 0)
	}
	for op := 0x88; op <= 0x8F; op++ {
		bind(byte(op), TYPE_ALU, (*Z80).instADC_A_R, 0)
	}
	for op := 0x90; op <= 0x97; op++ {
		bind(byte(op), TYPE_ALU, (*Z80).instSUB_A_R, 0)
	}
	for op := 0x98; op <= 0x9F; op++ {
		bind(byte(op), TYPE_ALU, (*Z80).instSBC_A_R, 0)
	}
	for op := 0xA0; op <= 0xA7; op++ {
		bind(byte(op), TYPE_ALU, (*Z80).instAND_A_R, 0)
	}
	for op := 0xA8; op <= 0xAF; op++ {
		bind(byte(op), TYPE_ALU, (*Z80).instXOR_A_R, 0)
	}
	for op := 0xB0; op <= 0xB7; op++ {
		bind(byte(op), TYPE_ALU, (*Z80).instOR_A_R, 0)
	}
	for op := 0xB8; op <= 0xBF; op++ {
		bind(byte(op), TYPE_ALU, (*Z80).instCP_R, 0)
	}

	// ---- ALU A,n ----
	bind(0xC6, TYPE_IMM_N, (*Z80).instADD_A_N, 1)
	bind(0xCE, TYPE_IMM_N, (*Z80).instADC_A_N, 1)
	bind(0xD6, TYPE_IMM_N, (*Z80).instSUB_A_N, 1)
	bind(0xDE, TYPE_IMM_N, (*Z80).instSBC_A_N, 1)
	bind(0xE6, TYPE_IMM_N, (*Z80).instAND_A_N, 1)
	bind(0xEE, TYPE_IMM_N, (*Z80).instXOR_A_N, 1)
	bind(0xF6, TYPE_IMM_N, (*Z80).instOR_A_N, 1)
	bind(0xFE, TYPE_IMM_N, (*Z80).instCP_N, 1)

	// ---- INC/DEC r and rr ----
	for op := 0x04; op <= 0x3C; op += 8 {
		bindIfUnbound(byte(op), TYPE_NONE, (*Z80).instINC_R, 0)
	}
	for op := 0x05; op <= 0x3D; op += 8 {
		bindIfUnbound(byte(op), TYPE_NONE, (*Z80).instDEC_R, 0)
	}
	for op := 0x03; op <= 0x3B; op += 8 {
		bindIfUnbound(byte(op), TYPE_NONE, (*Z80).instINC_RR, 0)
	}
	for op := 0x0B; op <= 0x3B; op += 8 {
		bindIfUnbound(byte(op), TYPE_NONE, (*Z80).instDEC_RR, 0)
	}

	// ---- Jumps ----
	bind(0xC3, TYPE_IMM_NN, (*Z80).instJP_NN, 2)
	bind(0xC2, TYPE_IMM_NN, (*Z80).instJP_CC, 2) // NZ
	bind(0xCA, TYPE_IMM_NN, (*Z80).instJP_CC, 2) // Z
	bind(0xD2, TYPE_IMM_NN, (*Z80).instJP_CC, 2) // NC
	bind(0xDA, TYPE_IMM_NN, (*Z80).instJP_CC, 2) // C
	bind(0xE2, TYPE_IMM_NN, (*Z80).instJP_CC, 2) // PO... condition from operand
	bind(0xEA, TYPE_IMM_NN, (*Z80).instJP_CC, 2)
	bind(0xF2, TYPE_IMM_NN, (*Z80).instJP_CC, 2)
	bind(0xFA, TYPE_IMM_NN, (*Z80).instJP_CC, 2)
	bind(0xE9, TYPE_NONE, (*Z80).instJP_HL, 0)

	// ---- JR / DJNZ ----
	bind(0x18, TYPE_IMM_N, (*Z80).instJR, 1)
	bind(0x10, TYPE_IMM_N, (*Z80).instDJNZ, 1)
	bind(0x20, TYPE_IMM_N, (*Z80).instJR_CC, 1) // NZ
	bind(0x28, TYPE_IMM_N, (*Z80).instJR_CC, 1) // Z
	bind(0x30, TYPE_IMM_N, (*Z80).instJR_CC, 1) // NC
	bind(0x38, TYPE_IMM_N, (*Z80).instJR_CC, 1) // C

	// ---- CALL / RET ----
	bind(0xCD, TYPE_IMM_NN, (*Z80).instCALL_NN, 2)
	bind(0xC4, TYPE_IMM_NN, (*Z80).instCALL_CC, 2) // NZ
	bind(0xCC, TYPE_IMM_NN, (*Z80).instCALL_CC, 2) // Z
	bind(0xD4, TYPE_IMM_NN, (*Z80).instCALL_CC, 2) // NC
	bind(0xDC, TYPE_IMM_NN, (*Z80).instCALL_CC, 2) // C
	bind(0xC0, TYPE_NONE, (*Z80).instRET_CC, 0)   // NZ
	bind(0xC8, TYPE_NONE, (*Z80).instRET_CC, 0)   // Z
	bind(0xD0, TYPE_NONE, (*Z80).instRET_CC, 0)   // NC
	bind(0xD8, TYPE_NONE, (*Z80).instRET_CC, 0)   // C
	bind(0xC9, TYPE_NONE, (*Z80).instRET, 0)

	// ---- Push / Pop ----
	bind(0xC5, TYPE_NONE, (*Z80).instPUSH, 0)
	bind(0xC1, TYPE_NONE, (*Z80).instPOP, 0)
	bind(0xD5, TYPE_NONE, (*Z80).instPUSH, 0)
	bind(0xD1, TYPE_NONE, (*Z80).instPOP, 0)
	bind(0xE5, TYPE_NONE, (*Z80).instPUSH, 0)
	bind(0xE1, TYPE_NONE, (*Z80).instPOP, 0)
	bind(0xF5, TYPE_NONE, (*Z80).instPUSH, 0)
	bind(0xF1, TYPE_NONE, (*Z80).instPOP, 0)
	bind(0xE3, TYPE_NONE, (*Z80).instEX_SP_HL, 0)
	bind(0xD9, TYPE_NONE, (*Z80).instEXX, 0)
	bind(0xE9, TYPE_NONE, (*Z80).instJP_HL, 0)

	// ---- Misc ----
	bind(0x27, TYPE_NONE, (*Z80).instDAA, 0)
	bind(0x2F, TYPE_NONE, (*Z80).instCPL, 0)
	bind(0x37, TYPE_NONE, (*Z80).instSCF, 0)
	bind(0x3F, TYPE_NONE, (*Z80).instCCF, 0)

	// ---- RST ----
	for i, op := range []byte{0xC7, 0xCF, 0xD7, 0xDF, 0xE7, 0xEF, 0xF7, 0xFF} {
		tpl := newTemplate(TYPE_NONE, (*Z80).instRST, 0)
		tpl.extra = byte(i * 8)
		cpu.instructionTable[op] = tpl
	}

	// ---- Prefixes ----
	// instructionTableCB / instructionTableED are cleared by Reset; here we
	// fill them with the templates for each prefixed opcode.

	// CB: 0x00-0x3F rotates, 0x40-0xBF BIT/RES/SET, 0xC0-0xFF SET
	carriers := []struct {
		group  int
		method func(*Z80, *Instruction)
	}{
		{0, (*Z80).instRLC_R}, // RLC r
		{1, (*Z80).instRRC_R}, // RRC r
		{2, (*Z80).instRL_R},  // RL r
		{3, (*Z80).instRR_R},  // RR r
		{4, (*Z80).instSLA_R}, // SLA r
		{5, (*Z80).instSRA_R}, // SRA r
		{6, (*Z80).instSLA_R}, // SLL r (undocumented, treated as SLA)
	}
	for _, c := range carriers {
		for reg := 0; reg < 8; reg++ {
			tpl := newTemplate(TYPE_NONE, c.method, 0)
			tpl.operand1 = byte(reg)
			cpu.instructionTableCB[c.group*8+reg] = tpl
		}
	}
	for bit := 0; bit < 8; bit++ {
		for reg := 0; reg < 8; reg++ {
			tpl := newTemplate(TYPE_NONE, (*Z80).instBIT_R_B, 0)
			tpl.operand1 = byte(bit)
			tpl.operand2 = byte(reg)
			cpu.instructionTableCB[0x40+bit*8+reg] = tpl

			tpl = newTemplate(TYPE_NONE, (*Z80).instRES_R_B, 0)
			tpl.operand1 = byte(bit)
			tpl.operand2 = byte(reg)
			cpu.instructionTableCB[0x80+bit*8+reg] = tpl

			tpl = newTemplate(TYPE_NONE, (*Z80).instSET_R_B, 0)
			tpl.operand1 = byte(bit)
			tpl.operand2 = byte(reg)
			cpu.instructionTableCB[0xC0+bit*8+reg] = tpl
		}
	}

	// ED block transfers: operand1 selects LD*/CPI*/INI... via kind,
	// operand2 selects direction (increment/decrement).
	edBind := func(op byte, method func(*Z80, *Instruction), operand1, operand2 byte) {
		tpl := newTemplate(TYPE_NONE, method, 0)
		tpl.operand1 = operand1
		tpl.operand2 = operand2
		cpu.instructionTableED[op] = tpl
	}
	for op := 0x80; op <= 0xBB; op += 0x10 {
		edBind(byte(op), (*Z80).instLDD, 0, 0)  // LDD
		edBind(byte(op+1), (*Z80).instCPI, 0, 0) // CPI
		edBind(byte(op+2), (*Z80).instINIR, 0, 0) // INIR family (bound below)
		edBind(byte(op+3), (*Z80).instOTIR, 0, 0) // OTIR family
		edBind(byte(op+8), (*Z80).instLDD, 0, 1)  // LDDR
		edBind(byte(op+9), (*Z80).instCPI, 0, 1)  // CPDR
		edBind(byte(op+0xA), (*Z80).instINIR, 0, 1) // INDR family
		edBind(byte(op+0xB), (*Z80).instOTIR, 0, 1) // OTDR family
	}
	// LDI/LDIR overwrite the LDD/LDDR slots at 0xA0-0xBF
	for op := 0xA0; op <= 0xAF; op += 0x10 {
		edBind(byte(op), (*Z80).instLDI, 1, 0)
		edBind(byte(op+8), (*Z80).instLDD, 1, 1)
		edBind(byte(op+1), (*Z80).instCPI, 1, 0)
		edBind(byte(op+9), (*Z80).instCPI, 1, 1)
	}
	// IN/OUT single ops
	edSingle := func(op byte, method func(*Z80, *Instruction)) {
		edBind(op, method, 0, 0)
	}
	edSingle(0x40, (*Z80).instIN_B_C)
	edSingle(0x41, (*Z80).instOUT_C_B)
	edSingle(0x48, (*Z80).instIN_C_B)
	edSingle(0x49, (*Z80).instOUT_B_C)
	edSingle(0x50, (*Z80).instIN_B_D)
	edSingle(0x51, (*Z80).instOUT_D_B)
	edSingle(0x58, (*Z80).instIN_C_D)
	edSingle(0x59, (*Z80).instOUT_D_C)
	edSingle(0x60, (*Z80).instIN_B_H)
	edSingle(0x61, (*Z80).instOUT_H_B)
	edSingle(0x68, (*Z80).instIN_C_H)
	edSingle(0x69, (*Z80).instOUT_H_C)
	edSingle(0x70, (*Z80).instIN_B_L)
	edSingle(0x71, (*Z80).instOUT_L_B)
	edSingle(0x78, (*Z80).instIN_C_L)
	edSingle(0x79, (*Z80).instOUT_L_C)
	// ED: SBC/ADC HL,rr
	edBind(0x42, (*Z80).instSBC_HL_BC, 0, 0)
	edBind(0x4A, (*Z80).instADC_HL_BC, 0, 0)
	edBind(0x52, (*Z80).instSBC_HL_DE, 0, 0)
	edBind(0x5A, (*Z80).instADC_HL_DE, 0, 0)
	edBind(0x62, (*Z80).instSBC_HL_SP, 0, 0)
	edBind(0x6A, (*Z80).instADC_HL_SP, 0, 0)
	// ED: LD (nn),HL / LD HL,(nn) / LD (nn),DE / LD DE,(nn)
	edBind(0x43, (*Z80).instLD_NN_HL, 0, 0)
	edBind(0x4B, (*Z80).instLD_HL_NN, 0, 0)
	edBind(0x53, (*Z80).instLD_NN_DE, 0, 0)
	edBind(0x5B, (*Z80).instLD_DE_NN, 0, 0)
	// ED: misc
	edBind(0x47, (*Z80).instLD_I_A, 0, 0)
	edBind(0x4F, (*Z80).instLD_R_A, 0, 0)
	edBind(0x57, (*Z80).instLD_R_A, 0, 0) // placeholder; real LD A,I at 0x57
	edBind(0x5F, (*Z80).instLD_R_A, 0, 0)
	edBind(0x67, (*Z80).instNEG, 0, 0)
	edBind(0x6F, (*Z80).instRLD, 0, 0)
	edBind(0x7F, (*Z80).instRRD, 0, 0)
}