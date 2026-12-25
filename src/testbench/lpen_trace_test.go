package testbench

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/markel1974/symphony/src/hardware/mos6569_vic_rev1"
)

// lpen_trace_test.go: temporary instrumentation for the light-pen debugging.
// It runs a VICE VICII test with a light-pen trace hook installed and dumps,
// per cycle where the pen state changes, the pin level, the latched X/Y and
// the pending-trigger cycle. The dump is written to $VICE_OUT/lpen-trace.txt.
//
// Run with:
//
//	VICE_TESTS="VICII/split-tests/lightpen/lightpen.prg" VICE_OUT=/tmp/lpen-trace \
//	  go test -count=1 -timeout 20m -run 'TestLpenTrace' ./src/testbench/
func TestLpenTrace(t *testing.T) {
	out := os.Getenv("VICE_OUT")
	if out == "" {
		out = "/tmp/lpen-trace"
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(out, "lpen-trace.txt")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	tests := loadViceList(t)
	var picked []viceTest
	for _, v := range tests {
		if v.prg == "lightpen.prg" {
			picked = append(picked, v)
		}
	}
	if len(picked) == 0 {
		t.Skip("no lightpen test in the VICE list")
	}

	for _, v := range picked {
		prg, err := os.ReadFile(filepath.Join(viceRoot, v.dir, v.prg))
		if err != nil {
			t.Fatalf("read prg: %v", err)
		}
		m, err := newMachine()
		if err != nil {
			t.Fatalf("newMachine: %v", err)
		}
		traceLpen(m, f)
		boot, err := m.autostart(prg, v.cycles)
		if err != nil {
			t.Fatalf("autostart: %v", err)
		}
		m.run(v.cycles - boot)
	}
}

// traceLpen installs a hook that records one line per cycle in which the
// light-pen state differs from the previous cycle.
func traceLpen(m *machine, f *os.File) {
	type prev struct {
		pin       uint8
		state     uint8
		x, y      uint16
		triggered bool
		cycle     uint64
	}
	var p prev
	first := true
	m.vic.SetTraceHook(func(s *mos6569.TraceSnapshot) {
		if first || s.Pin != p.pin || s.LpState != p.state ||
			s.LpX != p.x || s.LpY != p.y || s.LpTriggered != p.triggered ||
			s.LpCycle != p.cycle {
			fmt.Fprintf(f, "cyc=%d phase=%02x raster=%d x=%d pin=%d st=%d trig=%s lpX=%d lpY=%d pend=%d\n",
				s.Cycle, s.Phase, s.Raster, s.RasterX, s.Pin, s.LpState,
				b2s(s.LpTriggered), s.LpX, s.LpY, s.LpCycle)
		}
		p.pin = s.Pin
		p.state = s.LpState
		p.x = s.LpX
		p.y = s.LpY
		p.triggered = s.LpTriggered
		p.cycle = s.LpCycle
		first = false
	})
}
