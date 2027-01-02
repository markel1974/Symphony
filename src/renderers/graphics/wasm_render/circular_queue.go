// file: wasm_render/circular_queue_wasm.go

package wasm_render

import (
	"fmt"
	"sync/atomic"
)

const (
	// Indices in the control block (a uint32 array)
	headControlIndex = 0 // Write index (head)
	tailControlIndex = 1 // Read index (tail)
)

// CircularQueueWasm manages the ring buffer logic on shared memory.
type CircularQueueWasm struct {
	control   *[]uint32  // Pointer to the control section (head/tail) of the SharedArrayBuffer
	data      *[]float32 // Pointer to the data section of the SharedArrayBuffer
	capacity  uint32     // Total buffer capacity in chunks
	chunkSize int        // Size of a single chunk in samples
}

func NewCircularQueueWasm(control *[]uint32, data *[]float32, capacity uint32, chunkSize int) *CircularQueueWasm {
	return &CircularQueueWasm{
		control:   control,
		data:      data,
		capacity:  capacity,
		chunkSize: chunkSize,
	}
}

// Push adds a chunk to the shared buffer. Called by the producer (Go).
func (q *CircularQueueWasm) Push(chunk *[]float32) bool {
	head := atomic.LoadUint32(&(*q.control)[headControlIndex])
	tail := atomic.LoadUint32(&(*q.control)[tailControlIndex])
	nextHead := (head + 1) % q.capacity
	if nextHead == tail {
		fmt.Println("WASM Audio: Ring buffer full, dropping frame!")
		return false // Buffer full
	}
	offset := int(head) * q.chunkSize
	copy((*q.data)[offset:], *chunk)
	// Update the head index atomically, making it visible to JS
	atomic.StoreUint32(&(*q.control)[headControlIndex], nextHead)
	return true
}
