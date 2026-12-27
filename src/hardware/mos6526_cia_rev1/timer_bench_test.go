package mos6526

import "testing"

func newBenchCIA(b *testing.B) *CIA {
	b.Helper()
	cia := NewCIA(nil, nil, "bench", 0)
	if err := cia.Setup(); err != nil {
		b.Fatalf("Setup failed: %v", err)
	}
	if err := cia.Bind(newMockCIASocket()); err != nil {
		b.Fatalf("Bind failed: %v", err)
	}
	cia.Reset()
	return cia
}

// BenchmarkCIAEmulateRunning: Timer A continuous (latch $4025, like the KERNAL 60 Hz IRQ),
// Timer B cascaded on Timer A underflows, IRQ enabled.
func BenchmarkCIAEmulateRunning(b *testing.B) {
	cia := newBenchCIA(b)
	cia.WriteRegister(0x04, 0x25)
	cia.WriteRegister(0x05, 0x40)
	cia.WriteRegister(0x06, 0xff)
	cia.WriteRegister(0x07, 0xff)
	cia.WriteRegister(0x0d, 0x83)
	cia.WriteRegister(0x0e, 0x11) // start + force load, Phi2
	cia.WriteRegister(0x0f, 0x51) // start + force load, count Timer A underflows
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cia.Emulate()
	}
}

// BenchmarkCIAEmulateIdle: both timers stopped.
func BenchmarkCIAEmulateIdle(b *testing.B) {
	cia := newBenchCIA(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cia.Emulate()
	}
}
