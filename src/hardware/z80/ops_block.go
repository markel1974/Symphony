package z80

// OpsBlock implements Z80 ED-prefixed block transfer, compare, input, and output
// instruction micro-op chains (ED A0..BB).
type OpsBlock struct {
	cu *ControlUnit
}

// NewOpsBlock creates an OpsBlock bound to the provided control unit.
func NewOpsBlock(cu *ControlUnit) *OpsBlock {
	return &OpsBlock{
		cu: cu,
	}
}

// OpLDI executes the Z80 LDI (ED A0) block transfer instruction (16 T-states).
func (er *OpsBlock) OpLDI(cpu *Z80) {
	cpu.next = er.microOpLDID1
}

// OpLDD executes the Z80 LDD (ED A8) block transfer instruction (16 T-states).
func (er *OpsBlock) OpLDD(cpu *Z80) {
	cpu.next = er.microOpLDDD1
}

// OpLDIR executes the Z80 LDIR (ED B0) repeating block transfer (21T repeat / 16T done).
func (er *OpsBlock) OpLDIR(cpu *Z80) {
	cpu.next = er.microOpLDIRD1
}

// OpLDDR executes the Z80 LDDR (ED B8) repeating decrementing block transfer (21T repeat / 16T done).
func (er *OpsBlock) OpLDDR(cpu *Z80) {
	cpu.next = er.microOpLDDRD1
}

// OpCPI executes the Z80 CPI (ED A1) block compare-and-increment instruction (16 T-states).
func (er *OpsBlock) OpCPI(cpu *Z80) {
	cpu.next = er.microOpCPID1
}

// OpCPD executes the Z80 CPD (ED A9) block compare-and-decrement instruction (16 T-states).
func (er *OpsBlock) OpCPD(cpu *Z80) {
	cpu.next = er.microOpCPDD1
}

// OpCPIR executes the Z80 CPIR (ED B1) repeating block compare-and-increment (21T repeat / 16T done).
func (er *OpsBlock) OpCPIR(cpu *Z80) {
	cpu.next = er.microOpCPIRD1
}

// OpCPDR executes the Z80 CPDR (ED B9) repeating block compare-and-decrement (21T repeat / 16T done).
func (er *OpsBlock) OpCPDR(cpu *Z80) {
	cpu.next = er.microOpCPDRD1
}

// OpEDINI executes the Z80 INI (ED A2) block input-and-increment instruction (16 T-states).
func (er *OpsBlock) OpEDINI(cpu *Z80) {
	cpu.next = er.microOpINID1
}

// OpIND executes the Z80 IND (ED AA) block input-and-decrement instruction (16 T-states).
func (er *OpsBlock) OpIND(cpu *Z80) {
	cpu.next = er.microOpINDD1
}

// OpINIR executes the Z80 INIR (ED B2) repeating block input-and-increment (21T repeat / 16T done).
func (er *OpsBlock) OpINIR(cpu *Z80) {
	cpu.next = er.microOpINIRD1
}

// OpINDR executes the Z80 INDR (ED BA) repeating block input-and-decrement (21T repeat / 16T done).
func (er *OpsBlock) OpINDR(cpu *Z80) {
	cpu.next = er.microOpINDRD1
}

// OpOUTI executes the Z80 OUTI (ED A3) block output-and-increment instruction (16 T-states).
func (er *OpsBlock) OpOUTI(cpu *Z80) {
	cpu.next = er.microOpOUTID1
}

// OpOUTD executes the Z80 OUTD (ED AB) block output-and-decrement instruction (16 T-states).
func (er *OpsBlock) OpOUTD(cpu *Z80) {
	cpu.next = er.microOpOUTDD1
}

// OpOTIR executes the Z80 OTIR (ED B3) repeating block output-and-increment (21T repeat / 16T done).
func (er *OpsBlock) OpOTIR(cpu *Z80) {
	cpu.next = er.microOpOTIRD1
}

// OpOTDR executes the Z80 OTDR (ED BB) repeating block output-and-decrement (21T repeat / 16T done).
func (er *OpsBlock) OpOTDR(cpu *Z80) {
	cpu.next = er.microOpOTDRD1
}

// ---------------------------------------------------------------------------
// Private unrolled micro-op chains, one per ED block instruction.
//
// Machine-cycle timing decomposition:
//
//	LDI/LDD   = M1(4) + M1(4) + MR(3: T9..T11) + MW(5: T12..T16)            = 16T
//	CPI/CPD   = M1(4) + M1(4) + MR(3: T9..T11) + ALU(5: T12..T16)           = 16T
//	INI/IND   = M1(4) + M1(5) + IOR(4: T10..T13) + MW(3: T14..T16)          = 16T
//	OUTI/OUTD = M1(4) + M1(5) + MR(3: T10..T12) + IOW(4: T13..T16)          = 16T
//
// Repeating variants (LDIR/LDDR/CPIR/CPDR/INIR/INDR/OTIR/OTDR) terminate at
// T16 (D10) when the repeat condition is false (16T total), or append 5
// internal rewind T-states D11..D15 when repeating (21T total).
//
// Prefix timing before OpXXX:
//   - T1..T4 (cyc 0..3): M1 #1 (OpDispatcher fetches 0xED + OpEDPrefix..D2)
//   - T5 (cyc 4):        M1 #2 fetch (microOpEDPrefixFetch fetches A0..BB)
//   - T6 (cyc 5):        OpXXX entry
//   - T7..T16 (cyc 6..15):  D1..D10 (16T total)
//   - T17..T21 (cyc 16..20): D11..D15 (21T total when repeating)
// ---------------------------------------------------------------------------

// ---- LDI (ED A0, 16T) ------------------------------------------------------

// microOpLDID1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpLDID1(cpu *Z80) { cpu.next = er.microOpLDID2 }

// microOpLDID2: T8 (cyc 7) — M1 #2 decode/close state.
func (er *OpsBlock) microOpLDID2(cpu *Z80) { cpu.next = er.microOpLDID3 }

// microOpLDID3: T9 (cyc 8) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpLDID3(cpu *Z80) { cpu.next = er.microOpLDID4 }

// microOpLDID4: T10 (cyc 9) — MR cycle T2: read source byte from (HL).
func (er *OpsBlock) microOpLDID4(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpLDID5
}

// microOpLDID5: T11 (cyc 10) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpLDID5(cpu *Z80) { cpu.next = er.microOpLDID6 }

// microOpLDID6: T12 (cyc 11) — MW cycle T1 (address DE setup).
func (er *OpsBlock) microOpLDID6(cpu *Z80) { cpu.next = er.microOpLDID7 }

// microOpLDID7: T13 (cyc 12) — MW cycle T2: write (DE), HL++, DE++, BC--, flags.
func (er *OpsBlock) microOpLDID7(cpu *Z80) {
	cpu.BlockTransferStep(1)
	cpu.next = er.microOpLDID8
}

// microOpLDID8: T14 (cyc 13) — MW cycle T3.
func (er *OpsBlock) microOpLDID8(cpu *Z80) { cpu.next = er.microOpLDID9 }

// microOpLDID9: T15 (cyc 14) — MW internal DE increment state.
func (er *OpsBlock) microOpLDID9(cpu *Z80) { cpu.next = er.microOpLDID10 }

// microOpLDID10: T16 (cyc 15) — final internal state; return to dispatcher.
func (er *OpsBlock) microOpLDID10(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- LDD (ED A8, 16T) ------------------------------------------------------

// microOpLDDD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpLDDD1(cpu *Z80) { cpu.next = er.microOpLDDD2 }

// microOpLDDD2: T8 (cyc 7) — M1 #2 decode/close state.
func (er *OpsBlock) microOpLDDD2(cpu *Z80) { cpu.next = er.microOpLDDD3 }

// microOpLDDD3: T9 (cyc 8) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpLDDD3(cpu *Z80) { cpu.next = er.microOpLDDD4 }

// microOpLDDD4: T10 (cyc 9) — MR cycle T2: read source byte from (HL).
func (er *OpsBlock) microOpLDDD4(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpLDDD5
}

// microOpLDDD5: T11 (cyc 10) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpLDDD5(cpu *Z80) { cpu.next = er.microOpLDDD6 }

// microOpLDDD6: T12 (cyc 11) — MW cycle T1 (address DE setup).
func (er *OpsBlock) microOpLDDD6(cpu *Z80) { cpu.next = er.microOpLDDD7 }

// microOpLDDD7: T13 (cyc 12) — MW cycle T2: write (DE), HL--, DE--, BC--, flags.
func (er *OpsBlock) microOpLDDD7(cpu *Z80) {
	cpu.BlockTransferStep(-1)
	cpu.next = er.microOpLDDD8
}

// microOpLDDD8: T14 (cyc 13) — MW cycle T3.
func (er *OpsBlock) microOpLDDD8(cpu *Z80) { cpu.next = er.microOpLDDD9 }

// microOpLDDD9: T15 (cyc 14) — MW internal DE decrement state.
func (er *OpsBlock) microOpLDDD9(cpu *Z80) { cpu.next = er.microOpLDDD10 }

// microOpLDDD10: T16 (cyc 15) — final internal state; return to dispatcher.
func (er *OpsBlock) microOpLDDD10(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- CPI (ED A1, 16T) ------------------------------------------------------

// microOpCPID1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpCPID1(cpu *Z80) { cpu.next = er.microOpCPID2 }

// microOpCPID2: T8 (cyc 7) — M1 #2 decode/close state.
func (er *OpsBlock) microOpCPID2(cpu *Z80) { cpu.next = er.microOpCPID3 }

// microOpCPID3: T9 (cyc 8) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpCPID3(cpu *Z80) { cpu.next = er.microOpCPID4 }

// microOpCPID4: T10 (cyc 9) — MR cycle T2: read source byte from (HL).
func (er *OpsBlock) microOpCPID4(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpCPID5
}

// microOpCPID5: T11 (cyc 10) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpCPID5(cpu *Z80) { cpu.next = er.microOpCPID6 }

// microOpCPID6: T12 (cyc 11) — internal ALU setup cycle.
func (er *OpsBlock) microOpCPID6(cpu *Z80) { cpu.next = er.microOpCPID7 }

// microOpCPID7: T13 (cyc 12) — compare A with (HL), HL++, BC--, WZ++, flags.
func (er *OpsBlock) microOpCPID7(cpu *Z80) {
	cpu.BlockCompareStep(1)
	cpu.next = er.microOpCPID8
}

// microOpCPID8: T14 (cyc 13) — internal compare tail state.
func (er *OpsBlock) microOpCPID8(cpu *Z80) { cpu.next = er.microOpCPID9 }

// microOpCPID9: T15 (cyc 14) — internal compare tail state.
func (er *OpsBlock) microOpCPID9(cpu *Z80) { cpu.next = er.microOpCPID10 }

// microOpCPID10: T16 (cyc 15) — final internal state; return to dispatcher.
func (er *OpsBlock) microOpCPID10(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- CPD (ED A9, 16T) ------------------------------------------------------

// microOpCPDD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpCPDD1(cpu *Z80) { cpu.next = er.microOpCPDD2 }

// microOpCPDD2: T8 (cyc 7) — M1 #2 decode/close state.
func (er *OpsBlock) microOpCPDD2(cpu *Z80) { cpu.next = er.microOpCPDD3 }

// microOpCPDD3: T9 (cyc 8) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpCPDD3(cpu *Z80) { cpu.next = er.microOpCPDD4 }

// microOpCPDD4: T10 (cyc 9) — MR cycle T2: read source byte from (HL).
func (er *OpsBlock) microOpCPDD4(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpCPDD5
}

// microOpCPDD5: T11 (cyc 10) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpCPDD5(cpu *Z80) { cpu.next = er.microOpCPDD6 }

// microOpCPDD6: T12 (cyc 11) — internal ALU setup cycle.
func (er *OpsBlock) microOpCPDD6(cpu *Z80) { cpu.next = er.microOpCPDD7 }

// microOpCPDD7: T13 (cyc 12) — compare A with (HL), HL--, BC--, WZ--, flags.
func (er *OpsBlock) microOpCPDD7(cpu *Z80) {
	cpu.BlockCompareStep(-1)
	cpu.next = er.microOpCPDD8
}

// microOpCPDD8: T14 (cyc 13) — internal compare tail state.
func (er *OpsBlock) microOpCPDD8(cpu *Z80) { cpu.next = er.microOpCPDD9 }

// microOpCPDD9: T15 (cyc 14) — internal compare tail state.
func (er *OpsBlock) microOpCPDD9(cpu *Z80) { cpu.next = er.microOpCPDD10 }

// microOpCPDD10: T16 (cyc 15) — final internal state; return to dispatcher.
func (er *OpsBlock) microOpCPDD10(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- INI (ED A2, 16T) ------------------------------------------------------

// microOpINID1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpINID1(cpu *Z80) { cpu.next = er.microOpINID2 }

// microOpINID2: T8 (cyc 7) — M1 #2 decode state.
func (er *OpsBlock) microOpINID2(cpu *Z80) { cpu.next = er.microOpINID3 }

// microOpINID3: T9 (cyc 8) — M1 #2 extra internal cycle (+1T before IORQ).
func (er *OpsBlock) microOpINID3(cpu *Z80) { cpu.next = er.microOpINID4 }

// microOpINID4: T10 (cyc 9) — IOR cycle T1 (port address BC setup).
func (er *OpsBlock) microOpINID4(cpu *Z80) { cpu.next = er.microOpINID5 }

// microOpINID5: T11 (cyc 10) — IOR cycle T2 (auto wait state TW).
func (er *OpsBlock) microOpINID5(cpu *Z80) { cpu.next = er.microOpINID6 }

// microOpINID6: T12 (cyc 11) — IOR cycle T3: read byte from port (BC) into latch.
func (er *OpsBlock) microOpINID6(cpu *Z80) {
	cpu.BlockReadPort()
	cpu.next = er.microOpINID7
}

// microOpINID7: T13 (cyc 12) — IOR cycle T4.
func (er *OpsBlock) microOpINID7(cpu *Z80) { cpu.next = er.microOpINID8 }

// microOpINID8: T14 (cyc 13) — MW cycle T1 (address HL setup).
func (er *OpsBlock) microOpINID8(cpu *Z80) { cpu.next = er.microOpINID9 }

// microOpINID9: T15 (cyc 14) — MW cycle T2: write (HL), WZ=BC+1, B--, HL++, flags.
func (er *OpsBlock) microOpINID9(cpu *Z80) {
	cpu.BlockInputStep(1)
	cpu.next = er.microOpINID10
}

// microOpINID10: T16 (cyc 15) — MW cycle T3; return to dispatcher.
func (er *OpsBlock) microOpINID10(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- IND (ED AA, 16T) ------------------------------------------------------

// microOpINDD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpINDD1(cpu *Z80) { cpu.next = er.microOpINDD2 }

// microOpINDD2: T8 (cyc 7) — M1 #2 decode state.
func (er *OpsBlock) microOpINDD2(cpu *Z80) { cpu.next = er.microOpINDD3 }

// microOpINDD3: T9 (cyc 8) — M1 #2 extra internal cycle (+1T before IORQ).
func (er *OpsBlock) microOpINDD3(cpu *Z80) { cpu.next = er.microOpINDD4 }

// microOpINDD4: T10 (cyc 9) — IOR cycle T1 (port address BC setup).
func (er *OpsBlock) microOpINDD4(cpu *Z80) { cpu.next = er.microOpINDD5 }

// microOpINDD5: T11 (cyc 10) — IOR cycle T2 (auto wait state TW).
func (er *OpsBlock) microOpINDD5(cpu *Z80) { cpu.next = er.microOpINDD6 }

// microOpINDD6: T12 (cyc 11) — IOR cycle T3: read byte from port (BC) into latch.
func (er *OpsBlock) microOpINDD6(cpu *Z80) {
	cpu.BlockReadPort()
	cpu.next = er.microOpINDD7
}

// microOpINDD7: T13 (cyc 12) — IOR cycle T4.
func (er *OpsBlock) microOpINDD7(cpu *Z80) { cpu.next = er.microOpINDD8 }

// microOpINDD8: T14 (cyc 13) — MW cycle T1 (address HL setup).
func (er *OpsBlock) microOpINDD8(cpu *Z80) { cpu.next = er.microOpINDD9 }

// microOpINDD9: T15 (cyc 14) — MW cycle T2: write (HL), WZ=BC-1, B--, HL--, flags.
func (er *OpsBlock) microOpINDD9(cpu *Z80) {
	cpu.BlockInputStep(-1)
	cpu.next = er.microOpINDD10
}

// microOpINDD10: T16 (cyc 15) — MW cycle T3; return to dispatcher.
func (er *OpsBlock) microOpINDD10(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- OUTI (ED A3, 16T) -----------------------------------------------------

// microOpOUTID1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpOUTID1(cpu *Z80) { cpu.next = er.microOpOUTID2 }

// microOpOUTID2: T8 (cyc 7) — M1 #2 decode state.
func (er *OpsBlock) microOpOUTID2(cpu *Z80) { cpu.next = er.microOpOUTID3 }

// microOpOUTID3: T9 (cyc 8) — M1 #2 extra internal cycle (+1T before MR).
func (er *OpsBlock) microOpOUTID3(cpu *Z80) { cpu.next = er.microOpOUTID4 }

// microOpOUTID4: T10 (cyc 9) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpOUTID4(cpu *Z80) { cpu.next = er.microOpOUTID5 }

// microOpOUTID5: T11 (cyc 10) — MR cycle T2: read source byte from (HL) into latch.
func (er *OpsBlock) microOpOUTID5(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpOUTID6
}

// microOpOUTID6: T12 (cyc 11) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpOUTID6(cpu *Z80) { cpu.next = er.microOpOUTID7 }

// microOpOUTID7: T13 (cyc 12) — IOW cycle T1 (decrement B, port address BC setup).
func (er *OpsBlock) microOpOUTID7(cpu *Z80) { cpu.next = er.microOpOUTID8 }

// microOpOUTID8: T14 (cyc 13) — IOW cycle T2 (auto wait state TW).
func (er *OpsBlock) microOpOUTID8(cpu *Z80) { cpu.next = er.microOpOUTID9 }

// microOpOUTID9: T15 (cyc 14) — IOW cycle T3: B--, WZ=BC+1, out (BC), HL++, flags.
func (er *OpsBlock) microOpOUTID9(cpu *Z80) {
	cpu.BlockOutputStep(1)
	cpu.next = er.microOpOUTID10
}

// microOpOUTID10: T16 (cyc 15) — IOW cycle T4; return to dispatcher.
func (er *OpsBlock) microOpOUTID10(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- OUTD (ED AB, 16T) -----------------------------------------------------

// microOpOUTDD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpOUTDD1(cpu *Z80) { cpu.next = er.microOpOUTDD2 }

// microOpOUTDD2: T8 (cyc 7) — M1 #2 decode state.
func (er *OpsBlock) microOpOUTDD2(cpu *Z80) { cpu.next = er.microOpOUTDD3 }

// microOpOUTDD3: T9 (cyc 8) — M1 #2 extra internal cycle (+1T before MR).
func (er *OpsBlock) microOpOUTDD3(cpu *Z80) { cpu.next = er.microOpOUTDD4 }

// microOpOUTDD4: T10 (cyc 9) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpOUTDD4(cpu *Z80) { cpu.next = er.microOpOUTDD5 }

// microOpOUTDD5: T11 (cyc 10) — MR cycle T2: read source byte from (HL) into latch.
func (er *OpsBlock) microOpOUTDD5(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpOUTDD6
}

// microOpOUTDD6: T12 (cyc 11) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpOUTDD6(cpu *Z80) { cpu.next = er.microOpOUTDD7 }

// microOpOUTDD7: T13 (cyc 12) — IOW cycle T1 (decrement B, port address BC setup).
func (er *OpsBlock) microOpOUTDD7(cpu *Z80) { cpu.next = er.microOpOUTDD8 }

// microOpOUTDD8: T14 (cyc 13) — IOW cycle T2 (auto wait state TW).
func (er *OpsBlock) microOpOUTDD8(cpu *Z80) { cpu.next = er.microOpOUTDD9 }

// microOpOUTDD9: T15 (cyc 14) — IOW cycle T3: B--, WZ=BC-1, out (BC), HL--, flags.
func (er *OpsBlock) microOpOUTDD9(cpu *Z80) {
	cpu.BlockOutputStep(-1)
	cpu.next = er.microOpOUTDD10
}

// microOpOUTDD10: T16 (cyc 15) — IOW cycle T4; return to dispatcher.
func (er *OpsBlock) microOpOUTDD10(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- LDIR (ED B0, 21T repeat / 16T done) -----------------------------------

// microOpLDIRD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpLDIRD1(cpu *Z80) { cpu.next = er.microOpLDIRD2 }

// microOpLDIRD2: T8 (cyc 7) — M1 #2 decode/close state.
func (er *OpsBlock) microOpLDIRD2(cpu *Z80) { cpu.next = er.microOpLDIRD3 }

// microOpLDIRD3: T9 (cyc 8) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpLDIRD3(cpu *Z80) { cpu.next = er.microOpLDIRD4 }

// microOpLDIRD4: T10 (cyc 9) — MR cycle T2: read source byte from (HL).
func (er *OpsBlock) microOpLDIRD4(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpLDIRD5
}

// microOpLDIRD5: T11 (cyc 10) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpLDIRD5(cpu *Z80) { cpu.next = er.microOpLDIRD6 }

// microOpLDIRD6: T12 (cyc 11) — MW cycle T1 (address DE setup).
func (er *OpsBlock) microOpLDIRD6(cpu *Z80) { cpu.next = er.microOpLDIRD7 }

// microOpLDIRD7: T13 (cyc 12) — MW cycle T2: write (DE), HL++, DE++, BC--, flags.
func (er *OpsBlock) microOpLDIRD7(cpu *Z80) {
	cpu.BlockTransferStep(1)
	cpu.next = er.microOpLDIRD8
}

// microOpLDIRD8: T14 (cyc 13) — MW cycle T3.
func (er *OpsBlock) microOpLDIRD8(cpu *Z80) { cpu.next = er.microOpLDIRD9 }

// microOpLDIRD9: T15 (cyc 14) — MW internal DE increment state.
func (er *OpsBlock) microOpLDIRD9(cpu *Z80) { cpu.next = er.microOpLDIRD10 }

// microOpLDIRD10: T16 (cyc 15) — repeat check: rewind PC and add 5T if BC != 0;
// otherwise finish at the 16T boundary.
func (er *OpsBlock) microOpLDIRD10(cpu *Z80) {
	if cpu.bc != 0 {
		cpu.BlockRepeatRewind()
		cpu.next = er.microOpLDIRD11
		return
	}
	er.cu.ReturnToDispatcher(cpu)
}

// microOpLDIRD11: T17 (cyc 16) — internal PC rewind cycle 1.
func (er *OpsBlock) microOpLDIRD11(cpu *Z80) { cpu.next = er.microOpLDIRD12 }

// microOpLDIRD12: T18 (cyc 17) — internal PC rewind cycle 2.
func (er *OpsBlock) microOpLDIRD12(cpu *Z80) { cpu.next = er.microOpLDIRD13 }

// microOpLDIRD13: T19 (cyc 18) — internal PC rewind cycle 3.
func (er *OpsBlock) microOpLDIRD13(cpu *Z80) { cpu.next = er.microOpLDIRD14 }

// microOpLDIRD14: T20 (cyc 19) — internal PC rewind cycle 4.
func (er *OpsBlock) microOpLDIRD14(cpu *Z80) { cpu.next = er.microOpLDIRD15 }

// microOpLDIRD15: T21 (cyc 20) — internal PC rewind cycle 5; return to dispatcher.
func (er *OpsBlock) microOpLDIRD15(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- LDDR (ED B8, 21T repeat / 16T done) -----------------------------------

// microOpLDDRD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpLDDRD1(cpu *Z80) { cpu.next = er.microOpLDDRD2 }

// microOpLDDRD2: T8 (cyc 7) — M1 #2 decode/close state.
func (er *OpsBlock) microOpLDDRD2(cpu *Z80) { cpu.next = er.microOpLDDRD3 }

// microOpLDDRD3: T9 (cyc 8) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpLDDRD3(cpu *Z80) { cpu.next = er.microOpLDDRD4 }

// microOpLDDRD4: T10 (cyc 9) — MR cycle T2: read source byte from (HL).
func (er *OpsBlock) microOpLDDRD4(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpLDDRD5
}

// microOpLDDRD5: T11 (cyc 10) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpLDDRD5(cpu *Z80) { cpu.next = er.microOpLDDRD6 }

// microOpLDDRD6: T12 (cyc 11) — MW cycle T1 (address DE setup).
func (er *OpsBlock) microOpLDDRD6(cpu *Z80) { cpu.next = er.microOpLDDRD7 }

// microOpLDDRD7: T13 (cyc 12) — MW cycle T2: write (DE), HL--, DE--, BC--, flags.
func (er *OpsBlock) microOpLDDRD7(cpu *Z80) {
	cpu.BlockTransferStep(-1)
	cpu.next = er.microOpLDDRD8
}

// microOpLDDRD8: T14 (cyc 13) — MW cycle T3.
func (er *OpsBlock) microOpLDDRD8(cpu *Z80) { cpu.next = er.microOpLDDRD9 }

// microOpLDDRD9: T15 (cyc 14) — MW internal DE decrement state.
func (er *OpsBlock) microOpLDDRD9(cpu *Z80) { cpu.next = er.microOpLDDRD10 }

// microOpLDDRD10: T16 (cyc 15) — repeat check: rewind PC and add 5T if BC != 0;
// otherwise finish at the 16T boundary.
func (er *OpsBlock) microOpLDDRD10(cpu *Z80) {
	if cpu.bc != 0 {
		cpu.BlockRepeatRewind()
		cpu.next = er.microOpLDDRD11
		return
	}
	er.cu.ReturnToDispatcher(cpu)
}

// microOpLDDRD11: T17 (cyc 16) — internal PC rewind cycle 1.
func (er *OpsBlock) microOpLDDRD11(cpu *Z80) { cpu.next = er.microOpLDDRD12 }

// microOpLDDRD12: T18 (cyc 17) — internal PC rewind cycle 2.
func (er *OpsBlock) microOpLDDRD12(cpu *Z80) { cpu.next = er.microOpLDDRD13 }

// microOpLDDRD13: T19 (cyc 18) — internal PC rewind cycle 3.
func (er *OpsBlock) microOpLDDRD13(cpu *Z80) { cpu.next = er.microOpLDDRD14 }

// microOpLDDRD14: T20 (cyc 19) — internal PC rewind cycle 4.
func (er *OpsBlock) microOpLDDRD14(cpu *Z80) { cpu.next = er.microOpLDDRD15 }

// microOpLDDRD15: T21 (cyc 20) — internal PC rewind cycle 5; return to dispatcher.
func (er *OpsBlock) microOpLDDRD15(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- CPIR (ED B1, 21T repeat / 16T done) -----------------------------------

// microOpCPIRD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpCPIRD1(cpu *Z80) { cpu.next = er.microOpCPIRD2 }

// microOpCPIRD2: T8 (cyc 7) — M1 #2 decode/close state.
func (er *OpsBlock) microOpCPIRD2(cpu *Z80) { cpu.next = er.microOpCPIRD3 }

// microOpCPIRD3: T9 (cyc 8) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpCPIRD3(cpu *Z80) { cpu.next = er.microOpCPIRD4 }

// microOpCPIRD4: T10 (cyc 9) — MR cycle T2: read source byte from (HL).
func (er *OpsBlock) microOpCPIRD4(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpCPIRD5
}

// microOpCPIRD5: T11 (cyc 10) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpCPIRD5(cpu *Z80) { cpu.next = er.microOpCPIRD6 }

// microOpCPIRD6: T12 (cyc 11) — internal ALU setup cycle.
func (er *OpsBlock) microOpCPIRD6(cpu *Z80) { cpu.next = er.microOpCPIRD7 }

// microOpCPIRD7: T13 (cyc 12) — compare A with (HL), HL++, BC--, WZ++, flags.
func (er *OpsBlock) microOpCPIRD7(cpu *Z80) {
	cpu.BlockCompareStep(1)
	cpu.next = er.microOpCPIRD8
}

// microOpCPIRD8: T14 (cyc 13) — internal compare tail state.
func (er *OpsBlock) microOpCPIRD8(cpu *Z80) { cpu.next = er.microOpCPIRD9 }

// microOpCPIRD9: T15 (cyc 14) — internal compare tail state.
func (er *OpsBlock) microOpCPIRD9(cpu *Z80) { cpu.next = er.microOpCPIRD10 }

// microOpCPIRD10: T16 (cyc 15) — repeat check: rewind PC and add 5T if
// A != (HL) and BC != 0; otherwise finish at the 16T boundary.
func (er *OpsBlock) microOpCPIRD10(cpu *Z80) {
	if cpu.blockSrc != cpu.a && cpu.bc != 0 {
		cpu.BlockRepeatRewind()
		cpu.next = er.microOpCPIRD11
		return
	}
	er.cu.ReturnToDispatcher(cpu)
}

// microOpCPIRD11: T17 (cyc 16) — internal PC rewind cycle 1.
func (er *OpsBlock) microOpCPIRD11(cpu *Z80) { cpu.next = er.microOpCPIRD12 }

// microOpCPIRD12: T18 (cyc 17) — internal PC rewind cycle 2.
func (er *OpsBlock) microOpCPIRD12(cpu *Z80) { cpu.next = er.microOpCPIRD13 }

// microOpCPIRD13: T19 (cyc 18) — internal PC rewind cycle 3.
func (er *OpsBlock) microOpCPIRD13(cpu *Z80) { cpu.next = er.microOpCPIRD14 }

// microOpCPIRD14: T20 (cyc 19) — internal PC rewind cycle 4.
func (er *OpsBlock) microOpCPIRD14(cpu *Z80) { cpu.next = er.microOpCPIRD15 }

// microOpCPIRD15: T21 (cyc 20) — internal PC rewind cycle 5; return to dispatcher.
func (er *OpsBlock) microOpCPIRD15(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- CPDR (ED B9, 21T repeat / 16T done) -----------------------------------

// microOpCPDRD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpCPDRD1(cpu *Z80) { cpu.next = er.microOpCPDRD2 }

// microOpCPDRD2: T8 (cyc 7) — M1 #2 decode/close state.
func (er *OpsBlock) microOpCPDRD2(cpu *Z80) { cpu.next = er.microOpCPDRD3 }

// microOpCPDRD3: T9 (cyc 8) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpCPDRD3(cpu *Z80) { cpu.next = er.microOpCPDRD4 }

// microOpCPDRD4: T10 (cyc 9) — MR cycle T2: read source byte from (HL).
func (er *OpsBlock) microOpCPDRD4(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpCPDRD5
}

// microOpCPDRD5: T11 (cyc 10) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpCPDRD5(cpu *Z80) { cpu.next = er.microOpCPDRD6 }

// microOpCPDRD6: T12 (cyc 11) — internal ALU setup cycle.
func (er *OpsBlock) microOpCPDRD6(cpu *Z80) { cpu.next = er.microOpCPDRD7 }

// microOpCPDRD7: T13 (cyc 12) — compare A with (HL), HL--, BC--, WZ--, flags.
func (er *OpsBlock) microOpCPDRD7(cpu *Z80) {
	cpu.BlockCompareStep(-1)
	cpu.next = er.microOpCPDRD8
}

// microOpCPDRD8: T14 (cyc 13) — internal compare tail state.
func (er *OpsBlock) microOpCPDRD8(cpu *Z80) { cpu.next = er.microOpCPDRD9 }

// microOpCPDRD9: T15 (cyc 14) — internal compare tail state.
func (er *OpsBlock) microOpCPDRD9(cpu *Z80) { cpu.next = er.microOpCPDRD10 }

// microOpCPDRD10: T16 (cyc 15) — repeat check: rewind PC and add 5T if
// A != (HL) and BC != 0; otherwise finish at the 16T boundary.
func (er *OpsBlock) microOpCPDRD10(cpu *Z80) {
	if cpu.blockSrc != cpu.a && cpu.bc != 0 {
		cpu.BlockRepeatRewind()
		cpu.next = er.microOpCPDRD11
		return
	}
	er.cu.ReturnToDispatcher(cpu)
}

// microOpCPDRD11: T17 (cyc 16) — internal PC rewind cycle 1.
func (er *OpsBlock) microOpCPDRD11(cpu *Z80) { cpu.next = er.microOpCPDRD12 }

// microOpCPDRD12: T18 (cyc 17) — internal PC rewind cycle 2.
func (er *OpsBlock) microOpCPDRD12(cpu *Z80) { cpu.next = er.microOpCPDRD13 }

// microOpCPDRD13: T19 (cyc 18) — internal PC rewind cycle 3.
func (er *OpsBlock) microOpCPDRD13(cpu *Z80) { cpu.next = er.microOpCPDRD14 }

// microOpCPDRD14: T20 (cyc 19) — internal PC rewind cycle 4.
func (er *OpsBlock) microOpCPDRD14(cpu *Z80) { cpu.next = er.microOpCPDRD15 }

// microOpCPDRD15: T21 (cyc 20) — internal PC rewind cycle 5; return to dispatcher.
func (er *OpsBlock) microOpCPDRD15(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- INIR (ED B2, 21T repeat / 16T done) -----------------------------------

// microOpINIRD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpINIRD1(cpu *Z80) { cpu.next = er.microOpINIRD2 }

// microOpINIRD2: T8 (cyc 7) — M1 #2 decode state.
func (er *OpsBlock) microOpINIRD2(cpu *Z80) { cpu.next = er.microOpINIRD3 }

// microOpINIRD3: T9 (cyc 8) — M1 #2 extra internal cycle (+1T before IORQ).
func (er *OpsBlock) microOpINIRD3(cpu *Z80) { cpu.next = er.microOpINIRD4 }

// microOpINIRD4: T10 (cyc 9) — IOR cycle T1 (port address BC setup).
func (er *OpsBlock) microOpINIRD4(cpu *Z80) { cpu.next = er.microOpINIRD5 }

// microOpINIRD5: T11 (cyc 10) — IOR cycle T2 (auto wait state TW).
func (er *OpsBlock) microOpINIRD5(cpu *Z80) { cpu.next = er.microOpINIRD6 }

// microOpINIRD6: T12 (cyc 11) — IOR cycle T3: read byte from port (BC) into latch.
func (er *OpsBlock) microOpINIRD6(cpu *Z80) {
	cpu.BlockReadPort()
	cpu.next = er.microOpINIRD7
}

// microOpINIRD7: T13 (cyc 12) — IOR cycle T4.
func (er *OpsBlock) microOpINIRD7(cpu *Z80) { cpu.next = er.microOpINIRD8 }

// microOpINIRD8: T14 (cyc 13) — MW cycle T1 (address HL setup).
func (er *OpsBlock) microOpINIRD8(cpu *Z80) { cpu.next = er.microOpINIRD9 }

// microOpINIRD9: T15 (cyc 14) — MW cycle T2: write (HL), WZ=BC+1, B--, HL++, flags.
func (er *OpsBlock) microOpINIRD9(cpu *Z80) {
	cpu.BlockInputStep(1)
	cpu.next = er.microOpINIRD10
}

// microOpINIRD10: T16 (cyc 15) — MW cycle T3 & repeat check: if B != 0,
// rewind PC, apply P/V & H repeat correction, and add 5T; else return at 16T.
func (er *OpsBlock) microOpINIRD10(cpu *Z80) {
	if uint8(cpu.bc>>8) != 0 {
		cpu.BlockRepeatRewind()
		cpu.BlockRepeatFlagFix()
		cpu.next = er.microOpINIRD11
		return
	}
	er.cu.ReturnToDispatcher(cpu)
}

// microOpINIRD11: T17 (cyc 16) — internal PC rewind cycle 1.
func (er *OpsBlock) microOpINIRD11(cpu *Z80) { cpu.next = er.microOpINIRD12 }

// microOpINIRD12: T18 (cyc 17) — internal PC rewind cycle 2.
func (er *OpsBlock) microOpINIRD12(cpu *Z80) { cpu.next = er.microOpINIRD13 }

// microOpINIRD13: T19 (cyc 18) — internal PC rewind cycle 3.
func (er *OpsBlock) microOpINIRD13(cpu *Z80) { cpu.next = er.microOpINIRD14 }

// microOpINIRD14: T20 (cyc 19) — internal PC rewind cycle 4.
func (er *OpsBlock) microOpINIRD14(cpu *Z80) { cpu.next = er.microOpINIRD15 }

// microOpINIRD15: T21 (cyc 20) — internal PC rewind cycle 5; return to dispatcher.
func (er *OpsBlock) microOpINIRD15(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- INDR (ED BA, 21T repeat / 16T done) -----------------------------------

// microOpINDRD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpINDRD1(cpu *Z80) { cpu.next = er.microOpINDRD2 }

// microOpINDRD2: T8 (cyc 7) — M1 #2 decode state.
func (er *OpsBlock) microOpINDRD2(cpu *Z80) { cpu.next = er.microOpINDRD3 }

// microOpINDRD3: T9 (cyc 8) — M1 #2 extra internal cycle (+1T before IORQ).
func (er *OpsBlock) microOpINDRD3(cpu *Z80) { cpu.next = er.microOpINDRD4 }

// microOpINDRD4: T10 (cyc 9) — IOR cycle T1 (port address BC setup).
func (er *OpsBlock) microOpINDRD4(cpu *Z80) { cpu.next = er.microOpINDRD5 }

// microOpINDRD5: T11 (cyc 10) — IOR cycle T2 (auto wait state TW).
func (er *OpsBlock) microOpINDRD5(cpu *Z80) { cpu.next = er.microOpINDRD6 }

// microOpINDRD6: T12 (cyc 11) — IOR cycle T3: read byte from port (BC) into latch.
func (er *OpsBlock) microOpINDRD6(cpu *Z80) {
	cpu.BlockReadPort()
	cpu.next = er.microOpINDRD7
}

// microOpINDRD7: T13 (cyc 12) — IOR cycle T4.
func (er *OpsBlock) microOpINDRD7(cpu *Z80) { cpu.next = er.microOpINDRD8 }

// microOpINDRD8: T14 (cyc 13) — MW cycle T1 (address HL setup).
func (er *OpsBlock) microOpINDRD8(cpu *Z80) { cpu.next = er.microOpINDRD9 }

// microOpINDRD9: T15 (cyc 14) — MW cycle T2: write (HL), WZ=BC-1, B--, HL--, flags.
func (er *OpsBlock) microOpINDRD9(cpu *Z80) {
	cpu.BlockInputStep(-1)
	cpu.next = er.microOpINDRD10
}

// microOpINDRD10: T16 (cyc 15) — MW cycle T3 & repeat check: if B != 0,
// rewind PC, apply P/V & H repeat correction, and add 5T; else return at 16T.
func (er *OpsBlock) microOpINDRD10(cpu *Z80) {
	if uint8(cpu.bc>>8) != 0 {
		cpu.BlockRepeatRewind()
		cpu.BlockRepeatFlagFix()
		cpu.next = er.microOpINDRD11
		return
	}
	er.cu.ReturnToDispatcher(cpu)
}

// microOpINDRD11: T17 (cyc 16) — internal PC rewind cycle 1.
func (er *OpsBlock) microOpINDRD11(cpu *Z80) { cpu.next = er.microOpINDRD12 }

// microOpINDRD12: T18 (cyc 17) — internal PC rewind cycle 2.
func (er *OpsBlock) microOpINDRD12(cpu *Z80) { cpu.next = er.microOpINDRD13 }

// microOpINDRD13: T19 (cyc 18) — internal PC rewind cycle 3.
func (er *OpsBlock) microOpINDRD13(cpu *Z80) { cpu.next = er.microOpINDRD14 }

// microOpINDRD14: T20 (cyc 19) — internal PC rewind cycle 4.
func (er *OpsBlock) microOpINDRD14(cpu *Z80) { cpu.next = er.microOpINDRD15 }

// microOpINDRD15: T21 (cyc 20) — internal PC rewind cycle 5; return to dispatcher.
func (er *OpsBlock) microOpINDRD15(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- OTIR (ED B3, 21T repeat / 16T done) -----------------------------------

// microOpOTIRD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpOTIRD1(cpu *Z80) { cpu.next = er.microOpOTIRD2 }

// microOpOTIRD2: T8 (cyc 7) — M1 #2 decode state.
func (er *OpsBlock) microOpOTIRD2(cpu *Z80) { cpu.next = er.microOpOTIRD3 }

// microOpOTIRD3: T9 (cyc 8) — M1 #2 extra internal cycle (+1T before MR).
func (er *OpsBlock) microOpOTIRD3(cpu *Z80) { cpu.next = er.microOpOTIRD4 }

// microOpOTIRD4: T10 (cyc 9) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpOTIRD4(cpu *Z80) { cpu.next = er.microOpOTIRD5 }

// microOpOTIRD5: T11 (cyc 10) — MR cycle T2: read source byte from (HL) into latch.
func (er *OpsBlock) microOpOTIRD5(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpOTIRD6
}

// microOpOTIRD6: T12 (cyc 11) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpOTIRD6(cpu *Z80) { cpu.next = er.microOpOTIRD7 }

// microOpOTIRD7: T13 (cyc 12) — IOW cycle T1 (decrement B, port address BC setup).
func (er *OpsBlock) microOpOTIRD7(cpu *Z80) { cpu.next = er.microOpOTIRD8 }

// microOpOTIRD8: T14 (cyc 13) — IOW cycle T2 (auto wait state TW).
func (er *OpsBlock) microOpOTIRD8(cpu *Z80) { cpu.next = er.microOpOTIRD9 }

// microOpOTIRD9: T15 (cyc 14) — IOW cycle T3: B--, WZ=BC+1, out (BC), HL++, flags.
func (er *OpsBlock) microOpOTIRD9(cpu *Z80) {
	cpu.BlockOutputStep(1)
	cpu.next = er.microOpOTIRD10
}

// microOpOTIRD10: T16 (cyc 15) — IOW cycle T4 & repeat check: if B != 0,
// rewind PC, apply P/V & H repeat correction, and add 5T; else return at 16T.
func (er *OpsBlock) microOpOTIRD10(cpu *Z80) {
	if uint8(cpu.bc>>8) != 0 {
		cpu.BlockRepeatRewind()
		cpu.BlockRepeatFlagFix()
		cpu.next = er.microOpOTIRD11
		return
	}
	er.cu.ReturnToDispatcher(cpu)
}

// microOpOTIRD11: T17 (cyc 16) — internal PC rewind cycle 1.
func (er *OpsBlock) microOpOTIRD11(cpu *Z80) { cpu.next = er.microOpOTIRD12 }

// microOpOTIRD12: T18 (cyc 17) — internal PC rewind cycle 2.
func (er *OpsBlock) microOpOTIRD12(cpu *Z80) { cpu.next = er.microOpOTIRD13 }

// microOpOTIRD13: T19 (cyc 18) — internal PC rewind cycle 3.
func (er *OpsBlock) microOpOTIRD13(cpu *Z80) { cpu.next = er.microOpOTIRD14 }

// microOpOTIRD14: T20 (cyc 19) — internal PC rewind cycle 4.
func (er *OpsBlock) microOpOTIRD14(cpu *Z80) { cpu.next = er.microOpOTIRD15 }

// microOpOTIRD15: T21 (cyc 20) — internal PC rewind cycle 5; return to dispatcher.
func (er *OpsBlock) microOpOTIRD15(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}

// ---- OTDR (ED BB, 21T repeat / 16T done) -----------------------------------

// microOpOTDRD1: T7 (cyc 6) — M1 #2 refresh state.
func (er *OpsBlock) microOpOTDRD1(cpu *Z80) { cpu.next = er.microOpOTDRD2 }

// microOpOTDRD2: T8 (cyc 7) — M1 #2 decode state.
func (er *OpsBlock) microOpOTDRD2(cpu *Z80) { cpu.next = er.microOpOTDRD3 }

// microOpOTDRD3: T9 (cyc 8) — M1 #2 extra internal cycle (+1T before MR).
func (er *OpsBlock) microOpOTDRD3(cpu *Z80) { cpu.next = er.microOpOTDRD4 }

// microOpOTDRD4: T10 (cyc 9) — MR cycle T1 (address HL setup).
func (er *OpsBlock) microOpOTDRD4(cpu *Z80) { cpu.next = er.microOpOTDRD5 }

// microOpOTDRD5: T11 (cyc 10) — MR cycle T2: read source byte from (HL) into latch.
func (er *OpsBlock) microOpOTDRD5(cpu *Z80) {
	cpu.BlockReadSrc()
	cpu.next = er.microOpOTDRD6
}

// microOpOTDRD6: T12 (cyc 11) — MR cycle T3 (latch read byte).
func (er *OpsBlock) microOpOTDRD6(cpu *Z80) { cpu.next = er.microOpOTDRD7 }

// microOpOTDRD7: T13 (cyc 12) — IOW cycle T1 (decrement B, port address BC setup).
func (er *OpsBlock) microOpOTDRD7(cpu *Z80) { cpu.next = er.microOpOTDRD8 }

// microOpOTDRD8: T14 (cyc 13) — IOW cycle T2 (auto wait state TW).
func (er *OpsBlock) microOpOTDRD8(cpu *Z80) { cpu.next = er.microOpOTDRD9 }

// microOpOTDRD9: T15 (cyc 14) — IOW cycle T3: B--, WZ=BC-1, out (BC), HL--, flags.
func (er *OpsBlock) microOpOTDRD9(cpu *Z80) {
	cpu.BlockOutputStep(-1)
	cpu.next = er.microOpOTDRD10
}

// microOpOTDRD10: T16 (cyc 15) — IOW cycle T4 & repeat check: if B != 0,
// rewind PC, apply P/V & H repeat correction, and add 5T; else return at 16T.
func (er *OpsBlock) microOpOTDRD10(cpu *Z80) {
	if uint8(cpu.bc>>8) != 0 {
		cpu.BlockRepeatRewind()
		cpu.BlockRepeatFlagFix()
		cpu.next = er.microOpOTDRD11
		return
	}
	er.cu.ReturnToDispatcher(cpu)
}

// microOpOTDRD11: T17 (cyc 16) — internal PC rewind cycle 1.
func (er *OpsBlock) microOpOTDRD11(cpu *Z80) { cpu.next = er.microOpOTDRD12 }

// microOpOTDRD12: T18 (cyc 17) — internal PC rewind cycle 2.
func (er *OpsBlock) microOpOTDRD12(cpu *Z80) { cpu.next = er.microOpOTDRD13 }

// microOpOTDRD13: T19 (cyc 18) — internal PC rewind cycle 3.
func (er *OpsBlock) microOpOTDRD13(cpu *Z80) { cpu.next = er.microOpOTDRD14 }

// microOpOTDRD14: T20 (cyc 19) — internal PC rewind cycle 4.
func (er *OpsBlock) microOpOTDRD14(cpu *Z80) { cpu.next = er.microOpOTDRD15 }

// microOpOTDRD15: T21 (cyc 20) — internal PC rewind cycle 5; return to dispatcher.
func (er *OpsBlock) microOpOTDRD15(cpu *Z80) {
	er.cu.ReturnToDispatcher(cpu)
}
