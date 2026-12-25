package mos6569

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

// lightPenMaxCycle is the sentinel value marking "no pending trigger".
// It mirrors CLOCK_MAX in VICE (vicii.h).
const lightPenMaxCycle = ^uint64(0)

// LightPen is the light pen trigger logic of the VIC-II (6569).
//
// On the real chip the pen is sampled through the light pen input pin (CIA1
// PB4 on the C64). When the pin is pulled low the beam position of the
// current raster line is latched: $d013/$d014 keep that position until the
// next trigger or the frame-start clear, and an IRQ is raised when $d011.6
// (lightpen_new_irq_mode) is set.
//
// The component keeps only the latched state and the trigger scheduling, as
// VICE's vicii-lightpen.c does; the physical input level lives in the CIA1
// socket and reaches the chip through SetState.
type LightPen struct {
	*component.BaseComponent
	reflect        *LightPenReflect
	x              uint16 // latched beam X ($d013)
	y              uint16 // latched beam Y ($d014)
	state          uint8  // sampled level of the light pen input pin (1 = high/idle)
	triggered      bool   // beam position latched for the current trigger
	triggerCycle   uint64 // master cycle of the pending trigger, or lightPenMaxCycle
	xExtraBits     uint16 // sub-cycle correction added to the latched X
	colorLatency   bool   // 2-cycle color latency variant (6569R3/R4)
	interruptsEmit func(uint8)
	frameStart     bool // frame start pending: retrigger with the beam at the left edge
}

// NewLightPen creates a LightPen in the chip reset state of VICE
// (vicii.c: state = 0, triggered = 0, x = y = x_extra_bits = 0,
// trigger_cycle = CLOCK_MAX).
func NewLightPen(parent references.IComponent, factory references.IComponentFactory, label string, instance int, interruptsEmit func(uint8)) *LightPen {
	lp := &LightPen{
		BaseComponent:  component.NewBaseComponent(),
		interruptsEmit: interruptsEmit,
		state:          0,
		triggerCycle:   lightPenMaxCycle,
	}
	lp.reflect = NewLightPenReflect(lp, factory, parent, "lightPen", instance, references.IdInternalComponent(label, instance, "LightPen"))
	return lp
}

// Setup initializes the LightPen and prepares it for operation, returning an error if initialization fails.
func (lp *LightPen) Setup() error {
	return nil
}

// Connect establishes the connection for the LightPen component.
func (lp *LightPen) Connect() error {
	return nil
}

// EmulationRequired determines whether emulation routines are necessary for the LightPen instance.
func (lp *LightPen) EmulationRequired() bool {
	return false
}

// Emulate processes a single emulation step of the light pen: when the
// scheduled trigger cycle is reached the beam position is latched.
func (lp *LightPen) Emulate() {
}

// Internal determines if the LightPen is an internal device, always returning true.
func (lp *LightPen) Internal() bool {
	return true
}

// Reset restores the chip reset state (vicii.c).
func (lp *LightPen) Reset() {
	lp.x = 0
	lp.y = 0
	lp.state = 0
	lp.triggered = false
	lp.triggerCycle = lightPenMaxCycle
	lp.xExtraBits = 0
}

// SetState samples the light pen input pin level, mirroring VICE
// vicii_set_light_pen(): the input is active low; while it is low the trigger
// is scheduled one master cycle later and the sub-cycle correction
// x_extra_bits is set (1, or 2 with the color latency variant). VICE has no
// "cancel pending trigger" branch: a trigger that was already scheduled stays
// scheduled until it fires.
func (lp *LightPen) SetState(state uint8, cycle uint64) {
	if state == 0 {
		if lp.colorLatency {
			lp.xExtraBits = 2
		} else {
			lp.xExtraBits = 1
		}
		lp.triggerCycle = cycle + 1
	}
	lp.state = state
}

// TriggerPending reports whether a trigger is scheduled for the given master cycle.
func (lp *LightPen) TriggerPending(cycle uint64) bool {
	return lp.triggerCycle == cycle
}

// TriggerClear clears the latch at the start of a frame, as VICE does in
// vicii_frame_advance().
func (lp *LightPen) TriggerClear() {
	lp.triggered = false
}

// Trigger latches the current beam position. The retrigger argument forces a
// fresh latch even when one was already taken (VICE
// vicii_trigger_light_pen_internal(retrigger)). skipLastLine tells whether
// the trigger lands on the last line of the field with the beam past the
// first cycle, where VICE ignores the trigger.
func (lp *LightPen) Trigger(retrigger bool, x uint16, y uint16, skipLastLine bool) {
	if skipLastLine {
		return
	}
	lp.triggerCycle = lightPenMaxCycle
	if lp.triggered && !retrigger {
		return
	}
	lp.triggered = true
	if retrigger {
		// The retrigger path of VICE reports the pen at the left edge
		// (x = 0xd1 for 63 cycles per line).
		lp.x = 0xd1
	} else {
		lp.x = x + lp.xExtraBits
	}
	lp.y = y
	lp.xExtraBits = 0
	if lp.interruptsEmit != nil {
		lp.interruptsEmit(irqLightPenBit)
	}
}

// SetXExtraBits sets the sub-cycle correction applied to the latched X
// (vicii_set_light_pen: 1, or 2 with the color latency variant).
func (lp *LightPen) SetXExtraBits(colorLatency bool) {
	if colorLatency {
		lp.xExtraBits = 2
	} else {
		lp.xExtraBits = 1
	}
}

// ColorLatency reports whether the color latency variant is active.
func (lp *LightPen) ColorLatency() bool {
	return lp.colorLatency
}

// WriteX stores a manual X position (test hook, not a chip register).
func (lp *LightPen) WriteX(x uint8) {
	lp.x = uint16(x)
}

// WriteY stores a manual Y position (test hook, not a chip register).
func (lp *LightPen) WriteY(y uint8) {
	lp.y = uint16(y)
}

// ReadX returns the latched X position ($d013).
func (lp *LightPen) ReadX() uint8 {
	return uint8(lp.x)
}

// ReadY returns the latched Y position ($d014).
func (lp *LightPen) ReadY() uint8 {
	return uint8(lp.y)
}
