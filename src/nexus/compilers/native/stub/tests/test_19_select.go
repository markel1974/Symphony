//go:build ignore

package tests

import (
	"fmt"
)

func delayedSend(ch chan int, val int) {
	sum := 0
	for i := 0; i < 40; i++ {
		sum = sum + i
	}
	ch <- val
}

func delayedCloseSelect(ch chan int) {
	sum := 0
	for i := 0; i < 40; i++ {
		sum = sum + i
	}
	close(ch)
}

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
		panic("unexpected recv from ch5")
	default:
		fmt.Println("[TEST PASSED] Default ran when no case ready.")
	}

	// Test 6: Blocking multi-channel select cleans up sibling wait queues on wake
	chA := make(chan int, 0)
	chB := make(chan int, 0)
	go delayedSend(chA, 777)
	select {
	case gotA := <-chA:
		if gotA != 777 {
			panic("expected 777 from chA")
		}
	case gotB := <-chB:
		fmt.Printf("[TEST FAILED] Unexpected recv from chB: %v\n", gotB)
		panic("unexpected recv from chB")
	}
	// Crucial check: chB must have NO stale receiver left in its recvQueue!
	// A non-blocking send with default must hit default rather than thinking a receiver is waiting.
	select {
	case chB <- 123:
		panic("stale waiter left in chB recvQueue after select exited")
	default:
		fmt.Println("[TEST PASSED] Sibling wait queue cleaned synchronously on wake.")
	}

	// Test 7: Blocking multi-channel select woken by close() on one channel
	chC := make(chan int, 0)
	chD := make(chan int, 0)
	go delayedCloseSelect(chD)
	select {
	case <-chC:
		panic("unexpected recv from chC")
	case zeroVal := <-chD:
		if zeroVal != 0 {
			panic("expected zero value from closed chD")
		}
		fmt.Println("[TEST PASSED] Blocking select woken by channel close.")
	}

	// Test 8: Pseudo-random fairness when multiple cases are simultaneously ready
	fairA := make(chan int, 64)
	fairB := make(chan int, 64)
	for i := 0; i < 40; i++ {
		fairA <- 1
		fairB <- 2
	}
	countA := 0
	countB := 0
	for i := 0; i < 40; i++ {
		select {
		case <-fairA:
			countA = countA + 1
		case <-fairB:
			countB = countB + 1
		}
	}
	if countA == 0 || countB == 0 {
		panic("select fairness failed: one ready case starved completely")
	}
	fmt.Println("[TEST PASSED] Pseudo-random fairness observed across ready cases.")

	fmt.Println("[TEST PASSED] All select tests passed.")
}
