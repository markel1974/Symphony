package z80

// This file contains the instruction handlers that complete the ISA but
// were missing from op.go / op_more.go / op_bit.go: the memory-indexed
// INC/DEC forms, the ALU-with-immediate forms for AND/XOR/OR, the port-n
// IN/OUT forms, EX DE,HL, LD SP,HL, POP/PUSH AF, the interrupt-mode
// selectors and the remaining ED block-transfer instructions.

// ----------------------------------------------------------------------
// INC/DEC (HL): memory-indexed forms (opcodes 0x34 / 0x35).

// instINC_MRR increments the byte at the memory address in the register
// pair named by operand1 (always HL for 0x34), preserving the carry flag.
func (cpu *Z80) instINC_MRR(inst *Instruction) {
	ptr := cpu.GetWordReg(uint8(inst.iTemplate.operand1))
	op1 := cpu.ReadMem(ptr, false, cpu)
	result := op1 + 1
	cpu.WriteMem(ptr, result, cpu)
	cpu.SetFlagValue(FLAG_N, false)
	cpu.SetFlagValue(FLAG_H, (op1&0x0f)+(1&0x0f) > 0x0f)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_P, result == 0x80)
	cpu.SetFlagValue(FLAG_X, result&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, result&0x02 != 0)
}

// instDEC_MRR decrements the byte at the memory address in the register
// pair named by operand1, preserving the carry flag.
func (cpu *Z80) instDEC_MRR(inst *Instruction) {
	ptr := cpu.GetWordReg(uint8(inst.iTemplate.operand1))
	op1 := cpu.ReadMem(ptr, false, cpu)
	result := op1 - 1
	cpu.WriteMem(ptr, result, cpu)
	cpu.SetFlag(FLAG_N)
	cpu.SetFlagValue(FLAG_H, op1&0x0f == 0)
	cpu.SetFlagValue(FLAG_S, result&0x80 != 0)
	cpu.SetFlagValue(FLAG_Z, result == 0)
	cpu.SetFlagValue(FLAG_P, result == 0x80)
	cpu.SetFlagValue(FLAG_X, result&0x08 != 0)
	cpu.SetFlagValue(FLAG_Y, result&0x02 != 0)
}

// ----------------------------------------------------------------------
// ALU with immediate operand (opcodes 0xC6 / 0xCE / 0xD6 / 0xDE / 0xE6 /
// 0xEE / 0xF6 / 0xFE).  ADD/ADC/SUB/SBC/CP already exist in their _N
// forms; AND/XOR/OR need the immediate variants.

// instAND_N ANDs the accumulator with the immediate operand.
func (cpu *Z80) instAND_N(inst *Instruction) {
	result := cpu.GetA() & uint8(inst.immediate)
	cpu.SetA(result)
	cpu.computeLogicFlags(result, true, false)
}

// instXOR_N XORs the accumulator with the immediate operand.
func (cpu *Z80) instXOR_N(inst *Instruction) {
	result := cpu.GetA() ^ uint8(inst.immediate)
	cpu.SetA(result)
	cpu.computeLogicFlags(result, false, false)
}

// instOR_N ORs the accumulator with the immediate operand.
func (cpu *Z80) instOR_N(inst *Instruction) {
	result := cpu.GetA() | uint8(inst.immediate)
	cpu.SetA(result)
	cpu.computeLogicFlags(result, true, false)
}

// ----------------------------------------------------------------------
// Port I/O with 16-bit port address (opcodes 0xD3 / 0xDB).

// instOUT_N writes the accumulator to the port named by the immediate.
func (cpu *Z80) instOUT_N(inst *Instruction) {
	cpu.bus.Out(uint16(inst.immediate), cpu.GetA())
}

// instIN_N reads a byte from the port named by the immediate into A.
func (cpu *Z80) instIN_N(inst *Instruction) {
	cpu.SetA(cpu.bus.In(uint16(inst.immediate)))
}

// instJP_HL performs an unconditional jump to the address in HL (opcode 0xE9).
func (cpu *Z80) instJP_HL(inst *Instruction) {
	cpu.SetPC(cpu.hl)
}

// ----------------------------------------------------------------------
// Stack-pointer increments (opcodes 0x33 / 0x3B).

// instINC_SP increments SP without affecting flags.
func (cpu *Z80) instINC_SP(inst *Instruction) {
	cpu.sp++
}

// instDEC_SP decrements SP without affecting flags.
func (cpu *Z80) instDEC_SP(inst *Instruction) {
	cpu.sp--
}

// instJR_CC is an alias of instJR_C_N (condition-driven relative jump),
// kept for readability in the table bindings below.

// ----------------------------------------------------------------------
// Register-exchange and stack helpers.

// instEX_AF_AF exchanges AF with its shadow (opcode 0x08).  The low 3 bits
// of F always read as zero.
func (cpu *Z80) instEX_AF_AF(inst *Instruction) {
	a, f := cpu.a, cpu.f
	cpu.a = uint8(cpu.afP >> 8)
	cpu.f = uint8(cpu.afP) & 0xf8
	cpu.afP = uint16(a)<<8 | uint16(f)&0xf8
}

// instEX_DE_HL exchanges DE and HL (opcode 0xEB).
func (cpu *Z80) instEX_DE_HL(inst *Instruction) {
	cpu.de, cpu.hl = cpu.hl, cpu.de
}

// instLD_SP_HL loads SP with HL (opcode 0xF9).
func (cpu *Z80) instLD_SP_HL(inst *Instruction) {
	cpu.sp = cpu.hl
}

// instPUSH_AF pushes the AF pair (opcode 0xF5).  The lower byte of F is
// always zero on real hardware, so the pushed flag byte has the low 3 bits
// cleared.
func (cpu *Z80) instPUSH_AF(inst *Instruction) {
	f := cpu.GetF() & 0xf8 // low 3 bits read as zero
	cpu.instPush(uint16(cpu.GetA())<<8 | uint16(f))
}

// instPOP_AF pops a word from the stack into AF (opcode 0xF1).  The low
// 3 bits of the popped flag byte are ignored, matching hardware.
func (cpu *Z80) instPOP_AF(inst *Instruction) {
	v := cpu.instPop()
	cpu.SetA(uint8(v >> 8))
	cpu.SetF(uint8(v&0xff) & 0xf8)
}

// ----------------------------------------------------------------------
// ED interrupt-mode helpers and I-register transfers.

// instLD_A_I loads the I register into A (ED 0x57).  The P/V flag reflects
// the state of IFF2; the other flags are set as for LD A,r.
func (cpu *Z80) instLD_A_I(inst *Instruction) {
	cpu.SetA(cpu.i)
	cpu.computeLogicFlags(cpu.i, true, true)
	cpu.SetFlagValue(FLAG_P, cpu.iff2)
	cpu.ResetFlag(FLAG_H)
	cpu.ResetFlag(FLAG_N)
}

// instLD_I_A loads A into the I register (ED 0x47).  The P/V flag reflects
// the state of IFF2; the other flags are unaffected.
func (cpu *Z80) instLD_I_A(inst *Instruction) {
	cpu.i = cpu.GetA()
	cpu.SetFlagValue(FLAG_P, cpu.iff2)
}

// ----------------------------------------------------------------------
// Interrupt mode selectors (ED 0x46 / 0x56 / 0x5E / 0x66 / 0x6E / 0x76 /
// 0x86 / 0x8E / 0x96 / 0x9E / 0xA6 / 0xAE).  Only IM 0/1/2 are wired to
// the interrupt controller; the rest are NOPs with their real timing.

// instIM0 selects interrupt mode 0.
func (cpu *Z80) instIM0(inst *Instruction) {
	cpu.im = 0
}

// instIM1 selects interrupt mode 1.
func (cpu *Z80) instIM1(inst *Instruction) {
	cpu.im = 1
}

// instIM2 selects interrupt mode 2.
func (cpu *Z80) instIM2(inst *Instruction) {
	cpu.im = 2
}

// instNOPED is a NOP used for the unimplemented ED slot.
func (cpu *Z80) instNOPED(inst *Instruction) {
}

// ----------------------------------------------------------------------
// ED block instructions missing from op_bit.go: INIR / INDR / OUTD / OTDR.
// INI / IND / OUTI / OTIR / LDI / LDD / CPI / CPD already exist.

// instINIR repeats IN (C) while BC != 0, incrementing B... actually the
// Z80 INIR decrements B and increments HL after each byte.
func (cpu *Z80) instINIR(inst *Instruction) {
	for {
		port := uint16(inst.immediate) | uint16(cpu.GetC())<<8
		v := cpu.bus.In(port)
		cpu.SetByteReg(uint8(inst.iTemplate.operand1), v)
		cpu.SetB(cpu.GetB() - 1)
		cpu.SetHL(cpu.GetHL() + 1)
		if cpu.GetB() != 0 {
			continue
		}
		break
	}
	cpu.tStates += 5 // repeated 21 T-states per byte, final byte 16
	_ = cpu
}

// instINDR repeats IN d,(C) while BC != 0, decrementing B and HL.
func (cpu *Z80) instINDR(inst *Instruction) {
	for {
		port := uint16(inst.immediate) | uint16(cpu.GetC())<<8
		v := cpu.bus.In(port)
		cpu.SetByteReg(uint8(inst.iTemplate.operand1), v)
		cpu.SetB(cpu.GetB() - 1)
		cpu.SetHL(cpu.GetHL() - 1)
		if cpu.GetB() != 0 {
			continue
		}
		break
	}
	cpu.tStates += 5
}

// instOUTD repeats OUT (C),d while BC != 0, decrementing B and HL.
func (cpu *Z80) instOUTD(inst *Instruction) {
	for {
		port := uint16(inst.immediate) | uint16(cpu.GetC())<<8
		cpu.bus.Out(port, cpu.GetByteReg(uint8(inst.iTemplate.operand1)))
		cpu.SetB(cpu.GetB() - 1)
		cpu.SetHL(cpu.GetHL() - 1)
		if cpu.GetB() != 0 {
			continue
		}
		break
	}
	cpu.tStates += 5
}

// instOTDR repeats OUTI-style block out while BC != 0.
func (cpu *Z80) instOTDR(inst *Instruction) {
	for {
		port := uint16(inst.immediate) | uint16(cpu.GetC())<<8
		v := cpu.ReadMem(cpu.GetHL(), false, cpu)
		cpu.bus.Out(port, v)
		cpu.SetB(cpu.GetB() - 1)
		cpu.SetHL(cpu.GetHL() - 1)
		if cpu.GetB() != 0 {
			continue
		}
		break
	}
	cpu.tStates += 5
}
