package ferranti_ula_rev1

import (
	"github.com/markel1974/symphony/src/references"
)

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
	scale        = 4   // horizontal scale factor
	// lineBytes is the number of RGBA bytes of one rendered scanline
	// (1 byte per channel, 4 channels per pixel, scale px per logical px).
	lineBytes = scanlinePx * 4 * scale
)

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

// Border color helpers: the 3-bit border value maps to the same color
// encoding as the palette (design.md: bit0=blue, bit1=red, bit2=green,
// level 0xD8).
func borderR(v uint8) uint8 {
	if v&2 == 2 {
		return 0xD8
	}
	return 0
}

func borderG(v uint8) uint8 {
	if v&4 == 4 {
		return 0xD8
	}
	return 0
}

func borderB(v uint8) uint8 {
	if v&1 == 1 {
		return 0xD8
	}
	return 0
}

// fillScanline fills the buffer with the given packed RGBA color.
func fillScanline(buf []uint8, color uint32) {
	r := byte(color)
	g := byte(color >> 8)
	b := byte(color >> 16)
	a := byte(color >> 24)
	for i := 0; i < len(buf); i += 4 {
		buf[i] = r
		buf[i+1] = g
		buf[i+2] = b
		buf[i+3] = a
	}
}

// RasterBeam renders one scanline at a time, driven by the T-state machine.
type RasterBeam struct {
	ula *ULA

	// Display output
	display references.IDisplayBuffer

	// Static LUTs (built once at Setup)
	vRamBitmapAddr [videoHeight][attrsPerLine]uint16
	vRamAttrAddr   [videoHeight][attrsPerLine]uint16
	palette        [16]uint32 // packed RGBA (R,G,B,A little-endian in memory)

	// Per-scanline render buffer (RGBA, 352 px * 4 channels * scale)
	scanlineBuf [scanlinePx * 4 * scale]uint8

	// Current position
	line     int // 0..311 (V counter domain)
	col      int // 0..31 attribute column within the line
	lastAttr uint8

	// Dirty tracking
	lineDirty bool
}

// NewRasterBeam creates the raster engine and builds the static LUTs.
func NewRasterBeam(ula *ULA) *RasterBeam {
	r := &RasterBeam{ula: ula}
	r.buildLUTs()
	return r
}

// buildLUTs precomputes the VRAM address permutation and the palette.
func (r *RasterBeam) buildLUTs() {
	// Palette: PAL 16-color ZX Spectrum, built via paletteColor so the
	// static table and the on-the-fly helper can never diverge.
	// Index: bit 3 = bright, bit 2 = green, bit 1 = red, bit 0 = blue.
	for i := 0; i < 16; i++ {
		r.palette[i] = paletteColor(uint8(i))
	}

	// VRAM address permutation LUTs (design.md §4.3).
	//
	// BitmapAddr(y, col) = 0x4000 | ((y & 0xC0) << 5) | ((y & 0x07) << 8) |
	//                       ((y & 0x38) << 2) | col
	// AttrAddr(y, col)   = 0x5800 | ((y >> 3) << 5) | col
	for y := 0; y < videoHeight; y++ {
		for x := 0; x < attrsPerLine; x++ {
			// Bitmap: 0 1 0 | Y7 Y6 | Y2 Y1 Y0 | Y5 Y4 Y3 | X4 X3 X2 X1 X0
			bitmap := uint16(y&0xC0)<<5 | uint16(y&0x07)<<8 |
				uint16(y&0x38)<<2 | uint16(x)
			r.vRamBitmapAddr[y][x] = 0x4000 | bitmap

			// Attributes: linear layout.
			r.vRamAttrAddr[y][x] = 0x5800 | uint16(y>>3)<<5 | uint16(x)
		}
	}
}

// packRGBA packs four 8-bit channels into a uint32 in memory order
// R,G,B,A (little-endian) so that writing the uint32 to a byte slice
// yields the correct RGBA byte stream.
func packRGBA(r8, g8, b8, a8 uint8) uint32 {
	return uint32(r8) | uint32(g8)<<8 | uint32(b8)<<16 | uint32(a8)<<24
}

// StartFrame resets the per-frame render state.
func (r *RasterBeam) StartFrame() {
	r.line = 0
	r.col = 0
}

// Reset restores the raster engine to its power-on state.
func (r *RasterBeam) Reset() {
	r.StartFrame()
	r.lastAttr = 0
	r.lineDirty = false
}

// RenderLine renders one full scanline (all 32 attribute columns) and
// commits it to the display buffer. Called once per visible scanline by the
// T-state machine when the raster reaches the end of a line.
func (r *RasterBeam) RenderLine() {
	if r.line >= videoHeight {
		return
	}
	// Border color for this line (from $FE write).
	border := r.ula.borderColor & 0x07
	borderRGBA := packRGBA(borderR(border), borderG(border), borderB(border), 0xFF)

	// Clear the scanline buffer with the border color.
	fillScanline(r.scanlineBuf[:], borderRGBA)

	// Render the 256 active pixels: 32 attribute bytes * 8 px each.
	for x := 0; x < attrsPerLine; x++ {
		attr := r.ula.Read(r.vRamAttrAddr[r.line][x])
		bitmap := r.ula.Read(r.vRamBitmapAddr[r.line][x])
		r.renderAttrByte(x, attr, bitmap, borderRGBA)
	}

	// Commit to the display buffer at the current line offset.
	if r.display != nil {
		r.display.SetArray(r.line*lineBytes, r.scanlineBuf[:lineBytes], lineBytes)
	}
}

// renderAttrByte renders one attribute byte (8 pixels) at column x into the
// scanline buffer, applying the horizontal scale factor.
//
// Flash (design.md §4.3): when the flash bit (bit 7) is set and the ULA
// flash phase is active, ink and paper are swapped for the whole attribute
// (a 16-frame period, half of it inverted).
func (r *RasterBeam) renderAttrByte(x int, attr uint8, bitmap uint8, borderRGBA uint32) {
	// Ink: bits 0..2, paper: bits 3..5, bright: bit 6, flash: bit 7.
	ink := attr & 0x07
	paper := (attr >> 3) & 0x07
	bright := (attr >> 6) & 0x01
	flash := (attr >> 7) & 0x01

	// Flash active: swap ink and paper colors.
	if flash == 1 && r.ula.flashActive {
		ink, paper = paper, ink
	}

	inkRGBA := paletteColor(ink | bright<<3)
	paperRGBA := paletteColor(paper | bright<<3)

	for px := 0; px < 8; px++ {
		bit := (bitmap >> uint(7-px)) & 1
		color := paperRGBA
		if bit == 1 {
			color = inkRGBA
		}
		// Write `scale` pixels of this color.
		base := (x*8 + px) * scale * 4
		for s := 0; s < scale; s++ {
			off := base + s*4
			r.scanlineBuf[off] = byte(color)
			r.scanlineBuf[off+1] = byte(color >> 8)
			r.scanlineBuf[off+2] = byte(color >> 16)
			r.scanlineBuf[off+3] = byte(color >> 24)
		}
	}
}
