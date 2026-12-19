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

	// ED instruction table — dispatch for 0xED-prefixed opcodes
	edTable [256]func(cpu *Z80)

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
	er.addOpId(er.InstOpJP, "instOpJP")
	er.addOpId(er.InstOpJR, "instOpJR")
	er.addOpId(er.InstOpJRcc, "instOpJRcc")
	er.addOpId(er.InstOpJPcc, "instOpJPcc")
	er.addOpId(er.InstOpJPHL, "instOpJPHL")
	er.addOpId(er.InstOpCALL, "instOpCALL")
	er.addOpId(er.InstOpCALLcc, "instOpCALLcc")
	er.addOpId(er.InstOpRET, "instOpRET")
	er.addOpId(er.InstOpRETcc, "instOpRETcc")
	er.addOpId(er.InstOpRETN, "instOpRETN")
	er.addOpId(er.InstOpRETI, "instOpRETI")
	er.addOpId(er.InstOpRST, "instOpRST")

	// Stack
	er.addOpId(er.InstOpPUSH, "instOpPUSH")
	er.addOpId(er.InstOpPOP, "instOpPOP")

	// Loads
	er.addOpId(er.InstOpLD, "instOpLD")

	// Exchanges
	er.addOpId(er.InstOpEX, "instOpEX")
	er.addOpId(er.InstOpEX1, "instOpEX1")
	er.addOpId(er.InstOpEXAF, "instOpEXAF")
	er.addOpId(er.InstOpEXAF1, "instOpEXAF1")
	er.addOpId(er.InstOpEXX, "instOpEXX")

	// 8-bit ALU
	er.addOpId(er.InstOpINC, "instOpINC")
	er.addOpId(er.InstOpDEC, "instOpDEC")

	// 16-bit arithmetic
	er.addOpId(er.InstOpADDHL, "instOpADDHL")
	er.addOpId(er.InstOpADCHL, "instOpADCHL")
	er.addOpId(er.InstOpSBC16, "instOpSBC16")

	// Shifts/rotates

	// Bit ops
	er.addOpId(er.InstOpDAA, "instOpDAA")

	// Search
	er.addOpId(er.InstOpCPI, "instOpCPI")
	er.addOpId(er.InstOpCPD, "instOpCPD")
	er.addOpId(er.InstOpCPIR, "instOpCPIR")
	er.addOpId(er.InstOpCPIR1, "instOpCPIR1")
	er.addOpId(er.InstOpCPDR, "instOpCPDR")
	er.addOpId(er.InstOpCPDR1, "instOpCPDR1")
	er.addOpId(er.InstOpLDD, "instOpLDD")
	er.addOpId(er.InstOpLDDR, "instOpLDDR")
	er.addOpId(er.InstOpLDDR1, "instOpLDDR1")
	er.addOpId(er.InstOpLDI, "instOpLDI")
	er.addOpId(er.InstOpLDIR, "instOpLDIR")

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
	er.addOpId(er.InstOpRRD, "instOpRRD")
	er.addOpId(er.InstOpRLDE, "instOpRLDE")
	er.addOpId(er.InstOpLDIAR, "instOpLDIAR")
	er.addOpId(er.InstOpNOP, "instOpNOP")
	er.addOpId(er.InstOpNOP1, "instOpNOP1")
	er.addOpId(er.InstOpNOP2, "instOpNOP2")

	// Prefix ops
	er.addOpId(er.InstOpCBPrefix, "instOpCBPrefix")
	er.addOpId(er.InstOpIndexedCBPrefix, "instOpIndexedCBPrefix")
	er.addOpId(er.InstOpEDPrefix, "instOpEDPrefix")
	er.addOpId(er.ReturnToDispatcher, "returnToDispatcher")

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
	// Compute Q latch: captures F if instruction modified flags, else 0
	if cpu.fModified || cpu.f != cpu.prevF {
		cpu.q = cpu.f
	} else {
		cpu.q = 0
	}

	cpu.atInstructionBoundary = true
	cpu.next = er.GetInstOpINI()
}

// GetReturnToDispatcher returns the ReturnToDispatcher micro-op.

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
	er.modeTable[0x02] = er.GetInstOpLDHLA()
	er.modeTable[0x03] = er.GetInstOpINC16()
	er.modeTable[0x04] = er.GetInstOpINC8Reg()
	er.modeTable[0x05] = er.GetInstOpDEC8Reg()
	er.modeTable[0x06] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x07] = er.GetInstOpRLCA()
	er.modeTable[0x08] = er.GetInstOpEXAF()
	er.modeTable[0x09] = er.GetInstOpADDHL()
	er.modeTable[0x0A] = er.GetInstOpLDAHL()
	er.modeTable[0x0B] = er.GetInstOpDEC16()
	er.modeTable[0x0C] = er.GetInstOpINC8Reg()
	er.modeTable[0x0D] = er.GetInstOpDEC8Reg()
	er.modeTable[0x0E] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x0F] = er.GetInstOpRRCA()
	er.modeTable[0x10] = er.GetInstOpDJNZ()
	er.modeTable[0x11] = er.GetInstOpLDHLde()
	er.modeTable[0x12] = er.GetInstOpLDHLA()
	er.modeTable[0x13] = er.GetInstOpINC16()
	er.modeTable[0x14] = er.GetInstOpINC8Reg()
	er.modeTable[0x15] = er.GetInstOpDEC8Reg()
	er.modeTable[0x16] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x17] = er.GetInstOpRLA()
	er.modeTable[0x18] = er.GetInstOpJR()
	er.modeTable[0x19] = er.GetInstOpADDHL()
	er.modeTable[0x1A] = er.GetInstOpLDAHL()
	er.modeTable[0x1B] = er.GetInstOpDEC16()
	er.modeTable[0x1C] = er.GetInstOpINC8Reg()
	er.modeTable[0x1D] = er.GetInstOpDEC8Reg()
	er.modeTable[0x1E] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x1F] = er.GetInstOpRRA()
	er.modeTable[0x20] = er.GetInstOpJRcc()
	er.modeTable[0x21] = er.GetInstOpLDHLhl()
	er.modeTable[0x22] = er.GetInstOpLDnnHL()
	er.modeTable[0x23] = er.GetInstOpINC16()
	er.modeTable[0x24] = er.GetInstOpINC8Reg()
	er.modeTable[0x25] = er.GetInstOpDEC8Reg()
	er.modeTable[0x26] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x27] = er.GetInstOpDAA()
	er.modeTable[0x28] = er.GetInstOpJRcc()
	er.modeTable[0x29] = er.GetInstOpADDHL()
	er.modeTable[0x2A] = er.GetInstOpLDHLnn()
	er.modeTable[0x2B] = er.GetInstOpDEC16()
	er.modeTable[0x2C] = er.GetInstOpINC8Reg()
	er.modeTable[0x2D] = er.GetInstOpDEC8Reg()
	er.modeTable[0x2E] = er.GetInstOpLD8ImmReg()
	er.modeTable[0x2F] = er.GetInstOpCPL()
	er.modeTable[0x30] = er.GetInstOpJRcc()
	er.modeTable[0x31] = er.GetInstOpLDSPnn()
	er.modeTable[0x32] = er.GetInstOpLDnnA2()
	er.modeTable[0x33] = er.GetInstOpINC16()
	er.modeTable[0x34] = er.GetInstOpINC8HL()
	er.modeTable[0x35] = er.GetInstOpDEC8HL()
	er.modeTable[0x36] = er.GetInstOpLD8ImmHL()
	er.modeTable[0x37] = er.GetInstOpSCF()
	er.modeTable[0x38] = er.GetInstOpJRcc()
	er.modeTable[0x39] = er.GetInstOpADDHL()
	er.modeTable[0x3A] = er.GetInstOpLDAIX2()
	er.modeTable[0x3B] = er.GetInstOpDEC16()
	er.modeTable[0x3C] = er.GetInstOpINC8Reg()
	er.modeTable[0x3D] = er.GetInstOpDEC8Reg()
	er.modeTable[0x3E] = er.GetInstOpLD8ImmA()
	er.modeTable[0x3F] = er.GetInstOpCCF()
	for i := 0x40; i <= 0x7F; i++ {
		switch {
		case i == 0x76:
			er.modeTable[i] = er.GetInstOpHalt()
		case (i & 0x07) == 6:
			// LD r,(HL) / LD r,(IX+d) — register code 6 in the source field
			er.modeTable[i] = er.GetInstOpLD8HL()
		case ((i >> 3) & 0x07) == 6:
			// LD (HL),r / LD (IX+d),r — register code 6 in the destination field
			er.modeTable[i] = er.GetInstOpLD8RegHL()
		default:
			er.modeTable[i] = er.GetInstOpLD8RegReg()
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
	er.modeTable[0xC1] = er.GetInstOpPOP() // 0xC1 is POP BC (PUSH BC is 0xC5)
	er.modeTable[0xC2] = er.GetInstOpJPcc()
	er.modeTable[0xC3] = er.GetInstOpJP()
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
	er.modeTable[0xD3] = er.GetInstOpOUTn()
	er.modeTable[0xD4] = er.GetInstOpCALLcc()
	er.modeTable[0xD5] = er.GetInstOpPUSH()
	er.modeTable[0xD6] = er.GetInstOpSubA()
	er.modeTable[0xD7] = er.GetInstOpRST()
	er.modeTable[0xD8] = er.GetInstOpRETcc()
	er.modeTable[0xD9] = er.GetInstOpEXX()
	er.modeTable[0xDA] = er.GetInstOpJPcc()
	er.modeTable[0xDB] = er.GetInstOpINn()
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

	// ED instruction table — opcodes with dedicated micro-op chains.
	// Initialize all ED opcodes to 8 T-state NOP (undefined ED opcodes).
	for i := range er.edTable {
		er.edTable[i] = er.GetT7Chain0()
	}
	// IN r,(C)
	er.edTable[0x40] = er.GetInstOpIN()
	er.edTable[0x48] = er.GetInstOpIN()
	er.edTable[0x50] = er.GetInstOpIN()
	er.edTable[0x58] = er.GetInstOpIN()
	er.edTable[0x60] = er.GetInstOpIN()
	er.edTable[0x68] = er.GetInstOpIN()
	er.edTable[0x70] = er.GetInstOpIN() // IN F,(C) (undocumented, flags only)
	er.edTable[0x78] = er.GetInstOpIN()
	// OUT (C),r
	er.edTable[0x41] = er.GetInstOpOUT()
	er.edTable[0x49] = er.GetInstOpOUT()
	er.edTable[0x51] = er.GetInstOpOUT()
	er.edTable[0x59] = er.GetInstOpOUT()
	er.edTable[0x61] = er.GetInstOpOUT()
	er.edTable[0x69] = er.GetInstOpOUT()
	er.edTable[0x71] = er.GetInstOpOUT() // OUT (C),0 (undocumented)
	er.edTable[0x79] = er.GetInstOpOUT()
	// NEG (0x44-0x7C, every 8th)
	for op := 0x44; op <= 0x7C; op += 8 {
		er.edTable[op] = er.GetInstOpNEG()
	}
	// RETN / RETI
	er.edTable[0x45] = er.GetInstOpRETN()
	er.edTable[0x4D] = er.GetInstOpRETI()
	er.edTable[0x55] = er.GetInstOpRETN()
	er.edTable[0x5D] = er.GetInstOpRETN()
	er.edTable[0x65] = er.GetInstOpRETN()
	er.edTable[0x6D] = er.GetInstOpRETN()
	er.edTable[0x75] = er.GetInstOpRETN()
	er.edTable[0x7D] = er.GetInstOpRETI()
	// IM 0/1/2 (8 T-states)
	er.edTable[0x46] = er.GetInstOpIM0()
	er.edTable[0x4E] = er.GetInstOpIM0()
	er.edTable[0x66] = er.GetInstOpIM0()
	er.edTable[0x6E] = er.GetInstOpIM0()
	er.edTable[0x56] = er.GetInstOpIM1()
	er.edTable[0x76] = er.GetInstOpIM1()
	er.edTable[0x5E] = er.GetInstOpIM2()
	er.edTable[0x7E] = er.GetInstOpIM2()
	// LD I,A / LD R,A
	er.edTable[0x47] = er.GetInstOpLDIAR()
	er.edTable[0x4F] = er.GetInstOpLDIAR()
	// LD A,I / LD A,R
	er.edTable[0x57] = er.GetInstOpLDAI()
	er.edTable[0x5F] = er.GetInstOpLDAI()
	// RRD / RLD
	er.edTable[0x67] = er.GetInstOpRRD()
	er.edTable[0x6F] = er.GetInstOpRLDE()
	// ADC HL,rr (BC=0x4A, DE=0x5A, HL=0x6A, SP=0x7A)
	er.edTable[0x4A] = er.GetInstOpADCHL()
	er.edTable[0x5A] = er.GetInstOpADCHL()
	er.edTable[0x6A] = er.GetInstOpADCHL()
	er.edTable[0x7A] = er.GetInstOpADCHL()
	// SBC HL,rr (BC=0x42, DE=0x52, HL=0x62, SP=0x72)
	er.edTable[0x42] = er.GetInstOpSBC16()
	er.edTable[0x52] = er.GetInstOpSBC16()
	er.edTable[0x62] = er.GetInstOpSBC16()
	er.edTable[0x72] = er.GetInstOpSBC16()
	// LD (nn),rr (ED 43/53/63/73)
	er.edTable[0x43] = er.GetInstOpEDLDnnrr()
	er.edTable[0x53] = er.GetInstOpEDLDnnrr()
	er.edTable[0x63] = er.GetInstOpEDLDnnrr()
	er.edTable[0x73] = er.GetInstOpEDLDnnrr()
	// LD rr,(nn) (ED 4B/5B/6B/7B)
	er.edTable[0x4B] = er.GetInstOpEDLDrrnn()
	er.edTable[0x5B] = er.GetInstOpEDLDrrnn()
	er.edTable[0x6B] = er.GetInstOpEDLDrrnn()
	er.edTable[0x7B] = er.GetInstOpEDLDrrnn()
	// Block transfer instructions (ED A0-BF)
	er.edTable[0xA0] = er.GetInstOpLDI()
	er.edTable[0xA1] = er.GetInstOpCPI()
	er.edTable[0xA2] = er.GetInstOpEDINI()
	er.edTable[0xA3] = er.GetInstOpOUTI()
	er.edTable[0xA8] = er.GetInstOpLDD()
	er.edTable[0xA9] = er.GetInstOpCPD()
	er.edTable[0xAA] = er.GetInstOpIND()
	er.edTable[0xAB] = er.GetInstOpOUTD()
	er.edTable[0xB0] = er.GetInstOpLDIR()
	er.edTable[0xB1] = er.GetInstOpCPIR()
	er.edTable[0xB2] = er.GetInstOpINIR()
	er.edTable[0xB3] = er.GetInstOpOTIR()
	er.edTable[0xB8] = er.GetInstOpLDDR()
	er.edTable[0xB9] = er.GetInstOpCPDR()
	er.edTable[0xBA] = er.GetInstOpINDR()
	er.edTable[0xBB] = er.GetInstOpOTDR()
}
