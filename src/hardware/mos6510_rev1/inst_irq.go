package mos6510_rev1

// OpIrq handles interrupt request operations.
type OpIrq struct {
	cu *ControlUnit
}

// NewOpIrq creates an OpIrq operation bound to the given control unit.
func NewOpIrq(cu *ControlUnit) *OpIrq {
	return &OpIrq{cu: cu}
}

// InstOpIRQ is T1 of the IRQ sequence (7 cycles, entered from InstOpINI instead of
// the opcode fetch): dummy read at PC, PC not incremented.
//
//go:nosplit
func (er *OpIrq) InstOpIRQ(cpu *CPU) {
	//internal operation
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.InstOpIRQ1
}

// InstOpIRQ1 is T2: dummy read at PC.
//
//go:nosplit
func (er *OpIrq) InstOpIRQ1(cpu *CPU) {
	//internal operation
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.next = er.InstOpIRQ2
}

// InstOpIRQ2 is T3: pushes PCH ($0100+S), S-1.
//
//go:nosplit
func (er *OpIrq) InstOpIRQ2(cpu *CPU) {
	//push return address high byte onto stack
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, uint8(cpu.pc>>8))
	cpu.sp--
	cpu.next = er.InstOpIRQ3
}

// InstOpIRQ3 is T4: pushes PCL, S-1.
//
//go:nosplit
func (er *OpIrq) InstOpIRQ3(cpu *CPU) {
	//push return address low byte onto stack
	cpu.bus.Write(uint16(cpu.sp)|stackAddr, uint8(cpu.pc))
	cpu.sp--
	cpu.next = er.InstOpIRQ4
}

// InstOpIRQ4 is T5: pushes P with B clear, S-1, and sets I.
//
//go:nosplit
func (er *OpIrq) InstOpIRQ4(cpu *CPU) {
	//push status register onto stack
	data := cpu.pushFlags(false)
	cpu.bus.Write((uint16(cpu.sp)&0xff)|stackAddr, data)
	cpu.sp--
	cpu.iFlag = 1
	cpu.next = er.InstOpIRQ5
}

// InstOpIRQ5 is T6: reads the vector low byte at $FFFE into PCL.
//
//go:nosplit
func (er *OpIrq) InstOpIRQ5(cpu *CPU) {
	//get irq vector from 0xfffe
	data, ok := cpu.bus.Read(0xfffe)
	if !ok {
		return
	}
	cpu.pc = uint16(data)
	cpu.next = er.InstOpIRQ6
}

// InstOpIRQ6 is T7: reads the vector high byte at $FFFF into PCH; next is the
// opcode fetch of the handler.
//
//go:nosplit
func (er *OpIrq) InstOpIRQ6(cpu *CPU) {
	//get irq vector from 0xffff
	data, ok := cpu.bus.Read(0xffff)
	if !ok {
		return
	}
	cpu.pc |= uint16(data) << 8
	cpu.next = er.cu.GetInstOpINI()
}
