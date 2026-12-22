package c64_pla_rev1

import "testing"

// TestWriteTriggersCount: one Add and one Remove bring the counter back to 0,
// so the PLA removes the write wrapper when the last trigger goes away.
func TestWriteTriggersCount(t *testing.T) {
	wt := NewWriteTriggers(0x10000)
	var hits int
	id1 := wt.Add(0xff00, func(uint16, uint8) { hits++ })
	id2 := wt.Add(0xff00, func(uint16, uint8) { hits++ })
	if wt.Len() != 2 {
		t.Fatalf("Len after 2 Add = %d, want 2", wt.Len())
	}
	wt.Exec(0xff00, 1)
	if hits != 2 {
		t.Fatalf("hits = %d, want 2", hits)
	}
	wt.Remove(0xff00, id1)
	wt.Remove(0xff00, id2)
	if wt.Len() != 0 {
		t.Fatalf("Len after removing all = %d, want 0", wt.Len())
	}
	wt.Exec(0xff00, 1)
	if hits != 2 {
		t.Fatalf("removed triggers still executed (hits = %d)", hits)
	}
}

// TestEmulatorIdOffByDefault: without a cartridge, $DFA0-$DFFF read open bus
// unless the emulator ID is enabled.
func TestEmulatorIdOffByDefault(t *testing.T) {
	const openBus = 0x42
	b := &PLA{
		vaSignals:     func() uint8 { return openBus },
		cartManIORead: func(uint16) (uint8, bool) { return 0, false },
		emulatorId:    NewEmulatorId(),
	}
	for _, addr := range []uint16{0xde00, 0xdf9f, 0xdfa0, 0xdffc, 0xdffe, 0xdfff} {
		if v := b.ReadPortIO(addr); v != openBus {
			t.Errorf("default: read $%04X = $%02X, want open bus $%02X", addr, v, openBus)
		}
	}
	b.SetEmulatorId(true)
	if !b.EmulatorIdEnabled() {
		t.Fatal("EmulatorIdEnabled = false after SetEmulatorId(true)")
	}
	if a, c := b.ReadPortIO(0xdfff), b.ReadPortIO(0xdfff); a == c || a|c != 0xff {
		t.Errorf("enabled: $DFFF = $%02X then $%02X, want $55/$AA alternating", a, c)
	}
	if v := b.ReadPortIO(0xdf9f); v != openBus {
		t.Errorf("enabled: read $DF9F = $%02X, want open bus", v)
	}
}
