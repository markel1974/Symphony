package mos6510_rev1

// stackAddr is the base of the stack page ($0100). It is also added to an address to
// carry into the high byte when indexing crosses a page.
const (
	stackAddr = 0x100
)

// OpBase provides shared control-unit context for instruction micro-op implementations.
type OpBase struct {
	cu *ControlUnit
}

// NewOpBase creates an OpBase bound to the given control unit.
func NewOpBase(cu *ControlUnit) *OpBase {
	return &OpBase{cu: cu}
}

// InstOpHalt is the micro-op of a CPU stopped by RDY low: it does nothing and performs
// no bus access. SetRDYLow(false) restores the micro-op saved by setModeHalt.
//
//go:nosplit
func (er *OpBase) InstOpHalt(_ *CPU) {
}

// InstOpINI is T1 of every instruction: the opcode fetch at PC, PC+1, then dispatch to
// the addressing mode of the opcode (modeTable). Interrupts are recognized here, at the
// instruction boundary (Interrupts.Compute, using the opFlags left by the previous
// instruction): RESET, NMI and IRQ replace the fetch with their own sequence. With RDY
// low the CPU halts before the fetch (no interrupt is recognized while RDY is low).
//
// Conventions of all the micro-ops (one micro-op = one cycle = one bus access):
// every read returns ok=false while RDY is low; the micro-op then returns without
// side effects and is executed again when RDY returns high (TestSST6502RDY checks this).
// Writes are not stopped by RDY, as on the 6510.
//
//go:nosplit
func (er *OpBase) InstOpINI(cpu *CPU) {
	// https://www.zimmers.net/cbmpics/cbm/c64/vic-ii.txt
	// Interrupts are only recognized if the RDY line is high
	if cpu.rdyLow {
		cpu.setModeHalt()
		return
	}
	opFlags := cpu.opFlags
	cpu.opFlags = 0
	if cpu.interrupts.Compute(cpu.iFlag, opFlags) {
		return
	}
	v, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.op = v
	cpu.pc++
	cpu.next = cpu.modeTable[cpu.op]
}

// The real 6502 RESET is a 7-cycle hardware sequence (see the 6502/6510 User Guide):
//
//	T1: dummy read at PC (PC not incremented)
//	T2: dummy read at PC
//	T3: dummy read at stack ($0100+S), S-1
//	T4: dummy read at stack ($0100+S), S-1
//	T5: dummy read at stack ($0100+S), S-1
//	T6: read RESET vector low  ($FFFC) into PCL
//	T7: read RESET vector high ($FFFD) into PCH, I flag set
//
// The three dummy stack reads leave S decremented by 3 (the reset handler starts
// with S=$FD when reset came from S=$00). The dummy reads model the internal state
// machine that clears the stack and synchronizes the pipeline; the vector fetches
// are real bus accesses. After T7 the CPU enters InstOpINI (opcode fetch of the
// reset handler).
//
// The accesses use bus.Read (not ReadDirect) so that RDY low is honoured during
// the sequence, matching the behaviour of the real chip.

// InstOpRESET is T1 of the RESET sequence: dummy read at PC, PC not incremented.
//
//go:nosplit
func (er *OpBase) InstOpRESET(cpu *CPU) {
	//internal operation
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.microOpRESET1
}

// InstOpRESET1 is T2: dummy read at PC.
//
//go:nosplit
func (er *OpBase) microOpRESET1(cpu *CPU) {
	//internal operation
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.microOpRESET2
}

// InstOpRESET2 is T3: dummy read at stack ($0100+S), S-1.
//
//go:nosplit
func (er *OpBase) microOpRESET2(cpu *CPU) {
	//internal operation
	if _, ok := cpu.bus.Read((uint16(cpu.sp) & 0xff) | stackAddr); !ok {
		return
	}
	cpu.sp--
	cpu.next = er.microOpRESET3
}

// InstOpRESET3 is T4: dummy read at stack ($0100+S), S-1.
//
//go:nosplit
func (er *OpBase) microOpRESET3(cpu *CPU) {
	//internal operation
	if _, ok := cpu.bus.Read((uint16(cpu.sp) & 0xff) | stackAddr); !ok {
		return
	}
	cpu.sp--
	cpu.next = er.microOpRESET4
}

// InstOpRESET4 is T5: dummy read at stack ($0100+S), S-1.
//
//go:nosplit
func (er *OpBase) microOpRESET4(cpu *CPU) {
	//internal operation
	if _, ok := cpu.bus.Read((uint16(cpu.sp) & 0xff) | stackAddr); !ok {
		return
	}
	cpu.sp--
	cpu.next = er.microOpRESET5
}

// InstOpRESET5 is T6: reads the RESET vector low byte at $FFFC into PCL.
//
//go:nosplit
func (er *OpBase) microOpRESET5(cpu *CPU) {
	data, ok := cpu.bus.Read(0xfffc)
	if !ok {
		return
	}
	// T6 keeps the high byte from the previous PC: the real 6502 fetches the low
	// byte with the same high byte as the current PC.
	cpu.pc = cpu.pc&0xff00 | uint16(data)
	cpu.next = er.microOpRESET6
}

// InstOpRESET6 is T7: reads the RESET vector high byte at $FFFD into PCH and sets
// the I flag; next is the opcode fetch of the reset handler.
//
//go:nosplit
func (er *OpBase) microOpRESET6(cpu *CPU) {
	data, ok := cpu.bus.Read(0xfffd)
	if !ok {
		return
	}
	cpu.pc = (cpu.pc & 0x00ff) | uint16(data)<<8
	cpu.iFlag = 1
	cpu.next = er.cu.GetInstOpINI()
}
