package z80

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

func (er *ControlUnit) GetInstOpJR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJR(cpu) }
}

func (er *ControlUnit) GetInstOpJRcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJRcc(cpu) }
}

func (er *ControlUnit) GetInstOpJP() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJP(cpu) }
}

func (er *ControlUnit) GetInstOpJPcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPcc(cpu) }
}

func (er *ControlUnit) GetInstOpCALL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALL(cpu) }
}

func (er *ControlUnit) GetInstOpCALLcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCALLcc(cpu) }
}

func (er *ControlUnit) GetInstOpRET() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRET(cpu) }
}

func (er *ControlUnit) GetInstOpRETN() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETN(cpu) }
}

func (er *ControlUnit) GetInstOpRETcc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETcc(cpu) }
}

func (er *ControlUnit) GetInstOpRETI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRETI(cpu) }
}

func (er *ControlUnit) GetInstOpRST() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRST(cpu) }
}

func (er *ControlUnit) GetInstOpPUSH() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpPUSH(cpu) }
}

func (er *ControlUnit) GetInstOpPOP() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpPOP(cpu) }
}

func (er *ControlUnit) GetInstOpLDSPHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDSPHL(cpu) }
}

func (er *ControlUnit) GetInstOpLDSPnn() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDSPnn(cpu) }
}

func (er *ControlUnit) GetInstOpLDAI() func(cpu *Z80) {
	return er.InstOpLDAI
}

func (er *ControlUnit) GetInstOpEXAF() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEXAF(cpu) }
}

func (er *ControlUnit) GetInstOpEXX() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEXX(cpu) }
}

func (er *ControlUnit) GetInstOpINC8Reg() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINC8Reg(cpu) }
}

func (er *ControlUnit) GetInstOpINC8HL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINC8HL(cpu) }
}

func (er *ControlUnit) GetInstOpDEC8Reg() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpDEC8Reg(cpu) }
}

func (er *ControlUnit) GetInstOpDEC8HL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpDEC8HL(cpu) }
}

func (er *ControlUnit) GetInstOpLD8ImmA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLD8ImmA(cpu) }
}

func (er *ControlUnit) GetInstOpLD8ImmReg() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLD8ImmReg(cpu) }
}

func (er *ControlUnit) GetInstOpLD8RegReg() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLD8RegReg(cpu) }
}

func (er *ControlUnit) GetInstOpLD8ImmHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLD8ImmHL(cpu) }
}

func (er *ControlUnit) GetInstOpLD8HL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLD8HL(cpu) }
}

func (er *ControlUnit) GetInstOpLD8RegHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLD8RegHL(cpu) }
}

func (er *ControlUnit) GetInstOpLDAHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAHL(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLA(cpu) }
}

func (er *ControlUnit) GetInstOpLDAIX() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAIX(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLAIX() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLAIX(cpu) }
}

func (er *ControlUnit) GetInstOpLDnnHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDnnHL(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLnn() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLnn(cpu) }
}

func (er *ControlUnit) GetInstOpLDnnA2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDnnA2(cpu) }
}

func (er *ControlUnit) GetInstOpLDAIX2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDAIX2(cpu) }
}

func (er *ControlUnit) GetInstOpLDAHLD() func(cpu *Z80) {
	return er.InstOpLDnnA
}

func (er *ControlUnit) GetInstOpADDHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpADDHL(cpu) }
}

func (er *ControlUnit) GetInstOpNEG() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpNEG(cpu) }
}

func (er *ControlUnit) GetInstOpRRD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRRD(cpu) }
}

func (er *ControlUnit) GetInstOpRLDE() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpRLDE(cpu) }
}

func (er *ControlUnit) GetInstOpEDLDnnrr() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEDLDnnrr(cpu) }
}

func (er *ControlUnit) GetInstOpEDLDrrnn() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEDLDrrnn(cpu) }
}

func (er *ControlUnit) GetInstOpLDIAR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDIAR(cpu) }
}

func (er *ControlUnit) GetInstOpIN() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIN(cpu) }
}

func (er *ControlUnit) GetInstOpOUT() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOUT(cpu) }
}

func (er *ControlUnit) GetInstOpOUTn() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOUTn(cpu) }
}

func (er *ControlUnit) GetInstOpINn() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINn(cpu) }
}

func (er *ControlUnit) GetInstOpIM0() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIM0(cpu) }
}

func (er *ControlUnit) GetInstOpIM1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIM1(cpu) }
}

func (er *ControlUnit) GetInstOpIM2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIM2(cpu) }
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

func (er *ControlUnit) GetInstOpDAA() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpDAA(cpu) }
}

func (er *ControlUnit) GetInstOpDEC16() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpDEC16(cpu) }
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

func (er *ControlUnit) GetInstOpJPHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpJPHL(cpu) }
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

func (er *ControlUnit) GetCB1() func(cpu *Z80) {
	return func(cpu *Z80) { er.CB1(cpu) }
}

func (er *ControlUnit) GetCB2Reg() func(cpu *Z80) {
	return func(cpu *Z80) { er.CB2Reg(cpu) }
}

func (er *ControlUnit) GetCB2Mem() func(cpu *Z80) {
	return func(cpu *Z80) { er.CB2Mem(cpu) }
}

func (er *ControlUnit) GetCBX1() func(cpu *Z80) {
	return func(cpu *Z80) { er.CBX1(cpu) }
}

func (er *ControlUnit) GetCBX2() func(cpu *Z80) {
	return func(cpu *Z80) { er.CBX2(cpu) }
}

func (er *ControlUnit) GetCBX3() func(cpu *Z80) {
	return func(cpu *Z80) { er.CBX3(cpu) }
}

func (er *ControlUnit) GetCBX4() func(cpu *Z80) {
	return func(cpu *Z80) { er.CBX4(cpu) }
}

func (er *ControlUnit) GetInstOpIndexedCBPrefix() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIndexedCBPrefix(cpu) }
}

func (er *ControlUnit) GetInstOpIndexWait1() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIndexWait1(cpu) }
}

func (er *ControlUnit) GetInstOpIndexWait2() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIndexWait2(cpu) }
}

func (er *ControlUnit) GetInstOpIndexWait3() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIndexWait3(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLbc() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLbc(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLde() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLde(cpu) }
}

func (er *ControlUnit) GetInstOpLDHLhl() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDHLhl(cpu) }
}

func (er *ControlUnit) GetInstOpADCHL() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpADCHL(cpu) }
}

func (er *ControlUnit) GetInstOpSBC16() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpSBC16(cpu) }
}

// Block transfer instruction accessors (ED A0-BF)
func (er *ControlUnit) GetInstOpLDI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDI(cpu) }
}

func (er *ControlUnit) GetInstOpLDD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDD(cpu) }
}

func (er *ControlUnit) GetInstOpLDIR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDIR(cpu) }
}

func (er *ControlUnit) GetInstOpLDDR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpLDDR(cpu) }
}

func (er *ControlUnit) GetInstOpCPI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPI(cpu) }
}

func (er *ControlUnit) GetInstOpCPD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPD(cpu) }
}

func (er *ControlUnit) GetInstOpCPIR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPIR(cpu) }
}

func (er *ControlUnit) GetInstOpCPDR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpCPDR(cpu) }
}

func (er *ControlUnit) GetInstOpIND() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpIND(cpu) }
}

func (er *ControlUnit) GetInstOpINIR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINIR(cpu) }
}

func (er *ControlUnit) GetInstOpINDR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpINDR(cpu) }
}

func (er *ControlUnit) GetInstOpEDINI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpEDINI(cpu) }
}

func (er *ControlUnit) GetInstOpOUTI() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOUTI(cpu) }
}

func (er *ControlUnit) GetInstOpOUTD() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOUTD(cpu) }
}

func (er *ControlUnit) GetInstOpOTIR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOTIR(cpu) }
}

func (er *ControlUnit) GetInstOpOTDR() func(cpu *Z80) {
	return func(cpu *Z80) { er.InstOpOTDR(cpu) }
}
