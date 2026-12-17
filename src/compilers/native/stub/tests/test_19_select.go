package tests

import (
	"fmt"
)

func main() {
	fmt.Println("--- Running Test: Select Statement (Default Only) ---")

	// Test: Select with only default case (no channels to block on)
	select {
	default:
		fmt.Println("default case executed")
	}

	fmt.Println("[TEST PASSED] Select with default works.")
}