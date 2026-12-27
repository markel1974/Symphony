package xvi

import (
	"testing"

	"github.com/markel1974/symphony/src/kernel/interfaces"
)

type memIO struct {
	files map[string]string
}

func (m *memIO) Read(path string) (string, error) {
	c, ok := m.files[path]
	if !ok {
		return "", interfaces.ErrFileNotFound
	}
	return c, nil
}

func (m *memIO) Write(path string, content string) (string, error) {
	m.files[path] = content
	return path, nil
}

// newTestEditor creates an editor on the given content; quit sets *quit.
func newTestEditor(t *testing.T, content string) (*Editor, *memIO, *bool) {
	t.Helper()
	io := &memIO{files: map[string]string{"/home/t.txt": content}}
	quit := false
	e := NewEditor(io, func() { quit = true })
	e.Load("/home/t.txt")
	return e, io, &quit
}

// typeKeys sends a sequence of keys: plain runes, with "\x1b" for ESC and "\n" for Enter.
func typeKeys(e *Editor, s string) {
	for _, r := range s {
		switch r {
		case 0x1b:
			e.HandleKey(Key{Kind: KeyEscape})
		case '\n':
			e.HandleKey(Key{Kind: KeyEnter})
		case '\b':
			e.HandleKey(Key{Kind: KeyBackspace})
		default:
			e.HandleKey(Key{Kind: KeyChar, Ch: r})
		}
	}
}

func expectContent(t *testing.T, e *Editor, want string) {
	t.Helper()
	if got := e.Buffer().Content(); got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

func expectCursor(t *testing.T, e *Editor, x, y int) {
	t.Helper()
	if cx, cy := e.Cursor(); cx != x || cy != y {
		t.Fatalf("cursor = (%d,%d), want (%d,%d)", cx, cy, x, y)
	}
}

func TestInsertAppendOpenAndEscape(t *testing.T) {
	e, _, _ := newTestEditor(t, "")
	typeKeys(e, "ihello\x1b")
	expectContent(t, e, "hello")
	expectCursor(t, e, 4, 0)
	typeKeys(e, "a!\x1b")
	expectContent(t, e, "hello!")
	typeKeys(e, "oworld\x1bOtop\x1b")
	expectContent(t, e, "hello!\ntop\nworld")
	typeKeys(e, "I> \x1bA<\x1b")
	expectContent(t, e, "hello!\n> top<\nworld")
	typeKeys(e, "A\nnext\x1b")
	expectContent(t, e, "hello!\n> top<\nnext\nworld")
	if e.Mode() != ModeNormal {
		t.Fatalf("mode = %v, want normal", e.Mode())
	}
}

func TestInsertBackspaceJoinsLines(t *testing.T) {
	e, _, _ := newTestEditor(t, "ab\ncd")
	typeKeys(e, "ji\b\x1b")
	expectContent(t, e, "abcd")
	expectCursor(t, e, 1, 0)
}

func TestMotions(t *testing.T) {
	e, _, _ := newTestEditor(t, "foo bar.baz  qux\n\n  indented line\nlast")
	typeKeys(e, "w")
	expectCursor(t, e, 4, 0)
	typeKeys(e, "w")
	expectCursor(t, e, 7, 0) // punctuation is a word
	typeKeys(e, "e")         // '.' is a one-char word: e goes to the end of "baz"
	expectCursor(t, e, 10, 0)
	typeKeys(e, "b")
	expectCursor(t, e, 8, 0)
	typeKeys(e, "$")
	expectCursor(t, e, 15, 0)
	typeKeys(e, "0")
	expectCursor(t, e, 0, 0)
	typeKeys(e, "3w")
	expectCursor(t, e, 8, 0)
	typeKeys(e, "w")
	expectCursor(t, e, 13, 0)
	typeKeys(e, "w") // empty line is a word
	expectCursor(t, e, 0, 1)
	typeKeys(e, "j^")
	expectCursor(t, e, 2, 2)
	typeKeys(e, "G")
	expectCursor(t, e, 0, 3)
	typeKeys(e, "gg")
	expectCursor(t, e, 0, 0)
	typeKeys(e, "3G")
	expectCursor(t, e, 2, 2)
	typeKeys(e, "kk$jj")
	expectCursor(t, e, 14, 2) // '$' sticks to end of line on vertical moves
}

func TestDeleteChangeYankPut(t *testing.T) {
	e, _, _ := newTestEditor(t, "one two three\nfour\nfive")
	typeKeys(e, "dw")
	expectContent(t, e, "two three\nfour\nfive")
	typeKeys(e, "cwTWO\x1b")
	expectContent(t, e, "TWO three\nfour\nfive")
	typeKeys(e, "w")
	typeKeys(e, "D")
	expectContent(t, e, "TWO \nfour\nfive")
	typeKeys(e, "x")
	expectContent(t, e, "TWO\nfour\nfive")
	typeKeys(e, "jdd")
	expectContent(t, e, "TWO\nfive")
	typeKeys(e, "P")
	expectContent(t, e, "TWO\nfour\nfive")
	typeKeys(e, "yyGp")
	expectContent(t, e, "TWO\nfour\nfive\nfour")
	typeKeys(e, "gg2dd")
	expectContent(t, e, "five\nfour")
	typeKeys(e, "yw$p")
	expectContent(t, e, "fivefive\nfour")
	typeKeys(e, "ccnew\x1b")
	expectContent(t, e, "new\nfour")
	typeKeys(e, "dG")
	expectContent(t, e, "")
}

func TestOperatorCountsAndDw(t *testing.T) {
	e, _, _ := newTestEditor(t, "a b c d e\nnext")
	typeKeys(e, "2d2w")
	expectContent(t, e, "e\nnext")
	typeKeys(e, "dw") // dw on the last word does not join the next line
	expectContent(t, e, "\nnext")
}

func TestJoinReplaceAndUndo(t *testing.T) {
	e, _, _ := newTestEditor(t, "hello\n   world\nend")
	typeKeys(e, "J")
	expectContent(t, e, "hello world\nend")
	expectCursor(t, e, 5, 0)
	typeKeys(e, "0rH")
	expectContent(t, e, "Hello world\nend")
	typeKeys(e, "u")
	expectContent(t, e, "hello world\nend")
	typeKeys(e, "u")
	expectContent(t, e, "hello\n   world\nend")
	if e.Modified() {
		t.Fatalf("buffer must not be modified after undoing all changes")
	}
	typeKeys(e, "ifoo bar\x1bu")
	expectContent(t, e, "hello\n   world\nend")
	typeKeys(e, "i\x1b") // entering and leaving insert without typing is not a change
	if e.Modified() || len(e.undo) != 0 {
		t.Fatalf("empty insert session must not create an undo step")
	}
}

func TestSearch(t *testing.T) {
	e, _, _ := newTestEditor(t, "alpha beta\ngamma beta\ndelta")
	typeKeys(e, "/beta\n")
	expectCursor(t, e, 6, 0)
	typeKeys(e, "n")
	expectCursor(t, e, 6, 1)
	typeKeys(e, "n") // wraps around
	expectCursor(t, e, 6, 0)
	typeKeys(e, "N")
	expectCursor(t, e, 6, 1)
	typeKeys(e, "/zzz\n")
	if msg, isErr := e.Message(); !isErr || msg == "" {
		t.Fatalf("expected 'pattern not found' error, got %q", msg)
	}
	expectCursor(t, e, 6, 1)
}

func TestExCommands(t *testing.T) {
	e, io, quit := newTestEditor(t, "line1\nline2\nline3")
	typeKeys(e, ":3\n")
	expectCursor(t, e, 0, 2)
	typeKeys(e, "ddu:1\n")
	expectCursor(t, e, 0, 0)

	typeKeys(e, "x:q\n")
	if *quit {
		t.Fatalf(":q must refuse to quit with unsaved changes")
	}
	if msg, isErr := e.Message(); !isErr {
		t.Fatalf("expected error message, got %q", msg)
	}
	typeKeys(e, ":w\n")
	if io.files["/home/t.txt"] != "ine1\nline2\nline3" || e.Modified() {
		t.Fatalf(":w did not save: %q modified=%v", io.files["/home/t.txt"], e.Modified())
	}
	typeKeys(e, ":w /home/copy.txt\n")
	if io.files["/home/copy.txt"] != "ine1\nline2\nline3" || e.FileName() != "/home/t.txt" {
		t.Fatalf(":w file must write a copy and keep the current name")
	}
	typeKeys(e, ":e /home/new.go\n")
	if e.FileName() != "/home/new.go" || e.Buffer().Content() != "" {
		t.Fatalf(":e on a missing file must open an empty new file")
	}
	typeKeys(e, "ipackage main\x1b:wq\n")
	if io.files["/home/new.go"] != "package main" || !*quit {
		t.Fatalf(":wq must write and quit")
	}
}

func TestQuitBangAndZZ(t *testing.T) {
	e, io, quit := newTestEditor(t, "abc")
	typeKeys(e, "x:q!\n")
	if !*quit || io.files["/home/t.txt"] != "abc" {
		t.Fatalf(":q! must quit without writing")
	}
	e, io, quit = newTestEditor(t, "abc")
	typeKeys(e, "xZZ")
	if !*quit || io.files["/home/t.txt"] != "bc" {
		t.Fatalf("ZZ must write and quit")
	}
}

func TestUnnamedBufferNeedsFileName(t *testing.T) {
	io := &memIO{files: map[string]string{}}
	quit := false
	e := NewEditor(io, func() { quit = true })
	typeKeys(e, "itext\x1b:w\n")
	if msg, isErr := e.Message(); !isErr || msg != "No file name" {
		t.Fatalf("expected 'No file name', got %q", msg)
	}
	typeKeys(e, ":x /home/a.txt\n")
	if io.files["/home/a.txt"] != "text" || !quit {
		t.Fatalf(":x file must write and quit")
	}
}

func TestDisplayColumnsWithTabs(t *testing.T) {
	line := []rune("\tab\tc")
	if got := DisplayColumn(line, 1); got != 8 {
		t.Fatalf("DisplayColumn after tab = %d, want 8", got)
	}
	if got := DisplayColumn(line, 4); got != 16 {
		t.Fatalf("DisplayColumn after second tab = %d, want 16", got)
	}
	if got := string(ExpandTabs(line)); got != "        ab      c" {
		t.Fatalf("ExpandTabs = %q", got)
	}
}
