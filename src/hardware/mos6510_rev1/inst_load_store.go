package mos6510_rev1

// InstApZER implements T2 of zero-page instructions (loads, stores, ALU ops, NOP zp): reads the zero-page
// address at PC, PC++, ar = $00xx; the operation runs at T3.
//
//go:nosplit
func (er *ControlUnit) InstApZER(cpu *CPU) {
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
func (er *ControlUnit) InstApZERx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstApZERx1
}

// InstApZERx1 implements T3 of zp,X: dummy read at the unindexed base address ar, then ar = (base+X) & $FF
// (wraps within page 0); the operation runs at T4.
//
//go:nosplit
func (er *ControlUnit) InstApZERx1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar = (cpu.ar + uint16(cpu.x)) & 0xff
	cpu.next = cpu.opTable[cpu.op]
}

// InstApZERy implements T2 of zp,Y (LDX/LAX/STX/SAX zp,Y): reads the zero-page base address at PC, PC++, ar = base.
//
//go:nosplit
func (er *ControlUnit) InstApZERy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstApZERy1
}

// InstApZERy1 implements T3 of zp,Y: dummy read at the unindexed base address ar, then ar = (base+Y) & $FF
// (wraps within page 0); the operation runs at T4.
//
//go:nosplit
func (er *ControlUnit) InstApZERy1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar = (cpu.ar + uint16(cpu.y)) & 0xff
	cpu.next = cpu.opTable[cpu.op]
}

// InstApABS implements T2 of absolute (non-RMW) instructions: reads the address low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *ControlUnit) InstApABS(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstApABS1
}

// InstApABS1 implements T3 of absolute: reads the address high byte at PC, PC++, ar |= high<<8;
// the operation runs at T4.
//
//go:nosplit
func (er *ControlUnit) InstApABS1(cpu *CPU) {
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
func (er *ControlUnit) InstApABSx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstApABSx1
}

// InstApABSx1 implements T3 of abs,X (fixed timing): reads the base high byte at PC, PC++, ar2 = high,
// ar = high:(low+X)&$FF (carry not applied); continues to InstApABSx3 if the page was crossed, else InstApABSx2.
//
//go:nosplit
func (er *ControlUnit) InstApABSx1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	z := cpu.ar + uint16(cpu.x)
	cpu.ar = (z & 0xff) | (cpu.ar2 << 8)
	if z < stackAddr {
		cpu.next = er.InstApABSx2
	} else {
		cpu.next = er.InstApABSx3
	}
}

// InstApABSx2 implements T4 of abs,X, no page crossed: dummy read at ar, which is already the final address;
// the operation runs at T5.
//
//go:nosplit
func (er *ControlUnit) InstApABSx2(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = cpu.opTable[cpu.op]
}

// InstApABSx3 implements T4 of abs,X, page crossed: dummy read at the unfixed address ar, then fixes the high
// byte (ar += $100); the operation runs at T5.
//
//go:nosplit
func (er *ControlUnit) InstApABSx3(cpu *CPU) {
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
func (er *ControlUnit) InstApABSy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstApABSy1
}

// InstApABSy1 implements T3 of abs,Y (fixed timing): reads the base high byte at PC, PC++, ar2 = high,
// ar = high:(low+Y)&$FF (carry not applied); continues to InstApABSy3 if the page was crossed, else InstApABSy2.
//
//go:nosplit
func (er *ControlUnit) InstApABSy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (cpu.ar2 << 8)
	if z < stackAddr {
		cpu.next = er.InstApABSy2
	} else {
		cpu.next = er.InstApABSy3
	}
}

// InstApABSy2 implements T4 of abs,Y, no page crossed: dummy read at ar, which is already the final address;
// the operation runs at T5.
//
//go:nosplit
func (er *ControlUnit) InstApABSy2(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = cpu.opTable[cpu.op]
}

// InstApABSy3 implements T4 of abs,Y, page crossed: dummy read at the unfixed address ar, then fixes the high
// byte (ar += $100); the operation runs at T5.
//
//go:nosplit
func (er *ControlUnit) InstApABSy3(cpu *CPU) {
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
func (er *ControlUnit) InstApINDx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	cpu.next = er.InstApINDx1
}

// InstApINDx1 implements T3 of (zp,X): dummy read at the unindexed pointer ar2, then ar2 = (pointer+X) & $FF.
//
//go:nosplit
func (er *ControlUnit) InstApINDx1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar2); !ok {
		return
	}
	cpu.ar2 = (cpu.ar2 + uint16(cpu.x)) & 0xff
	cpu.next = er.InstApINDx2
}

// InstApINDx2 implements T4 of (zp,X): reads the effective address low byte from zero page at ar2, ar = low.
//
//go:nosplit
func (er *ControlUnit) InstApINDx2(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar2)
	if !ok {
		return
	}
	cpu.ar = uint16(data)
	cpu.next = er.InstApINDx3
}

// InstApINDx3 implements T5 of (zp,X): reads the effective address high byte at (ar2+1) & $FF (wraps within
// page 0), ar |= high<<8; the operation runs at T6.
//
//go:nosplit
func (er *ControlUnit) InstApINDx3(cpu *CPU) {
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
func (er *ControlUnit) InstApINDy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	cpu.next = er.InstApINDy1
}

// InstApINDy1 implements T3 of (zp),Y (fixed timing): reads the base address low byte from zero page at ar2, ar = low.
//
//go:nosplit
func (er *ControlUnit) InstApINDy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar2)
	if !ok {
		return
	}
	cpu.ar = uint16(data)
	cpu.next = er.InstApINDy2
}

// InstApINDy2 implements T4 of (zp),Y (fixed timing): reads the base high byte at (ar2+1) & $FF, ar2 = high,
// ar = high:(low+Y)&$FF (carry not applied); continues to InstApINDy4 if the page was crossed, else InstApINDy3.
//
//go:nosplit
func (er *ControlUnit) InstApINDy2(cpu *CPU) {
	data, ok := cpu.bus.Read((cpu.ar2 + 1) & 0xff)
	if !ok {
		return
	}
	cpu.ar2 = uint16(data)
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (cpu.ar2 << 8)
	if z < stackAddr {
		cpu.next = er.InstApINDy3
	} else {
		cpu.next = er.InstApINDy4
	}
}

// InstApINDy3 implements T5 of (zp),Y, no page crossed: dummy read at ar, which is already the final address;
// the operation runs at T6.
//
//go:nosplit
func (er *ControlUnit) InstApINDy3(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = cpu.opTable[cpu.op]
}

// InstApINDy4 implements T5 of (zp),Y, page crossed: dummy read at the unfixed address ar, then fixes the high
// byte (ar += $100); the operation runs at T6.
//
//go:nosplit
func (er *ControlUnit) InstApINDy4(cpu *CPU) {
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
func (er *ControlUnit) InstAeABSx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstAeABSx1
}

// InstAeABSx1 implements T3 of abs,X reads: reads the base high byte at PC, PC++, ar = high:(low+X)&$FF.
// If no page was crossed the operation runs at T4 on ar, otherwise continues to InstAeABSx2.
//
//go:nosplit
func (er *ControlUnit) InstAeABSx1(cpu *CPU) {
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
		cpu.next = er.InstAeABSx2
	}
}

// InstAeABSx2 implements T4 of abs,X reads, page crossed only: dummy read at the unfixed address ar, then fixes
// the high byte (ar += $100); the operation runs at T5.
//
//go:nosplit
func (er *ControlUnit) InstAeABSx2(cpu *CPU) {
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
func (er *ControlUnit) InstAeABSy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstAeABSy1
}

// InstAeABSy1 implements T3 of abs,Y reads: reads the base high byte at PC, PC++, ar = high:(low+Y)&$FF.
// If no page was crossed the operation runs at T4 on ar, otherwise continues to InstAeABSy2.
//
//go:nosplit
func (er *ControlUnit) InstAeABSy1(cpu *CPU) {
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
		cpu.next = er.InstAeABSy2
	}
}

// InstAeABSy2 implements T4 of abs,Y reads, page crossed only: dummy read at the unfixed address ar, then fixes
// the high byte (ar += $100); the operation runs at T5.
//
//go:nosplit
func (er *ControlUnit) InstAeABSy2(cpu *CPU) {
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
func (er *ControlUnit) InstAeINDy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	cpu.next = er.InstAeINDy1
}

// InstAeINDy1 implements T3 of (zp),Y reads: reads the base address low byte from zero page at ar2, ar = low.
//
//go:nosplit
func (er *ControlUnit) InstAeINDy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar2)
	if !ok {
		return
	}
	cpu.ar = uint16(data)
	cpu.next = er.InstAeINDy2
}

// InstAeINDy2 implements T4 of (zp),Y reads: reads the base high byte at (ar2+1) & $FF, ar = high:(low+Y)&$FF.
// If no page was crossed the operation runs at T5 on ar, otherwise continues to InstAeINDy3.
//
//go:nosplit
func (er *ControlUnit) InstAeINDy2(cpu *CPU) {
	data, ok := cpu.bus.Read((cpu.ar2 + 1) & 0xff)
	if !ok {
		return
	}
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (uint16(data) << 8)
	if z < stackAddr {
		cpu.next = cpu.opTable[cpu.op]
	} else {
		cpu.next = er.InstAeINDy3
	}
}

// InstAeINDy3 implements T5 of (zp),Y reads, page crossed only: dummy read at the unfixed address ar, then fixes
// the high byte (ar += $100); the operation runs at T6.
//
//go:nosplit
func (er *ControlUnit) InstAeINDy3(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = cpu.opTable[cpu.op]
}

// InstMpZER implements T2 of zero-page read-modify-write instructions: reads the zero-page address at PC,
// PC++, ar = $00xx; continues to InstOpRMW.
//
//go:nosplit
func (er *ControlUnit) InstMpZER(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstOpRMW
}

// InstMpZERx implements T2 of zp,X read-modify-write: reads the zero-page base address at PC, PC++, ar = base.
//
//go:nosplit
func (er *ControlUnit) InstMpZERx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstMpZERx1
}

// InstMpZERx1 implements T3 of zp,X RMW: dummy read at the unindexed base address ar, then ar = (base+X) & $FF
// (wraps within page 0); continues to InstOpRMW.
//
//go:nosplit
func (er *ControlUnit) InstMpZERx1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar = (cpu.ar + uint16(cpu.x)) & 0xff
	cpu.next = er.InstOpRMW
}

// InstMpABS implements T2 of absolute read-modify-write: reads the address low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *ControlUnit) InstMpABS(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstMpABS1
}

// InstMpABS1 implements T3 of absolute RMW: reads the address high byte at PC, PC++, ar |= high<<8;
// continues to InstOpRMW.
//
//go:nosplit
func (er *ControlUnit) InstMpABS1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = cpu.ar | (uint16(data) << 8)
	cpu.next = er.InstOpRMW
}

// InstMpABSx implements T2 of abs,X read-modify-write: reads the base low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *ControlUnit) InstMpABSx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstMpABSx1
}

// InstMpABSx1 implements T3 of abs,X RMW: reads the base high byte at PC, PC++, ar = high:(low+X)&$FF
// (carry not applied); continues to InstMpABSx3 if the page was crossed, else InstMpABSx2.
//
//go:nosplit
func (er *ControlUnit) InstMpABSx1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	z := cpu.ar + uint16(cpu.x)
	cpu.ar = (z & 0xff) | (uint16(data) << 8)
	if z < stackAddr {
		cpu.next = er.InstMpABSx2
	} else {
		cpu.next = er.InstMpABSx3
	}
}

// InstMpABSx2 implements T4 of abs,X RMW, no page crossed: dummy read at ar, which is already the final
// address; continues to InstOpRMW.
//
//go:nosplit
func (er *ControlUnit) InstMpABSx2(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = er.InstOpRMW
}

// InstMpABSx3 implements T4 of abs,X RMW, page crossed: dummy read at the unfixed address ar, then fixes the
// high byte (ar += $100); continues to InstOpRMW.
//
//go:nosplit
func (er *ControlUnit) InstMpABSx3(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = er.InstOpRMW
}

// InstMpABSy implements T2 of abs,Y read-modify-write (undocumented SLO/RLA/SRE/RRA/DCP/ISC): reads the base
// low byte at PC, PC++, ar = low.
//
//go:nosplit
func (er *ControlUnit) InstMpABSy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = er.InstMpABSy1
}

// InstMpABSy1 implements T3 of abs,Y RMW: reads the base high byte at PC, PC++, ar = high:(low+Y)&$FF
// (carry not applied); continues to InstMpABSy3 if the page was crossed, else InstMpABSy2.
//
//go:nosplit
func (er *ControlUnit) InstMpABSy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (uint16(data) << 8)
	if z < stackAddr {
		cpu.next = er.InstMpABSy2
	} else {
		cpu.next = er.InstMpABSy3
	}
}

// InstMpABSy2 implements T4 of abs,Y RMW, no page crossed: dummy read at ar, which is already the final
// address; continues to InstOpRMW.
//
//go:nosplit
func (er *ControlUnit) InstMpABSy2(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = er.InstOpRMW
}

// InstMpABSy3 implements T4 of abs,Y RMW, page crossed: dummy read at the unfixed address ar, then fixes the
// high byte (ar += $100); continues to InstOpRMW.
//
//go:nosplit
func (er *ControlUnit) InstMpABSy3(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = er.InstOpRMW
}

// InstMpINDx implements T2 of (zp,X) read-modify-write (undocumented): reads the zero-page pointer at PC,
// PC++, ar2 = pointer.
//
//go:nosplit
func (er *ControlUnit) InstMpINDx(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	cpu.next = er.InstMpINDx1
}

// InstMpINDx1 implements T3 of (zp,X) RMW: dummy read at the unindexed pointer ar2, then ar2 = (pointer+X) & $FF.
//
//go:nosplit
func (er *ControlUnit) InstMpINDx1(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar2); !ok {
		return
	}
	cpu.ar2 = (cpu.ar2 + uint16(cpu.x)) & 0xff
	cpu.next = er.InstMpINDx2
}

// InstMpINDx2 implements T4 of (zp,X) RMW: reads the effective address low byte from zero page at ar2, ar = low.
//
//go:nosplit
func (er *ControlUnit) InstMpINDx2(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar2)
	if !ok {
		return
	}
	cpu.ar = uint16(data)
	cpu.next = er.InstMpINDx3
}

// InstMpINDx3 implements T5 of (zp,X) RMW: reads the effective address high byte at (ar2+1) & $FF (wraps
// within page 0), ar |= high<<8; continues to InstOpRMW.
//
//go:nosplit
func (er *ControlUnit) InstMpINDx3(cpu *CPU) {
	data, ok := cpu.bus.Read((cpu.ar2 + 1) & 0xff)
	if !ok {
		return
	}
	cpu.ar = cpu.ar | (uint16(data) << 8)
	cpu.next = er.InstOpRMW
}

// InstMpINDy implements T2 of (zp),Y read-modify-write (undocumented): reads the zero-page pointer at PC,
// PC++, ar2 = pointer.
//
//go:nosplit
func (er *ControlUnit) InstMpINDy(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar2 = uint16(data)
	cpu.next = er.InstMpINDy1
}

// InstMpINDy1 implements T3 of (zp),Y RMW: reads the base address low byte from zero page at ar2, ar = low.
//
//go:nosplit
func (er *ControlUnit) InstMpINDy1(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar2)
	if !ok {
		return
	}
	cpu.ar = uint16(data)
	cpu.next = er.InstMpINDy2
}

// InstMpINDy2 implements T4 of (zp),Y RMW: reads the base high byte at (ar2+1) & $FF, ar = high:(low+Y)&$FF
// (carry not applied); continues to InstMpINDy4 if the page was crossed, else InstMpINDy3.
//
//go:nosplit
func (er *ControlUnit) InstMpINDy2(cpu *CPU) {
	data, ok := cpu.bus.Read((cpu.ar2 + 1) & 0xff)
	if !ok {
		return
	}
	z := cpu.ar + uint16(cpu.y)
	cpu.ar = (z & 0xff) | (uint16(data) << 8)
	if z < stackAddr {
		cpu.next = er.InstMpINDy3
	} else {
		cpu.next = er.InstMpINDy4
	}
}

// InstMpINDy3 implements T5 of (zp),Y RMW, no page crossed: dummy read at ar, which is already the final
// address; continues to InstOpRMW.
//
//go:nosplit
func (er *ControlUnit) InstMpINDy3(cpu *CPU) {
	// No page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = er.InstOpRMW
}

// InstMpINDy4 implements T5 of (zp),Y RMW, page crossed: dummy read at the unfixed address ar, then fixes the
// high byte (ar += $100); continues to InstOpRMW.
//
//go:nosplit
func (er *ControlUnit) InstMpINDy4(cpu *CPU) {
	// Page crossed
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.ar += stackAddr
	cpu.next = er.InstOpRMW
}

// InstOpRMW implements the first common RMW cycle after any InstMp* mode: real read of the operand at ar into
// the rmw buffer.
//
//go:nosplit
func (er *ControlUnit) InstOpRMW(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.rmw = data
	cpu.next = er.InstOpRMW1
}

// InstOpRMW1 implements the second common RMW cycle: dummy write of the unmodified rmw value back to ar; the
// opcode's operation (opTable) then modifies it and performs the final write.
//
//go:nosplit
func (er *ControlUnit) InstOpRMW1(cpu *CPU) {
	cpu.bus.Write(cpu.ar, cpu.rmw)
	cpu.next = cpu.opTable[cpu.op]
}

// InstOpLDA is the last cycle of LDA with a memory operand: reads ar into A and sets N/Z.
//
//go:nosplit
func (er *ControlUnit) InstOpLDA(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.a = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.InstOpINI
}

// InstOiLDA is T2 of LDA #imm: reads the immediate at PC, PC++, loads it into A and sets N/Z.
//
//go:nosplit
func (er *ControlUnit) InstOiLDA(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.a = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.InstOpINI
}

// InstOpLDX is the last cycle of LDX with a memory operand: reads ar into X and sets N/Z.
//
//go:nosplit
func (er *ControlUnit) InstOpLDX(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.x = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.InstOpINI
}

// InstOiLDX is T2 of LDX #imm: reads the immediate at PC, PC++, loads it into X and sets N/Z.
//
//go:nosplit
func (er *ControlUnit) InstOiLDX(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.x = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.InstOpINI
}

// InstOpLDY is the last cycle of LDY with a memory operand: reads ar into Y and sets N/Z.
//
//go:nosplit
func (er *ControlUnit) InstOpLDY(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.y = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.InstOpINI
}

// InstOiLDY is T2 of LDY #imm: reads the immediate at PC, PC++, loads it into Y and sets N/Z.
//
//go:nosplit
func (er *ControlUnit) InstOiLDY(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.y = data
	cpu.nFlag = data
	cpu.zFlag = data
	cpu.next = er.InstOpINI
}

// Store

// InstOpSTA is the last cycle of STA: writes A to ar.
//
//go:nosplit
func (er *ControlUnit) InstOpSTA(cpu *CPU) {
	cpu.bus.Write(cpu.ar, cpu.a)
	cpu.next = er.InstOpINI
}

// InstOpSTX is the last cycle of STX: writes X to ar.
//
//go:nosplit
func (er *ControlUnit) InstOpSTX(cpu *CPU) {
	cpu.bus.Write(cpu.ar, cpu.x)
	cpu.next = er.InstOpINI
}

// InstOpSTY is the last cycle of STY: writes Y to ar.
//
//go:nosplit
func (er *ControlUnit) InstOpSTY(cpu *CPU) {
	cpu.bus.Write(cpu.ar, cpu.y)
	cpu.next = er.InstOpINI
}

/*
//go:nosplit
func (er *ControlUnit) InstMpZERy(cpu *CPU) {
	data, ok := cpu.read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = uint16(data)
	cpu.next = InstMpZERy1
}

//go:nosplit
func (er *ControlUnit) InstMpZERy1(cpu *CPU) {
	data, ok := cpu.read(cpu.ar)
	if !ok {
		return
	}
	cpu.ar = (cpu.ar + uint16(cpu.y)) & 0xff
	cpu.next = InstOpRMW
}
*/
