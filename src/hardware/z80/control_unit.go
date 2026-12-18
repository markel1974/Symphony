package z80

import (
	"reflect"
)

// ---------------------------------------------------------------------------
// ControlUnit — the instruction decoder and micro-op chain driver, mirroring
// the mos6510_rev1 architecture. The ControlUnit owns the opcode tables and
// the named micro-op registry; every micro-op is a method on *ControlUnit
// taking the CPU as a parameter. The Z80 struct holds state only.
// ---------------------------------------------------------------------------

type ControlUnit struct {
	opContainer        map[uintptr]string
	opReverseContainer map[string]uintptr
	modeTable          []func(cpu *Z80) // Mode table for interrupt modes (IM0/IM1/IM2)
	
	// CB instruction table — dispatch for 0xCB-prefixed opcodes
	cbTable [256]func(cpu *Z80)
	
	// Wrapper functions for each micro-op, registered for lookup
	wrappers map[string]func(cpu *Z80)
}

func NewControlUnit() *ControlUnit {
	er := &ControlUnit{
		opContainer:        make(map[uintptr]string),
		opReverseContainer: make(map[string]uintptr),
		wrappers:           make(map[string]func(cpu *Z80)),
	}

	// Instruction fetch / decode
	er.addOpId(er.InstOpINI, "instOpINI")
	er.addOpId(er.InstOpHalt, "instOpHalt")

	// Interrupt handlers
	er.addOpId(er.InstOpNMI, "instOpNMI")
	er.addOpId(er.InstOpIRQ1, "instOpIRQ1")

	// Jump / call / return
	er.addOpId(er.InstOpJMP, "instOpJMP")
	er.addOpId(er.InstOpJMP1, "instOpJMP1")
	er.addOpId(er.InstOpJR, "instOpJR")
	er.addOpId(er.InstOpJRcc, "instOpJRcc")
	er.addOpId(er.InstOpJRccNop, "instOpJRccNop")
	er.addOpId(er.InstOpJRccFetch, "instOpJRccFetch")
	er.addOpId(er.InstOpJRccFetchNop, "instOpJRccFetchNop")
	er.addOpId(er.InstOpJRccNop2, "instOpJRccNop2")
	er.addOpId(er.InstOpJRccNop3, "instOpJRccNop3")
	er.addOpId(er.InstOpJRccFetchNop2, "instOpJRccFetchNop2")
	er.addOpId(er.InstOpJRccFetchNop3, "instOpJRccFetchNop3")
	er.addOpId(er.InstOpJPcc, "instOpJPcc")
	er.addOpId(er.InstOpJPccNop, "instOpJPccNop")
	er.addOpId(er.InstOpJPccFetch, "instOpJPccFetch")
	er.addOpId(er.InstOpJPccFetchNop, "instOpJPccFetchNop")
	er.addOpId(er.InstOpJPccNop2, "instOpJPccNop2")
	er.addOpId(er.InstOpJPccNop3, "instOpJPccNop3")
	er.addOpId(er.InstOpJPccFetchNop2, "instOpJPccFetchNop2")
	er.addOpId(er.InstOpJPccFetchNop3, "instOpJPccFetchNop3")
	er.addOpId(er.InstOpCALL, "instOpCALL")
	er.addOpId(er.InstOpCALL1, "instOpCALL1")
	er.addOpId(er.InstOpCALLcc, "instOpCALLcc")
	er.addOpId(er.InstOpCALLccNop, "instOpCALLccNop")
	er.addOpId(er.InstOpCALLccFetch, "instOpCALLccFetch")
	er.addOpId(er.InstOpCALLccFetchNop, "instOpCALLccFetchNop")
	er.addOpId(er.InstOpCALLccNop2, "instOpCALLccNop2")
	er.addOpId(er.InstOpCALLccNop3, "instOpCALLccNop3")
	er.addOpId(er.InstOpCALLccFetchNop2, "instOpCALLccFetchNop2")
	er.addOpId(er.InstOpCALLccFetchNop3, "instOpCALLccFetchNop3")
	er.addOpId(er.InstOpRET, "instOpRET")
	er.addOpId(er.InstOpRET1, "instOpRET1")
	er.addOpId(er.InstOpRETN, "instOpRETN")
	er.addOpId(er.InstOpRETN1, "instOpRETN1")
	er.addOpId(er.InstOpRETcc, "instOpRETcc")
	er.addOpId(er.InstOpRETccFetch, "instOpRETccFetch")
	er.addOpId(er.InstOpRETccFetchNop, "instOpRETccFetchNop")
	er.addOpId(er.InstOpRETRN, "instOpRETRN")
	er.addOpId(er.InstOpRETRN1, "instOpRETRN1")
	er.addOpId(er.InstOpRETRNcc, "instOpRETRNcc")
	er.addOpId(er.InstOpRETRNccFetch, "instOpRETRNccFetch")
	er.addOpId(er.InstOpRETRNccFetchNop, "instOpRETRNccFetchNop")
	er.addOpId(er.InstOpRST, "instOpRST")
	er.addOpId(er.InstOpRST1, "instOpRST1")

	// Stack
	er.addOpId(er.InstOpPUSH, "instOpPUSH")
	er.addOpId(er.InstOpPUSH1, "instOpPUSH1")
	er.addOpId(er.InstOpPUSH2, "instOpPUSH2")
	er.addOpId(er.InstOpPOP, "instOpPOP")
	er.addOpId(er.InstOpPOP1, "instOpPOP1")
	er.addOpId(er.InstOpPOP2, "instOpPOP2")

	// Loads
	er.addOpId(er.InstOpLD, "instOpLD")
	er.addOpId(er.InstOpLDHLbc, "instOpLDHLbc")
	er.addOpId(er.InstOpLDHLbc1, "instOpLDHLbc1")
	er.addOpId(er.InstOpLDHLbc2, "instOpLDHLbc2")
	er.addOpId(er.InstOpLDHLbc3, "instOpLDHLbc3")
	er.addOpId(er.InstOpLDHLde, "instOpLDHLde")
	er.addOpId(er.InstOpLDHLde1, "instOpLDHLde1")
	er.addOpId(er.InstOpLDHLde2, "instOpLDHLde2")
	er.addOpId(er.InstOpLDHLde3, "instOpLDHLde3")
	er.addOpId(er.InstOpLDBCHL, "instOpLDBCHL")
	er.addOpId(er.InstOpLDBCHL1, "instOpLDBCHL1")
	er.addOpId(er.InstOpLDBCHL2, "instOpLDBCHL2")
	er.addOpId(er.InstOpLDBCHL3, "instOpLDBCHL3")
	er.addOpId(er.InstOpLDDEHL, "instOpLDDEHL")
	er.addOpId(er.InstOpLDDEHL1, "instOpLDDEHL1")
	er.addOpId(er.InstOpLDDEHL2, "instOpLDDEHL2")
	er.addOpId(er.InstOpLDDEHL3, "instOpLDDEHL3")
	er.addOpId(er.InstOpLDSPHL, "instOpLDSPHL")
	er.addOpId(er.InstOpLDSPHL1, "instOpLDSPHL1")
	er.addOpId(er.InstOpLDAI, "instOpLDAI")
	er.addOpId(er.InstOpLDAI1, "instOpLDAI1")
	er.addOpId(er.InstOpLDAB, "instOpLDAB")
	er.addOpId(er.InstOpLDAIHL, "instOpLDAIHL")
	er.addOpId(er.InstOpLDAIHL1, "instOpLDAIHL1")
	er.addOpId(er.InstOpLDABHL, "instOpLDABHL")
	er.addOpId(er.InstOpLDABHL1, "instOpLDABHL1")
	er.addOpId(er.InstOpLDAIXD, "instOpLDAIXD")
	er.addOpId(er.InstOpLDAIXD1, "instOpLDAIXD1")
	er.addOpId(er.InstOpLDAIxD, "instOpLDAIxD")
	er.addOpId(er.InstOpLDAIxD1, "instOpLDAIxD1")
	er.addOpId(er.InstOpLDABIXD, "instOpLDABIXD")
	er.addOpId(er.InstOpLDABIXD1, "instOpLDABIXD1")
	er.addOpId(er.InstOpLDABxD, "instOpLDABxD")
	er.addOpId(er.InstOpLDABxD1, "instOpLDABxD1")
	er.addOpId(er.InstOpLDHLSP, "instOpLDHLSP")
	er.addOpId(er.InstOpLDHLSP1, "instOpLDHLSP1")
	er.addOpId(er.InstOpLDHLSP2, "instOpLDHLSP2")
	er.addOpId(er.InstOpLDHLSP3, "instOpLDHLSP3")
	er.addOpId(er.InstOpLDSPLD, "instOpLDSPLD")
	er.addOpId(er.InstOpLDSPLD1, "instOpLDSPLD1")
	er.addOpId(er.InstOpLDSPLD2, "instOpLDSPLD2")
	er.addOpId(er.InstOpLDSPLD3, "instOpLDSPLD3")

	// Exchanges
	er.addOpId(er.InstOpEX, "instOpEX")
	er.addOpId(er.InstOpEX1, "instOpEX1")
	er.addOpId(er.InstOpEXAF, "instOpEXAF")
	er.addOpId(er.InstOpEXAF1, "instOpEXAF1")
	er.addOpId(er.InstOpEXX, "instOpEXX")

	// 8-bit ALU
	er.addOpId(er.InstOpADD, "instOpADD")
	er.addOpId(er.InstOpADC, "instOpADC")
	er.addOpId(er.InstOpSUB, "instOpSUB")
	er.addOpId(er.InstOpSBC, "instOpSBC")
	er.addOpId(er.InstOpAND, "instOpAND")
	er.addOpId(er.InstOpOR, "instOpOR")
	er.addOpId(er.InstOpXOR, "instOpXOR")
	er.addOpId(er.InstOpCP, "instOpCP")
	er.addOpId(er.InstOpINC, "instOpINC")
	er.addOpId(er.InstOpDEC, "instOpDEC")

	// 16-bit arithmetic
	er.addOpId(er.InstOpADDHL, "instOpADDHL")
	er.addOpId(er.InstOpADCHL, "instOpADCHL")
	er.addOpId(er.InstOpADCHL1, "instOpADCHL1")
	er.addOpId(er.InstOpSBC16, "instOpSBC16")
	er.addOpId(er.InstOpSBC161, "instOpSBC161")

	// Shifts/rotates
	er.addOpId(er.InstOpShift, "instOpShift")
	er.addOpId(er.InstOpShiftAcc, "instOpShiftAcc")
	er.addOpId(er.InstOpShiftReg, "instOpShiftReg")
	er.addOpId(er.InstOpShiftRegMem, "instOpShiftRegMem")
	er.addOpId(er.InstOpShiftRegMem1, "instOpShiftRegMem1")
	er.addOpId(er.InstOpShiftRegMem2, "instOpShiftRegMem2")

	// Bit ops
	er.addOpId(er.InstOpBIT, "instOpBIT")
	er.addOpId(er.InstOpBITAcc, "instOpBITAcc")
	er.addOpId(er.InstOpBITReg, "instOpBITReg")
	er.addOpId(er.InstOpBITRegMem, "instOpBITRegMem")
	er.addOpId(er.InstOpBITRegMem1, "instOpBITRegMem1")

	// Rotate nibbles
	er.addOpId(er.InstOpRRD, "instOpRRD")
	er.addOpId(er.InstOpRRD1, "instOpRRD1")
	er.addOpId(er.InstOpRRD2, "instOpRRD2")
	er.addOpId(er.InstOpRLD, "instOpRLD")
	er.addOpId(er.InstOpRLD1, "instOpRLD1")
	er.addOpId(er.InstOpRLD2, "instOpRLD2")

	// Search
	er.addOpId(er.InstOpCPI, "instOpCPI")
	er.addOpId(er.InstOpCPI1, "instOpCPI1")
	er.addOpId(er.InstOpCPI2, "instOpCPI2")
	er.addOpId(er.InstOpCPD, "instOpCPD")
	er.addOpId(er.InstOpCPD1, "instOpCPD1")
	er.addOpId(er.InstOpCPD2, "instOpCPD2")
	er.addOpId(er.InstOpCPIR, "instOpCPIR")
	er.addOpId(er.InstOpCPIR1, "instOpCPIR1")
	er.addOpId(er.InstOpCPDR, "instOpCPDR")
	er.addOpId(er.InstOpCPDR1, "instOpCPDR1")
	er.addOpId(er.InstOpLDD, "instOpLDD")
	er.addOpId(er.InstOpLDD1, "instOpLDD1")
	er.addOpId(er.InstOpLDD2, "instOpLDD2")
	er.addOpId(er.InstOpLDDR, "instOpLDDR")
	er.addOpId(er.InstOpLDDR1, "instOpLDDR1")
	er.addOpId(er.InstOpLDI, "instOpLDI")
	er.addOpId(er.InstOpLDI1, "instOpLDI1")
	er.addOpId(er.InstOpLDI2, "instOpLDI2")
	er.addOpId(er.InstOpLDIR, "instOpLDIR")
	er.addOpId(er.InstOpLDIR1, "instOpLDIR1")
	er.addOpId(er.InstOpLDIR2, "instOpLDIR2")
	er.addOpId(er.InstOpLDIR3, "instOpLDIR3")

	// Block I/O
	er.addOpId(er.InstOpINI, "instOpINI")
	er.addOpId(er.InstOpINIR, "instOpINIR")
	er.addOpId(er.InstOpINIR1, "instOpINIR1")
	er.addOpId(er.InstOpIND, "instOpIND")
	er.addOpId(er.InstOpINDR, "instOpINDR")
	er.addOpId(er.InstOpINDR1, "instOpINDR1")
	er.addOpId(er.InstOpOUTI, "instOpOUTI")
	er.addOpId(er.InstOpOTIR, "instOpOTIR")
	er.addOpId(er.InstOpOTIR1, "instOpOTIR1")
	er.addOpId(er.InstOpOUTD, "instOpOUTD")
	er.addOpId(er.InstOpOTDR, "instOpOTDR")
	er.addOpId(er.InstOpOTDR1, "instOpOTDR1")

	// Misc
	er.addOpId(er.InstOpNEG, "instOpNEG")
	er.addOpId(er.InstOpRETN, "instOpRETN") // duplicate no-op for safety
	er.addOpId(er.InstOpRLDE, "instOpRLDE")
	er.addOpId(er.InstOpNOP, "instOpNOP")
	er.addOpId(er.InstOpNOP1, "instOpNOP1")
	er.addOpId(er.InstOpNOP2, "instOpNOP2")

	// Build the mode table (opcode -> micro-op)
	er.CreateModeTable()

	return er
}

// addOpId registers a micro-op method value with a short name.
func (er *ControlUnit) addOpId(op interface{}, id string) {
	v := reflect.ValueOf(op)
	ptr := v.Pointer()
	er.opContainer[ptr] = id
	er.opReverseContainer[id] = ptr
}

// GetOpFn returns whether the given op id is registered. The mode table
// stores the actual functions; the pointer registry is for id lookups only.
func (er *ControlUnit) GetOpFn(id string) bool {
	_, ok := er.opReverseContainer[id]
	return ok
}

// ReturnToDispatcher sets the next micro-op to the dispatcher and marks
// that we're at an instruction boundary. All instruction micro-ops should
// call this instead of directly setting cpu.next.
func (er *ControlUnit) ReturnToDispatcher(cpu *Z80) {
	cpu.atInstructionBoundary = true
	cpu.next = er.GetInstOpINI()
}

// GetOpId returns the id for the given micro-op function.
func (er *ControlUnit) GetOpId(fn func(cpu *Z80)) string {
	return er.opContainer[reflect.ValueOf(fn).Pointer()]
}

// CreateOpTable builds the main opcode table: index is the opcode byte, value
// is the first micro-op for that instruction.
func (er *ControlUnit) CreateOpTable() []func(cpu *Z80) {
	er.CreateModeTable()
	return er.modeTable
}

// CreateModeTable builds the main opcode table: index is the opcode byte, value
// is the first micro-op for that instruction.
func (er *ControlUnit) CreateModeTable() {
	if er.modeTable == nil {
		er.modeTable = make([]func(cpu *Z80), 256)
	}

	// Initialize with instOpINI as default
	for i := range er.modeTable {
		er.modeTable[i] = er.GetInstOpINI()
	}

	// Main opcodes
	er.modeTable[0x00] = er.GetInstOpNOP()
	er.modeTable[0x01] = er.GetInstOpLDHLbc()
	er.modeTable[0x02] = er.GetInstOpLDBC()
	er.modeTable[0x03] = er.GetInstOpINC16()
	er.modeTable[0x04] = er.GetInstOpINC8()
	er.modeTable[0x05] = er.GetInstOpDEC8()
	er.modeTable[0x06] = er.GetInstOpLD8()
	er.modeTable[0x07] = er.GetInstOpRLCA()
	er.modeTable[0x08] = er.GetInstOpEXAF()
	er.modeTable[0x09] = er.GetInstOpADDHL()
	er.modeTable[0x0A] = er.GetInstOpLDAC()
	er.modeTable[0x0B] = er.GetInstOpDEC16()
	er.modeTable[0x0C] = er.GetInstOpINC8()
	er.modeTable[0x0D] = er.GetInstOpDEC8()
	er.modeTable[0x0E] = er.GetInstOpLD8()
	er.modeTable[0x0F] = er.GetInstOpRRCA()
	er.modeTable[0x10] = er.GetInstOpDJNZ()
	er.modeTable[0x11] = er.GetInstOpLDHLde()
	er.modeTable[0x12] = er.GetInstOpLDDC()
	er.modeTable[0x13] = er.GetInstOpINC16()
	er.modeTable[0x14] = er.GetInstOpINC8()
	er.modeTable[0x15] = er.GetInstOpDEC8()
	er.modeTable[0x16] = er.GetInstOpLD8()
	er.modeTable[0x17] = er.GetInstOpRLA()
	er.modeTable[0x18] = er.GetInstOpJR()
	er.modeTable[0x19] = er.GetInstOpADDHL()
	er.modeTable[0x1A] = er.GetInstOpLDE()
	er.modeTable[0x1B] = er.GetInstOpDEC16()
	er.modeTable[0x1C] = er.GetInstOpINC8()
	er.modeTable[0x1D] = er.GetInstOpDEC8()
	er.modeTable[0x1E] = er.GetInstOpLD8()
	er.modeTable[0x1F] = er.GetInstOpRRA()
	er.modeTable[0x20] = er.GetInstOpJRcc()
	er.modeTable[0x21] = er.GetInstOpLDHLbc()
	er.modeTable[0x22] = er.GetInstOpLDABHL()
	er.modeTable[0x23] = er.GetInstOpINC16()
	er.modeTable[0x24] = er.GetInstOpINC8()
	er.modeTable[0x25] = er.GetInstOpDEC8()
	er.modeTable[0x26] = er.GetInstOpLD8()
	er.modeTable[0x27] = er.GetInstOpDAA()
	er.modeTable[0x28] = er.GetInstOpJRcc()
	er.modeTable[0x29] = er.GetInstOpADDHL()
	er.modeTable[0x2A] = er.GetInstOpLDAIHL()
	er.modeTable[0x2B] = er.GetInstOpDEC16()
	er.modeTable[0x2C] = er.GetInstOpINC8()
	er.modeTable[0x2D] = er.GetInstOpDEC8()
	er.modeTable[0x2E] = er.GetInstOpLD8()
	er.modeTable[0x2F] = er.GetInstOpCPL()
	er.modeTable[0x30] = er.GetInstOpJRcc()
	er.modeTable[0x31] = er.GetInstOpLDSPHL()
	er.modeTable[0x32] = er.GetInstOpLDABHL()
	er.modeTable[0x33] = er.GetInstOpINC16()
	er.modeTable[0x34] = er.GetInstOpINC8()
	er.modeTable[0x35] = er.GetInstOpDEC8()
	er.modeTable[0x36] = er.GetInstOpLD8()
	er.modeTable[0x37] = er.GetInstOpSCF()
	er.modeTable[0x38] = er.GetInstOpJRcc()
	er.modeTable[0x39] = er.GetInstOpADDHL()
	er.modeTable[0x3A] = er.GetInstOpLDAIHL()
	er.modeTable[0x3B] = er.GetInstOpDEC16()
	er.modeTable[0x3C] = er.GetInstOpINC8()
	er.modeTable[0x3D] = er.GetInstOpDEC8()
	er.modeTable[0x3E] = er.GetInstOpLD8()
	er.modeTable[0x3F] = er.GetInstOpCCF()
	for i := 0x40; i <= 0x7F; i++ {
		if i == 0x76 {
			er.modeTable[i] = er.GetInstOpHalt()
		} else {
			er.modeTable[i] = er.GetInstOpLD8()
		}
	}
	for op := 0x80; op <= 0xBF; op++ {
		switch (op >> 3) & 7 {
		case 0:
			er.modeTable[op] = er.GetInstOpAddA()
		case 1:
			er.modeTable[op] = er.GetInstOpAdcA()
		case 2:
			er.modeTable[op] = er.GetInstOpSubA()
		case 3:
			er.modeTable[op] = er.GetInstOpSbcA()
		case 4:
			er.modeTable[op] = er.GetInstOpAndA()
		case 5:
			er.modeTable[op] = er.GetInstOpXorA()
		case 6:
			er.modeTable[op] = er.GetInstOpOrA()
		case 7:
			er.modeTable[op] = er.GetInstOpCpA()
		}
	}
	er.modeTable[0xC0] = er.GetInstOpRETcc()
	er.modeTable[0xC1] = er.GetInstOpPOP()
	er.modeTable[0xC2] = er.GetInstOpJPcc()
	er.modeTable[0xC3] = er.GetInstOpJMP()
	er.modeTable[0xC4] = er.GetInstOpCALLcc()
	er.modeTable[0xC5] = er.GetInstOpPUSH()
	er.modeTable[0xC6] = er.GetInstOpAddA()
	er.modeTable[0xC7] = er.GetInstOpRST()
	er.modeTable[0xC8] = er.GetInstOpRETcc()
	er.modeTable[0xC9] = er.GetInstOpRET()
	er.modeTable[0xCA] = er.GetInstOpJPcc()
	er.modeTable[0xCB] = er.GetInstOpCBPrefix()
	er.modeTable[0xCC] = er.GetInstOpCALLcc()
	er.modeTable[0xCD] = er.GetInstOpCALL()
	er.modeTable[0xCE] = er.GetInstOpAdcA()
	er.modeTable[0xCF] = er.GetInstOpRST()
	er.modeTable[0xD0] = er.GetInstOpRETcc()
	er.modeTable[0xD1] = er.GetInstOpPOP()
	er.modeTable[0xD2] = er.GetInstOpJPcc()
	er.modeTable[0xD3] = er.GetInstOpEDPrefix()
	er.modeTable[0xD4] = er.GetInstOpCALLcc()
	er.modeTable[0xD5] = er.GetInstOpPUSH()
	er.modeTable[0xD6] = er.GetInstOpSubA()
	er.modeTable[0xD7] = er.GetInstOpRST()
	er.modeTable[0xD8] = er.GetInstOpRETcc()
	er.modeTable[0xD9] = er.GetInstOpEXX()
	er.modeTable[0xDA] = er.GetInstOpJPcc()
	er.modeTable[0xDB] = er.GetInstOpEDPrefix()
	er.modeTable[0xDC] = er.GetInstOpCALLcc()
	er.modeTable[0xDD] = er.GetInstOpIXPrefix()
	er.modeTable[0xDE] = er.GetInstOpSbcA()
	er.modeTable[0xDF] = er.GetInstOpRST()
	er.modeTable[0xE0] = er.GetInstOpRETcc()
	er.modeTable[0xE1] = er.GetInstOpPOP()
	er.modeTable[0xE2] = er.GetInstOpJPcc()
	er.modeTable[0xE3] = er.GetInstOpEXSPHL()
	er.modeTable[0xE4] = er.GetInstOpCALLcc()
	er.modeTable[0xE5] = er.GetInstOpPUSH()
	er.modeTable[0xE6] = er.GetInstOpAndA()
	er.modeTable[0xE7] = er.GetInstOpRST()
	er.modeTable[0xE8] = er.GetInstOpRETcc()
	er.modeTable[0xE9] = er.GetInstOpJPHL()
	er.modeTable[0xEA] = er.GetInstOpJPcc()
	er.modeTable[0xEB] = er.GetInstOpEXDEHL()
	er.modeTable[0xEC] = er.GetInstOpCALLcc()
	er.modeTable[0xED] = er.GetInstOpEDPrefix()
	er.modeTable[0xEE] = er.GetInstOpXorA()
	er.modeTable[0xEF] = er.GetInstOpRST()
	er.modeTable[0xF0] = er.GetInstOpRETcc()
	er.modeTable[0xF1] = er.GetInstOpPOP()
	er.modeTable[0xF2] = er.GetInstOpJPcc()
	er.modeTable[0xF3] = er.GetInstOpDI()
	er.modeTable[0xF4] = er.GetInstOpCALLcc()
	er.modeTable[0xF5] = er.GetInstOpPUSH()
	er.modeTable[0xF6] = er.GetInstOpOrA()
	er.modeTable[0xF7] = er.GetInstOpRST()
	er.modeTable[0xF8] = er.GetInstOpRETcc()
	er.modeTable[0xF9] = er.GetInstOpLDSPHL()
	er.modeTable[0xFA] = er.GetInstOpJPcc()
	er.modeTable[0xFB] = er.GetInstOpEI()
	er.modeTable[0xFC] = er.GetInstOpCALLcc()
	er.modeTable[0xFD] = er.GetInstOpFDPrefix()
	er.modeTable[0xFE] = er.GetInstOpCpA()
	er.modeTable[0xFF] = er.GetInstOpRST()
}