package component

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// exporterSource is a component exercising the readonly keyword: a
// read-only scalar, a read-only slice, a writable slice and a writable
// field whose comment contains the keyword inside another word.
const exporterSource = `package sample

import (
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

var _ references.IComponent

type Chip struct {
	*component.BaseComponent
	level uint8   // symphony:export readonly level is the output level.
	image []uint8 // symphony:export image is the mask ROM (readonly).
	ram   []uint8 // symphony:export ram is the work RAM.
	mode  uint8   // symphony:export mode is not readonlyish: writable.
}
`

// generate runs the exporter on src and returns the generated code.
func generate(t *testing.T, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "chip.go")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	g := NewGenerator(path, false)
	g.SetOutput(&out)
	if err := g.ParseAndGenerate(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// TestExporter_ReadOnly verifies the readonly keyword marks the property
// read-only (PropertyAdd flag and setter), is stripped from the
// documentation only as a standalone token, and that read-only slices
// still produce valid indexed commands.
func TestExporter_ReadOnly(t *testing.T) {
	code := generate(t, exporterSource)

	// The generated code must be valid Go (a read-only slice used to emit
	// CommandAdd calls with empty names).
	if _, err := parser.ParseFile(token.NewFileSet(), "reflect_chip.go", code, 0); err != nil {
		t.Fatalf("generated code does not parse: %v\n%s", err, code)
	}

	wantContains := []string{
		// read-only flag on PropertyAdd, keyword stripped from the doc
		`r.PropertyAdd(reflectChipLevelId, "level is the output level.", true,`,
		`r.PropertyAdd(reflectChipImageId, "image is the mask ROM", true,`,
		// writable properties untouched; "readonlyish" is not the keyword
		`r.PropertyAdd(reflectChipRamId, "ram is the work RAM.", false,`,
		`r.PropertyAdd(reflectChipModeId, "mode is not readonlyish: writable.", false,`,
		// read-only slice: indexed commands generated, setter refuses
		`_ = r.CommandAdd("getImageEntry",`,
		`_ = r.CommandAdd("setImageEntry",`,
		"// property level is read-only.",
		"// property image is read-only.",
	}
	for _, w := range wantContains {
		if !strings.Contains(code, w) {
			t.Errorf("generated code misses %q", w)
		}
	}

	// The read-only indexed setter must not write the slice.
	i := strings.Index(code, "func (s *ChipReflect) setImageEntry(")
	if i < 0 {
		t.Fatal("setImageEntry not generated")
	}
	body := code[i : i+strings.Index(code[i:], "\n}")]
	if strings.Contains(body, "s.ref.image[idx] = v") || !strings.Contains(body, "return s.readOnlyError") {
		t.Errorf("read-only setImageEntry writes the slice:\n%s", body)
	}
	// The writable slice keeps its writing indexed setter.
	if !strings.Contains(code, "s.ref.ram[idx] = v") {
		t.Error("writable setRamEntry lost its write")
	}
}

// TestStripReadonlyToken checks the keyword matching rules.
func TestStripReadonlyToken(t *testing.T) {
	cases := []struct {
		in, want string
		found    bool
	}{
		{"readonly level is the output level.", "level is the output level.", true},
		{"image is the mask ROM (readonly).", "image is the mask ROM", true},
		{"value, readonly, kept", "value, kept", true},
		{"not readonlyish at all", "not readonlyish at all", false},
		{"plain   spacing  kept", "plain   spacing  kept", false}, // untouched when absent
		{"readonly", "", true},
	}
	for _, c := range cases {
		got, found := stripReadonlyToken(c.in)
		if got != c.want || found != c.found {
			t.Errorf("stripReadonlyToken(%q) = (%q, %v), want (%q, %v)", c.in, got, found, c.want, c.found)
		}
	}
}

// TestExporter_Deterministic verifies repeated generations of the same
// source produce identical output, with the commands in name order.
func TestExporter_Deterministic(t *testing.T) {
	src := exporterSource + `
func (c *Chip) Zeta()  {}
func (c *Chip) Alpha() {}
func (c *Chip) Mid()   {}
func (c *Chip) Beta()  {}
`
	first := generate(t, src)
	for i := 0; i < 20; i++ {
		if got := generate(t, src); got != first {
			t.Fatalf("generation %d differs from the first", i+2)
		}
	}
	a, b := strings.Index(first, `"Alpha"`), strings.Index(first, `"Beta"`)
	m, z := strings.Index(first, `"Mid"`), strings.Index(first, `"Zeta"`)
	if a < 0 || !(a < b && b < m && m < z) {
		t.Errorf("commands not in name order: Alpha=%d Beta=%d Mid=%d Zeta=%d", a, b, m, z)
	}
}

// arraySource is a self-contained component (local BaseComponent recording
// the registrations) exercising the array export: writable 1-D and 2-D
// arrays with named-constant lengths, a read-only 3-D array and a slice.
const arraySource = `package sample

const rows = 2

type BaseComponent struct {
	props map[string]bool        // id -> read-only
	cmds  map[string]interface{} // id -> command
}

func (b *BaseComponent) PropertyAdd(id, desc string, ro bool, get, set interface{}) {
	if b.props == nil {
		b.props = map[string]bool{}
	}
	b.props[id] = ro
}

func (b *BaseComponent) CommandAdd(id, desc string, cmd interface{}) error {
	if b.cmds == nil {
		b.cmds = map[string]interface{}{}
	}
	b.cmds[id] = cmd
	return nil
}

type Chip struct {
	*BaseComponent
	regs  [4]uint8          // symphony:export regs are the registers.
	table [rows][3]uint16   // symphony:export table is a 2-D table.
	cube  [2][2][2]int8     // symphony:export readonly cube is derived.
	buf   []uint8           // symphony:export buf is a slice.
	fns   [2]func()         // unsupported element type: skipped
}
`

// arrayBehaviour runs inside the generated sample package and drives the
// generated reflect methods directly.
const arrayBehaviour = `package sample

import "testing"

func TestGeneratedArrays(t *testing.T) {
	c := &Chip{BaseComponent: &BaseComponent{}, buf: make([]uint8, 2)}
	r := NewChipReflect(c)

	// Registration: read-only flags, indexed commands, unsupported skipped.
	want := map[string]bool{"regs": false, "table": false, "cube": true, "buf": false}
	if len(c.props) != len(want) {
		t.Fatalf("properties = %v, want %v", c.props, want)
	}
	for id, ro := range want {
		if got, ok := c.props[id]; !ok || got != ro {
			t.Errorf("property %s: registered=%v ro=%v, want ro=%v", id, ok, got, ro)
		}
	}
	for _, id := range []string{"getRegsEntry", "setRegsEntry", "getTableEntry", "setTableEntry", "getCubeEntry", "setCubeEntry", "getBufEntry", "setBufEntry"} {
		if c.cmds[id] == nil {
			t.Errorf("command %s not registered", id)
		}
	}

	// 1-D: indexed access with bounds, flattened copy, exact-length setter.
	if err := r.setRegsEntry(3, 0xAA); err != nil || c.regs[3] != 0xAA {
		t.Errorf("setRegsEntry(3): err=%v regs=%v", err, c.regs)
	}
	if v, err := r.getRegsEntry(3); err != nil || v != 0xAA {
		t.Errorf("getRegsEntry(3) = %d, %v", v, err)
	}
	if _, err := r.getRegsEntry(4); err == nil {
		t.Error("getRegsEntry(4): no out-of-bounds error")
	}
	if err := r.setRegsEntry(-1, 1); err == nil {
		t.Error("setRegsEntry(-1): no out-of-bounds error")
	}
	got := r.getRegs()
	got[0] = 0x55 // a copy: the array must not change
	if c.regs[0] != 0 || len(got) != 4 || got[3] != 0xAA {
		t.Errorf("getRegs() = %v (regs %v): not a flattened copy", got, c.regs)
	}
	if err := r.setRegs([]uint8{1, 2, 3, 4}); err != nil || c.regs != [4]uint8{1, 2, 3, 4} {
		t.Errorf("setRegs: err=%v regs=%v", err, c.regs)
	}
	if err := r.setRegs([]uint8{9, 9}); err == nil || c.regs != [4]uint8{1, 2, 3, 4} {
		t.Errorf("setRegs(short): err=%v regs=%v, want error and no change", err, c.regs)
	}

	// 2-D: row-major flattening, two indices, both bounded.
	if err := r.setTable([]uint16{1, 2, 3, 4, 5, 6}); err != nil || c.table != [rows][3]uint16{{1, 2, 3}, {4, 5, 6}} {
		t.Errorf("setTable: err=%v table=%v", err, c.table)
	}
	if v, err := r.getTableEntry(1, 2); err != nil || v != 6 {
		t.Errorf("getTableEntry(1,2) = %d, %v", v, err)
	}
	if err := r.setTableEntry(0, 1, 77); err != nil || c.table[0][1] != 77 {
		t.Errorf("setTableEntry(0,1): err=%v table=%v", err, c.table)
	}
	if _, err := r.getTableEntry(0, 3); err == nil {
		t.Error("getTableEntry(0,3): no out-of-bounds error on the inner dimension")
	}
	if _, err := r.getTableEntry(2, 0); err == nil {
		t.Error("getTableEntry(2,0): no out-of-bounds error on the outer dimension")
	}
	if f := r.getTable(); len(f) != 6 || f[1] != 77 || f[5] != 6 {
		t.Errorf("getTable() = %v", f)
	}

	// 3-D read-only: readable, never written.
	c.cube[1][0][1] = -5
	if v, err := r.getCubeEntry(1, 0, 1); err != nil || v != -5 {
		t.Errorf("getCubeEntry(1,0,1) = %d, %v", v, err)
	}
	if f := r.getCube(); len(f) != 8 || f[5] != -5 {
		t.Errorf("getCube() = %v", f)
	}
	if err := r.setCubeEntry(0, 0, 0, 1); err == nil || c.cube[0][0][0] != 0 {
		t.Error("setCubeEntry succeeded on a read-only array")
	}
	if err := r.setCube(make([]int8, 8)); err == nil || c.cube[1][0][1] != -5 {
		t.Error("setCube succeeded on a read-only array")
	}

	// The slice keeps its behaviour (aliasing getter, copying setter).
	if err := r.setBufEntry(1, 9); err != nil || c.buf[1] != 9 {
		t.Errorf("setBufEntry: err=%v buf=%v", err, c.buf)
	}
}
`

// TestExporter_Arrays generates the reflect of arraySource, then compiles
// and runs arrayBehaviour against it in an isolated temporary module: the
// generated array accessors must build and behave, not just look right.
func TestExporter_Arrays(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a temporary module")
	}
	code := generate(t, arraySource)
	for _, w := range []string{
		"func (s *ChipReflect) getTableEntry(i0, i1 int) (uint16, error) {",
		"func (s *ChipReflect) setTableEntry(i0, i1 int, v uint16) error {",
		"func (s *ChipReflect) getRegsEntry(idx int) (uint8, error) {",
		"func (s *ChipReflect) getCube() []int8 {",
	} {
		if !strings.Contains(code, w) {
			t.Errorf("generated code misses %q", w)
		}
	}
	if strings.Contains(code, "Fns") {
		t.Error("array of unsupported element type exported")
	}

	dir := t.TempDir()
	files := map[string]string{
		"go.mod":          "module sample\n\ngo 1.21\n",
		"chip.go":         arraySource,
		"reflect_chip.go": code,
		"chip_test.go":    arrayBehaviour,
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "test", "-count=1", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated code fails: %v\n%s\n--- generated ---\n%s", err, out, code)
	}
}
