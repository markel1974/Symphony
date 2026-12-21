package drivers

import (
	"io"

	"github.com/markel1974/symphony/src/kernel/interfaces"
)

type KeyboardTerminal struct {
	reader   io.Reader
	terminal interfaces.ITerminal
	// pending holds keys decoded from a previously read chunk that have not yet
	// been delivered to the caller. ScanKey drains this queue first so that a
	// single multi-byte read is delivered one key at a time across successive
	// calls, matching the kernel's expectation of one MessageRead per key.
	pending []interfaces.ScanKey
}

func NewKeyboardTerminal(reader io.Reader, terminal interfaces.ITerminal) *KeyboardTerminal {
	return &KeyboardTerminal{
		reader:   reader,
		terminal: terminal,
	}
}

// ScanKey returns the next key from the input stream. It reads a chunk of bytes
// from the underlying reader, decodes every key contained in that chunk via the
// terminal's ScanChunk method, and queues them. Each call delivers one queued
// key; when the queue is empty a new chunk is read. This prevents multi-byte
// reads (such as a full command line terminated by the enter key) from being
// truncated to their first key, which previously caused the remaining bytes to
// be silently discarded.
func (c *KeyboardTerminal) ScanKey(readBuffer []byte) (interfaces.KeyType, rune, error) {
	// Deliver any keys left over from a previous chunk first.
	if len(c.pending) > 0 {
		k := c.pending[0]
		c.pending = c.pending[1:]
		return k.Kind, k.Key, nil
	}

	n, err := c.reader.Read(readBuffer)
	if err != nil {
		return interfaces.KeyTypeNone, 0, err
	}
	if n == 0 {
		return interfaces.KeyTypeNone, 0, nil
	}

	// Decode every key in the chunk that was actually read.
	c.pending = c.terminal.ScanChunk(readBuffer[:n])
	if len(c.pending) == 0 {
		return interfaces.KeyTypeNone, 0, nil
	}

	k := c.pending[0]
	c.pending = c.pending[1:]
	return k.Kind, k.Key, nil
}
