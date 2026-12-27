package vt100

import (
	"testing"

	"github.com/markel1974/symphony/src/kernel/interfaces"
)

func TestScanChunkEscape(t *testing.T) {
	v := NewVt100('\r')
	cases := []struct {
		name string
		in   string
		want []interfaces.ScanKey
	}{
		{"lone ESC", "\x1b", []interfaces.ScanKey{{Kind: interfaces.KeyTypeEscape, Key: 27}}},
		{"ESC then key", "\x1bj", []interfaces.ScanKey{{Kind: interfaces.KeyTypeEscape, Key: 27}, {Kind: interfaces.KeyTypeKey, Key: 'j'}}},
		{"double ESC", "\x1b\x1b", []interfaces.ScanKey{{Kind: interfaces.KeyTypeEscape, Key: 27}, {Kind: interfaces.KeyTypeEscape, Key: 27}}},
		{"cursor up", "\x1b[A", []interfaces.ScanKey{{Kind: interfaces.KeyTypeCursor, Key: rune(interfaces.CursorUpDef)}}},
		{"text then ESC", "ab\x1b", []interfaces.ScanKey{{Kind: interfaces.KeyTypeKey, Key: 'a'}, {Kind: interfaces.KeyTypeKey, Key: 'b'}, {Kind: interfaces.KeyTypeEscape, Key: 27}}},
		{"delete key", "\x1b[3~", []interfaces.ScanKey{{Kind: interfaces.KeyTypeCancel, Key: 127}}},
	}
	for _, c := range cases {
		got := v.ScanChunk([]byte(c.in))
		if len(got) != len(c.want) {
			t.Fatalf("%s: got %v, want %v", c.name, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("%s: key %d = %v, want %v", c.name, i, got[i], c.want[i])
			}
		}
	}
}
