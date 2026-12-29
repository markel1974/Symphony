package ferranti_ula_rev1

// Video geometry (PAL ZX Spectrum):
//   - 69888 T-states per frame, 224 T-states per scanline.
//   - 312 total lines, 192 visible lines.
//   - 8 pixels per byte of bitmap, 32 attribute bytes per line, 192 lines.
//   - Display: 256x192 logical, rendered at 4x horizontal scale:
//     352 px wide (256 active + 48 border left + 48 border right),
//     4 RGBA bytes per px => lineBytes bytes per scanline.
//
// VRAM addressing (hardware permutation, design.md §4.3):
//
//	BitmapAddr(y, col) = 0x4000 | ((y & 0xC0) << 5) | ((y & 0x07) << 8) |
//	                      ((y & 0x38) << 2) | col        (range $4000..$57FF)
//	AttrAddr(y, col)   = 0x5800 | ((y >> 3) << 5) | col  (range $5800..$5AFF)
//
// i.e. the bitmap bit layout of the 15-bit address:
//
//	bits 14..13 = Y7 Y6   (screen half: top/bottom 64 lines)
//	bits 12..10 = Y2 Y1 Y0
//	bits 9..7   = Y5 Y4 Y3
//	bits 6..2   = X4..X0 (attribute column)
//	bits 1..0   = 0

const (
	videoWidth   = 256
	videoHeight  = 192
	attrsPerLine = 32
	scanlinePx   = 352 // 256 active + 48 border left + 48 border right
	leftBorderPx = 48  // border columns on the left (design.md §5.2)
	scale        = 4   // horizontal scale factor
	// lineBytes is the number of RGBA bytes of one rendered scanline (1 byte per channel, 4 channels per pixel, scale px per logical px).
	lineBytes = scanlinePx * 4 * scale
)

// Emissione del bordo per T-state (design.md §5.2). Ogni T-state produce 2
// pixel; borderX[hcT] è la x logica del primo dei due (-1 = nessun pixel di
// bordo in quel T-state). Le righe paper e le righe di bordo differiscono
// solo nella regione hcT 4..131, che sulle righe paper è emessa da
// FetchPhase.
//
//	hcT 204..223: bordo SX della riga successiva, x = 0..39
//	hcT   0..3  : bordo SX, x = 40..47
//	hcT   4..131: (solo righe di bordo) x = 48..303
//	hcT 132..155: bordo DX, x = 304..351; a fine hcT 155 CommitLine
//	hcT 156..203: HBlank/HSync, nessuna emissione
const commitHC = 155

var _borderXPaper, _borderXBlank = buildBorderX()

func buildBorderX() (paper, blank [hcMax]int16) {
	for hcT := 0; hcT < hcMax; hcT++ {
		x := int16(-1)
		switch {
		case hcT <= 3:
			x = int16(40 + hcT*2)
		case hcT >= 132 && hcT <= 155:
			x = int16(304 + (hcT-132)*2)
		case hcT >= 204:
			x = int16((hcT - 204) * 2)
		}
		paper[hcT] = x
		blank[hcT] = x
		if hcT >= 4 && hcT <= 131 {
			blank[hcT] = int16(48 + (hcT-4)*2)
		}
	}
	return paper, blank
}

// packRGBA packs four 8-bit channels into a uint32 in memory order
// R,G,B,A (little-endian) so that writing the uint32 to a byte slice
// yields the correct RGBA byte stream.
func packRGBA(r8, g8, b8, a8 uint8) uint32 {
	return uint32(r8) | uint32(g8)<<8 | uint32(b8)<<16 | uint32(a8)<<24
}

// paletteColor returns the packed RGBA for a ZX color index.
// Design.md §4.3 bit order: bit0=blue, bit1=red, bit2=green, bit3=bright.
// Levels: 0x00 (off), 0xD8 (normal), 0xFF (bright). Black stays black
// even with the bright bit set (design decision).
func paletteColor(idx uint8) uint32 {
	blue := idx & 1
	red := (idx >> 1) & 1
	green := (idx >> 2) & 1
	bright := (idx >> 3) & 1

	level := uint8(0xD8)
	if bright == 1 {
		level = 0xFF
	}

	ri := uint8(0)
	gi := uint8(0)
	bi := uint8(0)
	if red == 1 {
		ri = level
	}
	if green == 1 {
		gi = level
	}
	if blue == 1 {
		bi = level
	}
	// Black (no color bits): black even with bright set.
	return packRGBA(ri, gi, bi, 0xFF)
}

// zxPalette is the static 16-colour LUT (packed RGBA), built once from
// paletteColor so the table and the helper can never diverge.
// Index: bit 3 = bright, bit 2 = green, bit 1 = red, bit 0 = blue. The
// border uses entries 0..7 (border is never bright).
var zxPalette = func() (p [16]uint32) {
	for i := range p {
		p[i] = paletteColor(uint8(i))
	}
	return p
}()
