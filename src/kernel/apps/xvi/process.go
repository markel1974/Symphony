package xvi

import (
	"github.com/markel1974/symphony/src/kernel/interfaces"
)

// ctrlC is the control character code for Ctrl+C.
const ctrlC = 3

// XVI provides a process-driven text editor application with input handling and rendering.
type XVI struct {
	process interfaces.IUserProcess
	editor  *Editor
	tui     *Tui
}

// NewXVI creates and returns a new XVI instance.
func NewXVI() *XVI {
	return &XVI{}
}

// processIO adapts a user process's file operations to the editor file I/O interface.
type processIO struct {
	process interfaces.IUserProcess
}

// Read returns the contents of the file at path, or an error if the read fails.
func (p processIO) Read(path string) (string, error) {
	return p.process.FileRead(path)
}

// Write writes content to the file at path and returns the resulting response or an error.
func (p processIO) Write(path string, content string) (string, error) {
	return p.process.FileWrite(path, content)
}

// Setup initializes the process, editor, TUI, event handlers, and optionally loads the first file argument.
func (p *XVI) Setup(process interfaces.IUserProcess, args []string) {
	p.process = process
	p.editor = NewEditor(processIO{process: process}, process.SetQuit)
	p.tui = NewTui()
	process.SetOnPaint(p.onPaint)
	process.SetOnKey(p.onKey)
	process.SetOnActivate(p.onActivate)
	process.SetOnError(p.onError)
	if len(args) > 0 && args[0] != "" {
		p.editor.Load(args[0])
	}
}

// Start requests an initial paint of the XVI interface.
func (p *XVI) Start() {
	p.process.PaintRequest()
}

// onPaint renders the current editor state to the provided surface.
func (p *XVI) onPaint(surface interfaces.ISurface) {
	p.tui.Draw(p.editor, surface)
}

// onError reports err to the editor and requests a repaint so the message is shown.
func (p *XVI) onError(err error) {
	p.editor.error(err.Error())
	p.process.PaintRequest()
}

// onActivate requests a repaint when the process becomes active.
func (p *XVI) onActivate() {
	p.process.PaintRequest()
}

// onKey translates input key data, forwards recognized keys to the editor, and requests a repaint.
func (p *XVI) onKey(code int, key rune) {
	if k, ok := translateKey(interfaces.KeyType(code), key); ok {
		p.editor.HandleKey(k)
	}
	p.process.PaintRequest()
}

// translateKey converts a driver key type and rune into an editor key.
// It returns false when the input key is not recognized or supported.
func translateKey(kind interfaces.KeyType, key rune) (Key, bool) {
	switch kind {
	case interfaces.KeyTypeKey:
		return Key{Kind: KeyChar, Ch: key}, true
	case interfaces.KeyTypeEnter:
		return Key{Kind: KeyEnter}, true
	case interfaces.KeyTypeEscape:
		return Key{Kind: KeyEscape}, true
	case interfaces.KeyTypeBackspace:
		return Key{Kind: KeyBackspace}, true
	case interfaces.KeyTypeCancel:
		return Key{Kind: KeyDelete}, true
	case interfaces.KeyTypeTab:
		return Key{Kind: KeyTab}, true
	case interfaces.KeyTypeCtrl:
		if key == ctrlC {
			return Key{Kind: KeyEscape}, true
		}
	case interfaces.KeyTypeCursor:
		switch interfaces.CursorCodeDef(key) {
		case interfaces.CursorUpDef:
			return Key{Kind: KeyUp}, true
		case interfaces.CursorDownDef:
			return Key{Kind: KeyDown}, true
		case interfaces.CursorLeftDef:
			return Key{Kind: KeyLeft}, true
		case interfaces.CursorRightDef:
			return Key{Kind: KeyRight}, true
		}
	case interfaces.KeyTypeNone:
	}
	return Key{}, false
}
