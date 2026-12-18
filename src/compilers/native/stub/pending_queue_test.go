package stub

import (
	"testing"
)

func TestPendingQueueWith8Cores(t *testing.T) {
	src := `package main

func computeWorker(id int, out chan int) {
	acc := 0
	for j := 0; j < 10; j++ {
		acc = acc + j
	}
	out <- id
}

func main() {
	out := make(chan int, 64)
	for i := 1; i <= 64; i++ {
		go computeWorker(i, out)
	}
	sum := 0
	for i := 1; i <= 64; i++ {
		v := <-out
		sum = sum + v
	}
	if sum != 2080 {
		panic("unexpected sum from 64 queued workers")
	}
}
`
	fi := &FileInfo{Name: "pending_8_cores.go", Data: []byte(src)}
	l := NewLauncher(false)
	if err := l.Setup("native", []*FileInfo{fi}); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if _, err := l.Exec("main", nil); err != nil {
		t.Fatalf("exec failed: %v", err)
	}
	if got := l.VM().AllocatedCores(); got != 8 {
		t.Fatalf("expected strictly 8 allocated cores for 64 non-blocking workers, got %d", got)
	}
	if peak := l.VM().PeakPendingActions(); peak == 0 {
		t.Fatalf("expected pending action queue to absorb saturated goroutines, got peak=0")
	}
	if rem := l.VM().PendingActions(); rem != 0 {
		t.Fatalf("expected 0 remaining pending actions after completion, got %d", rem)
	}
}

func TestSpawn500GoroutinesNoStackLeak(t *testing.T) {
	src := `package main

func addThree(a int, b int, c int, out chan int) {
	out <- a + b + c
}

func main() {
	out := make(chan int, 500)
	// 500 spawns * 4 stack items (fn + 3 args) = 2000 > stackSize (1024);
	// verifies async calls pop their arguments and queue cleanly on 8 cores.
	for i := 1; i <= 500; i++ {
		go addThree(i, 1, 2, out)
	}
	total := 0
	for i := 1; i <= 500; i++ {
		v := <-out
		total = total + v
	}
	// sum(1..500) + 500*3 = 125250 + 1500 = 126750
	if total != 126750 {
		panic("unexpected total from 500 goroutines")
	}
}
`
	fi := &FileInfo{Name: "pending_500_goroutines.go", Data: []byte(src)}
	l := NewLauncher(false)
	if err := l.Setup("native", []*FileInfo{fi}); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if _, err := l.Exec("main", nil); err != nil {
		t.Fatalf("exec failed: %v", err)
	}
	if got := l.VM().AllocatedCores(); got < 2 || got > 8 {
		t.Fatalf("expected between 2 and 8 allocated cores for 500 workers, got %d", got)
	}
}

func TestPendingProducerUnblocksSaturatedCores(t *testing.T) {
	src := `package main

func waiter(gate chan int, ack chan int, id int) {
	<-gate
	ack <- id
}

func unblocker(gate chan int) {
	close(gate)
}

func main() {
	gate := make(chan int, 0)
	ack := make(chan int, 16)
	// Spawn 12 waiters first (saturating all 8 cores and queuing the rest),
	// then queue the unblocker at the tail of pendingActions, then block main.
	for i := 1; i <= 12; i++ {
		go waiter(gate, ack, i)
	}
	go unblocker(gate)

	sum := 0
	for i := 1; i <= 12; i++ {
		v := <-ack
		sum = sum + v
	}
	if sum != 78 {
		panic("unexpected sum after queued unblocker")
	}
}
`
	fi := &FileInfo{Name: "pending_producer_barrier.go", Data: []byte(src)}
	l := NewLauncher(false)
	if err := l.Setup("native", []*FileInfo{fi}); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if _, err := l.Exec("main", nil); err != nil {
		t.Fatalf("exec failed: %v", err)
	}
}
