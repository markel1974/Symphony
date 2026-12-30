package mos6569

import (
	"strings"

	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

const (
	RGBAIndexRed      = 0
	RGBAIndexGreen    = 1
	RGBAIndexBlue     = 2
	RGBAIndexAlpha    = 3
	RGBABytesPerPixel = 4
)

const (
	colorMax            = 0xf
	paletteSize         = 1 << 8
	standardIndexSize   = 1 << 8
	multicolorIndexSize = 1 << 8
	// pixelsMax/pixelsMask: capacity of the pixel buffer (power of two), so
	// the pixel index can be masked and the compiler elides the bounds check.
	pixelsMax  = (1 << 10) - 1 // 1023: scanline pixels for PAL/NTSC
	pixelsMask = pixelsMax
	// scanlineMax: fixed capacity of the scanline buffer in bytes (pixelsMax+1
	// RGBA pixels), power of two, so the byte GetOffset can be masked and the
	// bounds check elided.
	scanlineMax  = (pixelsMax+1)*RGBABytesPerPixel - 1
	scanlineMask = scanlineMax
	// colorRegSize/colorRegMask: capacity of cregs (color sources), power of
	// two so the register index can be masked and the bounds check elided.
	colorRegSize = 1 << 5
	colorRegMask = colorRegSize - 1
)

type Palette [RGBABytesPerPixel][16]uint8

// Color sources. A pixel passed to the beam carries its source in the high
// nibble: 0 for colors that do not come from a color register (color RAM,
// video matrix, constants; the color is the low nibble), otherwise the color
// register, resolved by the color resolution stage of the beam (VICE
// vicii-draw-cycle.c, pixel_buffer/cregs).
const (
	srcLiteral = iota
	srcB0C                                  // $D021
	srcB1C                                  // $D022
	srcB2C                                  // $D023
	srcB3C                                  // $D024
	srcMM0                                  // $D025
	srcMM1                                  // $D026
	srcSprite0                              // $D027..$D02E: srcSprite0 + sprite number
	srcEC      = srcSprite0 + spritesNumber // $D020
)

// colorRegisters: number of color sources resolved by the beam (srcXXX).
const colorRegisters = srcEC + 1

// sourced returns the color value of register src holding color data.
//
//go:nosplit
func sourced(src uint8, data uint8) uint8 {
	return data&colorMax | src<<4
}

var PaletteBright = Palette{
	{0x00, 0xff, 0x99, 0x00, 0xcc, 0x44, 0x11, 0xff, 0xaa, 0x66, 0xff, 0x40, 0x80, 0x66, 0x77, 0xc0},
	{0x00, 0xff, 0x00, 0xff, 0x00, 0xcc, 0x00, 0xff, 0x55, 0x33, 0x66, 0x40, 0x80, 0xff, 0x77, 0xc0},
	{0x00, 0xff, 0x00, 0xcc, 0xcc, 0x44, 0x99, 0x00, 0x00, 0x00, 0x66, 0x40, 0x80, 0x66, 0xff, 0xc0},
	{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
}

var PaletteOriginal = Palette{
	{0x00, 0xfc, 0x80, 0x87, 0x82, 0x6e, 0x39, 0xdc, 0x8a, 0x52, 0xb7, 0x52, 0x7d, 0xbb, 0x79, 0xaf},
	{0x00, 0xfc, 0x41, 0xc3, 0x46, 0xa9, 0x2d, 0xe9, 0x5c, 0x40, 0x79, 0x52, 0x7d, 0xf9, 0x6c, 0xaf},
	{0x00, 0xfc, 0x32, 0xd2, 0xb4, 0x39, 0xa3, 0x6c, 0x22, 0x03, 0x6a, 0x52, 0x7d, 0x83, 0xea, 0xaf},
	{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
}

// RasterBeam is a structure used to manage raster-based rendering with support for color palettes and scanline operations.
type RasterBeam struct {
	*component.BaseComponent
	reflect            *RasterBeamReflect
	lineWidth          int
	lineWidthRGBA      int
	lineOffsetRGBA     int
	displayBufferArray func(idx int, data []uint8, width int)
	scanline           *[scanlineMax + 1]uint8
	// Color resolution stage: the pixels of the line as generated (color
	// source in the high nibble), the color registers as seen by the stage,
	// and the pixels already resolved into scanline ([0, resolved)).
	// pixels is a fixed-size array on heap so the compiler can elide bounds
	// checks when indexed with pixelsMask.
	pixels             *[pixelsMax + 1]uint8
	cregs              [colorRegSize]uint8
	resolved           int
	drawnEnd           int // end of the pixels generated so far on the line
	columnStart        int // first pixel of the column drawn in the current cycle (-1: none)
	colorsRGBA         [paletteSize][RGBABytesPerPixel]uint8
	standardColorIndex [standardIndexSize][8]uint8
	multiColorIndex    [multicolorIndexSize][8]uint8
}

// NewBeam creates and initializes a new RasterBeam instance using the provided display buffer for rendering operations.
func NewBeam(parent references.IComponent, factory references.IComponentFactory, label string, instance int, displayBuffer references.IDisplayBuffer, width int, paletteId string) *RasterBeam {
	palette := PaletteOriginal
	switch strings.ToLower(paletteId) {
	case "bright":
		palette = PaletteBright
	}

	lineWidthRGBA := width * RGBABytesPerPixel

	scanline := new([scanlineMax + 1]uint8)
	s := &RasterBeam{
		BaseComponent:      component.NewBaseComponent(),
		lineWidth:          width,
		lineWidthRGBA:      lineWidthRGBA,
		lineOffsetRGBA:     0,
		displayBufferArray: displayBuffer.SetArray,
		scanline:           scanline,
		pixels:             new([pixelsMax + 1]uint8),
		columnStart:        -1,
	}
	for idx := range s.colorsRGBA {
		if idx <= colorMax {
			s.colorsRGBA[idx] = [RGBABytesPerPixel]uint8{
				palette[RGBAIndexRed][idx],
				palette[RGBAIndexGreen][idx],
				palette[RGBAIndexBlue][idx],
				palette[RGBAIndexAlpha][idx],
			}
		} else {
			s.colorsRGBA[idx] = s.colorsRGBA[idx&colorMax]
		}
	}
	for i := range s.multiColorIndex {
		data := i
		idx := uint8(data & 3)
		s.multiColorIndex[i][7] = idx
		s.multiColorIndex[i][6] = idx
		data >>= 2
		idx = uint8(data & 3)
		s.multiColorIndex[i][5] = idx
		s.multiColorIndex[i][4] = idx
		data >>= 2
		idx = uint8(data & 3)
		s.multiColorIndex[i][3] = idx
		s.multiColorIndex[i][2] = idx
		data >>= 2
		idx = uint8(data)
		s.multiColorIndex[i][1] = idx
		s.multiColorIndex[i][0] = idx
	}
	for i := range s.standardColorIndex {
		data := uint8(i)
		s.standardColorIndex[i][7] = data & 1
		data >>= 1
		s.standardColorIndex[i][6] = data & 1
		data >>= 1
		s.standardColorIndex[i][5] = data & 1
		data >>= 1
		s.standardColorIndex[i][4] = data & 1
		data >>= 1
		s.standardColorIndex[i][3] = data & 1
		data >>= 1
		s.standardColorIndex[i][2] = data & 1
		data >>= 1
		s.standardColorIndex[i][1] = data & 1
		data >>= 1
		s.standardColorIndex[i][0] = data & 1
	}
	s.BaseComponent.Register(factory, parent, "rasterBeam", instance, s, references.IdInternalComponent(label, instance, "RasterBeam"))
	s.reflect = NewRasterBeamReflect(s)
	return s
}

// Setup performs initialization for the raster beam component.
func (s *RasterBeam) Setup() error {
	return nil
}

// Connect establishes runtime connections for the raster beam.
func (s *RasterBeam) Connect() error {
	return nil
}

// EmulationRequired reports whether RasterBeam requires scheduled emulation; it currently does not.
func (s *RasterBeam) EmulationRequired() bool {
	return false
}

// Emulate performs no per-cycle work for the raster beam.
func (s *RasterBeam) Emulate() {
}

// Internal reports whether the raster beam is an internal component.
func (s *RasterBeam) Internal() bool {
	return true
}

// Reset restores the raster beam to its initial rendering state.
func (s *RasterBeam) Reset() {
}

// ResetLineOffset resets the line GetOffset to 0, typically used to prepare for a new rendering cycle or frame.
func (s *RasterBeam) ResetLineOffset() {
	s.lineOffsetRGBA = 0
}

// NewCycle starts a cycle: no column drawn yet.
//
//go:nosplit
func (s *RasterBeam) NewCycle() {
	s.columnStart = -1
}

// BeginColumn records the first pixel of the column drawn in this cycle.
//
//go:nosplit
func (s *RasterBeam) BeginColumn(x int) {
	s.columnStart = x
}

// ColumnStart returns the first pixel of the column drawn in this cycle (-1: none).
//
//go:nosplit
func (s *RasterBeam) ColumnStart() int {
	return s.columnStart
}

// EndLine ends the line: a displayed line goes to the video output (Commit),
// the others are dropped.
func (s *RasterBeam) EndLine(displayed bool) {
	if displayed {
		s.Commit()
		return
	}
	s.resolved = 0
	s.drawnEnd = 0
}

// Commit transfers the completed scan-line from the internal buffer to the final display buffer.
// This should be called once at the very end of a scan-line's rendering cycle.
func (s *RasterBeam) Commit() {
	s.resolveTo(s.lineWidth)
	s.resolved = 0
	s.drawnEnd = 0
	// Pass the slice directly: the fixed array is heap-allocated and the
	// display buffer copies what it needs, so nothing escapes the stack.
	s.displayBufferArray(s.lineOffsetRGBA, s.scanline[:], s.lineWidthRGBA)
	s.lineOffsetRGBA += s.lineWidthRGBA
}

// SetColorRegister is the CPU write of color register src (VICE
// color_reg_store). The 6569 resolves the color of a pixel while outputting
// the previous one, so in the cycle of the write the first pixel of the
// column still has the old value: the pixels up to it are resolved before
// the stage takes the new value, those after it (generated in this cycle or
// later) will be resolved with it.
//
//go:nosplit
func (s *RasterBeam) SetColorRegister(src uint8, data uint8) {
	end := s.drawnEnd
	if s.columnStart >= 0 {
		end = s.columnStart + 1
	}
	s.resolveTo(end)
	s.cregs[src&colorRegMask] = data & colorMax
}

// Draw sets the pixel at GetOffset to color (source in the high nibble).
//
//go:nosplit
func (s *RasterBeam) Draw(offset int, color uint8) {
	if uint(offset) >= uint(s.lineWidth) {
		return
	}
	s.put(offset, color)
	if offset >= s.drawnEnd {
		s.drawnEnd = offset + 1
	}
}

// put4Fast writes 4 4-byte-aligned pixels in a single 32-bit store when within [resolved, lineWidth-4].
// Pure leaf function (cost < 80) so Go inlines the fast path with zero call overhead.
//
//go:nosplit
func (s *RasterBeam) put4Fast(offset int, p [4]uint8) bool {
	if uint(offset) > uint(s.lineWidth-4) || offset < s.resolved {
		return false
	}
	*(*[4]uint8)(s.pixels[uint(offset)&(pixelsMask&^3):]) = p
	if offset+4 > s.drawnEnd {
		s.drawnEnd = offset + 4
	}
	return true
}

// Draw4 sets 4 4-byte-aligned pixels starting at offset.
//
//go:nosplit
func (s *RasterBeam) Draw4(offset int, c0, c1, c2, c3 uint8) {
	if !s.put4Fast(offset, [4]uint8{c0, c1, c2, c3}) {
		s.draw4Cold(offset, c0, c1, c2, c3)
	}
}

//go:noinline
//go:nosplit
func (s *RasterBeam) draw4Cold(offset int, c0, c1, c2, c3 uint8) {
	s.Draw(offset, c0)
	s.Draw(offset+1, c1)
	s.Draw(offset+2, c2)
	s.Draw(offset+3, c3)
}

// Draw8 sets 8 pixels starting at GetOffset to color.
//
//go:nosplit
func (s *RasterBeam) Draw8(offset int, color uint8) {
	for i := 0; i < 8; i++ {
		s.put(offset+i, color)
	}
	if offset+8 > s.drawnEnd {
		s.drawnEnd = offset + 8
	}
}

// DrawStandard draws 8 pixels from data, MSB first: color a for 0 bits, b for 1 bits.
//
//go:nosplit
func (s *RasterBeam) DrawStandard(offset int, a uint8, b uint8, data uint8) {
	cb := [2]uint8{a, b}
	si := s.standardColorIndex[data]
	for i := 0; i < 8; i++ {
		// si[i] is already 0/1; the mask lets the compiler elide the bounds check.
		s.put(offset+i, cb[si[i]&1])
	}
	if offset+8 > s.drawnEnd {
		s.drawnEnd = offset + 8
	}
}

// DrawMultiColor draws 8 pixels from data, one bit pair every 2 pixels: colors a, b, c, d.
//
//go:nosplit
func (s *RasterBeam) DrawMultiColor(offset int, a uint8, b uint8, c uint8, d uint8, data uint8) {
	cb := [4]uint8{a, b, c, d}
	mi := s.multiColorIndex[data]
	for i := 0; i < 8; i++ {
		// mi[i] is already 0..3; the mask lets the compiler elide the bounds check.
		s.put(offset+i, cb[mi[i]&3])
	}
	if offset+8 > s.drawnEnd {
		s.drawnEnd = offset + 8
	}
}

// put stores the pixel at GetOffset (color source in the high nibble). A pixel
// generated where the stage has already resolved is resolved at once.
//
//go:nosplit
func (s *RasterBeam) put(offset int, color uint8) {
	off := uint(offset) & pixelsMask
	s.pixels[off] = color
	if offset < s.resolved {
		if color>>4 != srcLiteral {
			color = s.cregs[(color>>4)&colorRegMask]
		}
		*(*[RGBABytesPerPixel]uint8)(s.scanline[off*RGBABytesPerPixel:]) = s.colorsRGBA[color&colorMax]
	}
}

// resolve outputs the pixel at GetOffset: a color register is replaced by the
// value the stage holds now.
//
//go:nosplit
func (s *RasterBeam) resolve(off uint) {
	idx := off & pixelsMask
	c := s.pixels[idx]
	if src := c >> 4; src != srcLiteral {
		c = s.cregs[src&colorRegMask]
	}
	*(*[RGBABytesPerPixel]uint8)(s.scanline[idx*RGBABytesPerPixel:]) = s.colorsRGBA[c&colorMax]
}

// resolveTo resolves the pixels up to end (excluded).
//
//go:nosplit
func (s *RasterBeam) resolveTo(end int) {
	if end > s.lineWidth {
		end = s.lineWidth
	}
	for x := s.resolved; x < end; x++ {
		s.resolve(uint(x) & pixelsMask)
	}
	if end > s.resolved {
		s.resolved = end
	}
}
