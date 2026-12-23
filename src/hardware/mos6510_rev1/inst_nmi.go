package mos6510_rev1

// OpNmi represents a non-maskable interrupt operation handled by a control unit.
type OpNmi struct {
	cu *ControlUnit
}

// NewOpNmi creates an OpNmi using the provided control unit.
func NewOpNmi(cu *ControlUnit) *OpNmi {
	return &OpNmi{cu: cu}
}

// InstOpNMI is T1 of the NMI sequence (7 cycles, entered from InstOpINI instead of
// the opcode fetch): dummy read at PC, PC not incremented.
//
//go:nosplit
func (er *OpNmi) InstOpNMI(cpu *CPU) {
	//internal operation
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.microOpNMI1
}

// microOpNMI1 is T2: dummy read at PC.
//
//go:nosplit
func (er *OpNmi) microOpNMI1(cpu *CPU) {
	//internal operation
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.microOpNMI2
}

// microOpNMI2 is T3: pushes PCH ($0100+S), S-1.
//
//go:nosplit
func (er *OpNmi) microOpNMI2(cpu *CPU) {
	//push return address high byte onto stack
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, uint8(cpu.pc>>8))
	cpu.sp--
	cpu.next = er.microOpNMI3
}

// microOpNMI3 is T4: pushes PCL, S-1.
//
//go:nosplit
func (er *OpNmi) microOpNMI3(cpu *CPU) {
	//push return address low byte onto stack
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, uint8(cpu.pc))
	cpu.sp--
	cpu.next = er.microOpNMI4
}

// microOpNMI4 is T5: pushes P with B clear, S-1, and sets I.
//
//go:nosplit
func (er *OpNmi) microOpNMI4(cpu *CPU) {
	//push status register onto stack
	data := cpu.pushFlags(false)
	cpu.bus.Write((uint16(cpu.sp)&0xff)|stackAddr, data)
	cpu.sp--
	cpu.iFlag = 1
	cpu.next = er.microOpNMI5
}

// microOpNMI5 is T6: reads the vector low byte at $FFFA into PCL.
//
//go:nosplit
func (er *OpNmi) microOpNMI5(cpu *CPU) {
	//get irq vector from 0xfffa
	data, ok := cpu.bus.Read(0xfffa)
	if !ok {
		return
	}
	cpu.pc = uint16(data)
	cpu.next = er.microOpNMI6
}

// microOpNMI6 is T7: reads the vector high byte at $FFFB into PCH; next is the
// opcode fetch of the handler.
//
//go:nosplit
func (er *OpNmi) microOpNMI6(cpu *CPU) {
	//get irq vector from 0xfffb
	data, ok := cpu.bus.Read(0xfffb)
	if !ok {
		return
	}
	cpu.pc |= uint16(data) << 8
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpNMIResetVector reads the low byte of the NMI vector and advances the interrupt sequence.
func (er *OpNmi) InstOpNMIResetVector(cpu *CPU) {
	er.microOpNMI5(cpu)
}
