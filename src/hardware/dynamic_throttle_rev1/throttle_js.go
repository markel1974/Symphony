//go:build js

package dynamic_throttle_rev1

// updatePlatform is a non-blocking counter increment on js/wasm:
// frame pacing in the browser is driven by requestAnimationFrame's high-resolution timestamp
// accumulator on the JS main thread, where synchronous time.Sleep inside a js.FuncOf callback
// would park the Go callback goroutine via setTimeout and return prematurely to JS.
func (s *DynamicThrottle) updatePlatform() {
	s.counter++
}
