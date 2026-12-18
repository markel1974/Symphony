//go:build ignore

package tests

import (
	"fmt"
)

func producer(c chan int) {
	c <- 1
	c <- 2
	close(c)
}

func delayedCloser(done chan int) {
	sum := 0
	for i := 0; i < 50; i++ {
		sum = sum + i
	}
	close(done)
}

func waitForBroadcast(done chan int, ack chan int) {
	v := <-done
	if v != 0 {
		panic("expected zero value on broadcast close")
	}
	ack <- 1
}

func blockedSenderRecover(ch chan int, result chan int) {
	defer func() {
		r := recover()
		if r != nil {
			result <- 1
		} else {
			result <- 0
		}
	}()
	// Will block until main closes ch, then wake and panic ("send on closed channel").
	ch <- 99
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
		panic("producer close mismatch")
	}

	// Test 3: Broadcast close wakes multiple already-blocked receivers
	done := make(chan int, 0)
	ack := make(chan int, 2)
	go waitForBroadcast(done, ack)
	go waitForBroadcast(done, ack)
	go delayedCloser(done)

	mainDone := <-done
	a1 := <-ack
	a2 := <-ack
	if mainDone == 0 && a1 == 1 && a2 == 1 {
		fmt.Println("[TEST PASSED] Broadcast close wakes all blocked receivers.")
	} else {
		panic("broadcast close failed to wake receivers")
	}

	// Test 4: Closing a channel wakes a blocked sender and panics (recoverable)
	unbuf := make(chan int, 0)
	res := make(chan int, 1)
	go blockedSenderRecover(unbuf, res)
	// Spin briefly so blockedSenderRecover enters sendQueue before close(unbuf)
	spin := 0
	for i := 0; i < 40; i++ {
		spin = spin + i
	}
	close(unbuf)
	recoveredOk := <-res
	if recoveredOk == 1 {
		fmt.Println("[TEST PASSED] Close woke blocked sender with recoverable panic.")
	} else {
		panic("blocked sender did not panic/recover on close")
	}

	fmt.Println("[TEST PASSED] All close channel tests passed.")
}
