package mos6510_rev1

// sst_test.go runs the SingleStepTests 6502 instruction suite
// (https://github.com/SingleStepTests/65x02, directory 6502/v1: NMOS 6502,
// documented and undocumented opcodes, 10 000 cases per opcode) against the
// emulator, cycle by cycle.
//
// Fixtures live in testdata/sst/6502/v1 (JSON, ~1 GB, downloaded by
// .devcontainer/post_create.sh; gitignored). A pre-compiled gob cache per file
// (testdata/sst/6502/v1/cache/xx.gob) is built on first run and reused.
//
// For each case the CPU is loaded with the initial state, one instruction is
// executed (Emulate until the state machine is back at InstOpINI) and the
// result is checked in three independent categories:
//   - state:  A, X, Y, S, PC, P (bits 4-5 ignored: B and the unused bit are not
//     stored in the 6502 status register) and the final RAM;
//   - cycles: number of Emulate calls == number of cycles in the fixture;
//   - bus:    exactly one bus access per cycle, with the expected address, data
//     and direction (dummy reads/writes included).
//
// Environment:
//   - SST_OPS=a9,b1,...   run only the listed opcodes;
//   - SST_NOBUS=1         do not check the per-cycle bus trace;
//   - SST_VERBOSE=1       log the first failing case of every opcode in detail.
//
// The JAM opcodes are skipped: InstOpJAM terminates the process (os.Exit).
// A summary is written to $TMPDIR/sst-6502-results.txt.

import (
	"bufio"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// sst6502JamOps halt the real CPU; the emulator exits the process on them.
var sst6502JamOps = map[string]bool{
	"02": true, "12": true, "22": true, "32": true, "42": true, "52": true,
	"62": true, "72": true, "92": true, "b2": true, "d2": true, "f2": true,
}

type sst6502State struct {
	PC  uint16      `json:"pc"`
	S   uint8       `json:"s"`
	A   uint8       `json:"a"`
	X   uint8       `json:"x"`
	Y   uint8       `json:"y"`
	P   uint8       `json:"p"`
	RAM [][2]uint16 `json:"ram"`
}

type sst6502Cycle struct {
	Addr  uint16
	Data  uint8
	Write bool
}

type sst6502JSONCase struct {
	Name    string          `json:"name"`
	Initial sst6502State    `json:"initial"`
	Final   sst6502State    `json:"final"`
	Cycles  [][]interface{} `json:"cycles"`
}

// sst6502Case is the compiled form stored in the gob cache.
type sst6502Case struct {
	Name    string
	Initial sst6502State
	Final   sst6502State
	Cycles  []sst6502Cycle
}

// sst6502Bus is a flat 64 KB RAM that logs every access with its cycle index.
type sst6502Bus struct {
	mem   [65536]uint8
	dirty []uint16
	log   []sst6502Access
	cycle int
}

type sst6502Access struct {
	Cycle int
	sst6502Cycle
}

func (b *sst6502Bus) Read(addr uint16) uint8 {
	v := b.mem[addr]
	b.log = append(b.log, sst6502Access{Cycle: b.cycle, sst6502Cycle: sst6502Cycle{Addr: addr, Data: v}})
	return v
}

func (b *sst6502Bus) Write(addr uint16, v uint8) {
	b.mem[addr] = v
	b.dirty = append(b.dirty, addr)
	b.log = append(b.log, sst6502Access{Cycle: b.cycle, sst6502Cycle: sst6502Cycle{Addr: addr, Data: v, Write: true}})
}

func (b *sst6502Bus) load(ram [][2]uint16) {
	for _, a := range b.dirty {
		b.mem[a] = 0
	}
	b.dirty = b.dirty[:0]
	for _, p := range ram {
		b.mem[p[0]] = uint8(p[1])
		b.dirty = append(b.dirty, p[0])
	}
	b.log = b.log[:0]
	b.cycle = 0
}

func compileSST6502(in []sst6502JSONCase) ([]sst6502Case, error) {
	out := make([]sst6502Case, len(in))
	for i := range in {
		c := &in[i]
		o := &out[i]
		o.Name, o.Initial, o.Final = c.Name, c.Initial, c.Final
		o.Cycles = make([]sst6502Cycle, len(c.Cycles))
		for j, e := range c.Cycles {
			if len(e) != 3 {
				return nil, fmt.Errorf("%s: cycle %d malformed", c.Name, j)
			}
			addr, ok1 := e[0].(float64)
			data, ok2 := e[1].(float64)
			dir, ok3 := e[2].(string)
			if !ok1 || !ok2 || !ok3 {
				return nil, fmt.Errorf("%s: cycle %d malformed", c.Name, j)
			}
			o.Cycles[j] = sst6502Cycle{Addr: uint16(addr), Data: uint8(data), Write: dir == "write"}
		}
	}
	return out, nil
}

// loadSST6502 returns the compiled cases of one fixture, from the gob cache
// when present, otherwise parsing the JSON and writing the cache.
func loadSST6502(jsonPath string) ([]sst6502Case, bool, error) {
	dir, base := filepath.Split(jsonPath)
	cachePath := filepath.Join(dir, "cache", strings.TrimSuffix(base, ".json")+".gob")
	if f, err := os.Open(cachePath); err == nil {
		var cases []sst6502Case
		err = gob.NewDecoder(bufio.NewReaderSize(f, 1<<20)).Decode(&cases)
		_ = f.Close()
		if err == nil {
			return cases, true, nil
		}
	}
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, false, err
	}
	var raw []sst6502JSONCase
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, false, fmt.Errorf("parse %s: %w", jsonPath, err)
	}
	cases, err := compileSST6502(raw)
	if err != nil {
		return nil, false, err
	}
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err == nil {
		tmp := cachePath + ".tmp"
		if f, err := os.Create(tmp); err == nil {
			bw := bufio.NewWriterSize(f, 1<<20)
			if gob.NewEncoder(bw).Encode(cases) == nil && bw.Flush() == nil && f.Close() == nil {
				_ = os.Rename(tmp, cachePath)
			} else {
				_ = f.Close()
				_ = os.Remove(tmp)
			}
		}
	}
	return cases, false, nil
}

// sst6502Result aggregates the outcome of one opcode file.
type sst6502Result struct {
	op        string
	total     int
	pass      int
	failState int
	failCyc   int
	failBus   int
	cycles    int64
	first     string // first failing case, detailed
	skipped   string
}

// sst6502Harness is one CPU wired to a logging bus.
type sst6502Harness struct {
	cpu    *CPU
	bus    *sst6502Bus
	iniPtr uintptr
}

func newSST6502Harness(t *testing.T) *sst6502Harness {
	bus := &sst6502Bus{dirty: make([]uint16, 0, 32), log: make([]sst6502Access, 0, 16)}
	cpu := NewCPU(nil, nil, "SST", 0)
	if err := cpu.Setup(); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if err := cpu.Bind(nil, &mockQuartz{}, bus); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	return &sst6502Harness{cpu: cpu, bus: bus, iniPtr: reflect.ValueOf(cpu.instOpINI).Pointer()}
}

const sst6502MaxCycles = 16

// run executes one case and reports the failing categories (empty = pass).
func (h *sst6502Harness) run(c *sst6502Case, checkBus bool) (gotCycles int, fails []string, detail string) {
	cpu, bus := h.cpu, h.bus
	cpu.Reset()
	bus.load(c.Initial.RAM)

	in := c.Initial
	cpu.pc, cpu.sp, cpu.a, cpu.x, cpu.y = in.PC, in.S, in.A, in.X, in.Y
	cpu.popFlags(in.P)
	cpu.next = cpu.instOpINI
	cpu.savedNext = nil
	cpu.opFlags = 0

	for gotCycles < sst6502MaxCycles {
		cpu.Emulate()
		gotCycles++
		bus.cycle++
		if reflect.ValueOf(cpu.next).Pointer() == h.iniPtr {
			break
		}
	}

	var sb strings.Builder
	f := c.Final
	p := cpu.pushFlags(false)
	stateOK := cpu.a == f.A && cpu.x == f.X && cpu.y == f.Y && cpu.sp == f.S && cpu.pc == f.PC && p|0x30 == f.P|0x30
	if !stateOK {
		fmt.Fprintf(&sb, "  regs got  PC=%04X S=%02X A=%02X X=%02X Y=%02X P=%02X\n", cpu.pc, cpu.sp, cpu.a, cpu.x, cpu.y, p|0x30)
		fmt.Fprintf(&sb, "  regs want PC=%04X S=%02X A=%02X X=%02X Y=%02X P=%02X\n", f.PC, f.S, f.A, f.X, f.Y, f.P|0x30)
	}
	for _, r := range f.RAM {
		if got := bus.mem[r[0]]; uint16(got) != r[1] {
			stateOK = false
			fmt.Fprintf(&sb, "  ram[%04X] got %02X want %02X\n", r[0], got, r[1])
		}
	}
	if !stateOK {
		fails = append(fails, "state")
	}

	if gotCycles != len(c.Cycles) {
		fails = append(fails, "cycles")
		fmt.Fprintf(&sb, "  cycles got %d want %d\n", gotCycles, len(c.Cycles))
	}

	if checkBus {
		busOK := len(bus.log) == len(c.Cycles)
		for i := 0; busOK && i < len(c.Cycles); i++ {
			g := bus.log[i]
			busOK = g.Cycle == i && g.sst6502Cycle == c.Cycles[i]
		}
		if !busOK {
			fails = append(fails, "bus")
			n := len(bus.log)
			if len(c.Cycles) > n {
				n = len(c.Cycles)
			}
			for i := 0; i < n; i++ {
				gs, ws := "-", "-"
				if i < len(bus.log) {
					g := bus.log[i]
					gs = fmt.Sprintf("c%d %04X %02X %s", g.Cycle, g.Addr, g.Data, rw(g.Write))
				}
				if i < len(c.Cycles) {
					w := c.Cycles[i]
					ws = fmt.Sprintf("c%d %04X %02X %s", i, w.Addr, w.Data, rw(w.Write))
				}
				mark := ""
				if gs != ws {
					mark = "  <--"
				}
				fmt.Fprintf(&sb, "  bus %2d got %-16s want %-16s%s\n", i, gs, ws, mark)
			}
		}
	}
	return gotCycles, fails, sb.String()
}

func rw(w bool) string {
	if w {
		return "W"
	}
	return "R"
}

func TestSST6502(t *testing.T) {
	if testing.Short() {
		t.Skip("SST suite skipped in -short mode")
	}
	dir := filepath.Join("..", "..", "..", "testdata", "sst", "6502", "v1")
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(files) == 0 {
		t.Skip("no 6502 SST fixtures in testdata/sst/6502/v1; run .devcontainer/post_create.sh")
	}
	only := map[string]bool{}
	if v := os.Getenv("SST_OPS"); v != "" {
		for _, op := range strings.Split(strings.ToLower(v), ",") {
			only[strings.TrimSpace(op)] = true
		}
	}
	checkBus := os.Getenv("SST_NOBUS") == ""
	verbose := os.Getenv("SST_VERBOSE") != ""

	var mu sync.Mutex
	var results []*sst6502Result
	start := time.Now()

	t.Run("op", func(t *testing.T) {
		for _, file := range files {
			op := strings.TrimSuffix(filepath.Base(file), ".json")
			if len(only) > 0 && !only[op] {
				continue
			}
			t.Run(op, func(t *testing.T) {
				res := &sst6502Result{op: op}
				mu.Lock()
				results = append(results, res)
				mu.Unlock()
				if sst6502JamOps[op] {
					res.skipped = "JAM (InstOpJAM exits the process)"
					t.Skip(res.skipped)
				}
				t.Parallel()

				cases, _, err := loadSST6502(file)
				if err != nil {
					t.Fatalf("%v", err)
				}
				h := newSST6502Harness(t)
				for i := range cases {
					c := &cases[i]
					n, fails, detail := h.run(c, checkBus)
					res.total++
					res.cycles += int64(n)
					if len(fails) == 0 {
						res.pass++
						continue
					}
					for _, f := range fails {
						switch f {
						case "state":
							res.failState++
						case "cycles":
							res.failCyc++
						case "bus":
							res.failBus++
						}
					}
					if res.first == "" {
						res.first = fmt.Sprintf("%q [%s]\n%s", c.Name, strings.Join(fails, ","), detail)
					}
				}
				if res.pass != res.total {
					t.Errorf("%d/%d failed (state %d, cycles %d, bus %d); first: %s",
						res.total-res.pass, res.total, res.failState, res.failCyc, res.failBus, firstLine(res.first))
					if verbose {
						t.Log(res.first)
					}
				}
			})
		}
	})

	writeSST6502Report(t, results, time.Since(start), checkBus)
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func writeSST6502Report(t *testing.T, results []*sst6502Result, dur time.Duration, checkBus bool) {
	sort.Slice(results, func(i, j int) bool { return results[i].op < results[j].op })
	var total, pass, ops, opsOK int
	var cycles int64
	for _, r := range results {
		if r.skipped != "" {
			continue
		}
		ops++
		if r.pass == r.total {
			opsOK++
		}
		total += r.total
		pass += r.pass
		cycles += r.cycles
	}
	if total == 0 {
		return
	}
	t.Logf("6502 SST: %d/%d cases passed, %d/%d opcodes fully passing, %d cycles in %v (bus check %v)",
		pass, total, opsOK, ops, cycles, dur, checkBus)

	path := filepath.Join(os.TempDir(), "sst-6502-results.txt")
	f, err := os.Create(path)
	if err != nil {
		t.Logf("could not write report: %v", err)
		return
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()
	fmt.Fprintf(w, "6502 SingleStepTests results\n============================\n\n")
	fmt.Fprintf(w, "Cases: %d/%d passed (%.2f%%)\nOpcodes fully passing: %d/%d\nBus trace checked: %v\nRun time: %v\n\n",
		pass, total, float64(pass)*100/float64(total), opsOK, ops, checkBus, dur)
	fmt.Fprintf(w, "op   pass/total    state  cycles     bus\n")
	for _, r := range results {
		if r.skipped != "" {
			fmt.Fprintf(w, "%s   skipped: %s\n", r.op, r.skipped)
			continue
		}
		fmt.Fprintf(w, "%s  %5d/%-5d  %6d  %6d  %6d\n", r.op, r.pass, r.total, r.failState, r.failCyc, r.failBus)
	}
	fmt.Fprintf(w, "\nFirst failing case per opcode\n-----------------------------\n")
	for _, r := range results {
		if r.first != "" {
			fmt.Fprintf(w, "\n[%s] %s", r.op, r.first)
		}
	}
	t.Logf("report: %s", path)
}
