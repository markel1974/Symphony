package zx48_ram_rev1

import (
	"testing"

	"github.com/markel1974/symphony/src/references"
)

// TestRam_CPUAddressing verifies the RAM serves $4000-$FFFF with CPU
// addresses: the first and last byte of both banks, and the 48K size.
func TestRam_CPUAddressing(t *testing.T) {
	r := NewRam(nil, nil, "zx", 0)
	if err := r.Setup(); err != nil {
		t.Fatal(err)
	}
	var _ references.IZX48Ram = r
	var _ references.IFerrantiULARam = r

	for _, addr := range []uint16{0x4000, 0x7FFF, 0x8000, 0xFFFF} {
		v := uint8(addr>>8) ^ uint8(addr)
		r.Write(addr, v)
		if got := r.Read(addr); got != v {
			t.Errorf("$%04X: read $%02X, want $%02X", addr, got, v)
		}
	}
	if r.ram[0] != r.Read(0x4000) || r.ram[size-1] != r.Read(0xFFFF) {
		t.Error("storage not indexed by addr - $4000")
	}
	if r.Size() != 48*1024 {
		t.Errorf("Size = %d, want 49152", r.Size())
	}
}

// TestRam_ResetKeepsContent verifies a reset does not clear DRAM.
func TestRam_ResetKeepsContent(t *testing.T) {
	r := NewRam(nil, nil, "zx", 0)
	_ = r.Setup()
	r.Write(0x5800, 0x38)
	r.Reset()
	if got := r.Read(0x5800); got != 0x38 {
		t.Errorf("after Reset: $%02X, want $38", got)
	}
}
