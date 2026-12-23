package mos6569

import "fmt"

const (
	textBufferCounterBits = 10
	textBufferLength      = 1 << textBufferCounterBits
	textBufferMask        = textBufferLength - 1
)

// TextBuffer stores text screen bytes for rendering and inspection.
type TextBuffer struct {
	textBuffer []byte
}

// NewTextBuffer creates a text buffer sized for the given raster height and column count.
func NewTextBuffer() *TextBuffer {
	return &TextBuffer{
		textBuffer: make([]uint8, textBufferLength),
	}
}

// Set stores v at index i in the text buffer.
func (gr *TextBuffer) Set(i uint16, v byte) {
	gr.textBuffer[i&textBufferMask] = v
}

// Get returns the byte stored at index i in the text buffer.
func (gr *TextBuffer) Get(i uint16) byte {
	return gr.textBuffer[i]
}

// Retrieve returns the text buffer bytes.
func (gr *TextBuffer) Retrieve() []byte {
	return gr.textBuffer
}

// Print writes the buffer contents to standard output, inserting a newline every 40 characters.
func (gr *TextBuffer) Print() {
	for x, v := range gr.textBuffer {
		if (x % 40) == 0 {
			fmt.Println()
		}
		fmt.Printf("%c", v)
	}
	fmt.Println()
}
