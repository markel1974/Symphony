package z80

// GetT<N>Chain<i>() returns the i-th micro-op of the shared T<N> padding chain.
// Chains are generated in chains.go; the last op of each chain calls ReturnToDispatcher.

func (er *ControlUnit) GetT1Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T1Chain0(cpu) }
}

func (er *ControlUnit) GetT2Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T2Chain0(cpu) }
}

func (er *ControlUnit) GetT2Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T2Chain1(cpu) }
}

func (er *ControlUnit) GetT3Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T3Chain0(cpu) }
}

func (er *ControlUnit) GetT3Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T3Chain1(cpu) }
}

func (er *ControlUnit) GetT3Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T3Chain2(cpu) }
}

func (er *ControlUnit) GetT4Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T4Chain0(cpu) }
}

func (er *ControlUnit) GetT4Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T4Chain1(cpu) }
}

func (er *ControlUnit) GetT4Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T4Chain2(cpu) }
}

func (er *ControlUnit) GetT4Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T4Chain3(cpu) }
}

func (er *ControlUnit) GetT5Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T5Chain0(cpu) }
}

func (er *ControlUnit) GetT5Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T5Chain1(cpu) }
}

func (er *ControlUnit) GetT5Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T5Chain2(cpu) }
}

func (er *ControlUnit) GetT5Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T5Chain3(cpu) }
}

func (er *ControlUnit) GetT5Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T5Chain4(cpu) }
}

func (er *ControlUnit) GetT6Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T6Chain0(cpu) }
}

func (er *ControlUnit) GetT6Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T6Chain1(cpu) }
}

func (er *ControlUnit) GetT6Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T6Chain2(cpu) }
}

func (er *ControlUnit) GetT6Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T6Chain3(cpu) }
}

func (er *ControlUnit) GetT6Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T6Chain4(cpu) }
}

func (er *ControlUnit) GetT6Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T6Chain5(cpu) }
}

func (er *ControlUnit) GetT7Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T7Chain0(cpu) }
}

func (er *ControlUnit) GetT7Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T7Chain1(cpu) }
}

func (er *ControlUnit) GetT7Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T7Chain2(cpu) }
}

func (er *ControlUnit) GetT7Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T7Chain3(cpu) }
}

func (er *ControlUnit) GetT7Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T7Chain4(cpu) }
}

func (er *ControlUnit) GetT7Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T7Chain5(cpu) }
}

func (er *ControlUnit) GetT7Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T7Chain6(cpu) }
}

func (er *ControlUnit) GetT8Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T8Chain0(cpu) }
}

func (er *ControlUnit) GetT8Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T8Chain1(cpu) }
}

func (er *ControlUnit) GetT8Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T8Chain2(cpu) }
}

func (er *ControlUnit) GetT8Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T8Chain3(cpu) }
}

func (er *ControlUnit) GetT8Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T8Chain4(cpu) }
}

func (er *ControlUnit) GetT8Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T8Chain5(cpu) }
}

func (er *ControlUnit) GetT8Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T8Chain6(cpu) }
}

func (er *ControlUnit) GetT8Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T8Chain7(cpu) }
}

func (er *ControlUnit) GetT9Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T9Chain0(cpu) }
}

func (er *ControlUnit) GetT9Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T9Chain1(cpu) }
}

func (er *ControlUnit) GetT9Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T9Chain2(cpu) }
}

func (er *ControlUnit) GetT9Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T9Chain3(cpu) }
}

func (er *ControlUnit) GetT9Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T9Chain4(cpu) }
}

func (er *ControlUnit) GetT9Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T9Chain5(cpu) }
}

func (er *ControlUnit) GetT9Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T9Chain6(cpu) }
}

func (er *ControlUnit) GetT9Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T9Chain7(cpu) }
}

func (er *ControlUnit) GetT9Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T9Chain8(cpu) }
}

func (er *ControlUnit) GetT10Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T10Chain0(cpu) }
}

func (er *ControlUnit) GetT10Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T10Chain1(cpu) }
}

func (er *ControlUnit) GetT10Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T10Chain2(cpu) }
}

func (er *ControlUnit) GetT10Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T10Chain3(cpu) }
}

func (er *ControlUnit) GetT10Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T10Chain4(cpu) }
}

func (er *ControlUnit) GetT10Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T10Chain5(cpu) }
}

func (er *ControlUnit) GetT10Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T10Chain6(cpu) }
}

func (er *ControlUnit) GetT10Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T10Chain7(cpu) }
}

func (er *ControlUnit) GetT10Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T10Chain8(cpu) }
}

func (er *ControlUnit) GetT10Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T10Chain9(cpu) }
}

func (er *ControlUnit) GetT11Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain0(cpu) }
}

func (er *ControlUnit) GetT11Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain1(cpu) }
}

func (er *ControlUnit) GetT11Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain2(cpu) }
}

func (er *ControlUnit) GetT11Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain3(cpu) }
}

func (er *ControlUnit) GetT11Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain4(cpu) }
}

func (er *ControlUnit) GetT11Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain5(cpu) }
}

func (er *ControlUnit) GetT11Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain6(cpu) }
}

func (er *ControlUnit) GetT11Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain7(cpu) }
}

func (er *ControlUnit) GetT11Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain8(cpu) }
}

func (er *ControlUnit) GetT11Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain9(cpu) }
}

func (er *ControlUnit) GetT11Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T11Chain10(cpu) }
}

func (er *ControlUnit) GetT12Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain0(cpu) }
}

func (er *ControlUnit) GetT12Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain1(cpu) }
}

func (er *ControlUnit) GetT12Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain2(cpu) }
}

func (er *ControlUnit) GetT12Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain3(cpu) }
}

func (er *ControlUnit) GetT12Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain4(cpu) }
}

func (er *ControlUnit) GetT12Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain5(cpu) }
}

func (er *ControlUnit) GetT12Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain6(cpu) }
}

func (er *ControlUnit) GetT12Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain7(cpu) }
}

func (er *ControlUnit) GetT12Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain8(cpu) }
}

func (er *ControlUnit) GetT12Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain9(cpu) }
}

func (er *ControlUnit) GetT12Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain10(cpu) }
}

func (er *ControlUnit) GetT12Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T12Chain11(cpu) }
}

func (er *ControlUnit) GetT13Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain0(cpu) }
}

func (er *ControlUnit) GetT13Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain1(cpu) }
}

func (er *ControlUnit) GetT13Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain2(cpu) }
}

func (er *ControlUnit) GetT13Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain3(cpu) }
}

func (er *ControlUnit) GetT13Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain4(cpu) }
}

func (er *ControlUnit) GetT13Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain5(cpu) }
}

func (er *ControlUnit) GetT13Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain6(cpu) }
}

func (er *ControlUnit) GetT13Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain7(cpu) }
}

func (er *ControlUnit) GetT13Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain8(cpu) }
}

func (er *ControlUnit) GetT13Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain9(cpu) }
}

func (er *ControlUnit) GetT13Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain10(cpu) }
}

func (er *ControlUnit) GetT13Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain11(cpu) }
}

func (er *ControlUnit) GetT13Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T13Chain12(cpu) }
}

func (er *ControlUnit) GetT14Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain0(cpu) }
}

func (er *ControlUnit) GetT14Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain1(cpu) }
}

func (er *ControlUnit) GetT14Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain2(cpu) }
}

func (er *ControlUnit) GetT14Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain3(cpu) }
}

func (er *ControlUnit) GetT14Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain4(cpu) }
}

func (er *ControlUnit) GetT14Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain5(cpu) }
}

func (er *ControlUnit) GetT14Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain6(cpu) }
}

func (er *ControlUnit) GetT14Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain7(cpu) }
}

func (er *ControlUnit) GetT14Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain8(cpu) }
}

func (er *ControlUnit) GetT14Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain9(cpu) }
}

func (er *ControlUnit) GetT14Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain10(cpu) }
}

func (er *ControlUnit) GetT14Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain11(cpu) }
}

func (er *ControlUnit) GetT14Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain12(cpu) }
}

func (er *ControlUnit) GetT14Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T14Chain13(cpu) }
}

func (er *ControlUnit) GetT15Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain0(cpu) }
}

func (er *ControlUnit) GetT15Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain1(cpu) }
}

func (er *ControlUnit) GetT15Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain2(cpu) }
}

func (er *ControlUnit) GetT15Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain3(cpu) }
}

func (er *ControlUnit) GetT15Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain4(cpu) }
}

func (er *ControlUnit) GetT15Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain5(cpu) }
}

func (er *ControlUnit) GetT15Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain6(cpu) }
}

func (er *ControlUnit) GetT15Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain7(cpu) }
}

func (er *ControlUnit) GetT15Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain8(cpu) }
}

func (er *ControlUnit) GetT15Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain9(cpu) }
}

func (er *ControlUnit) GetT15Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain10(cpu) }
}

func (er *ControlUnit) GetT15Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain11(cpu) }
}

func (er *ControlUnit) GetT15Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain12(cpu) }
}

func (er *ControlUnit) GetT15Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain13(cpu) }
}

func (er *ControlUnit) GetT15Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T15Chain14(cpu) }
}

func (er *ControlUnit) GetT16Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain0(cpu) }
}

func (er *ControlUnit) GetT16Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain1(cpu) }
}

func (er *ControlUnit) GetT16Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain2(cpu) }
}

func (er *ControlUnit) GetT16Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain3(cpu) }
}

func (er *ControlUnit) GetT16Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain4(cpu) }
}

func (er *ControlUnit) GetT16Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain5(cpu) }
}

func (er *ControlUnit) GetT16Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain6(cpu) }
}

func (er *ControlUnit) GetT16Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain7(cpu) }
}

func (er *ControlUnit) GetT16Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain8(cpu) }
}

func (er *ControlUnit) GetT16Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain9(cpu) }
}

func (er *ControlUnit) GetT16Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain10(cpu) }
}

func (er *ControlUnit) GetT16Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain11(cpu) }
}

func (er *ControlUnit) GetT16Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain12(cpu) }
}

func (er *ControlUnit) GetT16Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain13(cpu) }
}

func (er *ControlUnit) GetT16Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain14(cpu) }
}

func (er *ControlUnit) GetT16Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T16Chain15(cpu) }
}

func (er *ControlUnit) GetT17Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain0(cpu) }
}

func (er *ControlUnit) GetT17Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain1(cpu) }
}

func (er *ControlUnit) GetT17Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain2(cpu) }
}

func (er *ControlUnit) GetT17Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain3(cpu) }
}

func (er *ControlUnit) GetT17Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain4(cpu) }
}

func (er *ControlUnit) GetT17Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain5(cpu) }
}

func (er *ControlUnit) GetT17Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain6(cpu) }
}

func (er *ControlUnit) GetT17Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain7(cpu) }
}

func (er *ControlUnit) GetT17Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain8(cpu) }
}

func (er *ControlUnit) GetT17Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain9(cpu) }
}

func (er *ControlUnit) GetT17Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain10(cpu) }
}

func (er *ControlUnit) GetT17Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain11(cpu) }
}

func (er *ControlUnit) GetT17Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain12(cpu) }
}

func (er *ControlUnit) GetT17Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain13(cpu) }
}

func (er *ControlUnit) GetT17Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain14(cpu) }
}

func (er *ControlUnit) GetT17Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain15(cpu) }
}

func (er *ControlUnit) GetT17Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T17Chain16(cpu) }
}

func (er *ControlUnit) GetT18Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain0(cpu) }
}

func (er *ControlUnit) GetT18Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain1(cpu) }
}

func (er *ControlUnit) GetT18Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain2(cpu) }
}

func (er *ControlUnit) GetT18Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain3(cpu) }
}

func (er *ControlUnit) GetT18Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain4(cpu) }
}

func (er *ControlUnit) GetT18Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain5(cpu) }
}

func (er *ControlUnit) GetT18Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain6(cpu) }
}

func (er *ControlUnit) GetT18Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain7(cpu) }
}

func (er *ControlUnit) GetT18Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain8(cpu) }
}

func (er *ControlUnit) GetT18Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain9(cpu) }
}

func (er *ControlUnit) GetT18Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain10(cpu) }
}

func (er *ControlUnit) GetT18Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain11(cpu) }
}

func (er *ControlUnit) GetT18Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain12(cpu) }
}

func (er *ControlUnit) GetT18Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain13(cpu) }
}

func (er *ControlUnit) GetT18Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain14(cpu) }
}

func (er *ControlUnit) GetT18Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain15(cpu) }
}

func (er *ControlUnit) GetT18Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain16(cpu) }
}

func (er *ControlUnit) GetT18Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T18Chain17(cpu) }
}

func (er *ControlUnit) GetT19Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain0(cpu) }
}

func (er *ControlUnit) GetT19Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain1(cpu) }
}

func (er *ControlUnit) GetT19Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain2(cpu) }
}

func (er *ControlUnit) GetT19Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain3(cpu) }
}

func (er *ControlUnit) GetT19Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain4(cpu) }
}

func (er *ControlUnit) GetT19Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain5(cpu) }
}

func (er *ControlUnit) GetT19Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain6(cpu) }
}

func (er *ControlUnit) GetT19Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain7(cpu) }
}

func (er *ControlUnit) GetT19Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain8(cpu) }
}

func (er *ControlUnit) GetT19Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain9(cpu) }
}

func (er *ControlUnit) GetT19Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain10(cpu) }
}

func (er *ControlUnit) GetT19Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain11(cpu) }
}

func (er *ControlUnit) GetT19Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain12(cpu) }
}

func (er *ControlUnit) GetT19Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain13(cpu) }
}

func (er *ControlUnit) GetT19Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain14(cpu) }
}

func (er *ControlUnit) GetT19Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain15(cpu) }
}

func (er *ControlUnit) GetT19Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain16(cpu) }
}

func (er *ControlUnit) GetT19Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain17(cpu) }
}

func (er *ControlUnit) GetT19Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T19Chain18(cpu) }
}

func (er *ControlUnit) GetT20Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain0(cpu) }
}

func (er *ControlUnit) GetT20Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain1(cpu) }
}

func (er *ControlUnit) GetT20Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain2(cpu) }
}

func (er *ControlUnit) GetT20Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain3(cpu) }
}

func (er *ControlUnit) GetT20Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain4(cpu) }
}

func (er *ControlUnit) GetT20Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain5(cpu) }
}

func (er *ControlUnit) GetT20Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain6(cpu) }
}

func (er *ControlUnit) GetT20Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain7(cpu) }
}

func (er *ControlUnit) GetT20Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain8(cpu) }
}

func (er *ControlUnit) GetT20Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain9(cpu) }
}

func (er *ControlUnit) GetT20Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain10(cpu) }
}

func (er *ControlUnit) GetT20Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain11(cpu) }
}

func (er *ControlUnit) GetT20Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain12(cpu) }
}

func (er *ControlUnit) GetT20Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain13(cpu) }
}

func (er *ControlUnit) GetT20Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain14(cpu) }
}

func (er *ControlUnit) GetT20Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain15(cpu) }
}

func (er *ControlUnit) GetT20Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain16(cpu) }
}

func (er *ControlUnit) GetT20Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain17(cpu) }
}

func (er *ControlUnit) GetT20Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain18(cpu) }
}

func (er *ControlUnit) GetT20Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T20Chain19(cpu) }
}

func (er *ControlUnit) GetT21Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain0(cpu) }
}

func (er *ControlUnit) GetT21Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain1(cpu) }
}

func (er *ControlUnit) GetT21Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain2(cpu) }
}

func (er *ControlUnit) GetT21Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain3(cpu) }
}

func (er *ControlUnit) GetT21Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain4(cpu) }
}

func (er *ControlUnit) GetT21Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain5(cpu) }
}

func (er *ControlUnit) GetT21Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain6(cpu) }
}

func (er *ControlUnit) GetT21Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain7(cpu) }
}

func (er *ControlUnit) GetT21Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain8(cpu) }
}

func (er *ControlUnit) GetT21Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain9(cpu) }
}

func (er *ControlUnit) GetT21Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain10(cpu) }
}

func (er *ControlUnit) GetT21Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain11(cpu) }
}

func (er *ControlUnit) GetT21Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain12(cpu) }
}

func (er *ControlUnit) GetT21Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain13(cpu) }
}

func (er *ControlUnit) GetT21Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain14(cpu) }
}

func (er *ControlUnit) GetT21Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain15(cpu) }
}

func (er *ControlUnit) GetT21Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain16(cpu) }
}

func (er *ControlUnit) GetT21Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain17(cpu) }
}

func (er *ControlUnit) GetT21Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain18(cpu) }
}

func (er *ControlUnit) GetT21Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain19(cpu) }
}

func (er *ControlUnit) GetT21Chain20() func(cpu *Z80) {
	return func(cpu *Z80) { er.T21Chain20(cpu) }
}

func (er *ControlUnit) GetT22Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain0(cpu) }
}

func (er *ControlUnit) GetT22Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain1(cpu) }
}

func (er *ControlUnit) GetT22Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain2(cpu) }
}

func (er *ControlUnit) GetT22Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain3(cpu) }
}

func (er *ControlUnit) GetT22Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain4(cpu) }
}

func (er *ControlUnit) GetT22Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain5(cpu) }
}

func (er *ControlUnit) GetT22Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain6(cpu) }
}

func (er *ControlUnit) GetT22Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain7(cpu) }
}

func (er *ControlUnit) GetT22Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain8(cpu) }
}

func (er *ControlUnit) GetT22Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain9(cpu) }
}

func (er *ControlUnit) GetT22Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain10(cpu) }
}

func (er *ControlUnit) GetT22Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain11(cpu) }
}

func (er *ControlUnit) GetT22Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain12(cpu) }
}

func (er *ControlUnit) GetT22Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain13(cpu) }
}

func (er *ControlUnit) GetT22Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain14(cpu) }
}

func (er *ControlUnit) GetT22Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain15(cpu) }
}

func (er *ControlUnit) GetT22Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain16(cpu) }
}

func (er *ControlUnit) GetT22Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain17(cpu) }
}

func (er *ControlUnit) GetT22Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain18(cpu) }
}

func (er *ControlUnit) GetT22Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain19(cpu) }
}

func (er *ControlUnit) GetT22Chain20() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain20(cpu) }
}

func (er *ControlUnit) GetT22Chain21() func(cpu *Z80) {
	return func(cpu *Z80) { er.T22Chain21(cpu) }
}

func (er *ControlUnit) GetT23Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain0(cpu) }
}

func (er *ControlUnit) GetT23Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain1(cpu) }
}

func (er *ControlUnit) GetT23Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain2(cpu) }
}

func (er *ControlUnit) GetT23Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain3(cpu) }
}

func (er *ControlUnit) GetT23Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain4(cpu) }
}

func (er *ControlUnit) GetT23Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain5(cpu) }
}

func (er *ControlUnit) GetT23Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain6(cpu) }
}

func (er *ControlUnit) GetT23Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain7(cpu) }
}

func (er *ControlUnit) GetT23Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain8(cpu) }
}

func (er *ControlUnit) GetT23Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain9(cpu) }
}

func (er *ControlUnit) GetT23Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain10(cpu) }
}

func (er *ControlUnit) GetT23Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain11(cpu) }
}

func (er *ControlUnit) GetT23Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain12(cpu) }
}

func (er *ControlUnit) GetT23Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain13(cpu) }
}

func (er *ControlUnit) GetT23Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain14(cpu) }
}

func (er *ControlUnit) GetT23Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain15(cpu) }
}

func (er *ControlUnit) GetT23Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain16(cpu) }
}

func (er *ControlUnit) GetT23Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain17(cpu) }
}

func (er *ControlUnit) GetT23Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain18(cpu) }
}

func (er *ControlUnit) GetT23Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain19(cpu) }
}

func (er *ControlUnit) GetT23Chain20() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain20(cpu) }
}

func (er *ControlUnit) GetT23Chain21() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain21(cpu) }
}

func (er *ControlUnit) GetT23Chain22() func(cpu *Z80) {
	return func(cpu *Z80) { er.T23Chain22(cpu) }
}

func (er *ControlUnit) GetT24Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain0(cpu) }
}

func (er *ControlUnit) GetT24Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain1(cpu) }
}

func (er *ControlUnit) GetT24Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain2(cpu) }
}

func (er *ControlUnit) GetT24Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain3(cpu) }
}

func (er *ControlUnit) GetT24Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain4(cpu) }
}

func (er *ControlUnit) GetT24Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain5(cpu) }
}

func (er *ControlUnit) GetT24Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain6(cpu) }
}

func (er *ControlUnit) GetT24Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain7(cpu) }
}

func (er *ControlUnit) GetT24Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain8(cpu) }
}

func (er *ControlUnit) GetT24Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain9(cpu) }
}

func (er *ControlUnit) GetT24Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain10(cpu) }
}

func (er *ControlUnit) GetT24Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain11(cpu) }
}

func (er *ControlUnit) GetT24Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain12(cpu) }
}

func (er *ControlUnit) GetT24Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain13(cpu) }
}

func (er *ControlUnit) GetT24Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain14(cpu) }
}

func (er *ControlUnit) GetT24Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain15(cpu) }
}

func (er *ControlUnit) GetT24Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain16(cpu) }
}

func (er *ControlUnit) GetT24Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain17(cpu) }
}

func (er *ControlUnit) GetT24Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain18(cpu) }
}

func (er *ControlUnit) GetT24Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain19(cpu) }
}

func (er *ControlUnit) GetT24Chain20() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain20(cpu) }
}

func (er *ControlUnit) GetT24Chain21() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain21(cpu) }
}

func (er *ControlUnit) GetT24Chain22() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain22(cpu) }
}

func (er *ControlUnit) GetT24Chain23() func(cpu *Z80) {
	return func(cpu *Z80) { er.T24Chain23(cpu) }
}

func (er *ControlUnit) GetT25Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain0(cpu) }
}

func (er *ControlUnit) GetT25Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain1(cpu) }
}

func (er *ControlUnit) GetT25Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain2(cpu) }
}

func (er *ControlUnit) GetT25Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain3(cpu) }
}

func (er *ControlUnit) GetT25Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain4(cpu) }
}

func (er *ControlUnit) GetT25Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain5(cpu) }
}

func (er *ControlUnit) GetT25Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain6(cpu) }
}

func (er *ControlUnit) GetT25Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain7(cpu) }
}

func (er *ControlUnit) GetT25Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain8(cpu) }
}

func (er *ControlUnit) GetT25Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain9(cpu) }
}

func (er *ControlUnit) GetT25Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain10(cpu) }
}

func (er *ControlUnit) GetT25Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain11(cpu) }
}

func (er *ControlUnit) GetT25Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain12(cpu) }
}

func (er *ControlUnit) GetT25Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain13(cpu) }
}

func (er *ControlUnit) GetT25Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain14(cpu) }
}

func (er *ControlUnit) GetT25Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain15(cpu) }
}

func (er *ControlUnit) GetT25Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain16(cpu) }
}

func (er *ControlUnit) GetT25Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain17(cpu) }
}

func (er *ControlUnit) GetT25Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain18(cpu) }
}

func (er *ControlUnit) GetT25Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain19(cpu) }
}

func (er *ControlUnit) GetT25Chain20() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain20(cpu) }
}

func (er *ControlUnit) GetT25Chain21() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain21(cpu) }
}

func (er *ControlUnit) GetT25Chain22() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain22(cpu) }
}

func (er *ControlUnit) GetT25Chain23() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain23(cpu) }
}

func (er *ControlUnit) GetT25Chain24() func(cpu *Z80) {
	return func(cpu *Z80) { er.T25Chain24(cpu) }
}

func (er *ControlUnit) GetT26Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain0(cpu) }
}

func (er *ControlUnit) GetT26Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain1(cpu) }
}

func (er *ControlUnit) GetT26Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain2(cpu) }
}

func (er *ControlUnit) GetT26Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain3(cpu) }
}

func (er *ControlUnit) GetT26Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain4(cpu) }
}

func (er *ControlUnit) GetT26Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain5(cpu) }
}

func (er *ControlUnit) GetT26Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain6(cpu) }
}

func (er *ControlUnit) GetT26Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain7(cpu) }
}

func (er *ControlUnit) GetT26Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain8(cpu) }
}

func (er *ControlUnit) GetT26Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain9(cpu) }
}

func (er *ControlUnit) GetT26Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain10(cpu) }
}

func (er *ControlUnit) GetT26Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain11(cpu) }
}

func (er *ControlUnit) GetT26Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain12(cpu) }
}

func (er *ControlUnit) GetT26Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain13(cpu) }
}

func (er *ControlUnit) GetT26Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain14(cpu) }
}

func (er *ControlUnit) GetT26Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain15(cpu) }
}

func (er *ControlUnit) GetT26Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain16(cpu) }
}

func (er *ControlUnit) GetT26Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain17(cpu) }
}

func (er *ControlUnit) GetT26Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain18(cpu) }
}

func (er *ControlUnit) GetT26Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain19(cpu) }
}

func (er *ControlUnit) GetT26Chain20() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain20(cpu) }
}

func (er *ControlUnit) GetT26Chain21() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain21(cpu) }
}

func (er *ControlUnit) GetT26Chain22() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain22(cpu) }
}

func (er *ControlUnit) GetT26Chain23() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain23(cpu) }
}

func (er *ControlUnit) GetT26Chain24() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain24(cpu) }
}

func (er *ControlUnit) GetT26Chain25() func(cpu *Z80) {
	return func(cpu *Z80) { er.T26Chain25(cpu) }
}

func (er *ControlUnit) GetT27Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain0(cpu) }
}

func (er *ControlUnit) GetT27Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain1(cpu) }
}

func (er *ControlUnit) GetT27Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain2(cpu) }
}

func (er *ControlUnit) GetT27Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain3(cpu) }
}

func (er *ControlUnit) GetT27Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain4(cpu) }
}

func (er *ControlUnit) GetT27Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain5(cpu) }
}

func (er *ControlUnit) GetT27Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain6(cpu) }
}

func (er *ControlUnit) GetT27Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain7(cpu) }
}

func (er *ControlUnit) GetT27Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain8(cpu) }
}

func (er *ControlUnit) GetT27Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain9(cpu) }
}

func (er *ControlUnit) GetT27Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain10(cpu) }
}

func (er *ControlUnit) GetT27Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain11(cpu) }
}

func (er *ControlUnit) GetT27Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain12(cpu) }
}

func (er *ControlUnit) GetT27Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain13(cpu) }
}

func (er *ControlUnit) GetT27Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain14(cpu) }
}

func (er *ControlUnit) GetT27Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain15(cpu) }
}

func (er *ControlUnit) GetT27Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain16(cpu) }
}

func (er *ControlUnit) GetT27Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain17(cpu) }
}

func (er *ControlUnit) GetT27Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain18(cpu) }
}

func (er *ControlUnit) GetT27Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain19(cpu) }
}

func (er *ControlUnit) GetT27Chain20() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain20(cpu) }
}

func (er *ControlUnit) GetT27Chain21() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain21(cpu) }
}

func (er *ControlUnit) GetT27Chain22() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain22(cpu) }
}

func (er *ControlUnit) GetT27Chain23() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain23(cpu) }
}

func (er *ControlUnit) GetT27Chain24() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain24(cpu) }
}

func (er *ControlUnit) GetT27Chain25() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain25(cpu) }
}

func (er *ControlUnit) GetT27Chain26() func(cpu *Z80) {
	return func(cpu *Z80) { er.T27Chain26(cpu) }
}

func (er *ControlUnit) GetT28Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain0(cpu) }
}

func (er *ControlUnit) GetT28Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain1(cpu) }
}

func (er *ControlUnit) GetT28Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain2(cpu) }
}

func (er *ControlUnit) GetT28Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain3(cpu) }
}

func (er *ControlUnit) GetT28Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain4(cpu) }
}

func (er *ControlUnit) GetT28Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain5(cpu) }
}

func (er *ControlUnit) GetT28Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain6(cpu) }
}

func (er *ControlUnit) GetT28Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain7(cpu) }
}

func (er *ControlUnit) GetT28Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain8(cpu) }
}

func (er *ControlUnit) GetT28Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain9(cpu) }
}

func (er *ControlUnit) GetT28Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain10(cpu) }
}

func (er *ControlUnit) GetT28Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain11(cpu) }
}

func (er *ControlUnit) GetT28Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain12(cpu) }
}

func (er *ControlUnit) GetT28Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain13(cpu) }
}

func (er *ControlUnit) GetT28Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain14(cpu) }
}

func (er *ControlUnit) GetT28Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain15(cpu) }
}

func (er *ControlUnit) GetT28Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain16(cpu) }
}

func (er *ControlUnit) GetT28Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain17(cpu) }
}

func (er *ControlUnit) GetT28Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain18(cpu) }
}

func (er *ControlUnit) GetT28Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain19(cpu) }
}

func (er *ControlUnit) GetT28Chain20() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain20(cpu) }
}

func (er *ControlUnit) GetT28Chain21() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain21(cpu) }
}

func (er *ControlUnit) GetT28Chain22() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain22(cpu) }
}

func (er *ControlUnit) GetT28Chain23() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain23(cpu) }
}

func (er *ControlUnit) GetT28Chain24() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain24(cpu) }
}

func (er *ControlUnit) GetT28Chain25() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain25(cpu) }
}

func (er *ControlUnit) GetT28Chain26() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain26(cpu) }
}

func (er *ControlUnit) GetT28Chain27() func(cpu *Z80) {
	return func(cpu *Z80) { er.T28Chain27(cpu) }
}

func (er *ControlUnit) GetT29Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain0(cpu) }
}

func (er *ControlUnit) GetT29Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain1(cpu) }
}

func (er *ControlUnit) GetT29Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain2(cpu) }
}

func (er *ControlUnit) GetT29Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain3(cpu) }
}

func (er *ControlUnit) GetT29Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain4(cpu) }
}

func (er *ControlUnit) GetT29Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain5(cpu) }
}

func (er *ControlUnit) GetT29Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain6(cpu) }
}

func (er *ControlUnit) GetT29Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain7(cpu) }
}

func (er *ControlUnit) GetT29Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain8(cpu) }
}

func (er *ControlUnit) GetT29Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain9(cpu) }
}

func (er *ControlUnit) GetT29Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain10(cpu) }
}

func (er *ControlUnit) GetT29Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain11(cpu) }
}

func (er *ControlUnit) GetT29Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain12(cpu) }
}

func (er *ControlUnit) GetT29Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain13(cpu) }
}

func (er *ControlUnit) GetT29Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain14(cpu) }
}

func (er *ControlUnit) GetT29Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain15(cpu) }
}

func (er *ControlUnit) GetT29Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain16(cpu) }
}

func (er *ControlUnit) GetT29Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain17(cpu) }
}

func (er *ControlUnit) GetT29Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain18(cpu) }
}

func (er *ControlUnit) GetT29Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain19(cpu) }
}

func (er *ControlUnit) GetT29Chain20() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain20(cpu) }
}

func (er *ControlUnit) GetT29Chain21() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain21(cpu) }
}

func (er *ControlUnit) GetT29Chain22() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain22(cpu) }
}

func (er *ControlUnit) GetT29Chain23() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain23(cpu) }
}

func (er *ControlUnit) GetT29Chain24() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain24(cpu) }
}

func (er *ControlUnit) GetT29Chain25() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain25(cpu) }
}

func (er *ControlUnit) GetT29Chain26() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain26(cpu) }
}

func (er *ControlUnit) GetT29Chain27() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain27(cpu) }
}

func (er *ControlUnit) GetT29Chain28() func(cpu *Z80) {
	return func(cpu *Z80) { er.T29Chain28(cpu) }
}

func (er *ControlUnit) GetT30Chain0() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain0(cpu) }
}

func (er *ControlUnit) GetT30Chain1() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain1(cpu) }
}

func (er *ControlUnit) GetT30Chain2() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain2(cpu) }
}

func (er *ControlUnit) GetT30Chain3() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain3(cpu) }
}

func (er *ControlUnit) GetT30Chain4() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain4(cpu) }
}

func (er *ControlUnit) GetT30Chain5() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain5(cpu) }
}

func (er *ControlUnit) GetT30Chain6() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain6(cpu) }
}

func (er *ControlUnit) GetT30Chain7() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain7(cpu) }
}

func (er *ControlUnit) GetT30Chain8() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain8(cpu) }
}

func (er *ControlUnit) GetT30Chain9() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain9(cpu) }
}

func (er *ControlUnit) GetT30Chain10() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain10(cpu) }
}

func (er *ControlUnit) GetT30Chain11() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain11(cpu) }
}

func (er *ControlUnit) GetT30Chain12() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain12(cpu) }
}

func (er *ControlUnit) GetT30Chain13() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain13(cpu) }
}

func (er *ControlUnit) GetT30Chain14() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain14(cpu) }
}

func (er *ControlUnit) GetT30Chain15() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain15(cpu) }
}

func (er *ControlUnit) GetT30Chain16() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain16(cpu) }
}

func (er *ControlUnit) GetT30Chain17() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain17(cpu) }
}

func (er *ControlUnit) GetT30Chain18() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain18(cpu) }
}

func (er *ControlUnit) GetT30Chain19() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain19(cpu) }
}

func (er *ControlUnit) GetT30Chain20() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain20(cpu) }
}

func (er *ControlUnit) GetT30Chain21() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain21(cpu) }
}

func (er *ControlUnit) GetT30Chain22() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain22(cpu) }
}

func (er *ControlUnit) GetT30Chain23() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain23(cpu) }
}

func (er *ControlUnit) GetT30Chain24() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain24(cpu) }
}

func (er *ControlUnit) GetT30Chain25() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain25(cpu) }
}

func (er *ControlUnit) GetT30Chain26() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain26(cpu) }
}

func (er *ControlUnit) GetT30Chain27() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain27(cpu) }
}

func (er *ControlUnit) GetT30Chain28() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain28(cpu) }
}

func (er *ControlUnit) GetT30Chain29() func(cpu *Z80) {
	return func(cpu *Z80) { er.T30Chain29(cpu) }
}
