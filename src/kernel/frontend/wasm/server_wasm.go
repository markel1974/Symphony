//go:build js && wasm

package wasm

import (
	"log"
	"sync"
	"syscall/js"

	"github.com/markel1974/symphony/src/kernel/adaptiveticker"
	"github.com/markel1974/symphony/src/kernel/core"
	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/process"
	"github.com/markel1974/symphony/src/kernel/terminal"
)

// Server exposes Symphony's VT100 kernel shell directly to the browser via WebAssembly JS bindings,
// mirroring the SSH frontend without requiring raw TCP sockets.
type Server struct {
	ticker   *adaptiveticker.AdaptiveTicker
	template *process.Command
	prompt   string
	factory  *terminal.EquipmentFactory
	auth     interfaces.IAuthenticator
	autosave bool

	mu         sync.Mutex
	activeSess *Session
	activeCtx  *core.Context
	started    bool
	funcs      []js.Func
}

// NewServer creates a new WebAssembly VT100 frontend server.
func NewServer(ticker *adaptiveticker.AdaptiveTicker, auth interfaces.IAuthenticator, autosave bool) *Server {
	if ticker == nil {
		ticker = adaptiveticker.NewAdaptiveTicker()
	}
	return &Server{
		ticker:   ticker,
		factory:  terminal.NewEquipmentFactory(),
		auth:     auth,
		autosave: autosave,
	}
}

// SetPrompt configures the shell prompt suffix.
func (r *Server) SetPrompt(prompt string) {
	r.prompt = prompt
}

// SetTemplate configures the root /bin command tree exposed inside the VT100 kernel VFS.
func (r *Server) SetTemplate(template *process.Command) {
	r.template = template
}

// Start registers the WebAssembly VT100 bridge functions on js.Global().
func (r *Server) Start() {
	r.mu.Lock()
	if r.started {
		r.mu.Unlock()
		return
	}
	r.started = true
	r.mu.Unlock()

	global := js.Global()
	uint8ArrayCtor := global.Get("Uint8Array")

	openFn := js.FuncOf(func(_ js.Value, args []js.Value) interface{} {
		cols := 80
		rows := 24
		var onOutput js.Value
		var onClose js.Value

		if len(args) > 0 && args[0].Type() == js.TypeNumber {
			if c := args[0].Int(); c >= 20 {
				cols = c
			}
		}
		if len(args) > 1 && args[1].Type() == js.TypeNumber {
			if h := args[1].Int(); h >= 6 {
				rows = h
			}
		}
		if len(args) > 2 && args[2].Type() == js.TypeFunction {
			onOutput = args[2]
		}
		if len(args) > 3 && args[3].Type() == js.TypeFunction {
			onClose = args[3]
		}

		r.openSession(cols, rows, uint8ArrayCtor, onOutput, onClose)
		return true
	})

	writeFn := js.FuncOf(func(_ js.Value, args []js.Value) interface{} {
		if len(args) == 0 {
			return false
		}
		r.mu.Lock()
		sess := r.activeSess
		r.mu.Unlock()
		if sess == nil {
			return false
		}

		arg := args[0]
		switch arg.Type() {
		case js.TypeString:
			_ = sess.PushInput([]byte(arg.String()))
			return true
		case js.TypeObject:
			if !arg.Get("byteLength").IsUndefined() {
				n := arg.Get("byteLength").Int()
				if n > 0 {
					buf := make([]byte, n)
					js.CopyBytesToGo(buf, arg)
					_ = sess.PushInput(buf)
				}
				return true
			}
		}
		return false
	})

	resizeFn := js.FuncOf(func(_ js.Value, args []js.Value) interface{} {
		if len(args) < 2 || args[0].Type() != js.TypeNumber || args[1].Type() != js.TypeNumber {
			return false
		}
		cols := args[0].Int()
		rows := args[1].Int()
		if cols < 20 || rows < 6 {
			return false
		}
		r.mu.Lock()
		ctx := r.activeCtx
		r.mu.Unlock()
		if ctx == nil {
			return false
		}
		ctx.SetScreenSize(cols, rows)
		return true
	})

	closeFn := js.FuncOf(func(_ js.Value, _ []js.Value) interface{} {
		r.closeActiveSession()
		return nil
	})

	readyFn := js.FuncOf(func(_ js.Value, _ []js.Value) interface{} {
		return true
	})

	r.funcs = append(r.funcs, openFn, writeFn, resizeFn, closeFn, readyFn)
	global.Set("wasmTermOpen", openFn)
	global.Set("wasmTermWrite", writeFn)
	global.Set("wasmTermResize", resizeFn)
	global.Set("wasmTermClose", closeFn)
	global.Set("wasmTermIsReady", readyFn)
}

// AsyncStart registers the WebAssembly VT100 bridge asynchronously.
func (r *Server) AsyncStart() {
	r.Start()
}

func (r *Server) closeActiveSession() {
	r.mu.Lock()
	prev := r.activeSess
	r.activeSess = nil
	r.activeCtx = nil
	r.mu.Unlock()

	if prev != nil {
		_ = prev.Close()
	}
}

func (r *Server) openSession(cols int, rows int, uint8ArrayCtor js.Value, onOutput js.Value, onClose js.Value) {
	r.closeActiveSession()

	var sess *Session
	sess = NewSession(
		func(data []byte) {
			if onOutput.Type() != js.TypeFunction || len(data) == 0 {
				return
			}
			jsBuf := uint8ArrayCtor.New(len(data))
			js.CopyBytesToJS(jsBuf, data)
			onOutput.Invoke(jsBuf)
		},
		func() {
			r.mu.Lock()
			if r.activeSess == sess {
				r.activeSess = nil
				r.activeCtx = nil
			}
			r.mu.Unlock()

			if onClose.Type() == js.TypeFunction {
				onClose.Invoke()
			}
		},
	)

	r.mu.Lock()
	r.activeSess = sess
	r.mu.Unlock()

	go func() {
		defer func() {
			_ = sess.Close()
		}()

		if !AuthenticateSession(sess, r.auth, 3) {
			return
		}

		ctx := core.NewContext(r.ticker, sess, sess, r.auth, r.template, r.prompt, r.autosave)
		term := r.factory.Create("VT100", -1)
		if err := ctx.Setup(term); err != nil {
			log.Println("WASM VT100: could not initialize context:", err)
			return
		}
		ctx.SetScreenSize(cols, rows)

		r.mu.Lock()
		if r.activeSess != sess {
			r.mu.Unlock()
			return
		}
		r.activeCtx = ctx
		r.mu.Unlock()

		ctx.Exec()
		ctx.Close()
	}()
}
