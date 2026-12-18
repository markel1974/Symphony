package z80

// This file defines the "nop-chain" micro-ops: the trivial continuation steps
// of conditional branch chains. When the condition is false the chain falls
// through to the NOP micro-op (fetch the next opcode and restart).

// InstOpJRccNop is the false-condition tail of a conditional JR chain.
func (er *ControlUnit) InstOpJRccNop(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJRccNop2 continues the false-condition JR chain.
func (er *ControlUnit) InstOpJRccNop2(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJRccNop3 continues the false-condition JR chain.
func (er *ControlUnit) InstOpJRccNop3(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJRccFetchNop continues the false-condition JR fetch chain.
func (er *ControlUnit) InstOpJRccFetchNop(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJRccFetchNop2 continues the false-condition JR fetch chain.
func (er *ControlUnit) InstOpJRccFetchNop2(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJRccFetchNop3 continues the false-condition JR fetch chain.
func (er *ControlUnit) InstOpJRccFetchNop3(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJPccNop is the false-condition tail of a conditional JP chain.
func (er *ControlUnit) InstOpJPccNop(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJPccNop2 continues the false-condition JP chain.
func (er *ControlUnit) InstOpJPccNop2(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJPccNop3 continues the false-condition JP chain.
func (er *ControlUnit) InstOpJPccNop3(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJPccFetchNop continues the false-condition JP fetch chain.
func (er *ControlUnit) InstOpJPccFetchNop(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJPccFetchNop2 continues the false-condition JP fetch chain.
func (er *ControlUnit) InstOpJPccFetchNop2(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpJPccFetchNop3 continues the false-condition JP fetch chain.
func (er *ControlUnit) InstOpJPccFetchNop3(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpCALLccNop is the false-condition tail of a conditional CALL chain.
func (er *ControlUnit) InstOpCALLccNop(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpCALLccNop2 continues the false-condition CALL chain.
func (er *ControlUnit) InstOpCALLccNop2(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpCALLccNop3 continues the false-condition CALL chain.
func (er *ControlUnit) InstOpCALLccNop3(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpCALLccFetchNop continues the false-condition CALL fetch chain.
func (er *ControlUnit) InstOpCALLccFetchNop(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpCALLccFetchNop2 continues the false-condition CALL fetch chain.
func (er *ControlUnit) InstOpCALLccFetchNop2(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpCALLccFetchNop3 continues the false-condition CALL fetch chain.
func (er *ControlUnit) InstOpCALLccFetchNop3(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpRETccFetch is the false-condition tail of a conditional RET chain
// after the address fetch.
func (er *ControlUnit) InstOpRETccFetch(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpRETccFetchNop is the false-condition tail after the RET fetch.
func (er *ControlUnit) InstOpRETccFetchNop(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpRETRNccFetch is the false-condition tail of a RETN chain.
func (er *ControlUnit) InstOpRETRNccFetch(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpRETRNccFetchNop is the false-condition tail after the RETN fetch.
func (er *ControlUnit) InstOpRETRNccFetchNop(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}

// InstOpRET1 is the tail of a conditional RET chain when the condition is
// false and only the low address byte was consumed.
func (er *ControlUnit) InstOpRET1(cpu *Z80) {
	cpu.next = cpu.cu.GetInstOpINI()
}