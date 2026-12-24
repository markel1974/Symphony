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
)

type Palette [RGBABytesPerPixel][16]uint8

// Color sources. A color passed to the beam carries its source in the high
// nibble (the low nibble is the color): 0 for colors that do not come from a
// color register (color RAM, video matrix, constants), otherwise the register.
// The beam records the source of every pixel, so that a color register written
// by the CPU in the middle of a cycle can change the pixels of that cycle that
// come from it (see Patch).
const (
	srcLiteral = iota
	srcB0C     // $D021
	srcB1C     // $D022
	srcB2C     // $D023
	srcB3C     // $D024
	srcMM0     // $D025
	srcMM1     // $D026
	srcSprite0 // $D027..$D02E: srcSprite0 + sprite number
)

// colorWriteDelay is the pixel, within the 8 pixels output in the cycle of the
// write, from which a color register written by the CPU is visible (6569:
// the first pixel still has the old color).
const colorWriteDelay = 1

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
	displayBufferArray func(idx int, data *[]uint8, width int)
	scanline           *[]uint8
	source             []uint8 // source (srcXXX) of every pixel of the line
	columnStart        int     // first pixel of the column drawn in the current cycle (-1: none)
	drawnEnd           int     // end of the pixels drawn in the current cycle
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
	scanlineSize := uint32(1)
	for scanlineSize <= uint32(lineWidthRGBA*2) {
		scanlineSize <<= 1
	}

	//scanlineMask := int(scanlineSize - 1)
	scanline := make([]uint8, scanlineSize)
	s := &RasterBeam{
		BaseComponent:      component.NewBaseComponent(),
		lineWidth:          width,
		lineWidthRGBA:      lineWidthRGBA,
		lineOffsetRGBA:     0,
		displayBufferArray: displayBuffer.SetArray,
		scanline:           &scanline,
		source:             make([]uint8, int(scanlineSize)/RGBABytesPerPixel),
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
	s.reflect = NewRasterBeamReflect(s, factory, parent, "rasterBeam", instance, references.IdInternalComponent(label, instance, "RasterBeam"))
	return s
}

func (s *RasterBeam) Setup() error {
	return nil
}

func (s *RasterBeam) Connect() error {
	return nil
}

func (s *RasterBeam) EmulationRequired() bool {
	return false
}

func (s *RasterBeam) Emulate() {
}

func (s *RasterBeam) Internal() bool {
	return true
}

func (s *RasterBeam) Reset() {
}

// ResetLineOffset resets the line offset to 0, typically used to prepare for a new rendering cycle or frame.
func (s *RasterBeam) ResetLineOffset() {
	s.lineOffsetRGBA = 0
}

// Draw sets the pixel at offset to color (source in the high nibble).
//
//go:nosplit
func (s *RasterBeam) Draw(offset int, color uint8) {
	if uint(offset) >= uint(s.lineWidth) {
		return
	}
	copy((*s.scanline)[offset*RGBABytesPerPixel:], s.colorsRGBA[color][:])
	s.source[offset] = color >> 4
	if offset >= s.drawnEnd {
		s.drawnEnd = offset + 1
	}
}

// Draw8 sets 8 pixels starting at offset to color.
//
//go:nosplit
func (s *RasterBeam) Draw8(offset int, color uint8) {
	src := color >> 4
	for i := 0; i < 8; i++ {
		copy((*s.scanline)[(offset+i)*RGBABytesPerPixel:], s.colorsRGBA[color][:])
		s.source[offset+i] = src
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
		c := cb[si[i]]
		copy((*s.scanline)[(offset+i)*RGBABytesPerPixel:], s.colorsRGBA[c][:])
		s.source[offset+i] = c >> 4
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
		col := cb[mi[i]]
		copy((*s.scanline)[(offset+i)*RGBABytesPerPixel:], s.colorsRGBA[col][:])
		s.source[offset+i] = col >> 4
	}
	if offset+8 > s.drawnEnd {
		s.drawnEnd = offset + 8
	}
}

// NewCycle starts a cycle: no column drawn yet.
//
//go:nosplit
func (s *RasterBeam) NewCycle() {
	s.columnStart = -1
	s.drawnEnd = 0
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

// Patch is called when the CPU writes color register src (color: the new value
// with its source): the VIC has already drawn the pixels of this cycle with
// the old value, while on the chip the new value is output from pixel
// colorWriteDelay of the cycle. The pixels from there to the last pixel drawn
// in this cycle that come from src take the new color.
//
//go:nosplit
func (s *RasterBeam) Patch(src uint8, color uint8) {
	if s.columnStart < 0 {
		return
	}
	for x := s.columnStart + colorWriteDelay; x < s.drawnEnd; x++ {
		if s.source[x] == src {
			copy((*s.scanline)[x*RGBABytesPerPixel:], s.colorsRGBA[color][:])
		}
	}
}

// Commit transfers the completed scanline from the internal buffer to the final display buffer.
// This should be called once at the very end of a scanline's rendering cycle.
func (s *RasterBeam) Commit() {
	s.displayBufferArray(s.lineOffsetRGBA, s.scanline, s.lineWidthRGBA)
	s.lineOffsetRGBA += s.lineWidthRGBA
}
