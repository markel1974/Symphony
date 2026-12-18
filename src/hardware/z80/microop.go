package z80

// microop.go — micro-op infrastructure for the cycle-accurate core.
//
// Following the mos6510_rev1 design pattern: every instruction is a chain of
// micro-ops stored in cpu.next; Emulate() executes one micro-op per call.
// Each micro-op performs exactly one bus cycle (fetch, read or write) and
// then chains to the next micro-op, or back to the decoder instOpINI when the
// instruction is complete.

// microop describes one opcode: its base T-state cost and the number of
// operand bytes to consume after the opcode byte.
type microop struct {
	tstates int // base T-state cost (excluding extra cycles for page crosses etc.)
	bytes   int // additional operand bytes after the opcode (0 = none)
}

// opTables maps every opcode (main, CB, ED) to its micro-op descriptor.
var opTables = [3][256]microop{}

func init() {
	initMainTable()
	initCBTable()
	initEDTable()
}
