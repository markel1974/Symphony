//go:build ignore

package tests

import (
	"fmt"
)

func scaleWorker(id int, start chan int, out chan int) {
	<-start
	out <- id
}

func main() {
	fmt.Println("--- Running Test: Goroutines Dynamic Scaling ---")

	// Wave 1: 32 simultaneously active goroutines (main + 32 workers = 33 concurrent cores)
	start1 := make(chan int, 0)
	out1 := make(chan int, 32)
	for i := 1; i <= 32; i++ {
		go scaleWorker(i, start1, out1)
	}
	// Release all 32 blocked workers simultaneously via broadcast close
	close(start1)

	sum1 := 0
	for i := 1; i <= 32; i++ {
		v := <-out1
		sum1 = sum1 + v
	}
	// 1 + 2 + ... + 32 = 528
	if sum1 != 528 {
		fmt.Printf("[TEST FAILED] Expected sum 528 from 32 goroutines, got %v\n", sum1)
		panic("32-goroutine wave sum mismatch")
	}
	fmt.Println("[TEST PASSED] 32 concurrent goroutines scaled and synchronized correctly.")

	// Wave 2: 64 more concurrent goroutines (reusing the 32 pooled cores + growing by 32)
	start2 := make(chan int, 0)
	out2 := make(chan int, 64)
	for i := 1; i <= 64; i++ {
		go scaleWorker(i, start2, out2)
	}
	close(start2)

	sum2 := 0
	for i := 1; i <= 64; i++ {
		v := <-out2
		sum2 = sum2 + v
	}
	// 1 + 2 + ... + 64 = 2080
	if sum2 != 2080 {
		fmt.Printf("[TEST FAILED] Expected sum 2080 from 64 goroutines, got %v\n", sum2)
		panic("64-goroutine wave sum mismatch")
	}
	fmt.Println("[TEST PASSED] 64 concurrent goroutines recycled pooled cores and scaled cleanly.")

	fmt.Println("[TEST PASSED] All goroutine scaling tests passed.")
}
