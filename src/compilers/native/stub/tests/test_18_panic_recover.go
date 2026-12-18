//go:build ignore

package tests

import (
	"fmt"
)

// doRecover is deferred from risky; it recovers the active panic and reports
// the recovered value.
func doRecover() {
	r := recover()
	fmt.Println("recovered:", r)
}

// doSafeRecover is deferred from safe; recovers but there is no active panic.
func doSafeRecover() {
	r := recover()
	fmt.Println("safe recovered:", r)
}

// risky panics with a string value; the deferred recover intercepts it.
func risky() string {
	defer doRecover()
	panic("boom")
	return "never"
}

// safe never panics; recover() returns the zero value when there is no panic.
func safe() {
	defer doSafeRecover()
	fmt.Println("safe body ran")
}

func main() {
	fmt.Println("--- Running Test: Panic and Recover ---")

	risky()

	// Execution continues after a recovered panic.
	fmt.Println("continuing after recover")
	safe()

	fmt.Println("[TEST PASSED] All panic/recover tests passed.")
}
