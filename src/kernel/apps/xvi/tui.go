package xvi

import (
	"fmt"
	"strings"

	"github.com/markel1974/symphony/src/kernel/interfaces"
)

// Tui renders an Editor on a surface: text area, status line and command/message line.
type Tui struct {
	offsetY int
	offsetX int
}

// NewTui creates a new Tui.
func NewTui() *Tui {
	return &Tui{}
}

// Draw renders the editor on the surface and places the cursor.
func (t *Tui) Draw(e *Editor, surface interfaces.ISurface) {
	rows, columns := surface.GetWindowSize()
	if rows < 3 || columns < 1 {
		return
	}
	textHeight := rows - 2
	buf := e.Buffer()
	cx, cy := e.Cursor()
	cursorCol := DisplayColumn(buf.Line(cy), cx)

	// Keep the cursor inside the viewport.
	if cy < t.offsetY {
		t.offsetY = cy
	}
	if cy >= t.offsetY+textHeight {
		t.offsetY = cy - textHeight + 1
	}
	if cursorCol < t.offsetX {
		t.offsetX = cursorCol
	}
	if cursorCol >= t.offsetX+columns {
		t.offsetX = cursorCol - columns + 1
	}

	for y := 0; y < textHeight; y++ {
		lineIndex := y + t.offsetY
		if lineIndex >= buf.LineCount() {
			surface.DrawTextColor(y, 0, "~", interfaces.ColorBlueDef, interfaces.ColorNoneDef, interfaces.ModeNormal)
			continue
		}
		visible := ExpandTabs(buf.Line(lineIndex))
		if t.offsetX >= len(visible) {
			continue
		}
		visible = visible[t.offsetX:]
		if len(visible) > columns {
			visible = visible[:columns]
		}
		surface.DrawTextColor(y, 0, string(visible), interfaces.ColorWhiteDef, interfaces.ColorNoneDef, interfaces.ModeNormal)
	}

	// Status line: mode, file name, modified flag and cursor position.
	name := e.FileName()
	if name == "" {
		name = "[No Name]"
	}
	if e.Modified() {
		name += " [+]"
	}
	var mode string
	switch e.Mode() {
	case ModeInsert:
		mode = "INSERT"
	default:
		mode = "NORMAL"
	}
	left := fmt.Sprintf(" %s  %s", mode, name)
	right := fmt.Sprintf("%d,%d  %d lines ", cy+1, cx+1, buf.LineCount())
	surface.DrawTextColor(rows-2, 0, fitLine(left, right, columns), interfaces.ColorBlackDef, interfaces.ColorWhiteDef, interfaces.ModeNormal)

	// Command line: command/search input or the last message.
	switch e.Mode() {
	case ModeCommand, ModeSearch:
		prompt := ":"
		if e.Mode() == ModeSearch {
			prompt = "/"
			if !e.searchFwd {
				prompt = "?"
			}
		}
		text := prompt + e.CommandLine()
		surface.DrawTextColor(rows-1, 0, truncate(text, columns), interfaces.ColorWhiteDef, interfaces.ColorNoneDef, interfaces.ModeNormal)
		surface.MoveCursor(rows-1, min(len([]rune(text)), columns-1))
		return
	default:
		if msg, isError := e.Message(); msg != "" {
			fg := interfaces.ColorWhiteDef
			if isError {
				fg = interfaces.ColorRedDef
			}
			surface.DrawTextColor(rows-1, 0, truncate(msg, columns), fg, interfaces.ColorNoneDef, interfaces.ModeNormal)
		} else if e.Mode() == ModeInsert {
			surface.DrawTextColor(rows-1, 0, "-- INSERT --", interfaces.ColorWhiteDef, interfaces.ColorNoneDef, interfaces.ModeNormal)
		}
	}
	surface.MoveCursor(cy-t.offsetY, cursorCol-t.offsetX)
}

// fitLine builds a line of exactly width columns with left aligned left text and right aligned right text.
func fitLine(left, right string, width int) string {
	l, r := []rune(left), []rune(right)
	if len(l)+len(r) > width {
		if len(r) > width {
			r = nil
		}
		l = l[:clamp(width-len(r), 0, len(l))]
	}
	return string(l) + strings.Repeat(" ", width-len(l)-len(r)) + string(r)
}

// truncate limits s to width runes.
func truncate(s string, width int) string {
	r := []rune(s)
	if len(r) > width {
		r = r[:width]
	}
	return string(r)
}
