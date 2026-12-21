package drivers

import (
	"bytes"
	"testing"

	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/terminal/vt100"
)

func TestScanKeyMultiByteChunk(t *testing.T) {
	term := vt100.NewVt100(13)
	// "help\r" sent as a single chunk
	r := bytes.NewReader([]byte("help\r"))
	kt := NewKeyboardTerminal(r, term)

	var got []interfaces.ScanKey
	for i := 0; i < 10; i++ {
		k, v, err := kt.ScanKey(make([]byte, 4096))
		if err != nil {
			// EOF expected after the chunk is consumed
			break
		}
		if k == interfaces.KeyTypeNone {
			break
		}
		got = append(got, interfaces.ScanKey{Kind: k, Key: v})
	}
	t.Logf("got %d keys: %+v", len(got), got)

	if len(got) != 5 {
		t.Fatalf("expected 5 keys (h,e,l,p,enter), got %d: %+v", len(got), got)
	}
	// h e l p then enter
	want := []rune{'h', 'e', 'l', 'p', '\n'}
	for i, w := range want {
		if got[i].Key != w {
			t.Errorf("key %d: want %q got %q", i, w, got[i].Key)
		}
	}
}
