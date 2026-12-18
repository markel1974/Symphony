package z80

// buildCBTable fills the CB-prefixed instruction table.
//
// The CB table layout (256 entries):
//   - 0x00-0x37: 7 rotate/shift groups (RLC/RRC/RL/RR/SLA/SRA/SRL),
//     8 registers each = 56 entries.  Reg field (op&0x07) selects
//     B=0,C=1,D=2,E=3,H=4,L=5,(HL)=6,A=7.
//   - 0x38-0x3F: unused (8 entries, fall through to NOP).
//   - 0x40-0x7F: BIT 0-7 on registers (64 entries).
//   - 0x80-0xBF: RES 0-7 on registers (64 entries).
//   - 0xC0-0xFF: SET 0-7 on registers (64 entries).
//
// For BIT/RES/SET, the bit field is (op>>3)&0x07 and the reg field is
// op&0x07.  The (HL) memory forms use 12 T-states for BIT and 15 for
// RES/SET (memory read + write).
func (cpu *Z80) buildCBTable() {
	// rotateShift lists the register-form handlers for the 7 groups
	// 0x00-0x37 (RLC, RRC, RL, RR, SLA, SRA, SRL).
	rotateShift := []func(*Z80, *Instruction){
		(*Z80).instRLC_R, // 0: RLC
		(*Z80).instRRC_R, // 1: RRC
		(*Z80).instRL_R,  // 2: RL
		(*Z80).instRR_R,  // 3: RR
		(*Z80).instSLA_R, // 4: SLA
		(*Z80).instSRA_R, // 5: SRA
		(*Z80).instSRL_R, // 6: SRL
	}
	// rotateShiftHL lists the (HL) memory-form handlers for the same
	// groups.  They operate on the byte at (HL) and cost 15 T-states.
	rotateShiftHL := []func(*Z80, *Instruction){
		(*Z80).instRLC_MRR,
		(*Z80).instRRC_MRR,
		(*Z80).instRL_MRR,
		(*Z80).instRR_MRR,
		(*Z80).instSLA_MRR,
		(*Z80).instSRA_MRR,
		(*Z80).instSRL_MRR,
	}

	// op 0x00-0x37: rotate/shift groups.  Each group is 8 consecutive
	// opcodes (one per register); reg 6 selects the (HL) memory form.
	for grp := 0; grp < 7; grp++ {
		base := grp * 8 // 0x00, 0x08, 0x10, ...
		for reg := 0; reg < 8; reg++ {
			op := byte(base + reg)
			if reg == 6 {
				// (HL) memory form: 15 T-states.
				cpu.bindCB(op, 6, 0, 0, 15, rotateShiftHL[grp])
			} else {
				// Register form: 8 T-states.
				cpu.bindCB(op, reg, 0, 0, 8, rotateShift[grp])
			}
		}
	}

	// op 0x38-0x3F: unused — left nil, falls through to NOP in executeInstruction.

	// op 0x40-0x7F: BIT 0-7 on registers.  Each group of 8 is one bit
	// value (0x40-0x47 = BIT 0, 0x48-0x4F = BIT 1, ...).  operand1 = reg,
	// operand2 = bit.  BIT (HL) costs 12 T-states.
	for bit := 0; bit < 8; bit++ {
		base := 0x40 + bit*8
		for reg := 0; reg < 8; reg++ {
			op := byte(base + reg)
			if reg == 6 {
				cpu.bindCB(op, 6, bit, 0, 12, (*Z80).instBIT_MRR)
			} else {
				cpu.bindCB(op, reg, bit, 0, 8, (*Z80).instBIT_R)
			}
		}
	}

	// op 0x80-0xBF: RES 0-7 on registers.  RES (HL) is 15 T-states.
	for bit := 0; bit < 8; bit++ {
		base := 0x80 + bit*8
		for reg := 0; reg < 8; reg++ {
			op := byte(base + reg)
			if reg == 6 {
				cpu.bindCB(op, 6, bit, 0, 15, (*Z80).instRES_MRR)
			} else {
				cpu.bindCB(op, reg, bit, 0, 8, (*Z80).instRES_R)
			}
		}
	}

	// op 0xC0-0xFF: SET 0-7 on registers.  SET (HL) is 15 T-states.
	for bit := 0; bit < 8; bit++ {
		base := 0xC0 + bit*8
		for reg := 0; reg < 8; reg++ {
			op := byte(base + reg)
			if reg == 6 {
				cpu.bindCB(op, 6, bit, 0, 15, (*Z80).instSET_MRR)
			} else {
				cpu.bindCB(op, reg, bit, 0, 8, (*Z80).instSET_R)
			}
		}
	}
}
