package z80

// OpsInterrupts groups interrupt acknowledge micro-ops for the Z80 control unit.
type OpsInterrupts struct {
	cu *ControlUnit
}

// NewOpsInterrupts creates an OpsInterrupts instance bound to the provided control unit.
func NewOpsInterrupts(cu *ControlUnit) *OpsInterrupts {
	return &OpsInterrupts{
		cu: cu,
	}
}

// InstOpNMI is the NMI acknowledge micro-op. It pushes the current PC and jumps
// to the fixed NMI vector 0x0066, then returns to the decoder.
//
//go:nosplit
func (er *OpsInterrupts) InstOpNMI(cpu *Z80) {
	cpu.pushStack(cpu.pc)
	cpu.pc = 0x0066
	cpu.r = (cpu.r + 1) & 0x7f
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpIRQ0 is the IM0 acknowledge micro-op: an interrupt acknowledge cycle
// reads the opcode byte the peripheral places on the data bus, which is then
// executed as an instruction (typically an RST).
//
//go:nosplit
func (er *OpsInterrupts) InstOpIRQ0(cpu *Z80) {
	cpu.pushStack(cpu.pc)
	cpu.pc = uint16(cpu.acknowledge()) // set PC to the opcode from bus
	cpu.r = (cpu.r + 1) & 0x7f
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpIRQ1 is the IM1 acknowledge micro-op: a fixed jump to 0x0038.
//
//go:nosplit
func (er *OpsInterrupts) InstOpIRQ1(cpu *Z80) {
	cpu.pushStack(cpu.pc)
	cpu.pc = 0x0038
	cpu.r = (cpu.r + 1) & 0x7f
	er.cu.ReturnToDispatcher(cpu)
}

// InstOpIRQ2 is the IM2 acknowledge micro-op: the peripheral supplies the low
// byte of the vector on the data bus during the acknowledge cycle; the full
// 16-bit address is read from the vector table at (I:lowbyte).
//
//go:nosplit
func (er *OpsInterrupts) InstOpIRQ2(cpu *Z80) {
	cpu.pushStack(cpu.pc)
	low := cpu.acknowledge()
	vec := uint16(cpu.i)<<8 | uint16(low)
	lo := cpu.bus.Read(vec)
	hi := cpu.bus.Read(vec + 1)
	cpu.pc = uint16(hi)<<8 | uint16(lo)
	cpu.r = (cpu.r + 1) & 0x7f
	er.cu.ReturnToDispatcher(cpu)
}
