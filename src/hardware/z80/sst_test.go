package z80

// sst_test.go runs the SingleStepTests Z80 instruction suite against the
// emulator. Fixtures live in testdata/sst/v1 (JSON, downloaded by
// .devcontainer/post_create.sh; gitignored). A pre-compiled gob cache
// (sst_cache.gob) is built on first run and reused on subsequent runs.

import (
	"bufio"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/markel1974/symphony/src/kernel/component"
)

type sstAccess struct {
	Cycle int
	Addr  uint16
	Data  uint8
	Write bool
}

type sstExpAccess struct {
	Cycle int
	Addr  uint16
	Write bool
}

type sstIOSeed struct {
	Addr uint16
	Data uint8
}

// sstBus records every bus access during the run and counts T-states.
// Reuses fixed 64KB arrays and resets only touched addresses between cases.
type sstBus struct {
	mem      [65536]uint8
	ioMem    [65536]uint8
	dirtyMem []uint16
	dirtyIO  []uint16
	log      []sstAccess // memory accesses only (MREQ)
	ioLog    []sstAccess // I/O accesses (IORQ)
	cycles   int
}

func (b *sstBus) Read(addr uint16) uint8 {
	v := b.mem[addr]
	b.log = append(b.log, sstAccess{Cycle: b.cycles, Addr: addr, Data: v})
	return v
}

func (b *sstBus) Write(addr uint16, v uint8) {
	b.mem[addr] = v
	b.dirtyMem = append(b.dirtyMem, addr)
	b.log = append(b.log, sstAccess{Cycle: b.cycles, Addr: addr, Data: v, Write: true})
}

func (b *sstBus) inRead(addr uint16) uint8 {
	v := b.ioMem[addr]
	b.ioLog = append(b.ioLog, sstAccess{Cycle: b.cycles, Addr: addr, Data: v})
	return v
}

func (b *sstBus) outWrite(addr uint16, v uint8) {
	b.ioLog = append(b.ioLog, sstAccess{Cycle: b.cycles, Addr: addr, Data: v, Write: true})
}

func (b *sstBus) reset(c *sstCase) {
	for _, addr := range b.dirtyMem {
		b.mem[addr] = 0
	}
	b.dirtyMem = b.dirtyMem[:0]

	for _, addr := range b.dirtyIO {
		b.ioMem[addr] = 0
	}
	b.dirtyIO = b.dirtyIO[:0]

	b.log = b.log[:0]
	b.ioLog = b.ioLog[:0]
	b.cycles = 0

	for _, p := range c.Initial.RAM {
		b.mem[p[0]] = uint8(p[1])
		b.dirtyMem = append(b.dirtyMem, p[0])
	}
	for _, s := range c.IOSeeds {
		b.ioMem[s.Addr] = s.Data
		b.dirtyIO = append(b.dirtyIO, s.Addr)
	}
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
	Ports  [][]interface{} `json:"ports"`

	// Pre-compiled fields persisted in sst_cache.gob (Cycles/Ports are cleared before encode).
	WantT      int
	Expected   []sstExpAccess
	ExpectedIO []sstExpAccess
	IOSeeds    []sstIOSeed
}

type sstFile struct {
	Name  string
	Cases []sstCase
}

// Global counters for test result reporting
var (
	passCount   int
	failCount   int
	failedCases []string
)

func loadSSTCases(t *testing.T, path string) []sstCase {
	fmt.Println("Loading SST cases from", path)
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

func compileSSTCase(c *sstCase) {
	c.WantT = len(c.Cycles)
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
		c.Expected = append(c.Expected, sstExpAccess{
			Cycle: cycIdx,
			Addr:  uint16(entry[0].(float64)),
			Write: s[1] == 'w',
		})
	}
	for cycIdx, entry := range c.Ports {
		if len(entry) >= 2 {
			addr, ok1 := entry[0].(float64)
			data, ok2 := entry[1].(float64)
			if ok1 && ok2 {
				c.IOSeeds = append(c.IOSeeds, sstIOSeed{Addr: uint16(addr), Data: uint8(data)})
			}
		}
		if len(entry) >= 3 {
			addr, ok1 := entry[0].(float64)
			dir, ok2 := entry[2].(string)
			if ok1 && ok2 {
				c.ExpectedIO = append(c.ExpectedIO, sstExpAccess{
					Cycle: cycIdx,
					Addr:  uint16(addr),
					Write: dir == "w",
				})
			}
		}
	}
	c.Cycles = nil
	c.Ports = nil
}

func loadOrBuildSSTCache(t *testing.T, dir string, files []string) ([]sstFile, int, bool) {
	t.Helper()
	cachePath := filepath.Join(dir, "sst_cache.gob")

	if f, err := os.Open(cachePath); err == nil {
		defer f.Close()
		var loaded []sstFile
		if err := gob.NewDecoder(bufio.NewReaderSize(f, 1<<20)).Decode(&loaded); err == nil {
			total := 0
			for i := range loaded {
				total += len(loaded[i].Cases)
			}
			return loaded, total, true
		}
	}

	loaded := make([]sstFile, 0, len(files))
	total := 0
	for _, file := range files {
		cases := loadSSTCases(t, file)
		for i := range cases {
			compileSSTCase(&cases[i])
		}
		loaded = append(loaded, sstFile{
			Name:  filepath.Base(file),
			Cases: cases,
		})
		total += len(cases)
	}

	tmp := cachePath + ".tmp"
	if f, err := os.Create(tmp); err == nil {
		bw := bufio.NewWriterSize(f, 1<<20)
		if err := gob.NewEncoder(bw).Encode(loaded); err == nil && bw.Flush() == nil {
			_ = f.Close()
			_ = os.Rename(tmp, cachePath)
		} else {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}

	return loaded, total, false
}

func newSSTHarness(cu *ControlUnit) (*Z80, *sstBus) {
	bus := &sstBus{
		dirtyMem: make([]uint16, 0, 32),
		dirtyIO:  make([]uint16, 0, 8),
		log:      make([]sstAccess, 0, 16),
		ioLog:    make([]sstAccess, 0, 8),
	}
	cpu := &Z80{
		BaseComponent: component.NewBaseComponent(),
		label:         "sst",
		bus: &Bus{
			BaseComponent: component.NewBaseComponent(),
			Read:          bus.Read,
			Write:         bus.Write,
			In:            bus.inRead,
			Out:           bus.outWrite,
		},
		cu: cu,
	}
	return cpu, bus
}

func resetSSTCPU(cpu *Z80, c *sstCase) {
	cpu.Reset()

	cpu.label = "sst"
	cpu.a = c.Initial.A
	cpu.f = c.Initial.F
	cpu.aP = uint8(c.Initial.AFP >> 8)
	cpu.fP = uint8(c.Initial.AFP)
	cpu.bc = uint16(c.Initial.B)<<8 | uint16(c.Initial.C)
	cpu.de = uint16(c.Initial.D)<<8 | uint16(c.Initial.E)
	cpu.hl = uint16(c.Initial.H)<<8 | uint16(c.Initial.L)
	cpu.bcP = c.Initial.BCP
	cpu.deP = c.Initial.DEP
	cpu.hlP = c.Initial.HLP
	cpu.sp = c.Initial.SP
	cpu.pc = c.Initial.PC
	cpu.i = c.Initial.I
	cpu.r = c.Initial.R
	cpu.ix = c.Initial.IX
	cpu.iy = c.Initial.IY
	cpu.im = uint8(c.Initial.IM)
	cpu.iff1 = c.Initial.IFF1 != 0
	cpu.iff2 = c.Initial.IFF2 != 0
	cpu.eiDelay = c.Initial.EI != 0
	cpu.wz = c.Initial.WZ
	cpu.q = uint8(c.Initial.Q)

	/*
		base := cpu.BaseComponent
		bus := cpu.bus
		cu := cpu.cu
		*cpu = Z80{
			BaseComponent: base,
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
			bus:           bus,
			cu:            cu,
			next:          cu.GetInstOpINI(),
		}
	*/
}

func TestSST(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "testdata", "sst", "v1")
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(files) == 0 {
		t.Skip("no SST fixtures; run .devcontainer/post_create.sh")
	}

	// Phase 1: load from gob cache or build from JSON
	loadStart := time.Now()
	loaded, total, fromCache := loadOrBuildSSTCache(t, dir, files)
	loadDur := time.Since(loadStart)
	t.Logf("loaded %d files (%d cases, gobCache=%v) in %v", len(loaded), total, fromCache, loadDur)

	passCount = 0
	failCount = 0
	failedCases = failedCases[:0]
	traceEnabled := os.Getenv("SST_TRACE") != ""
	debugEnabled := os.Getenv("SST_DEBUG") != ""

	cu := NewControlUnit()
	cpu, bus := newSSTHarness(cu)

	// Phase 2: pure in-memory single-thread execution
	var totalTStates int64
	runStart := time.Now()
	for i := range loaded {
		sf := &loaded[i]
		t.Run(sf.Name, func(t *testing.T) {
			for j := range sf.Cases {
				c := &sf.Cases[j]
				beforeFailed := t.Failed()
				totalTStates += int64(runSSTCase(t, cpu, bus, c, traceEnabled, debugEnabled))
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

	// Write summary report to test output file
	reportFile := filepath.Join(os.TempDir(), "sst-test-results.txt")
	f, err := os.Create(reportFile)
	if err != nil {
		t.Logf("Warning: could not create report file: %v", err)
		return
	}
	defer f.Close()

	_, _ = fmt.Fprintf(f, "SST Test Suite Results\n")
	_, _ = fmt.Fprintf(f, "======================\n\n")
	_, _ = fmt.Fprintf(f, "Total SST cases run: %d (gobCache=%v)\n", total, fromCache)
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

// runOneInstruction advances the micro-op chain for exactly one instruction.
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

func runSSTCase(t *testing.T, cpu *Z80, bus *sstBus, c *sstCase, traceEnabled, debugEnabled bool) int {
	t.Helper()

	bus.reset(c)
	resetSSTCPU(cpu, c)

	if debugEnabled && c.Name == "01 0000" {
		t.Logf("BEFORE: PC=0x%04X, B=0x%02X, C=0x%02X, next=%v", cpu.pc, cpu.GetB(), cpu.GetC(), cpu.next != nil)
	}

	runOneInstruction(t, cpu, bus, traceEnabled)

	if debugEnabled && c.Name == "01 0000" {
		t.Logf("AFTER: PC=0x%04X, B=0x%02X, C=0x%02X", cpu.pc, cpu.GetB(), cpu.GetC())
	}

	gotT := bus.cycles
	if gotT != c.WantT {
		t.Errorf("%s: T-states got %d, want %d", c.Name, gotT, c.WantT)
	}

	if len(bus.log) != len(c.Expected) {
		t.Errorf("%s: memory accesses got %d, want %d", c.Name, len(bus.log), len(c.Expected))
		for i := range bus.log {
			g := bus.log[i]
			t.Logf("  got  %d: cyc %d addr 0x%04X data 0x%02X w=%v", i, g.Cycle, g.Addr, g.Data, g.Write)
		}
		for i := range c.Expected {
			e := c.Expected[i]
			t.Logf("  want %d: cyc %d addr 0x%04X w=%v", i, e.Cycle, e.Addr, e.Write)
		}
	} else {
		for i := range c.Expected {
			g, e := bus.log[i], c.Expected[i]
			if g.Addr != e.Addr || g.Write != e.Write {
				t.Errorf("%s: access %d got {cyc %d addr 0x%04X w=%v}, want {cyc %d addr 0x%04X w=%v}",
					c.Name, i, g.Cycle, g.Addr, g.Write, e.Cycle, e.Addr, e.Write)
				break
			}
		}
	}

	for _, av := range c.Final.RAM {
		if got := bus.mem[av[0]]; uint16(got) != av[1] {
			t.Errorf("%s: ram[0x%04X] = 0x%02X, want 0x%02X", c.Name, av[0], got, av[1])
		}
	}

	if len(bus.ioLog) != len(c.ExpectedIO) {
		t.Errorf("%s: I/O accesses got %d, want %d", c.Name, len(bus.ioLog), len(c.ExpectedIO))
		for i := range bus.ioLog {
			g := bus.ioLog[i]
			t.Logf("  got  %d: cyc %d addr 0x%04X data 0x%02X w=%v", i, g.Cycle, g.Addr, g.Data, g.Write)
		}
		for i := range c.ExpectedIO {
			e := c.ExpectedIO[i]
			t.Logf("  want %d: cyc %d addr 0x%04X w=%v", i, e.Cycle, e.Addr, e.Write)
		}
	} else {
		for i := range c.ExpectedIO {
			g, e := bus.ioLog[i], c.ExpectedIO[i]
			if g.Addr != e.Addr || g.Write != e.Write {
				t.Errorf("%s: I/O access %d got {cyc %d addr 0x%04X w=%v}, want {cyc %d addr 0x%04X w=%v}",
					c.Name, i, g.Cycle, g.Addr, g.Write, e.Cycle, e.Addr, e.Write)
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
