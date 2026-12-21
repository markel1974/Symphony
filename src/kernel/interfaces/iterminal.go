package interfaces

type CursorCodeDef rune
type ColorDef int
type ColorMode int

const (
	ModeNormal ColorMode = iota
	Mode8bit   ColorMode = iota
)

const (
	ColorNoneDef          ColorDef = iota
	ColorRedDef           ColorDef = iota
	ColorGreenDef         ColorDef = iota
	ColorYellowDef        ColorDef = iota
	ColorBlueDef          ColorDef = iota
	ColorMagentaDef       ColorDef = iota
	ColorCyanDef          ColorDef = iota
	ColorWhiteDef         ColorDef = iota
	ColorBlackDef         ColorDef = iota
	ColorBrightRedDef     ColorDef = iota
	ColorBrightGreenDef   ColorDef = iota
	ColorBrightYellowDef  ColorDef = iota
	ColorBrightBlueDef    ColorDef = iota
	ColorBrightMagentaDef ColorDef = iota
	ColorBrightCyanDef    ColorDef = iota
	ColorBrightWhiteDef   ColorDef = iota
	ColorBrightBlackDef   ColorDef = iota
	ColorGrayDef          ColorDef = iota
	ColorNormalDef        ColorDef = iota
)

type KeyFunc func(event *KeyData)

// ScanKey pairs a key type with its associated rune value. It is used to
// return multiple decoded keys from a single chunk of input bytes.
type ScanKey struct {
	Kind KeyType
	Key  rune
}

type ITerminal interface {
	CreateEmpty() string

	CreateColorize(text string, fg int, bg int, mode ColorMode) string

	CreateSaveCursor() []byte

	CreateRestoreCursor() []byte

	CreateMoveCursor(row int, column int) []byte

	CreateMoveCursorLeft() []byte

	CreateMoveCursorRight() []byte

	CreateMoveCursorTopLeft() []byte

	CreateClearLine(line string) []byte

	CreateClearScreen() []byte

	CreateScanKey(data []byte) (KeyType, rune)

	// ScanChunk decodes every key contained in a chunk of input bytes and
	// returns them in order. Unlike CreateScanKey, which returns only the
	// first recognized key, ScanChunk processes the whole chunk so that
	// multi-byte reads (e.g. a full command line plus the enter key) are not
	// truncated. Incomplete escape sequences at the end of the chunk yield no
	// key for those trailing bytes.
	ScanChunk(data []byte) []ScanKey
}
