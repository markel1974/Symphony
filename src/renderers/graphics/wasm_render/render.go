//go:build js && wasm

package wasm_render

import (
	"syscall/js"

	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/references"
)

// Render manages the WebAssembly display surface, input forwarding, and non-reentrant frame stepping.
type Render struct {
	board          references.IC64Board
	displayBuffer  *DisplayBuffer
	w              int
	h              int
	input          *Inputs
	vBlankReceived bool
	emulating      bool
}

// NewRender initializes and returns a new WASM Render instance.
func NewRender() *Render {
	return &Render{
		input: NewInputs(),
	}
}

// CreateDisplayBuffer allocates the RGBA framebuffer shared directly with JS/WebGL via WASM linear memory.
func (g *Render) CreateDisplayBuffer(w int, h int) (references.IDisplayBuffer, error) {
	g.w = w
	g.h = h
	g.displayBuffer = NewDisplayBuffer(w, h)
	return g.displayBuffer, nil
}

// Setup wires the board, keyboard/joystick inputs, and JS global exports.
func (g *Render) Setup(board references.IC64Board, cfg *config.Config) error {
	g.board = board
	if err := g.board.Wire(g); err != nil {
		return err
	}
	if err := g.input.Setup(g.board, cfg); err != nil {
		return err
	}
	return g.initWasm()
}

// Start blocks the main Go goroutine so exported JS callbacks remain active for the page lifetime.
func (g *Render) Start() error {
	select {}
}

// VBlank marks completion of the current PAL/NTSC video frame.
func (g *Render) VBlank() {
	g.vBlankReceived = true
}

// LedActivity receives drive/cartridge LED updates.
func (g *Render) LedActivity(_ uint8, _ bool) {
}

func (g *Render) initWasm() error {
	// emulate steps 1 (or args[0]) complete video frames synchronously without re-entrancy.
	emulate := func(_ js.Value, args []js.Value) interface{} {
		if g.emulating {
			return false
		}
		g.emulating = true
		frames := 1
		if len(args) > 0 && args[0].Type() == js.TypeNumber {
			if n := args[0].Int(); n > 1 {
				frames = n
			}
		}
		board := g.board
		for f := 0; f < frames; f++ {
			g.vBlankReceived = false
			for !g.vBlankReceived {
				board.Emulate()
			}
		}
		g.emulating = false
		return true
	}
	getSurfacePointer := func(_ js.Value, _ []js.Value) interface{} {
		return uintptr(g.displayBuffer.GetSurfacePointer())
	}
	getSurfaceLen := func(_ js.Value, _ []js.Value) interface{} {
		return g.displayBuffer.GetSurfaceLen()
	}
	getDisplayWidth := func(_ js.Value, _ []js.Value) interface{} {
		return g.w
	}
	getDisplayHeight := func(_ js.Value, _ []js.Value) interface{} {
		return g.h
	}
	keyPressed := func(_ js.Value, args []js.Value) interface{} {
		if len(args) > 0 && args[0].Type() == js.TypeString {
			g.input.Key(args[0].String(), true)
		}
		return nil
	}
	keyReleased := func(_ js.Value, args []js.Value) interface{} {
		if len(args) > 0 && args[0].Type() == js.TypeString {
			g.input.Key(args[0].String(), false)
		}
		return nil
	}
	global := js.Global()
	global.Set("getDisplayWidth", js.FuncOf(getDisplayWidth))
	global.Set("getDisplayHeight", js.FuncOf(getDisplayHeight))
	global.Set("getSurfacePointer", js.FuncOf(getSurfacePointer))
	global.Set("getSurfaceLen", js.FuncOf(getSurfaceLen))
	global.Set("emulate", js.FuncOf(emulate))
	global.Set("keyPressed", js.FuncOf(keyPressed))
	global.Set("keyReleased", js.FuncOf(keyReleased))
	return nil
}
