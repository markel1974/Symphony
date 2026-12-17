package tests

import (
	"fmt"
)

func producer(c chan int) {
	c <- 1
	c <- 2
	close(c)
}

func main() {
	fmt.Println("--- Running Test: Close Channel ---")

	// Test 1: Basic close and drain buffered values
	ch1 := make(chan int, 3)
	ch1 <- 10
	ch1 <- 20
	ch1 <- 30
	close(ch1)

	v1 := <-ch1
	v2 := <-ch1
	v3 := <-ch1

	// After draining, receive should return zero value
	v4 := <-ch1

	if v1 == 10 && v2 == 20 && v3 == 30 && v4 == 0 {
		fmt.Println("[TEST PASSED] Buffered channel close and drain works correctly.")
	} else {
		fmt.Printf("[TEST FAILED] Mismatch in buffered channel close/drain.\nGot: %v, %v, %v, %v\nExpected: 10, 20, 30, 0\n", v1, v2, v3, v4)
		return
	}

	// Test 2: Close with producer goroutine
	ch2 := make(chan int, 0)
	go producer(ch2)
	p1 := <-ch2
	p2 := <-ch2
	// Channel should be closed now, receive returns zero
	p3 := <-ch2

	if p1 == 1 && p2 == 2 && p3 == 0 {
		fmt.Println("[TEST PASSED] Producer close propagates to receiver.")
	} else {
		fmt.Printf("[TEST FAILED] Mismatch in producer close.\nGot: %v, %v, %v\nExpected: 1, 2, 0\n", p1, p2, p3)
		return
	}

	fmt.Println("[TEST PASSED] All close channel tests passed.")
}