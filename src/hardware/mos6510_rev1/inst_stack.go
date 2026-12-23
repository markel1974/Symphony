package mos6510_rev1

// OpStack manages stack-related operations for a control unit.
type OpStack struct {
	cu *ControlUnit
}

// NewOpStack creates an OpStack bound to the provided control unit.
func NewOpStack(cu *ControlUnit) *OpStack {
	return &OpStack{cu: cu}
}

// InstOpPHA is T2 of PHA ($48): dummy read at PC.
//
//go:nosplit
func (er *OpStack) InstOpPHA(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.InstOpPHA1
}

// InstOpPHA1 is T3 of PHA: pushes A ($0100+S), S-1.
//
//go:nosplit
func (er *OpStack) InstOpPHA1(cpu *CPU) {
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, cpu.a)
	cpu.sp--
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpPLA is T2 of PLA ($68): dummy read at PC.
//
//go:nosplit
func (er *OpStack) InstOpPLA(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.InstOpPLA1
}

// InstOpPLA1 is T3 of PLA: dummy read of the stack at $0100+S, then S+1.
//
//go:nosplit
func (er *OpStack) InstOpPLA1(cpu *CPU) {
	if _, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr); !ok {
		return
	}
	cpu.sp++
	cpu.next = er.InstOpPLA2
}

// InstOpPLA2 is T4 of PLA: pulls A from $0100+S; sets N and Z.
//
//go:nosplit
func (er *OpStack) InstOpPLA2(cpu *CPU) {
	data, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr)
	if !ok {
		return
	}
	cpu.a = data
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpPHP is T2 of PHP ($08): dummy read at PC.
//
//go:nosplit
func (er *OpStack) InstOpPHP(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.InstOpPHP1
}

// InstOpPHP1 is T3 of PHP: pushes P with B and bit 5 set, S-1.
//
//go:nosplit
func (er *OpStack) InstOpPHP1(cpu *CPU) {
	data := cpu.pushFlags(true)
	cpu.bus.Write((uint16(cpu.sp)&0xff)|stackAddr, data)
	cpu.sp--
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpPLP is T2 of PLP ($28): dummy read at PC.
//
//go:nosplit
func (er *OpStack) InstOpPLP(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.InstOpPLP1
}

// InstOpPLP1 is T3 of PLP: dummy read of the stack at $0100+S, then S+1.
//
//go:nosplit
func (er *OpStack) InstOpPLP1(cpu *CPU) {
	if _, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr); !ok {
		return
	}
	cpu.sp++
	cpu.next = er.InstOpPLP2
}

// InstOpPLP2 is T4 of PLP: pulls P from $0100+S (B and bit 5 are not stored). A change
// of I affects interrupt recognition only after the next instruction:
// OpFlagIrqDisabled / OpFlagIrqEnabled tell the next InstOpINI to use the old value.
//
//go:nosplit
func (er *OpStack) InstOpPLP2(cpu *CPU) {
	data, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr)
	if !ok {
		return
	}
	iFlagPrev := cpu.iFlag
	cpu.popFlags(data)
	if iFlagPrev == 0 && cpu.iFlag != 0 {
		cpu.opFlags |= OpFlagIrqDisabled
	} else if iFlagPrev != 0 && cpu.iFlag == 0 {
		cpu.opFlags |= OpFlagIrqEnabled
	}
	cpu.next = er.cu.GetInstOpINI()
}
