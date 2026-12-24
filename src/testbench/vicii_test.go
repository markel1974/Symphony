package testbench

// vicii_test.go: runs the VICII tests of the VICE testbench
// (testprogs/testbench/x64sc-testlist.txt) on the complete machine, the same
// way the VICE testbench does with x64sc:
//
//   - the program is autostarted (injected at READY, then RUN);
//   - the test ends at the cycle limit of the list or when $D7FF is written
//     (debug cart: $00 pass, $FF fail);
//   - "exitcode" tests: pass if the exit code is $00;
//   - "screenshot" tests: the 384x272 frame is compared with the reference
//     image, pixel by pixel, as C64 color indexes (like cmpscreens.c). The
//     reference of the 6569 is used: <prg>-6569.png, else <prg>.png.
//
// Only the PAL 6569 entries are run (no NTSC, no 8565-only, no disk or
// cartridge images). Fixtures: testdata/vice-testprogs (see
// .devcontainer/post_create.sh). Env:
//
//	VICE_TESTS=substr   run only the tests whose path contains substr
//	VICE_OUT=dir        save our frame of the failed screenshot tests as PNG
//	VICE_MEM=from-to    with VICE_OUT: also save RAM $from-$to (hex) of the failed exitcode tests
//
// The test does not fail on a failed VICE test: it reports the results
// (pass/fail list and totals) and writes them to testdata/vice-testprogs/results-vicii.txt.

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/markel1974/symphony/src/hardware/mos6569_vic_rev1"
)

const viceRoot = "../../testdata/vice-testprogs"

type viceTest struct {
	dir      string // relative to testprogs
	prg      string
	kind     string // exitcode, screenshot
	cycles   int
	options  string
	refImage string
}

func (v viceTest) name() string { return filepath.Join(v.dir, v.prg) }

func loadViceList(t *testing.T) []viceTest {
	f, err := os.Open(filepath.Join(viceRoot, "testbench", "x64sc-testlist.txt"))
	if err != nil {
		t.Skipf("VICE testprogs not found (%v): see .devcontainer/post_create.sh", err)
	}
	defer f.Close()
	var out []viceTest
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "../VICII") {
			continue
		}
		p := strings.Split(line, ",")
		if len(p) < 4 || p[1] == "" {
			continue
		}
		v := viceTest{dir: strings.TrimPrefix(p[0], "../"), prg: p[1], kind: p[2]}
		v.cycles, _ = strconv.Atoi(p[3])
		v.options = strings.Join(p[4:], ",")
		if v.kind != "exitcode" && v.kind != "screenshot" {
			continue
		}
		if strings.Contains(v.options, "ntsc") || strings.Contains(v.options, "vicii-new") || strings.Contains(v.options, "drean") || strings.Contains(v.options, "mount") {
			continue
		}
		if v.kind == "screenshot" {
			ref := filepath.Join(viceRoot, v.dir, "references", v.prg)
			switch {
			case fileExists(ref + "-6569.png"):
				v.refImage = ref + "-6569.png"
			case fileExists(ref + ".png"):
				v.refImage = ref + ".png"
			default:
				continue // no 6569 reference
			}
		}
		key := v.name() + "|" + v.kind
		if seen[key] {
			continue
		}
		seen[key] = true
		if s := os.Getenv("VICE_TESTS"); s != "" && !strings.Contains(v.name(), s) {
			continue
		}
		out = append(out, v)
	}
	return out
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// ---------------------------------------------------------------- palettes

var (
	refPalettesOnce sync.Once
	refPalettes     []map[[3]uint8]int
)

// referencePalettes parses the 16-color palettes of cmpscreens.c (the colors
// the reference images may use).
func referencePalettes(t *testing.T) []map[[3]uint8]int {
	refPalettesOnce.Do(func() {
		src, err := os.ReadFile(filepath.Join(viceRoot, "testbench", "cmpscreens.c"))
		if err != nil {
			t.Fatalf("cmpscreens.c: %v", err)
		}
		re := regexp.MustCompile(`(?s)unsigned char (cols_\w+)\[[^\]]*\] = \{(.*?)\};`)
		num := regexp.MustCompile(`0x[0-9a-fA-F]{2}`)
		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			body := regexp.MustCompile(`//[^\n]*`).ReplaceAllString(m[2], "")
			vals := num.FindAllString(body, -1)
			if len(vals) < 48 {
				continue
			}
			pal := map[[3]uint8]int{}
			for i := 0; i < 16; i++ {
				var c [3]uint8
				for k := 0; k < 3; k++ {
					n, _ := strconv.ParseUint(vals[i*3+k][2:], 16, 8)
					c[k] = uint8(n)
				}
				pal[c] = i
			}
			refPalettes = append(refPalettes, pal)
		}
	})
	return refPalettes
}

// indexImage converts an image to C64 color indexes with the first palette
// that contains all of its colors (-1: color not in the palette).
func indexImage(t *testing.T, img image.Image) ([]int, int, int, error) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	colors := map[[3]uint8]bool{}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bb, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			colors[[3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(bb >> 8)}] = true
		}
	}
	var pal map[[3]uint8]int
	for _, p := range referencePalettes(t) {
		ok := true
		for c := range colors {
			if _, in := p[c]; !in {
				ok = false
				break
			}
		}
		if ok {
			pal = p
			break
		}
	}
	if pal == nil {
		return nil, 0, 0, fmt.Errorf("reference palette not found (%d colors)", len(colors))
	}
	out := make([]int, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bb, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			out[y*w+x] = pal[[3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(bb >> 8)}]
		}
	}
	return out, w, h, nil
}

// frameIndexes converts our frame (RGBA, VIC palette) to color indexes.
func frameIndexes(pix []uint8) []int {
	lookup := map[[3]uint8]int{}
	for _, p := range []mos6569.Palette{mos6569.PaletteOriginal, mos6569.PaletteBright} {
		for i := 15; i >= 0; i-- {
			lookup[[3]uint8{p[mos6569.RGBAIndexRed][i], p[mos6569.RGBAIndexGreen][i], p[mos6569.RGBAIndexBlue][i]}] = i
		}
	}
	out := make([]int, frameWidth*frameHeight)
	for i := range out {
		c := [3]uint8{pix[i*4], pix[i*4+1], pix[i*4+2]}
		if v, ok := lookup[c]; ok {
			out[i] = v
		} else {
			out[i] = -1
		}
	}
	return out
}

func savePNG(path string, idx []int, w, h int) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	p := mos6569.PaletteOriginal
	for i, c := range idx {
		if c < 0 {
			img.Set(i%w, i/w, color.RGBA{0xff, 0, 0xff, 0xff})
			continue
		}
		img.Set(i%w, i/w, color.RGBA{p[0][c], p[1][c], p[2][c], 0xff})
	}
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	_ = png.Encode(f, img)
}

// ---------------------------------------------------------------- runner

type viceResult struct {
	test   viceTest
	pass   bool
	detail string
}

func runViceTest(t *testing.T, v viceTest) viceResult {
	res := viceResult{test: v}
	prg, err := os.ReadFile(filepath.Join(viceRoot, v.dir, v.prg))
	if err != nil {
		res.detail = err.Error()
		return res
	}
	m, err := newMachine()
	if err != nil {
		res.detail = err.Error()
		return res
	}
	// the cycle limit of the list counts from power on, like -limitcycles
	boot, err := m.autostart(prg, v.cycles)
	if err != nil {
		res.detail = err.Error()
		return res
	}
	ran := boot + m.run(v.cycles-boot)
	exit := "timeout"
	if m.sid.exited {
		exit = fmt.Sprintf("$%02X", m.sid.exitCode)
	}
	switch v.kind {
	case "exitcode":
		res.pass = m.sid.exited && m.sid.exitCode == 0
		res.detail = fmt.Sprintf("exit %s after %d cycles", exit, ran)
		if out := os.Getenv("VICE_OUT"); out != "" && !res.pass {
			_ = os.MkdirAll(out, 0o755)
			base := strings.ReplaceAll(v.name(), "/", "_")
			savePNG(filepath.Join(out, base+"-symphony.png"), frameIndexes(m.frame.pix), frameWidth, frameHeight)
			var sb strings.Builder
			for row := 0; row < 25; row++ {
				for col := 0; col < 40; col++ {
					fmt.Fprintf(&sb, "%02x", m.ram.Read(uint16(0x0400+row*40+col)))
				}
				sb.WriteByte('\n')
			}
			_ = os.WriteFile(filepath.Join(out, base+"-screen.txt"), []byte(sb.String()), 0o644)
			if rng := os.Getenv("VICE_MEM"); rng != "" {
				var from, to uint32
				if _, err := fmt.Sscanf(rng, "%x-%x", &from, &to); err == nil && from <= to && to <= 0xffff {
					mem := make([]byte, 0, to-from+1)
					for a := from; a <= to; a++ {
						mem = append(mem, m.ram.Read(uint16(a)))
					}
					_ = os.WriteFile(filepath.Join(out, base+"-mem.bin"), mem, 0o644)
				}
			}
		}
	case "screenshot":
		f, err := os.Open(v.refImage)
		if err != nil {
			res.detail = err.Error()
			return res
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			res.detail = err.Error()
			return res
		}
		ref, w, h, err := indexImage(t, img)
		if err != nil {
			res.detail = err.Error()
			return res
		}
		got := frameIndexes(m.frame.pix)
		// both images: origin of the display window (sprite X 24, line 51) at (32, 35)
		cw, ch := min(w, frameWidth), min(h, frameHeight)
		diff, firstX, firstY := 0, -1, -1
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				if ref[y*w+x] != got[y*frameWidth+x] {
					if diff == 0 {
						firstX, firstY = x, y
					}
					diff++
				}
			}
		}
		res.pass = diff == 0
		res.detail = fmt.Sprintf("%d pixels differ", diff)
		if diff > 0 {
			res.detail += fmt.Sprintf(" (first at x=%d y=%d)", firstX, firstY)
			if out := os.Getenv("VICE_OUT"); out != "" {
				_ = os.MkdirAll(out, 0o755)
				base := strings.ReplaceAll(v.name(), "/", "_")
				savePNG(filepath.Join(out, base+"-symphony.png"), got, frameWidth, frameHeight)
				savePNG(filepath.Join(out, base+"-ref.png"), ref, w, h)
			}
		}
		res.detail += ", exit " + exit
	}
	return res
}

func TestViceVICII(t *testing.T) {
	if testing.Short() {
		t.Skip("VICE testbench skipped in -short mode")
	}
	tests := loadViceList(t)
	if len(tests) == 0 {
		t.Skip("no VICII tests selected")
	}
	referencePalettes(t)
	results := make([]viceResult, len(tests))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, v := range tests {
		wg.Add(1)
		go func(i int, v viceTest) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = runViceTest(t, v)
		}(i, v)
	}
	wg.Wait()

	sort.Slice(results, func(a, b int) bool { return results[a].test.name() < results[b].test.name() })
	var sb strings.Builder
	pass := map[string]int{}
	total := map[string]int{}
	for _, r := range results {
		mark := "FAIL"
		if r.pass {
			mark = "pass"
			pass[r.test.kind]++
		}
		total[r.test.kind]++
		fmt.Fprintf(&sb, "%s  %-10s %-55s %s\n", mark, r.test.kind, r.test.name(), r.detail)
	}
	for _, k := range []string{"exitcode", "screenshot"} {
		fmt.Fprintf(&sb, "%s: %d/%d\n", k, pass[k], total[k])
	}
	fmt.Fprintf(&sb, "total: %d/%d\n", pass["exitcode"]+pass["screenshot"], len(results))
	t.Log("\n" + sb.String())
	if os.Getenv("VICE_TESTS") == "" {
		_ = os.WriteFile(filepath.Join(viceRoot, "results-vicii.txt"), []byte(sb.String()), 0o644)
	}
}
