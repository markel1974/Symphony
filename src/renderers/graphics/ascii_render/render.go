package ascii_render

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/kernel/component"
	"github.com/markel1974/symphony/src/references"
)

type Render struct {
	board      references.IC64Board
	player     references.IAudioRender
	cfg        *config.Config
	display    *DisplayBuffer
	textBuffer []byte
	ch         chan []byte
	run        bool
	input      *Inputs
}

func New() *Render {
	g := &Render{
		board:      nil,
		cfg:        nil,
		display:    nil,
		textBuffer: make([]byte, 65000),
		ch:         make(chan []byte),
		run:        true,
		input:      NewInputs(),
	}
	return g
}

func (g *Render) Setup(board references.IC64Board, cfg *config.Config) error {
	g.board = board
	if err := g.board.Wire(g); err != nil {
		return err
	}
	if err := g.input.Setup(g.board, cfg); err != nil {
		return err
	}
	if err := MakeStdInRaw(); err != nil {
		log.Printf("can't make stdin raw: %s", err)
	}
	return nil
}

func (g *Render) signalHandler() {
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		_ = <-sig
		os.Exit(0)
	}()
}

func (g *Render) Start() error {
	//g.signalHandler()
	go func() {
		// Read stdin byte-by-byte, decoding terminal escape sequences for the
		// cursor keys. The C64 main menu of many cartridge programs is a list
		// navigated with the up/down arrow keys, which a terminal encodes as
		// multi-byte CSI sequences (ESC [ A / ESC [ B). Without decoding, each
		// byte would be fed to the emulated keyboard as an unrelated character.
		var (
			textData = make([]byte, 16)
			inEsc    bool // seen ESC, awaiting '['
			inCSI    bool // seen ESC [, awaiting final byte
		)
		for {
			if n, err := os.Stdin.Read(textData); err == nil && n > 0 {
				for i := 0; i < n; i++ {
					c := textData[i]
					switch {
					case inCSI:
						// Final byte of a CSI sequence. Decode the known cursor
						// keys; ignore everything else.
						inCSI = false
						switch c {
						case 'A':
							g.input.KeyVirtual(component.VKUp)
						case 'B':
							g.input.KeyVirtual(component.VKDown)
						case 'C':
							g.input.KeyVirtual(component.VKRight)
						case 'D':
							g.input.KeyVirtual(component.VKLeft)
						}
					case inEsc:
						if c == '[' {
							inEsc = false
							inCSI = true
						} else {
							// Not a CSI sequence; drop it.
							inEsc = false
						}
					case c == 0x1b: // ESC
						inEsc = true
					default:
						g.ch <- textData[i : i+1]
					}
				}
			}
		}
	}()
	// Emulation loop: simulate 1MHz clock (1µs per tick)
	// The C1541 CPU runs at ~1MHz, and the disk rotation timing assumes this.
	ticker := time.NewTicker(time.Microsecond)
	defer ticker.Stop()

	for g.run {
		g.board.Emulate()
		<-ticker.C // Wait for next tick (1µs)
	}
	return nil
}

func (g *Render) VBlank() {
	// Advance the per-key auto-hold countdown first, so keys pressed on a
	// previous frame are released once their hold window expires.
	g.input.Tick()

	select {
	case text := <-g.ch:
		for _, v := range text {
			// Press only: the key is auto-released after keyHoldFrames via
			// Tick(). Holding the key across frames ensures the C64 KERNAL
			// keyboard scan observes it as pressed (a back-to-back press+release
			// would be sampled as never-held).
			g.input.Key(v, true)
		}
	default:
	}
	b := g.board.GetText()
	if v := bytes.Compare(b, g.textBuffer[:len(b)]); v == 0 {
		return
	}
	g.printBuffer(b)
	copy(g.textBuffer, b)
}

func (g *Render) CreateDisplayBuffer(w int, h int) (references.IDisplayBuffer, error) {
	g.display = NewDisplayBuffer()
	return g.display, nil
}

func (g *Render) printBuffer(textBuffer []byte) {
	const asciiEsc = 27
	const newLine = "\r\n"
	fmt.Printf("%c[2J", asciiEsc)
	for x, v := range textBuffer {
		if (x % 40) == 0 {
			fmt.Print(newLine)
		}
		fmt.Printf("%c", screenCodeToASCII(v))
	}
}

// screenCodeToASCII maps a VIC-II screen code (as stored in screen RAM) to a
// printable terminal character. Screen codes are not ASCII: in the default
// uppercase/lowercase charset $00 is '@', $01-$1A are 'a'-'z', $20-$3F match
// ASCII punctuation/digits, and $40-$5A hold '@' and 'A'-'Z'. The remaining
// codes are graphics/pound/arrow glyphs with no terminal equivalent, so they
// are rendered as '#'.
func screenCodeToASCII(c byte) rune {
	switch {
	case c == 0x00:
		return '@'
	case c >= 0x01 && c <= 0x1a:
		return rune('a') + rune(c) - 0x01
	case c >= 0x20 && c <= 0x3f:
		return rune(c) // space, punctuation, digits: same layout as ASCII
	case c >= 0x41 && c <= 0x5a:
		return rune('A') + rune(c) - 0x41
	case c == 0x40:
		return '@'
	default:
		// $1B-$1F, $5B-$FF: arrows, pound, block graphics.
		return '#'
	}
}

func (g *Render) LedActivity(deviceNumber uint8, led bool) {
	//device := uint8(state & 0xf)
	//led := uint8((state >> 8) & 0xf)
	//fmt.Println("LED STATE", device, led)
	fmt.Println("LED STATE", deviceNumber, led)
}
