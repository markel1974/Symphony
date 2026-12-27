package file_system

import (
	"errors"
	"testing"

	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/process"
)

func newTestTree() (*FileSystem, *process.Command) {
	root := process.NewCommand("/", interfaces.CommandTypeDirectory, nil, false, nil)
	home := process.NewCommand("home", interfaces.CommandTypeDirectory, nil, false, nil)
	_ = root.AddCommand(home)
	script := process.NewCommand("example", interfaces.CommandTypeFile, nil, false, nil)
	script.SetScript("package main")
	_ = root.AddCommand(script)
	native := process.NewCommand("ls", interfaces.CommandTypeFile, nil, false, nil)
	_ = root.AddCommand(native)
	return NewFileSystem(root, nil), home
}

func TestFileWriteCreateReadAndUpdate(t *testing.T) {
	fs, home := newTestTree()
	if _, err := fs.readFile("/home/a.go"); !errors.Is(err, interfaces.ErrFileNotFound) {
		t.Fatalf("missing file: err = %v, want ErrFileNotFound", err)
	}
	path, err := fs.writeFile("/home/a.go", "package main")
	if err != nil || path != "/home/a.go" {
		t.Fatalf("create: path=%q err=%v", path, err)
	}
	node, ok := home.FindChildren("a.go").(*process.TextFile)
	if !ok {
		t.Fatalf("created node is not a TextFile")
	}
	if !node.HasScript() || node.Script() != "package main" {
		t.Fatalf("text file content must be the command script")
	}
	if _, err = fs.writeFile("/home/a.go", "package main\n\nfunc main() {}"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if got, _ := fs.readFile("/home/a.go"); got != "package main\n\nfunc main() {}" {
		t.Fatalf("read after update = %q", got)
	}
	// Relative paths resolve from the CWD; empty files stay editable.
	fs.cwd = home
	if _, err = fs.writeFile("./empty.txt", ""); err != nil {
		t.Fatalf("create empty: %v", err)
	}
	if got, err := fs.readFile("empty.txt"); err != nil || got != "" {
		t.Fatalf("read empty: %q %v", got, err)
	}
	if _, err = fs.writeFile("../home/empty.txt", "x"); err != nil {
		t.Fatalf("write through '..': %v", err)
	}
}

func TestFileWriteAndReadErrors(t *testing.T) {
	fs, _ := newTestTree()
	if got, err := fs.readFile("/example"); err != nil || got != "package main" {
		t.Fatalf("existing script must be readable: %q %v", got, err)
	}
	if _, err := fs.writeFile("/example", "package main // edited"); err != nil {
		t.Fatalf("existing script must be writable: %v", err)
	}
	if _, err := fs.readFile("/ls"); err == nil {
		t.Fatalf("native command must not be readable as text")
	}
	if _, err := fs.writeFile("/ls", "x"); err == nil {
		t.Fatalf("native command must not be writable")
	}
	if _, err := fs.readFile("/home"); err == nil {
		t.Fatalf("directory must not be readable as text")
	}
	if _, err := fs.writeFile("/nodir/a.txt", "x"); err == nil {
		t.Fatalf("missing directory must fail")
	}
	if _, err := fs.writeFile("/example/a.txt", "x"); err == nil {
		t.Fatalf("writing inside a file must fail")
	}
}
