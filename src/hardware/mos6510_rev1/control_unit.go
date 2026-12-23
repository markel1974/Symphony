package mos6510_rev1

import (
	"reflect"

	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// ControlUnit is the catalog of the micro-ops of the 6510 instruction set (inst_*.go)
// and of the opcode tables; it also maps each micro-op to a name for introspection.
type ControlUnit struct {
	*component.BaseComponent
	opContainer        map[reflect.Value]string
	opReverseContainer map[string]reflect.Value
	base               *OpBase
	arithmetic         *OpArithmetic
	branch             *OpBranch
	flag               *OpFlag
	irq                *OpIrq
	nmi                *OpNmi
	load               *OpLoad
	stack              *OpStack
	transfer           *OpTransfer
	undocumented       *OpUndocumented
}

// NewControlUnit creates the control unit, registers its reflection and the names of
// all the micro-ops.
func NewControlUnit(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *ControlUnit {
	er := &ControlUnit{
		BaseComponent:      component.NewBaseComponent(),
		opContainer:        make(map[reflect.Value]string),
		opReverseContainer: make(map[string]reflect.Value),
	}
	er.base = NewOpBase(er)
	er.arithmetic = NewOpArithmetic(er)
	er.branch = NewOpBranch(er)
	er.flag = NewOpFlag(er)
	er.irq = NewOpIrq(er)
	er.nmi = NewOpNmi(er)
	er.load = NewOpLoad(er)
	er.stack = NewOpStack(er)
	er.transfer = NewOpTransfer(er)
	er.undocumented = NewOpUndocumented(er)

	er.addOpId(er.base.InstOpINI, "instOpINI")
	er.addOpId(er.base.InstOpHalt, "instOpHalt")
	er.addOpId(er.stack.InstOpPHA, "instOpPHA")
	er.addOpId(er.stack.InstOpPHA1, "instOpPHA1")
	er.addOpId(er.stack.InstOpPLA, "instOpPLA")
	er.addOpId(er.stack.InstOpPLA1, "instOpPLA1")
	er.addOpId(er.stack.InstOpPLA2, "instOpPLA2")
	er.addOpId(er.stack.InstOpPHP, "instOpPHP")
	er.addOpId(er.stack.InstOpPHP1, "instOpPHP1")
	er.addOpId(er.stack.InstOpPLP, "instOpPLP")
	er.addOpId(er.stack.InstOpPLP1, "instOpPLP1")
	er.addOpId(er.stack.InstOpPLP2, "instOpPLP2")
	er.addOpId(er.nmi.InstOpNMI, "instOpNMI")
	//er.addOpId(er.nmi.InstOpNMI1, "instOpNMI1")
	//er.addOpId(er.nmi.InstOpNMI2, "instOpNMI2")
	//er.addOpId(er.nmi.InstOpNMI3, "instOpNMI3")
	//er.addOpId(er.nmi.InstOpNMI4, "instOpNMI4")
	//er.addOpId(er.nmi.InstOpNMI5, "instOpNMI5")
	//er.addOpId(er.nmi.InstOpNMI6, "instOpNMI6")
	er.addOpId(er.base.InstOpRESET, "instOpRESET")
	//er.addOpId(er.base.InstOpRESET1, "instOpRESET1")
	//er.addOpId(er.base.InstOpRESET2, "instOpRESET2")
	//er.addOpId(er.base.InstOpRESET3, "instOpRESET3")
	//er.addOpId(er.base.InstOpRESET4, "instOpRESET4")
	//er.addOpId(er.base.InstOpRESET5, "instOpRESET5")
	//er.addOpId(er.base.InstOpRESET6, "instOpRESET6")
	er.addOpId(er.load.InstApZER, "instApZER")
	er.addOpId(er.load.InstApZERx, "instApZERx")
	er.addOpId(er.load.InstApZERx1, "instApZERx1")
	er.addOpId(er.load.InstApZERy, "instApZERy")
	er.addOpId(er.load.InstApZERy1, "instApZERy1")
	er.addOpId(er.load.InstApABS, "instApABS")
	er.addOpId(er.load.InstApABS1, "instApABS1")
	er.addOpId(er.load.InstApABSx, "instApABSx")
	er.addOpId(er.load.InstApABSx1, "instApABSx1")
	er.addOpId(er.load.InstApABSx2, "instApABSx2")
	er.addOpId(er.load.InstApABSx3, "instApABSx3")
	er.addOpId(er.load.InstApABSy, "instApABSy")
	er.addOpId(er.load.InstApABSy1, "instApABSy1")
	er.addOpId(er.load.InstApABSy2, "instApABSy2")
	er.addOpId(er.load.InstApABSy3, "instApABSy3")
	er.addOpId(er.load.InstApINDx, "instApINDx")
	er.addOpId(er.load.InstApINDx1, "instApINDx1")
	er.addOpId(er.load.InstApINDx2, "instApINDx2")
	er.addOpId(er.load.InstApINDx3, "instApINDx3")
	er.addOpId(er.load.InstApINDy, "instApINDy")
	er.addOpId(er.load.InstApINDy1, "instApINDy1")
	er.addOpId(er.load.InstApINDy2, "instApINDy2")
	er.addOpId(er.load.InstApINDy3, "instApINDy3")
	er.addOpId(er.load.InstApINDy4, "instApINDy4")
	er.addOpId(er.load.InstAeABSx, "instAeABSx")
	er.addOpId(er.load.InstAeABSx1, "instAeABSx1")
	er.addOpId(er.load.InstAeABSx2, "instAeABSx2")
	er.addOpId(er.load.InstAeABSy, "instAeABSy")
	er.addOpId(er.load.InstAeABSy1, "instAeABSy1")
	er.addOpId(er.load.InstAeABSy2, "instAeABSy2")
	er.addOpId(er.load.InstAeINDy, "instAeINDy")
	er.addOpId(er.load.InstAeINDy1, "instAeINDy1")
	er.addOpId(er.load.InstAeINDy2, "instAeINDy2")
	er.addOpId(er.load.InstAeINDy3, "instAeINDy3")
	er.addOpId(er.load.InstMpZER, "instMpZER")
	er.addOpId(er.load.InstMpZERx, "instMpZERx")
	er.addOpId(er.load.InstMpZERx1, "instMpZERx1")
	er.addOpId(er.load.InstMpABS, "instMpABS")
	er.addOpId(er.load.InstMpABS1, "instMpABS1")
	er.addOpId(er.load.InstMpABSx, "instMpABSx")
	er.addOpId(er.load.InstMpABSx1, "instMpABSx1")
	er.addOpId(er.load.InstMpABSx2, "instMpABSx2")
	er.addOpId(er.load.InstMpABSx3, "instMpABSx3")
	er.addOpId(er.load.InstMpABSy, "instMpABSy")
	er.addOpId(er.load.InstMpABSy1, "instMpABSy1")
	er.addOpId(er.load.InstMpABSy2, "instMpABSy2")
	er.addOpId(er.load.InstMpABSy3, "instMpABSy3")
	er.addOpId(er.load.InstMpINDx, "instMpINDx")
	er.addOpId(er.load.InstMpINDx1, "instMpINDx1")
	er.addOpId(er.load.InstMpINDx2, "instMpINDx2")
	er.addOpId(er.load.InstMpINDx3, "instMpINDx3")
	er.addOpId(er.load.InstMpINDy, "instMpINDy")
	er.addOpId(er.load.InstMpINDy1, "instMpINDy1")
	er.addOpId(er.load.InstMpINDy2, "instMpINDy2")
	er.addOpId(er.load.InstMpINDy3, "instMpINDy3")
	er.addOpId(er.load.InstMpINDy4, "instMpINDy4")
	er.addOpId(er.load.InstOpRMW, "instOpRMW")
	er.addOpId(er.load.InstOpRMW1, "instOpRMW1")
	er.addOpId(er.load.InstOpLDA, "instOpLDA")
	er.addOpId(er.load.InstOiLDA, "instOiLDA")
	er.addOpId(er.load.InstOpLDX, "instOpLDX")
	er.addOpId(er.load.InstOiLDX, "instOiLDX")
	er.addOpId(er.load.InstOpLDY, "instOpLDY")
	er.addOpId(er.load.InstOiLDY, "instOiLDY")
	er.addOpId(er.load.InstOpSTA, "instOpSTA")
	er.addOpId(er.load.InstOpSTX, "instOpSTX")
	er.addOpId(er.load.InstOpSTY, "instOpSTY")
	er.addOpId(er.irq.InstOpIRQ, "instOpIRQ")
	//er.addOpId(er.irq.InstOpIRQ1, "instOpIRQ1")
	//er.addOpId(er.irq.InstOpIRQ2, "instOpIRQ2")
	//er.addOpId(er.irq.InstOpIRQ3, "instOpIRQ3")
	//er.addOpId(er.irq.InstOpIRQ4, "instOpIRQ4")
	//er.addOpId(er.irq.InstOpIRQ5, "instOpIRQ5")
	//er.addOpId(er.irq.InstOpIRQ6, "instOpIRQ6")
	er.addOpId(er.undocumented.InstOiNOP, "instOiNOP")
	er.addOpId(er.undocumented.InstOaNOP, "instOaNOP")
	er.addOpId(er.undocumented.InstOpLAX, "instOpLAX")
	er.addOpId(er.undocumented.InstOpSAX, "instOpSAX")
	er.addOpId(er.undocumented.InstOpSLO, "instOpSLO")
	er.addOpId(er.undocumented.InstOpRLA, "instOpRLA")
	er.addOpId(er.undocumented.InstOpSRE, "instOpSRE")
	er.addOpId(er.undocumented.InstOpRRA, "instOpRRA")
	er.addOpId(er.undocumented.InstOpDCP, "instOpDCP")
	er.addOpId(er.undocumented.InstOpISB, "instOpISB")
	er.addOpId(er.undocumented.InstOiANC, "instOiANC")
	er.addOpId(er.undocumented.InstOiASR, "instOiASR")
	er.addOpId(er.undocumented.InstOiARR, "instOiARR")
	er.addOpId(er.undocumented.InstOiANE, "instOiANE")
	er.addOpId(er.undocumented.InstOiLXA, "instOiLXA")
	er.addOpId(er.undocumented.InstOiSBX, "instOiSBX")
	er.addOpId(er.undocumented.InstOpLAS, "instOpLAS")
	er.addOpId(er.undocumented.InstOpSHS, "instOpSHS")
	er.addOpId(er.undocumented.InstOpSHY, "instOpSHY")
	er.addOpId(er.undocumented.InstOpSHX, "instOpSHX")
	er.addOpId(er.undocumented.InstOpSHA, "instOpSHA")
	er.addOpId(er.undocumented.InstOpJAM, "instOpJAM")
	//er.addOpId(er.undocumented.InstOpJAM1, "instOpJAM1")
	//er.addOpId(er.undocumented.InstOpJAM2, "instOpJAM2")
	//er.addOpId(er.undocumented.InstOpJAM3, "instOpJAM3")
	//er.addOpId(er.undocumented.InstOpJAM4, "instOpJAM4")
	er.addOpId(er.transfer.InstOpTAX, "instOpTAX")
	er.addOpId(er.transfer.InstOpTXA, "instOpTXA")
	er.addOpId(er.transfer.InstOpTAY, "instOpTAY")
	er.addOpId(er.transfer.InstOpTYA, "instOpTYA")
	er.addOpId(er.transfer.InstOpTSX, "instOpTSX")
	er.addOpId(er.transfer.InstOpTXS, "instOpTXS")
	er.addOpId(er.flag.InstOpSEC, "instOpSEC")
	er.addOpId(er.flag.InstOpCLC, "instOpCLC")
	er.addOpId(er.flag.InstOpSED, "instOpSED")
	er.addOpId(er.flag.InstOpCLD, "instOpCLD")
	er.addOpId(er.flag.InstOpSEI, "instOpSEI")
	er.addOpId(er.flag.InstOpCLI, "instOpCLI")
	er.addOpId(er.flag.InstOpCLV, "instOpCLV")
	er.addOpId(er.flag.InstOpNOP, "instOpNOP")
	er.addOpId(er.arithmetic.InstOpADC, "instOpADC")
	er.addOpId(er.arithmetic.InstOiADC, "instOiADC")
	er.addOpId(er.arithmetic.InstOpSBC, "instOpSBC")
	er.addOpId(er.arithmetic.InstOiSBC, "instOiSBC")
	er.addOpId(er.arithmetic.InstOpINX, "instOpINX")
	er.addOpId(er.arithmetic.InstOpDEX, "instOpDEX")
	er.addOpId(er.arithmetic.InstOpINY, "instOpINY")
	er.addOpId(er.arithmetic.InstOpDEY, "instOpDEY")
	er.addOpId(er.arithmetic.InstOpINC, "instOpINC")
	er.addOpId(er.arithmetic.InstOpDEC, "instOpDEC")
	er.addOpId(er.arithmetic.InstOpAND, "instOpAND")
	er.addOpId(er.arithmetic.InstOiAND, "instOiAND")
	er.addOpId(er.arithmetic.InstOpORA, "instOpORA")
	er.addOpId(er.arithmetic.InstOiOPA, "instOiOPA")
	er.addOpId(er.arithmetic.InstOpEOR, "instOpEOR")
	er.addOpId(er.arithmetic.InstOiEOR, "instOiEOR")
	er.addOpId(er.arithmetic.InstOpCMP, "instOpCMP")
	er.addOpId(er.arithmetic.InstOiCMP, "instOiCMP")
	er.addOpId(er.arithmetic.InstOpCPX, "instOpCPX")
	er.addOpId(er.arithmetic.InstOiCPX, "instOiCPX")
	er.addOpId(er.arithmetic.InstOpCPY, "instOpCPY")
	er.addOpId(er.arithmetic.InstOiCPY, "instOiCPY")
	er.addOpId(er.arithmetic.InstOpBIT, "instOpBIT")
	er.addOpId(er.arithmetic.InstOpASL, "instOpASL")
	er.addOpId(er.arithmetic.InstOaASL, "instOaASL")
	er.addOpId(er.arithmetic.InstOpLSR, "instOpLSR")
	er.addOpId(er.arithmetic.InstOaLSR, "instOaLSR")
	er.addOpId(er.arithmetic.InstOpROL, "instOpROL")
	er.addOpId(er.arithmetic.InstOaROL, "instOaROL")
	er.addOpId(er.arithmetic.InstOpROR, "instOpROR")
	er.addOpId(er.arithmetic.InstOaROR, "instOaROR")
	er.addOpId(er.branch.InstOpJMP, "instOpJMP")
	//er.addOpId(er.branch.InstOpJMP1, "instOpJMP1")
	er.addOpId(er.branch.InstOiJMP, "instOiJMP")
	//er.addOpId(er.branch.InstOiJMP1, "instOiJMP1")
	er.addOpId(er.branch.InstOpJSR, "instOpJSR")
	//er.addOpId(er.branch.InstOpJSR1, "instOpJSR1")
	//er.addOpId(er.branch.InstOpJSR2, "instOpJSR2")
	//er.addOpId(er.branch.InstOpJSR3, "instOpJSR3")
	//er.addOpId(er.branch.InstOpJSR4, "instOpJSR4")
	er.addOpId(er.branch.InstOpRTS, "instOpRTS")
	//er.addOpId(er.branch.InstOpRTS1, "instOpRTS1")
	//er.addOpId(er.branch.InstOpRTS2, "instOpRTS2")
	//er.addOpId(er.branch.InstOpRTS3, "instOpRTS3")
	//er.addOpId(er.branch.InstOpRTS4, "instOpRTS4")
	er.addOpId(er.branch.InstOpRTI, "instOpRTI")
	//er.addOpId(er.branch.InstOpRTI1, "instOpRTI1")
	//er.addOpId(er.branch.InstOpRTI2, "instOpRTI2")
	//er.addOpId(er.branch.InstOpRTI3, "instOpRTI3")
	//er.addOpId(er.branch.InstOpRTI4, "instOpRTI4")
	er.addOpId(er.branch.InstOpBRK, "instOpBRK")
	//er.addOpId(er.branch.InstOpBRK1, "instOpBRK1")
	//er.addOpId(er.branch.InstOpBRK2, "instOpBRK2")
	//er.addOpId(er.branch.InstOpBRK3, "instOpBRK3")
	//er.addOpId(er.branch.InstOpBRK4, "instOpBRK4")
	//er.addOpId(er.branch.InstOpBRK5, "instOpBRK5")
	er.addOpId(er.branch.InstOpBCS, "instOpBCS")
	er.addOpId(er.branch.InstOpBCC, "instOpBCC")
	er.addOpId(er.branch.InstOpBEQ, "instOpBEQ")
	er.addOpId(er.branch.InstOpBNE, "instOpBNE")
	er.addOpId(er.branch.InstOpBVS, "instOpBVS")
	er.addOpId(er.branch.InstOpBVC, "instOpBVC")
	er.addOpId(er.branch.InstOpBMI, "instOpBMI")
	er.addOpId(er.branch.InstOpBPL, "instOpBPL")
	er.addOpId(er.branch.InstOpBRAnp, "instOpBRAnp")
	er.addOpId(er.branch.InstOpBRAbp, "instOpBRAbp")
	//er.addOpId(er.branch.InstOpBRAbp1, "instOpBRAbp1")
	er.addOpId(er.branch.InstOpBRAfp, "instOpBRAfp")
	//er.addOpId(er.branch.InstOpBRAfp1, "instOpBRAfp1")

	er.BaseComponent.Register(factory, parent, "control", instance, er, references.IdInternalComponent(label, instance, "ControlUnit"))

	return er
}

// Setup has nothing to prepare.
func (er *ControlUnit) Setup() error {
	return nil
}

// Connect has nothing to connect.
func (er *ControlUnit) Connect() error {
	return nil
}

// EmulationRequired reports false: the control unit is not clocked.
func (er *ControlUnit) EmulationRequired() bool {
	return false
}

// Emulate does nothing: the micro-ops are executed by the CPU.
func (er *ControlUnit) Emulate() {
}

// Internal reports true: the control unit is an internal part of the CPU.
func (er *ControlUnit) Internal() bool {
	return true
}

// Reset does nothing: the control unit has no state.
func (er *ControlUnit) Reset() {
}

// GetInstOpINI returns the opcode fetch micro-op (T1 of every instruction).
func (er *ControlUnit) GetInstOpINI() func(cpu *CPU) {
	return er.base.InstOpINI
}

// GetInstOpHalt returns the micro-op of the CPU halted by RDY low.
func (er *ControlUnit) GetInstOpHalt() func(cpu *CPU) {
	return er.base.InstOpHalt
}

// GetInstOpNMI returns the first micro-op of the NMI sequence.
func (er *ControlUnit) GetInstOpNMI() func(cpu *CPU) {
	return er.nmi.InstOpNMI
}

func (er *ControlUnit) GetInstOpNMIResetVector() func(cpu *CPU) {
	return er.nmi.InstOpNMIResetVector
}

// GetInstOpIRQ returns the first micro-op of the IRQ sequence.
func (er *ControlUnit) GetInstOpIRQ() func(cpu *CPU) {
	return er.irq.InstOpIRQ
}

// GetInstOpRESET returns the first micro-op of the RESET sequence.
func (er *ControlUnit) GetInstOpRESET() func(cpu *CPU) {
	return er.base.InstOpRESET
}

// GetInstOpBRAbp returns the taken-branch continuation for a backward page crossing.
func (er *ControlUnit) GetInstOpBRAbp() func(cpu *CPU) {
	return er.branch.InstOpBRAbp
}

// GetInstOpBRAfp returns the taken-branch continuation for a forward page crossing.
func (er *ControlUnit) GetInstOpBRAfp() func(cpu *CPU) {
	return er.branch.InstOpBRAfp
}

// GetInstOpBRAnp returns the taken-branch continuation without page crossing.
func (er *ControlUnit) GetInstOpBRAnp() func(cpu *CPU) {
	return er.branch.InstOpBRAnp
}

// CreateModeTable returns the 256 micro-ops entered after the opcode fetch: the first
// step of the addressing mode, or the operation itself for implied/immediate opcodes.
func (er *ControlUnit) CreateModeTable() []func(*CPU) {
	bra := er.branch
	loa := er.load
	ari := er.arithmetic
	fla := er.flag
	sta := er.stack
	tra := er.transfer
	und := er.undocumented
	modeTable := []func(*CPU){
		bra.InstOpBRK, loa.InstApINDx, und.InstOpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 00
		sta.InstOpPHP, ari.InstOiOPA, ari.InstOaASL, und.InstOiANC, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBPL, loa.InstAeINDy, und.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 10
		fla.InstOpCLC, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		bra.InstOpJSR, loa.InstApINDx, und.InstOpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 20
		sta.InstOpPLP, ari.InstOiAND, ari.InstOaROL, und.InstOiANC, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBMI, loa.InstAeINDy, und.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 30
		fla.InstOpSEC, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		bra.InstOpRTI, loa.InstApINDx, und.InstOpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 40
		sta.InstOpPHA, ari.InstOiEOR, ari.InstOaLSR, und.InstOiASR, bra.InstOpJMP, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBVC, loa.InstAeINDy, und.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 50
		fla.InstOpCLI, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		bra.InstOpRTS, loa.InstApINDx, und.InstOpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 60
		sta.InstOpPLA, ari.InstOiADC, ari.InstOaROR, und.InstOiARR, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBVS, loa.InstAeINDy, und.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 70
		fla.InstOpSEI, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		und.InstOiNOP, loa.InstApINDx, und.InstOiNOP, loa.InstApINDx, loa.InstApZER, loa.InstApZER, loa.InstApZER, loa.InstApZER, // 80
		ari.InstOpDEY, und.InstOiNOP, tra.InstOpTXA, und.InstOiANE, loa.InstApABS, loa.InstApABS, loa.InstApABS, loa.InstApABS,
		bra.InstOpBCC, loa.InstApINDy, und.InstOpJAM, loa.InstApINDy, loa.InstApZERx, loa.InstApZERx, loa.InstApZERy, loa.InstApZERy, // 90
		tra.InstOpTYA, loa.InstApABSy, tra.InstOpTXS, loa.InstApABSy, loa.InstApABSx, loa.InstApABSx, loa.InstApABSy, loa.InstApABSy,
		loa.InstOiLDY, loa.InstApINDx, loa.InstOiLDX, loa.InstApINDx, loa.InstApZER, loa.InstApZER, loa.InstApZER, loa.InstApZER, // a0
		tra.InstOpTAY, loa.InstOiLDA, tra.InstOpTAX, und.InstOiLXA, loa.InstApABS, loa.InstApABS, loa.InstApABS, loa.InstApABS,
		bra.InstOpBCS, loa.InstAeINDy, und.InstOpJAM, loa.InstAeINDy, loa.InstApZERx, loa.InstApZERx, loa.InstApZERy, loa.InstApZERy, // b0
		fla.InstOpCLV, loa.InstAeABSy, tra.InstOpTSX, loa.InstAeABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstAeABSy, loa.InstAeABSy,
		ari.InstOiCPY, loa.InstApINDx, und.InstOiNOP, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // c0
		ari.InstOpINY, ari.InstOiCMP, ari.InstOpDEX, und.InstOiSBX, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBNE, loa.InstAeINDy, und.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // d0
		fla.InstOpCLD, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		ari.InstOiCPX, loa.InstApINDx, und.InstOiNOP, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // e0
		ari.InstOpINX, ari.InstOiSBC, fla.InstOpNOP, ari.InstOiSBC, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBEQ, loa.InstAeINDy, und.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // f0
		fla.InstOpSED, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
	}
	return modeTable
}

// CreateOpTable returns the 256 operation micro-ops, entered by the addressing mode once
// the effective address is ready. Opcodes completed by their mode-table micro-op
// (implied, immediate, branches, JAM) never reach this table.
func (er *ControlUnit) CreateOpTable() []func(cpu *CPU) {
	bra := er.branch
	loa := er.load
	ari := er.arithmetic
	und := er.undocumented
	opTable := []func(*CPU){
		und.InstOpJAM, ari.InstOpORA, und.InstOpJAM, und.InstOpSLO, und.InstOaNOP, ari.InstOpORA, ari.InstOpASL, und.InstOpSLO, // 00
		und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, und.InstOaNOP, ari.InstOpORA, ari.InstOpASL, und.InstOpSLO,
		und.InstOpJAM, ari.InstOpORA, und.InstOpJAM, und.InstOpSLO, und.InstOaNOP, ari.InstOpORA, ari.InstOpASL, und.InstOpSLO, // 10
		und.InstOpJAM, ari.InstOpORA, und.InstOpJAM, und.InstOpSLO, und.InstOaNOP, ari.InstOpORA, ari.InstOpASL, und.InstOpSLO,
		und.InstOpJAM, ari.InstOpAND, und.InstOpJAM, und.InstOpRLA, ari.InstOpBIT, ari.InstOpAND, ari.InstOpROL, und.InstOpRLA, // 20
		und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, ari.InstOpBIT, ari.InstOpAND, ari.InstOpROL, und.InstOpRLA,
		und.InstOpJAM, ari.InstOpAND, und.InstOpJAM, und.InstOpRLA, und.InstOaNOP, ari.InstOpAND, ari.InstOpROL, und.InstOpRLA, // 30
		und.InstOpJAM, ari.InstOpAND, und.InstOpJAM, und.InstOpRLA, und.InstOaNOP, ari.InstOpAND, ari.InstOpROL, und.InstOpRLA,
		und.InstOpJAM, ari.InstOpEOR, und.InstOpJAM, und.InstOpSRE, und.InstOaNOP, ari.InstOpEOR, ari.InstOpLSR, und.InstOpSRE, // 40
		und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, ari.InstOpEOR, ari.InstOpLSR, und.InstOpSRE,
		und.InstOpJAM, ari.InstOpEOR, und.InstOpJAM, und.InstOpSRE, und.InstOaNOP, ari.InstOpEOR, ari.InstOpLSR, und.InstOpSRE, // 50
		und.InstOpJAM, ari.InstOpEOR, und.InstOpJAM, und.InstOpSRE, und.InstOaNOP, ari.InstOpEOR, ari.InstOpLSR, und.InstOpSRE,
		und.InstOpJAM, ari.InstOpADC, und.InstOpJAM, und.InstOpRRA, und.InstOaNOP, ari.InstOpADC, ari.InstOpROR, und.InstOpRRA, // 60
		und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, bra.InstOiJMP, ari.InstOpADC, ari.InstOpROR, und.InstOpRRA,
		und.InstOpJAM, ari.InstOpADC, und.InstOpJAM, und.InstOpRRA, und.InstOaNOP, ari.InstOpADC, ari.InstOpROR, und.InstOpRRA, // 70
		und.InstOpJAM, ari.InstOpADC, und.InstOpJAM, und.InstOpRRA, und.InstOaNOP, ari.InstOpADC, ari.InstOpROR, und.InstOpRRA,
		und.InstOpJAM, loa.InstOpSTA, und.InstOpJAM, und.InstOpSAX, loa.InstOpSTY, loa.InstOpSTA, loa.InstOpSTX, und.InstOpSAX, // 80
		und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, loa.InstOpSTY, loa.InstOpSTA, loa.InstOpSTX, und.InstOpSAX,
		und.InstOpJAM, loa.InstOpSTA, und.InstOpJAM, und.InstOpSHA, loa.InstOpSTY, loa.InstOpSTA, loa.InstOpSTX, und.InstOpSAX, // 90
		und.InstOpJAM, loa.InstOpSTA, und.InstOpJAM, und.InstOpSHS, und.InstOpSHY, loa.InstOpSTA, und.InstOpSHX, und.InstOpSHA,
		und.InstOpJAM, loa.InstOpLDA, und.InstOpJAM, und.InstOpLAX, loa.InstOpLDY, loa.InstOpLDA, loa.InstOpLDX, und.InstOpLAX, // a0
		und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, loa.InstOpLDY, loa.InstOpLDA, loa.InstOpLDX, und.InstOpLAX,
		und.InstOpJAM, loa.InstOpLDA, und.InstOpJAM, und.InstOpLAX, loa.InstOpLDY, loa.InstOpLDA, loa.InstOpLDX, und.InstOpLAX, // b0
		und.InstOpJAM, loa.InstOpLDA, und.InstOpJAM, und.InstOpLAS, loa.InstOpLDY, loa.InstOpLDA, loa.InstOpLDX, und.InstOpLAX,
		und.InstOpJAM, ari.InstOpCMP, und.InstOpJAM, und.InstOpDCP, ari.InstOpCPY, ari.InstOpCMP, ari.InstOpDEC, und.InstOpDCP, // c0
		und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, ari.InstOpCPY, ari.InstOpCMP, ari.InstOpDEC, und.InstOpDCP,
		und.InstOpJAM, ari.InstOpCMP, und.InstOpJAM, und.InstOpDCP, und.InstOaNOP, ari.InstOpCMP, ari.InstOpDEC, und.InstOpDCP, // d0
		und.InstOpJAM, ari.InstOpCMP, und.InstOpJAM, und.InstOpDCP, und.InstOaNOP, ari.InstOpCMP, ari.InstOpDEC, und.InstOpDCP,
		und.InstOpJAM, ari.InstOpSBC, und.InstOpJAM, und.InstOpISB, ari.InstOpCPX, ari.InstOpSBC, ari.InstOpINC, und.InstOpISB, // e0
		und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, und.InstOpJAM, ari.InstOpCPX, ari.InstOpSBC, ari.InstOpINC, und.InstOpISB,
		und.InstOpJAM, ari.InstOpSBC, und.InstOpJAM, und.InstOpISB, und.InstOaNOP, ari.InstOpSBC, ari.InstOpINC, und.InstOpISB, // f0
		und.InstOpJAM, ari.InstOpSBC, und.InstOpJAM, und.InstOpISB, und.InstOaNOP, ari.InstOpSBC, ari.InstOpINC, und.InstOpISB,
	}
	return opTable
}

// addOpId registers the name of a micro-op.
func (er *ControlUnit) addOpId(v func(cpu *CPU), id string) {
	r := reflect.ValueOf(v)
	er.opContainer[r] = id
	er.opReverseContainer[id] = r
}

// GetOpId returns the name of a micro-op.
func (er *ControlUnit) GetOpId(v func(cpu *CPU)) (string, bool) {
	if v == nil {
		return "", false
	}
	r := reflect.ValueOf(v)
	ret, ok := er.opContainer[r]
	if !ok {
		return "", false
	}
	return ret, true
}

// GetOpFn returns the micro-op with the given name.
func (er *ControlUnit) GetOpFn(v string) (func(cpu *CPU), bool) {
	r, ok := er.opReverseContainer[v]
	if !ok {
		return nil, false
	}
	ret, ok := r.Interface().(func(cpu *CPU))
	if !ok {
		return nil, false
	}
	return ret, true
}
