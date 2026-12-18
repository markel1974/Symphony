package z80

// parityTable maps a byte value to its parity flag (1 for even number of 1s).
var parityTable = [256]bool{
	true, false, false, true, false, true, true, false, // 0x00-0x07
	false, true, true, false, true, false, false, true, // 0x08-0x0F
	false, true, true, false, true, false, false, true, // 0x10-0x17
	true, false, false, true, false, true, true, false, // 0x18-0x1F
	false, true, true, false, true, false, false, true, // 0x20-0x27
	true, false, false, true, false, true, true, false, // 0x28-0x2F
	true, false, false, true, false, true, true, false, // 0x30-0x37
	false, true, true, false, true, false, false, true, // 0x38-0x3F
	false, true, true, false, true, false, false, true, // 0x40-0x47
	true, false, false, true, false, true, true, false, // 0x48-0x4F
	true, false, false, true, false, true, true, false, // 0x50-0x57
	false, true, true, false, true, false, false, true, // 0x58-0x5F
	true, false, false, true, false, true, true, false, // 0x60-0x67
	false, true, true, false, true, false, false, true, // 0x68-0x6F
	true, false, false, true, false, true, true, false, // 0x70-0x77
	false, true, true, false, true, false, false, true, // 0x78-0x7F
	true, false, false, true, false, true, true, false, // 0x80-0x87
	false, true, true, false, true, false, false, true, // 0x88-0x8F
	true, false, false, true, false, true, true, false, // 0x90-0x97
	false, true, true, false, true, false, false, true, // 0x98-0x9F
	true, false, false, true, false, true, true, false, // 0xA0-0xA7
	false, true, true, false, true, false, false, true, // 0xA8-0xAF
	false, true, true, false, true, false, false, true, // 0xB0-0xB7
	true, false, false, true, false, true, true, false, // 0xB8-0xBF
	true, false, false, true, false, true, true, false, // 0xC0-0xC7
	false, true, true, false, true, false, false, true, // 0xC8-0xCF
	false, true, true, false, true, false, false, true, // 0xD0-0xD7
	true, false, false, true, false, true, true, false, // 0xD8-0xDF
	false, true, true, false, true, false, false, true, // 0xE0-0xE7
	true, false, false, true, false, true, true, false, // 0xE8-0xEF
	true, false, false, true, false, true, true, false, // 0xF0-0xF7
	false, true, true, false, true, false, false, true, // 0xF8-0xFF
}