package mos6569

import (
	"testing"

	"github.com/markel1974/symphony/src/config"
)

func newBenchVIC(b *testing.B, mode string) *VIC {
	b.Helper()
	frame := &testFrame{pix: make([]uint8, palTotalRasterLines*palLineWidth*RGBABytesPerPixel)}
	factory := &testFactory{frame: frame, cfg: config.New()}
	socket := &testSocket{}
	vic := NewVIC(nil, factory, "BENCH", 0)
	if err := vic.Setup(); err != nil {
		b.Fatalf("Setup: %v", err)
	}
	if err := vic.Bind(socket); err != nil {
		b.Fatalf("Bind: %v", err)
	}

	// Deterministic foreground & sprite patterns.
	x := uint32(7)
	rnd := func() uint8 {
		x = x*1103515245 + 12345
		return uint8(x >> 16)
	}
	for i := range socket.charRom {
		socket.charRom[i] = rnd()
	}
	for i := 0; i < 1000; i++ {
		socket.ram[0x0400+i] = rnd()
		socket.colorRam[i] = rnd() & 0x0f
	}
	for n := 0; n < 8; n++ {
		socket.ram[0x07f8+n] = uint8(0x80 + n)
		for i := 0; i < 63; i++ {
			socket.ram[0x2000+64*n+i] = 0xdb // dense non-transparent bits
		}
	}
	vic.WriteRegister(0xd018, 0x14)
	vic.WriteRegister(0xd011, 0x1b)
	vic.WriteRegister(0xd016, 0x08)
	vic.WriteRegister(0xd025, 0x03)
	vic.WriteRegister(0xd026, 0x04)

	switch mode {
	case "none":
		vic.WriteRegister(0xd015, 0x00)
	case "hires_spread":
		for n := 0; n < 8; n++ {
			xp := uint16(32 + n*36)
			vic.WriteRegister(0xd000+uint16(2*n), uint8(xp))
			vic.WriteRegister(0xd001+uint16(2*n), 100)
			if xp > 0xff {
				vic.WriteRegister(0xd010, vic.ReadRegister(0xd010)|(1<<n))
			}
			vic.WriteRegister(0xd027+uint16(n), uint8(1+n))
		}
		vic.WriteRegister(0xd015, 0xff)
	case "mc_expanded_overlap":
		for n := 0; n < 8; n++ {
			xp := uint16(80 + n*12) // heavy sprite-sprite & sprite-background overlap
			vic.WriteRegister(0xd000+uint16(2*n), uint8(xp))
			vic.WriteRegister(0xd001+uint16(2*n), 100)
			vic.WriteRegister(0xd027+uint16(n), uint8(1+n))
		}
		vic.WriteRegister(0xd01c, 0xff) // multicolor
		vic.WriteRegister(0xd01d, 0xff) // X-expanded (48 px wide)
		vic.WriteRegister(0xd017, 0xff) // Y-expanded (42 lines tall)
		vic.WriteRegister(0xd01b, 0xaa) // alternating priority
		vic.WriteRegister(0xd015, 0xff)
	}

	// Warm up 1 full PAL frame and stop right at line 100 (start of sprite band).
	for i := 0; i < 63*palTotalRasterLines; i++ {
		vic.Emulate()
		socket.cycle++
	}
	for !(vic.rasterY == 100 && vic.currPhi1.cycle == 2) {
		vic.Emulate()
		socket.cycle++
	}
	return vic
}

// BenchmarkSpritesBandHiresSpread measures 21 active sprite scanlines (21 * 63 = 1323 cycles) with 8 hires sprites.
func BenchmarkSpritesBandHiresSpread(b *testing.B) {
	vic := newBenchVIC(b, "hires_spread")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Run 1 full frame so the 21 sprite lines + 291 non-sprite lines are exercised repeatedly.
		for c := 0; c < 63*palTotalRasterLines; c++ {
			vic.Emulate()
		}
	}
}

// BenchmarkSpritesBandMCExpandedOverlap measures full PAL frames with 8 overlapping X/Y-expanded multicolor sprites (42 lines).
func BenchmarkSpritesBandMCExpandedOverlap(b *testing.B) {
	vic := newBenchVIC(b, "mc_expanded_overlap")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for c := 0; c < 63*palTotalRasterLines; c++ {
			vic.Emulate()
		}
	}
}

// BenchmarkSpritesUnitColumnsIsolated directly benchmarks DrawColumn + Phase2 across 48 visible columns with 8 overlapping sprites.
func BenchmarkSpritesUnitColumnsIsolated(b *testing.B) {
	vic := newBenchVIC(b, "mc_expanded_overlap")
	sp := vic.sprites
	clx := vic.collisions
	for n := uint8(0); n < 8; n++ {
		sp.sprites[n].latch.SetData(0, 0xdb)
		sp.sprites[n].latch.SetData(1, 0x6d)
		sp.sprites[n].latch.SetData(2, 0xb6)
	}
	sp.lineFlags = 0xff
	sp.latchMmc = 0xff
	sp.latchMxe = 0xff
	sp.latchMdp = 0xaa

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sp.spritesActive = 0
		for n := uint8(0); n < 8; n++ {
			sp.sprites[n].active = false
			sp.sprites[n].halted = false
			sp.sprites[n].sr.LoadData(sp.sprites[n].latch.GetData())
		}
		for col := 0; col < 48; col++ {
			clx.NewColumn()
			clx.foreground = 0x5a
			sp.DrawColumn(1, true, col*8)
			sp.Phase2()
		}
	}
}
