package mos6510_rev1

// OpLoad represents a load operation tied to a control unit.
type OpLoad struct {
	cu *ControlUnit
}

// NewOpLoad creates an OpLoad bound to the given control unit.
func NewOpLoad(cu *ControlUnit) *OpLoad {
	return &OpLoad{cu: cu}
}

// InstApZER implements T2 of zero-page instructions (loads, stores, ALU ops, NOP zp): reads the zero-page
// address at PC, PC++, ar = $00xx; the operation runs at T3.
//
//go:nosplit
func (er *OpLoad) InstApZER(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = cpu.opTable[cpu.op]
}

// InstApZERx implements T2 of zp,X (non-RMW): reads the zero-page base address at PC, PC++, ar = base.
//
//go:nosplit
func (er *OpLoad) InstApZERx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microApZERx1
}

// microApZERx1 implements T3 of zp,X: dummy read at the unindexed base address ar, then ar = (base+X) & $FF
// (wraps within page 0); the operation runs at T4.
//
//go:nosplit
func (er *OpLoad) microApZERx1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar = (cpu.ar + uint16(cpu.x)) & 0xff
	cpu.next = cpu.opTable[cpu.op]
}

// InstApZERy implements T2 of zp,Y (LDX/LAX/STX/SAX zp,Y): reads the zero-page base address at PC, PC++, ar = base.
//
//go:nosplit
func (er *OpLoad) InstApZERy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microApZERy1
}

// microApZERy1 implements T3 of zp,Y: dummy read at the unindexed base address ar, then ar = (base+Y) & $FF
// (wraps within page 0); the operation runs at T4.
//
//go:nosplit
func (er *OpLoad) microApZERy1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar = (cpu.ar + uint16(cpu.y)) & 0xff
	cpu.next = cpu.opTable[cpu.op]
}

// InstApABS implements T2 of absolute (non-RMW) instructions: reads the address low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *OpLoad) InstApABS(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microApABS1
}

// microApABS1 implements T3 of absolute: reads the address high byte at PC, PC++, ar |= high<<8;
// the operation runs at T4.
//
//go:nosplit
func (er *OpLoad) microApABS1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = cpu.ar | (uint16(data) << 8)
	cpu.next = cpu.opTable[cpu.op]
}

// InstApABSx implements T2 of abs,X with a fixed 5-cycle timing (STA abs,X and SHY): reads the base low byte
// at PC, PC++, ar = low.
//
//go:nosplit
func (er *OpLoad) InstApABSx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microApABSx1
}

// microApABSx1 implements T3 of abs,X (fixed timing): reads the base high byte at PC, PC++, ar2 = high,
// ar = high:(low+X)&$FF (carry not applied); continues to microApABSx3 if the page was crossed, else microApABSx2.
//
//go:nosplit
func (er *OpLoad) microApABSx1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	z := cpu.ar + uint16(cpu.x)
	cpu.ar = (z & 0xff) | (cpu.ar2 << 8)
	if z < stackAddr {
		cpu.next = er.microApABSx2
	} else {
		cpu.next = er.microApABSx3
	}
}

// microApABSx2 implements T4 of abs,X, no page crossed: dummy read at ar, which is already the final address;
// the operation runs at T5.
//
//go:nosplit
func (er *OpLoad) microApABSx2(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = cpu.opTable[cpu.op]
}

// microApABSx3 implements T4 of abs,X, page crossed: dummy read at the unfixed address ar, then fixes the high
// byte (ar += $100); the operation runs at T5.
//
//go:nosplit
func (er *OpLoad) microApABSx3(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = cpu.opTable[cpu.op]
}

// InstApABSy implements T2 of abs,Y with a fixed 5-cycle timing (STA abs,Y, SHS, SHX, SHA abs,Y): reads the
// base low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *OpLoad) InstApABSy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microApABSy1
}

// microApABSy1 implements T3 of abs,Y (fixed timing): reads the base high byte at PC, PC++, ar2 = high,
// ar = high:(low+Y)&$FF (carry not applied); continues to microApABSy3 if the page was crossed, else microApABSy2.
//
//go:nosplit
func (er *OpLoad) microApABSy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (cpu.ar2 << 8)
	if z < stackAddr {
		cpu.next = er.microApABSy2
	} else {
		cpu.next = er.microApABSy3
	}
}

// microApABSy2 implements T4 of abs,Y, no page crossed: dummy read at ar, which is already the final address;
// the operation runs at T5.
//
//go:nosplit
func (er *OpLoad) microApABSy2(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = cpu.opTable[cpu.op]
}

// microApABSy3 implements T4 of abs,Y, page crossed: dummy read at the unfixed address ar, then fixes the high
// byte (ar += $100); the operation runs at T5.
//
//go:nosplit
func (er *OpLoad) microApABSy3(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = cpu.opTable[cpu.op]
}

// InstApINDx implements T2 of (zp,X) (non-RMW loads, stores, ALU ops): reads the zero-page pointer at PC,
// PC++, ar2 = pointer.
//
//go:nosplit
func (er *OpLoad) InstApINDx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	cpu.next = er.microApINDx1
}

// microApINDx1 implements T3 of (zp,X): dummy read at the unindexed pointer ar2, then ar2 = (pointer+X) & $FF.
//
//go:nosplit
func (er *OpLoad) microApINDx1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar2); !ok {
		return
	}
	cpu.ar2 = (cpu.ar2 + uint16(cpu.x)) & 0xff
	cpu.next = er.microApINDx2
}

// microApINDx2 implements T4 of (zp,X): reads the effective address low byte from zero page at ar2, ar = low.
//
//go:nosplit
func (er *OpLoad) microApINDx2(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar2)
	if !ok {
		return
	}
	cpu.ar = uint16(data)
	cpu.next = er.microApINDx3
}

// microApINDx3 implements T5 of (zp,X): reads the effective address high byte at (ar2+1) & $FF (wraps within
// page 0), ar |= high<<8; the operation runs at T6.
//
//go:nosplit
func (er *OpLoad) microApINDx3(cpu *CPU) {
	data, ok := cpu.bus.Read((cpu.ar2 + 1) & 0xff)
	if !ok {
		return
	}
	cpu.ar = cpu.ar | (uint16(data) << 8)
	cpu.next = cpu.opTable[cpu.op]
}

// InstApINDy implements T2 of (zp),Y with a fixed 6-cycle timing (STA (zp),Y and SHA (zp),Y): reads the
// zero-page pointer at PC, PC++, ar2 = pointer.
//
//go:nosplit
func (er *OpLoad) InstApINDy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	cpu.next = er.microApINDy1
}

// microApINDy1 implements T3 of (zp),Y (fixed timing): reads the base address low byte from zero page at ar2, ar = low.
//
//go:nosplit
func (er *OpLoad) microApINDy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar2)
	if !ok {
		return
	}
	cpu.ar = uint16(data)
	cpu.next = er.microApINDy2
}

// microApINDy2 implements T4 of (zp),Y (fixed timing): reads the base high byte at (ar2+1) & $FF, ar2 = high,
// ar = high:(low+Y)&$FF (carry not applied); continues to microApINDy4 if the page was crossed, else microApINDy3.
//
//go:nosplit
func (er *OpLoad) microApINDy2(cpu *CPU) {
	data, ok := cpu.bus.Read((cpu.ar2 + 1) & 0xff)
	if !ok {
		return
	}
	cpu.ar2 = uint16(data)
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (cpu.ar2 << 8)
	if z < stackAddr {
		cpu.next = er.microApINDy3
	} else {
		cpu.next = er.microApINDy4
	}
}

// microApINDy3 implements T5 of (zp),Y, no page crossed: dummy read at ar, which is already the final address;
// the operation runs at T6.
//
//go:nosplit
func (er *OpLoad) microApINDy3(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = cpu.opTable[cpu.op]
}

// microApINDy4 implements T5 of (zp),Y, page crossed: dummy read at the unfixed address ar, then fixes the high
// byte (ar += $100); the operation runs at T6.
//
//go:nosplit
func (er *OpLoad) microApINDy4(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = cpu.opTable[cpu.op]
}

// InstAeABSx implements T2 of abs,X reads (LDA, LDY, ALU ops, NOP abs,X, ...) with a page-crossing penalty:
// reads the base low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *OpLoad) InstAeABSx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microAeABSx1
}

// microAeABSx1 implements T3 of abs,X reads: reads the base high byte at PC, PC++, ar = high:(low+X)&$FF.
// If no page was crossed the operation runs at T4 on ar, otherwise continues to microAeABSx2.
//
//go:nosplit
func (er *OpLoad) microAeABSx1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	z := cpu.ar + uint16(cpu.x)
	cpu.ar = (z & 0xff) | (uint16(data) << 8)
	if z < stackAddr {
		cpu.next = cpu.opTable[cpu.op]
	} else {
		cpu.next = er.microAeABSx2
	}
}

// microAeABSx2 implements T4 of abs,X reads, page crossed only: dummy read at the unfixed address ar, then fixes
// the high byte (ar += $100); the operation runs at T5.
//
//go:nosplit
func (er *OpLoad) microAeABSx2(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = cpu.opTable[cpu.op]
}

// InstAeABSy implements T2 of abs,Y reads (LDA, LDX, LAX, LAS, ALU ops) with a page-crossing penalty: reads
// the base low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *OpLoad) InstAeABSy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microAeABSy1
}

// microAeABSy1 implements T3 of abs,Y reads: reads the base high byte at PC, PC++, ar = high:(low+Y)&$FF.
// If no page was crossed the operation runs at T4 on ar, otherwise continues to microAeABSy2.
//
//go:nosplit
func (er *OpLoad) microAeABSy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (uint16(data) << 8)
	if z < stackAddr {
		cpu.next = cpu.opTable[cpu.op]
	} else {
		cpu.next = er.microAeABSy2
	}
}

// microAeABSy2 implements T4 of abs,Y reads, page crossed only: dummy read at the unfixed address ar, then fixes
// the high byte (ar += $100); the operation runs at T5.
//
//go:nosplit
func (er *OpLoad) microAeABSy2(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = cpu.opTable[cpu.op]
}

// InstAeINDy implements T2 of (zp),Y reads (LDA, LAX, ALU ops) with a page-crossing penalty: reads the
// zero-page pointer at PC, PC++, ar2 = pointer.
//
//go:nosplit
func (er *OpLoad) InstAeINDy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	cpu.next = er.microAeINDy1
}

// microAeINDy1 implements T3 of (zp),Y reads: reads the base address low byte from zero page at ar2, ar = low.
//
//go:nosplit
func (er *OpLoad) microAeINDy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar2)
	if !ok {
		return
	}
	cpu.ar = uint16(data)
	cpu.next = er.microAeINDy2
}

// microAeINDy2 implements T4 of (zp),Y reads: reads the base high byte at (ar2+1) & $FF, ar = high:(low+Y)&$FF.
// If no page was crossed the operation runs at T5 on ar, otherwise continues to microAeINDy3.
//
//go:nosplit
func (er *OpLoad) microAeINDy2(cpu *CPU) {
	data, ok := cpu.bus.Read((cpu.ar2 + 1) & 0xff)
	if !ok {
		return
	}
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (uint16(data) << 8)
	if z < stackAddr {
		cpu.next = cpu.opTable[cpu.op]
	} else {
		cpu.next = er.microAeINDy3
	}
}

// microAeINDy3 implements T5 of (zp),Y reads, page crossed only: dummy read at the unfixed address ar, then fixes
// the high byte (ar += $100); the operation runs at T6.
//
//go:nosplit
func (er *OpLoad) microAeINDy3(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = cpu.opTable[cpu.op]
}

// InstMpZER implements T2 of zero-page read-modify-write instructions: reads the zero-page address at PC,
// PC++, ar = $00xx; continues to microOpRMW.
//
//go:nosplit
func (er *OpLoad) InstMpZER(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microOpRMW
}

// InstMpZERx implements T2 of zp,X read-modify-write: reads the zero-page base address at PC, PC++, ar = base.
//
//go:nosplit
func (er *OpLoad) InstMpZERx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microMpZERx1
}

// microMpZERx1 implements T3 of zp,X RMW: dummy read at the unindexed base address ar, then ar = (base+X) & $FF
// (wraps within page 0); continues to microOpRMW.
//
//go:nosplit
func (er *OpLoad) microMpZERx1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar = (cpu.ar + uint16(cpu.x)) & 0xff
	cpu.next = er.microOpRMW
}

// InstMpABS implements T2 of absolute read-modify-write: reads the address low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *OpLoad) InstMpABS(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microMpABS1
}

// microMpABS1 implements T3 of absolute RMW: reads the address high byte at PC, PC++, ar |= high<<8;
// continues to microOpRMW.
//
//go:nosplit
func (er *OpLoad) microMpABS1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = cpu.ar | (uint16(data) << 8)
	cpu.next = er.microOpRMW
}

// InstMpABSx implements T2 of abs,X read-modify-write: reads the base low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *OpLoad) InstMpABSx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microMpABSx1
}

// microMpABSx1 implements T3 of abs,X RMW: reads the base high byte at PC, PC++, ar = high:(low+X)&$FF
// (carry not applied); continues to microMpABSx3 if the page was crossed, else microMpABSx2.
//
//go:nosplit
func (er *OpLoad) microMpABSx1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	z := cpu.ar + uint16(cpu.x)
	cpu.ar = (z & 0xff) | (uint16(data) << 8)
	if z < stackAddr {
		cpu.next = er.microMpABSx2
	} else {
		cpu.next = er.microMpABSx3
	}
}

// microMpABSx2 implements T4 of abs,X RMW, no page crossed: dummy read at ar, which is already the final
// address; continues to microOpRMW.
//
//go:nosplit
func (er *OpLoad) microMpABSx2(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = er.microOpRMW
}

// microMpABSx3 implements T4 of abs,X RMW, page crossed: dummy read at the unfixed address ar, then fixes the
// high byte (ar += $100); continues to microOpRMW.
//
//go:nosplit
func (er *OpLoad) microMpABSx3(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = er.microOpRMW
}

// InstMpABSy implements T2 of abs,Y read-modify-write (undocumented SLO/RLA/SRE/RRA/DCP/ISC): reads the base
// low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *OpLoad) InstMpABSy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.microMpABSy1
}

// microMpABSy1 implements T3 of abs,Y RMW: reads the base high byte at PC, PC++, ar = high:(low+Y)&$FF
// (carry not applied); continues to microMpABSy3 if the page was crossed, else microMpABSy2.
//
//go:nosplit
func (er *OpLoad) microMpABSy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (uint16(data) << 8)
	if z < stackAddr {
		cpu.next = er.microMpABSy2
	} else {
		cpu.next = er.microMpABSy3
	}
}

// microMpABSy2 implements T4 of abs,Y RMW, no page crossed: dummy read at ar, which is already the final
// address; continues to microOpRMW.
//
//go:nosplit
func (er *OpLoad) microMpABSy2(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = er.microOpRMW
}

// microMpABSy3 implements T4 of abs,Y RMW, page crossed: dummy read at the unfixed address ar, then fixes the
// high byte (ar += $100); continues to microOpRMW.
//
//go:nosplit
func (er *OpLoad) microMpABSy3(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = er.microOpRMW
}

// InstMpINDx implements T2 of (zp,X) read-modify-write (undocumented): reads the zero-page pointer at PC,
// PC++, ar2 = pointer.
//
//go:nosplit
func (er *OpLoad) InstMpINDx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	cpu.next = er.microMpINDx1
}

// microMpINDx1 implements T3 of (zp,X) RMW: dummy read at the unindexed pointer ar2, then ar2 = (pointer+X) & $FF.
//
//go:nosplit
func (er *OpLoad) microMpINDx1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar2); !ok {
		return
	}
	cpu.ar2 = (cpu.ar2 + uint16(cpu.x)) & 0xff
	cpu.next = er.microMpINDx2
}

// microMpINDx2 implements T4 of (zp,X) RMW: reads the effective address low byte from zero page at ar2, ar = low.
//
//go:nosplit
func (er *OpLoad) microMpINDx2(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar2)
	if !ok {
		return
	}
	cpu.ar = uint16(data)
	cpu.next = er.microMpINDx3
}

// microMpINDx3 implements T5 of (zp,X) RMW: reads the effective address high byte at (ar2+1) & $FF (wraps
// within page 0), ar |= high<<8; continues to microOpRMW.
//
//go:nosplit
func (er *OpLoad) microMpINDx3(cpu *CPU) {
	data, ok := cpu.bus.Read((cpu.ar2 + 1) & 0xff)
	if !ok {
		return
	}
	cpu.ar = cpu.ar | (uint16(data) << 8)
	cpu.next = er.microOpRMW
}

// InstMpINDy implements T2 of (zp),Y read-modify-write (undocumented): reads the zero-page pointer at PC,
// PC++, ar2 = pointer.
//
//go:nosplit
func (er *OpLoad) InstMpINDy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	cpu.next = er.microMpINDy1
}

// microMpINDy1 implements T3 of (zp),Y RMW: reads the base address low byte from zero page at ar2, ar = low.
//
//go:nosplit
func (er *OpLoad) microMpINDy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar2)
	if !ok {
		return
	}
	cpu.ar = uint16(data)
	cpu.next = er.microMpINDy2
}

// microMpINDy2 implements T4 of (zp),Y RMW: reads the base high byte at (ar2+1) & $FF, ar = high:(low+Y)&$FF
// (carry not applied); continues to microMpINDy4 if the page was crossed, else microMpINDy3.
//
//go:nosplit
func (er *OpLoad) microMpINDy2(cpu *CPU) {
	data, ok := cpu.bus.Read((cpu.ar2 + 1) & 0xff)
	if !ok {
		return
	}
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (uint16(data) << 8)
	if z < stackAddr {
		cpu.next = er.microMpINDy3
	} else {
		cpu.next = er.microMpINDy4
	}
}

// microMpINDy3 implements T5 of (zp),Y RMW, no page crossed: dummy read at ar, which is already the final
// address; continues to microOpRMW.
//
//go:nosplit
func (er *OpLoad) microMpINDy3(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = er.microOpRMW
}

// microMpINDy4 implements T5 of (zp),Y RMW, page crossed: dummy read at the unfixed address ar, then fixes the
// high byte (ar += $100); continues to microOpRMW.
//
//go:nosplit
func (er *OpLoad) microMpINDy4(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = er.microOpRMW
}

// microOpRMW implements the first common RMW cycle after any InstMp* mode: real read of the operand at ar into
// the rmw buffer.
//
//go:nosplit
func (er *OpLoad) microOpRMW(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.rmw = data
	cpu.next = er.microOpRMW1
}

// microOpRMW1 implements the second common RMW cycle: dummy write of the unmodified rmw value back to ar; the
// opcode's operation (opTable) then modifies it and performs the final write.
//
//go:nosplit
func (er *OpLoad) microOpRMW1(cpu *CPU) {
	cpu.bus.Write(cpu.ar, cpu.rmw)
	cpu.next = cpu.opTable[cpu.op]
}

// OpLDA is the last cycle of LDA with a memory operand: reads ar into A and sets N/Z.
//
//go:nosplit
func (er *OpLoad) OpLDA(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.a = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.cu.GetOpINI()
}

// InstOiLDA is T2 of LDA #imm: reads the immediate at PC, PC++, loads it into A and sets N/Z.
//
//go:nosplit
func (er *OpLoad) InstOiLDA(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.a = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.cu.GetOpINI()
}

// OpLDX is the last cycle of LDX with a memory operand: reads ar into X and sets N/Z.
//
//go:nosplit
func (er *OpLoad) OpLDX(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.x = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.cu.GetOpINI()
}

// InstOiLDX is T2 of LDX #imm: reads the immediate at PC, PC++, loads it into X and sets N/Z.
//
//go:nosplit
func (er *OpLoad) InstOiLDX(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.x = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.cu.GetOpINI()
}

// OpLDY is the last cycle of LDY with a memory operand: reads ar into Y and sets N/Z.
//
//go:nosplit
func (er *OpLoad) OpLDY(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.y = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.cu.GetOpINI()
}

// InstOiLDY is T2 of LDY #imm: reads the immediate at PC, PC++, loads it into Y and sets N/Z.
//
//go:nosplit
func (er *OpLoad) InstOiLDY(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.y = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.cu.GetOpINI()
}

// Store

// OpSTA is the last cycle of STA: writes A to ar.
//
//go:nosplit
func (er *OpLoad) OpSTA(cpu *CPU) {
	cpu.bus.Write(cpu.ar, cpu.a)
	cpu.next = er.cu.GetOpINI()
}

// OpSTX is the last cycle of STX: writes X to ar.
//
//go:nosplit
func (er *OpLoad) OpSTX(cpu *CPU) {
	cpu.bus.Write(cpu.ar, cpu.x)
	cpu.next = er.cu.GetOpINI()
}

// OpSTY is the last cycle of STY: writes Y to ar.
//
//go:nosplit
func (er *OpLoad) OpSTY(cpu *CPU) {
	cpu.bus.Write(cpu.ar, cpu.y)
	cpu.next = er.cu.GetOpINI()
}
