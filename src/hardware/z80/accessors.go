package z80

// accessors.go — typed micro-op accessors for ControlUnit methods.
//
// These return func(cpu *Z80) values that can be stored in the op table or
// assigned to cpu.next. Each one is a thin wrapper that calls the
// corresponding ControlUnit method.

func (er *ControlUnit) GetInstOpINI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINI(cpu) }
}

func (er *ControlUnit) GetInstOpHalt() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpHalt(cpu) }
}

func (er *ControlUnit) GetInstOpNOP() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpNOP(cpu) }
}

func (er *ControlUnit) GetInstOpNOP1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpNOP1(cpu) }
}

func (er *ControlUnit) GetInstOpNOP2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpNOP2(cpu) }
}

func (er *ControlUnit) GetInstOpJMP() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJMP(cpu) }
}

func (er *ControlUnit) GetInstOpJMP1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJMP1(cpu) }
}

func (er *ControlUnit) GetInstOpJR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJR(cpu) }
}

func (er *ControlUnit) GetInstOpJRcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJRcc(cpu) }
}

func (er *ControlUnit) GetInstOpJRccNop() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJRccNop(cpu) }
}

func (er *ControlUnit) GetInstOpJRccFetch() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJRccFetch(cpu) }
}

func (er *ControlUnit) GetInstOpJRccFetchNop() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJRccFetchNop(cpu) }
}

func (er *ControlUnit) GetInstOpJRccNop2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJRccNop2(cpu) }
}

func (er *ControlUnit) GetInstOpJRccNop3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJRccNop3(cpu) }
}

func (er *ControlUnit) GetInstOpJRccFetchNop2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJRccFetchNop2(cpu) }
}

func (er *ControlUnit) GetInstOpJRccFetchNop3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJRccFetchNop3(cpu) }
}

func (er *ControlUnit) GetInstOpJPcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPcc(cpu) }
}

func (er *ControlUnit) GetInstOpJPccNop() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPccNop(cpu) }
}

func (er *ControlUnit) GetInstOpJPccFetch() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPccFetch(cpu) }
}

func (er *ControlUnit) GetInstOpJPccFetchNop() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPccFetchNop(cpu) }
}

func (er *ControlUnit) GetInstOpJPccNop2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPccNop2(cpu) }
}

func (er *ControlUnit) GetInstOpJPccNop3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPccNop3(cpu) }
}

func (er *ControlUnit) GetInstOpJPccFetchNop2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPccFetchNop2(cpu) }
}

func (er *ControlUnit) GetInstOpJPccFetchNop3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPccFetchNop3(cpu) }
}

func (er *ControlUnit) GetInstOpCALL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALL(cpu) }
}

func (er *ControlUnit) GetInstOpCALL1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALL1(cpu) }
}

func (er *ControlUnit) GetInstOpCALLcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALLcc(cpu) }
}

func (er *ControlUnit) GetInstOpCALLccNop() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALLccNop(cpu) }
}

func (er *ControlUnit) GetInstOpCALLccFetch() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALLccFetch(cpu) }
}

func (er *ControlUnit) GetInstOpCALLccFetchNop() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALLccFetchNop(cpu) }
}

func (er *ControlUnit) GetInstOpCALLccNop2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALLccNop2(cpu) }
}

func (er *ControlUnit) GetInstOpCALLccNop3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALLccNop3(cpu) }
}

func (er *ControlUnit) GetInstOpCALLccFetchNop2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALLccFetchNop2(cpu) }
}

func (er *ControlUnit) GetInstOpCALLccFetchNop3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALLccFetchNop3(cpu) }
}

func (er *ControlUnit) GetInstOpRET() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRET(cpu) }
}

func (er *ControlUnit) GetInstOpRET1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRET1(cpu) }
}

func (er *ControlUnit) GetInstOpRETN() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETN(cpu) }
}

func (er *ControlUnit) GetInstOpRETN1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETN1(cpu) }
}

func (er *ControlUnit) GetInstOpRETcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETcc(cpu) }
}

func (er *ControlUnit) GetInstOpRETccFetch() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETccFetch(cpu) }
}

func (er *ControlUnit) GetInstOpRETccFetchNop() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETccFetchNop(cpu) }
}

func (er *ControlUnit) GetInstOpRETRN() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETRN(cpu) }
}

func (er *ControlUnit) GetInstOpRETRN1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETRN1(cpu) }
}

func (er *ControlUnit) GetInstOpRETRNcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETRNcc(cpu) }
}

func (er *ControlUnit) GetInstOpRETRNccFetch() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETRNccFetch(cpu) }
}

func (er *ControlUnit) GetInstOpRETRNccFetchNop() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETRNccFetchNop(cpu) }
}

func (er *ControlUnit) GetInstOpRST() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRST(cpu) }
}

func (er *ControlUnit) GetInstOpRST1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRST1(cpu) }
}

func (er *ControlUnit) GetInstOpPUSH() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpPUSH(cpu) }
}

func (er *ControlUnit) GetInstOpPUSH1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpPUSH1(cpu) }
}

func (er *ControlUnit) GetInstOpPUSH2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpPUSH2(cpu) }
}

func (er *ControlUnit) GetInstOpPOP() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpPOP(cpu) }
}

func (er *ControlUnit) GetInstOpPOP1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpPOP1(cpu) }
}

func (er *ControlUnit) GetInstOpPOP2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpPOP2(cpu) }
}

func (er *ControlUnit) GetInstOpLD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLD(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLbc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLbc(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLbc1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLbc1(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLbc2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLbc2(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLbc3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLbc3(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLde() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLde(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLde1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLde1(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLde2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLde2(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLde3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLde3(cpu) }
}

func (er *ControlUnit) GetInstOpLDBCHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDBCHL(cpu) }
}

func (er *ControlUnit) GetInstOpLDBCHL1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDBCHL1(cpu) }
}

func (er *ControlUnit) GetInstOpLDBCHL2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDBCHL2(cpu) }
}

func (er *ControlUnit) GetInstOpLDBCHL3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDBCHL3(cpu) }
}

func (er *ControlUnit) GetInstOpLDDEHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDDEHL(cpu) }
}

func (er *ControlUnit) GetInstOpLDDEHL1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDDEHL1(cpu) }
}

func (er *ControlUnit) GetInstOpLDDEHL2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDDEHL2(cpu) }
}

func (er *ControlUnit) GetInstOpLDDEHL3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDDEHL3(cpu) }
}

func (er *ControlUnit) GetInstOpLDSPHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDSPHL(cpu) }
}

func (er *ControlUnit) GetInstOpLDSPHL1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDSPHL1(cpu) }
}

func (er *ControlUnit) GetInstOpLDAI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAI(cpu) }
}

func (er *ControlUnit) GetInstOpLDAI1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAI1(cpu) }
}

func (er *ControlUnit) GetInstOpLDAB() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAB(cpu) }
}

func (er *ControlUnit) GetInstOpLDAIHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAIHL(cpu) }
}

func (er *ControlUnit) GetInstOpLDAIHL1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAIHL1(cpu) }
}

func (er *ControlUnit) GetInstOpLDABHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDABHL(cpu) }
}

func (er *ControlUnit) GetInstOpLDABHL1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDABHL1(cpu) }
}

func (er *ControlUnit) GetInstOpLDAIXD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAIXD(cpu) }
}

func (er *ControlUnit) GetInstOpLDAIXD1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAIXD1(cpu) }
}

func (er *ControlUnit) GetInstOpLDAIxD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAIxD(cpu) }
}

func (er *ControlUnit) GetInstOpLDAIxD1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAIxD1(cpu) }
}

func (er *ControlUnit) GetInstOpLDABIXD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDABIXD(cpu) }
}

func (er *ControlUnit) GetInstOpLDABIXD1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDABIXD1(cpu) }
}

func (er *ControlUnit) GetInstOpLDABxD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDABxD(cpu) }
}

func (er *ControlUnit) GetInstOpLDABxD1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDABxD1(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLSP() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLSP(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLSP1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLSP1(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLSP2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLSP2(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLSP3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLSP3(cpu) }
}

func (er *ControlUnit) GetInstOpLDSPLD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDSPLD(cpu) }
}

func (er *ControlUnit) GetInstOpLDSPLD1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDSPLD1(cpu) }
}

func (er *ControlUnit) GetInstOpLDSPLD2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDSPLD2(cpu) }
}

func (er *ControlUnit) GetInstOpLDSPLD3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDSPLD3(cpu) }
}

func (er *ControlUnit) GetInstOpEX() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEX(cpu) }
}

func (er *ControlUnit) GetInstOpEX1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEX1(cpu) }
}

func (er *ControlUnit) GetInstOpEXAF() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEXAF(cpu) }
}

func (er *ControlUnit) GetInstOpEXAF1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEXAF1(cpu) }
}

func (er *ControlUnit) GetInstOpEXX() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEXX(cpu) }
}

func (er *ControlUnit) GetInstOpADD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpADD(cpu) }
}

func (er *ControlUnit) GetInstOpADC() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpADC(cpu) }
}

func (er *ControlUnit) GetInstOpSUB() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpSUB(cpu) }
}

func (er *ControlUnit) GetInstOpSBC() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpSBC(cpu) }
}

func (er *ControlUnit) GetInstOpAND() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpAND(cpu) }
}

func (er *ControlUnit) GetInstOpOR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOR(cpu) }
}

func (er *ControlUnit) GetInstOpXOR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpXOR(cpu) }
}

func (er *ControlUnit) GetInstOpCP() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCP(cpu) }
}

func (er *ControlUnit) GetInstOpINC() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINC(cpu) }
}

func (er *ControlUnit) GetInstOpDEC() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpDEC(cpu) }
}

func (er *ControlUnit) GetInstOpADDHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpADDHL(cpu) }
}

func (er *ControlUnit) GetInstOpADCHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpADCHL(cpu) }
}

func (er *ControlUnit) GetInstOpADCHL1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpADCHL1(cpu) }
}

func (er *ControlUnit) GetInstOpSBC16() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpSBC16(cpu) }
}

func (er *ControlUnit) GetInstOpSBC161() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpSBC161(cpu) }
}

func (er *ControlUnit) GetInstOpShift() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpShift(cpu) }
}

func (er *ControlUnit) GetInstOpShiftAcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpShiftAcc(cpu) }
}

func (er *ControlUnit) GetInstOpShiftReg() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpShiftReg(cpu) }
}

func (er *ControlUnit) GetInstOpShiftRegMem() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpShiftRegMem(cpu) }
}

func (er *ControlUnit) GetInstOpShiftRegMem1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpShiftRegMem1(cpu) }
}

func (er *ControlUnit) GetInstOpShiftRegMem2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpShiftRegMem2(cpu) }
}

func (er *ControlUnit) GetInstOpBIT() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpBIT(cpu) }
}

func (er *ControlUnit) GetInstOpBITAcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpBITAcc(cpu) }
}

func (er *ControlUnit) GetInstOpBITReg() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpBITReg(cpu) }
}

func (er *ControlUnit) GetInstOpBITRegMem() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpBITRegMem(cpu) }
}

func (er *ControlUnit) GetInstOpBITRegMem1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpBITRegMem1(cpu) }
}

func (er *ControlUnit) GetInstOpRRD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRRD(cpu) }
}

func (er *ControlUnit) GetInstOpRRD1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRRD1(cpu) }
}

func (er *ControlUnit) GetInstOpRRD2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRRD2(cpu) }
}

func (er *ControlUnit) GetInstOpRLD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRLD(cpu) }
}

func (er *ControlUnit) GetInstOpRLD1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRLD1(cpu) }
}

func (er *ControlUnit) GetInstOpRLD2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRLD2(cpu) }
}

func (er *ControlUnit) GetInstOpCPI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPI(cpu) }
}

func (er *ControlUnit) GetInstOpCPI1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPI1(cpu) }
}

func (er *ControlUnit) GetInstOpCPI2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPI2(cpu) }
}

func (er *ControlUnit) GetInstOpCPD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPD(cpu) }
}

func (er *ControlUnit) GetInstOpCPD1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPD1(cpu) }
}

func (er *ControlUnit) GetInstOpCPD2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPD2(cpu) }
}

func (er *ControlUnit) GetInstOpCPIR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPIR(cpu) }
}

func (er *ControlUnit) GetInstOpCPIR1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPIR1(cpu) }
}

func (er *ControlUnit) GetInstOpCPDR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPDR(cpu) }
}

func (er *ControlUnit) GetInstOpCPDR1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPDR1(cpu) }
}

func (er *ControlUnit) GetInstOpLDD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDD(cpu) }
}

func (er *ControlUnit) GetInstOpLDD1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDD1(cpu) }
}

func (er *ControlUnit) GetInstOpLDD2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDD2(cpu) }
}

func (er *ControlUnit) GetInstOpLDDR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDDR(cpu) }
}

func (er *ControlUnit) GetInstOpLDDR1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDDR1(cpu) }
}

func (er *ControlUnit) GetInstOpLDI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDI(cpu) }
}

func (er *ControlUnit) GetInstOpLDI1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDI1(cpu) }
}

func (er *ControlUnit) GetInstOpLDI2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDI2(cpu) }
}

func (er *ControlUnit) GetInstOpLDIR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDIR(cpu) }
}

func (er *ControlUnit) GetInstOpLDIR1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDIR1(cpu) }
}

func (er *ControlUnit) GetInstOpLDIR2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDIR2(cpu) }
}

func (er *ControlUnit) GetInstOpLDIR3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDIR3(cpu) }
}

func (er *ControlUnit) GetInstOpINIR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINIR(cpu) }
}

func (er *ControlUnit) GetInstOpINIR1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINIR1(cpu) }
}

func (er *ControlUnit) GetInstOpIND() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIND(cpu) }
}

func (er *ControlUnit) GetInstOpINDR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINDR(cpu) }
}

func (er *ControlUnit) GetInstOpINDR1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINDR1(cpu) }
}

func (er *ControlUnit) GetInstOpOUTI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOUTI(cpu) }
}

func (er *ControlUnit) GetInstOpOTIR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOTIR(cpu) }
}

func (er *ControlUnit) GetInstOpOTIR1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOTIR1(cpu) }
}

func (er *ControlUnit) GetInstOpOUTD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOUTD(cpu) }
}

func (er *ControlUnit) GetInstOpOTDR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOTDR(cpu) }
}

func (er *ControlUnit) GetInstOpOTDR1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOTDR1(cpu) }
}

func (er *ControlUnit) GetInstOpNEG() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpNEG(cpu) }
}

func (er *ControlUnit) GetInstOpRLDE() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRLDE(cpu) }
}

func (er *ControlUnit) GetInstOpDJNZ() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpDJNZ(cpu) }
}

func (er *ControlUnit) GetInstOpCBPrefix() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCBPrefix(cpu) }
}

func (er *ControlUnit) GetInstOpEDPrefix() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEDPrefix(cpu) }
}

func (er *ControlUnit) GetInstOpIXPrefix() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIXPrefix(cpu) }
}

func (er *ControlUnit) GetInstOpFDPrefix() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpFDPrefix(cpu) }
}

func (er *ControlUnit) GetInstOpDI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpDI(cpu) }
}

func (er *ControlUnit) GetInstOpEI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEI(cpu) }
}

func (er *ControlUnit) GetInstOpNMI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpNMI(cpu) }
}

func (er *ControlUnit) GetInstOpIRQ1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIRQ1(cpu) }
}
func (er *ControlUnit) GetInstOpDAA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpDAA(cpu) }
}

func (er *ControlUnit) GetInstOpDEC16() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpDEC16(cpu) }
}

func (er *ControlUnit) GetInstOpDEC8() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpDEC8(cpu) }
}

func (er *ControlUnit) GetInstOpEXDEHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEXDEHL(cpu) }
}

func (er *ControlUnit) GetInstOpEXSPHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEXSPHL(cpu) }
}

func (er *ControlUnit) GetInstOpINC16() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINC16(cpu) }
}

func (er *ControlUnit) GetInstOpINC8() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINC8(cpu) }
}

func (er *ControlUnit) GetInstOpJPHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPHL(cpu) }
}

func (er *ControlUnit) GetInstOpLD8() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLD8(cpu) }
}

func (er *ControlUnit) GetInstOpLDAC() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAC(cpu) }
}

func (er *ControlUnit) GetInstOpLDBC() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDBC(cpu) }
}

func (er *ControlUnit) GetInstOpLDDC() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDDC(cpu) }
}

func (er *ControlUnit) GetInstOpLDE() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDE(cpu) }
}

func (er *ControlUnit) GetInstOpSCF() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpSCF(cpu) }
}

func (er *ControlUnit) GetInstOpCPL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPL(cpu) }
}

func (er *ControlUnit) GetInstOpCCF() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCCF(cpu) }
}

func (er *ControlUnit) GetInstOpAddA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpAddA(cpu) }
}

func (er *ControlUnit) GetInstOpAdcA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpAdcA(cpu) }
}

func (er *ControlUnit) GetInstOpSubA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpSubA(cpu) }
}

func (er *ControlUnit) GetInstOpSbcA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpSbcA(cpu) }
}

func (er *ControlUnit) GetInstOpAndA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpAndA(cpu) }
}

func (er *ControlUnit) GetInstOpXorA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpXorA(cpu) }
}

func (er *ControlUnit) GetInstOpOrA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOrA(cpu) }
}

func (er *ControlUnit) GetInstOpCpA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCpA(cpu) }
}

func (er *ControlUnit) GetInstOpRLCA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRLCA(cpu) }
}

func (er *ControlUnit) GetInstOpRRCA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRRCA(cpu) }
}

func (er *ControlUnit) GetInstOpRLA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRLA(cpu) }
}

func (er *ControlUnit) GetInstOpRRA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRRA(cpu) }
}
