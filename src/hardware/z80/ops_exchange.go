package z80

// OpsExchange coordinates operational exchanges through a control unit.
type OpsExchange struct {
	cu *ControlUnit
}

// NewOpsExchange creates an OpsExchange bound to the provided control unit.
func NewOpsExchange(cu *ControlUnit) *OpsExchange {
	return &OpsExchange{
		cu: cu,
	}
}

// InstOpEX exchanges DE and HL (4 T-states).
func (er *OpsExchange) InstOpEX(cpu *Z80) {
	cpu.de, cpu.hl = cpu.hl, cpu.de
	cpu.next = er.cu.GetT2Chain0() // 4 total
}

// InstOpEX1 exchanges the CPU registers with the alternate set: EXX (4 T-states).
func (er *OpsExchange) InstOpEX1(cpu *Z80) {
	cpu.a, cpu.aP = cpu.aP, cpu.a
	cpu.f, cpu.fP = cpu.fP, cpu.f
	cpu.bc, cpu.bcP = cpu.bcP, cpu.bc
	cpu.de, cpu.deP = cpu.deP, cpu.de
	cpu.hl, cpu.hlP = cpu.hlP, cpu.hl
	cpu.next = er.cu.GetT2Chain0() // 4 total
}

// InstOpEXAF exchanges AF with the alternate AF (4 T-states).
func (er *OpsExchange) InstOpEXAF(cpu *Z80) {
	cpu.a, cpu.aP = cpu.aP, cpu.a
	cpu.f, cpu.fP = cpu.fP, cpu.f
	cpu.next = er.cu.GetT2Chain0() // 4 total
}

// InstOpEXAF1 is an alias of EXAF.
func (er *OpsExchange) InstOpEXAF1(cpu *Z80) {
	er.InstOpEXAF(cpu)
}

// InstOpEXDEHL exchanges DE and HL registers (4 T-states).
func (er *OpsExchange) InstOpEXDEHL(cpu *Z80) {
	cpu.de, cpu.hl = cpu.hl, cpu.de
	cpu.next = er.cu.GetT2Chain0()
}

// InstOpEXSPHL exchanges HL (or IX/IY under DD/FD prefix) with (SP) (19 T-states).
// Bus sequence: T1=M1 fetch (done by dispatcher), T2=this op (does all bus work),
// then padding for remaining T-states.
func (er *OpsExchange) InstOpEXSPHL(cpu *Z80) {
	cpu.ExecExSPHL()
	cpu.next = er.cu.GetT17Chain0()
}

// InstOpEXX exchanges BC, DE, HL with their shadow counterparts (4 T-states).
func (er *OpsExchange) InstOpEXX(cpu *Z80) {
	cpu.bc, cpu.bcP = cpu.bcP, cpu.bc
	cpu.de, cpu.deP = cpu.deP, cpu.de
	cpu.hl, cpu.hlP = cpu.hlP, cpu.hl
	cpu.next = er.cu.GetT2Chain0()
}
