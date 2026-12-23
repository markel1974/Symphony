package mos6510_rev1

import (
	"reflect"
	"testing"

	"github.com/markel1974/symphony/src/references"
	"github.com/stretchr/testify/assert"
)

// mockBanks is a flat 64 KB memory for the CPU bus.
type mockBanks struct {
	data map[uint16]uint8
}

func (m *mockBanks) Read(addr uint16) uint8 {
	return m.data[addr]
}

func (m *mockBanks) Write(addr uint16, value uint8) {
	m.data[addr] = value
}

// mockQuartz is a minimal clock source for the interrupt logic.
type mockQuartz struct {
	cycle uint64
}

func (q *mockQuartz) Setup() error                                    { return nil }
func (q *mockQuartz) Bind(_ references.IQuartzSocket, _ uint64) error { return nil }
func (q *mockQuartz) Connect() error                                  { return nil }
func (q *mockQuartz) Cycle() uint64                                   { return q.cycle }
func (q *mockQuartz) Emulate()                                        { q.cycle++ }
func (q *mockQuartz) USecToCycle(v uint64) float64                    { return float64(v) }
func (q *mockQuartz) USecToCycleRounded(v uint64) uint64              { return v }
func (q *mockQuartz) NewAlarm(_ string, _ references.QuartzAlarmCallback) references.IQuartzAlarm {
	return nil
}

// newTestCPU creates a CPU wired to banks and a mock quartz, as a board socket would.
func newTestCPU(t *testing.T, banks *mockBanks) *CPU {
	t.Helper()
	cpu := NewCPU(nil, nil, "TEST", 0)
	if err := cpu.Setup(); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if err := cpu.Bind(nil, &mockQuartz{}, banks); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	return cpu
}

// samePtr reports whether two CPU state functions are the same function.
func samePtr(a, b func(*CPU)) bool {
	return reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}

func TestCPU_Setup(t *testing.T) {
	banks := &mockBanks{data: make(map[uint16]uint8)}
	cpu := newTestCPU(t, banks)

	assert.NotNil(t, cpu.interrupts)
	assert.NotNil(t, cpu.bus)
	assert.NotNil(t, cpu.control)
	assert.Len(t, cpu.opTable, 256)
	assert.NotEmpty(t, cpu.modeTable)
	assert.NotNil(t, cpu.instOpINI)
}

func TestCPU_Reset(t *testing.T) {
	banks := &mockBanks{data: map[uint16]uint8{0xfffc: 0x34, 0xfffd: 0x12}}
	cpu := newTestCPU(t, banks)
	cpu.pc = 0
	cpu.sp = 0xff
	cpu.Reset()

	// Reset() starts the 7-cycle sequence: the CPU is at T1 (InstOpRESET).
	assert.True(t, samePtr(cpu.next, cpu.instOpRESET))
	assert.Equal(t, uint8(0), cpu.opFlags)
	assert.False(t, cpu.interrupts.HasIrqBreaker())
	// No register is changed yet: the sequence starts with dummy reads.
	assert.Equal(t, uint16(0x0000), cpu.pc)
	assert.Equal(t, uint8(0xff), cpu.sp)
	assert.Equal(t, uint8(0), cpu.iFlag)

	// T1 and T2 are dummy reads at PC (PC not incremented).
	cpu.Emulate()
	cpu.Emulate()
	assert.Equal(t, uint16(0x0000), cpu.pc)
	assert.Equal(t, uint8(0xff), cpu.sp)

	// T3..T5 are dummy reads on the stack: S decremented by 3.
	cpu.Emulate()
	cpu.Emulate()
	cpu.Emulate()
	assert.Equal(t, uint8(0xfc), cpu.sp)

	// T6 and T7 load the RESET vector and set the I flag.
	cpu.Emulate()
	assert.Equal(t, uint16(0x0034), cpu.pc) // T6: low byte only, high byte still 0
	cpu.Emulate()
	// T7 done: PC = reset vector, I set, next is the opcode fetch.
	assert.Equal(t, uint16(0x1234), cpu.pc)
	assert.True(t, samePtr(cpu.next, cpu.instOpINI))
	assert.Equal(t, uint8(1), cpu.iFlag)
}

func TestCPU_SetOverflow(t *testing.T) {
	cpu := NewCPU(nil, nil, "", 0)
	cpu.vFlag = 0
	cpu.SetOverflow()
	assert.Equal(t, uint8(1), cpu.vFlag)
	// V stays set until cleared by software (SO is edge-triggered, not a level).
	cpu.SetOverflow()
	assert.Equal(t, uint8(1), cpu.vFlag)
}

func TestCPU_SetAECLow(t *testing.T) {
	banks := &mockBanks{data: map[uint16]uint8{0x1000: 42}}
	cpu := newTestCPU(t, banks)

	cpu.SetAECLow(true)
	assert.True(t, cpu.aecLow)
	// Bus disconnected: reads fail and writes are dropped.
	v, ok := cpu.bus.Read(0x1000)
	assert.Equal(t, uint8(0), v)
	assert.False(t, ok)
	cpu.bus.Write(0x1000, 7)
	assert.Equal(t, uint8(42), banks.data[0x1000])

	cpu.SetAECLow(false)
	assert.False(t, cpu.aecLow)
}

func TestCPU_SetRDYLow(t *testing.T) {
	banks := &mockBanks{data: map[uint16]uint8{0x1000: 42}}
	cpu := newTestCPU(t, banks)
	cpu.Reset()
	running := cpu.next

	cpu.SetRDYLow(true)
	assert.True(t, cpu.rdyLow)
	// A read with RDY low halts the CPU, saving the current state.
	v, ok := cpu.bus.Read(0x1000)
	assert.Equal(t, uint8(0), v)
	assert.False(t, ok)
	assert.True(t, samePtr(cpu.next, cpu.instOpHalt))
	assert.True(t, samePtr(cpu.savedNext, running))

	// Writes still go through with RDY low (6510 behavior).
	cpu.bus.Write(0x1001, 9)
	assert.Equal(t, uint8(9), banks.data[0x1001])

	cpu.SetRDYLow(false)
	assert.False(t, cpu.rdyLow)
	assert.True(t, samePtr(cpu.next, running))
	assert.Nil(t, cpu.savedNext)
	v, ok = cpu.bus.Read(0x1000)
	assert.Equal(t, uint8(42), v)
	assert.True(t, ok)
}

func TestCPU_Emulate(t *testing.T) {
	cpu := NewCPU(nil, nil, "", 0)
	var nextCalled bool
	cpu.next = func(_ *CPU) { nextCalled = true }

	cpu.Emulate()
	assert.True(t, nextCalled)
}

func TestCPU_popFlags(t *testing.T) {
	cpu := NewCPU(nil, nil, "", 0)
	const target = 0xd3

	cpu.popFlags(target) //11010011

	assert.Equal(t, uint8(target), cpu.nFlag)
	assert.Equal(t, uint8(0x40), cpu.vFlag)
	assert.Equal(t, uint8(0x00), cpu.dFlag)
	assert.Equal(t, uint8(0x00), cpu.iFlag)
	assert.Equal(t, uint8(0x00), cpu.zFlag)
	assert.Equal(t, uint8(0x01), cpu.cFlag)
}

func TestCPU_pushFlags(t *testing.T) {
	cpu := NewCPU(nil, nil, "", 0)
	cpu.nFlag = 0x80
	cpu.vFlag = 0x40
	cpu.dFlag = 0x08
	cpu.iFlag = 0x04
	cpu.zFlag = 0x00
	cpu.cFlag = 0x01

	data := cpu.pushFlags(true)
	assert.Equal(t, uint8(0xff), data)
	data = cpu.pushFlags(false)
	assert.Equal(t, uint8(0xef), data)
}

func TestCPU_computeBranch(t *testing.T) {
	cpu := newTestCPU(t, &mockBanks{data: make(map[uint16]uint8)})
	cpu.pc = 0x0100

	// Forward, same page.
	next := cpu.computeBranch(0x7f)
	assert.Equal(t, uint16(0x017f), cpu.ar)
	assert.True(t, samePtr(next, cpu.instOpBRAnp))

	// Backward, page crossed.
	next = cpu.computeBranch(0x80)
	assert.Equal(t, uint16(0x0080), cpu.ar)
	assert.True(t, samePtr(next, cpu.instOpBRAbp))

	// Forward, page crossed.
	cpu.pc = 0x01f0
	next = cpu.computeBranch(0x20)
	assert.Equal(t, uint16(0x0210), cpu.ar)
	assert.True(t, samePtr(next, cpu.instOpBRAfp))
}

// TestCPU_JAMLocksUntilReset: a JAM opcode locks the CPU on $FFFF reads,
// ignores IRQ/NMI, and only RESET unlocks it.
func TestCPU_JAMLocksUntilReset(t *testing.T) {
	banks := &mockBanks{data: map[uint16]uint8{
		0xfffc: 0x00, 0xfffd: 0x20, // reset vector $2000
		0x1000: 0x02, // JAM
		0x2000: 0xea, // NOP (after the reset)
	}}
	cpu := newTestCPU(t, banks)
	cpu.Reset()
	// Run the 7-cycle reset sequence to completion (PC=$2000).
	for i := 0; i < 7; i++ {
		cpu.Emulate()
	}
	// Now point the CPU at the JAM opcode and fetch it.
	cpu.pc = 0x1000
	cpu.Emulate() // T1: fetch 0x02, PC -> 0x1001, dispatch to JAM
	for i := 0; i < 6; i++ {
		cpu.Emulate()
	}
	a, x, y, sp := cpu.a, cpu.x, cpu.y, cpu.sp
	for i := 0; i < 50; i++ {
		cpu.Emulate()
	}
	assert.True(t, cpu.Jammed())
	// T1 of the fetch incremented PC to 0x1001; the lock never advances it again.
	assert.Equal(t, uint16(0x1001), cpu.pc)
	assert.Equal(t, []uint8{a, x, y, sp}, []uint8{cpu.a, cpu.x, cpu.y, cpu.sp})

	cpu.TriggerIRQ(1)
	cpu.TriggerNMI()
	for i := 0; i < 20; i++ {
		cpu.Emulate()
	}
	assert.True(t, cpu.Jammed(), "IRQ/NMI must not unlock a JAM")
	assert.Equal(t, uint16(0x1001), cpu.pc)

	cpu.TriggerReset()
	// The jam breaks at the next cycle (jamReset in inst_undocumented.go calls
	// cpu.Reset()), then the 7-cycle reset sequence runs to completion.
	for i := 0; i < 8; i++ {
		cpu.Emulate()
	}
	assert.False(t, cpu.Jammed())
	assert.Equal(t, uint16(0x2000), cpu.pc)
	assert.True(t, samePtr(cpu.next, cpu.instOpINI))
	assert.Equal(t, uint8(1), cpu.iFlag)
}
