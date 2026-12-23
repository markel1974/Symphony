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
	arithmetic         *OpArithmetic
	branch             *OpBranch
	flag               *OpFlag
	irq                *OpIrq
	load               *OpLoad
}

// NewControlUnit creates the control unit, registers its reflection and the names of
// all the micro-ops.
func NewControlUnit(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *ControlUnit {
	er := &ControlUnit{
		BaseComponent:      component.NewBaseComponent(),
		opContainer:        make(map[reflect.Value]string),
		opReverseContainer: make(map[string]reflect.Value),
	}
	er.arithmetic = NewOpArithmetic(er)
	er.branch = NewOpBranch(er)
	er.flag = NewOpFlag(er)
	er.irq = NewOpIrq(er)
	er.load = NewOpLoad(er)

	er.addOpId(er.InstOpINI, "instOpINI")
	er.addOpId(er.InstOpHalt, "instOpHalt")
	er.addOpId(er.InstOpPHA, "instOpPHA")
	er.addOpId(er.InstOpPHA1, "instOpPHA1")
	er.addOpId(er.InstOpPLA, "instOpPLA")
	er.addOpId(er.InstOpPLA1, "instOpPLA1")
	er.addOpId(er.InstOpPLA2, "instOpPLA2")
	er.addOpId(er.InstOpPHP, "instOpPHP")
	er.addOpId(er.InstOpPHP1, "instOpPHP1")
	er.addOpId(er.InstOpPLP, "instOpPLP")
	er.addOpId(er.InstOpPLP1, "instOpPLP1")
	er.addOpId(er.InstOpPLP2, "instOpPLP2")
	er.addOpId(er.InstOpNMI, "instOpNMI")
	er.addOpId(er.InstOpNMI1, "instOpNMI1")
	er.addOpId(er.InstOpNMI2, "instOpNMI2")
	er.addOpId(er.InstOpNMI3, "instOpNMI3")
	er.addOpId(er.InstOpNMI4, "instOpNMI4")
	er.addOpId(er.InstOpNMI5, "instOpNMI5")
	er.addOpId(er.InstOpNMI6, "instOpNMI6")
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
	er.addOpId(er.irq.InstOpIRQ1, "instOpIRQ1")
	er.addOpId(er.irq.InstOpIRQ2, "instOpIRQ2")
	er.addOpId(er.irq.InstOpIRQ3, "instOpIRQ3")
	er.addOpId(er.irq.InstOpIRQ4, "instOpIRQ4")
	er.addOpId(er.irq.InstOpIRQ5, "instOpIRQ5")
	er.addOpId(er.irq.InstOpIRQ6, "instOpIRQ6")
	er.addOpId(er.InstOiNOP, "instOiNOP")
	er.addOpId(er.InstOaNOP, "instOaNOP")
	er.addOpId(er.InstOpLAX, "instOpLAX")
	er.addOpId(er.InstOpSAX, "instOpSAX")
	er.addOpId(er.InstOpSLO, "instOpSLO")
	er.addOpId(er.InstOpRLA, "instOpRLA")
	er.addOpId(er.InstOpSRE, "instOpSRE")
	er.addOpId(er.InstOpRRA, "instOpRRA")
	er.addOpId(er.InstOpDCP, "instOpDCP")
	er.addOpId(er.InstOpISB, "instOpISB")
	er.addOpId(er.InstOiANC, "instOiANC")
	er.addOpId(er.InstOiASR, "instOiASR")
	er.addOpId(er.InstOiARR, "instOiARR")
	er.addOpId(er.InstOiANE, "instOiANE")
	er.addOpId(er.InstOiLXA, "instOiLXA")
	er.addOpId(er.InstOiSBX, "instOiSBX")
	er.addOpId(er.InstOpLAS, "instOpLAS")
	er.addOpId(er.InstOpSHS, "instOpSHS")
	er.addOpId(er.InstOpSHY, "instOpSHY")
	er.addOpId(er.InstOpSHX, "instOpSHX")
	er.addOpId(er.InstOpSHA, "instOpSHA")
	er.addOpId(er.InstOpJAM, "instOpJAM")
	er.addOpId(er.InstOpJAM1, "instOpJAM1")
	er.addOpId(er.InstOpJAM2, "instOpJAM2")
	er.addOpId(er.InstOpJAM3, "instOpJAM3")
	er.addOpId(er.InstOpJAM4, "instOpJAM4")
	er.addOpId(er.InstOpTAX, "instOpTAX")
	er.addOpId(er.InstOpTXA, "instOpTXA")
	er.addOpId(er.InstOpTAY, "instOpTAY")
	er.addOpId(er.InstOpTYA, "instOpTYA")
	er.addOpId(er.InstOpTSX, "instOpTSX")
	er.addOpId(er.InstOpTXS, "instOpTXS")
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
	er.addOpId(er.branch.InstOpJMP1, "instOpJMP1")
	er.addOpId(er.branch.InstOiJMP, "instOiJMP")
	er.addOpId(er.branch.InstOiJMP1, "instOiJMP1")
	er.addOpId(er.branch.InstOpJSR, "instOpJSR")
	er.addOpId(er.branch.InstOpJSR1, "instOpJSR1")
	er.addOpId(er.branch.InstOpJSR2, "instOpJSR2")
	er.addOpId(er.branch.InstOpJSR3, "instOpJSR3")
	er.addOpId(er.branch.InstOpJSR4, "instOpJSR4")
	er.addOpId(er.branch.InstOpRTS, "instOpRTS")
	er.addOpId(er.branch.InstOpRTS1, "instOpRTS1")
	er.addOpId(er.branch.InstOpRTS2, "instOpRTS2")
	er.addOpId(er.branch.InstOpRTS3, "instOpRTS3")
	er.addOpId(er.branch.InstOpRTS4, "instOpRTS4")
	er.addOpId(er.branch.InstOpRTI, "instOpRTI")
	er.addOpId(er.branch.InstOpRTI1, "instOpRTI1")
	er.addOpId(er.branch.InstOpRTI2, "instOpRTI2")
	er.addOpId(er.branch.InstOpRTI3, "instOpRTI3")
	er.addOpId(er.branch.InstOpRTI4, "instOpRTI4")
	er.addOpId(er.branch.InstOpBRK, "instOpBRK")
	er.addOpId(er.branch.InstOpBRK1, "instOpBRK1")
	er.addOpId(er.branch.InstOpBRK2, "instOpBRK2")
	er.addOpId(er.branch.InstOpBRK3, "instOpBRK3")
	er.addOpId(er.branch.InstOpBRK4, "instOpBRK4")
	er.addOpId(er.branch.InstOpBRK5, "instOpBRK5")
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
	er.addOpId(er.branch.InstOpBRAbp1, "instOpBRAbp1")
	er.addOpId(er.branch.InstOpBRAfp, "instOpBRAfp")
	er.addOpId(er.branch.InstOpBRAfp1, "instOpBRAfp1")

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
	return er.InstOpINI
}

// GetInstOpHalt returns the micro-op of the CPU halted by RDY low.
func (er *ControlUnit) GetInstOpHalt() func(cpu *CPU) {
	return er.InstOpHalt
}

// GetInstOpNMI returns the first micro-op of the NMI sequence.
func (er *ControlUnit) GetInstOpNMI() func(cpu *CPU) {
	return er.InstOpNMI
}

// GetInstOpIRQ returns the first micro-op of the IRQ sequence.
func (er *ControlUnit) GetInstOpIRQ() func(cpu *CPU) {
	return er.irq.InstOpIRQ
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
	modeTable := []func(*CPU){
		bra.InstOpBRK, loa.InstApINDx, er.InstOpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 00
		er.InstOpPHP, ari.InstOiOPA, ari.InstOaASL, er.InstOiANC, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBPL, loa.InstAeINDy, er.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 10
		fla.InstOpCLC, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		bra.InstOpJSR, loa.InstApINDx, er.InstOpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 20
		er.InstOpPLP, ari.InstOiAND, ari.InstOaROL, er.InstOiANC, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBMI, loa.InstAeINDy, er.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 30
		fla.InstOpSEC, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		bra.InstOpRTI, loa.InstApINDx, er.InstOpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 40
		er.InstOpPHA, ari.InstOiEOR, ari.InstOaLSR, er.InstOiASR, bra.InstOpJMP, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBVC, loa.InstAeINDy, er.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 50
		fla.InstOpCLI, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		bra.InstOpRTS, loa.InstApINDx, er.InstOpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 60
		er.InstOpPLA, ari.InstOiADC, ari.InstOaROR, er.InstOiARR, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBVS, loa.InstAeINDy, er.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 70
		fla.InstOpSEI, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		er.InstOiNOP, loa.InstApINDx, er.InstOiNOP, loa.InstApINDx, loa.InstApZER, loa.InstApZER, loa.InstApZER, loa.InstApZER, // 80
		ari.InstOpDEY, er.InstOiNOP, er.InstOpTXA, er.InstOiANE, loa.InstApABS, loa.InstApABS, loa.InstApABS, loa.InstApABS,
		bra.InstOpBCC, loa.InstApINDy, er.InstOpJAM, loa.InstApINDy, loa.InstApZERx, loa.InstApZERx, loa.InstApZERy, loa.InstApZERy, // 90
		er.InstOpTYA, loa.InstApABSy, er.InstOpTXS, loa.InstApABSy, loa.InstApABSx, loa.InstApABSx, loa.InstApABSy, loa.InstApABSy,
		loa.InstOiLDY, loa.InstApINDx, loa.InstOiLDX, loa.InstApINDx, loa.InstApZER, loa.InstApZER, loa.InstApZER, loa.InstApZER, // a0
		er.InstOpTAY, loa.InstOiLDA, er.InstOpTAX, er.InstOiLXA, loa.InstApABS, loa.InstApABS, loa.InstApABS, loa.InstApABS,
		bra.InstOpBCS, loa.InstAeINDy, er.InstOpJAM, loa.InstAeINDy, loa.InstApZERx, loa.InstApZERx, loa.InstApZERy, loa.InstApZERy, // b0
		fla.InstOpCLV, loa.InstAeABSy, er.InstOpTSX, loa.InstAeABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstAeABSy, loa.InstAeABSy,
		ari.InstOiCPY, loa.InstApINDx, er.InstOiNOP, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // c0
		ari.InstOpINY, ari.InstOiCMP, ari.InstOpDEX, er.InstOiSBX, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBNE, loa.InstAeINDy, er.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // d0
		fla.InstOpCLD, loa.InstAeABSy, fla.InstOpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		ari.InstOiCPX, loa.InstApINDx, er.InstOiNOP, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // e0
		ari.InstOpINX, ari.InstOiSBC, fla.InstOpNOP, ari.InstOiSBC, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.InstOpBEQ, loa.InstAeINDy, er.InstOpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // f0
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
	opTable := []func(*CPU){
		er.InstOpJAM, ari.InstOpORA, er.InstOpJAM, er.InstOpSLO, er.InstOaNOP, ari.InstOpORA, ari.InstOpASL, er.InstOpSLO, // 00
		er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, er.InstOaNOP, ari.InstOpORA, ari.InstOpASL, er.InstOpSLO,
		er.InstOpJAM, ari.InstOpORA, er.InstOpJAM, er.InstOpSLO, er.InstOaNOP, ari.InstOpORA, ari.InstOpASL, er.InstOpSLO, // 10
		er.InstOpJAM, ari.InstOpORA, er.InstOpJAM, er.InstOpSLO, er.InstOaNOP, ari.InstOpORA, ari.InstOpASL, er.InstOpSLO,
		er.InstOpJAM, ari.InstOpAND, er.InstOpJAM, er.InstOpRLA, ari.InstOpBIT, ari.InstOpAND, ari.InstOpROL, er.InstOpRLA, // 20
		er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, ari.InstOpBIT, ari.InstOpAND, ari.InstOpROL, er.InstOpRLA,
		er.InstOpJAM, ari.InstOpAND, er.InstOpJAM, er.InstOpRLA, er.InstOaNOP, ari.InstOpAND, ari.InstOpROL, er.InstOpRLA, // 30
		er.InstOpJAM, ari.InstOpAND, er.InstOpJAM, er.InstOpRLA, er.InstOaNOP, ari.InstOpAND, ari.InstOpROL, er.InstOpRLA,
		er.InstOpJAM, ari.InstOpEOR, er.InstOpJAM, er.InstOpSRE, er.InstOaNOP, ari.InstOpEOR, ari.InstOpLSR, er.InstOpSRE, // 40
		er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, ari.InstOpEOR, ari.InstOpLSR, er.InstOpSRE,
		er.InstOpJAM, ari.InstOpEOR, er.InstOpJAM, er.InstOpSRE, er.InstOaNOP, ari.InstOpEOR, ari.InstOpLSR, er.InstOpSRE, // 50
		er.InstOpJAM, ari.InstOpEOR, er.InstOpJAM, er.InstOpSRE, er.InstOaNOP, ari.InstOpEOR, ari.InstOpLSR, er.InstOpSRE,
		er.InstOpJAM, ari.InstOpADC, er.InstOpJAM, er.InstOpRRA, er.InstOaNOP, ari.InstOpADC, ari.InstOpROR, er.InstOpRRA, // 60
		er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, bra.InstOiJMP, ari.InstOpADC, ari.InstOpROR, er.InstOpRRA,
		er.InstOpJAM, ari.InstOpADC, er.InstOpJAM, er.InstOpRRA, er.InstOaNOP, ari.InstOpADC, ari.InstOpROR, er.InstOpRRA, // 70
		er.InstOpJAM, ari.InstOpADC, er.InstOpJAM, er.InstOpRRA, er.InstOaNOP, ari.InstOpADC, ari.InstOpROR, er.InstOpRRA,
		er.InstOpJAM, loa.InstOpSTA, er.InstOpJAM, er.InstOpSAX, loa.InstOpSTY, loa.InstOpSTA, loa.InstOpSTX, er.InstOpSAX, // 80
		er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, loa.InstOpSTY, loa.InstOpSTA, loa.InstOpSTX, er.InstOpSAX,
		er.InstOpJAM, loa.InstOpSTA, er.InstOpJAM, er.InstOpSHA, loa.InstOpSTY, loa.InstOpSTA, loa.InstOpSTX, er.InstOpSAX, // 90
		er.InstOpJAM, loa.InstOpSTA, er.InstOpJAM, er.InstOpSHS, er.InstOpSHY, loa.InstOpSTA, er.InstOpSHX, er.InstOpSHA,
		er.InstOpJAM, loa.InstOpLDA, er.InstOpJAM, er.InstOpLAX, loa.InstOpLDY, loa.InstOpLDA, loa.InstOpLDX, er.InstOpLAX, // a0
		er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, loa.InstOpLDY, loa.InstOpLDA, loa.InstOpLDX, er.InstOpLAX,
		er.InstOpJAM, loa.InstOpLDA, er.InstOpJAM, er.InstOpLAX, loa.InstOpLDY, loa.InstOpLDA, loa.InstOpLDX, er.InstOpLAX, // b0
		er.InstOpJAM, loa.InstOpLDA, er.InstOpJAM, er.InstOpLAS, loa.InstOpLDY, loa.InstOpLDA, loa.InstOpLDX, er.InstOpLAX,
		er.InstOpJAM, ari.InstOpCMP, er.InstOpJAM, er.InstOpDCP, ari.InstOpCPY, ari.InstOpCMP, ari.InstOpDEC, er.InstOpDCP, // c0
		er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, ari.InstOpCPY, ari.InstOpCMP, ari.InstOpDEC, er.InstOpDCP,
		er.InstOpJAM, ari.InstOpCMP, er.InstOpJAM, er.InstOpDCP, er.InstOaNOP, ari.InstOpCMP, ari.InstOpDEC, er.InstOpDCP, // d0
		er.InstOpJAM, ari.InstOpCMP, er.InstOpJAM, er.InstOpDCP, er.InstOaNOP, ari.InstOpCMP, ari.InstOpDEC, er.InstOpDCP,
		er.InstOpJAM, ari.InstOpSBC, er.InstOpJAM, er.InstOpISB, ari.InstOpCPX, ari.InstOpSBC, ari.InstOpINC, er.InstOpISB, // e0
		er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, er.InstOpJAM, ari.InstOpCPX, ari.InstOpSBC, ari.InstOpINC, er.InstOpISB,
		er.InstOpJAM, ari.InstOpSBC, er.InstOpJAM, er.InstOpISB, er.InstOaNOP, ari.InstOpSBC, ari.InstOpINC, er.InstOpISB, // f0
		er.InstOpJAM, ari.InstOpSBC, er.InstOpJAM, er.InstOpISB, er.InstOaNOP, ari.InstOpSBC, ari.InstOpINC, er.InstOpISB,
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
