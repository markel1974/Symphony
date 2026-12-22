package mos6510_rev1

// Flag

// InstOpSEC is T2 of SEC ($38): dummy read at PC, sets C.
//
//go:nosplit
func (er *ControlUnit) InstOpSEC(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.cFlag = 1
	cpu.next = er.InstOpINI
}

// InstOpCLC is T2 of CLC ($18): dummy read at PC, clears C.
func (er *ControlUnit) InstOpCLC(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.cFlag = 0
	cpu.next = er.InstOpINI
}

// InstOpSED is T2 of SED ($F8): dummy read at PC, sets D.
func (er *ControlUnit) InstOpSED(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.dFlag = 1
	cpu.next = er.InstOpINI
}

// InstOpCLD is T2 of CLD ($D8): dummy read at PC, clears D.
func (er *ControlUnit) InstOpCLD(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.dFlag = 0
	cpu.next = er.InstOpINI
}

// InstOpSEI is T2 of SEI ($78): dummy read at PC, sets I. If I was clear,
// OpFlagIrqDisabled lets a pending IRQ still be taken after SEI (the 6502 samples I
// before the change).
func (er *ControlUnit) InstOpSEI(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	if cpu.iFlag == 0 {
		cpu.opFlags |= OpFlagIrqDisabled
	}
	cpu.iFlag = 1
	cpu.next = er.InstOpINI
}

// InstOpCLI is T2 of CLI ($58): dummy read at PC, clears I. If I was set,
// OpFlagIrqEnabled delays a pending IRQ by one instruction: the 6502 samples I before
// the change, so the instruction after CLI runs before the IRQ (as for PLP; see
// interrupts_test.go).
func (er *ControlUnit) InstOpCLI(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	if cpu.iFlag != 0 {
		cpu.opFlags |= OpFlagIrqEnabled
	}
	cpu.iFlag = 0
	cpu.next = er.InstOpINI
}

// InstOpCLV is T2 of CLV ($B8): dummy read at PC, clears V.
func (er *ControlUnit) InstOpCLV(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.vFlag = 0
	cpu.next = er.InstOpINI
}

// InstOpNOP is T2 of the implied NOPs ($EA and undocumented $1A $3A $5A $7A $DA $FA):
// dummy read at PC.
func (er *ControlUnit) InstOpNOP(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.InstOpINI
}
