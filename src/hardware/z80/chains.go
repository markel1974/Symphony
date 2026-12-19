package z80

// chains.go — pre-constructed micro-op chains for common T-state counts.
// Each chain TNChain0..TNChain(N-1) represents N T-states.
// Instructions point to these chains to consume idle cycles or to pad
// multi-phase operations, instead of defining per-instruction chains.

// ---------------------------------------------------------------------------
// 1 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T1Chain0(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 2 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T2Chain0(cpu *Z80) { cpu.next = er.GetT2Chain1() }
func (er *ControlUnit) T2Chain1(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 3 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T3Chain0(cpu *Z80) { cpu.next = er.GetT3Chain1() }
func (er *ControlUnit) T3Chain1(cpu *Z80) { cpu.next = er.GetT3Chain2() }
func (er *ControlUnit) T3Chain2(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 4 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T4Chain0(cpu *Z80) { cpu.next = er.GetT4Chain1() }
func (er *ControlUnit) T4Chain1(cpu *Z80) { cpu.next = er.GetT4Chain2() }
func (er *ControlUnit) T4Chain2(cpu *Z80) { cpu.next = er.GetT4Chain3() }
func (er *ControlUnit) T4Chain3(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 5 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T5Chain0(cpu *Z80) { cpu.next = er.GetT5Chain1() }
func (er *ControlUnit) T5Chain1(cpu *Z80) { cpu.next = er.GetT5Chain2() }
func (er *ControlUnit) T5Chain2(cpu *Z80) { cpu.next = er.GetT5Chain3() }
func (er *ControlUnit) T5Chain3(cpu *Z80) { cpu.next = er.GetT5Chain4() }
func (er *ControlUnit) T5Chain4(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 6 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T6Chain0(cpu *Z80) { cpu.next = er.GetT6Chain1() }
func (er *ControlUnit) T6Chain1(cpu *Z80) { cpu.next = er.GetT6Chain2() }
func (er *ControlUnit) T6Chain2(cpu *Z80) { cpu.next = er.GetT6Chain3() }
func (er *ControlUnit) T6Chain3(cpu *Z80) { cpu.next = er.GetT6Chain4() }
func (er *ControlUnit) T6Chain4(cpu *Z80) { cpu.next = er.GetT6Chain5() }
func (er *ControlUnit) T6Chain5(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 7 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T7Chain0(cpu *Z80) { cpu.next = er.GetT7Chain1() }
func (er *ControlUnit) T7Chain1(cpu *Z80) { cpu.next = er.GetT7Chain2() }
func (er *ControlUnit) T7Chain2(cpu *Z80) { cpu.next = er.GetT7Chain3() }
func (er *ControlUnit) T7Chain3(cpu *Z80) { cpu.next = er.GetT7Chain4() }
func (er *ControlUnit) T7Chain4(cpu *Z80) { cpu.next = er.GetT7Chain5() }
func (er *ControlUnit) T7Chain5(cpu *Z80) { cpu.next = er.GetT7Chain6() }
func (er *ControlUnit) T7Chain6(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 8 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T8Chain0(cpu *Z80) { cpu.next = er.GetT8Chain1() }
func (er *ControlUnit) T8Chain1(cpu *Z80) { cpu.next = er.GetT8Chain2() }
func (er *ControlUnit) T8Chain2(cpu *Z80) { cpu.next = er.GetT8Chain3() }
func (er *ControlUnit) T8Chain3(cpu *Z80) { cpu.next = er.GetT8Chain4() }
func (er *ControlUnit) T8Chain4(cpu *Z80) { cpu.next = er.GetT8Chain5() }
func (er *ControlUnit) T8Chain5(cpu *Z80) { cpu.next = er.GetT8Chain6() }
func (er *ControlUnit) T8Chain6(cpu *Z80) { cpu.next = er.GetT8Chain7() }
func (er *ControlUnit) T8Chain7(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 9 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T9Chain0(cpu *Z80) { cpu.next = er.GetT9Chain1() }
func (er *ControlUnit) T9Chain1(cpu *Z80) { cpu.next = er.GetT9Chain2() }
func (er *ControlUnit) T9Chain2(cpu *Z80) { cpu.next = er.GetT9Chain3() }
func (er *ControlUnit) T9Chain3(cpu *Z80) { cpu.next = er.GetT9Chain4() }
func (er *ControlUnit) T9Chain4(cpu *Z80) { cpu.next = er.GetT9Chain5() }
func (er *ControlUnit) T9Chain5(cpu *Z80) { cpu.next = er.GetT9Chain6() }
func (er *ControlUnit) T9Chain6(cpu *Z80) { cpu.next = er.GetT9Chain7() }
func (er *ControlUnit) T9Chain7(cpu *Z80) { cpu.next = er.GetT9Chain8() }
func (er *ControlUnit) T9Chain8(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 10 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T10Chain0(cpu *Z80) { cpu.next = er.GetT10Chain1() }
func (er *ControlUnit) T10Chain1(cpu *Z80) { cpu.next = er.GetT10Chain2() }
func (er *ControlUnit) T10Chain2(cpu *Z80) { cpu.next = er.GetT10Chain3() }
func (er *ControlUnit) T10Chain3(cpu *Z80) { cpu.next = er.GetT10Chain4() }
func (er *ControlUnit) T10Chain4(cpu *Z80) { cpu.next = er.GetT10Chain5() }
func (er *ControlUnit) T10Chain5(cpu *Z80) { cpu.next = er.GetT10Chain6() }
func (er *ControlUnit) T10Chain6(cpu *Z80) { cpu.next = er.GetT10Chain7() }
func (er *ControlUnit) T10Chain7(cpu *Z80) { cpu.next = er.GetT10Chain8() }
func (er *ControlUnit) T10Chain8(cpu *Z80) { cpu.next = er.GetT10Chain9() }
func (er *ControlUnit) T10Chain9(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 11 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T11Chain0(cpu *Z80)  { cpu.next = er.GetT11Chain1() }
func (er *ControlUnit) T11Chain1(cpu *Z80)  { cpu.next = er.GetT11Chain2() }
func (er *ControlUnit) T11Chain2(cpu *Z80)  { cpu.next = er.GetT11Chain3() }
func (er *ControlUnit) T11Chain3(cpu *Z80)  { cpu.next = er.GetT11Chain4() }
func (er *ControlUnit) T11Chain4(cpu *Z80)  { cpu.next = er.GetT11Chain5() }
func (er *ControlUnit) T11Chain5(cpu *Z80)  { cpu.next = er.GetT11Chain6() }
func (er *ControlUnit) T11Chain6(cpu *Z80)  { cpu.next = er.GetT11Chain7() }
func (er *ControlUnit) T11Chain7(cpu *Z80)  { cpu.next = er.GetT11Chain8() }
func (er *ControlUnit) T11Chain8(cpu *Z80)  { cpu.next = er.GetT11Chain9() }
func (er *ControlUnit) T11Chain9(cpu *Z80)  { cpu.next = er.GetT11Chain10() }
func (er *ControlUnit) T11Chain10(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 12 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T12Chain0(cpu *Z80)  { cpu.next = er.GetT12Chain1() }
func (er *ControlUnit) T12Chain1(cpu *Z80)  { cpu.next = er.GetT12Chain2() }
func (er *ControlUnit) T12Chain2(cpu *Z80)  { cpu.next = er.GetT12Chain3() }
func (er *ControlUnit) T12Chain3(cpu *Z80)  { cpu.next = er.GetT12Chain4() }
func (er *ControlUnit) T12Chain4(cpu *Z80)  { cpu.next = er.GetT12Chain5() }
func (er *ControlUnit) T12Chain5(cpu *Z80)  { cpu.next = er.GetT12Chain6() }
func (er *ControlUnit) T12Chain6(cpu *Z80)  { cpu.next = er.GetT12Chain7() }
func (er *ControlUnit) T12Chain7(cpu *Z80)  { cpu.next = er.GetT12Chain8() }
func (er *ControlUnit) T12Chain8(cpu *Z80)  { cpu.next = er.GetT12Chain9() }
func (er *ControlUnit) T12Chain9(cpu *Z80)  { cpu.next = er.GetT12Chain10() }
func (er *ControlUnit) T12Chain10(cpu *Z80) { cpu.next = er.GetT12Chain11() }
func (er *ControlUnit) T12Chain11(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 13 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T13Chain0(cpu *Z80)  { cpu.next = er.GetT13Chain1() }
func (er *ControlUnit) T13Chain1(cpu *Z80)  { cpu.next = er.GetT13Chain2() }
func (er *ControlUnit) T13Chain2(cpu *Z80)  { cpu.next = er.GetT13Chain3() }
func (er *ControlUnit) T13Chain3(cpu *Z80)  { cpu.next = er.GetT13Chain4() }
func (er *ControlUnit) T13Chain4(cpu *Z80)  { cpu.next = er.GetT13Chain5() }
func (er *ControlUnit) T13Chain5(cpu *Z80)  { cpu.next = er.GetT13Chain6() }
func (er *ControlUnit) T13Chain6(cpu *Z80)  { cpu.next = er.GetT13Chain7() }
func (er *ControlUnit) T13Chain7(cpu *Z80)  { cpu.next = er.GetT13Chain8() }
func (er *ControlUnit) T13Chain8(cpu *Z80)  { cpu.next = er.GetT13Chain9() }
func (er *ControlUnit) T13Chain9(cpu *Z80)  { cpu.next = er.GetT13Chain10() }
func (er *ControlUnit) T13Chain10(cpu *Z80) { cpu.next = er.GetT13Chain11() }
func (er *ControlUnit) T13Chain11(cpu *Z80) { cpu.next = er.GetT13Chain12() }
func (er *ControlUnit) T13Chain12(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 14 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T14Chain0(cpu *Z80)  { cpu.next = er.GetT14Chain1() }
func (er *ControlUnit) T14Chain1(cpu *Z80)  { cpu.next = er.GetT14Chain2() }
func (er *ControlUnit) T14Chain2(cpu *Z80)  { cpu.next = er.GetT14Chain3() }
func (er *ControlUnit) T14Chain3(cpu *Z80)  { cpu.next = er.GetT14Chain4() }
func (er *ControlUnit) T14Chain4(cpu *Z80)  { cpu.next = er.GetT14Chain5() }
func (er *ControlUnit) T14Chain5(cpu *Z80)  { cpu.next = er.GetT14Chain6() }
func (er *ControlUnit) T14Chain6(cpu *Z80)  { cpu.next = er.GetT14Chain7() }
func (er *ControlUnit) T14Chain7(cpu *Z80)  { cpu.next = er.GetT14Chain8() }
func (er *ControlUnit) T14Chain8(cpu *Z80)  { cpu.next = er.GetT14Chain9() }
func (er *ControlUnit) T14Chain9(cpu *Z80)  { cpu.next = er.GetT14Chain10() }
func (er *ControlUnit) T14Chain10(cpu *Z80) { cpu.next = er.GetT14Chain11() }
func (er *ControlUnit) T14Chain11(cpu *Z80) { cpu.next = er.GetT14Chain12() }
func (er *ControlUnit) T14Chain12(cpu *Z80) { cpu.next = er.GetT14Chain13() }
func (er *ControlUnit) T14Chain13(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 15 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T15Chain0(cpu *Z80)  { cpu.next = er.GetT15Chain1() }
func (er *ControlUnit) T15Chain1(cpu *Z80)  { cpu.next = er.GetT15Chain2() }
func (er *ControlUnit) T15Chain2(cpu *Z80)  { cpu.next = er.GetT15Chain3() }
func (er *ControlUnit) T15Chain3(cpu *Z80)  { cpu.next = er.GetT15Chain4() }
func (er *ControlUnit) T15Chain4(cpu *Z80)  { cpu.next = er.GetT15Chain5() }
func (er *ControlUnit) T15Chain5(cpu *Z80)  { cpu.next = er.GetT15Chain6() }
func (er *ControlUnit) T15Chain6(cpu *Z80)  { cpu.next = er.GetT15Chain7() }
func (er *ControlUnit) T15Chain7(cpu *Z80)  { cpu.next = er.GetT15Chain8() }
func (er *ControlUnit) T15Chain8(cpu *Z80)  { cpu.next = er.GetT15Chain9() }
func (er *ControlUnit) T15Chain9(cpu *Z80)  { cpu.next = er.GetT15Chain10() }
func (er *ControlUnit) T15Chain10(cpu *Z80) { cpu.next = er.GetT15Chain11() }
func (er *ControlUnit) T15Chain11(cpu *Z80) { cpu.next = er.GetT15Chain12() }
func (er *ControlUnit) T15Chain12(cpu *Z80) { cpu.next = er.GetT15Chain13() }
func (er *ControlUnit) T15Chain13(cpu *Z80) { cpu.next = er.GetT15Chain14() }
func (er *ControlUnit) T15Chain14(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 16 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T16Chain0(cpu *Z80)  { cpu.next = er.GetT16Chain1() }
func (er *ControlUnit) T16Chain1(cpu *Z80)  { cpu.next = er.GetT16Chain2() }
func (er *ControlUnit) T16Chain2(cpu *Z80)  { cpu.next = er.GetT16Chain3() }
func (er *ControlUnit) T16Chain3(cpu *Z80)  { cpu.next = er.GetT16Chain4() }
func (er *ControlUnit) T16Chain4(cpu *Z80)  { cpu.next = er.GetT16Chain5() }
func (er *ControlUnit) T16Chain5(cpu *Z80)  { cpu.next = er.GetT16Chain6() }
func (er *ControlUnit) T16Chain6(cpu *Z80)  { cpu.next = er.GetT16Chain7() }
func (er *ControlUnit) T16Chain7(cpu *Z80)  { cpu.next = er.GetT16Chain8() }
func (er *ControlUnit) T16Chain8(cpu *Z80)  { cpu.next = er.GetT16Chain9() }
func (er *ControlUnit) T16Chain9(cpu *Z80)  { cpu.next = er.GetT16Chain10() }
func (er *ControlUnit) T16Chain10(cpu *Z80) { cpu.next = er.GetT16Chain11() }
func (er *ControlUnit) T16Chain11(cpu *Z80) { cpu.next = er.GetT16Chain12() }
func (er *ControlUnit) T16Chain12(cpu *Z80) { cpu.next = er.GetT16Chain13() }
func (er *ControlUnit) T16Chain13(cpu *Z80) { cpu.next = er.GetT16Chain14() }
func (er *ControlUnit) T16Chain14(cpu *Z80) { cpu.next = er.GetT16Chain15() }
func (er *ControlUnit) T16Chain15(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 17 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T17Chain0(cpu *Z80)  { cpu.next = er.GetT17Chain1() }
func (er *ControlUnit) T17Chain1(cpu *Z80)  { cpu.next = er.GetT17Chain2() }
func (er *ControlUnit) T17Chain2(cpu *Z80)  { cpu.next = er.GetT17Chain3() }
func (er *ControlUnit) T17Chain3(cpu *Z80)  { cpu.next = er.GetT17Chain4() }
func (er *ControlUnit) T17Chain4(cpu *Z80)  { cpu.next = er.GetT17Chain5() }
func (er *ControlUnit) T17Chain5(cpu *Z80)  { cpu.next = er.GetT17Chain6() }
func (er *ControlUnit) T17Chain6(cpu *Z80)  { cpu.next = er.GetT17Chain7() }
func (er *ControlUnit) T17Chain7(cpu *Z80)  { cpu.next = er.GetT17Chain8() }
func (er *ControlUnit) T17Chain8(cpu *Z80)  { cpu.next = er.GetT17Chain9() }
func (er *ControlUnit) T17Chain9(cpu *Z80)  { cpu.next = er.GetT17Chain10() }
func (er *ControlUnit) T17Chain10(cpu *Z80) { cpu.next = er.GetT17Chain11() }
func (er *ControlUnit) T17Chain11(cpu *Z80) { cpu.next = er.GetT17Chain12() }
func (er *ControlUnit) T17Chain12(cpu *Z80) { cpu.next = er.GetT17Chain13() }
func (er *ControlUnit) T17Chain13(cpu *Z80) { cpu.next = er.GetT17Chain14() }
func (er *ControlUnit) T17Chain14(cpu *Z80) { cpu.next = er.GetT17Chain15() }
func (er *ControlUnit) T17Chain15(cpu *Z80) { cpu.next = er.GetT17Chain16() }
func (er *ControlUnit) T17Chain16(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 18 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T18Chain0(cpu *Z80)  { cpu.next = er.GetT18Chain1() }
func (er *ControlUnit) T18Chain1(cpu *Z80)  { cpu.next = er.GetT18Chain2() }
func (er *ControlUnit) T18Chain2(cpu *Z80)  { cpu.next = er.GetT18Chain3() }
func (er *ControlUnit) T18Chain3(cpu *Z80)  { cpu.next = er.GetT18Chain4() }
func (er *ControlUnit) T18Chain4(cpu *Z80)  { cpu.next = er.GetT18Chain5() }
func (er *ControlUnit) T18Chain5(cpu *Z80)  { cpu.next = er.GetT18Chain6() }
func (er *ControlUnit) T18Chain6(cpu *Z80)  { cpu.next = er.GetT18Chain7() }
func (er *ControlUnit) T18Chain7(cpu *Z80)  { cpu.next = er.GetT18Chain8() }
func (er *ControlUnit) T18Chain8(cpu *Z80)  { cpu.next = er.GetT18Chain9() }
func (er *ControlUnit) T18Chain9(cpu *Z80)  { cpu.next = er.GetT18Chain10() }
func (er *ControlUnit) T18Chain10(cpu *Z80) { cpu.next = er.GetT18Chain11() }
func (er *ControlUnit) T18Chain11(cpu *Z80) { cpu.next = er.GetT18Chain12() }
func (er *ControlUnit) T18Chain12(cpu *Z80) { cpu.next = er.GetT18Chain13() }
func (er *ControlUnit) T18Chain13(cpu *Z80) { cpu.next = er.GetT18Chain14() }
func (er *ControlUnit) T18Chain14(cpu *Z80) { cpu.next = er.GetT18Chain15() }
func (er *ControlUnit) T18Chain15(cpu *Z80) { cpu.next = er.GetT18Chain16() }
func (er *ControlUnit) T18Chain16(cpu *Z80) { cpu.next = er.GetT18Chain17() }
func (er *ControlUnit) T18Chain17(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 19 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T19Chain0(cpu *Z80)  { cpu.next = er.GetT19Chain1() }
func (er *ControlUnit) T19Chain1(cpu *Z80)  { cpu.next = er.GetT19Chain2() }
func (er *ControlUnit) T19Chain2(cpu *Z80)  { cpu.next = er.GetT19Chain3() }
func (er *ControlUnit) T19Chain3(cpu *Z80)  { cpu.next = er.GetT19Chain4() }
func (er *ControlUnit) T19Chain4(cpu *Z80)  { cpu.next = er.GetT19Chain5() }
func (er *ControlUnit) T19Chain5(cpu *Z80)  { cpu.next = er.GetT19Chain6() }
func (er *ControlUnit) T19Chain6(cpu *Z80)  { cpu.next = er.GetT19Chain7() }
func (er *ControlUnit) T19Chain7(cpu *Z80)  { cpu.next = er.GetT19Chain8() }
func (er *ControlUnit) T19Chain8(cpu *Z80)  { cpu.next = er.GetT19Chain9() }
func (er *ControlUnit) T19Chain9(cpu *Z80)  { cpu.next = er.GetT19Chain10() }
func (er *ControlUnit) T19Chain10(cpu *Z80) { cpu.next = er.GetT19Chain11() }
func (er *ControlUnit) T19Chain11(cpu *Z80) { cpu.next = er.GetT19Chain12() }
func (er *ControlUnit) T19Chain12(cpu *Z80) { cpu.next = er.GetT19Chain13() }
func (er *ControlUnit) T19Chain13(cpu *Z80) { cpu.next = er.GetT19Chain14() }
func (er *ControlUnit) T19Chain14(cpu *Z80) { cpu.next = er.GetT19Chain15() }
func (er *ControlUnit) T19Chain15(cpu *Z80) { cpu.next = er.GetT19Chain16() }
func (er *ControlUnit) T19Chain16(cpu *Z80) { cpu.next = er.GetT19Chain17() }
func (er *ControlUnit) T19Chain17(cpu *Z80) { cpu.next = er.GetT19Chain18() }
func (er *ControlUnit) T19Chain18(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 20 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T20Chain0(cpu *Z80)  { cpu.next = er.GetT20Chain1() }
func (er *ControlUnit) T20Chain1(cpu *Z80)  { cpu.next = er.GetT20Chain2() }
func (er *ControlUnit) T20Chain2(cpu *Z80)  { cpu.next = er.GetT20Chain3() }
func (er *ControlUnit) T20Chain3(cpu *Z80)  { cpu.next = er.GetT20Chain4() }
func (er *ControlUnit) T20Chain4(cpu *Z80)  { cpu.next = er.GetT20Chain5() }
func (er *ControlUnit) T20Chain5(cpu *Z80)  { cpu.next = er.GetT20Chain6() }
func (er *ControlUnit) T20Chain6(cpu *Z80)  { cpu.next = er.GetT20Chain7() }
func (er *ControlUnit) T20Chain7(cpu *Z80)  { cpu.next = er.GetT20Chain8() }
func (er *ControlUnit) T20Chain8(cpu *Z80)  { cpu.next = er.GetT20Chain9() }
func (er *ControlUnit) T20Chain9(cpu *Z80)  { cpu.next = er.GetT20Chain10() }
func (er *ControlUnit) T20Chain10(cpu *Z80) { cpu.next = er.GetT20Chain11() }
func (er *ControlUnit) T20Chain11(cpu *Z80) { cpu.next = er.GetT20Chain12() }
func (er *ControlUnit) T20Chain12(cpu *Z80) { cpu.next = er.GetT20Chain13() }
func (er *ControlUnit) T20Chain13(cpu *Z80) { cpu.next = er.GetT20Chain14() }
func (er *ControlUnit) T20Chain14(cpu *Z80) { cpu.next = er.GetT20Chain15() }
func (er *ControlUnit) T20Chain15(cpu *Z80) { cpu.next = er.GetT20Chain16() }
func (er *ControlUnit) T20Chain16(cpu *Z80) { cpu.next = er.GetT20Chain17() }
func (er *ControlUnit) T20Chain17(cpu *Z80) { cpu.next = er.GetT20Chain18() }
func (er *ControlUnit) T20Chain18(cpu *Z80) { cpu.next = er.GetT20Chain19() }
func (er *ControlUnit) T20Chain19(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 21 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T21Chain0(cpu *Z80)  { cpu.next = er.GetT21Chain1() }
func (er *ControlUnit) T21Chain1(cpu *Z80)  { cpu.next = er.GetT21Chain2() }
func (er *ControlUnit) T21Chain2(cpu *Z80)  { cpu.next = er.GetT21Chain3() }
func (er *ControlUnit) T21Chain3(cpu *Z80)  { cpu.next = er.GetT21Chain4() }
func (er *ControlUnit) T21Chain4(cpu *Z80)  { cpu.next = er.GetT21Chain5() }
func (er *ControlUnit) T21Chain5(cpu *Z80)  { cpu.next = er.GetT21Chain6() }
func (er *ControlUnit) T21Chain6(cpu *Z80)  { cpu.next = er.GetT21Chain7() }
func (er *ControlUnit) T21Chain7(cpu *Z80)  { cpu.next = er.GetT21Chain8() }
func (er *ControlUnit) T21Chain8(cpu *Z80)  { cpu.next = er.GetT21Chain9() }
func (er *ControlUnit) T21Chain9(cpu *Z80)  { cpu.next = er.GetT21Chain10() }
func (er *ControlUnit) T21Chain10(cpu *Z80) { cpu.next = er.GetT21Chain11() }
func (er *ControlUnit) T21Chain11(cpu *Z80) { cpu.next = er.GetT21Chain12() }
func (er *ControlUnit) T21Chain12(cpu *Z80) { cpu.next = er.GetT21Chain13() }
func (er *ControlUnit) T21Chain13(cpu *Z80) { cpu.next = er.GetT21Chain14() }
func (er *ControlUnit) T21Chain14(cpu *Z80) { cpu.next = er.GetT21Chain15() }
func (er *ControlUnit) T21Chain15(cpu *Z80) { cpu.next = er.GetT21Chain16() }
func (er *ControlUnit) T21Chain16(cpu *Z80) { cpu.next = er.GetT21Chain17() }
func (er *ControlUnit) T21Chain17(cpu *Z80) { cpu.next = er.GetT21Chain18() }
func (er *ControlUnit) T21Chain18(cpu *Z80) { cpu.next = er.GetT21Chain19() }
func (er *ControlUnit) T21Chain19(cpu *Z80) { cpu.next = er.GetT21Chain20() }
func (er *ControlUnit) T21Chain20(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 22 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T22Chain0(cpu *Z80)  { cpu.next = er.GetT22Chain1() }
func (er *ControlUnit) T22Chain1(cpu *Z80)  { cpu.next = er.GetT22Chain2() }
func (er *ControlUnit) T22Chain2(cpu *Z80)  { cpu.next = er.GetT22Chain3() }
func (er *ControlUnit) T22Chain3(cpu *Z80)  { cpu.next = er.GetT22Chain4() }
func (er *ControlUnit) T22Chain4(cpu *Z80)  { cpu.next = er.GetT22Chain5() }
func (er *ControlUnit) T22Chain5(cpu *Z80)  { cpu.next = er.GetT22Chain6() }
func (er *ControlUnit) T22Chain6(cpu *Z80)  { cpu.next = er.GetT22Chain7() }
func (er *ControlUnit) T22Chain7(cpu *Z80)  { cpu.next = er.GetT22Chain8() }
func (er *ControlUnit) T22Chain8(cpu *Z80)  { cpu.next = er.GetT22Chain9() }
func (er *ControlUnit) T22Chain9(cpu *Z80)  { cpu.next = er.GetT22Chain10() }
func (er *ControlUnit) T22Chain10(cpu *Z80) { cpu.next = er.GetT22Chain11() }
func (er *ControlUnit) T22Chain11(cpu *Z80) { cpu.next = er.GetT22Chain12() }
func (er *ControlUnit) T22Chain12(cpu *Z80) { cpu.next = er.GetT22Chain13() }
func (er *ControlUnit) T22Chain13(cpu *Z80) { cpu.next = er.GetT22Chain14() }
func (er *ControlUnit) T22Chain14(cpu *Z80) { cpu.next = er.GetT22Chain15() }
func (er *ControlUnit) T22Chain15(cpu *Z80) { cpu.next = er.GetT22Chain16() }
func (er *ControlUnit) T22Chain16(cpu *Z80) { cpu.next = er.GetT22Chain17() }
func (er *ControlUnit) T22Chain17(cpu *Z80) { cpu.next = er.GetT22Chain18() }
func (er *ControlUnit) T22Chain18(cpu *Z80) { cpu.next = er.GetT22Chain19() }
func (er *ControlUnit) T22Chain19(cpu *Z80) { cpu.next = er.GetT22Chain20() }
func (er *ControlUnit) T22Chain20(cpu *Z80) { cpu.next = er.GetT22Chain21() }
func (er *ControlUnit) T22Chain21(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 23 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T23Chain0(cpu *Z80)  { cpu.next = er.GetT23Chain1() }
func (er *ControlUnit) T23Chain1(cpu *Z80)  { cpu.next = er.GetT23Chain2() }
func (er *ControlUnit) T23Chain2(cpu *Z80)  { cpu.next = er.GetT23Chain3() }
func (er *ControlUnit) T23Chain3(cpu *Z80)  { cpu.next = er.GetT23Chain4() }
func (er *ControlUnit) T23Chain4(cpu *Z80)  { cpu.next = er.GetT23Chain5() }
func (er *ControlUnit) T23Chain5(cpu *Z80)  { cpu.next = er.GetT23Chain6() }
func (er *ControlUnit) T23Chain6(cpu *Z80)  { cpu.next = er.GetT23Chain7() }
func (er *ControlUnit) T23Chain7(cpu *Z80)  { cpu.next = er.GetT23Chain8() }
func (er *ControlUnit) T23Chain8(cpu *Z80)  { cpu.next = er.GetT23Chain9() }
func (er *ControlUnit) T23Chain9(cpu *Z80)  { cpu.next = er.GetT23Chain10() }
func (er *ControlUnit) T23Chain10(cpu *Z80) { cpu.next = er.GetT23Chain11() }
func (er *ControlUnit) T23Chain11(cpu *Z80) { cpu.next = er.GetT23Chain12() }
func (er *ControlUnit) T23Chain12(cpu *Z80) { cpu.next = er.GetT23Chain13() }
func (er *ControlUnit) T23Chain13(cpu *Z80) { cpu.next = er.GetT23Chain14() }
func (er *ControlUnit) T23Chain14(cpu *Z80) { cpu.next = er.GetT23Chain15() }
func (er *ControlUnit) T23Chain15(cpu *Z80) { cpu.next = er.GetT23Chain16() }
func (er *ControlUnit) T23Chain16(cpu *Z80) { cpu.next = er.GetT23Chain17() }
func (er *ControlUnit) T23Chain17(cpu *Z80) { cpu.next = er.GetT23Chain18() }
func (er *ControlUnit) T23Chain18(cpu *Z80) { cpu.next = er.GetT23Chain19() }
func (er *ControlUnit) T23Chain19(cpu *Z80) { cpu.next = er.GetT23Chain20() }
func (er *ControlUnit) T23Chain20(cpu *Z80) { cpu.next = er.GetT23Chain21() }
func (er *ControlUnit) T23Chain21(cpu *Z80) { cpu.next = er.GetT23Chain22() }
func (er *ControlUnit) T23Chain22(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 24 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T24Chain0(cpu *Z80)  { cpu.next = er.GetT24Chain1() }
func (er *ControlUnit) T24Chain1(cpu *Z80)  { cpu.next = er.GetT24Chain2() }
func (er *ControlUnit) T24Chain2(cpu *Z80)  { cpu.next = er.GetT24Chain3() }
func (er *ControlUnit) T24Chain3(cpu *Z80)  { cpu.next = er.GetT24Chain4() }
func (er *ControlUnit) T24Chain4(cpu *Z80)  { cpu.next = er.GetT24Chain5() }
func (er *ControlUnit) T24Chain5(cpu *Z80)  { cpu.next = er.GetT24Chain6() }
func (er *ControlUnit) T24Chain6(cpu *Z80)  { cpu.next = er.GetT24Chain7() }
func (er *ControlUnit) T24Chain7(cpu *Z80)  { cpu.next = er.GetT24Chain8() }
func (er *ControlUnit) T24Chain8(cpu *Z80)  { cpu.next = er.GetT24Chain9() }
func (er *ControlUnit) T24Chain9(cpu *Z80)  { cpu.next = er.GetT24Chain10() }
func (er *ControlUnit) T24Chain10(cpu *Z80) { cpu.next = er.GetT24Chain11() }
func (er *ControlUnit) T24Chain11(cpu *Z80) { cpu.next = er.GetT24Chain12() }
func (er *ControlUnit) T24Chain12(cpu *Z80) { cpu.next = er.GetT24Chain13() }
func (er *ControlUnit) T24Chain13(cpu *Z80) { cpu.next = er.GetT24Chain14() }
func (er *ControlUnit) T24Chain14(cpu *Z80) { cpu.next = er.GetT24Chain15() }
func (er *ControlUnit) T24Chain15(cpu *Z80) { cpu.next = er.GetT24Chain16() }
func (er *ControlUnit) T24Chain16(cpu *Z80) { cpu.next = er.GetT24Chain17() }
func (er *ControlUnit) T24Chain17(cpu *Z80) { cpu.next = er.GetT24Chain18() }
func (er *ControlUnit) T24Chain18(cpu *Z80) { cpu.next = er.GetT24Chain19() }
func (er *ControlUnit) T24Chain19(cpu *Z80) { cpu.next = er.GetT24Chain20() }
func (er *ControlUnit) T24Chain20(cpu *Z80) { cpu.next = er.GetT24Chain21() }
func (er *ControlUnit) T24Chain21(cpu *Z80) { cpu.next = er.GetT24Chain22() }
func (er *ControlUnit) T24Chain22(cpu *Z80) { cpu.next = er.GetT24Chain23() }
func (er *ControlUnit) T24Chain23(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 25 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T25Chain0(cpu *Z80)  { cpu.next = er.GetT25Chain1() }
func (er *ControlUnit) T25Chain1(cpu *Z80)  { cpu.next = er.GetT25Chain2() }
func (er *ControlUnit) T25Chain2(cpu *Z80)  { cpu.next = er.GetT25Chain3() }
func (er *ControlUnit) T25Chain3(cpu *Z80)  { cpu.next = er.GetT25Chain4() }
func (er *ControlUnit) T25Chain4(cpu *Z80)  { cpu.next = er.GetT25Chain5() }
func (er *ControlUnit) T25Chain5(cpu *Z80)  { cpu.next = er.GetT25Chain6() }
func (er *ControlUnit) T25Chain6(cpu *Z80)  { cpu.next = er.GetT25Chain7() }
func (er *ControlUnit) T25Chain7(cpu *Z80)  { cpu.next = er.GetT25Chain8() }
func (er *ControlUnit) T25Chain8(cpu *Z80)  { cpu.next = er.GetT25Chain9() }
func (er *ControlUnit) T25Chain9(cpu *Z80)  { cpu.next = er.GetT25Chain10() }
func (er *ControlUnit) T25Chain10(cpu *Z80) { cpu.next = er.GetT25Chain11() }
func (er *ControlUnit) T25Chain11(cpu *Z80) { cpu.next = er.GetT25Chain12() }
func (er *ControlUnit) T25Chain12(cpu *Z80) { cpu.next = er.GetT25Chain13() }
func (er *ControlUnit) T25Chain13(cpu *Z80) { cpu.next = er.GetT25Chain14() }
func (er *ControlUnit) T25Chain14(cpu *Z80) { cpu.next = er.GetT25Chain15() }
func (er *ControlUnit) T25Chain15(cpu *Z80) { cpu.next = er.GetT25Chain16() }
func (er *ControlUnit) T25Chain16(cpu *Z80) { cpu.next = er.GetT25Chain17() }
func (er *ControlUnit) T25Chain17(cpu *Z80) { cpu.next = er.GetT25Chain18() }
func (er *ControlUnit) T25Chain18(cpu *Z80) { cpu.next = er.GetT25Chain19() }
func (er *ControlUnit) T25Chain19(cpu *Z80) { cpu.next = er.GetT25Chain20() }
func (er *ControlUnit) T25Chain20(cpu *Z80) { cpu.next = er.GetT25Chain21() }
func (er *ControlUnit) T25Chain21(cpu *Z80) { cpu.next = er.GetT25Chain22() }
func (er *ControlUnit) T25Chain22(cpu *Z80) { cpu.next = er.GetT25Chain23() }
func (er *ControlUnit) T25Chain23(cpu *Z80) { cpu.next = er.GetT25Chain24() }
func (er *ControlUnit) T25Chain24(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 26 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T26Chain0(cpu *Z80)  { cpu.next = er.GetT26Chain1() }
func (er *ControlUnit) T26Chain1(cpu *Z80)  { cpu.next = er.GetT26Chain2() }
func (er *ControlUnit) T26Chain2(cpu *Z80)  { cpu.next = er.GetT26Chain3() }
func (er *ControlUnit) T26Chain3(cpu *Z80)  { cpu.next = er.GetT26Chain4() }
func (er *ControlUnit) T26Chain4(cpu *Z80)  { cpu.next = er.GetT26Chain5() }
func (er *ControlUnit) T26Chain5(cpu *Z80)  { cpu.next = er.GetT26Chain6() }
func (er *ControlUnit) T26Chain6(cpu *Z80)  { cpu.next = er.GetT26Chain7() }
func (er *ControlUnit) T26Chain7(cpu *Z80)  { cpu.next = er.GetT26Chain8() }
func (er *ControlUnit) T26Chain8(cpu *Z80)  { cpu.next = er.GetT26Chain9() }
func (er *ControlUnit) T26Chain9(cpu *Z80)  { cpu.next = er.GetT26Chain10() }
func (er *ControlUnit) T26Chain10(cpu *Z80) { cpu.next = er.GetT26Chain11() }
func (er *ControlUnit) T26Chain11(cpu *Z80) { cpu.next = er.GetT26Chain12() }
func (er *ControlUnit) T26Chain12(cpu *Z80) { cpu.next = er.GetT26Chain13() }
func (er *ControlUnit) T26Chain13(cpu *Z80) { cpu.next = er.GetT26Chain14() }
func (er *ControlUnit) T26Chain14(cpu *Z80) { cpu.next = er.GetT26Chain15() }
func (er *ControlUnit) T26Chain15(cpu *Z80) { cpu.next = er.GetT26Chain16() }
func (er *ControlUnit) T26Chain16(cpu *Z80) { cpu.next = er.GetT26Chain17() }
func (er *ControlUnit) T26Chain17(cpu *Z80) { cpu.next = er.GetT26Chain18() }
func (er *ControlUnit) T26Chain18(cpu *Z80) { cpu.next = er.GetT26Chain19() }
func (er *ControlUnit) T26Chain19(cpu *Z80) { cpu.next = er.GetT26Chain20() }
func (er *ControlUnit) T26Chain20(cpu *Z80) { cpu.next = er.GetT26Chain21() }
func (er *ControlUnit) T26Chain21(cpu *Z80) { cpu.next = er.GetT26Chain22() }
func (er *ControlUnit) T26Chain22(cpu *Z80) { cpu.next = er.GetT26Chain23() }
func (er *ControlUnit) T26Chain23(cpu *Z80) { cpu.next = er.GetT26Chain24() }
func (er *ControlUnit) T26Chain24(cpu *Z80) { cpu.next = er.GetT26Chain25() }
func (er *ControlUnit) T26Chain25(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 27 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T27Chain0(cpu *Z80)  { cpu.next = er.GetT27Chain1() }
func (er *ControlUnit) T27Chain1(cpu *Z80)  { cpu.next = er.GetT27Chain2() }
func (er *ControlUnit) T27Chain2(cpu *Z80)  { cpu.next = er.GetT27Chain3() }
func (er *ControlUnit) T27Chain3(cpu *Z80)  { cpu.next = er.GetT27Chain4() }
func (er *ControlUnit) T27Chain4(cpu *Z80)  { cpu.next = er.GetT27Chain5() }
func (er *ControlUnit) T27Chain5(cpu *Z80)  { cpu.next = er.GetT27Chain6() }
func (er *ControlUnit) T27Chain6(cpu *Z80)  { cpu.next = er.GetT27Chain7() }
func (er *ControlUnit) T27Chain7(cpu *Z80)  { cpu.next = er.GetT27Chain8() }
func (er *ControlUnit) T27Chain8(cpu *Z80)  { cpu.next = er.GetT27Chain9() }
func (er *ControlUnit) T27Chain9(cpu *Z80)  { cpu.next = er.GetT27Chain10() }
func (er *ControlUnit) T27Chain10(cpu *Z80) { cpu.next = er.GetT27Chain11() }
func (er *ControlUnit) T27Chain11(cpu *Z80) { cpu.next = er.GetT27Chain12() }
func (er *ControlUnit) T27Chain12(cpu *Z80) { cpu.next = er.GetT27Chain13() }
func (er *ControlUnit) T27Chain13(cpu *Z80) { cpu.next = er.GetT27Chain14() }
func (er *ControlUnit) T27Chain14(cpu *Z80) { cpu.next = er.GetT27Chain15() }
func (er *ControlUnit) T27Chain15(cpu *Z80) { cpu.next = er.GetT27Chain16() }
func (er *ControlUnit) T27Chain16(cpu *Z80) { cpu.next = er.GetT27Chain17() }
func (er *ControlUnit) T27Chain17(cpu *Z80) { cpu.next = er.GetT27Chain18() }
func (er *ControlUnit) T27Chain18(cpu *Z80) { cpu.next = er.GetT27Chain19() }
func (er *ControlUnit) T27Chain19(cpu *Z80) { cpu.next = er.GetT27Chain20() }
func (er *ControlUnit) T27Chain20(cpu *Z80) { cpu.next = er.GetT27Chain21() }
func (er *ControlUnit) T27Chain21(cpu *Z80) { cpu.next = er.GetT27Chain22() }
func (er *ControlUnit) T27Chain22(cpu *Z80) { cpu.next = er.GetT27Chain23() }
func (er *ControlUnit) T27Chain23(cpu *Z80) { cpu.next = er.GetT27Chain24() }
func (er *ControlUnit) T27Chain24(cpu *Z80) { cpu.next = er.GetT27Chain25() }
func (er *ControlUnit) T27Chain25(cpu *Z80) { cpu.next = er.GetT27Chain26() }
func (er *ControlUnit) T27Chain26(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 28 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T28Chain0(cpu *Z80)  { cpu.next = er.GetT28Chain1() }
func (er *ControlUnit) T28Chain1(cpu *Z80)  { cpu.next = er.GetT28Chain2() }
func (er *ControlUnit) T28Chain2(cpu *Z80)  { cpu.next = er.GetT28Chain3() }
func (er *ControlUnit) T28Chain3(cpu *Z80)  { cpu.next = er.GetT28Chain4() }
func (er *ControlUnit) T28Chain4(cpu *Z80)  { cpu.next = er.GetT28Chain5() }
func (er *ControlUnit) T28Chain5(cpu *Z80)  { cpu.next = er.GetT28Chain6() }
func (er *ControlUnit) T28Chain6(cpu *Z80)  { cpu.next = er.GetT28Chain7() }
func (er *ControlUnit) T28Chain7(cpu *Z80)  { cpu.next = er.GetT28Chain8() }
func (er *ControlUnit) T28Chain8(cpu *Z80)  { cpu.next = er.GetT28Chain9() }
func (er *ControlUnit) T28Chain9(cpu *Z80)  { cpu.next = er.GetT28Chain10() }
func (er *ControlUnit) T28Chain10(cpu *Z80) { cpu.next = er.GetT28Chain11() }
func (er *ControlUnit) T28Chain11(cpu *Z80) { cpu.next = er.GetT28Chain12() }
func (er *ControlUnit) T28Chain12(cpu *Z80) { cpu.next = er.GetT28Chain13() }
func (er *ControlUnit) T28Chain13(cpu *Z80) { cpu.next = er.GetT28Chain14() }
func (er *ControlUnit) T28Chain14(cpu *Z80) { cpu.next = er.GetT28Chain15() }
func (er *ControlUnit) T28Chain15(cpu *Z80) { cpu.next = er.GetT28Chain16() }
func (er *ControlUnit) T28Chain16(cpu *Z80) { cpu.next = er.GetT28Chain17() }
func (er *ControlUnit) T28Chain17(cpu *Z80) { cpu.next = er.GetT28Chain18() }
func (er *ControlUnit) T28Chain18(cpu *Z80) { cpu.next = er.GetT28Chain19() }
func (er *ControlUnit) T28Chain19(cpu *Z80) { cpu.next = er.GetT28Chain20() }
func (er *ControlUnit) T28Chain20(cpu *Z80) { cpu.next = er.GetT28Chain21() }
func (er *ControlUnit) T28Chain21(cpu *Z80) { cpu.next = er.GetT28Chain22() }
func (er *ControlUnit) T28Chain22(cpu *Z80) { cpu.next = er.GetT28Chain23() }
func (er *ControlUnit) T28Chain23(cpu *Z80) { cpu.next = er.GetT28Chain24() }
func (er *ControlUnit) T28Chain24(cpu *Z80) { cpu.next = er.GetT28Chain25() }
func (er *ControlUnit) T28Chain25(cpu *Z80) { cpu.next = er.GetT28Chain26() }
func (er *ControlUnit) T28Chain26(cpu *Z80) { cpu.next = er.GetT28Chain27() }
func (er *ControlUnit) T28Chain27(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 29 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T29Chain0(cpu *Z80)  { cpu.next = er.GetT29Chain1() }
func (er *ControlUnit) T29Chain1(cpu *Z80)  { cpu.next = er.GetT29Chain2() }
func (er *ControlUnit) T29Chain2(cpu *Z80)  { cpu.next = er.GetT29Chain3() }
func (er *ControlUnit) T29Chain3(cpu *Z80)  { cpu.next = er.GetT29Chain4() }
func (er *ControlUnit) T29Chain4(cpu *Z80)  { cpu.next = er.GetT29Chain5() }
func (er *ControlUnit) T29Chain5(cpu *Z80)  { cpu.next = er.GetT29Chain6() }
func (er *ControlUnit) T29Chain6(cpu *Z80)  { cpu.next = er.GetT29Chain7() }
func (er *ControlUnit) T29Chain7(cpu *Z80)  { cpu.next = er.GetT29Chain8() }
func (er *ControlUnit) T29Chain8(cpu *Z80)  { cpu.next = er.GetT29Chain9() }
func (er *ControlUnit) T29Chain9(cpu *Z80)  { cpu.next = er.GetT29Chain10() }
func (er *ControlUnit) T29Chain10(cpu *Z80) { cpu.next = er.GetT29Chain11() }
func (er *ControlUnit) T29Chain11(cpu *Z80) { cpu.next = er.GetT29Chain12() }
func (er *ControlUnit) T29Chain12(cpu *Z80) { cpu.next = er.GetT29Chain13() }
func (er *ControlUnit) T29Chain13(cpu *Z80) { cpu.next = er.GetT29Chain14() }
func (er *ControlUnit) T29Chain14(cpu *Z80) { cpu.next = er.GetT29Chain15() }
func (er *ControlUnit) T29Chain15(cpu *Z80) { cpu.next = er.GetT29Chain16() }
func (er *ControlUnit) T29Chain16(cpu *Z80) { cpu.next = er.GetT29Chain17() }
func (er *ControlUnit) T29Chain17(cpu *Z80) { cpu.next = er.GetT29Chain18() }
func (er *ControlUnit) T29Chain18(cpu *Z80) { cpu.next = er.GetT29Chain19() }
func (er *ControlUnit) T29Chain19(cpu *Z80) { cpu.next = er.GetT29Chain20() }
func (er *ControlUnit) T29Chain20(cpu *Z80) { cpu.next = er.GetT29Chain21() }
func (er *ControlUnit) T29Chain21(cpu *Z80) { cpu.next = er.GetT29Chain22() }
func (er *ControlUnit) T29Chain22(cpu *Z80) { cpu.next = er.GetT29Chain23() }
func (er *ControlUnit) T29Chain23(cpu *Z80) { cpu.next = er.GetT29Chain24() }
func (er *ControlUnit) T29Chain24(cpu *Z80) { cpu.next = er.GetT29Chain25() }
func (er *ControlUnit) T29Chain25(cpu *Z80) { cpu.next = er.GetT29Chain26() }
func (er *ControlUnit) T29Chain26(cpu *Z80) { cpu.next = er.GetT29Chain27() }
func (er *ControlUnit) T29Chain27(cpu *Z80) { cpu.next = er.GetT29Chain28() }
func (er *ControlUnit) T29Chain28(cpu *Z80) { er.ReturnToDispatcher(cpu) }

// ---------------------------------------------------------------------------
// 30 T-state chain(s)
// ---------------------------------------------------------------------------

func (er *ControlUnit) T30Chain0(cpu *Z80)  { cpu.next = er.GetT30Chain1() }
func (er *ControlUnit) T30Chain1(cpu *Z80)  { cpu.next = er.GetT30Chain2() }
func (er *ControlUnit) T30Chain2(cpu *Z80)  { cpu.next = er.GetT30Chain3() }
func (er *ControlUnit) T30Chain3(cpu *Z80)  { cpu.next = er.GetT30Chain4() }
func (er *ControlUnit) T30Chain4(cpu *Z80)  { cpu.next = er.GetT30Chain5() }
func (er *ControlUnit) T30Chain5(cpu *Z80)  { cpu.next = er.GetT30Chain6() }
func (er *ControlUnit) T30Chain6(cpu *Z80)  { cpu.next = er.GetT30Chain7() }
func (er *ControlUnit) T30Chain7(cpu *Z80)  { cpu.next = er.GetT30Chain8() }
func (er *ControlUnit) T30Chain8(cpu *Z80)  { cpu.next = er.GetT30Chain9() }
func (er *ControlUnit) T30Chain9(cpu *Z80)  { cpu.next = er.GetT30Chain10() }
func (er *ControlUnit) T30Chain10(cpu *Z80) { cpu.next = er.GetT30Chain11() }
func (er *ControlUnit) T30Chain11(cpu *Z80) { cpu.next = er.GetT30Chain12() }
func (er *ControlUnit) T30Chain12(cpu *Z80) { cpu.next = er.GetT30Chain13() }
func (er *ControlUnit) T30Chain13(cpu *Z80) { cpu.next = er.GetT30Chain14() }
func (er *ControlUnit) T30Chain14(cpu *Z80) { cpu.next = er.GetT30Chain15() }
func (er *ControlUnit) T30Chain15(cpu *Z80) { cpu.next = er.GetT30Chain16() }
func (er *ControlUnit) T30Chain16(cpu *Z80) { cpu.next = er.GetT30Chain17() }
func (er *ControlUnit) T30Chain17(cpu *Z80) { cpu.next = er.GetT30Chain18() }
func (er *ControlUnit) T30Chain18(cpu *Z80) { cpu.next = er.GetT30Chain19() }
func (er *ControlUnit) T30Chain19(cpu *Z80) { cpu.next = er.GetT30Chain20() }
func (er *ControlUnit) T30Chain20(cpu *Z80) { cpu.next = er.GetT30Chain21() }
func (er *ControlUnit) T30Chain21(cpu *Z80) { cpu.next = er.GetT30Chain22() }
func (er *ControlUnit) T30Chain22(cpu *Z80) { cpu.next = er.GetT30Chain23() }
func (er *ControlUnit) T30Chain23(cpu *Z80) { cpu.next = er.GetT30Chain24() }
func (er *ControlUnit) T30Chain24(cpu *Z80) { cpu.next = er.GetT30Chain25() }
func (er *ControlUnit) T30Chain25(cpu *Z80) { cpu.next = er.GetT30Chain26() }
func (er *ControlUnit) T30Chain26(cpu *Z80) { cpu.next = er.GetT30Chain27() }
func (er *ControlUnit) T30Chain27(cpu *Z80) { cpu.next = er.GetT30Chain28() }
func (er *ControlUnit) T30Chain28(cpu *Z80) { cpu.next = er.GetT30Chain29() }
func (er *ControlUnit) T30Chain29(cpu *Z80) { er.ReturnToDispatcher(cpu) }

func (er *ControlUnit) GetT1Chain0() func(cpu *Z80) {
	return er.getT1Chain0
}

func (er *ControlUnit) GetT2Chain0() func(cpu *Z80) {
	return er.getT2Chain0
}

func (er *ControlUnit) GetT2Chain1() func(cpu *Z80) {
	return er.getT2Chain1
}

func (er *ControlUnit) GetT3Chain0() func(cpu *Z80) {
	return er.getT3Chain0
}

func (er *ControlUnit) GetT3Chain1() func(cpu *Z80) {
	return er.getT3Chain1
}

func (er *ControlUnit) GetT3Chain2() func(cpu *Z80) {
	return er.getT3Chain2
}

func (er *ControlUnit) GetT4Chain0() func(cpu *Z80) {
	return er.getT4Chain0
}

func (er *ControlUnit) GetT4Chain1() func(cpu *Z80) {
	return er.getT4Chain1
}

func (er *ControlUnit) GetT4Chain2() func(cpu *Z80) {
	return er.getT4Chain2
}

func (er *ControlUnit) GetT4Chain3() func(cpu *Z80) {
	return er.getT4Chain3
}

func (er *ControlUnit) GetT5Chain0() func(cpu *Z80) {
	return er.getT5Chain0
}

func (er *ControlUnit) GetT5Chain1() func(cpu *Z80) {
	return er.getT5Chain1
}

func (er *ControlUnit) GetT5Chain2() func(cpu *Z80) {
	return er.getT5Chain2
}

func (er *ControlUnit) GetT5Chain3() func(cpu *Z80) {
	return er.getT5Chain3
}

func (er *ControlUnit) GetT5Chain4() func(cpu *Z80) {
	return er.getT5Chain4
}

func (er *ControlUnit) GetT6Chain0() func(cpu *Z80) {
	return er.getT6Chain0
}

func (er *ControlUnit) GetT6Chain1() func(cpu *Z80) {
	return er.getT6Chain1
}

func (er *ControlUnit) GetT6Chain2() func(cpu *Z80) {
	return er.getT6Chain2
}

func (er *ControlUnit) GetT6Chain3() func(cpu *Z80) {
	return er.getT6Chain3
}

func (er *ControlUnit) GetT6Chain4() func(cpu *Z80) {
	return er.getT6Chain4
}

func (er *ControlUnit) GetT6Chain5() func(cpu *Z80) {
	return er.getT6Chain5
}

func (er *ControlUnit) GetT7Chain0() func(cpu *Z80) {
	return er.getT7Chain0
}

func (er *ControlUnit) GetT7Chain1() func(cpu *Z80) {
	return er.getT7Chain1
}

func (er *ControlUnit) GetT7Chain2() func(cpu *Z80) {
	return er.getT7Chain2
}

func (er *ControlUnit) GetT7Chain3() func(cpu *Z80) {
	return er.getT7Chain3
}

func (er *ControlUnit) GetT7Chain4() func(cpu *Z80) {
	return er.getT7Chain4
}

func (er *ControlUnit) GetT7Chain5() func(cpu *Z80) {
	return er.getT7Chain5
}

func (er *ControlUnit) GetT7Chain6() func(cpu *Z80) {
	return er.getT7Chain6
}

func (er *ControlUnit) GetT8Chain0() func(cpu *Z80) {
	return er.getT8Chain0
}

func (er *ControlUnit) GetT8Chain1() func(cpu *Z80) {
	return er.getT8Chain1
}

func (er *ControlUnit) GetT8Chain2() func(cpu *Z80) {
	return er.getT8Chain2
}

func (er *ControlUnit) GetT8Chain3() func(cpu *Z80) {
	return er.getT8Chain3
}

func (er *ControlUnit) GetT8Chain4() func(cpu *Z80) {
	return er.getT8Chain4
}

func (er *ControlUnit) GetT8Chain5() func(cpu *Z80) {
	return er.getT8Chain5
}

func (er *ControlUnit) GetT8Chain6() func(cpu *Z80) {
	return er.getT8Chain6
}

func (er *ControlUnit) GetT8Chain7() func(cpu *Z80) {
	return er.getT8Chain7
}

func (er *ControlUnit) GetT9Chain0() func(cpu *Z80) {
	return er.getT9Chain0
}

func (er *ControlUnit) GetT9Chain1() func(cpu *Z80) {
	return er.getT9Chain1
}

func (er *ControlUnit) GetT9Chain2() func(cpu *Z80) {
	return er.getT9Chain2
}

func (er *ControlUnit) GetT9Chain3() func(cpu *Z80) {
	return er.getT9Chain3
}

func (er *ControlUnit) GetT9Chain4() func(cpu *Z80) {
	return er.getT9Chain4
}

func (er *ControlUnit) GetT9Chain5() func(cpu *Z80) {
	return er.getT9Chain5
}

func (er *ControlUnit) GetT9Chain6() func(cpu *Z80) {
	return er.getT9Chain6
}

func (er *ControlUnit) GetT9Chain7() func(cpu *Z80) {
	return er.getT9Chain7
}

func (er *ControlUnit) GetT9Chain8() func(cpu *Z80) {
	return er.getT9Chain8
}

func (er *ControlUnit) GetT10Chain0() func(cpu *Z80) {
	return er.getT10Chain0
}

func (er *ControlUnit) GetT10Chain1() func(cpu *Z80) {
	return er.getT10Chain1
}

func (er *ControlUnit) GetT10Chain2() func(cpu *Z80) {
	return er.getT10Chain2
}

func (er *ControlUnit) GetT10Chain3() func(cpu *Z80) {
	return er.getT10Chain3
}

func (er *ControlUnit) GetT10Chain4() func(cpu *Z80) {
	return er.getT10Chain4
}

func (er *ControlUnit) GetT10Chain5() func(cpu *Z80) {
	return er.getT10Chain5
}

func (er *ControlUnit) GetT10Chain6() func(cpu *Z80) {
	return er.getT10Chain6
}

func (er *ControlUnit) GetT10Chain7() func(cpu *Z80) {
	return er.getT10Chain7
}

func (er *ControlUnit) GetT10Chain8() func(cpu *Z80) {
	return er.getT10Chain8
}

func (er *ControlUnit) GetT10Chain9() func(cpu *Z80) {
	return er.getT10Chain9
}

func (er *ControlUnit) GetT11Chain0() func(cpu *Z80) {
	return er.getT11Chain0
}

func (er *ControlUnit) GetT11Chain1() func(cpu *Z80) {
	return er.getT11Chain1
}

func (er *ControlUnit) GetT11Chain2() func(cpu *Z80) {
	return er.getT11Chain2
}

func (er *ControlUnit) GetT11Chain3() func(cpu *Z80) {
	return er.getT11Chain3
}

func (er *ControlUnit) GetT11Chain4() func(cpu *Z80) {
	return er.getT11Chain4
}

func (er *ControlUnit) GetT11Chain5() func(cpu *Z80) {
	return er.getT11Chain5
}

func (er *ControlUnit) GetT11Chain6() func(cpu *Z80) {
	return er.getT11Chain6
}

func (er *ControlUnit) GetT11Chain7() func(cpu *Z80) {
	return er.getT11Chain7
}

func (er *ControlUnit) GetT11Chain8() func(cpu *Z80) {
	return er.getT11Chain8
}

func (er *ControlUnit) GetT11Chain9() func(cpu *Z80) {
	return er.getT11Chain9
}

func (er *ControlUnit) GetT11Chain10() func(cpu *Z80) {
	return er.getT11Chain10
}

func (er *ControlUnit) GetT12Chain0() func(cpu *Z80) {
	return er.getT12Chain0
}

func (er *ControlUnit) GetT12Chain1() func(cpu *Z80) {
	return er.getT12Chain1
}

func (er *ControlUnit) GetT12Chain2() func(cpu *Z80) {
	return er.getT12Chain2
}

func (er *ControlUnit) GetT12Chain3() func(cpu *Z80) {
	return er.getT12Chain3
}

func (er *ControlUnit) GetT12Chain4() func(cpu *Z80) {
	return er.getT12Chain4
}

func (er *ControlUnit) GetT12Chain5() func(cpu *Z80) {
	return er.getT12Chain5
}

func (er *ControlUnit) GetT12Chain6() func(cpu *Z80) {
	return er.getT12Chain6
}

func (er *ControlUnit) GetT12Chain7() func(cpu *Z80) {
	return er.getT12Chain7
}

func (er *ControlUnit) GetT12Chain8() func(cpu *Z80) {
	return er.getT12Chain8
}

func (er *ControlUnit) GetT12Chain9() func(cpu *Z80) {
	return er.getT12Chain9
}

func (er *ControlUnit) GetT12Chain10() func(cpu *Z80) {
	return er.getT12Chain10
}

func (er *ControlUnit) GetT12Chain11() func(cpu *Z80) {
	return er.getT12Chain11
}

func (er *ControlUnit) GetT13Chain0() func(cpu *Z80) {
	return er.getT13Chain0
}

func (er *ControlUnit) GetT13Chain1() func(cpu *Z80) {
	return er.getT13Chain1
}

func (er *ControlUnit) GetT13Chain2() func(cpu *Z80) {
	return er.getT13Chain2
}

func (er *ControlUnit) GetT13Chain3() func(cpu *Z80) {
	return er.getT13Chain3
}

func (er *ControlUnit) GetT13Chain4() func(cpu *Z80) {
	return er.getT13Chain4
}

func (er *ControlUnit) GetT13Chain5() func(cpu *Z80) {
	return er.getT13Chain5
}

func (er *ControlUnit) GetT13Chain6() func(cpu *Z80) {
	return er.getT13Chain6
}

func (er *ControlUnit) GetT13Chain7() func(cpu *Z80) {
	return er.getT13Chain7
}

func (er *ControlUnit) GetT13Chain8() func(cpu *Z80) {
	return er.getT13Chain8
}

func (er *ControlUnit) GetT13Chain9() func(cpu *Z80) {
	return er.getT13Chain9
}

func (er *ControlUnit) GetT13Chain10() func(cpu *Z80) {
	return er.getT13Chain10
}

func (er *ControlUnit) GetT13Chain11() func(cpu *Z80) {
	return er.getT13Chain11
}

func (er *ControlUnit) GetT13Chain12() func(cpu *Z80) {
	return er.getT13Chain12
}

func (er *ControlUnit) GetT14Chain0() func(cpu *Z80) {
	return er.getT14Chain0
}

func (er *ControlUnit) GetT14Chain1() func(cpu *Z80) {
	return er.getT14Chain1
}

func (er *ControlUnit) GetT14Chain2() func(cpu *Z80) {
	return er.getT14Chain2
}

func (er *ControlUnit) GetT14Chain3() func(cpu *Z80) {
	return er.getT14Chain3
}

func (er *ControlUnit) GetT14Chain4() func(cpu *Z80) {
	return er.getT14Chain4
}

func (er *ControlUnit) GetT14Chain5() func(cpu *Z80) {
	return er.getT14Chain5
}

func (er *ControlUnit) GetT14Chain6() func(cpu *Z80) {
	return er.getT14Chain6
}

func (er *ControlUnit) GetT14Chain7() func(cpu *Z80) {
	return er.getT14Chain7
}

func (er *ControlUnit) GetT14Chain8() func(cpu *Z80) {
	return er.getT14Chain8
}

func (er *ControlUnit) GetT14Chain9() func(cpu *Z80) {
	return er.getT14Chain9
}

func (er *ControlUnit) GetT14Chain10() func(cpu *Z80) {
	return er.getT14Chain10
}

func (er *ControlUnit) GetT14Chain11() func(cpu *Z80) {
	return er.getT14Chain11
}

func (er *ControlUnit) GetT14Chain12() func(cpu *Z80) {
	return er.getT14Chain12
}

func (er *ControlUnit) GetT14Chain13() func(cpu *Z80) {
	return er.getT14Chain13
}

func (er *ControlUnit) GetT15Chain0() func(cpu *Z80) {
	return er.getT15Chain0
}

func (er *ControlUnit) GetT15Chain1() func(cpu *Z80) {
	return er.getT15Chain1
}

func (er *ControlUnit) GetT15Chain2() func(cpu *Z80) {
	return er.getT15Chain2
}

func (er *ControlUnit) GetT15Chain3() func(cpu *Z80) {
	return er.getT15Chain3
}

func (er *ControlUnit) GetT15Chain4() func(cpu *Z80) {
	return er.getT15Chain4
}

func (er *ControlUnit) GetT15Chain5() func(cpu *Z80) {
	return er.getT15Chain5
}

func (er *ControlUnit) GetT15Chain6() func(cpu *Z80) {
	return er.getT15Chain6
}

func (er *ControlUnit) GetT15Chain7() func(cpu *Z80) {
	return er.getT15Chain7
}

func (er *ControlUnit) GetT15Chain8() func(cpu *Z80) {
	return er.getT15Chain8
}

func (er *ControlUnit) GetT15Chain9() func(cpu *Z80) {
	return er.getT15Chain9
}

func (er *ControlUnit) GetT15Chain10() func(cpu *Z80) {
	return er.getT15Chain10
}

func (er *ControlUnit) GetT15Chain11() func(cpu *Z80) {
	return er.getT15Chain11
}

func (er *ControlUnit) GetT15Chain12() func(cpu *Z80) {
	return er.getT15Chain12
}

func (er *ControlUnit) GetT15Chain13() func(cpu *Z80) {
	return er.getT15Chain13
}

func (er *ControlUnit) GetT15Chain14() func(cpu *Z80) {
	return er.getT15Chain14
}

func (er *ControlUnit) GetT16Chain0() func(cpu *Z80) {
	return er.getT16Chain0
}

func (er *ControlUnit) GetT16Chain1() func(cpu *Z80) {
	return er.getT16Chain1
}

func (er *ControlUnit) GetT16Chain2() func(cpu *Z80) {
	return er.getT16Chain2
}

func (er *ControlUnit) GetT16Chain3() func(cpu *Z80) {
	return er.getT16Chain3
}

func (er *ControlUnit) GetT16Chain4() func(cpu *Z80) {
	return er.getT16Chain4
}

func (er *ControlUnit) GetT16Chain5() func(cpu *Z80) {
	return er.getT16Chain5
}

func (er *ControlUnit) GetT16Chain6() func(cpu *Z80) {
	return er.getT16Chain6
}

func (er *ControlUnit) GetT16Chain7() func(cpu *Z80) {
	return er.getT16Chain7
}

func (er *ControlUnit) GetT16Chain8() func(cpu *Z80) {
	return er.getT16Chain8
}

func (er *ControlUnit) GetT16Chain9() func(cpu *Z80) {
	return er.getT16Chain9
}

func (er *ControlUnit) GetT16Chain10() func(cpu *Z80) {
	return er.getT16Chain10
}

func (er *ControlUnit) GetT16Chain11() func(cpu *Z80) {
	return er.getT16Chain11
}

func (er *ControlUnit) GetT16Chain12() func(cpu *Z80) {
	return er.getT16Chain12
}

func (er *ControlUnit) GetT16Chain13() func(cpu *Z80) {
	return er.getT16Chain13
}

func (er *ControlUnit) GetT16Chain14() func(cpu *Z80) {
	return er.getT16Chain14
}

func (er *ControlUnit) GetT16Chain15() func(cpu *Z80) {
	return er.getT16Chain15
}

func (er *ControlUnit) GetT17Chain0() func(cpu *Z80) {
	return er.getT17Chain0
}

func (er *ControlUnit) GetT17Chain1() func(cpu *Z80) {
	return er.getT17Chain1
}

func (er *ControlUnit) GetT17Chain2() func(cpu *Z80) {
	return er.getT17Chain2
}

func (er *ControlUnit) GetT17Chain3() func(cpu *Z80) {
	return er.getT17Chain3
}

func (er *ControlUnit) GetT17Chain4() func(cpu *Z80) {
	return er.getT17Chain4
}

func (er *ControlUnit) GetT17Chain5() func(cpu *Z80) {
	return er.getT17Chain5
}

func (er *ControlUnit) GetT17Chain6() func(cpu *Z80) {
	return er.getT17Chain6
}

func (er *ControlUnit) GetT17Chain7() func(cpu *Z80) {
	return er.getT17Chain7
}

func (er *ControlUnit) GetT17Chain8() func(cpu *Z80) {
	return er.getT17Chain8
}

func (er *ControlUnit) GetT17Chain9() func(cpu *Z80) {
	return er.getT17Chain9
}

func (er *ControlUnit) GetT17Chain10() func(cpu *Z80) {
	return er.getT17Chain10
}

func (er *ControlUnit) GetT17Chain11() func(cpu *Z80) {
	return er.getT17Chain11
}

func (er *ControlUnit) GetT17Chain12() func(cpu *Z80) {
	return er.getT17Chain12
}

func (er *ControlUnit) GetT17Chain13() func(cpu *Z80) {
	return er.getT17Chain13
}

func (er *ControlUnit) GetT17Chain14() func(cpu *Z80) {
	return er.getT17Chain14
}

func (er *ControlUnit) GetT17Chain15() func(cpu *Z80) {
	return er.getT17Chain15
}

func (er *ControlUnit) GetT17Chain16() func(cpu *Z80) {
	return er.getT17Chain16
}

func (er *ControlUnit) GetT18Chain0() func(cpu *Z80) {
	return er.getT18Chain0
}

func (er *ControlUnit) GetT18Chain1() func(cpu *Z80) {
	return er.getT18Chain1
}

func (er *ControlUnit) GetT18Chain2() func(cpu *Z80) {
	return er.getT18Chain2
}

func (er *ControlUnit) GetT18Chain3() func(cpu *Z80) {
	return er.getT18Chain3
}

func (er *ControlUnit) GetT18Chain4() func(cpu *Z80) {
	return er.getT18Chain4
}

func (er *ControlUnit) GetT18Chain5() func(cpu *Z80) {
	return er.getT18Chain5
}

func (er *ControlUnit) GetT18Chain6() func(cpu *Z80) {
	return er.getT18Chain6
}

func (er *ControlUnit) GetT18Chain7() func(cpu *Z80) {
	return er.getT18Chain7
}

func (er *ControlUnit) GetT18Chain8() func(cpu *Z80) {
	return er.getT18Chain8
}

func (er *ControlUnit) GetT18Chain9() func(cpu *Z80) {
	return er.getT18Chain9
}

func (er *ControlUnit) GetT18Chain10() func(cpu *Z80) {
	return er.getT18Chain10
}

func (er *ControlUnit) GetT18Chain11() func(cpu *Z80) {
	return er.getT18Chain11
}

func (er *ControlUnit) GetT18Chain12() func(cpu *Z80) {
	return er.getT18Chain12
}

func (er *ControlUnit) GetT18Chain13() func(cpu *Z80) {
	return er.getT18Chain13
}

func (er *ControlUnit) GetT18Chain14() func(cpu *Z80) {
	return er.getT18Chain14
}

func (er *ControlUnit) GetT18Chain15() func(cpu *Z80) {
	return er.getT18Chain15
}

func (er *ControlUnit) GetT18Chain16() func(cpu *Z80) {
	return er.getT18Chain16
}

func (er *ControlUnit) GetT18Chain17() func(cpu *Z80) {
	return er.getT18Chain17
}

func (er *ControlUnit) GetT19Chain0() func(cpu *Z80) {
	return er.getT19Chain0
}

func (er *ControlUnit) GetT19Chain1() func(cpu *Z80) {
	return er.getT19Chain1
}

func (er *ControlUnit) GetT19Chain2() func(cpu *Z80) {
	return er.getT19Chain2
}

func (er *ControlUnit) GetT19Chain3() func(cpu *Z80) {
	return er.getT19Chain3
}

func (er *ControlUnit) GetT19Chain4() func(cpu *Z80) {
	return er.getT19Chain4
}

func (er *ControlUnit) GetT19Chain5() func(cpu *Z80) {
	return er.getT19Chain5
}

func (er *ControlUnit) GetT19Chain6() func(cpu *Z80) {
	return er.getT19Chain6
}

func (er *ControlUnit) GetT19Chain7() func(cpu *Z80) {
	return er.getT19Chain7
}

func (er *ControlUnit) GetT19Chain8() func(cpu *Z80) {
	return er.getT19Chain8
}

func (er *ControlUnit) GetT19Chain9() func(cpu *Z80) {
	return er.getT19Chain9
}

func (er *ControlUnit) GetT19Chain10() func(cpu *Z80) {
	return er.getT19Chain10
}

func (er *ControlUnit) GetT19Chain11() func(cpu *Z80) {
	return er.getT19Chain11
}

func (er *ControlUnit) GetT19Chain12() func(cpu *Z80) {
	return er.getT19Chain12
}

func (er *ControlUnit) GetT19Chain13() func(cpu *Z80) {
	return er.getT19Chain13
}

func (er *ControlUnit) GetT19Chain14() func(cpu *Z80) {
	return er.getT19Chain14
}

func (er *ControlUnit) GetT19Chain15() func(cpu *Z80) {
	return er.getT19Chain15
}

func (er *ControlUnit) GetT19Chain16() func(cpu *Z80) {
	return er.getT19Chain16
}

func (er *ControlUnit) GetT19Chain17() func(cpu *Z80) {
	return er.getT19Chain17
}

func (er *ControlUnit) GetT19Chain18() func(cpu *Z80) {
	return er.getT19Chain18
}

func (er *ControlUnit) GetT20Chain0() func(cpu *Z80) {
	return er.getT20Chain0
}

func (er *ControlUnit) GetT20Chain1() func(cpu *Z80) {
	return er.getT20Chain1
}

func (er *ControlUnit) GetT20Chain2() func(cpu *Z80) {
	return er.getT20Chain2
}

func (er *ControlUnit) GetT20Chain3() func(cpu *Z80) {
	return er.getT20Chain3
}

func (er *ControlUnit) GetT20Chain4() func(cpu *Z80) {
	return er.getT20Chain4
}

func (er *ControlUnit) GetT20Chain5() func(cpu *Z80) {
	return er.getT20Chain5
}

func (er *ControlUnit) GetT20Chain6() func(cpu *Z80) {
	return er.getT20Chain6
}

func (er *ControlUnit) GetT20Chain7() func(cpu *Z80) {
	return er.getT20Chain7
}

func (er *ControlUnit) GetT20Chain8() func(cpu *Z80) {
	return er.getT20Chain8
}

func (er *ControlUnit) GetT20Chain9() func(cpu *Z80) {
	return er.getT20Chain9
}

func (er *ControlUnit) GetT20Chain10() func(cpu *Z80) {
	return er.getT20Chain10
}

func (er *ControlUnit) GetT20Chain11() func(cpu *Z80) {
	return er.getT20Chain11
}

func (er *ControlUnit) GetT20Chain12() func(cpu *Z80) {
	return er.getT20Chain12
}

func (er *ControlUnit) GetT20Chain13() func(cpu *Z80) {
	return er.getT20Chain13
}

func (er *ControlUnit) GetT20Chain14() func(cpu *Z80) {
	return er.getT20Chain14
}

func (er *ControlUnit) GetT20Chain15() func(cpu *Z80) {
	return er.getT20Chain15
}

func (er *ControlUnit) GetT20Chain16() func(cpu *Z80) {
	return er.getT20Chain16
}

func (er *ControlUnit) GetT20Chain17() func(cpu *Z80) {
	return er.getT20Chain17
}

func (er *ControlUnit) GetT20Chain18() func(cpu *Z80) {
	return er.getT20Chain18
}

func (er *ControlUnit) GetT20Chain19() func(cpu *Z80) {
	return er.getT20Chain19
}

func (er *ControlUnit) GetT21Chain0() func(cpu *Z80) {
	return er.getT21Chain0
}

func (er *ControlUnit) GetT21Chain1() func(cpu *Z80) {
	return er.getT21Chain1
}

func (er *ControlUnit) GetT21Chain2() func(cpu *Z80) {
	return er.getT21Chain2
}

func (er *ControlUnit) GetT21Chain3() func(cpu *Z80) {
	return er.getT21Chain3
}

func (er *ControlUnit) GetT21Chain4() func(cpu *Z80) {
	return er.getT21Chain4
}

func (er *ControlUnit) GetT21Chain5() func(cpu *Z80) {
	return er.getT21Chain5
}

func (er *ControlUnit) GetT21Chain6() func(cpu *Z80) {
	return er.getT21Chain6
}

func (er *ControlUnit) GetT21Chain7() func(cpu *Z80) {
	return er.getT21Chain7
}

func (er *ControlUnit) GetT21Chain8() func(cpu *Z80) {
	return er.getT21Chain8
}

func (er *ControlUnit) GetT21Chain9() func(cpu *Z80) {
	return er.getT21Chain9
}

func (er *ControlUnit) GetT21Chain10() func(cpu *Z80) {
	return er.getT21Chain10
}

func (er *ControlUnit) GetT21Chain11() func(cpu *Z80) {
	return er.getT21Chain11
}

func (er *ControlUnit) GetT21Chain12() func(cpu *Z80) {
	return er.getT21Chain12
}

func (er *ControlUnit) GetT21Chain13() func(cpu *Z80) {
	return er.getT21Chain13
}

func (er *ControlUnit) GetT21Chain14() func(cpu *Z80) {
	return er.getT21Chain14
}

func (er *ControlUnit) GetT21Chain15() func(cpu *Z80) {
	return er.getT21Chain15
}

func (er *ControlUnit) GetT21Chain16() func(cpu *Z80) {
	return er.getT21Chain16
}

func (er *ControlUnit) GetT21Chain17() func(cpu *Z80) {
	return er.getT21Chain17
}

func (er *ControlUnit) GetT21Chain18() func(cpu *Z80) {
	return er.getT21Chain18
}

func (er *ControlUnit) GetT21Chain19() func(cpu *Z80) {
	return er.getT21Chain19
}

func (er *ControlUnit) GetT21Chain20() func(cpu *Z80) {
	return er.getT21Chain20
}

func (er *ControlUnit) GetT22Chain0() func(cpu *Z80) {
	return er.getT22Chain0
}

func (er *ControlUnit) GetT22Chain1() func(cpu *Z80) {
	return er.getT22Chain1
}

func (er *ControlUnit) GetT22Chain2() func(cpu *Z80) {
	return er.getT22Chain2
}

func (er *ControlUnit) GetT22Chain3() func(cpu *Z80) {
	return er.getT22Chain3
}

func (er *ControlUnit) GetT22Chain4() func(cpu *Z80) {
	return er.getT22Chain4
}

func (er *ControlUnit) GetT22Chain5() func(cpu *Z80) {
	return er.getT22Chain5
}

func (er *ControlUnit) GetT22Chain6() func(cpu *Z80) {
	return er.getT22Chain6
}

func (er *ControlUnit) GetT22Chain7() func(cpu *Z80) {
	return er.getT22Chain7
}

func (er *ControlUnit) GetT22Chain8() func(cpu *Z80) {
	return er.getT22Chain8
}

func (er *ControlUnit) GetT22Chain9() func(cpu *Z80) {
	return er.getT22Chain9
}

func (er *ControlUnit) GetT22Chain10() func(cpu *Z80) {
	return er.getT22Chain10
}

func (er *ControlUnit) GetT22Chain11() func(cpu *Z80) {
	return er.getT22Chain11
}

func (er *ControlUnit) GetT22Chain12() func(cpu *Z80) {
	return er.getT22Chain12
}

func (er *ControlUnit) GetT22Chain13() func(cpu *Z80) {
	return er.getT22Chain13
}

func (er *ControlUnit) GetT22Chain14() func(cpu *Z80) {
	return er.getT22Chain14
}

func (er *ControlUnit) GetT22Chain15() func(cpu *Z80) {
	return er.getT22Chain15
}

func (er *ControlUnit) GetT22Chain16() func(cpu *Z80) {
	return er.getT22Chain16
}

func (er *ControlUnit) GetT22Chain17() func(cpu *Z80) {
	return er.getT22Chain17
}

func (er *ControlUnit) GetT22Chain18() func(cpu *Z80) {
	return er.getT22Chain18
}

func (er *ControlUnit) GetT22Chain19() func(cpu *Z80) {
	return er.getT22Chain19
}

func (er *ControlUnit) GetT22Chain20() func(cpu *Z80) {
	return er.getT22Chain20
}

func (er *ControlUnit) GetT22Chain21() func(cpu *Z80) {
	return er.getT22Chain21
}

func (er *ControlUnit) GetT23Chain0() func(cpu *Z80) {
	return er.getT23Chain0
}

func (er *ControlUnit) GetT23Chain1() func(cpu *Z80) {
	return er.getT23Chain1
}

func (er *ControlUnit) GetT23Chain2() func(cpu *Z80) {
	return er.getT23Chain2
}

func (er *ControlUnit) GetT23Chain3() func(cpu *Z80) {
	return er.getT23Chain3
}

func (er *ControlUnit) GetT23Chain4() func(cpu *Z80) {
	return er.getT23Chain4
}

func (er *ControlUnit) GetT23Chain5() func(cpu *Z80) {
	return er.getT23Chain5
}

func (er *ControlUnit) GetT23Chain6() func(cpu *Z80) {
	return er.getT23Chain6
}

func (er *ControlUnit) GetT23Chain7() func(cpu *Z80) {
	return er.getT23Chain7
}

func (er *ControlUnit) GetT23Chain8() func(cpu *Z80) {
	return er.getT23Chain8
}

func (er *ControlUnit) GetT23Chain9() func(cpu *Z80) {
	return er.getT23Chain9
}

func (er *ControlUnit) GetT23Chain10() func(cpu *Z80) {
	return er.getT23Chain10
}

func (er *ControlUnit) GetT23Chain11() func(cpu *Z80) {
	return er.getT23Chain11
}

func (er *ControlUnit) GetT23Chain12() func(cpu *Z80) {
	return er.getT23Chain12
}

func (er *ControlUnit) GetT23Chain13() func(cpu *Z80) {
	return er.getT23Chain13
}

func (er *ControlUnit) GetT23Chain14() func(cpu *Z80) {
	return er.getT23Chain14
}

func (er *ControlUnit) GetT23Chain15() func(cpu *Z80) {
	return er.getT23Chain15
}

func (er *ControlUnit) GetT23Chain16() func(cpu *Z80) {
	return er.getT23Chain16
}

func (er *ControlUnit) GetT23Chain17() func(cpu *Z80) {
	return er.getT23Chain17
}

func (er *ControlUnit) GetT23Chain18() func(cpu *Z80) {
	return er.getT23Chain18
}

func (er *ControlUnit) GetT23Chain19() func(cpu *Z80) {
	return er.getT23Chain19
}

func (er *ControlUnit) GetT23Chain20() func(cpu *Z80) {
	return er.getT23Chain20
}

func (er *ControlUnit) GetT23Chain21() func(cpu *Z80) {
	return er.getT23Chain21
}

func (er *ControlUnit) GetT23Chain22() func(cpu *Z80) {
	return er.getT23Chain22
}

func (er *ControlUnit) GetT24Chain0() func(cpu *Z80) {
	return er.getT24Chain0
}

func (er *ControlUnit) GetT24Chain1() func(cpu *Z80) {
	return er.getT24Chain1
}

func (er *ControlUnit) GetT24Chain2() func(cpu *Z80) {
	return er.getT24Chain2
}

func (er *ControlUnit) GetT24Chain3() func(cpu *Z80) {
	return er.getT24Chain3
}

func (er *ControlUnit) GetT24Chain4() func(cpu *Z80) {
	return er.getT24Chain4
}

func (er *ControlUnit) GetT24Chain5() func(cpu *Z80) {
	return er.getT24Chain5
}

func (er *ControlUnit) GetT24Chain6() func(cpu *Z80) {
	return er.getT24Chain6
}

func (er *ControlUnit) GetT24Chain7() func(cpu *Z80) {
	return er.getT24Chain7
}

func (er *ControlUnit) GetT24Chain8() func(cpu *Z80) {
	return er.getT24Chain8
}

func (er *ControlUnit) GetT24Chain9() func(cpu *Z80) {
	return er.getT24Chain9
}

func (er *ControlUnit) GetT24Chain10() func(cpu *Z80) {
	return er.getT24Chain10
}

func (er *ControlUnit) GetT24Chain11() func(cpu *Z80) {
	return er.getT24Chain11
}

func (er *ControlUnit) GetT24Chain12() func(cpu *Z80) {
	return er.getT24Chain12
}

func (er *ControlUnit) GetT24Chain13() func(cpu *Z80) {
	return er.getT24Chain13
}

func (er *ControlUnit) GetT24Chain14() func(cpu *Z80) {
	return er.getT24Chain14
}

func (er *ControlUnit) GetT24Chain15() func(cpu *Z80) {
	return er.getT24Chain15
}

func (er *ControlUnit) GetT24Chain16() func(cpu *Z80) {
	return er.getT24Chain16
}

func (er *ControlUnit) GetT24Chain17() func(cpu *Z80) {
	return er.getT24Chain17
}

func (er *ControlUnit) GetT24Chain18() func(cpu *Z80) {
	return er.getT24Chain18
}

func (er *ControlUnit) GetT24Chain19() func(cpu *Z80) {
	return er.getT24Chain19
}

func (er *ControlUnit) GetT24Chain20() func(cpu *Z80) {
	return er.getT24Chain20
}

func (er *ControlUnit) GetT24Chain21() func(cpu *Z80) {
	return er.getT24Chain21
}

func (er *ControlUnit) GetT24Chain22() func(cpu *Z80) {
	return er.getT24Chain22
}

func (er *ControlUnit) GetT24Chain23() func(cpu *Z80) {
	return er.getT24Chain23
}

func (er *ControlUnit) GetT25Chain0() func(cpu *Z80) {
	return er.getT25Chain0
}

func (er *ControlUnit) GetT25Chain1() func(cpu *Z80) {
	return er.getT25Chain1
}

func (er *ControlUnit) GetT25Chain2() func(cpu *Z80) {
	return er.getT25Chain2
}

func (er *ControlUnit) GetT25Chain3() func(cpu *Z80) {
	return er.getT25Chain3
}

func (er *ControlUnit) GetT25Chain4() func(cpu *Z80) {
	return er.getT25Chain4
}

func (er *ControlUnit) GetT25Chain5() func(cpu *Z80) {
	return er.getT25Chain5
}

func (er *ControlUnit) GetT25Chain6() func(cpu *Z80) {
	return er.getT25Chain6
}

func (er *ControlUnit) GetT25Chain7() func(cpu *Z80) {
	return er.getT25Chain7
}

func (er *ControlUnit) GetT25Chain8() func(cpu *Z80) {
	return er.getT25Chain8
}

func (er *ControlUnit) GetT25Chain9() func(cpu *Z80) {
	return er.getT25Chain9
}

func (er *ControlUnit) GetT25Chain10() func(cpu *Z80) {
	return er.getT25Chain10
}

func (er *ControlUnit) GetT25Chain11() func(cpu *Z80) {
	return er.getT25Chain11
}

func (er *ControlUnit) GetT25Chain12() func(cpu *Z80) {
	return er.getT25Chain12
}

func (er *ControlUnit) GetT25Chain13() func(cpu *Z80) {
	return er.getT25Chain13
}

func (er *ControlUnit) GetT25Chain14() func(cpu *Z80) {
	return er.getT25Chain14
}

func (er *ControlUnit) GetT25Chain15() func(cpu *Z80) {
	return er.getT25Chain15
}

func (er *ControlUnit) GetT25Chain16() func(cpu *Z80) {
	return er.getT25Chain16
}

func (er *ControlUnit) GetT25Chain17() func(cpu *Z80) {
	return er.getT25Chain17
}

func (er *ControlUnit) GetT25Chain18() func(cpu *Z80) {
	return er.getT25Chain18
}

func (er *ControlUnit) GetT25Chain19() func(cpu *Z80) {
	return er.getT25Chain19
}

func (er *ControlUnit) GetT25Chain20() func(cpu *Z80) {
	return er.getT25Chain20
}

func (er *ControlUnit) GetT25Chain21() func(cpu *Z80) {
	return er.getT25Chain21
}

func (er *ControlUnit) GetT25Chain22() func(cpu *Z80) {
	return er.getT25Chain22
}

func (er *ControlUnit) GetT25Chain23() func(cpu *Z80) {
	return er.getT25Chain23
}

func (er *ControlUnit) GetT25Chain24() func(cpu *Z80) {
	return er.getT25Chain24
}

func (er *ControlUnit) GetT26Chain0() func(cpu *Z80) {
	return er.getT26Chain0
}

func (er *ControlUnit) GetT26Chain1() func(cpu *Z80) {
	return er.getT26Chain1
}

func (er *ControlUnit) GetT26Chain2() func(cpu *Z80) {
	return er.getT26Chain2
}

func (er *ControlUnit) GetT26Chain3() func(cpu *Z80) {
	return er.getT26Chain3
}

func (er *ControlUnit) GetT26Chain4() func(cpu *Z80) {
	return er.getT26Chain4
}

func (er *ControlUnit) GetT26Chain5() func(cpu *Z80) {
	return er.getT26Chain5
}

func (er *ControlUnit) GetT26Chain6() func(cpu *Z80) {
	return er.getT26Chain6
}

func (er *ControlUnit) GetT26Chain7() func(cpu *Z80) {
	return er.getT26Chain7
}

func (er *ControlUnit) GetT26Chain8() func(cpu *Z80) {
	return er.getT26Chain8
}

func (er *ControlUnit) GetT26Chain9() func(cpu *Z80) {
	return er.getT26Chain9
}

func (er *ControlUnit) GetT26Chain10() func(cpu *Z80) {
	return er.getT26Chain10
}

func (er *ControlUnit) GetT26Chain11() func(cpu *Z80) {
	return er.getT26Chain11
}

func (er *ControlUnit) GetT26Chain12() func(cpu *Z80) {
	return er.getT26Chain12
}

func (er *ControlUnit) GetT26Chain13() func(cpu *Z80) {
	return er.getT26Chain13
}

func (er *ControlUnit) GetT26Chain14() func(cpu *Z80) {
	return er.getT26Chain14
}

func (er *ControlUnit) GetT26Chain15() func(cpu *Z80) {
	return er.getT26Chain15
}

func (er *ControlUnit) GetT26Chain16() func(cpu *Z80) {
	return er.getT26Chain16
}

func (er *ControlUnit) GetT26Chain17() func(cpu *Z80) {
	return er.getT26Chain17
}

func (er *ControlUnit) GetT26Chain18() func(cpu *Z80) {
	return er.getT26Chain18
}

func (er *ControlUnit) GetT26Chain19() func(cpu *Z80) {
	return er.getT26Chain19
}

func (er *ControlUnit) GetT26Chain20() func(cpu *Z80) {
	return er.getT26Chain20
}

func (er *ControlUnit) GetT26Chain21() func(cpu *Z80) {
	return er.getT26Chain21
}

func (er *ControlUnit) GetT26Chain22() func(cpu *Z80) {
	return er.getT26Chain22
}

func (er *ControlUnit) GetT26Chain23() func(cpu *Z80) {
	return er.getT26Chain23
}

func (er *ControlUnit) GetT26Chain24() func(cpu *Z80) {
	return er.getT26Chain24
}

func (er *ControlUnit) GetT26Chain25() func(cpu *Z80) {
	return er.getT26Chain25
}

func (er *ControlUnit) GetT27Chain0() func(cpu *Z80) {
	return er.getT27Chain0
}

func (er *ControlUnit) GetT27Chain1() func(cpu *Z80) {
	return er.getT27Chain1
}

func (er *ControlUnit) GetT27Chain2() func(cpu *Z80) {
	return er.getT27Chain2
}

func (er *ControlUnit) GetT27Chain3() func(cpu *Z80) {
	return er.getT27Chain3
}

func (er *ControlUnit) GetT27Chain4() func(cpu *Z80) {
	return er.getT27Chain4
}

func (er *ControlUnit) GetT27Chain5() func(cpu *Z80) {
	return er.getT27Chain5
}

func (er *ControlUnit) GetT27Chain6() func(cpu *Z80) {
	return er.getT27Chain6
}

func (er *ControlUnit) GetT27Chain7() func(cpu *Z80) {
	return er.getT27Chain7
}

func (er *ControlUnit) GetT27Chain8() func(cpu *Z80) {
	return er.getT27Chain8
}

func (er *ControlUnit) GetT27Chain9() func(cpu *Z80) {
	return er.getT27Chain9
}

func (er *ControlUnit) GetT27Chain10() func(cpu *Z80) {
	return er.getT27Chain10
}

func (er *ControlUnit) GetT27Chain11() func(cpu *Z80) {
	return er.getT27Chain11
}

func (er *ControlUnit) GetT27Chain12() func(cpu *Z80) {
	return er.getT27Chain12
}

func (er *ControlUnit) GetT27Chain13() func(cpu *Z80) {
	return er.getT27Chain13
}

func (er *ControlUnit) GetT27Chain14() func(cpu *Z80) {
	return er.getT27Chain14
}

func (er *ControlUnit) GetT27Chain15() func(cpu *Z80) {
	return er.getT27Chain15
}

func (er *ControlUnit) GetT27Chain16() func(cpu *Z80) {
	return er.getT27Chain16
}

func (er *ControlUnit) GetT27Chain17() func(cpu *Z80) {
	return er.getT27Chain17
}

func (er *ControlUnit) GetT27Chain18() func(cpu *Z80) {
	return er.getT27Chain18
}

func (er *ControlUnit) GetT27Chain19() func(cpu *Z80) {
	return er.getT27Chain19
}

func (er *ControlUnit) GetT27Chain20() func(cpu *Z80) {
	return er.getT27Chain20
}

func (er *ControlUnit) GetT27Chain21() func(cpu *Z80) {
	return er.getT27Chain21
}

func (er *ControlUnit) GetT27Chain22() func(cpu *Z80) {
	return er.getT27Chain22
}

func (er *ControlUnit) GetT27Chain23() func(cpu *Z80) {
	return er.getT27Chain23
}

func (er *ControlUnit) GetT27Chain24() func(cpu *Z80) {
	return er.getT27Chain24
}

func (er *ControlUnit) GetT27Chain25() func(cpu *Z80) {
	return er.getT27Chain25
}

func (er *ControlUnit) GetT27Chain26() func(cpu *Z80) {
	return er.getT27Chain26
}

func (er *ControlUnit) GetT28Chain0() func(cpu *Z80) {
	return er.getT28Chain0
}

func (er *ControlUnit) GetT28Chain1() func(cpu *Z80) {
	return er.getT28Chain1
}

func (er *ControlUnit) GetT28Chain2() func(cpu *Z80) {
	return er.getT28Chain2
}

func (er *ControlUnit) GetT28Chain3() func(cpu *Z80) {
	return er.getT28Chain3
}

func (er *ControlUnit) GetT28Chain4() func(cpu *Z80) {
	return er.getT28Chain4
}

func (er *ControlUnit) GetT28Chain5() func(cpu *Z80) {
	return er.getT28Chain5
}

func (er *ControlUnit) GetT28Chain6() func(cpu *Z80) {
	return er.getT28Chain6
}

func (er *ControlUnit) GetT28Chain7() func(cpu *Z80) {
	return er.getT28Chain7
}

func (er *ControlUnit) GetT28Chain8() func(cpu *Z80) {
	return er.getT28Chain8
}

func (er *ControlUnit) GetT28Chain9() func(cpu *Z80) {
	return er.getT28Chain9
}

func (er *ControlUnit) GetT28Chain10() func(cpu *Z80) {
	return er.getT28Chain10
}

func (er *ControlUnit) GetT28Chain11() func(cpu *Z80) {
	return er.getT28Chain11
}

func (er *ControlUnit) GetT28Chain12() func(cpu *Z80) {
	return er.getT28Chain12
}

func (er *ControlUnit) GetT28Chain13() func(cpu *Z80) {
	return er.getT28Chain13
}

func (er *ControlUnit) GetT28Chain14() func(cpu *Z80) {
	return er.getT28Chain14
}

func (er *ControlUnit) GetT28Chain15() func(cpu *Z80) {
	return er.getT28Chain15
}

func (er *ControlUnit) GetT28Chain16() func(cpu *Z80) {
	return er.getT28Chain16
}

func (er *ControlUnit) GetT28Chain17() func(cpu *Z80) {
	return er.getT28Chain17
}

func (er *ControlUnit) GetT28Chain18() func(cpu *Z80) {
	return er.getT28Chain18
}

func (er *ControlUnit) GetT28Chain19() func(cpu *Z80) {
	return er.getT28Chain19
}

func (er *ControlUnit) GetT28Chain20() func(cpu *Z80) {
	return er.getT28Chain20
}

func (er *ControlUnit) GetT28Chain21() func(cpu *Z80) {
	return er.getT28Chain21
}

func (er *ControlUnit) GetT28Chain22() func(cpu *Z80) {
	return er.getT28Chain22
}

func (er *ControlUnit) GetT28Chain23() func(cpu *Z80) {
	return er.getT28Chain23
}

func (er *ControlUnit) GetT28Chain24() func(cpu *Z80) {
	return er.getT28Chain24
}

func (er *ControlUnit) GetT28Chain25() func(cpu *Z80) {
	return er.getT28Chain25
}

func (er *ControlUnit) GetT28Chain26() func(cpu *Z80) {
	return er.getT28Chain26
}

func (er *ControlUnit) GetT28Chain27() func(cpu *Z80) {
	return er.getT28Chain27
}

func (er *ControlUnit) GetT29Chain0() func(cpu *Z80) {
	return er.getT29Chain0
}

func (er *ControlUnit) GetT29Chain1() func(cpu *Z80) {
	return er.getT29Chain1
}

func (er *ControlUnit) GetT29Chain2() func(cpu *Z80) {
	return er.getT29Chain2
}

func (er *ControlUnit) GetT29Chain3() func(cpu *Z80) {
	return er.getT29Chain3
}

func (er *ControlUnit) GetT29Chain4() func(cpu *Z80) {
	return er.getT29Chain4
}

func (er *ControlUnit) GetT29Chain5() func(cpu *Z80) {
	return er.getT29Chain5
}

func (er *ControlUnit) GetT29Chain6() func(cpu *Z80) {
	return er.getT29Chain6
}

func (er *ControlUnit) GetT29Chain7() func(cpu *Z80) {
	return er.getT29Chain7
}

func (er *ControlUnit) GetT29Chain8() func(cpu *Z80) {
	return er.getT29Chain8
}

func (er *ControlUnit) GetT29Chain9() func(cpu *Z80) {
	return er.getT29Chain9
}

func (er *ControlUnit) GetT29Chain10() func(cpu *Z80) {
	return er.getT29Chain10
}

func (er *ControlUnit) GetT29Chain11() func(cpu *Z80) {
	return er.getT29Chain11
}

func (er *ControlUnit) GetT29Chain12() func(cpu *Z80) {
	return er.getT29Chain12
}

func (er *ControlUnit) GetT29Chain13() func(cpu *Z80) {
	return er.getT29Chain13
}

func (er *ControlUnit) GetT29Chain14() func(cpu *Z80) {
	return er.getT29Chain14
}

func (er *ControlUnit) GetT29Chain15() func(cpu *Z80) {
	return er.getT29Chain15
}

func (er *ControlUnit) GetT29Chain16() func(cpu *Z80) {
	return er.getT29Chain16
}

func (er *ControlUnit) GetT29Chain17() func(cpu *Z80) {
	return er.getT29Chain17
}

func (er *ControlUnit) GetT29Chain18() func(cpu *Z80) {
	return er.getT29Chain18
}

func (er *ControlUnit) GetT29Chain19() func(cpu *Z80) {
	return er.getT29Chain19
}

func (er *ControlUnit) GetT29Chain20() func(cpu *Z80) {
	return er.getT29Chain20
}

func (er *ControlUnit) GetT29Chain21() func(cpu *Z80) {
	return er.getT29Chain21
}

func (er *ControlUnit) GetT29Chain22() func(cpu *Z80) {
	return er.getT29Chain22
}

func (er *ControlUnit) GetT29Chain23() func(cpu *Z80) {
	return er.getT29Chain23
}

func (er *ControlUnit) GetT29Chain24() func(cpu *Z80) {
	return er.getT29Chain24
}

func (er *ControlUnit) GetT29Chain25() func(cpu *Z80) {
	return er.getT29Chain25
}

func (er *ControlUnit) GetT29Chain26() func(cpu *Z80) {
	return er.getT29Chain26
}

func (er *ControlUnit) GetT29Chain27() func(cpu *Z80) {
	return er.getT29Chain27
}

func (er *ControlUnit) GetT29Chain28() func(cpu *Z80) {
	return er.getT29Chain28
}

func (er *ControlUnit) GetT30Chain0() func(cpu *Z80) {
	return er.getT30Chain0
}

func (er *ControlUnit) GetT30Chain1() func(cpu *Z80) {
	return er.getT30Chain1
}

func (er *ControlUnit) GetT30Chain2() func(cpu *Z80) {
	return er.getT30Chain2
}

func (er *ControlUnit) GetT30Chain3() func(cpu *Z80) {
	return er.getT30Chain3
}

func (er *ControlUnit) GetT30Chain4() func(cpu *Z80) {
	return er.getT30Chain4
}

func (er *ControlUnit) GetT30Chain5() func(cpu *Z80) {
	return er.getT30Chain5
}

func (er *ControlUnit) GetT30Chain6() func(cpu *Z80) {
	return er.getT30Chain6
}

func (er *ControlUnit) GetT30Chain7() func(cpu *Z80) {
	return er.getT30Chain7
}

func (er *ControlUnit) GetT30Chain8() func(cpu *Z80) {
	return er.getT30Chain8
}

func (er *ControlUnit) GetT30Chain9() func(cpu *Z80) {
	return er.getT30Chain9
}

func (er *ControlUnit) GetT30Chain10() func(cpu *Z80) {
	return er.getT30Chain10
}

func (er *ControlUnit) GetT30Chain11() func(cpu *Z80) {
	return er.getT30Chain11
}

func (er *ControlUnit) GetT30Chain12() func(cpu *Z80) {
	return er.getT30Chain12
}

func (er *ControlUnit) GetT30Chain13() func(cpu *Z80) {
	return er.getT30Chain13
}

func (er *ControlUnit) GetT30Chain14() func(cpu *Z80) {
	return er.getT30Chain14
}

func (er *ControlUnit) GetT30Chain15() func(cpu *Z80) {
	return er.getT30Chain15
}

func (er *ControlUnit) GetT30Chain16() func(cpu *Z80) {
	return er.getT30Chain16
}

func (er *ControlUnit) GetT30Chain17() func(cpu *Z80) {
	return er.getT30Chain17
}

func (er *ControlUnit) GetT30Chain18() func(cpu *Z80) {
	return er.getT30Chain18
}

func (er *ControlUnit) GetT30Chain19() func(cpu *Z80) {
	return er.getT30Chain19
}

func (er *ControlUnit) GetT30Chain20() func(cpu *Z80) {
	return er.getT30Chain20
}

func (er *ControlUnit) GetT30Chain21() func(cpu *Z80) {
	return er.getT30Chain21
}

func (er *ControlUnit) GetT30Chain22() func(cpu *Z80) {
	return er.getT30Chain22
}

func (er *ControlUnit) GetT30Chain23() func(cpu *Z80) {
	return er.getT30Chain23
}

func (er *ControlUnit) GetT30Chain24() func(cpu *Z80) {
	return er.getT30Chain24
}

func (er *ControlUnit) GetT30Chain25() func(cpu *Z80) {
	return er.getT30Chain25
}

func (er *ControlUnit) GetT30Chain26() func(cpu *Z80) {
	return er.getT30Chain26
}

func (er *ControlUnit) GetT30Chain27() func(cpu *Z80) {
	return er.getT30Chain27
}

func (er *ControlUnit) GetT30Chain28() func(cpu *Z80) {
	return er.getT30Chain28
}

func (er *ControlUnit) GetT30Chain29() func(cpu *Z80) {
	return er.getT30Chain29
}
