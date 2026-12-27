package mos6510_rev1

import (
	"github.com/markel1974/symphony/src/common/bits"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	OpFlagIrqDisabled = 0x01
	OpFlagIrqEnabled  = 0x02
	OpFlagIntDelayed  = 0x04
)

// intrRstBit represents the bit position for the reset interrupt.
// intrNmiBit represents the bit position for the non-maskable interrupt.
// intrIrqBit represents the bit position for the IRQ interrupt.
const (
	intrRstBit = 0
	intrNmiBit = 1
	intrIrqBit = 2
)

// http://6502.org/tutorials/interrupts.html

// Interrupts holds the state of the RESET, NMI and IRQ inputs and decides, at each
// instruction boundary (Compute), which sequence starts. IRQ is level-triggered and
// shared by several sources (irq bitmask); NMI is edge-triggered. The quartz cycle of
// the first assertion is kept to model the recognition latency.
type Interrupts struct {
	*component.BaseComponent
	reflect       *InterruptsReflect
	cycles        func() uint64
	all           bits.Bits
	irq           bits.Bits
	firstIrqCycle uint64
	firstNMICycle uint64
	nmiExec       bool
	irqBreaker    bool // irqBreaker indicates whether the CPU's interrupt request is currently blocked.
	resetFn       func()
	irqFn         func()
	nmiFn         func()
}

// NewInterrupts creates the interrupt logic and registers its reflection.
func NewInterrupts(parent references.IComponent, factory references.IComponentFactory, label string, instance int) *Interrupts {
	p := &Interrupts{
		BaseComponent: component.NewBaseComponent(),
		cycles:        nil,
		firstIrqCycle: 0,
		firstNMICycle: 0,
		all:           bits.Bits(0),
		irq:           bits.Bits(0),
		irqBreaker:    false,
		nmiExec:       false,
	}
	p.BaseComponent.Register(factory, parent, "interrupts", instance, p, references.IdInternalComponent(label, instance, "Interrupts"))
	p.reflect = NewInterruptsReflect(p)
	return p
}

// Setup has nothing to prepare.
func (i *Interrupts) Setup() error {
	return nil
}

// Bind connects the quartz (cycle counter) and the CPU entry points of the RESET, NMI
// and IRQ sequences.
func (i *Interrupts) Bind(q references.IQuartz, reset func(), nmi func(), irq func()) error {
	i.cycles = q.Cycle
	i.resetFn = reset
	i.nmiFn = nmi
	i.irqFn = irq
	return nil
}

// Connect has nothing to connect: the logic is wired in Bind.
func (i *Interrupts) Connect() error {
	return nil
}

// Internal reports true: the interrupt logic is an internal part of the CPU.
func (i *Interrupts) Internal() bool {
	return true
}

// Emulate does nothing: interrupts are evaluated by the CPU in Compute.
func (i *Interrupts) Emulate() {
}

// EmulationRequired reports false: the interrupt logic is not clocked.
func (i *Interrupts) EmulationRequired() bool {
	return false
}

// Reset clears every pending request and the NMI edge state.
func (i *Interrupts) Reset() {
	i.all = 0
	i.irq = 0
	i.firstIrqCycle = 0
	i.firstNMICycle = 0
	i.nmiExec = false
	i.irqBreaker = false
}

// TriggerReset latches a RESET request.
func (i *Interrupts) TriggerReset() {
	i.all.BitSet(intrRstBit)
}

// ClearReset clears the RESET request (done when it is served).
func (i *Interrupts) ClearReset() {
	i.all.BitClear(intrRstBit)
}

// TriggerIRQ asserts the IRQ line for source intr; the cycle of the first active
// source starts the recognition latency.
func (i *Interrupts) TriggerIRQ(intr uint32) {
	if i.irq == 0 {
		i.firstIrqCycle = i.cycles()
	}
	i.irq.BitSet(intr)
	i.all.BitSet(intrIrqBit)
}

// ClearIRQ releases source intr; the IRQ line goes inactive when no source holds it.
func (i *Interrupts) ClearIRQ(intr uint32) {
	//i.irqExec = false
	i.irq.BitClear(intr)
	if i.irq == 0 {
		i.all.BitClear(intrIrqBit)
	}
}

// TriggerNMI asserts the NMI line; the cycle of the edge starts the recognition latency.
func (i *Interrupts) TriggerNMI() {
	if !i.all.BitCheck(intrNmiBit) {
		i.firstNMICycle = i.cycles()
		i.all.BitSet(intrNmiBit)
	}
}

// ClearNMI releases the NMI line and re-arms the edge detection.
func (i *Interrupts) ClearNMI() {
	i.nmiExec = false
	i.all.BitClear(intrNmiBit)
}

// HasNMI reports whether the NMI line is asserted.
func (i *Interrupts) HasNMI() bool {
	return i.all.BitCheck(intrNmiBit)
}

// Compute is called by OpINI at the instruction boundary and starts the highest
// priority pending sequence (RESET, then NMI, then IRQ), returning true if one started.
// An interrupt is recognized only if asserted at least 2 cycles before (3 with
// OpFlagIntDelayed, e.g. after a taken branch without page crossing). IRQ uses the I
// flag as it was before SEI/CLI/PLP of the previous instruction (OpFlagIrqDisabled,
// OpFlagIrqEnabled). irqBreaker prevents two interrupt sequences back to back without
// an instruction in between.
func (i *Interrupts) Compute(iFlag uint8, opFlags uint8) bool {
	const minNMIDistance = 2
	const minIrqDistance = 2
	if i.all != 0 && !i.irqBreaker {
		if i.all.BitCheck(intrRstBit) {
			// Edge-triggered
			i.ClearReset()
			i.resetFn()
			return true
		}
		if i.all.BitCheck(intrNmiBit) && !i.nmiExec {
			if i.computeDistance(i.firstNMICycle, (opFlags&OpFlagIntDelayed) != 0, minNMIDistance) {
				// Edge-triggered
				i.nmiExec = true
				i.irqBreaker = true
				i.nmiFn()
				return true
			}
		}
		if i.all.BitCheck(intrIrqBit) {
			if ((iFlag == 0) || ((opFlags & OpFlagIrqDisabled) != 0)) && ((opFlags & OpFlagIrqEnabled) == 0) {
				if i.computeDistance(i.firstIrqCycle, (opFlags&OpFlagIntDelayed) != 0, minIrqDistance) {
					// Level-triggered
					i.irqBreaker = true
					i.irqFn()
					return true
				}
			}
		}
	}
	i.irqBreaker = false
	return false
}

// HasIrqBreaker reports whether an interrupt sequence just started (see Compute).
func (i *Interrupts) HasIrqBreaker() bool {
	return i.irqBreaker
}

// computeDistance reports whether at least distance cycles (+1 with hasDelay) have
// elapsed since base.
func (i *Interrupts) computeDistance(base uint64, hasDelay bool, distance uint64) bool {
	total := base + distance
	if hasDelay {
		total += 1
	}
	cycle := i.cycles()
	if cycle >= total {
		return true
	}
	return false
}

// HasReset reports whether a RESET is pending.
func (i *Interrupts) HasReset() bool {
	return i.all.BitCheck(intrRstBit)
}
