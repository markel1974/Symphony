package testbench

import (
	"strings"
	"testing"
)

// TestMachineBoots: the C64 reaches READY and the cycle rate is PAL
// (one board.Emulate per cycle, 19656 cycles per frame).
func TestMachineBoots(t *testing.T) {
	m, err := newMachine()
	if err != nil {
		t.Fatal(err)
	}
	m.run(3_000_000)
	text := screenText(m.board.GetText())
	if !strings.Contains(text, "READY") {
		t.Fatalf("no READY on screen:\n%s", text)
	}
	if m.frames < 150 || m.frames > 155 {
		t.Errorf("%d frames in 3M cycles, want ~152 (PAL)", m.frames)
	}
}
