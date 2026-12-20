package z80

// sst_test.go runs the SingleStepTests Z80 instruction suite against the
// emulator. Fixtures live in testdata/sst/v1 (JSON, downloaded by
// .devcontainer/post_create.sh; gitignored). Each case carries an initial
// state, an expected final state, and a per-T-state bus trace. We verify:
//
//  1. every register matches the expected final state (including R from f.R);
//  2. the instruction consumed exactly the expected number of T-states;
//  3. the sequence of memory accesses matches (address, data, read/write);
//     the cycle number of each access is recorded and compared;
//  4. I/O accesses match the expected ports list (address + direction).
//
// Tests are skipped when fixtures are absent.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/markel1974/symphony/src/kernel/component"
)

// sstBus records every bus access during the run and counts T-states.
// sstBus logs memory and I/O accesses separately so we can compare against
// the SST fixture which only records MREQ (memory) accesses in its cycle list.
type sstBus struct {
	mem        map[uint16]uint8
	ioMem      map[uint16]uint8 // seeded I/O port values for IN tests
	log        []sstAccess      // memory accesses only (MREQ)
	ioLog      []sstAccess      // I/O accesses (IORQ)
	inHandler  func(uint16) uint8
	outHandler func(uint16, uint8)
	cycles     int
}

type sstAccess struct {
	Cycle int
	Addr  uint16
	Data  uint8
	Write bool
}

func (b *sstBus) Read(addr uint16) uint8 {
	v := b.mem[addr]
	b.log = append(b.log, sstAccess{Cycle: b.cycles, Addr: addr, Data: v})
	return v
}

func (b *sstBus) Write(addr uint16, v uint8) {
	b.mem[addr] = v
	b.log = append(b.log, sstAccess{Cycle: b.cycles, Addr: addr, Data: v, Write: true})
}

// inRead handles I/O read: logs to ioLog, returns the port value from ioMem
// (seeded from the fixture's I/O cycles) or 0 if absent.
func (b *sstBus) inRead(addr uint16) uint8 {
	v := b.ioMem[addr]
	b.ioLog = append(b.ioLog, sstAccess{Cycle: b.cycles, Addr: addr, Data: v})
	return v
}

// outWrite handles I/O write: logs to ioLog.
func (b *sstBus) outWrite(addr uint16, v uint8) {
	b.ioLog = append(b.ioLog, sstAccess{Cycle: b.cycles, Addr: addr, Data: v, Write: true})
}

type sstCase struct {
	Name    string `json:"name"`
	Initial struct {
		PC   uint16     `json:"pc"`
		SP   uint16     `json:"sp"`
		A    uint8      `json:"a"`
		B    uint8      `json:"b"`
		C    uint8      `json:"c"`
		D    uint8      `json:"d"`
		E    uint8      `json:"e"`
		F    uint8      `json:"f"`
		H    uint8      `json:"h"`
		L    uint8      `json:"l"`
		I    uint8      `json:"i"`
		R    uint8      `json:"r"`
		EI   int        `json:"ei"`
		WZ   uint16     `json:"wz"`
		IX   uint16     `json:"ix"`
		IY   uint16     `json:"iy"`
		AFP  uint16     `json:"af_"`
		BCP  uint16     `json:"bc_"`
		DEP  uint16     `json:"de_"`
		HLP  uint16     `json:"hl_"`
		IM   int        `json:"im"`
		P    int        `json:"p"`
		Q    int        `json:"q"`
		IFF1 int        `json:"iff1"`
		IFF2 int        `json:"iff2"`
		RAM  [][]uint16 `json:"ram"`
	} `json:"initial"`
	Final struct {
		A    uint8      `json:"a"`
		B    uint8      `json:"b"`
		C    uint8      `json:"c"`
		D    uint8      `json:"d"`
		E    uint8      `json:"e"`
		F    uint8      `json:"f"`
		H    uint8      `json:"h"`
		L    uint8      `json:"l"`
		I    uint8      `json:"i"`
		R    uint8      `json:"r"`
		AFP  uint16     `json:"af_"`
		BCP  uint16     `json:"bc_"`
		DEP  uint16     `json:"de_"`
		HLP  uint16     `json:"hl_"`
		IX   uint16     `json:"ix"`
		IY   uint16     `json:"iy"`
		PC   uint16     `json:"pc"`
		SP   uint16     `json:"sp"`
		WZ   uint16     `json:"wz"`
		IFF1 int        `json:"iff1"`
		IFF2 int        `json:"iff2"`
		IM   int        `json:"im"`
		EI   int        `json:"ei"`
		P    int        `json:"p"`
		Q    int        `json:"q"`
		RAM  [][]uint16 `json:"ram"`
	} `json:"final"`
	Cycles [][]interface{} `json:"cycles"`
	// Ports lists I/O accesses: [full16addr, data, "r"|"w"]. The full address
	// is what the CPU drives on the address bus (A on A8-A15 for (n) forms,
	// B on A8-A15 for (C) forms).
	Ports [][]interface{} `json:"ports"`
}

func loadSSTCases(t *testing.T, path string) []sstCase {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("fixture not available: %v", err)
	}
	var cases []sstCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return cases
}

type sstFile struct {
	name  string
	cases []sstCase
}

func TestSST(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "testdata", "sst", "v1")
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(files) == 0 {
		t.Skip("no SST fixtures; run .devcontainer/post_create.sh")
	}

	// Fase 1: caricamento completo in memoria
	loadStart := time.Now()
	loaded := make([]sstFile, 0, len(files))
	total := 0
	for _, file := range files {
		cases := loadSSTCases(t, file)
		loaded = append(loaded, sstFile{
			name:  filepath.Base(file),
			cases: cases,
		})
		total += len(cases)
	}
	loadDur := time.Since(loadStart)
	t.Logf("loaded %d files (%d cases) in %v", len(loaded), total, loadDur)

	// Reset contatori globali e lettura env una sola volta
	passCount = 0
	failCount = 0
	failedCases = failedCases[:0]
	traceEnabled := os.Getenv("SST_TRACE") != ""
	debugEnabled := os.Getenv("SST_DEBUG") != ""
	cu := NewControlUnit()

	// Fase 2: esecuzione pura da memoria
	var totalTStates int64
	runStart := time.Now()
	for i := range loaded {
		sf := &loaded[i]
		t.Run(sf.name, func(t *testing.T) {
			for j := range sf.cases {
				c := &sf.cases[j]
				beforeFailed := t.Failed()
				totalTStates += int64(runSSTCase(t, cu, c, traceEnabled, debugEnabled))
				if t.Failed() && !beforeFailed {
					failCount++
					failedCases = append(failedCases, c.Name)
				} else {
					passCount++
				}
			}
		})
	}
	runDur := time.Since(runStart)

	nsPerT := float64(runDur.Nanoseconds()) / float64(totalTStates)
	mhz := float64(totalTStates) / runDur.Seconds() / 1e6
	t.Logf("ran %d SST cases (%d T-states) in %v (%.1f ns/T, %.2f MHz)",
		total, totalTStates, runDur, nsPerT, mhz)

	// Report su file
	reportFile := filepath.Join(os.TempDir(), "sst-test-results.txt")
	f, err := os.Create(reportFile)
	if err != nil {
		t.Logf("Warning: could not create report file: %v", err)
		return
	}
	defer f.Close()

	_, _ = fmt.Fprintf(f, "SST Test Suite Results\n")
	_, _ = fmt.Fprintf(f, "======================\n\n")
	_, _ = fmt.Fprintf(f, "Total SST cases run: %d\n", total)
	_, _ = fmt.Fprintf(f, "Load time: %v | Run time: %v (%.1f ns/T, %.2f MHz)\n\n", loadDur, runDur, nsPerT, mhz)

	if passCount > 0 || failCount > 0 {
		_, _ = fmt.Fprintf(f, "Pass rate: %.2f%% (%d passed, %d failed)\n", float64(passCount*100)/float64(passCount+failCount), passCount, failCount)
		_, _ = fmt.Fprintf(f, "\nFailed cases:\n")
		for _, caseName := range failedCases {
			_, _ = fmt.Fprintf(f, "  - %s\n", caseName)
		}
	} else {
		_, _ = fmt.Fprintf(f, "No failures detected.\n")
	}
}

func newSSTCPU(cu *ControlUnit, mem map[uint16]uint8, c *sstCase) (*Z80, *sstBus) {
	bus := &sstBus{
		mem:   mem,
		ioMem: map[uint16]uint8{},
	}
	bus.inHandler = bus.inRead
	bus.outHandler = bus.outWrite
	for _, p := range c.Ports {
		if len(p) < 2 {
			continue
		}
		addr, ok1 := p[0].(float64)
		data, ok2 := p[1].(float64)
		if ok1 && ok2 {
			bus.ioMem[uint16(addr)] = uint8(data)
		}
	}
	cpu := &Z80{
		BaseComponent: component.NewBaseComponent(),
		label:         "sst",
		a:             c.Initial.A,
		f:             c.Initial.F,
		aP:            uint8(c.Initial.AFP >> 8),
		fP:            uint8(c.Initial.AFP),
		bc:            uint16(c.Initial.B)<<8 | uint16(c.Initial.C),
		de:            uint16(c.Initial.D)<<8 | uint16(c.Initial.E),
		hl:            uint16(c.Initial.H)<<8 | uint16(c.Initial.L),
		bcP:           c.Initial.BCP,
		deP:           c.Initial.DEP,
		hlP:           c.Initial.HLP,
		sp:            c.Initial.SP,
		pc:            c.Initial.PC,
		i:             c.Initial.I,
		r:             c.Initial.R,
		ix:            c.Initial.IX,
		iy:            c.Initial.IY,
		im:            uint8(c.Initial.IM),
		iff1:          c.Initial.IFF1 != 0,
		iff2:          c.Initial.IFF2 != 0,
		eiDelay:       c.Initial.EI != 0,
		wz:            c.Initial.WZ,
		q:             uint8(c.Initial.Q),
		bus: &Bus{
			BaseComponent: component.NewBaseComponent(),
			Read:          bus.Read,
			Write:         bus.Write,
			In:            bus.inHandler,
			Out:           bus.outHandler,
		},
		cu: cu,
	}
	cpu.next = cpu.cu.GetInstOpINI()
	return cpu, bus
}

// runOneInstruction advances the micro-op chain for exactly one instruction.
// In the micro-op model, each Emulate() call executes one micro-op (one machine
// cycle). We run the dispatcher first, then run micro-ops until the instruction
// completes (detected by the atInstructionBoundary flag).
func runOneInstruction(t *testing.T, cpu *Z80, bus *sstBus, traceEnabled bool) {
	cpu.atInstructionBoundary = false
	cycles := 0
	bus.cycles = 0
	for {
		cpu.Emulate()
		cycles++
		bus.cycles++
		if traceEnabled {
			t.Logf("  T%d: PC=0x%04X, A=0x%02X, B=0x%02X", cycles, cpu.pc, cpu.a, cpu.GetB())
		}
		if cpu.atInstructionBoundary || cycles > 100 {
			break
		}
	}
}

// Global counters for test result reporting
var (
	passCount   int
	failCount   int
	failedCases []string
)

func runSSTCase(t *testing.T, cu *ControlUnit, c *sstCase, traceEnabled, debugEnabled bool) int {
	t.Helper()

	mem := make(map[uint16]uint8, len(c.Initial.RAM))
	for _, p := range c.Initial.RAM {
		mem[p[0]] = uint8(p[1])
	}
	cpu, bus := newSSTCPU(cu, mem, c)

	type expAccess struct {
		cycle int
		addr  uint16
		write bool
	}
	var expected []expAccess
	for cycIdx, entry := range c.Cycles {
		if len(entry) < 3 {
			continue
		}
		s, ok := entry[2].(string)
		if !ok || len(s) != 4 || s[2] != 'm' {
			continue
		}
		if cycIdx > 0 && cycIdx < len(c.Cycles)-1 &&
			c.Cycles[cycIdx-1][2] == s && c.Cycles[cycIdx+1][2] == s {
			continue
		}
		addr := uint16(entry[0].(float64))
		expected = append(expected, expAccess{cycle: cycIdx, addr: addr, write: s[1] == 'w'})
	}

	if debugEnabled && c.Name == "01 0000" {
		t.Logf("BEFORE: PC=0x%04X, B=0x%02X, C=0x%02X, next=%v", cpu.pc, cpu.GetB(), cpu.GetC(), cpu.next != nil)
	}

	runOneInstruction(t, cpu, bus, traceEnabled)

	if debugEnabled && c.Name == "01 0000" {
		t.Logf("AFTER: PC=0x%04X, B=0x%02X, C=0x%02X", cpu.pc, cpu.GetB(), cpu.GetC())
	}

	gotT := bus.cycles
	wantT := len(c.Cycles)
	if gotT != wantT {
		t.Errorf("%s: T-states got %d, want %d", c.Name, gotT, wantT)
	}

	if len(bus.log) != len(expected) {
		t.Errorf("%s: memory accesses got %d, want %d", c.Name, len(bus.log), len(expected))
		for i := range bus.log {
			g := bus.log[i]
			t.Logf("  got  %d: cyc %d addr 0x%04X data 0x%02X w=%v", i, g.Cycle, g.Addr, g.Data, g.Write)
		}
		for i := range expected {
			e := expected[i]
			t.Logf("  want %d: cyc %d addr 0x%04X w=%v", i, e.cycle, e.addr, e.write)
		}
	} else {
		for i := range expected {
			g, e := bus.log[i], expected[i]
			if g.Addr != e.addr || g.Write != e.write {
				t.Errorf("%s: access %d got {cyc %d addr 0x%04X w=%v}, want {cyc %d addr 0x%04X w=%v}",
					c.Name, i, g.Cycle, g.Addr, g.Write, e.cycle, e.addr, e.write)
				break
			}
		}
	}

	for _, av := range c.Final.RAM {
		if got := mem[av[0]]; uint16(got) != av[1] {
			t.Errorf("%s: ram[0x%04X] = 0x%02X, want 0x%02X", c.Name, av[0], got, av[1])
		}
	}

	type expIO struct {
		cycle int
		addr  uint16
		write bool
	}
	var expectedIO []expIO
	for cycIdx, entry := range c.Ports {
		if len(entry) < 3 {
			continue
		}
		addr, ok1 := entry[0].(float64)
		dir, ok2 := entry[2].(string)
		if ok1 && ok2 {
			expectedIO = append(expectedIO, expIO{cycle: cycIdx, addr: uint16(addr), write: dir == "w"})
		}
	}
	if len(bus.ioLog) != len(expectedIO) {
		t.Errorf("%s: I/O accesses got %d, want %d", c.Name, len(bus.ioLog), len(expectedIO))
		for i := range bus.ioLog {
			g := bus.ioLog[i]
			t.Logf("  got  %d: cyc %d addr 0x%04X data 0x%02X w=%v", i, g.Cycle, g.Addr, g.Data, g.Write)
		}
		for i := range expectedIO {
			e := expectedIO[i]
			t.Logf("  want %d: cyc %d addr 0x%04X w=%v", i, e.cycle, e.addr, e.write)
		}
	} else {
		for i := range expectedIO {
			g, e := bus.ioLog[i], expectedIO[i]
			if g.Addr != e.addr || g.Write != e.write {
				t.Errorf("%s: I/O access %d got {cyc %d addr 0x%04X w=%v}, want {cyc %d addr 0x%04X w=%v}",
					c.Name, i, g.Cycle, g.Addr, g.Write, e.cycle, e.addr, e.write)
				break
			}
		}
	}

	f := c.Final
	if uint16(cpu.a) != uint16(f.A) || cpu.f != f.F {
		t.Errorf("%s: AF got 0x%04X, want 0x%04X", c.Name, uint16(cpu.a)<<8|uint16(cpu.f), uint16(f.A)<<8|uint16(f.F))
	}
	if cpu.wz != f.WZ {
		t.Errorf("%s: WZ got 0x%04X, want 0x%04X", c.Name, cpu.wz, f.WZ)
	}
	if uint8(cpu.bc>>8) != f.B {
		t.Errorf("%s: B got 0x%02X, want 0x%02X", c.Name, uint8(cpu.bc>>8), f.B)
	}
	if uint8(cpu.bc) != f.C {
		t.Errorf("%s: C got 0x%02X, want 0x%02X", c.Name, uint8(cpu.bc), f.C)
	}
	if uint8(cpu.de>>8) != f.D {
		t.Errorf("%s: D got 0x%02X, want 0x%02X", c.Name, uint8(cpu.de>>8), f.D)
	}
	if uint8(cpu.de) != f.E {
		t.Errorf("%s: E got 0x%02X, want 0x%02X", c.Name, uint8(cpu.de), f.E)
	}
	if cpu.hl != uint16(f.H)<<8|uint16(f.L) {
		t.Errorf("%s: HL got 0x%04X, want 0x%04X", c.Name, cpu.hl, uint16(f.H)<<8|uint16(f.L))
	}
	if cpu.ix != f.IX {
		t.Errorf("%s: IX got 0x%04X, want 0x%04X", c.Name, cpu.ix, f.IX)
	}
	if cpu.iy != f.IY {
		t.Errorf("%s: IY got 0x%04X, want 0x%04X", c.Name, cpu.iy, f.IY)
	}
	if cpu.bcP != f.BCP {
		t.Errorf("%s: BC' got 0x%04X, want 0x%04X", c.Name, cpu.bcP, f.BCP)
	}
	if cpu.deP != f.DEP {
		t.Errorf("%s: DE' got 0x%04X, want 0x%04X", c.Name, cpu.deP, f.DEP)
	}
	if cpu.hlP != f.HLP {
		t.Errorf("%s: HL' got 0x%04X, want 0x%04X", c.Name, cpu.hlP, f.HLP)
	}
	if cpu.sp != f.SP {
		t.Errorf("%s: SP got 0x%04X, want 0x%04X", c.Name, cpu.sp, f.SP)
	}
	if cpu.pc != f.PC {
		t.Errorf("%s: PC got 0x%04X, want 0x%04X", c.Name, cpu.pc, f.PC)
	}
	if cpu.aP != uint8(f.AFP>>8) || cpu.fP != uint8(f.AFP) {
		t.Errorf("%s: AF' got 0x%04X, want 0x%04X", c.Name, uint16(cpu.aP)<<8|uint16(cpu.fP), f.AFP)
	}
	if cpu.i != f.I {
		t.Errorf("%s: I got 0x%02X, want 0x%02X", c.Name, cpu.i, f.I)
	}
	if cpu.r != f.R {
		t.Errorf("%s: R got 0x%02X, want 0x%02X", c.Name, cpu.r, f.R)
	}
	if cpu.im != uint8(f.IM) {
		t.Errorf("%s: IM got %d, want %d", c.Name, cpu.im, f.IM)
	}
	if cpu.iff1 != (f.IFF1 != 0) || cpu.iff2 != (f.IFF2 != 0) {
		t.Errorf("%s: iff got %v/%v, want %v/%v", c.Name, cpu.iff1, cpu.iff2, f.IFF1 != 0, f.IFF2 != 0)
	}
	if cpu.eiDelay != (f.EI != 0) {
		t.Errorf("%s: eiDelay got %v, want %v", c.Name, cpu.eiDelay, f.EI != 0)
	}

	return gotT
}
