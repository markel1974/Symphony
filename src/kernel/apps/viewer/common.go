package viewer

// IView provides access to text content as a byte slice.
type IView interface {
	GetText() []byte

	AdaptText(rune) rune

	KeyboardSetCommand(cmd string)
}
