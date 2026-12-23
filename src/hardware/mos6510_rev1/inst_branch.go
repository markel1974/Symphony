package mos6510_rev1

// Jump - Branch

// JMP absolute ($4C), 3 cycles

// OpBranch implements branch and jump instruction micro-operations for a CPU control unit.
type OpBranch struct {
	cu *ControlUnit
}

// NewOpBranch creates an OpBranch bound to the provided control unit.
func NewOpBranch(cu *ControlUnit) *OpBranch {
	return &OpBranch{cu: cu}
}

// OpJMP is JMP abs T2: reads the target low byte at PC into ar, PC+1.
//
//go:nosplit
func (er *OpBranch) OpJMP(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microOpJMP1
}

// OpJMP1 is JMP abs T3: reads the target high byte at PC and loads PC = high:ar (PC is not incremented).
//
//go:nosplit
func (er *OpBranch) microOpJMP1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc = (uint16(data) << 8) | cpu.ar
	cpu.next = er.cu.GetOpINI()
}

// JMP indirect ($6C), 5 cycles: InstApABS (T2-T3) fetches the pointer into ar, then:

// InstOiJMP is JMP (ind) T4: reads the target low byte at the pointer address ar into PC.
//
//go:nosplit
func (er *OpBranch) InstOiJMP(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.pc = uint16(data)
	cpu.next = er.microOiJMP1
}

// InstOiJMP1 is JMP (ind) T5: reads the target high byte into PC bits 15-8. The pointer low byte wraps
// without carry (NMOS bug): for JMP ($xxFF) the high byte is read from $xx00, not $(xx+1)00.
//
//go:nosplit
func (er *OpBranch) microOiJMP1(cpu *CPU) {
	data, ok := cpu.bus.Read(((cpu.ar + 1) & 0xff) | (cpu.ar & 0xff00))
	if !ok {
		return
	}
	cpu.pc |= uint16(data) << 8
	cpu.next = er.cu.GetOpINI()
}

// JSR ($20), 6 cycles

// OpJSR is JSR T2: reads the target low byte at PC into ar, PC+1.
//
//go:nosplit
func (er *OpBranch) OpJSR(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microOpJSR1
}

// OpJSR1 is JSR T3: dummy read at the current stack address $0100+SP (SP unchanged).
//
//go:nosplit
func (er *OpBranch) microOpJSR1(cpu *CPU) {
	if _, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr); !ok {
		return
	}
	cpu.next = er.microOpJSR2
}

// OpJSR2 is JSR T4: pushes PCH (PC points at the operand high byte, i.e. return address - 1), SP-1.
//
//go:nosplit
func (er *OpBranch) microOpJSR2(cpu *CPU) {
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, uint8(cpu.pc>>8))
	cpu.sp--
	cpu.next = er.microOpJSR3
}

// OpJSR3 is JSR T5: pushes PCL, SP-1.
//
//go:nosplit
func (er *OpBranch) microOpJSR3(cpu *CPU) {
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, uint8(cpu.pc))
	cpu.sp--
	cpu.next = er.microOpJSR4
}

// OpJSR4 is JSR T6: reads the target high byte at PC and jumps to high:ar.
//
//go:nosplit
func (er *OpBranch) microOpJSR4(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.pc = cpu.ar | (uint16(data) << 8)
	cpu.next = er.cu.GetOpINI()
}

// RTS ($60), 6 cycles

// OpRTS is RTS T2: dummy read at PC (PC not incremented).
//
//go:nosplit
func (er *OpBranch) OpRTS(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.microOpRTS1
}

// OpRTS1 is RTS T3: dummy read at $0100+SP, then SP+1.
//
//go:nosplit
func (er *OpBranch) microOpRTS1(cpu *CPU) {
	if _, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr); !ok {
		return
	}
	cpu.sp++
	cpu.next = er.microOpRTS2
}

// OpRTS2 is RTS T4: pulls PCL from $0100+SP, SP+1.
//
//go:nosplit
func (er *OpBranch) microOpRTS2(cpu *CPU) {
	data, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr)
	if !ok {
		return
	}
	cpu.pc = uint16(data)
	cpu.sp++
	cpu.next = er.microOpRTS3
}

// OpRTS3 is RTS T5: pulls PCH from $0100+SP (SP left pointing at the last pulled byte).
//
//go:nosplit
func (er *OpBranch) microOpRTS3(cpu *CPU) {
	data, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr)
	if !ok {
		return
	}
	cpu.pc |= uint16(data) << 8
	cpu.next = er.microOpRTS4
}

// OpRTS4 is RTS T6: dummy read at the pulled address (JSR pushed return address - 1), then PC+1.
//
//go:nosplit
func (er *OpBranch) microOpRTS4(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.pc++
	cpu.next = er.cu.GetOpINI()
}

// RTI ($40), 6 cycles

// OpRTI is RTI T2: dummy read at PC (PC not incremented).
//
//go:nosplit
func (er *OpBranch) OpRTI(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.microOpRTI1
}

// OpRTI1 is RTI T3: dummy read at $0100+SP, then SP+1.
//
//go:nosplit
func (er *OpBranch) microOpRTI1(cpu *CPU) {
	if _, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr); !ok {
		return
	}
	cpu.sp++
	cpu.next = er.microOpRTI2
}

// OpRTI2 is RTI T4: pulls P from $0100+SP (via popFlags), SP+1.
//
//go:nosplit
func (er *OpBranch) microOpRTI2(cpu *CPU) {
	data, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr)
	if !ok {
		return
	}
	cpu.popFlags(data)
	cpu.sp++
	cpu.next = er.microOpRTI3
}

// OpRTI3 is RTI T5: pulls PCL from $0100+SP, SP+1.
//
//go:nosplit
func (er *OpBranch) microOpRTI3(cpu *CPU) {
	data, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr)
	if !ok {
		return
	}
	cpu.pc = uint16(data)
	cpu.sp++
	cpu.next = er.microOpRTI4
}

// OpRTI4 is RTI T6: pulls PCH from $0100+SP (SP not incremented). Unlike RTS, PC is used as pulled.
//
//go:nosplit
func (er *OpBranch) microOpRTI4(cpu *CPU) {
	data, ok := cpu.bus.Read(uint16(cpu.sp) | stackAddr)
	if !ok {
		return
	}
	cpu.pc |= uint16(data) << 8
	cpu.next = er.cu.GetOpINI()
}

// BRK ($00), 7 cycles

// OpBRK is BRK T2: reads the padding byte at PC and discards it, PC+1 (so PC+2 is pushed).
//
//go:nosplit
func (er *OpBranch) OpBRK(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.pc++
	cpu.next = er.microOpBRK1
}

// OpBRK1 is BRK T3: pushes PCH, SP-1.
//
//go:nosplit
func (er *OpBranch) microOpBRK1(cpu *CPU) {
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, uint8(cpu.pc>>8))
	cpu.sp--
	cpu.next = er.microOpBRK2
}

// OpBRK2 is BRK T4: pushes PCL, SP-1.
//
//go:nosplit
func (er *OpBranch) microOpBRK2(cpu *CPU) {
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, uint8(cpu.pc))
	cpu.sp--
	cpu.next = er.microOpBRK3
}

// OpBRK3 is BRK T5: pushes P with B set, SP-1, sets I. If an NMI is pending it is acknowledged
// here and the vector fetch is hijacked to $FFFA/$FFFB (OpNMI5); otherwise continues with $FFFE.
//
//go:nosplit
func (er *OpBranch) microOpBRK3(cpu *CPU) {
	data := cpu.pushFlags(true)
	cpu.bus.Write((uint16(cpu.sp)&0xff)|stackAddr, data)
	cpu.sp--
	cpu.iFlag = 1
	if cpu.interrupts.HasNMI() {
		cpu.interrupts.ClearNMI()              // Simulate an edge-triggered input
		cpu.next = er.cu.GetOpNMIResetVector() // Jump to NMI sequence
	} else {
		cpu.next = er.microOpBRK4
	}
}

// OpBRK4 is BRK T6: reads the IRQ/BRK vector low byte at $FFFE into PC.
//
//go:nosplit
func (er *OpBranch) microOpBRK4(cpu *CPU) {
	data, ok := cpu.bus.Read(0xfffe)
	if !ok {
		return
	}
	cpu.pc = uint16(data)
	cpu.next = er.microOpBRK5
}

// OpBRK5 is BRK T7: reads the vector high byte at $FFFF into PC bits 15-8.
//
//go:nosplit
func (er *OpBranch) microOpBRK5(cpu *CPU) {
	data, ok := cpu.bus.Read(0xffff)
	if !ok {
		return
	}
	cpu.pc |= uint16(data) << 8
	cpu.next = er.cu.GetOpINI()
}

// Conditional branches: 2 cycles if not taken, 3 if taken without page crossing, 4 with page crossing.
// T2 reads the offset at PC, PC+1; if taken, computeBranch puts the target in ar and selects the
// continuation OpBRAnp / OpBRAfp / OpBRAbp, otherwise the next cycle is the opcode fetch.

// OpBCS is BCS T2: reads the offset; branches if C is set.
//
//go:nosplit
func (er *OpBranch) OpBCS(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	if cpu.cFlag == 0 {
		cpu.next = er.cu.GetOpINI()
	} else {
		cpu.next = cpu.computeBranch(data)
	}
}

// OpBCC is BCC T2: reads the offset; branches if C is clear.
//
//go:nosplit
func (er *OpBranch) OpBCC(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	if cpu.cFlag != 0 {
		cpu.next = er.cu.GetOpINI()
	} else {
		cpu.next = cpu.computeBranch(data)
	}
}

// OpBEQ is BEQ T2: reads the offset; branches if Z is set (zFlag == 0).
//
//go:nosplit
func (er *OpBranch) OpBEQ(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	if cpu.zFlag != 0 {
		cpu.next = er.cu.GetOpINI()
	} else {
		cpu.next = cpu.computeBranch(data)
	}
}

// OpBNE is BNE T2: reads the offset; branches if Z is clear (zFlag != 0).
//
//go:nosplit
func (er *OpBranch) OpBNE(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	if cpu.zFlag == 0 {
		cpu.next = er.cu.GetOpINI()
	} else {
		cpu.next = cpu.computeBranch(data)
	}
}

// OpBVS is BVS T2: reads the offset; branches if V is set.
//
//go:nosplit
func (er *OpBranch) OpBVS(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	if cpu.vFlag == 0 {
		cpu.next = er.cu.GetOpINI()
	} else {
		cpu.next = cpu.computeBranch(data)
	}
}

// OpBVC is BVC T2: reads the offset; branches if V is clear.
//
//go:nosplit
func (er *OpBranch) OpBVC(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	if cpu.vFlag != 0 {
		cpu.next = er.cu.GetOpINI()
	} else {
		cpu.next = cpu.computeBranch(data)
	}
}

// OpBMI is BMI T2: reads the offset; branches if N is set (nFlag bit 7).
//
//go:nosplit
func (er *OpBranch) OpBMI(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	if (cpu.nFlag & 0x80) == 0 {
		cpu.next = er.cu.GetOpINI()
	} else {
		cpu.next = cpu.computeBranch(data)
	}
}

// OpBPL is BPL T2: reads the offset; branches if N is clear (nFlag bit 7).
//
//go:nosplit
func (er *OpBranch) OpBPL(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	if (cpu.nFlag & 0x80) != 0 {
		cpu.next = er.cu.GetOpINI()
	} else {
		cpu.next = cpu.computeBranch(data)
	}
}

// OpBRAnp is taken-branch T3, no page crossing: dummy read at PC (the next opcode), PC = target (ar).
// Sets OpFlagIntDelayed: as on the real 6502, a taken branch that does not cross a page delays
// interrupt recognition by one instruction.
//
//go:nosplit
func (er *OpBranch) OpBRAnp(cpu *CPU) {
	// No page crossed
	cpu.opFlags |= OpFlagIntDelayed
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.pc = cpu.ar
	cpu.next = er.cu.GetOpINI()
}

// OpBRAbp is taken-branch T3, backward branch crossing a page: dummy read at PC (the next opcode),
// PC = target (ar).
//
//go:nosplit
func (er *OpBranch) OpBRAbp(cpu *CPU) {
	// Page crossed (branch backwards)
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.pc = cpu.ar
	cpu.next = er.microOpBRAbp1
}

// OpBRAbp1 is taken-branch T4 (backward, page crossed): dummy read at the not-yet-fixed address
// target+$100 (old PCH, new PCL) while the high byte is corrected.
//
//go:nosplit
func (er *OpBranch) microOpBRAbp1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc + stackAddr); !ok {
		return
	}
	cpu.next = er.cu.GetOpINI()
}

// OpBRAfp is taken-branch T3, forward branch crossing a page: dummy read at PC (the next opcode),
// PC = target (ar).
//
//go:nosplit
func (er *OpBranch) OpBRAfp(cpu *CPU) {
	// Page crossed (branch forwards)
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.pc = cpu.ar
	cpu.next = er.microOpBRAfp1
}

// OpBRAfp1 is taken-branch T4 (forward, page crossed): dummy read at the not-yet-fixed address
// target-$100 (old PCH, new PCL) while the high byte is corrected.
//
//go:nosplit
func (er *OpBranch) microOpBRAfp1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc - stackAddr); !ok {
		return
	}
	cpu.next = er.cu.GetOpINI()
}
