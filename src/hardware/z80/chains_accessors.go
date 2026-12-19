package z80

// GetT<N>Chain<i>() returns the i-th micro-op of the shared T<N> padding chain.
// The closures are built once in NewControlUnit and stored in ControlUnit
// properties; accessors only release them.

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
