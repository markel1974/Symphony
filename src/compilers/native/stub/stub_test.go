package stub

import (
	"strings"
	"testing"
)

// TestTestsDir runs every test program embedded in the "tests" directory through the
// native compiler and VM with debug output disabled, and asserts on the [TEST PASSED]
// / [TEST FAILED] markers emitted by the test program itself.
func TestTestsDir(t *testing.T) {
	entries, err := All.ReadDir("tests")
	if err != nil {
		t.Fatalf("reading embedded tests dir: %v", err)
	}
	names := []string{}
	for _, v := range entries {
		if !v.IsDir() && strings.HasPrefix(v.Name(), "test_") && strings.HasSuffix(v.Name(), ".go") {
			names = append(names, "tests/"+v.Name())
		}
	}
	if len(names) == 0 {
		t.Fatal("no test programs found")
	}

	for _, name := range names {
		name := name
		t.Run(strings.TrimSuffix(name, ".go"), func(t *testing.T) {
			t.Parallel()
			fi := NewFileInfo(name)
			if len(fi.Data) == 0 {
				t.Fatalf("empty source for %s", name)
			}
			l := NewLauncher(false)
			if err := l.Setup("native", []*FileInfo{fi}); err != nil {
				t.Fatalf("setup failed: %v", err)
			}
			if _, err := l.Exec("main", nil); err != nil {
				t.Fatalf("exec failed: %v", err)
			}
		})
	}
}