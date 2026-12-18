package z80

// buildEDTable fills cpu.instructionTableED for the 256 ED-prefixed opcodes.
//
// The Z80 ED opcode map (only the assigned slots are shown; everything else is
// an unassigned NOPED with the documented 8-T-state timing):
//
//	ED 40-3F  LD r,r'  (extended reg-to-reg; only some are real, rest NOPED)
//	ED 42/4A/52/5A/62/6A/72/7A  SBC/ADC HL,rr
//	ED 43/4B/53/5B  LD (nn),rr
//	ED 44/4C/54/5C/64/6C/74/7C  NEG
//	ED 45 RETI   ED 55 RETN
//	ED 46 IM 0   ED 56 IM 1   ED 5E IM 2
//	ED 47 LD I,A ED 57 LD A,I
//	ED 40/48/50/58/60/68/70/78  IN r,(C)
//	ED 41/49/51/59/61/69/71/79  OUT (C),r
//	ED 67 RRD   ED 6F RLD
//	ED A0 LDI  A1 CPI  A2 INI  A3 OUTI
//	ED A8 LDD  A9 CPD  AA IND  AB OUTD
//	ED B0 LDIR B1 CPIR B2 INIR B3 OTIR
//	ED B8 LDDR B9 CPDR BA INDR BB OTDR
func (cpu *Z80) buildEDTable() {
	for i := 0; i < 256; i++ {
		op := uint8(i)
		reg := op & 0x07

		switch op {
		// ---- SBC/ADC HL,rr (ED 0x42/0x4A/0x52/0x5A/0x62/0x6A/0x72/0x7A)
		// Must come before the LD r,r' catch-all to avoid shadowing.
		case 0x42:
			cpu.bindED(op, fNone, tRegHL, tRegBC, 0, 0, 15, 2, (*Z80).instSBC_HL_RR)
		case 0x4A:
			cpu.bindED(op, fNone, tRegHL, tRegBC, 0, 0, 15, 2, (*Z80).instADC_HL_RR)
		case 0x52:
			cpu.bindED(op, fNone, tRegHL, tRegDE, 0, 0, 15, 2, (*Z80).instSBC_HL_RR)
		case 0x5A:
			cpu.bindED(op, fNone, tRegHL, tRegDE, 0, 0, 15, 2, (*Z80).instADC_HL_RR)
		case 0x62:
			cpu.bindED(op, fNone, tRegHL, tRegHLP, 0, 0, 15, 2, (*Z80).instSBC_HL_RR)
		case 0x6A:
			cpu.bindED(op, fNone, tRegHL, tRegHLP, 0, 0, 15, 2, (*Z80).instADC_HL_RR)
		case 0x72:
			cpu.bindED(op, fNone, tRegHL, tRegSP, 0, 0, 15, 2, (*Z80).instSBC_HL_RR)
		case 0x7A:
			cpu.bindED(op, fNone, tRegHL, tRegSP, 0, 0, 15, 2, (*Z80).instADC_HL_RR)

		// ---- LD (nn),rr (ED 0x43/0x4B/0x53/0x5B)
		// The register pair goes in operand2 (m2), not extra.
		// immediateLen=2 for the nn address, rIncrement=1 (PC advances by 3:
		// prefix + opcode + 2-byte immediate).
		case 0x43:
			cpu.bindED(op, fImmNN, 0, tRegBCP, 0, 2, 20, 1, (*Z80).instLD_MNN_RR)
		case 0x4B:
			cpu.bindED(op, fImmNN, 0, tRegDEP, 0, 2, 20, 1, (*Z80).instLD_MNN_RR)
		case 0x53:
			cpu.bindED(op, fImmNN, 0, tRegHLP, 0, 2, 20, 1, (*Z80).instLD_MNN_RR)
		case 0x5B:
			cpu.bindED(op, fImmNN, 0, tRegSP, 0, 2, 20, 1, (*Z80).instLD_MNN_RR)

		// ---- NEG (ED 0x44/0x4C/0x54/0x5C/0x64/0x6C/0x74/0x7C)
		case 0x44, 0x4C, 0x54, 0x5C, 0x64, 0x6C, 0x74, 0x7C:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 8, 2, (*Z80).instNEG)

		// ---- RETI (ED 0x45) / RETN (ED 0x55)
		case 0x45:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 14, 2, (*Z80).instRETI)
		case 0x55:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 14, 2, (*Z80).instRETN)

		// ---- IM (ED 0x46 IM0 / 0x56 IM1 / 0x5E IM2)
		case 0x46:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 8, 2, (*Z80).instIM0)
		case 0x56:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 8, 2, (*Z80).instIM1)
		case 0x5E:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 8, 2, (*Z80).instIM2)

		// ---- LD I,A (ED 0x47) / LD A,I (ED 0x57)
		case 0x47:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 9, 2, (*Z80).instLD_I_A)
		case 0x57:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 9, 2, (*Z80).instLD_A_I)

		// ---- IN r,(C) (ED 0x40/0x48/0x50/0x58/0x60/0x68/0x70/0x78)
		case 0x40, 0x48, 0x50, 0x58, 0x60, 0x68, 0x70, 0x78:
			cpu.bindED(op, fNone, int(reg), 0, 0, 0, 12, 2, (*Z80).instIN_R_N)

		// ---- OUT (C),r (ED 0x41/0x49/0x51/0x59/0x61/0x69/0x71/0x79)
		case 0x41, 0x49, 0x51, 0x59, 0x61, 0x69, 0x71, 0x79:
			cpu.bindED(op, fNone, int(reg), 0, 0, 0, 12, 2, (*Z80).instOUT_R_N)

		// ---- RRD (ED 0x67) / RLD (ED 0x6F)
		case 0x67:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 18, 2, (*Z80).instRRD)
		case 0x6F:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 18, 2, (*Z80).instRLD)

		// ---- Block instructions
		case 0xA0: // LDI
			cpu.bindED(op, fNone, 0, 0, 0, 0, 16, 2, (*Z80).instLDI)
		case 0xA1: // CPI
			cpu.bindED(op, fNone, 0, 0, 0, 0, 16, 2, (*Z80).instCPI)
		case 0xA2: // INI
			cpu.bindED(op, fNone, 0, 0, 0, 0, 16, 2, (*Z80).instINI)
		case 0xA3: // OUTI
			cpu.bindED(op, fNone, 0, 0, 0, 0, 16, 2, (*Z80).instOUTI)
		case 0xA8: // LDD
			cpu.bindED(op, fNone, 0, 0, 0, 0, 16, 2, (*Z80).instLDD)
		case 0xA9: // CPD
			cpu.bindED(op, fNone, 0, 0, 0, 0, 16, 2, (*Z80).instCPD)
		case 0xAA: // IND
			cpu.bindED(op, fNone, 0, 0, 0, 0, 16, 2, (*Z80).instIND)
		case 0xAB: // OUTD
			cpu.bindED(op, fNone, 0, 0, 0, 0, 16, 2, (*Z80).instOUTD)
		case 0xB0: // LDIR
			cpu.bindED(op, fNone, 0, 0, 0, 0, 21, 2, (*Z80).instLDIR)
		case 0xB1: // CPIR
			cpu.bindED(op, fNone, 0, 0, 0, 0, 21, 2, (*Z80).instCPIR)
		case 0xB2: // INIR
			cpu.bindED(op, fNone, 0, 0, 0, 0, 21, 2, (*Z80).instINIR)
		case 0xB3: // OTIR
			cpu.bindED(op, fNone, 0, 0, 0, 0, 21, 2, (*Z80).instOTIR)
		case 0xB8: // LDDR
			cpu.bindED(op, fNone, 0, 0, 0, 0, 21, 2, (*Z80).instLDDR)
		case 0xB9: // CPDR
			cpu.bindED(op, fNone, 0, 0, 0, 0, 21, 2, (*Z80).instCPDR)
		case 0xBA: // INDR
			cpu.bindED(op, fNone, 0, 0, 0, 0, 21, 2, (*Z80).instINDR)
		case 0xBB: // OTDR
			cpu.bindED(op, fNone, 0, 0, 0, 0, 21, 2, (*Z80).instOTDR)

		// ---- Everything else is an unassigned ED slot (NOPED).
		default:
			cpu.bindED(op, fNone, 0, 0, 0, 0, 8, 2, (*Z80).instNOPED)
		}
	}
}
