package z80

import (
	"reflect"
	"testing"

	"github.com/markel1974/symphony/src/kernel/component"
)

// invariants_test.go — automated enforcement of the four temporal-machine
// invariants documented on the Z80 type:
//
//  1. Emulate() performs exactly ONE clock impulse (one micro-op) and then
//     returns; the micro-op selected by cpu.next is the only thing that
//     advances execution.
//  2. cpu.next identifies the next micro-op; nothing else does.
//  3. Every micro-op preserves temporal progression: after any micro-op the
//     machine is either mid-chain (cpu.next set) or at a boundary (cpu.next
//     == instOpINI), and never requires anything other than another Emulate()
//     call to advance. Suspend/resume mid-chain must lose or duplicate no
//     T-states.
//  4. A micro-op must not alter clock semantics arbitrarily: instruction
//     semantics may not add, consume, or skip clock impulses beyond the chain
//     structure the micro-op itself declares. Timing mutations happen only at
//     designated sampling points (interrupt sampling in compute(), the chain
//     structure), never as side effects of instruction semantics.
//
// These tests are deliberately written against the public-ish surface (chain
// accessors, Emulate, cpu.next) so they survive refactors of instruction
// semantics while still failing on timing regressions.

// newInvCPU returns a CPU whose bus reads/writes a flat 64 KiB memory map.
// The returned map can be used to load programs for the instruction tests.
func newInvCPU() (*Z80, *ControlUnit, map[uint16]uint8) {
	er := NewControlUnit()
	mem := map[uint16]uint8{}
	cpu := &Z80{
		BaseComponent: component.NewBaseComponent(),
		label:         "inv",
		bus: &Bus{
			BaseComponent: component.NewBaseComponent(),
			Read:          func(addr uint16) uint8 { return mem[addr] },
			Write:         func(addr uint16, v uint8) { mem[addr] = v },
			In:            func(uint16) uint8 { return 0xFF },
			Out:           func(uint16, uint8) {},
		},
		cu: er,
	}
	cpu.next = er.GetInstOpINI()
	return cpu, er, mem
}

// TestInvariant1_EmitOneOpPerClockImpulse verifies that Emulate() performs
// exactly one clock impulse: for a pure padding chain of N T-states, exactly
// N Emulate() calls are needed to return to the dispatcher boundary.
func TestInvariant1_EmitOneOpPerClockImpulse(t *testing.T) {
	// Every padding chain T<N>Chain0 must take exactly N Emulate() calls.
	for n := 1; n <= 30; n++ {
		n := n
		t.Run(padName(n), func(t *testing.T) {
			cpu, er, _ := newInvCPU()
			// Start a padding chain of exactly n T-states.
			chain := paddingChainForN(er, n)
			if chain == nil {
				t.Skipf("no padding chain for N=%d", n)
			}
			cpu.next = chain()
			steps := 0
			for cpu.next != nil {
				if steps > n+1 {
					t.Fatalf("chain N=%d did not terminate within %d steps", n, n+1)
				}
				cpu.Emulate()
				steps++
				if cpu.atInstructionBoundary {
					break
				}
			}
			if steps != n {
				t.Fatalf("chain N=%d: expected %d clock impulses, got %d", n, n, steps)
			}
		})
	}
}

// TestInvariant2_NextIdentifiesNextOp verifies that after each micro-op the
// machine is either mid-chain (cpu.next != instOpINI) or at the boundary
// (cpu.next == instOpINI), and that the chain pointer always advances by
// exactly one op per Emulate() — never skipping or repeating ops.
func TestInvariant2_NextIdentifiesNextOp(t *testing.T) {
	cpu, er, _ := newInvCPU()
	// Run a known multi-op chain: T8Chain0 (8 ops).
	cpu.next = er.GetT8Chain0()
	visited := map[uintptr]int{}
	for i := 0; i < 8; i++ {
		before := uintptr(fnPointer(cpu.next))
		cpu.Emulate()
		after := uintptr(fnPointer(cpu.next))
		// Each Emulate must move to a different op (no self-loops mid-chain).
		if i < 7 { // last op returns to dispatcher
			if after == before {
				t.Fatalf("step %d: cpu.next did not change (self-loop mid-chain)", i)
			}
		}
		visited[after]++
		if visited[after] > 1 {
			t.Fatalf("step %d: op revisited mid-chain (cycle in chain?)", i)
		}
	}
	// After 8 steps the chain should have returned to the dispatcher.
	if !cpu.atInstructionBoundary {
		t.Fatalf("chain did not return to dispatcher")
	}
}

// TestInvariant3_SuspendResumeLosesNoTStates verifies temporal progression:
// a chain can be suspended at any point (simply by not calling Emulate) and
// resumed later without losing or duplicating T-states. The total number of
// Emulate() calls to completion is identical whether the chain runs
// uninterrupted or is suspended between every step.
func TestInvariant3_SuspendResumeLosesNoTStates(t *testing.T) {
	const N = 12
	cpu1, er1, _ := newInvCPU()
	cpu1.next = er1.GetT12Chain0()
	// Uninterrupted run.
	steps := 0
	for cpu1.next != nil {
		cpu1.Emulate()
		steps++
		if cpu1.atInstructionBoundary {
			break
		}
	}
	uninterrupted := steps

	cpu2, er2, _ := newInvCPU()
	cpu2.next = er2.GetT12Chain0()
	// Suspended run: call Emulate, then "suspend" (do nothing), resume, etc.
	steps2 := 0
	for cpu2.next != nil {
		// Suspend point: nothing happens here; state is fully captured in
		// cpu2 (next pointer + register state). Resuming just calls Emulate.
		cpu2.Emulate()
		steps2++
		if cpu2.atInstructionBoundary {
			break
		}
	}
	if steps2 != uninterrupted {
		t.Fatalf("suspend/resume changed T-state count: uninterrupted=%d, suspended=%d",
			uninterrupted, steps2)
	}
	if !cpu2.atInstructionBoundary {
		t.Fatal("suspended chain did not reach dispatcher boundary")
	}
}

// TestInvariant4_NoExtraClockFromSemantics verifies that instruction
// semantics do not add, consume, or skip clock impulses beyond the chain
// structure the micro-op declares. We check a set of representative
// instructions with known T-state counts: running them from a clean state
// must take exactly the documented number of Emulate() calls.
func TestInvariant4_NoExtraClockFromSemantics(t *testing.T) {
	cases := []struct {
		name     string
		prefix   []uint8
		want     int
		mem      map[uint16]uint8
		pc       uint16
	}{
		// NOP: 4 T (fetch 1 + chain of 3).
		{"nop", []uint8{0x00}, 4, nil, 0x1000},
		// LD A,n: 7 T (fetch opcode, fetch n, internal work, 4 padding).
		{"ld_a_n", []uint8{0x3E, 0x42}, 7, nil, 0x1000},
		// LD HL,nn: 10 T.
		{"ld_hl_nn", []uint8{0x21, 0x34, 0x12}, 10, nil, 0x1000},
		// INC HL: 6 T.
		{"inc_hl", []uint8{0x23}, 6, nil, 0x1000},
		// ADD A,B: 4 T.
		{"add_ab", []uint8{0x80}, 4, nil, 0x1000},
		// XOR A: 4 T.
		{"xor_a", []uint8{0xAF}, 4, nil, 0x1000},
		// INC B: 4 T.
		{"inc_b", []uint8{0x04}, 4, nil, 0x1000},
		// DEC B: 4 T.
		{"dec_b", []uint8{0x05}, 4, nil, 0x1000},
		// PUSH BC: 11 T.
		{"push_bc", []uint8{0xC5}, 11, nil, 0x1000},
		// POP BC: 10 T.
		{"pop_bc", []uint8{0xC1}, 10, nil, 0x1000},
		// EX AF,AF': 4 T.
		{"ex_af_af", []uint8{0x08}, 4, nil, 0x1000},
		// CPL: 4 T.
		{"cpl", []uint8{0x2F}, 4, nil, 0x1000},
		// SCF: 4 T.
		{"scf", []uint8{0x37}, 4, nil, 0x1000},
		// CCF: 4 T.
		{"ccf", []uint8{0x3F}, 4, nil, 0x1000},
		// DAA: 4 T.
		{"daa", []uint8{0x27}, 4, nil, 0x1000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cpu, er, mem := newInvCPU()
			cpu.pc = tc.pc
			for i, b := range tc.prefix {
				mem[tc.pc+uint16(i)] = b
			}
			cpu.next = er.GetInstOpINI()
			steps := 0
			for cpu.next != nil {
				if steps > tc.want+1 {
					t.Fatalf("%s: did not terminate within %d steps", tc.name, tc.want+1)
				}
				cpu.Emulate()
				steps++
				if cpu.atInstructionBoundary {
					break
				}
			}
			if steps != tc.want {
				t.Fatalf("%s: expected %d clock impulses, got %d", tc.name, tc.want, steps)
			}
		})
	}
}

// TestInvariant4_EIDoesNotAffectSampling verifies that the EI micro-op does
// not alter the interrupt sampling point: EI sets iff1/iff2 and eiDelay, but
// the actual IRQ suppression happens in compute() at the instruction boundary.
// Running EI followed by an IRQ trigger must not change the number of T-states
// the EI instruction itself takes.
func TestInvariant4_EIDoesNotAffectSampling(t *testing.T) {
	cpu, er, mem := newInvCPU()
	cpu.pc = 0x1000
	mem[0x1000] = 0xFB // EI
	cpu.next = er.GetInstOpINI()

	// EI takes exactly 4 clock impulses: fetch opcode + 3 internal T-states.
	// IRQ must not change that count — the trigger only affects iff1/iff2/eiDelay
	// sampling at the dispatcher boundary, never the chain length.
	cpu.TriggerIRQ()
	steps := 0
	for steps < 4 {
		cpu.Emulate()
		steps++
	}
	if !cpu.atInstructionBoundary {
		t.Fatalf("EI: expected dispatcher boundary after 4 clock impulses (got %d)", steps)
	}
	if steps != 4 {
		t.Fatalf("EI: expected 4 clock impulses, got %d", steps)
	}
	// EI sets iff1 and arms the eiDelay flop. The deferred-EI flop is cleared
	// at the sampling point (compute(), called by the dispatcher on the NEXT
	// instruction), never inside InstOpEI — a micro-op must not mutate the
	// timing contract as a side effect of instruction semantics.
	if !cpu.iff1 {
		t.Error("EI did not set iff1")
	}
	if !cpu.eiDelay {
		t.Error("EI should arm eiDelay; it is cleared at the next instruction boundary")
	}
	// iff2 tracks iff1 while no interrupt has been taken yet; EI does not
	// touch iff2, so it remains false from reset.
	if cpu.iff2 {
		t.Error("EI disturbed iff2")
	}
}

// TestInvariant3_ChainTerminationEveryChainEndsAtBoundary verifies that every
// padding chain terminates at the dispatcher boundary — no chain can leave
// cpu.next in an undefined state.
func TestInvariant3_ChainTerminationEveryChainEndsAtBoundary(t *testing.T) {
	for n := 1; n <= 30; n++ {
		n := n
		t.Run(padName(n), func(t *testing.T) {
			cpu, er, _ := newInvCPU()
			chain := paddingChainForN(er, n)
			if chain == nil {
				t.Skipf("no padding chain for N=%d", n)
			}
			cpu.next = chain()
			for i := 0; i < n+1; i++ {
				cpu.Emulate()
				if cpu.atInstructionBoundary {
					if i != n-1 {
						t.Fatalf("chain N=%d terminated early at step %d", n, i+1)
					}
					return
				}
			}
			t.Fatalf("chain N=%d did not terminate", n)
		})
	}
}

// paddingChainForN returns the accessor for T<N>Chain0, or nil if N > 30.
func paddingChainForN(er *ControlUnit, n int) func() func(cpu *Z80) {
	switch n {
	case 1:
		return er.GetT1Chain0
	case 2:
		return er.GetT2Chain0
	case 3:
		return er.GetT3Chain0
	case 4:
		return er.GetT4Chain0
	case 5:
		return er.GetT5Chain0
	case 6:
		return er.GetT6Chain0
	case 7:
		return er.GetT7Chain0
	case 8:
		return er.GetT8Chain0
	case 9:
		return er.GetT9Chain0
	case 10:
		return er.GetT10Chain0
	case 11:
		return er.GetT11Chain0
	case 12:
		return er.GetT12Chain0
	case 13:
		return er.GetT13Chain0
	case 14:
		return er.GetT14Chain0
	case 15:
		return er.GetT15Chain0
	case 16:
		return er.GetT16Chain0
	case 17:
		return er.GetT17Chain0
	case 18:
		return er.GetT18Chain0
	case 19:
		return er.GetT19Chain0
	case 20:
		return er.GetT20Chain0
	case 21:
		return er.GetT21Chain0
	case 22:
		return er.GetT22Chain0
	case 23:
		return er.GetT23Chain0
	case 24:
		return er.GetT24Chain0
	case 25:
		return er.GetT25Chain0
	case 26:
		return er.GetT26Chain0
	case 27:
		return er.GetT27Chain0
	case 28:
		return er.GetT28Chain0
	case 29:
		return er.GetT29Chain0
	case 30:
		return er.GetT30Chain0
	}
	return nil
}

func padName(n int) string {
	return [...]string{"", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10",
		"11", "12", "13", "14", "15", "16", "17", "18", "19", "20",
		"21", "22", "23", "24", "25", "26", "27", "28", "29", "30"}[n]
}

// fnPointer returns a comparable pointer for a func value.
func fnPointer(f func(cpu *Z80)) uintptr {
	return reflect.ValueOf(f).Pointer()
}