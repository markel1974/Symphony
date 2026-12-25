package testbench

// trace_test.go: a focused trace consumer for the spritesplit debugging. It
// runs a VICE VICII test with the VIC trace hook installed and dumps, per
// cycle, the VIC registers and the 8 sprite states inside a raster Y window.
//
// The goal is to photograph the real per-cycle behavior (start, X position,
// shift register, data counters) so the exact diverging cycle against the
// reference can be located instead of guessing.
//
// Run with:
//
//	VICE_TESTS=ss-mc-hires-exp VICE_TRACE=1 \
//	  go test ./src/testbench/ -run TestViceVICII -v -count=1
//
// Env:
//
//	VICE_TRACE=1     enable the per-cycle trace (default off)
//	VICE_TRACE_Y0    raster Y window start (default 60)
//	VICE_TRACE_Y1    raster Y window end   (default 130)
//	VICE_OUT=dir     where to write the trace dump

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func traceWindowEnv() (y0, y1 int) {
	y0, _ = strconv.Atoi(os.Getenv("VICE_TRACE_Y0"))
	y1, _ = strconv.Atoi(os.Getenv("VICE_TRACE_Y1"))
	if y0 == 0 {
		y0 = 60
	}
	if y1 == 0 {
		y1 = 130
	}
	return y0, y1
}

func dumpTrace(t *testing.T, m *machine) {
	out := os.Getenv("VICE_OUT")
	if out == "" {
		out = "/tmp/victrace"
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	path := filepath.Join(out, "trace.txt")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer f.Close()

	fmt.Fprintf(f, "cycles recorded: %d\n", len(m.trace))
	fmt.Fprintf(f, "window: rasterY [%d..%d]\n", m.traceY0, m.traceY1)
	fmt.Fprintf(f, "cols: cyc phase raster x sx border vcounter en dma mm xe | spN started exh rld rldC fetch cnt lch startX d0 d1 d2\n")

	for _, s := range m.trace {
		fmt.Fprintf(f, "%d %02x %d %d %d %d %d %02x %02x %02x %02x |",
			s.Cycle, s.Phase, s.Raster, s.RasterX, s.ScreenX, s.CycleBorder, s.Video,
			s.SpriteEnable, s.DmaFlags, s.SpriteMmode, s.SpriteExpc)
		for i := 0; i < 8; i++ {
			st := &s.Sprites[i]
			fmt.Fprintf(f, " %s%s%s%s%s %d %d %d %d %d %d",
				b2s(st.Started), b2s(st.Exhausted), b2s(st.Reloaded),
				b2s(st.ReloadingInCycle), b2s(st.FromFetch),
				st.DataCounter, st.LatchIndex, st.StartX,
				st.Data0, st.Data1, st.Data2)
		}
		fmt.Fprintln(f)
	}
	t.Logf("trace written to %s (%d cycles)", path, len(m.trace))
}

func b2s(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func TestTraceSpritesplit(t *testing.T) {
	if os.Getenv("VICE_TRACE") == "" {
		t.Skip("set VICE_TRACE=1 to enable the per-cycle VIC trace")
	}
	// Force the test list down to the spritesplit multicolor/hires case.
	tests := loadViceList(t)
	var picked []viceTest
	for _, v := range tests {
		if v.prg == "ss-mc-hires-exp.prg" {
			picked = append(picked, v)
		}
	}
	if len(picked) == 0 {
		t.Skip("ss-mc-hires-exp.prg not in the VICE list")
	}

	y0, y1 := traceWindowEnv()
	for _, v := range picked {
		t.Run(v.prg, func(t *testing.T) {
			prg, err := os.ReadFile(filepath.Join(viceRoot, v.dir, v.prg))
			if err != nil {
				t.Fatalf("read prg: %v", err)
			}
			m, err := newMachine()
			if err != nil {
				t.Fatalf("newMachine: %v", err)
			}
			m.startTrace(y0, y1)
			boot, err := m.autostart(prg, v.cycles)
			if err != nil {
				t.Fatalf("autostart: %v", err)
			}
			m.run(v.cycles - boot)
			dumpTrace(t, m)
		})
	}
}
