package zx48_rom_rev1

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/references"
)

// configFactory supplies the configuration, as the framework does.
type configFactory struct{ cfg *config.Config }

func (f *configFactory) Create(references.IComponent, string, string, int) (references.IComponent, error) {
	return nil, nil
}
func (f *configFactory) GetIDisplayBuffer() references.IDisplayBuffer { return nil }
func (f *configFactory) GetIAudioRender() references.IAudioRender     { return nil }
func (f *configFactory) GetConfig() *config.Config                    { return f.cfg }

func newRomWithAsset(t *testing.T, image []byte) (*Rom, error) {
	t.Helper()
	cfg := config.New()
	if image != nil {
		path := filepath.Join(t.TempDir(), "48.rom")
		if err := os.WriteFile(path, image, 0o600); err != nil {
			t.Fatal(err)
		}
		cfg.SetZX48RomAsset(path)
	}
	r := NewRom(nil, &configFactory{cfg}, "zx", 0)
	return r, r.Setup()
}

// TestRom_LoadsConfiguredImage verifies Setup loads the configured 16K
// image and Read serves it (A0-A13).
func TestRom_LoadsConfiguredImage(t *testing.T) {
	image := make([]byte, size)
	for i := range image {
		image[i] = byte(i*7 + 3)
	}
	r, err := newRomWithAsset(t, image)
	if err != nil {
		t.Fatal(err)
	}
	var _ references.IZX48Rom = r
	var _ references.IFerrantiULARom = r

	for _, addr := range []uint16{0x0000, 0x0038, 0x1234, 0x3FFF} {
		if got := r.Read(addr); got != image[addr] {
			t.Errorf("$%04X: $%02X, want $%02X", addr, got, image[addr])
		}
	}
}

// TestRom_RejectsMissingOrWrongImage verifies the machine does not start
// without a valid ROM.
func TestRom_RejectsMissingOrWrongImage(t *testing.T) {
	cases := []struct {
		what  string
		image []byte
		want  string
	}{
		{"no asset configured", nil, "no ROM image configured"},
		{"8K image", make([]byte, 0x2000), "8192 bytes, want 16384"},
		{"32K image", make([]byte, 0x8000), "32768 bytes, want 16384"},
	}
	for _, c := range cases {
		_, err := newRomWithAsset(t, c.image)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want containing %q", c.what, err, c.want)
		}
	}
}

// TestRom_ReadOnlyFromShell verifies the debug shell cannot modify the ROM:
// the exported property and its indexed setter are read-only, while the
// indexed getter still reads the image.
func TestRom_ReadOnlyFromShell(t *testing.T) {
	image := make([]byte, size)
	image[0x10] = 0xAB
	r, err := newRomWithAsset(t, image)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.reflect.setRomEntry(0x10, 0x00); err == nil {
		t.Error("setRomEntry succeeded on a read-only ROM")
	}
	if err := r.reflect.setRom(make([]uint8, size)); err == nil {
		t.Error("setRom succeeded on a read-only ROM")
	}
	if v, err := r.reflect.getRomEntry(0x10); err != nil || v != 0xAB {
		t.Errorf("getRomEntry(0x10) = $%02X, %v; want $AB, nil", v, err)
	}
	if r.Read(0x10) != 0xAB {
		t.Error("ROM content changed")
	}
}
