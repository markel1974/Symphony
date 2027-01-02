//go:build js && wasm

package wasm_render

import (
	"syscall/js"
	"unsafe"

	"github.com/markel1974/symphony/src/config"
)

// Audio forwards SID PCM float32 buffers to WebAudio with zero Go-side copy:
// JS reads the samples directly from WASM linear memory via (ptr, sampleCount),
// and Write is a fast no-op while the browser AudioContext is suspended.
type Audio struct {
	cfg            *config.Config
	audioCtx       js.Value
	sampleRate     float64
	onSamplesReady js.Value
	running        bool
}

// NewAudio creates a new WASM Audio bridge instance.
func NewAudio() *Audio {
	return &Audio{}
}

// Setup exports the WebAudio control hooks to JavaScript.
func (a *Audio) Setup(cfg *config.Config) error {
	a.cfg = cfg
	return a.initWasm()
}

// Write passes the linear-memory pointer and sample count directly to JS when WebAudio is running.
func (a *Audio) Write(bufferInput *[]float32, samples int) {
	if !a.running || samples <= 0 || bufferInput == nil || len(*bufferInput) < samples {
		return
	}
	ptr := uintptr(unsafe.Pointer(&(*bufferInput)[0]))
	a.onSamplesReady.Invoke(ptr, samples)
}

// Play resumes the browser AudioContext if currently suspended.
func (a *Audio) Play() {
	if !a.audioCtx.IsUndefined() && a.audioCtx.Truthy() {
		a.audioCtx.Call("resume")
	}
}

// Pause suspends the browser AudioContext if currently running.
func (a *Audio) Pause() {
	a.running = false
	if !a.audioCtx.IsUndefined() && a.audioCtx.Truthy() {
		a.audioCtx.Call("suspend")
	}
}

// Resume restarts audio playback.
func (a *Audio) Resume() {
	a.Play()
}

func (a *Audio) initWasm() error {
	initFn := func(_ js.Value, args []js.Value) interface{} {
		if len(args) < 3 {
			return nil
		}
		a.audioCtx = args[0]
		a.sampleRate = args[1].Float()
		a.onSamplesReady = args[2]
		a.running = !a.audioCtx.IsUndefined() && !a.audioCtx.IsNull() && a.audioCtx.Get("state").String() == "running"
		return nil
	}
	setRunning := func(_ js.Value, args []js.Value) interface{} {
		if len(args) > 0 && args[0].Type() == js.TypeBoolean {
			a.running = args[0].Bool()
		}
		return nil
	}
	play := func(_ js.Value, _ []js.Value) interface{} {
		a.Play()
		return nil
	}
	pause := func(_ js.Value, _ []js.Value) interface{} {
		a.Pause()
		return nil
	}
	flush := func(_ js.Value, _ []js.Value) interface{} {
		return nil
	}

	global := js.Global()
	global.Set("wasmAudioInit", js.FuncOf(initFn))
	global.Set("wasmAudioSetRunning", js.FuncOf(setRunning))
	global.Set("wasmAudioPlay", js.FuncOf(play))
	global.Set("wasmAudioPause", js.FuncOf(pause))
	global.Set("wasmAudioFlush", js.FuncOf(flush))
	return nil
}
