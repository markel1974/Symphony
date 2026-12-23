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

	// BuildOp registra tutti i micro-op entry point (Inst*); i continui micro*
	// interni non sono registrati (vedi control_unit_gen.go).
	er.BuildOp()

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

// GetOpINI returns the opcode fetch micro-op (T1 of every instruction).
func (er *ControlUnit) GetOpINI() func(cpu *CPU) {
	return er.base.OpINI
}

// GetOpHalt returns the micro-op of the CPU halted by RDY low.
func (er *ControlUnit) GetOpHalt() func(cpu *CPU) {
	return er.base.OpHalt
}

// GetOpNMI returns the first micro-op of the NMI sequence.
func (er *ControlUnit) GetOpNMI() func(cpu *CPU) {
	return er.nmi.OpNMI
}

func (er *ControlUnit) GetOpNMIResetVector() func(cpu *CPU) {
	return er.nmi.OpNMIResetVector
}

// GetOpIRQ returns the first micro-op of the IRQ sequence.
func (er *ControlUnit) GetOpIRQ() func(cpu *CPU) {
	return er.irq.OpIRQ
}

// GetOpRESET returns the first micro-op of the RESET sequence.
func (er *ControlUnit) GetOpRESET() func(cpu *CPU) {
	return er.base.OpRESET
}

// GetOpBRAbp returns the taken-branch continuation for a backward page crossing.
func (er *ControlUnit) GetOpBRAbp() func(cpu *CPU) {
	return er.branch.OpBRAbp
}

// GetOpBRAfp returns the taken-branch continuation for a forward page crossing.
func (er *ControlUnit) GetOpBRAfp() func(cpu *CPU) {
	return er.branch.OpBRAfp
}

// GetOpBRAnp returns the taken-branch continuation without page crossing.
func (er *ControlUnit) GetOpBRAnp() func(cpu *CPU) {
	return er.branch.OpBRAnp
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
		bra.OpBRK, loa.InstApINDx, und.OpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 00
		sta.OpPHP, ari.InstOiOPA, ari.InstOaASL, und.InstOiANC, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.OpBPL, loa.InstAeINDy, und.OpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 10
		fla.OpCLC, loa.InstAeABSy, fla.OpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		bra.OpJSR, loa.InstApINDx, und.OpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 20
		sta.OpPLP, ari.InstOiAND, ari.InstOaROL, und.InstOiANC, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.OpBMI, loa.InstAeINDy, und.OpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 30
		fla.OpSEC, loa.InstAeABSy, fla.OpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		bra.OpRTI, loa.InstApINDx, und.OpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 40
		sta.OpPHA, ari.InstOiEOR, ari.InstOaLSR, und.InstOiASR, bra.OpJMP, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.OpBVC, loa.InstAeINDy, und.OpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 50
		fla.OpCLI, loa.InstAeABSy, fla.OpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		bra.OpRTS, loa.InstApINDx, und.OpJAM, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // 60
		sta.OpPLA, ari.InstOiADC, ari.InstOaROR, und.InstOiARR, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.OpBVS, loa.InstAeINDy, und.OpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // 70
		fla.OpSEI, loa.InstAeABSy, fla.OpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		und.InstOiNOP, loa.InstApINDx, und.InstOiNOP, loa.InstApINDx, loa.InstApZER, loa.InstApZER, loa.InstApZER, loa.InstApZER, // 80
		ari.OpDEY, und.InstOiNOP, tra.OpTXA, und.InstOiANE, loa.InstApABS, loa.InstApABS, loa.InstApABS, loa.InstApABS,
		bra.OpBCC, loa.InstApINDy, und.OpJAM, loa.InstApINDy, loa.InstApZERx, loa.InstApZERx, loa.InstApZERy, loa.InstApZERy, // 90
		tra.OpTYA, loa.InstApABSy, tra.OpTXS, loa.InstApABSy, loa.InstApABSx, loa.InstApABSx, loa.InstApABSy, loa.InstApABSy,
		loa.InstOiLDY, loa.InstApINDx, loa.InstOiLDX, loa.InstApINDx, loa.InstApZER, loa.InstApZER, loa.InstApZER, loa.InstApZER, // a0
		tra.OpTAY, loa.InstOiLDA, tra.OpTAX, und.InstOiLXA, loa.InstApABS, loa.InstApABS, loa.InstApABS, loa.InstApABS,
		bra.OpBCS, loa.InstAeINDy, und.OpJAM, loa.InstAeINDy, loa.InstApZERx, loa.InstApZERx, loa.InstApZERy, loa.InstApZERy, // b0
		fla.OpCLV, loa.InstAeABSy, tra.OpTSX, loa.InstAeABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstAeABSy, loa.InstAeABSy,
		ari.InstOiCPY, loa.InstApINDx, und.InstOiNOP, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // c0
		ari.OpINY, ari.InstOiCMP, ari.OpDEX, und.InstOiSBX, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.OpBNE, loa.InstAeINDy, und.OpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // d0
		fla.OpCLD, loa.InstAeABSy, fla.OpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
		ari.InstOiCPX, loa.InstApINDx, und.InstOiNOP, loa.InstMpINDx, loa.InstApZER, loa.InstApZER, loa.InstMpZER, loa.InstMpZER, // e0
		ari.OpINX, ari.InstOiSBC, fla.OpNOP, ari.InstOiSBC, loa.InstApABS, loa.InstApABS, loa.InstMpABS, loa.InstMpABS,
		bra.OpBEQ, loa.InstAeINDy, und.OpJAM, loa.InstMpINDy, loa.InstApZERx, loa.InstApZERx, loa.InstMpZERx, loa.InstMpZERx, // f0
		fla.OpSED, loa.InstAeABSy, fla.OpNOP, loa.InstMpABSy, loa.InstAeABSx, loa.InstAeABSx, loa.InstMpABSx, loa.InstMpABSx,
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
		und.OpJAM, ari.OpORA, und.OpJAM, und.OpSLO, und.InstOaNOP, ari.OpORA, ari.OpASL, und.OpSLO, // 00
		und.OpJAM, und.OpJAM, und.OpJAM, und.OpJAM, und.InstOaNOP, ari.OpORA, ari.OpASL, und.OpSLO,
		und.OpJAM, ari.OpORA, und.OpJAM, und.OpSLO, und.InstOaNOP, ari.OpORA, ari.OpASL, und.OpSLO, // 10
		und.OpJAM, ari.OpORA, und.OpJAM, und.OpSLO, und.InstOaNOP, ari.OpORA, ari.OpASL, und.OpSLO,
		und.OpJAM, ari.OpAND, und.OpJAM, und.OpRLA, ari.OpBIT, ari.OpAND, ari.OpROL, und.OpRLA, // 20
		und.OpJAM, und.OpJAM, und.OpJAM, und.OpJAM, ari.OpBIT, ari.OpAND, ari.OpROL, und.OpRLA,
		und.OpJAM, ari.OpAND, und.OpJAM, und.OpRLA, und.InstOaNOP, ari.OpAND, ari.OpROL, und.OpRLA, // 30
		und.OpJAM, ari.OpAND, und.OpJAM, und.OpRLA, und.InstOaNOP, ari.OpAND, ari.OpROL, und.OpRLA,
		und.OpJAM, ari.OpEOR, und.OpJAM, und.OpSRE, und.InstOaNOP, ari.OpEOR, ari.OpLSR, und.OpSRE, // 40
		und.OpJAM, und.OpJAM, und.OpJAM, und.OpJAM, und.OpJAM, ari.OpEOR, ari.OpLSR, und.OpSRE,
		und.OpJAM, ari.OpEOR, und.OpJAM, und.OpSRE, und.InstOaNOP, ari.OpEOR, ari.OpLSR, und.OpSRE, // 50
		und.OpJAM, ari.OpEOR, und.OpJAM, und.OpSRE, und.InstOaNOP, ari.OpEOR, ari.OpLSR, und.OpSRE,
		und.OpJAM, ari.OpADC, und.OpJAM, und.OpRRA, und.InstOaNOP, ari.OpADC, ari.OpROR, und.OpRRA, // 60
		und.OpJAM, und.OpJAM, und.OpJAM, und.OpJAM, bra.InstOiJMP, ari.OpADC, ari.OpROR, und.OpRRA,
		und.OpJAM, ari.OpADC, und.OpJAM, und.OpRRA, und.InstOaNOP, ari.OpADC, ari.OpROR, und.OpRRA, // 70
		und.OpJAM, ari.OpADC, und.OpJAM, und.OpRRA, und.InstOaNOP, ari.OpADC, ari.OpROR, und.OpRRA,
		und.OpJAM, loa.OpSTA, und.OpJAM, und.OpSAX, loa.OpSTY, loa.OpSTA, loa.OpSTX, und.OpSAX, // 80
		und.OpJAM, und.OpJAM, und.OpJAM, und.OpJAM, loa.OpSTY, loa.OpSTA, loa.OpSTX, und.OpSAX,
		und.OpJAM, loa.OpSTA, und.OpJAM, und.OpSHA, loa.OpSTY, loa.OpSTA, loa.OpSTX, und.OpSAX, // 90
		und.OpJAM, loa.OpSTA, und.OpJAM, und.OpSHS, und.OpSHY, loa.OpSTA, und.OpSHX, und.OpSHA,
		und.OpJAM, loa.OpLDA, und.OpJAM, und.OpLAX, loa.OpLDY, loa.OpLDA, loa.OpLDX, und.OpLAX, // a0
		und.OpJAM, und.OpJAM, und.OpJAM, und.OpJAM, loa.OpLDY, loa.OpLDA, loa.OpLDX, und.OpLAX,
		und.OpJAM, loa.OpLDA, und.OpJAM, und.OpLAX, loa.OpLDY, loa.OpLDA, loa.OpLDX, und.OpLAX, // b0
		und.OpJAM, loa.OpLDA, und.OpJAM, und.OpLAS, loa.OpLDY, loa.OpLDA, loa.OpLDX, und.OpLAX,
		und.OpJAM, ari.OpCMP, und.OpJAM, und.OpDCP, ari.OpCPY, ari.OpCMP, ari.OpDEC, und.OpDCP, // c0
		und.OpJAM, und.OpJAM, und.OpJAM, und.OpJAM, ari.OpCPY, ari.OpCMP, ari.OpDEC, und.OpDCP,
		und.OpJAM, ari.OpCMP, und.OpJAM, und.OpDCP, und.InstOaNOP, ari.OpCMP, ari.OpDEC, und.OpDCP, // d0
		und.OpJAM, ari.OpCMP, und.OpJAM, und.OpDCP, und.InstOaNOP, ari.OpCMP, ari.OpDEC, und.OpDCP,
		und.OpJAM, ari.OpSBC, und.OpJAM, und.OpISB, ari.OpCPX, ari.OpSBC, ari.OpINC, und.OpISB, // e0
		und.OpJAM, und.OpJAM, und.OpJAM, und.OpJAM, ari.OpCPX, ari.OpSBC, ari.OpINC, und.OpISB,
		und.OpJAM, ari.OpSBC, und.OpJAM, und.OpISB, und.InstOaNOP, ari.OpSBC, ari.OpINC, und.OpISB, // f0
		und.OpJAM, ari.OpSBC, und.OpJAM, und.OpISB, und.InstOaNOP, ari.OpSBC, ari.OpINC, und.OpISB,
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
