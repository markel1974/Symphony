// file: kernel/apps/xvi/editor.go
package xvi

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/markel1974/symphony/src/kernel/interfaces"
)

// Mode is the current editing mode of the editor.
type Mode int

const (
	ModeNormal Mode = iota
	ModeInsert
	ModeCommand
	ModeSearch
)

// KeyKind classifies an input key independently from the terminal driver.
type KeyKind int

const (
	KeyChar KeyKind = iota
	KeyEnter
	KeyEscape
	KeyBackspace
	KeyDelete
	KeyTab
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
)

// Key is an input key: Ch is meaningful only for KeyChar.
type Key struct {
	Kind KeyKind
	Ch   rune
}

// FileIO is the file access used by the editor (backed by the VFS through the user process).
type FileIO interface {
	Read(path string) (string, error)
	Write(path string, content string) (string, error)
}

// motionKind tells how an operator applies a motion range.
type motionKind int

const (
	motionExclusive motionKind = iota
	motionInclusive
	motionLinewise
)

const (
	undoMax  = 200
	maxWant  = int(^uint(0) >> 1)
	tabWidth = 8
)

// register holds yanked or deleted text.
type register struct {
	text     string
	linewise bool
	set      bool
}

// undoState is a snapshot of the buffer taken before a change.
type undoState struct {
	lines  [][]rune
	cx, cy int
	id     int
}

// Editor implements the vi editing model on a Buffer.
type Editor struct {
	buf        *Buffer
	cx, cy     int
	want       int
	mode       Mode
	fileName   string
	io         FileIO
	quit       func()
	reg        register
	undo       []undoState
	insertUndo *undoState
	changeID   int
	nextID     int
	savedID    int
	count      int
	op         rune
	opCount    int
	pending    rune
	cmdline    []rune
	lastSearch string
	searchFwd  bool
	message    string
	isError    bool
}

// NewEditor creates an editor on an empty, unnamed buffer.
func NewEditor(io FileIO, quit func()) *Editor {
	return &Editor{
		buf:       NewBuffer(""),
		io:        io,
		quit:      quit,
		searchFwd: true,
	}
}

// Buffer returns the edited buffer.
func (e *Editor) Buffer() *Buffer { return e.buf }

// Cursor returns the cursor position (column, line).
func (e *Editor) Cursor() (int, int) { return e.cx, e.cy }

// Mode returns the current mode.
func (e *Editor) Mode() Mode { return e.mode }

// FileName returns the name of the edited file ("" if unnamed).
func (e *Editor) FileName() string { return e.fileName }

// Modified reports whether the buffer has changes not yet written.
func (e *Editor) Modified() bool { return e.changeID != e.savedID }

// Message returns the last message and whether it is an error.
func (e *Editor) Message() (string, bool) { return e.message, e.isError }

// CommandLine returns the text typed in command or search mode.
func (e *Editor) CommandLine() string { return string(e.cmdline) }

// Load opens the file at path into the buffer (a missing file starts a new, empty file).
func (e *Editor) Load(path string) {
	e.fileName = path
	e.undo = nil
	e.insertUndo = nil
	e.cx, e.cy, e.want = 0, 0, 0
	e.savedID = e.changeID
	content, err := e.io.Read(path)
	switch {
	case errors.Is(err, interfaces.ErrFileNotFound):
		e.buf.SetContent("")
		e.info(fmt.Sprintf("\"%s\" [New File]", path))
	case err != nil:
		e.buf.SetContent("")
		e.error(err.Error())
	default:
		e.buf.SetContent(content)
		e.info(fmt.Sprintf("\"%s\" %dL", path, e.buf.LineCount()))
	}
}

// HandleKey processes one input key according to the current mode.
func (e *Editor) HandleKey(k Key) {
	switch e.mode {
	case ModeNormal:
		e.message = ""
		e.normal(k)
	case ModeInsert:
		e.insert(k)
	case ModeCommand, ModeSearch:
		e.commandLine(k)
	}
}

// ---------------------------------------------------------------- messages

func (e *Editor) info(msg string) {
	e.message = msg
	e.isError = false
}

func (e *Editor) error(msg string) {
	e.message = msg
	e.isError = true
}

// ---------------------------------------------------------------- undo

// saveUndo records the buffer state before a change and marks the buffer as changed.
func (e *Editor) saveUndo() {
	e.pushUndo(undoState{lines: e.buf.snapshot(), cx: e.cx, cy: e.cy, id: e.changeID})
}

func (e *Editor) pushUndo(s undoState) {
	e.undo = append(e.undo, s)
	if len(e.undo) > undoMax {
		e.undo = e.undo[len(e.undo)-undoMax:]
	}
	e.nextID++
	e.changeID = e.nextID
}

// insertChange commits the snapshot taken when insert mode was entered, on the first real change.
func (e *Editor) insertChange() {
	if e.insertUndo != nil {
		e.pushUndo(*e.insertUndo)
		e.insertUndo = nil
	}
}

func (e *Editor) doUndo() {
	if len(e.undo) == 0 {
		e.info("Already at oldest change")
		return
	}
	s := e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	e.buf.restore(s.lines)
	e.cx, e.cy = s.cx, s.cy
	e.changeID = s.id
	e.clampNormal()
	e.want = e.cx
}

// ---------------------------------------------------------------- cursor helpers

func (e *Editor) lastLine() int { return e.buf.LineCount() - 1 }

// clampNormal keeps the cursor on an existing character (normal mode never sits past the end).
func (e *Editor) clampNormal() {
	e.cy = clamp(e.cy, 0, e.lastLine())
	e.cx = clamp(e.cx, 0, max(e.buf.LineLen(e.cy)-1, 0))
}

// clampInsert allows the cursor just past the last character.
func (e *Editor) clampInsert() {
	e.cy = clamp(e.cy, 0, e.lastLine())
	e.cx = clamp(e.cx, 0, e.buf.LineLen(e.cy))
}

func (e *Editor) firstNonBlank(y int) int {
	line := e.buf.Line(y)
	for x, r := range line {
		if r != ' ' && r != '\t' {
			return x
		}
	}
	return max(len(line)-1, 0)
}

// charClass classifies a rune for word motions: 0 blank, 1 keyword, 2 punctuation.
func charClass(r rune) int {
	switch {
	case r == ' ' || r == '\t':
		return 0
	case r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r > 127:
		return 1
	default:
		return 2
	}
}

func (e *Editor) nextWordStart(x, y int) (int, int) {
	line := e.buf.Line(y)
	if x < len(line) {
		if c := charClass(line[x]); c != 0 {
			for x < len(line) && charClass(line[x]) == c {
				x++
			}
		}
	}
	for {
		line = e.buf.Line(y)
		for x < len(line) && charClass(line[x]) == 0 {
			x++
		}
		if x < len(line) {
			return x, y
		}
		if y >= e.lastLine() {
			return len(line), y
		}
		y++
		x = 0
		if len(e.buf.Line(y)) == 0 {
			return 0, y
		}
	}
}

func (e *Editor) nextWordEnd(x, y int) (int, int) {
	x++
	for {
		line := e.buf.Line(y)
		for x < len(line) && charClass(line[x]) == 0 {
			x++
		}
		if x < len(line) {
			break
		}
		if y >= e.lastLine() {
			return max(len(line)-1, 0), y
		}
		y++
		x = 0
	}
	line := e.buf.Line(y)
	c := charClass(line[x])
	for x+1 < len(line) && charClass(line[x+1]) == c {
		x++
	}
	return x, y
}

func (e *Editor) prevWordStart(x, y int) (int, int) {
	line := e.buf.Line(y)
	x = min(x, len(line)) - 1
	for {
		line = e.buf.Line(y)
		for x >= 0 && charClass(line[x]) == 0 {
			x--
		}
		if x >= 0 {
			break
		}
		if y == 0 {
			return 0, 0
		}
		y--
		line = e.buf.Line(y)
		if len(line) == 0 {
			return 0, y
		}
		x = len(line) - 1
	}
	c := charClass(line[x])
	for x > 0 && charClass(line[x-1]) == c {
		x--
	}
	return x, y
}

// motion computes the target of a motion key; ok is false for keys that are not motions.
func (e *Editor) motion(ch rune, count int, hasCount bool) (int, int, motionKind, bool) {
	n := max(count, 1)
	x, y := e.cx, e.cy
	switch ch {
	case 'h':
		return max(x-n, 0), y, motionExclusive, true
	case 'l':
		return min(x+n, e.buf.LineLen(y)), y, motionExclusive, true
	case 'j':
		return x, min(y+n, e.lastLine()), motionLinewise, true
	case 'k':
		return x, max(y-n, 0), motionLinewise, true
	case '+':
		y = min(y+n, e.lastLine())
		return e.firstNonBlank(y), y, motionLinewise, true
	case '-':
		y = max(y-n, 0)
		return e.firstNonBlank(y), y, motionLinewise, true
	case '0':
		return 0, y, motionExclusive, true
	case '^':
		return e.firstNonBlank(y), y, motionExclusive, true
	case '$':
		y = min(y+n-1, e.lastLine())
		return e.buf.LineLen(y), y, motionExclusive, true
	case 'w':
		for i := 0; i < n; i++ {
			x, y = e.nextWordStart(x, y)
		}
		return x, y, motionExclusive, true
	case 'b':
		for i := 0; i < n; i++ {
			x, y = e.prevWordStart(x, y)
		}
		return x, y, motionExclusive, true
	case 'e':
		for i := 0; i < n; i++ {
			x, y = e.nextWordEnd(x, y)
		}
		return x, y, motionInclusive, true
	case 'G':
		y = e.lastLine()
		if hasCount {
			y = clamp(count-1, 0, e.lastLine())
		}
		return e.firstNonBlank(y), y, motionLinewise, true
	}
	return 0, 0, 0, false
}

// gotoLine moves the cursor to the first non-blank of line y (0-based).
func (e *Editor) gotoLine(y int) {
	e.cy = clamp(y, 0, e.lastLine())
	e.cx = e.firstNonBlank(e.cy)
	e.want = e.cx
	e.clampNormal()
}

// ---------------------------------------------------------------- normal mode

func (e *Editor) resetPending() {
	e.count, e.op, e.opCount, e.pending = 0, 0, 0, 0
}

func (e *Editor) normal(k Key) {
	switch k.Kind {
	case KeyEscape:
		e.resetPending()
		return
	case KeyUp:
		k = Key{Kind: KeyChar, Ch: 'k'}
	case KeyDown:
		k = Key{Kind: KeyChar, Ch: 'j'}
	case KeyLeft, KeyBackspace:
		k = Key{Kind: KeyChar, Ch: 'h'}
	case KeyRight:
		k = Key{Kind: KeyChar, Ch: 'l'}
	case KeyEnter:
		k = Key{Kind: KeyChar, Ch: '+'}
	case KeyDelete:
		k = Key{Kind: KeyChar, Ch: 'x'}
	case KeyTab:
		return
	}
	ch := k.Ch

	if e.pending != 0 {
		e.handlePending(ch)
		return
	}
	if ch >= '1' && ch <= '9' || ch == '0' && e.count > 0 {
		e.count = e.count*10 + int(ch-'0')
		return
	}
	count := e.count
	e.count = 0

	if e.op != 0 {
		total, hasCount := e.totalCount(count)
		e.operatorMotion(ch, total, hasCount)
		return
	}

	n := max(count, 1)
	switch ch {
	case 'h', 'l', 'j', 'k', '+', '-', '0', '^', '$', 'w', 'b', 'e', 'G':
		x, y, _, _ := e.motion(ch, count, count > 0)
		e.cy = y
		switch ch {
		case 'j', 'k':
			e.cx = e.want
		case '$':
			e.cx = x
			e.want = maxWant
		default:
			e.cx = x
			e.want = x
		}
		e.clampNormal()
		if ch != 'j' && ch != 'k' && ch != '$' {
			e.want = e.cx
		}
	case 'g', 'r', 'Z':
		e.pending = ch
		e.count = count
	case 'd', 'c', 'y':
		e.op = ch
		e.opCount = count
	case 'x':
		if e.buf.LineLen(e.cy) > 0 {
			e.charwiseOp('d', e.cx, e.cy, min(e.cx+n, e.buf.LineLen(e.cy)), e.cy)
		}
	case 'X':
		if e.cx > 0 {
			e.charwiseOp('d', max(e.cx-n, 0), e.cy, e.cx, e.cy)
		}
	case 'D', 'C':
		op := 'd'
		if ch == 'C' {
			op = 'c'
		}
		y := min(e.cy+n-1, e.lastLine())
		e.charwiseOp(op, e.cx, e.cy, e.buf.LineLen(y), y)
	case 's':
		e.charwiseOp('c', e.cx, e.cy, min(e.cx+n, e.buf.LineLen(e.cy)), e.cy)
	case 'p', 'P':
		e.put(ch == 'p', n)
	case 'J':
		e.join(max(n-1, 1))
	case 'i':
		e.enterInsert(e.cx)
	case 'a':
		e.enterInsert(min(e.cx+1, e.buf.LineLen(e.cy)))
	case 'I':
		e.enterInsert(e.firstNonBlank(e.cy))
	case 'A':
		e.enterInsert(e.buf.LineLen(e.cy))
	case 'o', 'O':
		e.saveUndo()
		if ch == 'o' {
			e.cy++
		}
		e.buf.InsertLines(e.cy, "")
		e.cx = 0
		e.mode = ModeInsert
	case 'u':
		e.doUndo()
	case 'n', 'N':
		fwd := e.searchFwd
		if ch == 'N' {
			fwd = !fwd
		}
		e.search(e.lastSearch, fwd)
	case '/', '?':
		e.searchFwd = ch == '/'
		e.mode = ModeSearch
		e.cmdline = nil
	case ':':
		e.mode = ModeCommand
		e.cmdline = nil
	}
}

// totalCount combines the count typed before the operator with the one typed before the motion.
func (e *Editor) totalCount(count int) (int, bool) {
	hasCount := e.opCount > 0 || count > 0
	return max(e.opCount, 1) * max(count, 1), hasCount
}

func (e *Editor) handlePending(ch rune) {
	p := e.pending
	count := e.count
	e.pending, e.count = 0, 0
	switch p {
	case 'g':
		if ch != 'g' {
			e.op, e.opCount = 0, 0
			return
		}
		total, hasCount := count, count > 0
		if e.op != 0 {
			total, hasCount = e.totalCount(count)
		}
		y := 0
		if hasCount {
			y = clamp(total-1, 0, e.lastLine())
		}
		if e.op != 0 {
			op := e.op
			e.op, e.opCount = 0, 0
			e.linewiseOp(op, min(e.cy, y), max(e.cy, y))
			return
		}
		e.gotoLine(y)
	case 'r':
		n := max(count, 1)
		line := e.buf.Line(e.cy)
		if ch < 32 || e.cx+n > len(line) {
			return
		}
		e.saveUndo()
		newLine := append([]rune(nil), line...)
		for i := 0; i < n; i++ {
			newLine[e.cx+i] = ch
		}
		e.buf.SetLine(e.cy, newLine)
		e.cx += n - 1
		e.want = e.cx
	case 'Z':
		switch ch {
		case 'Z':
			e.ex("x")
		case 'Q':
			e.ex("q!")
		}
	}
}

// operatorMotion applies the pending operator (d, c, y) to the motion given by ch.
func (e *Editor) operatorMotion(ch rune, count int, hasCount bool) {
	op := e.op
	if ch == 'g' {
		// "dgg": keep the operator, wait for the second 'g'.
		e.pending = 'g'
		e.opCount = max(e.opCount, 1) * max(count, 1)
		if !hasCount {
			e.opCount = 0
		}
		return
	}
	e.op, e.opCount = 0, 0
	if ch == op {
		y1 := min(e.cy+max(count, 1)-1, e.lastLine())
		e.linewiseOp(op, e.cy, y1)
		return
	}
	motionCh := ch
	line := e.buf.Line(e.cy)
	if op == 'c' && ch == 'w' && e.cx < len(line) && charClass(line[e.cx]) != 0 {
		// "cw" on a word behaves like "ce".
		motionCh = 'e'
	}
	x, y, kind, ok := e.motion(motionCh, count, hasCount)
	if !ok {
		return
	}
	if ch == 'w' && y != e.cy {
		// "dw"/"yw" crossing a line end stops at the end of the current line.
		x, y = len(line), e.cy
	}
	if kind == motionLinewise {
		e.linewiseOp(op, min(e.cy, y), max(e.cy, y))
		return
	}
	sx, sy, ex, ey := e.cx, e.cy, x, y
	if ey < sy || ey == sy && ex < sx {
		sx, sy, ex, ey = ex, ey, sx, sy
	}
	if kind == motionInclusive {
		ex = min(ex+1, e.buf.LineLen(ey))
	}
	if sx == ex && sy == ey {
		if op == 'c' {
			e.saveUndo()
			e.cx = sx
			e.mode = ModeInsert
		}
		return
	}
	e.charwiseOp(op, sx, sy, ex, ey)
}

// charwiseOp applies an operator to the characters between (sx, sy) and (ex, ey), end exclusive.
func (e *Editor) charwiseOp(op rune, sx, sy, ex, ey int) {
	e.reg = register{text: e.buf.Text(sx, sy, ex, ey), set: true}
	e.cx, e.cy = sx, sy
	switch op {
	case 'y':
		e.clampNormal()
	case 'd':
		e.saveUndo()
		e.buf.Delete(sx, sy, ex, ey)
		e.clampNormal()
	case 'c':
		e.saveUndo()
		e.buf.Delete(sx, sy, ex, ey)
		e.mode = ModeInsert
		e.clampInsert()
	}
	e.want = e.cx
}

// linewiseOp applies an operator to the whole lines from y0 to y1.
func (e *Editor) linewiseOp(op rune, y0, y1 int) {
	e.reg = register{text: e.buf.LinesText(y0, y1), linewise: true, set: true}
	switch op {
	case 'y':
		e.cy = y0
		e.clampNormal()
		if n := y1 - y0 + 1; n > 2 {
			e.info(fmt.Sprintf("%d lines yanked", n))
		}
	case 'd':
		e.saveUndo()
		e.buf.DeleteLines(y0, y1)
		e.gotoLine(min(y0, e.lastLine()))
	case 'c':
		e.saveUndo()
		if y0 == 0 && y1 == e.lastLine() {
			e.buf.SetContent("")
		} else {
			e.buf.DeleteLines(y0, y1)
			e.buf.InsertLines(y0, "")
		}
		e.cy, e.cx = y0, 0
		e.mode = ModeInsert
	}
}

// put pastes the register after (p) or before (P) the cursor, count times.
func (e *Editor) put(after bool, n int) {
	if !e.reg.set {
		e.error("Nothing in register")
		return
	}
	e.saveUndo()
	if e.reg.linewise {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = e.reg.text
		}
		at := e.cy
		if after {
			at++
		}
		e.buf.InsertLines(at, strings.Join(parts, "\n"))
		e.gotoLine(at)
		return
	}
	text := strings.Repeat(e.reg.text, n)
	x := e.cx
	if after && e.buf.LineLen(e.cy) > 0 {
		x++
	}
	ex, ey := e.buf.Insert(x, e.cy, text)
	if strings.Contains(text, "\n") {
		e.cx = x
	} else {
		e.cx, e.cy = ex-1, ey
	}
	e.clampNormal()
	e.want = e.cx
}

// join joins the current line with the following ones (times joins).
func (e *Editor) join(times int) {
	if e.cy >= e.lastLine() {
		return
	}
	e.saveUndo()
	for i := 0; i < times && e.cy < e.lastLine(); i++ {
		cur := e.buf.Line(e.cy)
		next := []rune(strings.TrimLeft(string(e.buf.Line(e.cy+1)), " \t"))
		merged := append([]rune(nil), cur...)
		joinX := len(cur)
		if len(next) > 0 && len(cur) > 0 && cur[len(cur)-1] != ' ' && next[0] != ')' {
			merged = append(merged, ' ')
		}
		merged = append(merged, next...)
		e.buf.SetLine(e.cy, merged)
		e.buf.DeleteLines(e.cy+1, e.cy+1)
		e.cx = joinX
	}
	e.clampNormal()
	e.want = e.cx
}

// ---------------------------------------------------------------- insert mode

// enterInsert switches to insert mode at column x; the undo snapshot is committed on the first change.
func (e *Editor) enterInsert(x int) {
	e.insertUndo = &undoState{lines: e.buf.snapshot(), cx: e.cx, cy: e.cy, id: e.changeID}
	e.cx = x
	e.mode = ModeInsert
	e.clampInsert()
}

func (e *Editor) insert(k Key) {
	switch k.Kind {
	case KeyEscape:
		e.mode = ModeNormal
		e.insertUndo = nil
		if e.cx > 0 {
			e.cx--
		}
		e.clampNormal()
		e.want = e.cx
	case KeyEnter:
		e.insertChange()
		e.cx, e.cy = e.buf.Insert(e.cx, e.cy, "\n")
	case KeyBackspace:
		if e.cx > 0 {
			e.insertChange()
			e.buf.Delete(e.cx-1, e.cy, e.cx, e.cy)
			e.cx--
		} else if e.cy > 0 {
			e.insertChange()
			px := e.buf.LineLen(e.cy - 1)
			e.buf.Delete(px, e.cy-1, 0, e.cy)
			e.cy--
			e.cx = px
		}
	case KeyDelete:
		if e.cx < e.buf.LineLen(e.cy) {
			e.insertChange()
			e.buf.Delete(e.cx, e.cy, e.cx+1, e.cy)
		} else if e.cy < e.lastLine() {
			e.insertChange()
			e.buf.Delete(e.cx, e.cy, 0, e.cy+1)
		}
	case KeyTab:
		e.insertText("\t")
	case KeyUp:
		e.cy--
		e.clampInsert()
	case KeyDown:
		e.cy++
		e.clampInsert()
	case KeyLeft:
		e.cx--
		e.clampInsert()
	case KeyRight:
		e.cx++
		e.clampInsert()
	case KeyChar:
		if k.Ch >= 32 {
			e.insertText(string(k.Ch))
		}
	}
}

func (e *Editor) insertText(text string) {
	e.insertChange()
	e.cx, e.cy = e.buf.Insert(e.cx, e.cy, text)
}

// ---------------------------------------------------------------- command line and search

func (e *Editor) commandLine(k Key) {
	switch k.Kind {
	case KeyEscape:
		e.mode = ModeNormal
		e.cmdline = nil
	case KeyEnter:
		line := string(e.cmdline)
		mode := e.mode
		e.mode = ModeNormal
		e.cmdline = nil
		if mode == ModeSearch {
			e.search(line, e.searchFwd)
		} else {
			e.ex(line)
		}
	case KeyBackspace:
		if len(e.cmdline) == 0 {
			e.mode = ModeNormal
			return
		}
		e.cmdline = e.cmdline[:len(e.cmdline)-1]
	case KeyTab:
		e.cmdline = append(e.cmdline, '\t')
	case KeyChar:
		if k.Ch >= 32 {
			e.cmdline = append(e.cmdline, k.Ch)
		}
	}
}

// matchPositions returns the rune columns where pat occurs in line.
func matchPositions(line, pat []rune) []int {
	var out []int
	for i := 0; i+len(pat) <= len(line); i++ {
		match := true
		for j := range pat {
			if line[i+j] != pat[j] {
				match = false
				break
			}
		}
		if match {
			out = append(out, i)
		}
	}
	return out
}

// search looks for the literal pattern forward or backward from the cursor, wrapping around the buffer.
func (e *Editor) search(pattern string, forward bool) {
	if pattern == "" {
		pattern = e.lastSearch
	}
	if pattern == "" {
		e.error("No previous search pattern")
		return
	}
	e.lastSearch = pattern
	pat := []rune(pattern)
	n := e.buf.LineCount()
	for i := 0; i <= n; i++ {
		var y int
		if forward {
			y = (e.cy + i) % n
		} else {
			y = ((e.cy-i)%n + n) % n
		}
		positions := matchPositions(e.buf.Line(y), pat)
		found := -1
		for _, p := range positions {
			if forward {
				if i == 0 && p <= e.cx {
					continue
				}
				if i == n && p > e.cx {
					break
				}
				found = p
				break
			}
			if i == 0 && p >= e.cx {
				break
			}
			if i == n && p < e.cx {
				continue
			}
			found = p
		}
		if found >= 0 {
			wrapped := i == n || forward && y < e.cy || !forward && y > e.cy
			e.cx, e.cy = found, y
			e.want = e.cx
			if wrapped {
				e.info("search wrapped")
			}
			return
		}
	}
	e.error("Pattern not found: " + pattern)
}

// ex executes an ex command line (without the leading ':').
func (e *Editor) ex(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	if n, err := strconv.Atoi(line); err == nil {
		e.gotoLine(n - 1)
		return
	}
	if line == "$" {
		e.gotoLine(e.lastLine())
		return
	}
	cmd, arg := line, ""
	if i := strings.IndexAny(line, " \t"); i >= 0 {
		cmd, arg = line[:i], strings.TrimSpace(line[i+1:])
	}
	bang := strings.HasSuffix(cmd, "!")
	cmd = strings.TrimSuffix(cmd, "!")
	switch cmd {
	case "w", "write":
		e.write(arg)
	case "q", "quit":
		if e.Modified() && !bang {
			e.error("No write since last change (add ! to override)")
			return
		}
		e.quit()
	case "wq":
		if e.write(arg) {
			e.quit()
		}
	case "x", "xit":
		if (e.Modified() || arg != "") && !e.write(arg) {
			return
		}
		e.quit()
	case "e", "edit":
		e.edit(arg, bang)
	default:
		e.error("Not an editor command: " + line)
	}
}

// write saves the buffer to path (or to the current file name) and reports whether it succeeded.
func (e *Editor) write(path string) bool {
	target := path
	if target == "" {
		target = e.fileName
	}
	if target == "" {
		e.error("No file name")
		return false
	}
	if _, err := e.io.Write(target, e.buf.Content()); err != nil {
		e.error(err.Error())
		return false
	}
	if e.fileName == "" {
		e.fileName = target
	}
	if target == e.fileName {
		e.savedID = e.changeID
	}
	e.info(fmt.Sprintf("\"%s\" %dL written", target, e.buf.LineCount()))
	return true
}

// edit opens another file (or reloads the current one with ":e!").
func (e *Editor) edit(path string, bang bool) {
	if path == "" {
		path = e.fileName
	}
	if path == "" {
		e.error("No file name")
		return
	}
	if e.Modified() && !bang {
		e.error("No write since last change (add ! to override)")
		return
	}
	e.Load(path)
}

// DisplayColumn returns the screen column of rune index x in line, expanding tabs.
func DisplayColumn(line []rune, x int) int {
	col := 0
	for i := 0; i < x && i < len(line); i++ {
		if line[i] == '\t' {
			col += tabWidth - col%tabWidth
		} else {
			col++
		}
	}
	return col
}

// ExpandTabs returns the line as displayed on screen (tabs expanded to spaces).
func ExpandTabs(line []rune) []rune {
	out := make([]rune, 0, len(line))
	for _, r := range line {
		if r == '\t' {
			n := tabWidth - len(out)%tabWidth
			for i := 0; i < n; i++ {
				out = append(out, ' ')
			}
		} else {
			out = append(out, r)
		}
	}
	return out
}
