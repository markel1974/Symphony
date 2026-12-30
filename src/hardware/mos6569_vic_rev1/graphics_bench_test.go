package mos6569

import (
	"testing"
)

// BenchmarkVICFrameNoSpritesTextStandard measures a full PAL frame (19,656 cycles) in standard text mode (XSCROLL=0).
func BenchmarkVICFrameNoSpritesTextStandard(b *testing.B) {
	vic := newBenchVIC(b, "none")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for c := 0; c < 63*palTotalRasterLines; c++ {
			vic.Emulate()
		}
	}
}

// BenchmarkVICFrameNoSpritesMulticolorScroll measures a full PAL frame in multicolor text mode with XSCROLL=3.
func BenchmarkVICFrameNoSpritesMulticolorScroll(b *testing.B) {
	vic := newBenchVIC(b, "none")
	vic.WriteRegister(0xd016, 0x18|0x03) // MCM=1, 40 cols, XSCROLL=3
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for c := 0; c < 63*palTotalRasterLines; c++ {
			vic.Emulate()
		}
	}
}

// BenchmarkGraphicsUnitRowIsolated measures 40 DrawForeground + Phase2 columns + 1 DrawDrain + Phase2 column directly.
func BenchmarkGraphicsUnitRowIsolated(b *testing.B) {
	vic := newBenchVIC(b, "none")
	gr := vic.graphics
	clx := vic.collisions
	gr.SetXScroll(0)
	gr.SetDisplayMode(0)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gr.ResetOffset()
		gr.baseOffset = 32
		for col := 0; col < 40; col++ {
			clx.NewColumn()
			gr.gfxData = uint8(col*0x35 + 0x5a)
			gr.charData = uint8(col)
			gr.colorData = uint8((col & 0x0e) | 1)
			gr.DrawForeground()
			gr.Phase2()
		}
		clx.NewColumn()
		gr.DrawDrain()
		gr.Phase2()
	}
}
