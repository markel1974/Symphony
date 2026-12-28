package ferranti_ula_rev1

import (
	"testing"
)

// Nota: i test deterministici del sequencer fetch (schedule T-state per
// T-state di indirizzo VRAM, valore fetchato e FloatingBus) vivono in
// video_unit_fetch_test.go.

// TestVideoUnit_Reset verifica che il reset azzeri correttamente lo stato.
func TestVideoUnit_Reset(t *testing.T) {
	u := newTestULA()

	// Esegui qualche T-state per generare fetch
	for i := 0; i < 100; i++ {
		u.Emulate()
	}

	// Reset
	u.videoUnit.Reset()

	// Verifica stato azzerato
	fetches, attrFetches, bitmapFetches := u.videoUnit.GetFetchStats()
	if fetches != 0 || attrFetches != 0 || bitmapFetches != 0 {
		t.Errorf("Reset non ha azzerato i contatori: fetch=%d, attr=%d, bitmap=%d",
			fetches, attrFetches, bitmapFetches)
	}

	// Verifica latch azzerati
	if u.videoUnit.bitmapLatch != 0xFF {
		t.Errorf("bitmapLatch non resettato: got %02X, want FF", u.videoUnit.bitmapLatch)
	}
	if u.videoUnit.attrLatch != 0xFF {
		t.Errorf("attrLatch non resettato: got %02X, want FF", u.videoUnit.attrLatch)
	}
}

// TestULA_VRAMAddresses verifica che gli indirizzi VRAM siano calcolati correttamente.
func TestULA_VRAMAddresses(t *testing.T) {
	u := newTestULA()

	tests := []struct {
		y          uint16
		col        uint16
		bitmapAddr uint16
		attrAddr   uint16
	}{
		{0, 0, 0x4000, 0x5800},
		{0, 31, 0x401F, 0x581F},
		{1, 0, 0x4100, 0x5800},
		{8, 0, 0x4020, 0x5820},
		{64, 0, 0x4800, 0x5900},
		{128, 0, 0x5000, 0x5A00},
		{191, 31, 0x57FF, 0x5AFF},
	}

	for _, tt := range tests {
		bitmapAddr := u.bitmapAddress(tt.y, tt.col)
		attrAddr := u.attributeAddress(tt.y, tt.col)

		if bitmapAddr != tt.bitmapAddr {
			t.Errorf("bitmapAddress(%d, %d): got %04X, want %04X",
				tt.y, tt.col, bitmapAddr, tt.bitmapAddr)
		}
		if attrAddr != tt.attrAddr {
			t.Errorf("attributeAddress(%d, %d): got %04X, want %04X",
				tt.y, tt.col, attrAddr, tt.attrAddr)
		}
	}
}
