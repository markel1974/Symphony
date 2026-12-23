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
	cpu.next = er.InstOpNMI1
}

// InstOpNMI1 is T2: dummy read at PC.
//
//go:nosplit
func (er *OpNmi) InstOpNMI1(cpu *CPU) {
	//internal operation
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.InstOpNMI2
}

// InstOpNMI2 is T3: pushes PCH ($0100+S), S-1.
//
//go:nosplit
func (er *OpNmi) InstOpNMI2(cpu *CPU) {
	//push return address high byte onto stack
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, uint8(cpu.pc>>8))
	cpu.sp--
	cpu.next = er.InstOpNMI3
}

// InstOpNMI3 is T4: pushes PCL, S-1.
//
//go:nosplit
func (er *OpNmi) InstOpNMI3(cpu *CPU) {
	//push return address low byte onto stack
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, uint8(cpu.pc))
	cpu.sp--
	cpu.next = er.InstOpNMI4
}

// InstOpNMI4 is T5: pushes P with B clear, S-1, and sets I.
//
//go:nosplit
func (er *OpNmi) InstOpNMI4(cpu *CPU) {
	//push status register onto stack
	data := cpu.pushFlags(false)
	cpu.bus.Write((uint16(cpu.sp)&0xff)|stackAddr, data)
	cpu.sp--
	cpu.iFlag = 1
	cpu.next = er.InstOpNMI5
}

// InstOpNMI5 is T6: reads the vector low byte at $FFFA into PCL.
//
//go:nosplit
func (er *OpNmi) InstOpNMI5(cpu *CPU) {
	//get irq vector from 0xfffa
	data, ok := cpu.bus.Read(0xfffa)
	if !ok {
		return
	}
	cpu.pc = uint16(data)
	cpu.next = er.InstOpNMI6
}

// InstOpNMI6 is T7: reads the vector high byte at $FFFB into PCH; next is the
// opcode fetch of the handler.
//
//go:nosplit
func (er *OpNmi) InstOpNMI6(cpu *CPU) {
	//get irq vector from 0xfffb
	data, ok := cpu.bus.Read(0xfffb)
	if !ok {
		return
	}
	cpu.pc |= uint16(data) << 8
	cpu.next = er.cu.GetInstOpINI()
}
