package mos6569

// golden_test.go: static scenes (no register change during the frame) must be
// drawn exactly as before the per-cycle sprite rendering. The hashes were
// recorded with the end-of-line renderer; sprite-sprite and sprite-background
// collision registers read at the end of the frame must match as well.
//
// To re-record: GOLDEN_PRINT=1 go test -run TestGoldenStaticScenes -v

import (
	"fmt"
	"os"
	"testing"
)

type goldenScene struct {
	name  string
	setup func(h *vicHarness)
	hash  string
	clx   string // "$D01E $D01F" at the end of the frame
}

func allSprites(h *vicHarness) {
	// overlapping, in the borders, near and past the right edge, MSB set
	h.sprite(0, 24, 60, 1, 0)
	h.sprite(1, 40, 66, 2, 0xff)
	h.sprite(2, 160, 100, 3, 0)
	h.sprite(3, 170, 110, 4, 0x5a)
	h.sprite(4, 330, 150, 5, 0)
	h.sprite(5, 0x158, 200, 7, 0xc3) // 344
	h.sprite(6, 2, 230, 8, 0)        // left border
	h.sprite(7, 0x1e0, 120, 10, 0)   // 480: past the right edge
}

var goldenScenes = []goldenScene{
	{name: "text-standard", setup: func(h *vicHarness) { allSprites(h) }},
	{name: "text-standard-expanded", setup: func(h *vicHarness) {
		allSprites(h)
		h.w(0x1d, 0xa5) // X expansion
		h.w(0x17, 0x3c) // Y expansion
	}},
	{name: "text-multicolor-sprites-mc", setup: func(h *vicHarness) {
		allSprites(h)
		h.w(0x16, 0x18) // MCM
		h.w(0x1c, 0xf0) // sprite multicolor 4-7
		h.w(0x25, 0x09)
		h.w(0x26, 0x0d)
	}},
	{name: "mc-expanded-priority", setup: func(h *vicHarness) {
		allSprites(h)
		h.w(0x1c, 0x5a)
		h.w(0x1d, 0x3c)
		h.w(0x1b, 0x99) // priority behind foreground
		h.w(0x25, 0x01)
		h.w(0x26, 0x0f)
	}},
	{name: "bitmap-standard-priority", setup: func(h *vicHarness) {
		allSprites(h)
		h.w(0x11, 0x3b) // BMM
		h.w(0x18, 0x18) // bitmap at $2000
		h.w(0x1b, 0xff)
	}},
	{name: "bitmap-multicolor-scroll", setup: func(h *vicHarness) {
		allSprites(h)
		h.w(0x11, 0x3b)
		h.w(0x16, 0x1d) // MCM, XSCROLL 5
		h.w(0x18, 0x18)
		h.w(0x1b, 0x0f)
		h.w(0x1d, 0xf0)
	}},
	{name: "ecm-38col-yscroll", setup: func(h *vicHarness) {
		allSprites(h)
		h.w(0x11, 0x55) // ECM, 24 rows, YSCROLL 5
		h.w(0x16, 0x03) // 38 columns, XSCROLL 3
		h.w(0x1b, 0x33)
	}},
	{name: "xscroll-7-all-expanded", setup: func(h *vicHarness) {
		allSprites(h)
		h.w(0x16, 0x0f)
		h.w(0x1d, 0xff)
		h.w(0x17, 0xff)
		h.w(0x1c, 0xff)
		h.w(0x1b, 0xaa)
	}},
}

func TestGoldenStaticScenes(t *testing.T) {
	gPrint := os.Getenv("GOLDEN_PRINT") != ""
	for _, sc := range goldenScenes {
		t.Run(sc.name, func(t *testing.T) {
			h := newVICHarness(t)
			h.setupScreen(7)
			sc.setup(h)
			h.runFrames(3)
			got := h.frameHash()
			clx := fmt.Sprintf("%02x %02x", h.r(0x1e), h.r(0x1f))
			if gPrint {
				t.Logf("{%q, %q, %q}", sc.name, got, clx)
				return
			}
			want, ok := goldenHashes[sc.name]
			if !ok {
				t.Fatalf("no golden hash for %s", sc.name)
			}
			if got != want[0] || clx != want[1] {
				t.Errorf("frame %s clx %s, want frame %s clx %s", got, clx, want[0], want[1])
			}
		})
	}
}

// goldenHashes: recorded with the end-of-line sprite renderer (before per-cycle
// rendering). The three scenes with XSCROLL > 0 were re-recorded after the
// fix of the first pixels of the window (x 32..32+XSCROLL-1 were not drawn
// and kept the previous line, now background color), and ecm-38col-yscroll
// after aligning 38-column border comparators to X=$01F (beam x=39) and
// X=$14F (beam x=343); collision registers did not change.
//
// Re-recorded when the sprite-background collision mask became per pixel
// (GraphicsShiftRegister, foreground = pixel value "1x"): the old per-column
// hires mask moved the low bits into the next column by 7-XSCROLL instead of
// 8-XSCROLL. The new hashes are exactly those of the per-column mask with
// 8-XSCROLL (verified): the frames change only where a sprite is behind the
// foreground ($D01B), and sprite 5 (X=344, outside the 40-column window) no
// longer collides with the shifted bits ($D01F 7f -> 5f).
var goldenHashes = map[string][2]string{
	"text-standard":              {"eb7cbf58215cffb8", "0f 5f"},
	"text-standard-expanded":     {"429cf92f66d781d9", "0f 5f"},
	"text-multicolor-sprites-mc": {"5b347d86a8c45cca", "0f 5f"},
	"mc-expanded-priority":       {"dd768f20e490cb97", "0f 5f"},
	"bitmap-standard-priority":   {"3e94abe0c630f7ed", "0f 5f"},
	"bitmap-multicolor-scroll":   {"ce0241a179e53ffc", "0f 7f"},
	"ecm-38col-yscroll":          {"89359bde3f12bd9f", "0f 3f"},
	"xscroll-7-all-expanded":     {"b669998ea0ae8a18", "0f 7f"},
}
