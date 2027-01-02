package mos6569

import (
	"strings"
	"unsafe"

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
	colorMax      = 0xf
	paletteSize   = 1 << 8
	pixelsCount   = 1 << 10         //
	pixelsMask    = pixelsCount - 1 // 1023: scanline pixels for PAL/NTSC
	scanlineCount = pixelsCount * RGBABytesPerPixel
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
//const colorRegisters = srcEC + 1

// Sourced returns the color value of register src holding color data.
//
//go:nosplit
func Sourced(src uint8, data uint8) uint8 {
	return data&colorMax | src<<4
}

// Select4 Selezione branchless a 4 vie per uint8 (idx in 0..3)
//
//go:nosplit
func Select4(a, b, c, d, idx uint8) uint8 {
	low := a ^ ((a ^ b) & -(idx & 1))
	high := c ^ ((c ^ d) & -(idx & 1))
	return low ^ ((low ^ high) & -(idx >> 1))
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
	scanline           *[scanlineCount]uint8
	scanlineRGBA       *[scanlineCount / RGBABytesPerPixel]uint32

	// Color resolution stage: the pixels of the line as generated (color
	// source in the high nibble), the color registers as seen by the stage,
	// and the pixels already resolved into scanline ([0, resolved)).
	// pixels is a fixed-size array on heap so the compiler can elide bounds
	// checks when indexed with pixelsMask.
	pixels           *[pixelsCount]uint8
	pixels32         *[pixelsCount / 4]uint32
	pixels64         *[pixelsCount / 8]uint64
	resolved         int
	drawnEnd         int // end of the pixels generated so far on the line
	columnStart      int // first pixel of the column drawn in the current cycle (-1: none)
	colorsRGBA       [paletteSize][RGBABytesPerPixel]uint8
	colorsRGBA32     [paletteSize]uint32
	resolvedColors32 *[paletteSize]uint32
	resolvedColors64 *[paletteSize / 2]uint64
}

// NewBeam creates and initializes a new RasterBeam instance using the provided display buffer for rendering operations.
func NewBeam(parent references.IComponent, factory references.IComponentFactory, label string, instance int, displayBuffer references.IDisplayBuffer, width int, paletteId string) *RasterBeam {
	palette := PaletteOriginal
	switch strings.ToLower(paletteId) {
	case "bright":
		palette = PaletteBright
	}

	lineWidthRGBA := width * RGBABytesPerPixel
	scanline := new([scanlineCount]uint8)
	pixels := new([pixelsCount]uint8)
	resolvedColors32 := new([paletteSize]uint32)
	s := &RasterBeam{
		BaseComponent:      component.NewBaseComponent(),
		lineWidth:          width,
		lineWidthRGBA:      lineWidthRGBA,
		lineOffsetRGBA:     0,
		displayBufferArray: displayBuffer.SetArray,
		scanline:           scanline,
		scanlineRGBA:       (*[scanlineCount / RGBABytesPerPixel]uint32)(unsafe.Pointer(&scanline[0])),
		pixels:             pixels,
		pixels32:           (*[pixelsCount / 4]uint32)(unsafe.Pointer(&pixels[0])),
		pixels64:           (*[pixelsCount / 8]uint64)(unsafe.Pointer(&pixels[0])),
		resolvedColors32:   resolvedColors32,
		resolvedColors64:   (*[paletteSize / 2]uint64)(unsafe.Pointer(&resolvedColors32[0])),
		columnStart:        -1,
	}

	for idx := range s.colorsRGBA {
		if idx <= colorMax {
			r, g, b, a := palette[RGBAIndexRed][idx], palette[RGBAIndexGreen][idx], palette[RGBAIndexBlue][idx], palette[RGBAIndexAlpha][idx]
			rgba := [RGBABytesPerPixel]uint8{r, g, b, a}
			s.colorsRGBA[idx] = rgba
			s.colorsRGBA32[idx] = uint32(r) | uint32(g)<<8 | uint32(b)<<16 | uint32(a)<<24
		} else {
			s.colorsRGBA[idx] = s.colorsRGBA[idx&colorMax]
			s.colorsRGBA32[idx] = s.colorsRGBA32[idx&colorMax]
		}
	}

	// Inizializza la tabella piatta (all'avvio cRegs sono a 0 -> colorsRGBA32[0])
	for i := range s.resolvedColors32 {
		if src := uint8(i) >> 4; src == srcLiteral {
			s.resolvedColors32[i] = s.colorsRGBA32[i&colorMax]
		} else {
			s.resolvedColors32[i] = s.colorsRGBA32[0]
		}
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
	reg := src & 0xf
	if reg != srcLiteral {
		rgba := s.colorsRGBA32[data&colorMax]
		pair := uint64(rgba) | uint64(rgba)<<32
		base := int(reg) << 3
		dst := s.resolvedColors64[base : base+8]
		dst[0] = pair
		dst[1] = pair
		dst[2] = pair
		dst[3] = pair
		dst[4] = pair
		dst[5] = pair
		dst[6] = pair
		dst[7] = pair
	}
}

// UpdatePixels sets 4 4-byte-aligned pixels starting at offset to uniform color c when fast-path conditions hold.
//
//go:nosplit
func (s *RasterBeam) UpdatePixels(offset int, c uint8) bool {
	if (offset&3) == 0 && offset <= s.lineWidth-4 && offset >= s.resolved {
		s.pixels32[(uint(offset)&pixelsMask)>>2] = uint32(c) * 0x01010101
		if end := offset + 4; end > s.drawnEnd {
			s.drawnEnd = end
		}
		return true
	}
	return false
}

// Draw sets the pixel at GetOffset to color (source in the high nibble).
//
//go:nosplit
func (s *RasterBeam) Draw(offset int, color uint8) {
	if uint(offset) >= uint(s.lineWidth) {
		return
	}
	s.putSlow(offset, color)
}

// Draw4 sets 4 4-byte-aligned pixels starting at offset.
//
//go:nosplit
func (s *RasterBeam) Draw4(startOffset int, c0, c1, c2, c3 uint8) {
	const dist = 4
	if (startOffset&3) == 0 && uint(startOffset) <= uint(s.lineWidth-dist) && startOffset >= s.resolved {
		off := uint(startOffset) & pixelsMask
		s.pixels32[off>>2] = uint32(c0) | uint32(c1)<<8 | uint32(c2)<<16 | uint32(c3)<<24
		if endOffset := startOffset + dist; endOffset > s.drawnEnd {
			s.drawnEnd = endOffset
		}
		return
	}
	if uint(startOffset) >= uint(s.lineWidth) {
		return
	}
	s.putSlow(startOffset, c0)
	if uint(startOffset+1) >= uint(s.lineWidth) {
		return
	}
	s.putSlow(startOffset+1, c1)
	if uint(startOffset+2) >= uint(s.lineWidth) {
		return
	}
	s.putSlow(startOffset+2, c2)
	if uint(startOffset+3) >= uint(s.lineWidth) {
		return
	}
	s.putSlow(startOffset+3, c3)
}

// Draw8 sets 8 pixels starting at GetOffset to color.
//
//go:nosplit
func (s *RasterBeam) Draw8(offset int, color uint8) {
	if offset&7 == 0 && uint(offset) <= uint(s.lineWidth-8) && offset >= s.resolved {
		off := uint(offset) & pixelsMask
		s.pixels64[off>>3] = uint64(color) * 0x0101010101010101
		if offset+8 > s.drawnEnd {
			s.drawnEnd = offset + 8
		}
		return
	}
	s.putSlow(offset+0, color)
	s.putSlow(offset+1, color)
	s.putSlow(offset+2, color)
	s.putSlow(offset+3, color)
	s.putSlow(offset+4, color)
	s.putSlow(offset+5, color)
	s.putSlow(offset+6, color)
	s.putSlow(offset+7, color)
}

// DrawStandard draws 8 pixels from data, MSB first: color a for 0 bits, b for 1 bits.
//
//go:nosplit
func (s *RasterBeam) DrawStandard(offset int, a uint8, b uint8, data uint8) {
	diff := a ^ b
	c0 := a ^ (diff & -((data >> 7) & 1))
	c1 := a ^ (diff & -((data >> 6) & 1))
	c2 := a ^ (diff & -((data >> 5) & 1))
	c3 := a ^ (diff & -((data >> 4) & 1))
	c4 := a ^ (diff & -((data >> 3) & 1))
	c5 := a ^ (diff & -((data >> 2) & 1))
	c6 := a ^ (diff & -((data >> 1) & 1))
	c7 := a ^ (diff & -(data & 1))
	if offset&7 == 0 && uint(offset) <= uint(s.lineWidth-8) && offset >= s.resolved {
		off := uint(offset) & pixelsMask
		s.pixels64[off>>3] = uint64(c0) | uint64(c1)<<8 | uint64(c2)<<16 | uint64(c3)<<24 | uint64(c4)<<32 | uint64(c5)<<40 | uint64(c6)<<48 | uint64(c7)<<56
		if offset+8 > s.drawnEnd {
			s.drawnEnd = offset + 8
		}
		return
	}
	s.putSlow(offset+0, c0)
	s.putSlow(offset+1, c1)
	s.putSlow(offset+2, c2)
	s.putSlow(offset+3, c3)
	s.putSlow(offset+4, c4)
	s.putSlow(offset+5, c5)
	s.putSlow(offset+6, c6)
	s.putSlow(offset+7, c7)
}

// DrawMultiColor draws 8 pixels from data, one bit pair every 2 pixels: colors a, b, c, d.
//
//go:nosplit
func (s *RasterBeam) DrawMultiColor(offset int, a uint8, b uint8, c uint8, d uint8, data uint8) {
	c0 := Select4(a, b, c, d, (data>>6)&3)
	c1 := Select4(a, b, c, d, (data>>4)&3)
	c2 := Select4(a, b, c, d, (data>>2)&3)
	c3 := Select4(a, b, c, d, data&3)
	if offset&7 == 0 && uint(offset) <= uint(s.lineWidth-8) && offset >= s.resolved {
		off := uint(offset) & pixelsMask
		s.pixels64[off>>3] = uint64(uint16(c0)*0x0101) | uint64(uint16(c1)*0x0101)<<16 | uint64(uint16(c2)*0x0101)<<32 | uint64(uint16(c3)*0x0101)<<48
		if offset+8 > s.drawnEnd {
			s.drawnEnd = offset + 8
		}
		return
	}
	s.putSlow(offset+0, c0)
	s.putSlow(offset+1, c0)
	s.putSlow(offset+2, c1)
	s.putSlow(offset+3, c1)
	s.putSlow(offset+4, c2)
	s.putSlow(offset+5, c2)
	s.putSlow(offset+6, c3)
	s.putSlow(offset+7, c3)
}

// put stores the pixel at GetOffset (color source in the high nibble). A pixel
// generated where the stage has already resolved is resolved at once.
//
//go:nosplit
func (s *RasterBeam) putSlow(offset int, color uint8) {
	off := uint(offset) & pixelsMask
	s.pixels[off] = color
	if t := offset + 1; t > s.drawnEnd {
		s.drawnEnd = t
	}
	if offset < s.resolved {
		s.scanlineRGBA[off] = s.resolvedColors32[color]
	}
}

// resolveTo resolves the pixels up to end (excluded).
//
//go:nosplit
func (s *RasterBeam) resolveTo(end int) {
	if end > s.lineWidth {
		end = s.lineWidth
	}
	x := s.resolved
	if x >= end {
		return
	}
	px := s.pixels
	out := s.scanlineRGBA
	lut := s.resolvedColors32
	// Srotolamento a 4 pixel: zero if, zero shift, zero bounds check
	limit := end - 3
	for ; x < limit; x += 4 {
		i0 := uint(x) & pixelsMask
		i1 := uint(x+1) & pixelsMask
		i2 := uint(x+2) & pixelsMask
		i3 := uint(x+3) & pixelsMask
		out[i0] = lut[px[i0]]
		out[i1] = lut[px[i1]]
		out[i2] = lut[px[i2]]
		out[i3] = lut[px[i3]]
	}
	// Pixel residui (0..3)
	for ; x < end; x++ {
		i := uint(x) & pixelsMask
		out[i] = lut[px[i]]
	}
	s.resolved = end
}
