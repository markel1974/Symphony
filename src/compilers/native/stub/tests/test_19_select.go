package tests

import (
	"fmt"
)

func main() {
	fmt.Println("--- Running Test: Select Statement ---")

	// Test 1: Select with only default case (no channels ready)
	select {
	default:
		fmt.Println("default case executed")
	}

	// Test 2: Receive from a buffered channel that already has a value
	ch1 := make(chan int, 3)
	ch1 <- 42
	select {
	case v := <-ch1:
		if v == 42 {
			fmt.Println("[TEST PASSED] Select receive from buffered channel.")
		} else {
			fmt.Printf("[TEST FAILED] Expected 42, got %v\n", v)
			return
		}
	default:
		fmt.Println("[TEST FAILED] Expected to receive from ch1, but default ran")
		return
	}

	// Test 3: Send to a buffered channel with room
	ch2 := make(chan int, 2)
	select {
	case ch2 <- 7:
		fmt.Println("[TEST PASSED] Select send to buffered channel.")
	default:
		fmt.Println("[TEST FAILED] Expected to send to ch2, but default ran")
		return
	}
	// Verify the value landed in the channel
	sent := <-ch2
	if sent == 7 {
		fmt.Println("[TEST PASSED] Sent value is retrievable.")
	} else {
		fmt.Printf("[TEST FAILED] Expected 7, got %v\n", sent)
		return
	}

	// Test 4: Multiple cases, pick the ready one (recv from ch3)
	ch3 := make(chan int, 1)
	ch3 <- 99
	ch4 := make(chan int, 0) // empty, would block on recv
	select {
	case a := <-ch3:
		if a == 99 {
			fmt.Println("[TEST PASSED] Multi-case select chose ready recv.")
		} else {
			fmt.Printf("[TEST FAILED] Expected 99, got %v\n", a)
			return
		}
	case b := <-ch4:
		fmt.Printf("[TEST FAILED] Should not have received from empty ch4, got %v\n", b)
		return
	}

	// Test 5: Default when nothing is ready
	ch5 := make(chan int, 0) // empty
	select {
	case v := <-ch5:
		fmt.Printf("[TEST FAILED] Should not have received, got %v\n", v)
		return
	default:
		fmt.Println("[TEST PASSED] Default ran when no case ready.")
	}

	fmt.Println("[TEST PASSED] All select tests passed.")
}