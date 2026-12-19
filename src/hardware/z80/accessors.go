package z80

func (er *ControlUnit) GetInstOpINI() func(cpu *Z80) {
	return er.getInstOpINI
}

func (er *ControlUnit) GetInstOpHalt() func(cpu *Z80) {
	return er.getInstOpHalt
}

func (er *ControlUnit) GetInstOpNOP() func(cpu *Z80) {
	return er.getInstOpNOP
}

func (er *ControlUnit) GetInstOpNOP1() func(cpu *Z80) {
	return er.getInstOpNOP1
}

func (er *ControlUnit) GetInstOpNOP2() func(cpu *Z80) {
	return er.getInstOpNOP2
}

func (er *ControlUnit) GetInstOpJR() func(cpu *Z80) {
	return er.getInstOpJR
}

func (er *ControlUnit) GetInstOpJRcc() func(cpu *Z80) {
	return er.getInstOpJRcc
}

func (er *ControlUnit) GetInstOpJP() func(cpu *Z80) {
	return er.getInstOpJP
}

func (er *ControlUnit) GetInstOpJPcc() func(cpu *Z80) {
	return er.getInstOpJPcc
}

func (er *ControlUnit) GetInstOpCALL() func(cpu *Z80) {
	return er.getInstOpCALL
}

func (er *ControlUnit) GetInstOpCALLcc() func(cpu *Z80) {
	return er.getInstOpCALLcc
}

func (er *ControlUnit) GetInstOpRET() func(cpu *Z80) {
	return er.getInstOpRET
}

func (er *ControlUnit) GetInstOpRETN() func(cpu *Z80) {
	return er.getInstOpRETN
}

func (er *ControlUnit) GetInstOpRETcc() func(cpu *Z80) {
	return er.getInstOpRETcc
}

func (er *ControlUnit) GetInstOpRETI() func(cpu *Z80) {
	return er.getInstOpRETI
}

func (er *ControlUnit) GetInstOpRST() func(cpu *Z80) {
	return er.getInstOpRST
}

func (er *ControlUnit) GetInstOpPUSH() func(cpu *Z80) {
	return er.getInstOpPUSH
}

func (er *ControlUnit) GetInstOpPOP() func(cpu *Z80) {
	return er.getInstOpPOP
}

func (er *ControlUnit) GetInstOpLDSPHL() func(cpu *Z80) {
	return er.getInstOpLDSPHL
}

func (er *ControlUnit) GetInstOpLDSPnn() func(cpu *Z80) {
	return er.getInstOpLDSPnn
}

func (er *ControlUnit) GetInstOpLDAI() func(cpu *Z80) {
	return er.getInstOpLDAI
}

func (er *ControlUnit) GetInstOpEXAF() func(cpu *Z80) {
	return er.getInstOpEXAF
}

func (er *ControlUnit) GetInstOpEXX() func(cpu *Z80) {
	return er.getInstOpEXX
}

func (er *ControlUnit) GetInstOpINC8Reg() func(cpu *Z80) {
	return er.getInstOpINC8Reg
}

func (er *ControlUnit) GetInstOpINC8HL() func(cpu *Z80) {
	return er.getInstOpINC8HL
}

func (er *ControlUnit) GetInstOpDEC8Reg() func(cpu *Z80) {
	return er.getInstOpDEC8Reg
}

func (er *ControlUnit) GetInstOpDEC8HL() func(cpu *Z80) {
	return er.getInstOpDEC8HL
}

func (er *ControlUnit) GetInstOpLD8ImmA() func(cpu *Z80) {
	return er.getInstOpLD8ImmA
}

func (er *ControlUnit) GetInstOpLD8ImmReg() func(cpu *Z80) {
	return er.getInstOpLD8ImmReg
}

func (er *ControlUnit) GetInstOpLD8RegReg() func(cpu *Z80) {
	return er.getInstOpLD8RegReg
}

func (er *ControlUnit) GetInstOpLD8ImmHL() func(cpu *Z80) {
	return er.getInstOpLD8ImmHL
}

func (er *ControlUnit) GetInstOpLD8HL() func(cpu *Z80) {
	return er.getInstOpLD8HL
}

func (er *ControlUnit) GetInstOpLD8RegHL() func(cpu *Z80) {
	return er.getInstOpLD8RegHL
}

func (er *ControlUnit) GetInstOpLDAHL() func(cpu *Z80) {
	return er.getInstOpLDAHL
}

func (er *ControlUnit) GetInstOpLDHLA() func(cpu *Z80) {
	return er.getInstOpLDHLA
}

func (er *ControlUnit) GetInstOpLDAIX() func(cpu *Z80) {
	return er.getInstOpLDAIX
}

func (er *ControlUnit) GetInstOpLDHLAIX() func(cpu *Z80) {
	return er.getInstOpLDHLAIX
}

func (er *ControlUnit) GetInstOpLDnnHL() func(cpu *Z80) {
	return er.getInstOpLDnnHL
}

func (er *ControlUnit) GetInstOpLDHLnn() func(cpu *Z80) {
	return er.getInstOpLDHLnn
}

func (er *ControlUnit) GetInstOpLDnnA2() func(cpu *Z80) {
	return er.getInstOpLDnnA2
}

func (er *ControlUnit) GetInstOpLDAIX2() func(cpu *Z80) {
	return er.getInstOpLDAIX2
}

func (er *ControlUnit) GetInstOpLDAHLD() func(cpu *Z80) {
	return er.getInstOpLDAHLD
}

func (er *ControlUnit) GetInstOpADDHL() func(cpu *Z80) {
	return er.getInstOpADDHL
}

func (er *ControlUnit) GetInstOpNEG() func(cpu *Z80) {
	return er.getInstOpNEG
}

func (er *ControlUnit) GetInstOpRRD() func(cpu *Z80) {
	return er.getInstOpRRD
}

func (er *ControlUnit) GetInstOpRLDE() func(cpu *Z80) {
	return er.getInstOpRLDE
}

func (er *ControlUnit) GetInstOpEDLDnnrr() func(cpu *Z80) {
	return er.getInstOpEDLDnnrr
}

func (er *ControlUnit) GetInstOpEDLDrrnn() func(cpu *Z80) {
	return er.getInstOpEDLDrrnn
}

func (er *ControlUnit) GetInstOpLDIAR() func(cpu *Z80) {
	return er.getInstOpLDIAR
}

func (er *ControlUnit) GetInstOpIN() func(cpu *Z80) {
	return er.getInstOpIN
}

func (er *ControlUnit) GetInstOpOUT() func(cpu *Z80) {
	return er.getInstOpOUT
}

func (er *ControlUnit) GetInstOpOUTn() func(cpu *Z80) {
	return er.getInstOpOUTn
}

func (er *ControlUnit) GetInstOpINn() func(cpu *Z80) {
	return er.getInstOpINn
}

func (er *ControlUnit) GetInstOpIM0() func(cpu *Z80) {
	return er.getInstOpIM0
}

func (er *ControlUnit) GetInstOpIM1() func(cpu *Z80) {
	return er.getInstOpIM1
}

func (er *ControlUnit) GetInstOpIM2() func(cpu *Z80) {
	return er.getInstOpIM2
}

func (er *ControlUnit) GetInstOpDJNZ() func(cpu *Z80) {
	return er.getInstOpDJNZ
}

func (er *ControlUnit) GetInstOpCBPrefix() func(cpu *Z80) {
	return er.getInstOpCBPrefix
}

func (er *ControlUnit) GetInstOpEDPrefix() func(cpu *Z80) {
	return er.getInstOpEDPrefix
}

func (er *ControlUnit) GetInstOpIXPrefix() func(cpu *Z80) {
	return er.getInstOpIXPrefix
}

func (er *ControlUnit) GetInstOpFDPrefix() func(cpu *Z80) {
	return er.getInstOpFDPrefix
}

func (er *ControlUnit) GetInstOpDI() func(cpu *Z80) {
	return er.getInstOpDI
}

func (er *ControlUnit) GetInstOpEI() func(cpu *Z80) {
	return er.getInstOpEI
}

func (er *ControlUnit) GetInstOpDAA() func(cpu *Z80) {
	return er.getInstOpDAA
}

func (er *ControlUnit) GetInstOpDEC16() func(cpu *Z80) {
	return er.getInstOpDEC16
}

func (er *ControlUnit) GetInstOpEXDEHL() func(cpu *Z80) {
	return er.getInstOpEXDEHL
}

func (er *ControlUnit) GetInstOpEXSPHL() func(cpu *Z80) {
	return er.getInstOpEXSPHL
}

func (er *ControlUnit) GetInstOpINC16() func(cpu *Z80) {
	return er.getInstOpINC16
}

func (er *ControlUnit) GetInstOpJPHL() func(cpu *Z80) {
	return er.getInstOpJPHL
}

func (er *ControlUnit) GetInstOpSCF() func(cpu *Z80) {
	return er.getInstOpSCF
}

func (er *ControlUnit) GetInstOpCPL() func(cpu *Z80) {
	return er.getInstOpCPL
}

func (er *ControlUnit) GetInstOpCCF() func(cpu *Z80) {
	return er.getInstOpCCF
}

func (er *ControlUnit) GetInstOpAddA() func(cpu *Z80) {
	return er.getInstOpAddA
}

func (er *ControlUnit) GetInstOpAdcA() func(cpu *Z80) {
	return er.getInstOpAdcA
}

func (er *ControlUnit) GetInstOpSubA() func(cpu *Z80) {
	return er.getInstOpSubA
}

func (er *ControlUnit) GetInstOpSbcA() func(cpu *Z80) {
	return er.getInstOpSbcA
}

func (er *ControlUnit) GetInstOpAndA() func(cpu *Z80) {
	return er.getInstOpAndA
}

func (er *ControlUnit) GetInstOpXorA() func(cpu *Z80) {
	return er.getInstOpXorA
}

func (er *ControlUnit) GetInstOpOrA() func(cpu *Z80) {
	return er.getInstOpOrA
}

func (er *ControlUnit) GetInstOpCpA() func(cpu *Z80) {
	return er.getInstOpCpA
}

func (er *ControlUnit) GetInstOpRLCA() func(cpu *Z80) {
	return er.getInstOpRLCA
}

func (er *ControlUnit) GetInstOpRRCA() func(cpu *Z80) {
	return er.getInstOpRRCA
}

func (er *ControlUnit) GetInstOpRLA() func(cpu *Z80) {
	return er.getInstOpRLA
}

func (er *ControlUnit) GetInstOpRRA() func(cpu *Z80) {
	return er.getInstOpRRA
}

func (er *ControlUnit) GetCB1() func(cpu *Z80) {
	return er.getCB1
}

func (er *ControlUnit) GetCB2Reg() func(cpu *Z80) {
	return er.getCB2Reg
}

func (er *ControlUnit) GetCB2Mem() func(cpu *Z80) {
	return er.getCB2Mem
}

func (er *ControlUnit) GetCBX1() func(cpu *Z80) {
	return er.getCBX1
}

func (er *ControlUnit) GetCBX2() func(cpu *Z80) {
	return er.getCBX2
}

func (er *ControlUnit) GetCBX3() func(cpu *Z80) {
	return er.getCBX3
}

func (er *ControlUnit) GetCBX4() func(cpu *Z80) {
	return er.getCBX4
}

func (er *ControlUnit) GetInstOpIndexedCBPrefix() func(cpu *Z80) {
	return er.getInstOpIndexedCBPrefix
}

func (er *ControlUnit) GetInstOpIndexWait1() func(cpu *Z80) {
	return er.getInstOpIndexWait1
}

func (er *ControlUnit) GetInstOpIndexWait2() func(cpu *Z80) {
	return er.getInstOpIndexWait2
}

func (er *ControlUnit) GetInstOpIndexWait3() func(cpu *Z80) {
	return er.getInstOpIndexWait3
}

func (er *ControlUnit) GetInstOpLDHLbc() func(cpu *Z80) {
	return er.getInstOpLDHLbc
}

func (er *ControlUnit) GetInstOpLDHLde() func(cpu *Z80) {
	return er.getInstOpLDHLde
}

func (er *ControlUnit) GetInstOpLDHLhl() func(cpu *Z80) {
	return er.getInstOpLDHLhl
}

func (er *ControlUnit) GetInstOpADCHL() func(cpu *Z80) {
	return er.getInstOpADCHL
}

func (er *ControlUnit) GetInstOpSBC16() func(cpu *Z80) {
	return er.getInstOpSBC16
}

func (er *ControlUnit) GetInstOpLDI() func(cpu *Z80) {
	return er.getInstOpLDI
}

func (er *ControlUnit) GetInstOpLDD() func(cpu *Z80) {
	return er.getInstOpLDD
}

func (er *ControlUnit) GetInstOpLDIR() func(cpu *Z80) {
	return er.getInstOpLDIR
}

func (er *ControlUnit) GetInstOpLDDR() func(cpu *Z80) {
	return er.getInstOpLDDR
}

func (er *ControlUnit) GetInstOpCPI() func(cpu *Z80) {
	return er.getInstOpCPI
}

func (er *ControlUnit) GetInstOpCPD() func(cpu *Z80) {
	return er.getInstOpCPD
}

func (er *ControlUnit) GetInstOpCPIR() func(cpu *Z80) {
	return er.getInstOpCPIR
}

func (er *ControlUnit) GetInstOpCPDR() func(cpu *Z80) {
	return er.getInstOpCPDR
}

func (er *ControlUnit) GetInstOpIND() func(cpu *Z80) {
	return er.getInstOpIND
}

func (er *ControlUnit) GetInstOpINIR() func(cpu *Z80) {
	return er.getInstOpINIR
}

func (er *ControlUnit) GetInstOpINDR() func(cpu *Z80) {
	return er.getInstOpINDR
}

func (er *ControlUnit) GetInstOpEDINI() func(cpu *Z80) {
	return er.getInstOpEDINI
}

func (er *ControlUnit) GetInstOpOUTI() func(cpu *Z80) {
	return er.getInstOpOUTI
}

func (er *ControlUnit) GetInstOpOUTD() func(cpu *Z80) {
	return er.getInstOpOUTD
}

func (er *ControlUnit) GetInstOpOTIR() func(cpu *Z80) {
	return er.getInstOpOTIR
}

func (er *ControlUnit) GetInstOpOTDR() func(cpu *Z80) {
	return er.getInstOpOTDR
}
