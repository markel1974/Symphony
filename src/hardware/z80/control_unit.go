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

// ControlUnit coordinates Z80 instruction decoding and dispatch through registered micro-operations.
// It manages opcode lookup, prefixed instruction handling, and interrupt mode execution paths.
type ControlUnit struct {
	opContainer        map[uintptr]string
	opReverseContainer map[string]uintptr
	modeTable          []func(cpu *Z80) // Mode table for interrupt modes (IM0/IM1/IM2)

	// ED instruction table — dispatch for 0xED-prefixed opcodes
	edTable [256]func(cpu *Z80)

	// Wrapper functions for each micro-op, registered for lookup
	wrappers map[string]func(cpu *Z80)

	// Lazily-built accessor micro-ops, one property per Get* accessor.
	getInstOpNMI  func(cpu *Z80)
	getInstOpIRQ0 func(cpu *Z80)
	getInstOpIRQ1 func(cpu *Z80)
	getInstOpIRQ2 func(cpu *Z80)

	getInstOpINI             func(cpu *Z80)
	getInstOpHalt            func(cpu *Z80)
	getInstOpNOP             func(cpu *Z80)
	getInstOpNOP1            func(cpu *Z80)
	getInstOpNOP2            func(cpu *Z80)
	getInstOpJR              func(cpu *Z80)
	getInstOpJRcc            func(cpu *Z80)
	getInstOpJP              func(cpu *Z80)
	getInstOpJPcc            func(cpu *Z80)
	getInstOpCALL            func(cpu *Z80)
	getInstOpCALLcc          func(cpu *Z80)
	getInstOpRET             func(cpu *Z80)
	getInstOpRETN            func(cpu *Z80)
	getInstOpRETcc           func(cpu *Z80)
	getInstOpRETI            func(cpu *Z80)
	getInstOpRST             func(cpu *Z80)
	getInstOpPUSH            func(cpu *Z80)
	getInstOpPOP             func(cpu *Z80)
	getInstOpLDSPHL          func(cpu *Z80)
	getInstOpLDSPnn          func(cpu *Z80)
	getInstOpLDAI            func(cpu *Z80)
	getInstOpEXAF            func(cpu *Z80)
	getInstOpEXX             func(cpu *Z80)
	getInstOpINC8Reg         func(cpu *Z80)
	getInstOpINC8HL          func(cpu *Z80)
	getInstOpDEC8Reg         func(cpu *Z80)
	getInstOpDEC8HL          func(cpu *Z80)
	getInstOpLD8ImmA         func(cpu *Z80)
	getInstOpLD8ImmReg       func(cpu *Z80)
	getInstOpLD8RegReg       func(cpu *Z80)
	getInstOpLD8ImmHL        func(cpu *Z80)
	getInstOpLD8HL           func(cpu *Z80)
	getInstOpLD8RegHL        func(cpu *Z80)
	getInstOpLDAHL           func(cpu *Z80)
	getInstOpLDHLA           func(cpu *Z80)
	getInstOpLDAIX           func(cpu *Z80)
	getInstOpLDHLAIX         func(cpu *Z80)
	getInstOpLDnnHL          func(cpu *Z80)
	getInstOpLDHLnn          func(cpu *Z80)
	getInstOpLDnnA2          func(cpu *Z80)
	getInstOpLDAIX2          func(cpu *Z80)
	getInstOpLDAHLD          func(cpu *Z80)
	getInstOpADDHL           func(cpu *Z80)
	getInstOpNEG             func(cpu *Z80)
	getInstOpRRD             func(cpu *Z80)
	getInstOpRLDE            func(cpu *Z80)
	getInstOpEDLDnnrr        func(cpu *Z80)
	getInstOpEDLDrrnn        func(cpu *Z80)
	getInstOpLDIAR           func(cpu *Z80)
	getInstOpIN              func(cpu *Z80)
	getInstOpOUT             func(cpu *Z80)
	getInstOpOUTn            func(cpu *Z80)
	getInstOpINn             func(cpu *Z80)
	getInstOpIM0             func(cpu *Z80)
	getInstOpIM1             func(cpu *Z80)
	getInstOpIM2             func(cpu *Z80)
	getInstOpDJNZ            func(cpu *Z80)
	getInstOpCBPrefix        func(cpu *Z80)
	getInstOpEDPrefix        func(cpu *Z80)
	getInstOpIXPrefix        func(cpu *Z80)
	getInstOpFDPrefix        func(cpu *Z80)
	getInstOpDI              func(cpu *Z80)
	getInstOpEI              func(cpu *Z80)
	getInstOpDAA             func(cpu *Z80)
	getInstOpDEC16           func(cpu *Z80)
	getInstOpEXDEHL          func(cpu *Z80)
	getInstOpEXSPHL          func(cpu *Z80)
	getInstOpINC16           func(cpu *Z80)
	getInstOpJPHL            func(cpu *Z80)
	getInstOpSCF             func(cpu *Z80)
	getInstOpCPL             func(cpu *Z80)
	getInstOpCCF             func(cpu *Z80)
	getInstOpAddA            func(cpu *Z80)
	getInstOpAdcA            func(cpu *Z80)
	getInstOpSubA            func(cpu *Z80)
	getInstOpSbcA            func(cpu *Z80)
	getInstOpAndA            func(cpu *Z80)
	getInstOpXorA            func(cpu *Z80)
	getInstOpOrA             func(cpu *Z80)
	getInstOpCpA             func(cpu *Z80)
	getInstOpRLCA            func(cpu *Z80)
	getInstOpRRCA            func(cpu *Z80)
	getInstOpRLA             func(cpu *Z80)
	getInstOpRRA             func(cpu *Z80)
	getCB1                   func(cpu *Z80)
	getCB2Reg                func(cpu *Z80)
	getCB2Mem                func(cpu *Z80)
	getCBX1                  func(cpu *Z80)
	getCBX2                  func(cpu *Z80)
	getCBX3                  func(cpu *Z80)
	getCBX4                  func(cpu *Z80)
	getInstOpIndexedCBPrefix func(cpu *Z80)
	getInstOpIndexWait1      func(cpu *Z80)
	getInstOpIndexWait2      func(cpu *Z80)
	getInstOpIndexWait3      func(cpu *Z80)
	getInstOpLDHLbc          func(cpu *Z80)
	getInstOpLDHLde          func(cpu *Z80)
	getInstOpLDHLhl          func(cpu *Z80)
	getInstOpADCHL           func(cpu *Z80)
	getInstOpSBC16           func(cpu *Z80)
	getInstOpLDI             func(cpu *Z80)
	getInstOpLDD             func(cpu *Z80)
	getInstOpLDIR            func(cpu *Z80)
	getInstOpLDDR            func(cpu *Z80)
	getInstOpCPI             func(cpu *Z80)
	getInstOpCPD             func(cpu *Z80)
	getInstOpCPIR            func(cpu *Z80)
	getInstOpCPDR            func(cpu *Z80)
	getInstOpIND             func(cpu *Z80)
	getInstOpINIR            func(cpu *Z80)
	getInstOpINDR            func(cpu *Z80)
	getInstOpEDINI           func(cpu *Z80)
	getInstOpOUTI            func(cpu *Z80)
	getInstOpOUTD            func(cpu *Z80)
	getInstOpOTIR            func(cpu *Z80)
	getInstOpOTDR            func(cpu *Z80)
	getMasterChain0          func(cpu *Z80)
	getMasterChain1          func(cpu *Z80)
	getMasterChain2          func(cpu *Z80)
	getMasterChain3          func(cpu *Z80)
	getMasterChain4          func(cpu *Z80)
	getMasterChain5          func(cpu *Z80)
	getMasterChain6          func(cpu *Z80)
	getMasterChain7          func(cpu *Z80)
	getMasterChain8          func(cpu *Z80)
	getMasterChain9          func(cpu *Z80)
	getMasterChain10         func(cpu *Z80)
	getMasterChain11         func(cpu *Z80)
	getMasterChain12         func(cpu *Z80)
	getMasterChain13         func(cpu *Z80)
	getMasterChain14         func(cpu *Z80)
	getMasterChain15         func(cpu *Z80)
	getMasterChain16         func(cpu *Z80)
	getMasterChain17         func(cpu *Z80)
	getMasterChain18         func(cpu *Z80)
	getMasterChain19         func(cpu *Z80)
	getMasterChain20         func(cpu *Z80)
	getMasterChain21         func(cpu *Z80)
	getMasterChain22         func(cpu *Z80)
	getMasterChain23         func(cpu *Z80)
	getMasterChain24         func(cpu *Z80)
	getMasterChain25         func(cpu *Z80)
	getMasterChain26         func(cpu *Z80)
	getMasterChain27         func(cpu *Z80)
	getMasterChain28         func(cpu *Z80)
	getMasterChain29         func(cpu *Z80)

	opsBase        *OpsBase
	opsALU         *OpsALU
	opsStack       *OpsStack
	opsArithmetics *OpsArithmetics
	opsExchange    *OpsExchange
	opsBlock       *OpsBlock
	opsLoad        *OpsLoad
	opsED          *OpsED
	opsCB          *OpsCB
	opsCBX         *OpsCBX
	opsJump        *OpsJump
	opsShift       *OpsShift
	opsInterrupts  *OpsInterrupts
	opsIterations  *OpsIterations
	opsSplit       *OpsSplit
	opsMisc        *OpsMisc
}

// NewControlUnit creates and initializes a ControlUnit with operation mappings, accessors, and mode tables.
func NewControlUnit() *ControlUnit {
	er := &ControlUnit{
		opContainer:        make(map[uintptr]string),
		opReverseContainer: make(map[string]uintptr),
		wrappers:           make(map[string]func(cpu *Z80)),
	}
	er.opsBase = NewOpsBase(er)
	er.opsALU = NewOpsALU(er)
	er.opsStack = NewOpsStack(er)
	er.opsArithmetics = NewOpsArithmetics(er)
	er.opsExchange = NewOpsExchange(er)
	er.opsBlock = NewOpsBlock(er)
	er.opsLoad = NewOpsLoad(er)
	er.opsED = NewOpsED(er)
	er.opsCB = NewOpsCB(er)
	er.opsCBX = NewOpsCBX(er)
	er.opsJump = NewOpsJump(er)
	er.opsShift = NewOpsShift(er)
	er.opsInterrupts = NewOpsInterrupts(er)
	er.opsIterations = NewOpsIterations(er)
	er.opsSplit = NewOpsSplit(er)
	er.opsMisc = NewOpsMisc(er)

	// Instruction fetch / decode
	er.addOpId(er.opsBlock.InstOpINI, "instOpINI")
	er.addOpId(er.opsBase.InstOpHalt, "instOpHalt")

	// Interrupt handlers
	er.addOpId(er.opsInterrupts.InstOpNMI, "instOpNMI")
	er.addOpId(er.opsInterrupts.InstOpIRQ1, "instOpIRQ1")

	// Jump / call / return
	er.addOpId(er.opsJump.InstOpJP, "instOpJP")
	er.addOpId(er.opsJump.InstOpJR, "instOpJR")
	er.addOpId(er.opsJump.InstOpJRcc, "instOpJRcc")
	er.addOpId(er.opsJump.InstOpJPcc, "instOpJPcc")
	er.addOpId(er.opsJump.InstOpJPHL, "instOpJPHL")
	er.addOpId(er.opsJump.InstOpCALL, "instOpCALL")
	er.addOpId(er.opsJump.InstOpCALLcc, "instOpCALLcc")
	er.addOpId(er.opsJump.InstOpRET, "instOpRET")
	er.addOpId(er.opsJump.InstOpRETcc, "instOpRETcc")
	er.addOpId(er.opsJump.InstOpRETN, "instOpRETN")
	er.addOpId(er.opsJump.InstOpRETI, "instOpRETI")
	er.addOpId(er.opsJump.InstOpRST, "instOpRST")

	// Stack
	er.addOpId(er.opsStack.InstOpPUSH, "instOpPUSH")
	er.addOpId(er.opsStack.InstOpPOP, "instOpPOP")

	// Loads
	er.addOpId(er.opsLoad.InstOpLD, "instOpLD")

	// Exchanges
	er.addOpId(er.opsExchange.InstOpEX, "instOpEX")
	er.addOpId(er.opsExchange.InstOpEX1, "instOpEX1")
	er.addOpId(er.opsExchange.InstOpEXAF, "instOpEXAF")
	er.addOpId(er.opsExchange.InstOpEXAF1, "instOpEXAF1")
	er.addOpId(er.opsExchange.InstOpEXX, "instOpEXX")

	// 8-bit ALU
	er.addOpId(er.opsArithmetics.InstOpINC, "instOpINC")
	er.addOpId(er.opsArithmetics.InstOpDEC, "instOpDEC")

	// 16-bit arithmetic
	er.addOpId(er.opsArithmetics.InstOpADDHL, "instOpADDHL")
	er.addOpId(er.opsArithmetics.InstOpADCHL, "instOpADCHL")
	er.addOpId(er.opsArithmetics.InstOpSBC16, "instOpSBC16")

	// Shifts/rotates

	// Bit ops
	er.addOpId(er.opsShift.InstOpDAA, "instOpDAA")

	// Search
	er.addOpId(er.opsBlock.InstOpCPI, "instOpCPI")
	er.addOpId(er.opsBlock.InstOpCPD, "instOpCPD")
	er.addOpId(er.opsBlock.InstOpCPIR, "instOpCPIR")
	er.addOpId(er.opsIterations.InstOpCPIR1, "instOpCPIR1")
	er.addOpId(er.opsBlock.InstOpCPDR, "instOpCPDR")
	er.addOpId(er.opsIterations.InstOpCPDR1, "instOpCPDR1")
	er.addOpId(er.opsBlock.InstOpLDD, "instOpLDD")
	er.addOpId(er.opsBlock.InstOpLDDR, "instOpLDDR")
	er.addOpId(er.opsIterations.InstOpLDDR1, "instOpLDDR1")
	er.addOpId(er.opsBlock.InstOpLDI, "instOpLDI")
	er.addOpId(er.opsBlock.InstOpLDIR, "instOpLDIR")

	// Block I/O
	er.addOpId(er.opsBlock.InstOpINI, "instOpINI")
	er.addOpId(er.opsBlock.InstOpINIR, "instOpINIR")
	er.addOpId(er.opsIterations.InstOpINIR1, "instOpINIR1")
	er.addOpId(er.opsBlock.InstOpIND, "instOpIND")
	er.addOpId(er.opsBlock.InstOpINDR, "instOpINDR")
	er.addOpId(er.opsIterations.InstOpINDR1, "instOpINDR1")
	er.addOpId(er.opsBlock.InstOpOUTI, "instOpOUTI")
	er.addOpId(er.opsBlock.InstOpOTIR, "instOpOTIR")
	er.addOpId(er.opsIterations.InstOpOTIR1, "instOpOTIR1")
	er.addOpId(er.opsBlock.InstOpOUTD, "instOpOUTD")
	er.addOpId(er.opsBlock.InstOpOTDR, "instOpOTDR")
	er.addOpId(er.opsIterations.InstOpOTDR1, "instOpOTDR1")

	// Misc
	er.addOpId(er.opsED.InstOpNEG, "instOpNEG")
	er.addOpId(er.opsED.InstOpRRD, "instOpRRD")
	er.addOpId(er.opsED.InstOpRLDE, "instOpRLDE")
	er.addOpId(er.opsED.InstOpLDIAR, "instOpLDIAR")
	er.addOpId(er.opsBase.InstOpNOP, "instOpNOP")
	er.addOpId(er.opsBase.InstOpNOP1, "instOpNOP1")
	er.addOpId(er.opsBase.InstOpNOP2, "instOpNOP2")

	// Prefix ops
	er.addOpId(er.opsCB.InstOpCBPrefix, "instOpCBPrefix")
	er.addOpId(er.opsCBX.InstOpIndexedCBPrefix, "instOpIndexedCBPrefix")
	er.addOpId(er.opsBase.InstOpEDPrefix, "instOpEDPrefix")
	er.addOpId(er.ReturnToDispatcher, "returnToDispatcher")

	er.buildAccessor()
	// Build the mode table AFTER all accessor closures are initialized,
	// so that Get* accessors return non-nil function values.
	er.CreateModeTable()

	return er
}

// addOpId records the association between an operation pointer and its ID for forward and reverse lookup.
func (er *ControlUnit) addOpId(op interface{}, id string) {
	v := reflect.ValueOf(op)
	ptr := v.Pointer()
	er.opContainer[ptr] = id
	er.opReverseContainer[id] = ptr
}

// GetOpFn reports whether an operation function with the given ID is registered.
func (er *ControlUnit) GetOpFn(id string) bool {
	_, ok := er.opReverseContainer[id]
	return ok
}

// ReturnToDispatcher finalizes instruction state and schedules dispatch of the next opcode.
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

// GetOpId returns the operation identifier associated with the given Z80 handler function.
func (er *ControlUnit) GetOpId(fn func(cpu *Z80)) string {
	return er.opContainer[reflect.ValueOf(fn).Pointer()]
}

// CreateOpTable initializes the opcode mode table and returns it.
func (er *ControlUnit) CreateOpTable() []func(cpu *Z80) {
	er.CreateModeTable()
	return er.modeTable
}

// CreateModeTable initializes opcode dispatch tables for base and ED-prefixed Z80 instructions.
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

// GetModeTable returns the Z80 handler function for the mode table entry at index r.
func (er *ControlUnit) GetModeTable(r uint8) func(cpu *Z80) {
	return er.modeTable[r]
}

// GetEdTable returns the ED-prefixed opcode handler for the specified opcode index.
func (er *ControlUnit) GetEdTable(r uint8) func(cpu *Z80) {
	return er.edTable[r]
}

// GetInstOpINI returns the initial instruction operation handler used to dispatch the next instruction.
func (er *ControlUnit) GetInstOpINI() func(cpu *Z80) {
	return er.getInstOpINI
}

// GetInstOpHalt returns the instruction operation handler used to halt the CPU.
func (er *ControlUnit) GetInstOpHalt() func(cpu *Z80) {
	return er.getInstOpHalt
}

// GetInstOpNOP returns the operation handler for the NOP instruction.
func (er *ControlUnit) GetInstOpNOP() func(cpu *Z80) {
	return er.getInstOpNOP
}

// GetInstOpNOP1 returns the micro-operation used for the first idle cycle of a NOP instruction.
func (er *ControlUnit) GetInstOpNOP1() func(cpu *Z80) {
	return er.getInstOpNOP1
}

// GetInstOpNOP2 returns the cached operation handler for the second NOP T-state.
func (er *ControlUnit) GetInstOpNOP2() func(cpu *Z80) {
	return er.getInstOpNOP2
}

func (er *ControlUnit) GetInstOpNMI() func(cpu *Z80) {
	return er.getInstOpNMI
}

func (er *ControlUnit) GetInstOpIRQ0() func(cpu *Z80) {
	return er.getInstOpIRQ0
}

func (er *ControlUnit) GetInstOpIRQ1() func(cpu *Z80) {
	return er.getInstOpIRQ1
}

func (er *ControlUnit) GetInstOpIRQ2() func(cpu *Z80) {
	return er.getInstOpIRQ2
}

// GetInstOpJR returns the instruction operation handler for JR.
func (er *ControlUnit) GetInstOpJR() func(cpu *Z80) {
	return er.getInstOpJR
}

// GetInstOpJRcc returns the instruction operation handler for conditional relative jumps.
func (er *ControlUnit) GetInstOpJRcc() func(cpu *Z80) {
	return er.getInstOpJRcc
}

// GetInstOpJP returns the operation handler for JP instructions.
func (er *ControlUnit) GetInstOpJP() func(cpu *Z80) {
	return er.getInstOpJP
}

// GetInstOpJPcc returns the instruction operation handler for conditional JP instructions.
func (er *ControlUnit) GetInstOpJPcc() func(cpu *Z80) {
	return er.getInstOpJPcc
}

// GetInstOpCALL returns the CALL instruction operation handler used by the control unit.
func (er *ControlUnit) GetInstOpCALL() func(cpu *Z80) {
	return er.getInstOpCALL
}

// GetInstOpCALLcc returns the operation handler for conditional CALL instructions.
func (er *ControlUnit) GetInstOpCALLcc() func(cpu *Z80) {
	return er.getInstOpCALLcc
}

// GetInstOpRET returns the operation handler for the RET instruction.
func (er *ControlUnit) GetInstOpRET() func(cpu *Z80) {
	return er.getInstOpRET
}

// GetInstOpRETN returns the operation handler for the Z80 RETN instruction.
func (er *ControlUnit) GetInstOpRETN() func(cpu *Z80) {
	return er.getInstOpRETN
}

// GetInstOpRETcc returns the instruction operation handler for conditional RET instructions.
func (er *ControlUnit) GetInstOpRETcc() func(cpu *Z80) {
	return er.getInstOpRETcc
}

// GetInstOpRETI returns the RETI instruction operation handler.
func (er *ControlUnit) GetInstOpRETI() func(cpu *Z80) {
	return er.getInstOpRETI
}

// GetInstOpRST returns the handler used to execute the Z80 RST instruction.
func (er *ControlUnit) GetInstOpRST() func(cpu *Z80) {
	return er.getInstOpRST
}

// GetInstOpPUSH returns the instruction operation handler for PUSH.
func (er *ControlUnit) GetInstOpPUSH() func(cpu *Z80) {
	return er.getInstOpPUSH
}

// GetInstOpPOP returns the instruction operation handler for POP.
func (er *ControlUnit) GetInstOpPOP() func(cpu *Z80) {
	return er.getInstOpPOP
}

// GetInstOpLDSPHL returns the handler for the LD SP,HL instruction.
func (er *ControlUnit) GetInstOpLDSPHL() func(cpu *Z80) {
	return er.getInstOpLDSPHL
}

// GetInstOpLDSPnn returns the instruction operation handler for loading SP with a 16-bit immediate value.
func (er *ControlUnit) GetInstOpLDSPnn() func(cpu *Z80) {
	return er.getInstOpLDSPnn
}

// GetInstOpLDAI returns the instruction operation handler for LD A,I.
func (er *ControlUnit) GetInstOpLDAI() func(cpu *Z80) {
	return er.getInstOpLDAI
}

// GetInstOpEXAF returns the handler for the EX AF, AF' instruction operation.
func (er *ControlUnit) GetInstOpEXAF() func(cpu *Z80) {
	return er.getInstOpEXAF
}

// GetInstOpEXX returns the instruction operation handler for EXX opcodes.
func (er *ControlUnit) GetInstOpEXX() func(cpu *Z80) {
	return er.getInstOpEXX
}

// GetInstOpINC8Reg returns the instruction operation handler for incrementing an 8-bit register.
func (er *ControlUnit) GetInstOpINC8Reg() func(cpu *Z80) {
	return er.getInstOpINC8Reg
}

// GetInstOpINC8HL returns the handler for incrementing the 8-bit value stored at the address in HL.
func (er *ControlUnit) GetInstOpINC8HL() func(cpu *Z80) {
	return er.getInstOpINC8HL
}

// GetInstOpDEC8Reg returns the handler for the Z80 DEC r instruction on an 8-bit register.
func (er *ControlUnit) GetInstOpDEC8Reg() func(cpu *Z80) {
	return er.getInstOpDEC8Reg
}

// GetInstOpDEC8HL returns the instruction operation handler for DEC (HL).
func (er *ControlUnit) GetInstOpDEC8HL() func(cpu *Z80) {
	return er.getInstOpDEC8HL
}

// GetInstOpLD8ImmA returns the instruction operation handler for the LD8ImmA operation.
func (er *ControlUnit) GetInstOpLD8ImmA() func(cpu *Z80) {
	return er.getInstOpLD8ImmA
}

// GetInstOpLD8ImmReg returns the handler for loading an 8-bit immediate value into a register.
func (er *ControlUnit) GetInstOpLD8ImmReg() func(cpu *Z80) {
	return er.getInstOpLD8ImmReg
}

// GetInstOpLD8RegReg returns the LD 8-bit register-to-register instruction operation handler.
func (er *ControlUnit) GetInstOpLD8RegReg() func(cpu *Z80) {
	return er.getInstOpLD8RegReg
}

// GetInstOpLD8ImmHL returns the operation handler for loading an 8-bit immediate value into memory at HL.
func (er *ControlUnit) GetInstOpLD8ImmHL() func(cpu *Z80) {
	return er.getInstOpLD8ImmHL
}

// GetInstOpLD8HL returns the handler for 8-bit LD operations involving the memory address in HL.
func (er *ControlUnit) GetInstOpLD8HL() func(cpu *Z80) {
	return er.getInstOpLD8HL
}

// GetInstOpLD8RegHL returns the handler for loading an 8-bit register from the memory address in HL.
func (er *ControlUnit) GetInstOpLD8RegHL() func(cpu *Z80) {
	return er.getInstOpLD8RegHL
}

// GetInstOpLDAHL returns the instruction operation handler for LDAHL.
func (er *ControlUnit) GetInstOpLDAHL() func(cpu *Z80) {
	return er.getInstOpLDAHL
}

// GetInstOpLDHLA returns the instruction operation handler for LD (HL), A.
func (er *ControlUnit) GetInstOpLDHLA() func(cpu *Z80) {
	return er.getInstOpLDHLA
}

// GetInstOpLDAIX returns the handler for the LDA IX instruction operation.
func (er *ControlUnit) GetInstOpLDAIX() func(cpu *Z80) {
	return er.getInstOpLDAIX
}

// GetInstOpLDHLAIX returns the operation handler for the LD (HL),A instruction variant using IX.
func (er *ControlUnit) GetInstOpLDHLAIX() func(cpu *Z80) {
	return er.getInstOpLDHLAIX
}

// GetInstOpLDnnHL returns the instruction operation handler for LD (nn),HL.
func (er *ControlUnit) GetInstOpLDnnHL() func(cpu *Z80) {
	return er.getInstOpLDnnHL
}

// GetInstOpLDHLnn returns the handler for the LD HL,nn instruction.
func (er *ControlUnit) GetInstOpLDHLnn() func(cpu *Z80) {
	return er.getInstOpLDHLnn
}

// GetInstOpLDnnA2 returns the instruction handler for LD (nn), A.
func (er *ControlUnit) GetInstOpLDnnA2() func(cpu *Z80) {
	return er.getInstOpLDnnA2
}

// GetInstOpLDAIX2 returns the instruction operation function for the LDAIX2 opcode.
func (er *ControlUnit) GetInstOpLDAIX2() func(cpu *Z80) {
	return er.getInstOpLDAIX2
}

// GetInstOpLDAHLD returns the operation handler for the LD A,(HL) instruction.
func (er *ControlUnit) GetInstOpLDAHLD() func(cpu *Z80) {
	return er.getInstOpLDAHLD
}

// GetInstOpADDHL returns the handler for the Z80 ADD HL instruction operation.
func (er *ControlUnit) GetInstOpADDHL() func(cpu *Z80) {
	return er.getInstOpADDHL
}

// GetInstOpNEG returns the operation handler for the Z80 NEG instruction.
func (er *ControlUnit) GetInstOpNEG() func(cpu *Z80) {
	return er.getInstOpNEG
}

// GetInstOpRRD returns the RRD instruction operation handler used by the control unit.
func (er *ControlUnit) GetInstOpRRD() func(cpu *Z80) {
	return er.getInstOpRRD
}

// GetInstOpRLDE returns the instruction operation handler for RL (DE).
func (er *ControlUnit) GetInstOpRLDE() func(cpu *Z80) {
	return er.getInstOpRLDE
}

// GetInstOpEDLDnnrr returns the instruction operation handler for ED-prefixed LD (nn),rr instructions.
func (er *ControlUnit) GetInstOpEDLDnnrr() func(cpu *Z80) {
	return er.getInstOpEDLDnnrr
}

// GetInstOpEDLDrrnn returns the instruction handler for ED-prefixed LD rr,nn operations.
func (er *ControlUnit) GetInstOpEDLDrrnn() func(cpu *Z80) {
	return er.getInstOpEDLDrrnn
}

// GetInstOpLDIAR returns the instruction operation handler for LDIAR.
func (er *ControlUnit) GetInstOpLDIAR() func(cpu *Z80) {
	return er.getInstOpLDIAR
}

// GetInstOpIN returns the handler for IN instruction operations.
func (er *ControlUnit) GetInstOpIN() func(cpu *Z80) {
	return er.getInstOpIN
}

// GetInstOpOUT returns the handler used to execute OUT instruction operations.
func (er *ControlUnit) GetInstOpOUT() func(cpu *Z80) {
	return er.getInstOpOUT
}

// GetInstOpOUTn returns the instruction handler for the OUT (n),A operation.
func (er *ControlUnit) GetInstOpOUTn() func(cpu *Z80) {
	return er.getInstOpOUTn
}

// GetInstOpINn returns the operation handler for the Z80 IN (n) instruction.
func (er *ControlUnit) GetInstOpINn() func(cpu *Z80) {
	return er.getInstOpINn
}

// GetInstOpIM0 returns the instruction operation handler for interrupt mode 0.
func (er *ControlUnit) GetInstOpIM0() func(cpu *Z80) {
	return er.getInstOpIM0
}

// GetInstOpIM1 returns the instruction operation handler for IM 1 interrupt mode.
func (er *ControlUnit) GetInstOpIM1() func(cpu *Z80) {
	return er.getInstOpIM1
}

// GetInstOpIM2 returns the instruction operation handler for IM 2.
func (er *ControlUnit) GetInstOpIM2() func(cpu *Z80) {
	return er.getInstOpIM2
}

// GetInstOpDJNZ returns the DJNZ instruction operation handler.
func (er *ControlUnit) GetInstOpDJNZ() func(cpu *Z80) {
	return er.getInstOpDJNZ
}

// GetInstOpCBPrefix returns the instruction operation handler for CB-prefixed opcodes.
func (er *ControlUnit) GetInstOpCBPrefix() func(cpu *Z80) {
	return er.getInstOpCBPrefix
}

// GetInstOpEDPrefix returns the handler for ED-prefixed Z80 instruction opcodes.
func (er *ControlUnit) GetInstOpEDPrefix() func(cpu *Z80) {
	return er.getInstOpEDPrefix
}

// GetInstOpIXPrefix returns the instruction operation handler for the IX prefix.
func (er *ControlUnit) GetInstOpIXPrefix() func(cpu *Z80) {
	return er.getInstOpIXPrefix
}

// GetInstOpFDPrefix returns the instruction operation handler for the FD prefix.
func (er *ControlUnit) GetInstOpFDPrefix() func(cpu *Z80) {
	return er.getInstOpFDPrefix
}

// GetInstOpDI returns the instruction operation handler for DI.
func (er *ControlUnit) GetInstOpDI() func(cpu *Z80) {
	return er.getInstOpDI
}

// GetInstOpEI returns the operation handler for the EI instruction.
func (er *ControlUnit) GetInstOpEI() func(cpu *Z80) {
	return er.getInstOpEI
}

// GetInstOpDAA returns the operation handler for the DAA instruction.
func (er *ControlUnit) GetInstOpDAA() func(cpu *Z80) {
	return er.getInstOpDAA
}

// GetInstOpDEC16 returns the instruction operation handler for 16-bit decrement operations.
func (er *ControlUnit) GetInstOpDEC16() func(cpu *Z80) {
	return er.getInstOpDEC16
}

// GetInstOpEXDEHL returns the instruction handler for exchanging the DE and HL register pairs.
func (er *ControlUnit) GetInstOpEXDEHL() func(cpu *Z80) {
	return er.getInstOpEXDEHL
}

// GetInstOpEXSPHL returns the instruction operation handler for EX (SP),HL.
func (er *ControlUnit) GetInstOpEXSPHL() func(cpu *Z80) {
	return er.getInstOpEXSPHL
}

// GetInstOpINC16 returns the handler for the Z80 16-bit increment instruction.
func (er *ControlUnit) GetInstOpINC16() func(cpu *Z80) {
	return er.getInstOpINC16
}

// GetInstOpJPHL returns the instruction operation handler for JP (HL).
func (er *ControlUnit) GetInstOpJPHL() func(cpu *Z80) {
	return er.getInstOpJPHL
}

// GetInstOpSCF returns the operation handler for the SCF instruction.
func (er *ControlUnit) GetInstOpSCF() func(cpu *Z80) {
	return er.getInstOpSCF
}

// GetInstOpCPL returns the instruction operation handler for the CPL instruction.
func (er *ControlUnit) GetInstOpCPL() func(cpu *Z80) {
	return er.getInstOpCPL
}

// GetInstOpCCF returns the instruction operation handler for CCF.
func (er *ControlUnit) GetInstOpCCF() func(cpu *Z80) {
	return er.getInstOpCCF
}

// GetInstOpAddA returns the instruction operation handler for ADD A.
func (er *ControlUnit) GetInstOpAddA() func(cpu *Z80) {
	return er.getInstOpAddA
}

// GetInstOpAdcA returns the instruction operation handler for ADC A.
func (er *ControlUnit) GetInstOpAdcA() func(cpu *Z80) {
	return er.getInstOpAdcA
}

// GetInstOpSubA returns the instruction operation handler for subtracting from register A.
func (er *ControlUnit) GetInstOpSubA() func(cpu *Z80) {
	return er.getInstOpSubA
}

// GetInstOpSbcA returns the operation handler for SBC A instructions.
func (er *ControlUnit) GetInstOpSbcA() func(cpu *Z80) {
	return er.getInstOpSbcA
}

// GetInstOpAndA returns the instruction operation and A-register handler.
func (er *ControlUnit) GetInstOpAndA() func(cpu *Z80) {
	return er.getInstOpAndA
}

// GetInstOpXorA returns the operation handler for the Z80 XOR A instruction.
func (er *ControlUnit) GetInstOpXorA() func(cpu *Z80) {
	return er.getInstOpXorA
}

// GetInstOpOrA returns the instruction operation handler for OR with register A.
func (er *ControlUnit) GetInstOpOrA() func(cpu *Z80) {
	return er.getInstOpOrA
}

// GetInstOpCpA returns the handler for the CP A instruction operation.
func (er *ControlUnit) GetInstOpCpA() func(cpu *Z80) {
	return er.getInstOpCpA
}

// GetInstOpRLCA returns the handler for the Z80 RLCA instruction.
func (er *ControlUnit) GetInstOpRLCA() func(cpu *Z80) {
	return er.getInstOpRLCA
}

// GetInstOpRRCA returns the handler for the Z80 RRCA instruction.
func (er *ControlUnit) GetInstOpRRCA() func(cpu *Z80) {
	return er.getInstOpRRCA
}

// GetInstOpRLA returns the operation handler for the Z80 RLA instruction.
func (er *ControlUnit) GetInstOpRLA() func(cpu *Z80) {
	return er.getInstOpRLA
}

// GetInstOpRRA returns the operation handler for the RRA instruction.
func (er *ControlUnit) GetInstOpRRA() func(cpu *Z80) {
	return er.getInstOpRRA
}

// GetCB1 returns the control callback for the next CB-prefixed instruction step.
func (er *ControlUnit) GetCB1() func(cpu *Z80) {
	return er.getCB1
}

// GetCB2Reg returns the control-unit step that writes a CB-prefixed result back to a register.
func (er *ControlUnit) GetCB2Reg() func(cpu *Z80) {
	return er.getCB2Reg
}

// GetCB2Mem returns the control step that writes a CB-prefixed result back to memory.
func (er *ControlUnit) GetCB2Mem() func(cpu *Z80) {
	return er.getCB2Mem
}

// GetCBX1 returns the first indexed CB-prefix micro-op handler.
func (er *ControlUnit) GetCBX1() func(cpu *Z80) {
	return er.getCBX1
}

// GetCBX2 returns the control step for the indexed CB write-back phase.
func (er *ControlUnit) GetCBX2() func(cpu *Z80) {
	return er.getCBX2
}

// GetCBX3 returns the CBX3 execution handler for use with a Z80 CPU.
func (er *ControlUnit) GetCBX3() func(cpu *Z80) {
	return er.getCBX3
}

// GetCBX4 returns the CBX4 control step for continuing DD/FD CB instruction padding.
func (er *ControlUnit) GetCBX4() func(cpu *Z80) {
	return er.getCBX4
}

// GetInstOpIndexedCBPrefix returns the operation handler for DD/FD CB indexed-bit instruction prefixes.
func (er *ControlUnit) GetInstOpIndexedCBPrefix() func(cpu *Z80) {
	return er.getInstOpIndexedCBPrefix
}

// GetInstOpIndexWait1 returns the first wait-state handler for indexed instruction dispatch.
func (er *ControlUnit) GetInstOpIndexWait1() func(cpu *Z80) {
	return er.getInstOpIndexWait1
}

// GetInstOpIndexWait2 returns the micro-op handler for the second index-prefix wait state.
func (er *ControlUnit) GetInstOpIndexWait2() func(cpu *Z80) {
	return er.getInstOpIndexWait2
}

// GetInstOpIndexWait3 returns the third wait-state micro-operation for indexed instruction prefixes.
func (er *ControlUnit) GetInstOpIndexWait3() func(cpu *Z80) {
	return er.getInstOpIndexWait3
}

// GetInstOpLDHLbc returns the operation handler for the LD HL,(BC) instruction.
func (er *ControlUnit) GetInstOpLDHLbc() func(cpu *Z80) {
	return er.getInstOpLDHLbc
}

// GetInstOpLDHLde returns the instruction operation handler for LD HL, DE.
func (er *ControlUnit) GetInstOpLDHLde() func(cpu *Z80) {
	return er.getInstOpLDHLde
}

// GetInstOpLDHLhl returns the operation handler for the LDHLhl instruction.
func (er *ControlUnit) GetInstOpLDHLhl() func(cpu *Z80) {
	return er.getInstOpLDHLhl
}

// GetInstOpADCHL returns the instruction operation handler for ADC HL.
func (er *ControlUnit) GetInstOpADCHL() func(cpu *Z80) {
	return er.getInstOpADCHL
}

// GetInstOpSBC16 returns the SBC 16-bit instruction operation handler.
func (er *ControlUnit) GetInstOpSBC16() func(cpu *Z80) {
	return er.getInstOpSBC16
}

// GetInstOpLDI returns the instruction operation handler for the Z80 LDI instruction.
func (er *ControlUnit) GetInstOpLDI() func(cpu *Z80) {
	return er.getInstOpLDI
}

// GetInstOpLDD returns the operation handler for the Z80 LDD instruction.
func (er *ControlUnit) GetInstOpLDD() func(cpu *Z80) {
	return er.getInstOpLDD
}

// GetInstOpLDIR returns the instruction operation handler for the Z80 LDIR instruction.
func (er *ControlUnit) GetInstOpLDIR() func(cpu *Z80) {
	return er.getInstOpLDIR
}

// GetInstOpLDDR returns the cached operation handler for the Z80 LDDR instruction.
func (er *ControlUnit) GetInstOpLDDR() func(cpu *Z80) {
	return er.getInstOpLDDR
}

// GetInstOpCPI returns the callback used to determine instruction operation CPI for a CPU.
func (er *ControlUnit) GetInstOpCPI() func(cpu *Z80) {
	return er.getInstOpCPI
}

// GetInstOpCPD returns the CPD instruction operation handler.
func (er *ControlUnit) GetInstOpCPD() func(cpu *Z80) {
	return er.getInstOpCPD
}

// GetInstOpCPIR returns the operation handler for the Z80 CPIR instruction.
func (er *ControlUnit) GetInstOpCPIR() func(cpu *Z80) {
	return er.getInstOpCPIR
}

// GetInstOpCPDR returns the operation handler for the Z80 CPDR instruction.
func (er *ControlUnit) GetInstOpCPDR() func(cpu *Z80) {
	return er.getInstOpCPDR
}

// GetInstOpIND returns the instruction operation handler for IND operations.
func (er *ControlUnit) GetInstOpIND() func(cpu *Z80) {
	return er.getInstOpIND
}

// GetInstOpINIR returns the instruction operation handler for the Z80 INIR instruction.
func (er *ControlUnit) GetInstOpINIR() func(cpu *Z80) {
	return er.getInstOpINIR
}

// GetInstOpINDR returns the instruction operation handler for INDR.
func (er *ControlUnit) GetInstOpINDR() func(cpu *Z80) {
	return er.getInstOpINDR
}

// GetInstOpEDINI returns the cached instruction handler for the ED-prefixed INI operation.
func (er *ControlUnit) GetInstOpEDINI() func(cpu *Z80) {
	return er.getInstOpEDINI
}

// GetInstOpOUTI returns the operation handler for the Z80 OUTI instruction.
func (er *ControlUnit) GetInstOpOUTI() func(cpu *Z80) {
	return er.getInstOpOUTI
}

// GetInstOpOUTD returns the OUTD instruction operation handler.
func (er *ControlUnit) GetInstOpOUTD() func(cpu *Z80) {
	return er.getInstOpOUTD
}

// GetInstOpOTIR returns the operation handler for the Z80 OTIR instruction.
func (er *ControlUnit) GetInstOpOTIR() func(cpu *Z80) {
	return er.getInstOpOTIR
}

// GetInstOpOTDR returns the OTDR instruction operation handler for the control unit.
func (er *ControlUnit) GetInstOpOTDR() func(cpu *Z80) {
	return er.getInstOpOTDR
}

// buildAccessor initializes cached instruction and timing accessor closures to avoid getter allocations.
func (er *ControlUnit) buildAccessor() {
	er.getInstOpINI = er.opsBlock.InstOpINI
	er.getInstOpHalt = er.opsBase.InstOpHalt
	er.getInstOpNOP = er.opsBase.InstOpNOP
	er.getInstOpNOP1 = er.opsBase.InstOpNOP1
	er.getInstOpNOP2 = er.opsBase.InstOpNOP2
	er.getInstOpNMI = er.opsInterrupts.InstOpNMI
	er.getInstOpIRQ0 = er.opsInterrupts.InstOpIRQ0
	er.getInstOpIRQ1 = er.opsInterrupts.InstOpIRQ1
	er.getInstOpIRQ2 = er.opsInterrupts.InstOpIRQ2
	er.getInstOpJR = er.opsJump.InstOpJR
	er.getInstOpJRcc = er.opsJump.InstOpJRcc
	er.getInstOpJP = er.opsJump.InstOpJP
	er.getInstOpJPcc = er.opsJump.InstOpJPcc
	er.getInstOpCALL = er.opsJump.InstOpCALL
	er.getInstOpCALLcc = er.opsJump.InstOpCALLcc
	er.getInstOpRET = er.opsJump.InstOpRET
	er.getInstOpRETN = er.opsJump.InstOpRETN
	er.getInstOpRETcc = er.opsJump.InstOpRETcc
	er.getInstOpRETI = er.opsJump.InstOpRETI
	er.getInstOpRST = er.opsJump.InstOpRST
	er.getInstOpPUSH = er.opsStack.InstOpPUSH
	er.getInstOpPOP = er.opsStack.InstOpPOP
	er.getInstOpLDSPHL = er.opsLoad.InstOpLDSPHL
	er.getInstOpLDSPnn = er.opsLoad.InstOpLDSPnn
	er.getInstOpLDAI = er.opsED.InstOpLDAI
	er.getInstOpEXAF = er.opsExchange.InstOpEXAF
	er.getInstOpEXX = er.opsExchange.InstOpEXX
	er.getInstOpINC8Reg = er.opsSplit.InstOpINC8Reg
	er.getInstOpINC8HL = er.opsSplit.InstOpINC8HL
	er.getInstOpDEC8Reg = er.opsSplit.InstOpDEC8Reg
	er.getInstOpDEC8HL = er.opsSplit.InstOpDEC8HL
	er.getInstOpLD8ImmA = er.opsSplit.InstOpLD8ImmA
	er.getInstOpLD8ImmReg = er.opsSplit.InstOpLD8ImmReg
	er.getInstOpLD8RegReg = er.opsSplit.InstOpLD8RegReg
	er.getInstOpLD8ImmHL = er.opsSplit.InstOpLD8ImmHL
	er.getInstOpLD8HL = er.opsSplit.InstOpLD8HL
	er.getInstOpLD8RegHL = er.opsSplit.InstOpLD8RegHL
	er.getInstOpLDAHL = er.opsSplit.InstOpLDAHL
	er.getInstOpLDHLA = er.opsSplit.InstOpLDHLA
	er.getInstOpLDAIX = er.opsSplit.InstOpLDAIX
	er.getInstOpLDHLAIX = er.opsSplit.InstOpLDHLAIX
	er.getInstOpLDnnHL = er.opsSplit.InstOpLDnnHL
	er.getInstOpLDHLnn = er.opsSplit.InstOpLDHLnn
	er.getInstOpLDnnA2 = er.opsSplit.InstOpLDnnA2
	er.getInstOpLDAIX2 = er.opsSplit.InstOpLDAIX2
	er.getInstOpLDAHLD = er.opsSplit.InstOpLDnnA
	er.getInstOpADDHL = er.opsArithmetics.InstOpADDHL
	er.getInstOpNEG = er.opsED.InstOpNEG
	er.getInstOpRRD = er.opsED.InstOpRRD
	er.getInstOpRLDE = er.opsED.InstOpRLDE
	er.getInstOpEDLDnnrr = er.opsED.InstOpEDLDnnrr
	er.getInstOpEDLDrrnn = er.opsED.InstOpEDLDrrnn
	er.getInstOpLDIAR = er.opsED.InstOpLDIAR
	er.getInstOpIN = er.opsED.InstOpIN
	er.getInstOpOUT = er.opsED.InstOpOUT
	er.getInstOpOUTn = er.opsMisc.InstOpOUTn
	er.getInstOpINn = er.opsMisc.InstOpINn
	er.getInstOpIM0 = er.opsED.InstOpIM0
	er.getInstOpIM1 = er.opsED.InstOpIM1
	er.getInstOpIM2 = er.opsED.InstOpIM2
	er.getInstOpDJNZ = er.opsJump.InstOpDJNZ
	er.getInstOpCBPrefix = er.opsCB.InstOpCBPrefix
	er.getInstOpEDPrefix = er.opsBase.InstOpEDPrefix
	er.getInstOpIXPrefix = er.opsBase.InstOpIXPrefix
	er.getInstOpFDPrefix = er.opsBase.InstOpFDPrefix
	er.getInstOpDI = er.opsMisc.InstOpDI
	er.getInstOpEI = er.opsMisc.InstOpEI
	er.getInstOpDAA = er.opsShift.InstOpDAA
	er.getInstOpDEC16 = er.opsArithmetics.InstOpDEC16
	er.getInstOpEXDEHL = er.opsExchange.InstOpEXDEHL
	er.getInstOpEXSPHL = er.opsExchange.InstOpEXSPHL
	er.getInstOpINC16 = er.opsArithmetics.InstOpINC16
	er.getInstOpJPHL = er.opsJump.InstOpJPHL
	er.getInstOpSCF = er.opsShift.InstOpSCF
	er.getInstOpCPL = er.opsShift.InstOpCPL
	er.getInstOpCCF = er.opsShift.InstOpCCF
	er.getInstOpAddA = er.opsALU.InstOpAddA
	er.getInstOpAdcA = er.opsALU.InstOpAdcA
	er.getInstOpSubA = er.opsALU.InstOpSubA
	er.getInstOpSbcA = er.opsALU.InstOpSbcA
	er.getInstOpAndA = er.opsALU.InstOpAndA
	er.getInstOpXorA = er.opsALU.InstOpXorA
	er.getInstOpOrA = er.opsALU.InstOpOrA
	er.getInstOpCpA = er.opsALU.InstOpCpA
	er.getInstOpRLCA = er.opsShift.InstOpRLCA
	er.getInstOpRRCA = er.opsShift.InstOpRRCA
	er.getInstOpRLA = er.opsShift.InstOpRLA
	er.getInstOpRRA = er.opsShift.InstOpRRA
	er.getCB1 = er.opsCB.CB1
	er.getCB2Reg = er.opsCB.CB2Reg
	er.getCB2Mem = er.opsCB.CB2Mem
	er.getCBX1 = er.opsCBX.CBX1
	er.getCBX2 = er.opsCBX.CBX2
	er.getCBX3 = er.opsCBX.CBX3
	er.getCBX4 = er.opsCBX.CBX4
	er.getInstOpIndexedCBPrefix = er.opsCBX.InstOpIndexedCBPrefix
	er.getInstOpIndexWait1 = er.opsBase.InstOpIndexWait1
	er.getInstOpIndexWait2 = er.opsBase.InstOpIndexWait2
	er.getInstOpIndexWait3 = er.opsBase.InstOpIndexWait3
	er.getInstOpLDHLbc = er.opsSplit.InstOpLDHLbc
	er.getInstOpLDHLde = er.opsSplit.InstOpLDHLde
	er.getInstOpLDHLhl = er.opsSplit.InstOpLDHLhl
	er.getInstOpADCHL = er.opsArithmetics.InstOpADCHL
	er.getInstOpSBC16 = er.opsArithmetics.InstOpSBC16
	er.getInstOpLDI = er.opsBlock.InstOpLDI
	er.getInstOpLDD = er.opsBlock.InstOpLDD
	er.getInstOpLDIR = er.opsBlock.InstOpLDIR
	er.getInstOpLDDR = er.opsBlock.InstOpLDDR
	er.getInstOpCPI = er.opsBlock.InstOpCPI
	er.getInstOpCPD = er.opsBlock.InstOpCPD
	er.getInstOpCPIR = er.opsBlock.InstOpCPIR
	er.getInstOpCPDR = er.opsBlock.InstOpCPDR
	er.getInstOpIND = er.opsBlock.InstOpIND
	er.getInstOpINIR = er.opsBlock.InstOpINIR
	er.getInstOpINDR = er.opsBlock.InstOpINDR
	er.getInstOpEDINI = er.opsBlock.InstOpEDINI
	er.getInstOpOUTI = er.opsBlock.InstOpOUTI
	er.getInstOpOUTD = er.opsBlock.InstOpOUTD
	er.getInstOpOTIR = er.opsBlock.InstOpOTIR
	er.getInstOpOTDR = er.opsBlock.InstOpOTDR

	er.getMasterChain0 = er.MasterChain0
	er.getMasterChain1 = er.MasterChain1
	er.getMasterChain2 = er.MasterChain2
	er.getMasterChain3 = er.MasterChain3
	er.getMasterChain4 = er.MasterChain4
	er.getMasterChain5 = er.MasterChain5
	er.getMasterChain6 = er.MasterChain6
	er.getMasterChain7 = er.MasterChain7
	er.getMasterChain8 = er.MasterChain8
	er.getMasterChain9 = er.MasterChain9
	er.getMasterChain10 = er.MasterChain10
	er.getMasterChain11 = er.MasterChain11
	er.getMasterChain12 = er.MasterChain12
	er.getMasterChain13 = er.MasterChain13
	er.getMasterChain14 = er.MasterChain14
	er.getMasterChain15 = er.MasterChain15
	er.getMasterChain16 = er.MasterChain16
	er.getMasterChain17 = er.MasterChain17
	er.getMasterChain18 = er.MasterChain18
	er.getMasterChain19 = er.MasterChain19
	er.getMasterChain20 = er.MasterChain20
	er.getMasterChain21 = er.MasterChain21
	er.getMasterChain22 = er.MasterChain22
	er.getMasterChain23 = er.MasterChain23
	er.getMasterChain24 = er.MasterChain24
	er.getMasterChain25 = er.MasterChain25
	er.getMasterChain26 = er.MasterChain26
	er.getMasterChain27 = er.MasterChain27
	er.getMasterChain28 = er.MasterChain28
	er.getMasterChain29 = er.MasterChain29
}
