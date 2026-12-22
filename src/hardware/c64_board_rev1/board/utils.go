package board

var screenCodeLUTLowerTest = [128]rune{
	// 0x00 - 0x0F
	' ', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o',
	// 0x10 - 0x1F
	'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z', '[', '£', ']', '↑', '←',
	// 0x20 - 0x2F
	' ', '!', '"', '#', '$', '%', '&', '\'', '(', ')', '*', '+', ',', '-', '.', '/',
	// 0x30 - 0x3F
	'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', ':', ';', '<', '=', '>', '?',
	// 0x40 - 0x4F
	'─', 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N', 'O',
	// 0x50 - 0x5F
	'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z', '┼', '▌', '│', '▒', '◥',
	// 0x60 - 0x6F
	' ', '▌', '▄', '▔', '▁', '▏', '▒', '▕', '▒', '◤', '▕', '├', '▗', '└', '┐', '▂',
	// 0x70 - 0x7F
	'┌', '┴', '┬', '┤', '▎', '▍', '▐', '▀', '▀', '▃', '✓', '▖', '▝', '┘', '▘', '▚',
}

var screenCodeLUTLower = [128]rune{
	// 0x00 - 0x0F
	'@', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o',
	// 0x10 - 0x1F
	'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z', '[', '£', ']', '↑', '←',
	// 0x20 - 0x2F
	' ', '!', '"', '#', '$', '%', '&', '\'', '(', ')', '*', '+', ',', '-', '.', '/',
	// 0x30 - 0x3F
	'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', ':', ';', '<', '=', '>', '?',
	// 0x40 - 0x4F
	'─', 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N', 'O',
	// 0x50 - 0x5F
	'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z', '┼', '▌', '│', '▒', '◥',
	// 0x60 - 0x6F
	' ', '▌', '▄', '▔', '▁', '▏', '▒', '▕', '▒', '◤', '▕', '├', '▗', '└', '┐', '▂',
	// 0x70 - 0x7F
	'┌', '┴', '┬', '┤', '▎', '▍', '▐', '▀', '▀', '▃', '✓', '▖', '▝', '┘', '▘', '▚',
}

var screenCodeLUTUpper = [128]rune{
	// 0x00 - 0x0F
	'@', 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N', 'O',
	// 0x10 - 0x1F
	'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z', '[', '£', ']', '↑', '←',
	// 0x20 - 0x2F
	' ', '!', '"', '#', '$', '%', '&', '\'', '(', ')', '*', '+', ',', '-', '.', '/',
	// 0x30 - 0x3F
	'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', ':', ';', '<', '=', '>', '?',
	// 0x40 - 0x4F
	'─', '♠', '│', '─', '─', '─', '─', '│', '│', '╮', '╰', '╯', '└', '╲', '╱', '┌',
	// 0x50 - 0x5F
	'┐', '●', '─', '♥', '│', '╭', '╳', '○', '♣', '│', '♦', '┼', '▌', '│', 'π', '◥',
	// 0x60 - 0x6F
	' ', '▌', '▄', '▔', '▁', '▏', '▒', '▕', '▒', '◤', '▕', '├', '▗', '└', '┐', '▂',
	// 0x70 - 0x7F
	'┌', '┴', '┬', '┤', '▎', '▍', '▐', '▀', '▀', '▃', '✓', '▖', '▝', '┘', '▘', '▚',
}

func screenCodeToASCII(c rune) rune {
	return screenCodeLUTLowerTest[c&0x7F]
}

/*
// screenCodeToASCII maps a VIC-II screen code (as stored in screen RAM) to a
// printable terminal character. Screen codes are not ASCII: in the default
// uppercase/lowercase charset $00 is '@', $01-$1A are 'a'-'z', $20-$3F match
// ASCII punctuation/digits, and $40-$5A hold '@' and 'A'-'Z'. The remaining
// codes are graphics/pound/arrow glyphs with no terminal equivalent, so they
// are rendered as '#'.

// screenCodeToASCII converts a screen-code byte to its closest ASCII rune for display.
// Unsupported control, arrow, and graphics codes are returned as '#'.
func screenCodeToASCII(c rune) rune {
	switch {
	case c == 0x00:
		return ' '
	case c >= 0x01 && c <= 0x1a:
		return 'a' + rune(c) - 0x01
	case c >= 0x20 && c <= 0x3f:
		return c // space, punctuation, digits: same layout as ASCII
	case c >= 0x41 && c <= 0x5a:
		return 'A' + rune(c) - 0x41
	case c == 0x40:
		return ' '
	default:
		// $1B-$1F, $5B-$FF: arrows, pound, block graphics.
		return '#'
	}
}

*/
