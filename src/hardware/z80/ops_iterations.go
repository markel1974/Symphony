package z80

// OpsIterations provides iteration-related operations backed by a control unit.
type OpsIterations struct {
	cu *ControlUnit
}

// NewOpsIterations creates an OpsIterations instance bound to the provided control unit.
func NewOpsIterations(cu *ControlUnit) *OpsIterations {
	return &OpsIterations{
		cu: cu,
	}
}

// InstOpLDDR1 performs one iteration of LDDR.
func (er *OpsIterations) InstOpLDDR1(cpu *Z80) {
	cpu.ExecBlockTransfer(false, true)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpCPIR1 performs one iteration of CPIR.
func (er *OpsIterations) InstOpCPIR1(cpu *Z80) {
	cpu.ExecBlockCompare(true, false)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpCPDR1 performs one iteration of CPDR.
func (er *OpsIterations) InstOpCPDR1(cpu *Z80) {
	cpu.ExecBlockCompare(false, true)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpINIR1 performs one iteration of INIR.
func (er *OpsIterations) InstOpINIR1(cpu *Z80) {
	cpu.ExecBlockIn(true, false)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpINDR1 performs one iteration of INDR.
func (er *OpsIterations) InstOpINDR1(cpu *Z80) {
	cpu.ExecBlockIn(false, true)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpOTIR1 performs one iteration of OTIR.
func (er *OpsIterations) InstOpOTIR1(cpu *Z80) {
	cpu.ExecBlockOut(true, false)
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpOTDR1 performs one iteration of OTDR.
func (er *OpsIterations) InstOpOTDR1(cpu *Z80) {
	cpu.ExecBlockOut(false, true)
	er.cu.ReturnToDispatcher(cpu)
}
