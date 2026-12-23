package mos6510_rev1

import (
	"log"
)

// Undocumented functions

// OpUndocumented handles undocumented operations for a control unit.
type OpUndocumented struct {
	cu *ControlUnit
}

// NewOpUndocumented returns a new OpUndocumented using the provided control unit.
func NewOpUndocumented(cu *ControlUnit) *OpUndocumented {
	return &OpUndocumented{cu: cu}
}

// InstOiNOP is NOP #imm (SKB): $80 $82 $89 $C2 $E2. T2: reads the immediate
// operand at PC (discarded), PC++; no register or flag changes.
//
//go:nosplit
func (er *OpUndocumented) InstOiNOP(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.pc++
	cpu.next = er.cu.GetOpINI()
}

// InstOaNOP is the last cycle of the NOPs with a memory operand (zp $04 $44 $64,
// zp,X $14 $34 $54 $74 $D4 $F4, abs $0C, abs,X $1C $3C $5C $7C $DC $FC): reads
// the effective address ar and discards the value; no register or flag changes.
//
//go:nosplit
func (er *OpUndocumented) InstOaNOP(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.ar); !ok {
		return
	}
	cpu.next = er.cu.GetOpINI()
}

// Load A/X

// OpLAX is LAX: $A3 $A7 $AF $B3 $B7 $BF. Reads the operand at ar and loads
// it into both A and X; sets N and Z.
//
//go:nosplit
func (er *OpUndocumented) OpLAX(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.x = data
	cpu.a = cpu.x
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetOpINI()
}

// Store A/X

// OpSAX is SAX (AXS): $83 $87 $8F $97. Writes A & X to ar; no flags change.
//
//go:nosplit
func (er *OpUndocumented) OpSAX(cpu *CPU) {
	cpu.bus.Write(cpu.ar, cpu.a&cpu.x)
	cpu.next = er.cu.GetOpINI()
}

// ASL/ORA

// OpSLO is the final write of SLO (ASO): $03 $07 $0F $13 $17 $1B $1F.
// rmw <<= 1 (C = old bit 7), writes rmw to ar, then A |= rmw; sets N and Z from A.
//
//go:nosplit
func (er *OpUndocumented) OpSLO(cpu *CPU) {
	cpu.cFlag = cpu.rmw & 0x80
	cpu.rmw <<= 1
	cpu.bus.Write(cpu.ar, cpu.rmw)
	cpu.a |= cpu.rmw
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetOpINI()
}

// ROL/AND

// OpRLA is the final write of RLA: $23 $27 $2F $33 $37 $3B $3F. Rotates rmw
// left through C (C = old bit 7), writes rmw to ar, then A &= rmw; sets N and Z from A.
//
//go:nosplit
func (er *OpUndocumented) OpRLA(cpu *CPU) {
	tmp := cpu.rmw & 0x80
	if cpu.cFlag != 0 {
		cpu.rmw = (cpu.rmw << 1) | 0x1
	} else {
		cpu.rmw = cpu.rmw << 1
	}
	cpu.cFlag = tmp
	cpu.bus.Write(cpu.ar, cpu.rmw)
	cpu.a &= cpu.rmw
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetOpINI()
}

// LSR/EOR

// OpSRE is the final write of SRE (LSE): $43 $47 $4F $53 $57 $5B $5F.
// rmw >>= 1 (C = old bit 0), writes rmw to ar, then A ^= rmw; sets N and Z from A.
//
//go:nosplit
func (er *OpUndocumented) OpSRE(cpu *CPU) {
	cpu.cFlag = cpu.rmw & 0x1
	cpu.rmw >>= 1
	cpu.bus.Write(cpu.ar, cpu.rmw)
	cpu.a ^= cpu.rmw
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetOpINI()
}

// ROR/ADC

// OpRRA is the final write of RRA: $63 $67 $6F $73 $77 $7B $7F. Rotates rmw
// right through C (C = old bit 0), writes rmw to ar, then ADC rmw (doADC, honours D).
//
//go:nosplit
func (er *OpUndocumented) OpRRA(cpu *CPU) {
	tmp := cpu.rmw & 0x1
	if cpu.cFlag != 0 {
		cpu.rmw = (cpu.rmw >> 1) | 0x80
	} else {
		cpu.rmw = cpu.rmw >> 1
	}
	cpu.cFlag = tmp
	cpu.bus.Write(cpu.ar, cpu.rmw)
	cpu.doADC(cpu.rmw)
	cpu.next = er.cu.GetOpINI()
}

// DEC/CMP

// OpDCP is the final write of DCP (DCM): $C3 $C7 $CF $D3 $D7 $DB $DF.
// rmw--, writes rmw to ar, then CMP: N,Z from A - rmw, C = (A >= rmw).
// ar is reused to hold the 16-bit subtraction result.
//
//go:nosplit
func (er *OpUndocumented) OpDCP(cpu *CPU) {
	cpu.rmw--
	cpu.bus.Write(cpu.ar, cpu.rmw)
	cpu.ar = uint16(cpu.a) - uint16(cpu.rmw)
	cpu.nFlag = uint8(cpu.ar)
	cpu.zFlag = uint8(cpu.ar)
	//cpu.cFlag = conversion.BoolToUint8(cpu.ar < stackAddr)
	if cpu.ar < stackAddr {
		cpu.cFlag = 1
	} else {
		cpu.cFlag = 0
	}
	cpu.next = er.cu.GetOpINI()
}

// OpISB is the final write of ISC (ISB/INS): $E3 $E7 $EF $F3 $F7 $FB $FF.
// rmw++, writes rmw to ar, then SBC rmw (doSBC, honours D).
//
//go:nosplit
func (er *OpUndocumented) OpISB(cpu *CPU) {
	cpu.rmw++
	cpu.bus.Write(cpu.ar, cpu.rmw)
	cpu.doSBC(cpu.rmw)
	cpu.next = er.cu.GetOpINI()
}

// InstOiANC is ANC (AAC) #imm: $0B $2B. T2: reads the operand at PC, PC++;
// A &= imm, sets N and Z, and C = bit 7 of the result.
//
//go:nosplit
func (er *OpUndocumented) InstOiANC(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.a &= data
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.cFlag = cpu.nFlag & 0x80
	cpu.next = er.cu.GetOpINI()
}

// InstOiASR is ALR (ASR) #imm: $4B. T2: reads the operand at PC, PC++;
// A &= imm, then LSR A (C = bit 0 of the AND result); sets N and Z.
//
//go:nosplit
func (er *OpUndocumented) InstOiASR(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.a &= data
	cpu.cFlag = cpu.a & 0x1
	cpu.a >>= 1
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetOpINI()
}

// InstOiARR is ARR #imm: $6B. T2: reads the operand at PC, PC++; A = (A & imm)
// rotated right through C. Binary: N,Z from A, C = bit 6, V = bit 6 ^ bit 5.
// Decimal (D=1): N = old C, Z from the rotated value, V = bit 6 changed, then BCD fixups.
//
//go:nosplit
func (er *OpUndocumented) InstOiARR(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	data &= cpu.a
	if cpu.cFlag != 0 {
		cpu.a = (data >> 1) | 0x80
	} else {
		cpu.a = data >> 1
	}
	if cpu.dFlag == 0 {
		cpu.nFlag = cpu.a
		cpu.zFlag = cpu.a
		cpu.cFlag = cpu.a & 0x40
		cpu.vFlag = (cpu.a & 0x40) ^ ((cpu.a & 0x20) << 1)
	} else {
		if cpu.cFlag != 0 {
			cpu.nFlag = 0x80
		} else {
			cpu.nFlag = 0
		}
		cpu.zFlag = cpu.a
		cpu.vFlag = (data ^ cpu.a) & 0x40
		if ((data & 0xf) + (data & 0x1)) > 5 {
			cpu.a = (cpu.a & 0xf0) | ((cpu.a + 6) & 0xf)
		}
		// High nibble fixup: carry and +$60 when (AND & $F0) + (AND & $10) > $50
		// (computed in 16 bits: the sum can exceed $FF).
		if uint16(data&0xf0)+uint16(data&0x10) > 0x50 {
			cpu.cFlag = 1
			cpu.a += 0x60
		} else {
			cpu.cFlag = 0
		}
	}
	cpu.next = er.cu.GetOpINI()
}

// InstOiANE is ANE (XAA) #imm: $8B. T2: reads the operand at PC, PC++;
// A = (A | $EE) & X & imm (magic constant $EE); sets N and Z.
//
//go:nosplit
func (er *OpUndocumented) InstOiANE(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.a = (cpu.a | 0xee) & cpu.x & data
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetOpINI()
}

// InstOiLXA is LXA (OAL/ATX) #imm: $AB. T2: reads the operand at PC, PC++;
// A = X = (A | $EE) & imm (magic constant $EE); sets N and Z.
//
//go:nosplit
func (er *OpUndocumented) InstOiLXA(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.x = (cpu.a | 0xee) & data
	cpu.a = cpu.x
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetOpINI()
}

// InstOiSBX is SBX (AXS) #imm: $CB. T2: reads the operand at PC, PC++;
// X = (A & X) - imm (no borrow-in, D ignored); N,Z from X, C = (A & X >= imm).
//
//go:nosplit
func (er *OpUndocumented) InstOiSBX(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.pc)
	if !ok {
		return
	}
	cpu.pc++
	cpu.ar = (uint16(cpu.x) & uint16(cpu.a)) - uint16(data)
	cpu.x = uint8(cpu.ar)
	cpu.nFlag = cpu.x
	cpu.zFlag = cpu.x
	//cpu.cFlag = conversion.BoolToUint8(cpu.ar < stackAddr)
	if cpu.ar < stackAddr {
		cpu.cFlag = 1
	} else {
		cpu.cFlag = 0
	}
	cpu.next = er.cu.GetOpINI()
}

// OpLAS is LAS (LAR): $BB. Reads the operand at ar; SP = A = X = mem & SP;
// sets N and Z.
//
//go:nosplit
func (er *OpUndocumented) OpLAS(cpu *CPU) {
	data, ok := cpu.bus.Read(cpu.ar)
	if !ok {
		return
	}
	cpu.sp = data & cpu.sp
	cpu.x = cpu.sp
	cpu.a = cpu.x
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetOpINI()
}

// unstableStoreAddr returns the write address of the unstable stores SHA, SHX,
// SHY and SHS (TAS). The value is stored as reg & (H+1), H being the high byte
// of the base address (cpu.ar2); when indexing crosses a page, the high byte
// of the effective address is replaced by the stored value, as on the NMOS
// 6502 (SingleStepTests 6502, VICE).
//
//go:nosplit
func unstableStoreAddr(cpu *CPU, d uint8) uint16 {
	if cpu.ar>>8 != cpu.ar2&0xff {
		return (cpu.ar & 0xff) | uint16(d)<<8
	}
	return cpu.ar
}

// OpSHS is SHS (TAS): $9B. SP = A & X, then writes SP & (H+1) to
// unstableStoreAddr; no flags change.
//
//go:nosplit
func (er *OpUndocumented) OpSHS(cpu *CPU) {
	cpu.sp = cpu.a & cpu.x
	d := uint8((cpu.ar2 + 1) & uint16(cpu.sp))
	cpu.bus.Write(unstableStoreAddr(cpu, d), d)
	cpu.next = er.cu.GetOpINI()
}

// OpSHY is SHY (SAY): $9C. Writes Y & (H+1) to unstableStoreAddr; no flags change.
//
//go:nosplit
func (er *OpUndocumented) OpSHY(cpu *CPU) {
	d := uint8(uint16(cpu.y) & (cpu.ar2 + 1))
	cpu.bus.Write(unstableStoreAddr(cpu, d), d)
	cpu.next = er.cu.GetOpINI()
}

// OpSHX is SHX (SXA): $9E. Writes X & (H+1) to unstableStoreAddr; no flags change.
//
//go:nosplit
func (er *OpUndocumented) OpSHX(cpu *CPU) {
	d := uint8(uint16(cpu.x) & (cpu.ar2 + 1))
	cpu.bus.Write(unstableStoreAddr(cpu, d), d)
	cpu.next = er.cu.GetOpINI()
}

// OpSHA is SHA (AHX/AXA): $93 $9F. Writes A & X & (H+1) to unstableStoreAddr
// (not always ar: its high byte is replaced on page cross); no flags change.
//
//go:nosplit
func (er *OpUndocumented) OpSHA(cpu *CPU) {
	d := uint8(uint16(cpu.a) & uint16(cpu.x) & (cpu.ar2 + 1))
	cpu.bus.Write(unstableStoreAddr(cpu, d), d)
	cpu.next = er.cu.GetOpINI()
}

// JAM (KIL/HLT: $02 $12 $22 $32 $42 $52 $62 $72 $92 $B2 $D2 $F2) locks the
// NMOS 6502. Bus sequence (SingleStepTests 6502, Visual 6502):
//
//	T1  read PC (opcode), PC+1        OpINI
//	T2  read PC (PC is not advanced)  OpJAM
//	T3  read $FFFF                    OpJAM1
//	T4  read $FFFE                    OpJAM2
//	T5  read $FFFE                    OpJAM3
//	T6+ read $FFFF, forever           OpJAM4
//
// Registers do not change. IRQ and NMI are ignored (they are only sampled at
// the instruction boundary, which is never reached again); only RESET
// unlocks the CPU, checked on every locked cycle.

// OpJAM is the second cycle of a JAM opcode: the CPU locks up.
//
//go:nosplit
func (er *OpUndocumented) OpJAM(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	if !cpu.jammed {
		cpu.jammed = true
		log.Printf("[%s] JAM opcode %02x at %04x: CPU locked until RESET", cpu.GetId(), cpu.op, cpu.pc-1)
	}
	cpu.next = er.microOpJAM1
}

// microOpJAM1 reads $FFFF while locked.
//
//go:nosplit
func (er *OpUndocumented) microOpJAM1(cpu *CPU) {
	if er.jamReset(cpu) {
		return
	}
	if _, ok := cpu.bus.Read(0xffff); !ok {
		return
	}
	cpu.next = er.microOpJAM2
}

// microOpJAM2 reads $FFFE while locked.
//
//go:nosplit
func (er *OpUndocumented) microOpJAM2(cpu *CPU) {
	if er.jamReset(cpu) {
		return
	}
	if _, ok := cpu.bus.Read(0xfffe); !ok {
		return
	}
	cpu.next = er.microOpJAM3
}

// OpJAM3 reads $FFFE again while locked.
//
//go:nosplit
func (er *OpUndocumented) microOpJAM3(cpu *CPU) {
	if er.jamReset(cpu) {
		return
	}
	if _, ok := cpu.bus.Read(0xfffe); !ok {
		return
	}
	cpu.next = er.microOpJAM4
}

// OpJAM4 reads $FFFF on every cycle until RESET.
//
//go:nosplit
func (er *OpUndocumented) microOpJAM4(cpu *CPU) {
	if er.jamReset(cpu) {
		return
	}
	_, _ = cpu.bus.Read(0xffff)
}

// jamReset handles a pending RESET while the CPU is locked, as Interrupts.Compute
// does at the instruction boundary (edge-triggered: clear, then reset).
//
//go:nosplit
func (er *OpUndocumented) jamReset(cpu *CPU) bool {
	if !cpu.interrupts.HasReset() {
		return false
	}
	cpu.interrupts.ClearReset()
	cpu.Reset()
	return true
}
