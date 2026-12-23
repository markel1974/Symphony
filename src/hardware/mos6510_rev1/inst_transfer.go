package mos6510_rev1

// OpTransfer coordinates transfer operations through a control unit.
type OpTransfer struct {
	cu *ControlUnit
}

// NewOpTransfer creates an OpTransfer bound to the provided control unit.
func NewOpTransfer(cu *ControlUnit) *OpTransfer {
	return &OpTransfer{cu: cu}
}

// InstOpTAX is T2 of TAX ($AA): dummy read at PC, X = A; sets N and Z.
//
//go:nosplit
func (er *OpTransfer) InstOpTAX(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.x = cpu.a
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpTXA is T2 of TXA ($8A): dummy read at PC, A = X; sets N and Z.
//
//go:nosplit
func (er *OpTransfer) InstOpTXA(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.a = cpu.x
	cpu.nFlag = cpu.x
	cpu.zFlag = cpu.x
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpTAY is T2 of TAY ($A8): dummy read at PC, Y = A; sets N and Z.
//
//go:nosplit
func (er *OpTransfer) InstOpTAY(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.y = cpu.a
	cpu.nFlag = cpu.a
	cpu.zFlag = cpu.a
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpTYA is T2 of TYA ($98): dummy read at PC, A = Y; sets N and Z.
//
//go:nosplit
func (er *OpTransfer) InstOpTYA(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.a = cpu.y
	cpu.nFlag = cpu.y
	cpu.zFlag = cpu.y
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpTSX is T2 of TSX ($BA): dummy read at PC, X = S; sets N and Z.
//
//go:nosplit
func (er *OpTransfer) InstOpTSX(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.x = cpu.sp
	cpu.nFlag = cpu.sp
	cpu.zFlag = cpu.sp
	cpu.next = er.cu.GetInstOpINI()
}

// InstOpTXS is T2 of TXS ($9A): dummy read at PC, S = X; flags unchanged.
//
//go:nosplit
func (er *OpTransfer) InstOpTXS(cpu *CPU) {
	if _, ok := cpu.bus.Read(cpu.pc); !ok {
		return
	}
	cpu.sp = cpu.x
	cpu.next = er.cu.GetInstOpINI()
}
