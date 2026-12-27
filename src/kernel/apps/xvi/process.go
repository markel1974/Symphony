package xvi

import (
	"github.com/markel1974/symphony/src/kernel/interfaces"
)

// ctrlC is the rune delivered with KeyTypeCtrl for Ctrl-C (an alternative to ESC, as in vi).
const ctrlC = 3

// XVI is the vi-like text editor process: it binds an Editor and its Tui to a user process.
type XVI struct {
	process interfaces.IUserProcess
	editor  *Editor
	tui     *Tui
}

// NewXVI creates and initializes a new instance of the XVI structure with default settings.
func NewXVI() *XVI {
	return &XVI{}
}

// processIO adapts the user process file API to the editor FileIO interface.
type processIO struct {
	process interfaces.IUserProcess
}

func (p processIO) Read(path string) (string, error) {
	return p.process.FileRead(path)
}

func (p processIO) Write(path string, content string) (string, error) {
	return p.process.FileWrite(path, content)
}

// Setup binds the process event handlers and opens the file given as first argument, if any.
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

// Start requests the first paint.
func (p *XVI) Start() {
	p.process.PaintRequest()
}

func (p *XVI) onPaint(surface interfaces.ISurface) {
	p.tui.Draw(p.editor, surface)
}

func (p *XVI) onError(err error) {
	p.editor.error(err.Error())
	p.process.PaintRequest()
}

func (p *XVI) onActivate() {
	p.process.PaintRequest()
}

func (p *XVI) onKey(code int, key rune) {
	if k, ok := translateKey(interfaces.KeyType(code), key); ok {
		p.editor.HandleKey(k)
	}
	p.process.PaintRequest()
}

// translateKey converts a kernel key event into an editor key.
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
