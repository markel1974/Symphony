package mos6510_rev1

import (
	"fmt"

	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

/*
// IControlUnit is the catalog of micro-ops used by the CPU, pluggable (e.g. a tracing
// control unit). CreateModeTable/CreateOpTable return the 256-entry tables indexed by
// opcode: addressing-mode micro-ops (entered after the opcode fetch) and operation
// micro-ops (entered when the address is ready). GetOpId/GetOpFn map micro-ops to names
// and back (state introspection). The GetOp* accessors return the micro-ops the
// CPU refers to directly: INI (opcode fetch, T1 of every instruction), Halt (RDY low),
// NMI and IRQ (interrupt sequences), and the taken-branch continuations BRAbp (backward,
// page crossed), BRAfp (forward, page crossed), BRAnp (no page crossing).
type IControlUnit interface {
	Setup() error

	CreateOpTable() []func(cpu *CPU)

	CreateModeTable() []func(cpu *CPU)

	GetOpFn(v string) (func(cpu *CPU), bool)

	GetOpId(func(cpu *CPU)) (string, bool)

	GetOpINI() func(cpu *CPU)

	GetOpHalt() func(cpu *CPU)

	GetOpNMI() func(cpu *CPU)

	GetOpIRQ() func(cpu *CPU)

	GetOpRESET() func(cpu *CPU)

	GetOpBRAbp() func(cpu *CPU)

	GetOpBRAfp() func(cpu *CPU)

	GetOpBRAnp() func(cpu *CPU)
}

*/

//https://web.archive.org/web/20221112220344if_/http://archive.6502.org/datasheets/synertek_programming_manual.pdf
//https://dustlayer.com/c64-architecture
//https://www.zimmers.net/cbmpics/cbm/c64/vic-ii.txt

//Notes
//https://codebase64.org/lib/exe/fetch.php?media=base:safely_freezing_the_c64.pdf

// CPU is the MOS 6510 core: registers, flags and the state machine of micro-ops
// (next). Each Emulate call executes one micro-op, i.e. one clock cycle with one bus access.
type CPU struct {
	*component.BaseComponent
	reflect   *CPUReflect
	next      func(cpu *CPU) // next is a function pointer that executes the next CPU instruction or operation during emulation.
	nFlag     uint8          // nFlag Negative flag - Only the highest bit of the nFlag variable is used
	zFlag     uint8          // zFlag Zero flag - The zFlag variable has the inverse meaning of the 6510 Z flag
	vFlag     uint8          // vFlag Overflow flag
	dFlag     uint8          // dFlag Decimal mode flag
	iFlag     uint8          // iFlag Interrupt disable flag
	cFlag     uint8          // cFlag Carry flag
	a         uint8          // a Register
	x         uint8          // x Register
	y         uint8          // y Register
	sp        uint8          // sp Stack pointer
	pc        uint16         // pc Program counter
	op        uint8          // op Current opcode
	ar        uint16         // ar Address register
	ar2       uint16         // ar2 Address register 2
	rmw       uint8          // rmw Code buffer for RMW instructions
	rdyLow    bool           // rdyLow current RDY state
	aecLow    bool           // aecLow current AEC state
	opFlags   uint8          // opFlags is a uint8 value used to store operational flags for the CPU's current instruction state.
	jammed    bool           // jammed is true after a JAM opcode, until RESET.
	savedNext func(cpu *CPU)
	// Fixed-size arrays: the uint8 index (op) is provably in bounds, so the
	// compiler elides bounds checks on the hottest dispatch in the emulator.
	modeTable  [256]func(*CPU)
	opTable    [256]func(*CPU)
	interrupts *Interrupts
	bus        *Bus
	control    *ControlUnit
	label      string

	instOpINI   func(cpu *CPU)
	instOpHalt  func(cpu *CPU)
	instOpNMI   func(cpu *CPU)
	instOpIRQ   func(cpu *CPU)
	instOpRESET func(cpu *CPU)
	instOpBRAbp func(cpu *CPU)
	instOpBRAfp func(cpu *CPU)
	instOpBRAnp func(cpu *CPU)
}

// NewCPU creates a CPU and registers its reflection (SSH introspection) under parent.
func NewCPU(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *CPU {
	cpu := &CPU{
		BaseComponent: component.NewBaseComponent(),
		label:         label,
	}
	cpu.BaseComponent.Register(factory, parent, Identifier(), instance, cpu, references.IdIMos6510(cpu, label, instance))
	cpu.reflect = NewCPUReflect(cpu)
	return cpu
}

// Setup creates the internal components (Interrupts, Bus, ControlUnit) and builds the
// mode and operation tables.
func (cpu *CPU) Setup() error {
	cpu.interrupts = NewInterrupts(cpu, cpu.GetFactory(), cpu.label, 0)
	cpu.bus = NewBus(cpu, cpu.GetFactory(), cpu.label, 0)
	cpu.control = NewControlUnit(cpu, cpu.GetFactory(), cpu.label, 0)
	if err := cpu.interrupts.Setup(); err != nil {
		return err
	}
	if err := cpu.bus.Setup(); err != nil {
		return err
	}
	if err := cpu.control.Setup(); err != nil {
		return err
	}
	copy(cpu.opTable[:], cpu.control.CreateOpTable())
	copy(cpu.modeTable[:], cpu.control.CreateModeTable())

	cpu.instOpINI = cpu.control.GetOpINI()
	cpu.instOpHalt = cpu.control.GetOpHalt()
	cpu.instOpNMI = cpu.control.GetOpNMI()
	cpu.instOpIRQ = cpu.control.GetOpIRQ()
	cpu.instOpRESET = cpu.control.GetOpRESET()
	cpu.instOpBRAbp = cpu.control.GetOpBRAbp()
	cpu.instOpBRAfp = cpu.control.GetOpBRAfp()
	cpu.instOpBRAnp = cpu.control.GetOpBRAnp()
	return nil
}

// Bind wires the interrupt logic to the quartz (cycle counter used for interrupt
// latency) and the bus to the memory banks. The socket is not used.
func (cpu *CPU) Bind(_ references.IMos6510Socket, q references.IQuartz, banks references.IMos6510Banks) error {
	if err := cpu.interrupts.Bind(q, cpu.Reset, cpu.NMI, cpu.IRQ); err != nil {
		return err
	}
	if err := cpu.bus.Bind(cpu.setModeHalt, banks); err != nil {
		return err
	}
	return nil
}

// Connect has nothing to connect: the CPU is wired in Bind.
func (cpu *CPU) Connect() error {
	return nil
}

// Internal reports false: the CPU is a board component, not an internal one.
func (cpu *CPU) Internal() bool {
	return false
}

// Reset clears pending interrupts, reconnects the bus and starts the 7-cycle RESET
// sequence (inst_reset.go): dummy reads at PC and on the stack, then the RESET vector
// ($FFFC/$FFFD) is loaded into PC and the I flag is set. Registers other than SP, PC
// and I are not changed.
func (cpu *CPU) Reset() {
	cpu.interrupts.Reset()
	cpu.bus.Reset()
	cpu.opFlags = 0
	cpu.jammed = false
	cpu.next = cpu.instOpRESET
}

// Jammed reports whether the CPU is locked by a JAM opcode (until RESET).
func (cpu *CPU) Jammed() bool {
	return cpu.jammed
}

// SetOverflow emulates a falling edge on the 6502 SO (Set Overflow) pin: the
// overflow flag V is set to 1. The flag stays set until software clears it
// (CLV, PLP, RTI, ADC/SBC, BIT). On the 1541 the SO pin is driven by the
// BYTE READY pulse of the disk controller.
func (cpu *CPU) SetOverflow() {
	cpu.vFlag = 1
}

// TriggerReset latches a RESET request, served at the next instruction boundary
// (or on the next cycle when the CPU is locked by JAM).
func (cpu *CPU) TriggerReset() {
	cpu.interrupts.TriggerReset()
}

// ClearIRQ releases the IRQ line for source v (IRQ is level-triggered and wired-OR:
// the line stays active while any source holds it).
func (cpu *CPU) ClearIRQ(v uint32) {
	cpu.interrupts.ClearIRQ(v)
}

// TriggerIRQ asserts the IRQ line for source v.
func (cpu *CPU) TriggerIRQ(v uint32) {
	cpu.interrupts.TriggerIRQ(v)
}

// TriggerNMI asserts the NMI line (edge-triggered: served once per assertion).
func (cpu *CPU) TriggerNMI() {
	cpu.interrupts.TriggerNMI()
}

// ClearNMI releases the NMI line, re-arming the edge detection.
func (cpu *CPU) ClearNMI() {
	cpu.interrupts.ClearNMI()
}

// SetAECLow drives the AEC input: with AEC low the CPU is disconnected from the bus
// (reads fail, writes are dropped) and halts on its next read, as on the 6510.
func (cpu *CPU) SetAECLow(aecLow bool) {
	cpu.aecLow = aecLow
	if cpu.aecLow {
		cpu.bus.SetAECLowMode()
	} else if cpu.rdyLow {
		cpu.bus.SetRDYLowMode()
	} else {
		cpu.bus.SetNormalMode()
		if cpu.savedNext != nil {
			cpu.next = cpu.savedNext
			cpu.savedNext = nil
		}
	}
}

// SetRDYLow drives the RDY input. With RDY low the CPU halts on its next read cycle
// (writes go through); when RDY returns high the halted micro-op is executed again.
func (cpu *CPU) SetRDYLow(rdyLow bool) {
	cpu.rdyLow = rdyLow
	if cpu.aecLow {
		return
	}
	if cpu.rdyLow {
		cpu.bus.SetRDYLowMode()
	} else {
		cpu.bus.SetNormalMode()
		if cpu.savedNext != nil {
			cpu.next = cpu.savedNext
			cpu.savedNext = nil
		}
	}
}

// BusState returns the address and data of the last CPU bus access, and whether the CPU is halted on a read.
func (cpu *CPU) BusState() (uint16, uint8, bool) {
	return cpu.bus.lastAddr, cpu.bus.lastData, cpu.bus.haltedRead
}

// setModeHalt stops the CPU (RDY low on a read): it saves the micro-op whose read
// failed and runs OpHalt until SetRDYLow(false).
func (cpu *CPU) setModeHalt() {
	if cpu.savedNext == nil && cpu.next != nil {
		cpu.savedNext = cpu.next
		cpu.next = cpu.instOpHalt
	}
}

// Emulate executes one clock cycle: the current micro-op.
//
//go:nosplit
func (cpu *CPU) Emulate() {
	cpu.next(cpu)
}

// EmulationRequired reports true: the CPU must be clocked every cycle.
func (cpu *CPU) EmulationRequired() bool {
	return true
}

//go:nosplit
func (cpu *CPU) NMI() {
	cpu.next = cpu.instOpNMI
	cpu.next(cpu)
}

//go:nosplit
func (cpu *CPU) IRQ() {
	cpu.next = cpu.instOpIRQ
	cpu.next(cpu)
}

// popFlags loads the flags from a status byte (PLP, RTI). B and bit 5 are not stored.
func (cpu *CPU) popFlags(data uint8) {
	cpu.nFlag = data
	cpu.vFlag = data & 0x40
	cpu.dFlag = data & 0x08
	cpu.iFlag = data & 0x04
	if (data & 0x02) == 0 {
		cpu.zFlag = 1
	} else {
		cpu.zFlag = 0
	}
	cpu.cFlag = data & 0x01
}

// pushFlags builds the status byte to push: bit 5 always set, B set when bFlags is
// true (PHP, BRK) and clear for IRQ/NMI.
func (cpu *CPU) pushFlags(bFlags bool) uint8 {
	data := 0x20 | (cpu.nFlag & 0x80)
	if cpu.vFlag != 0 {
		data |= 0x40
	}
	if bFlags {
		data |= 0x10
	}
	if cpu.dFlag != 0 {
		data |= 0x08
	}
	if cpu.iFlag != 0 {
		data |= 0x04
	}
	if cpu.zFlag == 0 {
		data |= 0x02
	}
	if cpu.cFlag != 0 {
		data |= 0x01
	}
	return data
}

// computeBranch computes the target of a taken branch in ar and returns the micro-op
// that completes it: BRAnp (same page, 3 cycles), BRAfp/BRAbp (page crossed forward or
// backward, 4 cycles).
func (cpu *CPU) computeBranch(data uint8) func(*CPU) {
	cpu.ar = cpu.pc + uint16(int8(data))
	if (cpu.ar >> 8) != (cpu.pc >> 8) {
		if (data & 0x80) != 0 {
			return cpu.instOpBRAbp
		}
		return cpu.instOpBRAfp
	}
	return cpu.instOpBRAnp
}

// doADC adds data and C to A. In decimal mode it follows the NMOS 6502: the result is
// BCD-adjusted, N and V come from the intermediate result after the low-nibble
// adjustment, Z from the binary sum.
func (cpu *CPU) doADC(data uint8) {
	k := uint8(0)
	if cpu.cFlag != 0 {
		k = 1
	}
	if cpu.dFlag == 0 {
		// Binary mode
		tmp := uint16(cpu.a) + uint16(data) + uint16(k)
		if tmp > 0xff {
			cpu.cFlag = 1
		} else {
			cpu.cFlag = 0
		}
		p1 := (uint16(cpu.a) ^ uint16(data)) & 0x80
		p2 := (uint16(cpu.a) ^ tmp) & 0x80
		if (p1 == 0) && (p2 != 0) {
			cpu.vFlag = 1
		} else {
			cpu.vFlag = 0
		}
		cpu.a = uint8(tmp)
		cpu.nFlag = uint8(tmp)
		cpu.zFlag = uint8(tmp)
		return
	}
	// Decimal mode
	al := (cpu.a & 0x0f) + (data & 0x0f) + k
	if al > 9 {
		al += 6 // BCD fixup
	}
	ah := (cpu.a >> 4) + (data >> 4)
	if al > 0x0f {
		ah++
	}
	cpu.zFlag = cpu.a + data + k
	cpu.nFlag = ah << 4 // Only the highest bit used
	p1 := ((ah << 4) ^ cpu.a) & 0x80
	p2 := (cpu.a ^ data) & 0x80
	if (p1 != 0) && (p2 == 0) {
		cpu.vFlag = 1
	} else {
		cpu.vFlag = 0
	}
	if ah > 9 {
		ah += 6
	}
	// BCD fixup for upper nybble
	if ah > 0x0f {
		cpu.cFlag = 1
	} else {
		cpu.cFlag = 0
	}
	cpu.a = (ah << 4) | (al & 0x0f) // result
}

// doSBC subtracts data and the borrow (!C) from A. In decimal mode it follows the NMOS
// 6502: the result is BCD-adjusted, while N, V, Z and C come from the binary subtraction.
func (cpu *CPU) doSBC(data uint8) {
	k := uint8(0)
	if cpu.cFlag == 0 {
		k = 1
	}
	tmp := uint16(cpu.a) - uint16(data) - uint16(k)
	if cpu.dFlag == 0 {
		// Binary mode
		if tmp < 0x100 {
			cpu.cFlag = 1
		} else {
			cpu.cFlag = 0
		}
		p1 := (uint16(cpu.a) ^ tmp) & 0x80
		p2 := (uint16(cpu.a) ^ uint16(data)) & 0x80
		if (p1 != 0) && (p2 != 0) {
			cpu.vFlag = 1
		} else {
			cpu.vFlag = 0
		}
		cpu.a = uint8(tmp)
		cpu.nFlag = uint8(tmp)
		cpu.zFlag = uint8(tmp)
		return
	}
	// Decimal mode
	al := (cpu.a & 0x0f) - (data & 0x0f) - k
	ah := (cpu.a >> 4) - (data >> 4)
	if (al & 0x10) != 0 {
		al -= 6 // BCD fixup
		ah--
	}
	if (ah & 0x10) != 0 {
		ah -= 6 // BCD fixup
	}
	if uint16(tmp) < 0x100 {
		cpu.cFlag = 1
	} else {
		cpu.cFlag = 0
	}
	p1 := (uint16(cpu.a) ^ tmp) & 0x80
	p2 := (uint16(cpu.a) ^ uint16(data)) & 0x80
	if (p1 != 0) && (p2 != 0) {
		cpu.vFlag = 1
	} else {
		cpu.vFlag = 0
	}
	cpu.zFlag = uint8(tmp)
	cpu.nFlag = uint8(tmp)
	cpu.a = (ah << 4) | (al & 0x0f)
}

// printRegisters prints a one-line trace of registers and flags (debug).
func (cpu *CPU) printRegisters(qCycle uint64, baLow bool) {
	bLow := 0
	if baLow {
		bLow = 1
	}
	fmt.Printf("CPU] %d|%d||%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%d\n",
		qCycle,
		bLow,
		cpu.nFlag,
		cpu.zFlag,
		cpu.vFlag,
		cpu.dFlag,
		cpu.iFlag,
		cpu.cFlag,
		cpu.a,
		cpu.x,
		cpu.y,
		cpu.sp,
		cpu.pc,
		cpu.op,
		cpu.ar,
		cpu.ar2,
		cpu.rmw)
}
