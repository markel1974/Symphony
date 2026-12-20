package z80

import (
	"testing"

	"github.com/markel1974/symphony/src/kernel/component"
)

type blockTraceEvent struct {
	cycle int
	addr  uint16
	data  uint8
	write bool
	io    bool
}

func newBlockTraceCPU() (*Z80, map[uint16]uint8, map[uint16]uint8, *[]blockTraceEvent, *int) {
	cu := NewControlUnit()
	mem := map[uint16]uint8{}
	ports := map[uint16]uint8{}
	var events []blockTraceEvent
	cycle := 0

	cpu := &Z80{
		BaseComponent: component.NewBaseComponent(),
		label:         "block-test",
		bus: &Bus{
			BaseComponent: component.NewBaseComponent(),
			Read: func(addr uint16) uint8 {
				v := mem[addr]
				events = append(events, blockTraceEvent{cycle: cycle, addr: addr, data: v})
				return v
			},
			Write: func(addr uint16, v uint8) {
				mem[addr] = v
				events = append(events, blockTraceEvent{cycle: cycle, addr: addr, data: v, write: true})
			},
			In: func(addr uint16) uint8 {
				v := ports[addr]
				events = append(events, blockTraceEvent{cycle: cycle, addr: addr, data: v, io: true})
				return v
			},
			Out: func(addr uint16, v uint8) {
				ports[addr] = v
				events = append(events, blockTraceEvent{cycle: cycle, addr: addr, data: v, write: true, io: true})
			},
		},
		cu: cu,
	}
	cpu.next = cu.GetInstOpINI()
	return cpu, mem, ports, &events, &cycle
}

func stepOneBlockInst(t *testing.T, cpu *Z80, cycle *int) int {
	t.Helper()
	cpu.atInstructionBoundary = false
	start := *cycle
	for i := 0; i < 64; i++ {
		cpu.Emulate()
		*cycle++
		if cpu.atInstructionBoundary {
			return *cycle - start
		}
	}
	t.Fatal("instruction did not reach boundary within 64 T-states")
	return 0
}

func TestBlockOpsCyclePlacementAndTiming(t *testing.T) {
	t.Run("LDI_16T_and_bus_cycles", func(t *testing.T) {
		cpu, mem, _, events, cycle := newBlockTraceCPU()
		cpu.pc = 0x1000
		cpu.hl = 0x2000
		cpu.de = 0x3000
		cpu.bc = 0x0002
		mem[0x1000] = 0xED
		mem[0x1001] = 0xA0 // LDI
		mem[0x2000] = 0x5A

		gotT := stepOneBlockInst(t, cpu, cycle)
		if gotT != 16 {
			t.Fatalf("LDI T-states = %d, want 16", gotT)
		}
		if len(*events) != 4 {
			t.Fatalf("LDI bus events = %d, want 4", len(*events))
		}
		// Fetch ED/A0 at cyc 0, MR (HL) at cyc 9, MW (DE) at cyc 12.
		if (*events)[2].cycle != 9 || (*events)[2].addr != 0x2000 || (*events)[2].write {
			t.Errorf("LDI read event = %+v, want cyc=9 addr=0x2000 read", (*events)[2])
		}
		if (*events)[3].cycle != 12 || (*events)[3].addr != 0x3000 || !(*events)[3].write || (*events)[3].data != 0x5A {
			t.Errorf("LDI write event = %+v, want cyc=12 addr=0x3000 write 0x5A", (*events)[3])
		}
	})

	t.Run("CPI_16T_and_bus_cycles", func(t *testing.T) {
		cpu, mem, _, events, cycle := newBlockTraceCPU()
		cpu.pc = 0x1000
		cpu.a = 0x42
		cpu.hl = 0x2000
		cpu.bc = 0x0003
		mem[0x1000] = 0xED
		mem[0x1001] = 0xA1 // CPI
		mem[0x2000] = 0x42

		gotT := stepOneBlockInst(t, cpu, cycle)
		if gotT != 16 {
			t.Fatalf("CPI T-states = %d, want 16", gotT)
		}
		if len(*events) != 3 || (*events)[2].cycle != 9 || (*events)[2].addr != 0x2000 {
			t.Errorf("CPI events = %+v, want 3 events with read at cyc 9", *events)
		}
		if !cpu.GetFlag(FLAG_Z) || !cpu.GetFlag(FLAG_P) {
			t.Errorf("CPI flags Z=%v P=%v, want true/true", cpu.GetFlag(FLAG_Z), cpu.GetFlag(FLAG_P))
		}
	})

	t.Run("INI_16T_and_bus_cycles", func(t *testing.T) {
		cpu, mem, ports, events, cycle := newBlockTraceCPU()
		cpu.pc = 0x1000
		cpu.hl = 0x2000
		cpu.bc = 0x02FE // B=2, C=0xFE
		mem[0x1000] = 0xED
		mem[0x1001] = 0xA2 // INI
		ports[0x02FE] = 0x99

		gotT := stepOneBlockInst(t, cpu, cycle)
		if gotT != 16 {
			t.Fatalf("INI T-states = %d, want 16", gotT)
		}
		if len(*events) != 4 {
			t.Fatalf("INI bus events = %d, want 4", len(*events))
		}
		// IORQ read port (orig BC) at cyc 11, MREQ write (HL) at cyc 14.
		if (*events)[2].cycle != 11 || !(*events)[2].io || (*events)[2].addr != 0x02FE {
			t.Errorf("INI I/O read = %+v, want cyc=11 io addr=0x02FE", (*events)[2])
		}
		if (*events)[3].cycle != 14 || (*events)[3].io || !(*events)[3].write || (*events)[3].addr != 0x2000 || (*events)[3].data != 0x99 {
			t.Errorf("INI mem write = %+v, want cyc=14 mem write addr=0x2000 data=0x99", (*events)[3])
		}
	})

	t.Run("OUTI_16T_and_bus_cycles", func(t *testing.T) {
		cpu, mem, _, events, cycle := newBlockTraceCPU()
		cpu.pc = 0x1000
		cpu.hl = 0x2000
		cpu.bc = 0x02FE // B=2 -> decremented to 1 before port output (0x01FE)
		mem[0x1000] = 0xED
		mem[0x1001] = 0xA3 // OUTI
		mem[0x2000] = 0x77

		gotT := stepOneBlockInst(t, cpu, cycle)
		if gotT != 16 {
			t.Fatalf("OUTI T-states = %d, want 16", gotT)
		}
		if len(*events) != 4 {
			t.Fatalf("OUTI bus events = %d, want 4", len(*events))
		}
		// MREQ read (HL) at cyc 10, IORQ write port (new BC = 0x01FE) at cyc 14.
		if (*events)[2].cycle != 10 || (*events)[2].io || (*events)[2].addr != 0x2000 {
			t.Errorf("OUTI mem read = %+v, want cyc=10 mem read addr=0x2000", (*events)[2])
		}
		if (*events)[3].cycle != 14 || !(*events)[3].io || !(*events)[3].write || (*events)[3].addr != 0x01FE || (*events)[3].data != 0x77 {
			t.Errorf("OUTI I/O write = %+v, want cyc=14 io write addr=0x01FE data=0x77", (*events)[3])
		}
	})
}

func TestBlockRepeatMultiIterationAndInterruptibility(t *testing.T) {
	cpu, mem, _, _, cycle := newBlockTraceCPU()
	cpu.pc = 0x1000
	cpu.hl = 0x2000
	cpu.de = 0x3000
	cpu.bc = 0x0003
	mem[0x1000] = 0xED
	mem[0x1001] = 0xB0 // LDIR
	mem[0x2000] = 0x11
	mem[0x2001] = 0x22
	mem[0x2002] = 0x33

	// Iteration 1: BC 3->2, repeats (21T, PC stays 0x1000).
	if got := stepOneBlockInst(t, cpu, cycle); got != 21 || cpu.pc != 0x1000 {
		t.Fatalf("iter 1: T=%d PC=0x%04X, want 21 / 0x1000", got, cpu.pc)
	}
	// Iteration 2: BC 2->1, repeats (21T, PC stays 0x1000).
	if got := stepOneBlockInst(t, cpu, cycle); got != 21 || cpu.pc != 0x1000 {
		t.Fatalf("iter 2: T=%d PC=0x%04X, want 21 / 0x1000", got, cpu.pc)
	}
	// Iteration 3: BC 1->0, terminates (16T, PC advances to 0x1002).
	if got := stepOneBlockInst(t, cpu, cycle); got != 16 || cpu.pc != 0x1002 {
		t.Fatalf("iter 3: T=%d PC=0x%04X, want 16 / 0x1002", got, cpu.pc)
	}
	if mem[0x3000] != 0x11 || mem[0x3001] != 0x22 || mem[0x3002] != 0x33 {
		t.Fatalf("copied bytes = [%02X %02X %02X], want [11 22 33]", mem[0x3000], mem[0x3001], mem[0x3002])
	}
}

func TestBlockOpsIgnoreIndexPrefix(t *testing.T) {
	cpu, mem, _, _, cycle := newBlockTraceCPU()
	cpu.pc = 0x1000
	cpu.hl = 0x2000
	cpu.de = 0x3000
	cpu.ix = 0x4000
	cpu.bc = 0x0001
	mem[0x1000] = 0xDD // IX prefix must be ignored by ED A0 (LDI)
	mem[0x1001] = 0xED
	mem[0x1002] = 0xA0
	mem[0x2000] = 0xAB
	mem[0x4000] = 0xEE

	_ = stepOneBlockInst(t, cpu, cycle)
	if mem[0x3000] != 0xAB {
		t.Fatalf("DD ED A0 copied 0x%02X, want 0xAB from (HL)", mem[0x3000])
	}
}
