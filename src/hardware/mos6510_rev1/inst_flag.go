package mos6510_rev1

// OpFlag provides flag-related operations for a control unit.
type OpFlag struct {
	cu *ControlUnit
}

// NewOpFlag creates an OpFlag associated with the provided ControlUnit.
func NewOpFlag(cu *ControlUnit) *OpFlag {
	return &OpFlag{cu: cu}
}

// InstOpSEC is T2 of SEC ($38): dummy read at PC, sets C.
//
//go:nosplit
func (er *OpFlag) InstOpSEC(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.cFlag = 1
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpCLC is T2 of CLC ($18): dummy read at PC, clears C.
func (er *OpFlag) InstOpCLC(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.cFlag = 0
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpSED is T2 of SED ($F8): dummy read at PC, sets D.
func (er *OpFlag) InstOpSED(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.dFlag = 1
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpCLD is T2 of CLD ($D8): dummy read at PC, clears D.
func (er *OpFlag) InstOpCLD(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.dFlag = 0
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpSEI is T2 of SEI ($78): dummy read at PC, sets I. If I was clear,
// OpFlagIrqDisabled lets a pending IRQ still be taken after SEI (the 6502 samples I
// before the change).
func (er *OpFlag) InstOpSEI(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	if cpu.iFlag == 0 {
		cpu.opFlags |= OpFlagIrqDisabled
	}
	cpu.iFlag = 1
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpCLI is T2 of CLI ($58): dummy read at PC, clears I. If I was set,
// OpFlagIrqEnabled delays a pending IRQ by one instruction: the 6502 samples I before
// the change, so the instruction after CLI runs before the IRQ (as for PLP; see
// interrupts_test.go).
func (er *OpFlag) InstOpCLI(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	if cpu.iFlag != 0 {
		cpu.opFlags |= OpFlagIrqEnabled
	}
	cpu.iFlag = 0
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpCLV is T2 of CLV ($B8): dummy read at PC, clears V.
func (er *OpFlag) InstOpCLV(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.vFlag = 0
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpNOP is T2 of the implied NOPs ($EA and undocumented $1A $3A $5A $7A $DA $FA):
// dummy read at PC.
func (er *OpFlag) InstOpNOP(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.cu.GetInstOpINI()
}
