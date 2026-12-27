// file: kernel/apps/xvi/buffer.go
package xvi

import "strings"

// Buffer holds the text being edited as a list of lines of runes.
// It is always non-empty: an empty document is a single empty line.
type Buffer struct {
	lines [][]rune
}

// NewBuffer creates a buffer from the given text content (lines separated by '\n').
func NewBuffer(content string) *Buffer {
	b := &Buffer{}
	b.SetContent(content)
	return b
}

// SetContent replaces the whole buffer with the given text content.
func (b *Buffer) SetContent(content string) {
	parts := strings.Split(content, "\n")
	b.lines = make([][]rune, len(parts))
	for i, p := range parts {
		b.lines[i] = []rune(p)
	}
}

// Content joins all lines into a single string (the exact inverse of SetContent).
func (b *Buffer) Content() string {
	parts := make([]string, len(b.lines))
	for i, l := range b.lines {
		parts[i] = string(l)
	}
	return strings.Join(parts, "\n")
}

// LineCount returns the number of lines in the buffer.
func (b *Buffer) LineCount() int {
	return len(b.lines)
}

// Line returns the line at index y (nil if out of range). The returned slice must not be modified.
func (b *Buffer) Line(y int) []rune {
	if y < 0 || y >= len(b.lines) {
		return nil
	}
	return b.lines[y]
}

// LineLen returns the length in runes of the line at index y.
func (b *Buffer) LineLen(y int) int {
	return len(b.Line(y))
}

// snapshot returns a deep copy of the lines (used by undo).
func (b *Buffer) snapshot() [][]rune {
	out := make([][]rune, len(b.lines))
	for i, l := range b.lines {
		out[i] = append([]rune(nil), l...)
	}
	return out
}

// restore replaces the lines with a previously taken snapshot.
func (b *Buffer) restore(lines [][]rune) {
	b.lines = lines
}

// Text returns the text between (sx, sy) and (ex, ey), end column exclusive, lines joined by '\n'.
func (b *Buffer) Text(sx, sy, ex, ey int) string {
	if sy == ey {
		l := b.Line(sy)
		return string(l[clamp(sx, 0, len(l)):clamp(ex, 0, len(l))])
	}
	var sb strings.Builder
	first := b.Line(sy)
	sb.WriteString(string(first[clamp(sx, 0, len(first)):]))
	for y := sy + 1; y < ey; y++ {
		sb.WriteByte('\n')
		sb.WriteString(string(b.Line(y)))
	}
	last := b.Line(ey)
	sb.WriteByte('\n')
	sb.WriteString(string(last[:clamp(ex, 0, len(last))]))
	return sb.String()
}

// Delete removes the text between (sx, sy) and (ex, ey), end column exclusive.
func (b *Buffer) Delete(sx, sy, ex, ey int) {
	first := b.Line(sy)
	last := b.Line(ey)
	head := append([]rune(nil), first[:clamp(sx, 0, len(first))]...)
	merged := append(head, last[clamp(ex, 0, len(last)):]...)
	lines := append([][]rune(nil), b.lines[:sy]...)
	lines = append(lines, merged)
	b.lines = append(lines, b.lines[ey+1:]...)
}

// Insert inserts text (which may contain '\n') at (x, y) and returns the position just after it.
func (b *Buffer) Insert(x, y int, text string) (int, int) {
	line := b.Line(y)
	x = clamp(x, 0, len(line))
	head := append([]rune(nil), line[:x]...)
	tail := append([]rune(nil), line[x:]...)
	parts := strings.Split(text, "\n")
	newLines := make([][]rune, len(parts))
	for i, p := range parts {
		newLines[i] = []rune(p)
	}
	endX := len(newLines[len(newLines)-1])
	newLines[0] = append(head, newLines[0]...)
	if len(newLines) == 1 {
		endX += len(head)
	}
	newLines[len(newLines)-1] = append(newLines[len(newLines)-1], tail...)
	lines := append([][]rune(nil), b.lines[:y]...)
	lines = append(lines, newLines...)
	b.lines = append(lines, b.lines[y+1:]...)
	return endX, y + len(newLines) - 1
}

// LinesText returns the lines from y0 to y1 (inclusive) joined by '\n'.
func (b *Buffer) LinesText(y0, y1 int) string {
	parts := make([]string, 0, y1-y0+1)
	for y := y0; y <= y1; y++ {
		parts = append(parts, string(b.Line(y)))
	}
	return strings.Join(parts, "\n")
}

// DeleteLines removes the lines from y0 to y1 (inclusive), keeping the buffer non-empty.
func (b *Buffer) DeleteLines(y0, y1 int) {
	b.lines = append(b.lines[:y0], b.lines[y1+1:]...)
	if len(b.lines) == 0 {
		b.lines = [][]rune{{}}
	}
}

// InsertLines inserts the given text as whole lines before line y (y == LineCount appends).
func (b *Buffer) InsertLines(y int, text string) {
	parts := strings.Split(text, "\n")
	newLines := make([][]rune, len(parts))
	for i, p := range parts {
		newLines[i] = []rune(p)
	}
	y = clamp(y, 0, len(b.lines))
	lines := append([][]rune(nil), b.lines[:y]...)
	lines = append(lines, newLines...)
	b.lines = append(lines, b.lines[y:]...)
}

// SetLine replaces the content of line y.
func (b *Buffer) SetLine(y int, line []rune) {
	if y >= 0 && y < len(b.lines) {
		b.lines[y] = line
	}
}

// clamp limits v to the [lo, hi] range.
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
