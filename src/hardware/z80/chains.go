package z80

// chains.go — pre-constructed micro-op chains for common T-state counts.
// MasterChain is the master chain (30 T-states). All shorter chains (T1-T29) are
// simply entry points into MasterChain at the appropriate offset.
//
// Example:
//   T1Chain0 → MasterChain29 (1 T-state: just ReturnToDispatcher)
//   T2Chain0 → MasterChain28 (2 T-states: 2 steps to completion)
//   T30Chain0 → MasterChain0 (30 T-states: full chain)

// ---------------------------------------------------------------------------
// MasterChain — the master chain (30 T-states)
// All other chains are offsets into this chain.
// ---------------------------------------------------------------------------

func (er *ControlUnit) MasterChain0(cpu *Z80)  { cpu.next = er.GetMasterChain1() }
func (er *ControlUnit) MasterChain1(cpu *Z80)  { cpu.next = er.GetMasterChain2() }
func (er *ControlUnit) MasterChain2(cpu *Z80)  { cpu.next = er.GetMasterChain3() }
func (er *ControlUnit) MasterChain3(cpu *Z80)  { cpu.next = er.GetMasterChain4() }
func (er *ControlUnit) MasterChain4(cpu *Z80)  { cpu.next = er.GetMasterChain5() }
func (er *ControlUnit) MasterChain5(cpu *Z80)  { cpu.next = er.GetMasterChain6() }
func (er *ControlUnit) MasterChain6(cpu *Z80)  { cpu.next = er.GetMasterChain7() }
func (er *ControlUnit) MasterChain7(cpu *Z80)  { cpu.next = er.GetMasterChain8() }
func (er *ControlUnit) MasterChain8(cpu *Z80)  { cpu.next = er.GetMasterChain9() }
func (er *ControlUnit) MasterChain9(cpu *Z80)  { cpu.next = er.GetMasterChain10() }
func (er *ControlUnit) MasterChain10(cpu *Z80) { cpu.next = er.GetMasterChain11() }
func (er *ControlUnit) MasterChain11(cpu *Z80) { cpu.next = er.GetMasterChain12() }
func (er *ControlUnit) MasterChain12(cpu *Z80) { cpu.next = er.GetMasterChain13() }
func (er *ControlUnit) MasterChain13(cpu *Z80) { cpu.next = er.GetMasterChain14() }
func (er *ControlUnit) MasterChain14(cpu *Z80) { cpu.next = er.GetMasterChain15() }
func (er *ControlUnit) MasterChain15(cpu *Z80) { cpu.next = er.GetMasterChain16() }
func (er *ControlUnit) MasterChain16(cpu *Z80) { cpu.next = er.GetMasterChain17() }
func (er *ControlUnit) MasterChain17(cpu *Z80) { cpu.next = er.GetMasterChain18() }
func (er *ControlUnit) MasterChain18(cpu *Z80) { cpu.next = er.GetMasterChain19() }
func (er *ControlUnit) MasterChain19(cpu *Z80) { cpu.next = er.GetMasterChain20() }
func (er *ControlUnit) MasterChain20(cpu *Z80) { cpu.next = er.GetMasterChain21() }
func (er *ControlUnit) MasterChain21(cpu *Z80) { cpu.next = er.GetMasterChain22() }
func (er *ControlUnit) MasterChain22(cpu *Z80) { cpu.next = er.GetMasterChain23() }
func (er *ControlUnit) MasterChain23(cpu *Z80) { cpu.next = er.GetMasterChain24() }
func (er *ControlUnit) MasterChain24(cpu *Z80) { cpu.next = er.GetMasterChain25() }
func (er *ControlUnit) MasterChain25(cpu *Z80) { cpu.next = er.GetMasterChain26() }
func (er *ControlUnit) MasterChain26(cpu *Z80) { cpu.next = er.GetMasterChain27() }
func (er *ControlUnit) MasterChain27(cpu *Z80) { cpu.next = er.GetMasterChain28() }
func (er *ControlUnit) MasterChain28(cpu *Z80) { cpu.next = er.GetMasterChain29() }
func (er *ControlUnit) MasterChain29(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// Getter functions for T1-T29 chains (entry points into MasterChain)
// Each T{N}Chain0 enters MasterChain at offset (30-N), consuming N T-states.
// ---------------------------------------------------------------------------

func (er *ControlUnit) GetT1Chain0() func(cpu *Z80)  { return er.MasterChain29 }
func (er *ControlUnit) GetT2Chain0() func(cpu *Z80)  { return er.MasterChain28 }
func (er *ControlUnit) GetT3Chain0() func(cpu *Z80)  { return er.MasterChain27 }
func (er *ControlUnit) GetT4Chain0() func(cpu *Z80)  { return er.MasterChain26 }
func (er *ControlUnit) GetT5Chain0() func(cpu *Z80)  { return er.MasterChain25 }
func (er *ControlUnit) GetT6Chain0() func(cpu *Z80)  { return er.MasterChain24 }
func (er *ControlUnit) GetT7Chain0() func(cpu *Z80)  { return er.MasterChain23 }
func (er *ControlUnit) GetT8Chain0() func(cpu *Z80)  { return er.MasterChain22 }
func (er *ControlUnit) GetT9Chain0() func(cpu *Z80)  { return er.MasterChain21 }
func (er *ControlUnit) GetT10Chain0() func(cpu *Z80) { return er.MasterChain20 }
func (er *ControlUnit) GetT11Chain0() func(cpu *Z80) { return er.MasterChain19 }
func (er *ControlUnit) GetT12Chain0() func(cpu *Z80) { return er.MasterChain18 }
func (er *ControlUnit) GetT13Chain0() func(cpu *Z80) { return er.MasterChain17 }
func (er *ControlUnit) GetT14Chain0() func(cpu *Z80) { return er.MasterChain16 }
func (er *ControlUnit) GetT15Chain0() func(cpu *Z80) { return er.MasterChain15 }
func (er *ControlUnit) GetT16Chain0() func(cpu *Z80) { return er.MasterChain14 }
func (er *ControlUnit) GetT17Chain0() func(cpu *Z80) { return er.MasterChain13 }
func (er *ControlUnit) GetT18Chain0() func(cpu *Z80) { return er.MasterChain12 }
func (er *ControlUnit) GetT19Chain0() func(cpu *Z80) { return er.MasterChain11 }
func (er *ControlUnit) GetT20Chain0() func(cpu *Z80) { return er.MasterChain10 }
func (er *ControlUnit) GetT21Chain0() func(cpu *Z80) { return er.MasterChain9 }
func (er *ControlUnit) GetT22Chain0() func(cpu *Z80) { return er.MasterChain8 }
func (er *ControlUnit) GetT23Chain0() func(cpu *Z80) { return er.MasterChain7 }
func (er *ControlUnit) GetT24Chain0() func(cpu *Z80) { return er.MasterChain6 }
func (er *ControlUnit) GetT25Chain0() func(cpu *Z80) { return er.MasterChain5 }
func (er *ControlUnit) GetT26Chain0() func(cpu *Z80) { return er.MasterChain4 }
func (er *ControlUnit) GetT27Chain0() func(cpu *Z80) { return er.MasterChain3 }
func (er *ControlUnit) GetT28Chain0() func(cpu *Z80) { return er.MasterChain2 }
func (er *ControlUnit) GetT29Chain0() func(cpu *Z80) { return er.MasterChain1 }

// ---------------------------------------------------------------------------
// T30Chain — getter for MasterChain0 (30 T-state instructions)
// ---------------------------------------------------------------------------

// GetT30Chain0 returns the entry point to MasterChain for 30 T-state instructions.
func (er *ControlUnit) GetT30Chain0() func(cpu *Z80) { return er.MasterChain0 }

// ---------------------------------------------------------------------------
// Getter functions for MasterChain (the master chain)
// ---------------------------------------------------------------------------

func (er *ControlUnit) GetMasterChain0() func(cpu *Z80)  { return er.MasterChain0 }
func (er *ControlUnit) GetMasterChain1() func(cpu *Z80)  { return er.MasterChain1 }
func (er *ControlUnit) GetMasterChain2() func(cpu *Z80)  { return er.MasterChain2 }
func (er *ControlUnit) GetMasterChain3() func(cpu *Z80)  { return er.MasterChain3 }
func (er *ControlUnit) GetMasterChain4() func(cpu *Z80)  { return er.MasterChain4 }
func (er *ControlUnit) GetMasterChain5() func(cpu *Z80)  { return er.MasterChain5 }
func (er *ControlUnit) GetMasterChain6() func(cpu *Z80)  { return er.MasterChain6 }
func (er *ControlUnit) GetMasterChain7() func(cpu *Z80)  { return er.MasterChain7 }
func (er *ControlUnit) GetMasterChain8() func(cpu *Z80)  { return er.MasterChain8 }
func (er *ControlUnit) GetMasterChain9() func(cpu *Z80)  { return er.MasterChain9 }
func (er *ControlUnit) GetMasterChain10() func(cpu *Z80) { return er.MasterChain10 }
func (er *ControlUnit) GetMasterChain11() func(cpu *Z80) { return er.MasterChain11 }
func (er *ControlUnit) GetMasterChain12() func(cpu *Z80) { return er.MasterChain12 }
func (er *ControlUnit) GetMasterChain13() func(cpu *Z80) { return er.MasterChain13 }
func (er *ControlUnit) GetMasterChain14() func(cpu *Z80) { return er.MasterChain14 }
func (er *ControlUnit) GetMasterChain15() func(cpu *Z80) { return er.MasterChain15 }
func (er *ControlUnit) GetMasterChain16() func(cpu *Z80) { return er.MasterChain16 }
func (er *ControlUnit) GetMasterChain17() func(cpu *Z80) { return er.MasterChain17 }
func (er *ControlUnit) GetMasterChain18() func(cpu *Z80) { return er.MasterChain18 }
func (er *ControlUnit) GetMasterChain19() func(cpu *Z80) { return er.MasterChain19 }
func (er *ControlUnit) GetMasterChain20() func(cpu *Z80) { return er.MasterChain20 }
func (er *ControlUnit) GetMasterChain21() func(cpu *Z80) { return er.MasterChain21 }
func (er *ControlUnit) GetMasterChain22() func(cpu *Z80) { return er.MasterChain22 }
func (er *ControlUnit) GetMasterChain23() func(cpu *Z80) { return er.MasterChain23 }
func (er *ControlUnit) GetMasterChain24() func(cpu *Z80) { return er.MasterChain24 }
func (er *ControlUnit) GetMasterChain25() func(cpu *Z80) { return er.MasterChain25 }
func (er *ControlUnit) GetMasterChain26() func(cpu *Z80) { return er.MasterChain26 }
func (er *ControlUnit) GetMasterChain27() func(cpu *Z80) { return er.MasterChain27 }
func (er *ControlUnit) GetMasterChain28() func(cpu *Z80) { return er.MasterChain28 }
func (er *ControlUnit) GetMasterChain29() func(cpu *Z80) { return er.MasterChain29 }
