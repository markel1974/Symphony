package ferranti_ula_rev1

// KeyboardUnit models an active-low 8x5 keyboard matrix with precomputed scan values.
type KeyboardUnit struct {
	// Keyboard: 8 rows of 5 bits (active low, default 0x1F = all released).
	keyRows [8]uint8
	// keyScanLUT: 256 entries indexed by (portHiByte & 0xFF); each entry
	// holds the 5 keyboard bits that are currently pulled low.
	keyScanLUT [256]uint8
}

// NewKeyboardUnit creates a keyboard unit with all key rows initialized to released.
func NewKeyboardUnit() *KeyboardUnit {
	k := &KeyboardUnit{}
	// Default keyboard: all rows released (active low)
	for i := range k.keyRows {
		k.keyRows[i] = 0x1F
	}
	k.rebuildScanKey()
	return k
}

func (u *KeyboardUnit) Setup() error {
	u.rebuildScanKey()
	return nil
}

// Reset releases all keyboard rows and rebuilds the key scan lookup table.
func (u *KeyboardUnit) Reset() {
	for i := range u.keyRows {
		u.keyRows[i] = 0x1F
	}
	u.rebuildScanKey()
}

// GetScanKey returns the precomputed keyboard scan bits for the given port high byte.
func (u *KeyboardUnit) GetScanKey(hi uint8) uint8 {
	return u.keyScanLUT[hi]
}

// SetKeyRow updates one keyboard row (active low).
func (u *KeyboardUnit) SetKeyRow(row uint8, value uint8) {
	if row > 7 {
		return
	}
	u.keyRows[row] = value & 0x1F
	u.rebuildScanKey()
}

// SetKey sets a whole keyboard row according to the IFerrantiULA interface
// (keyIndex selects a row 0..7; pressed drives all 5 bits low).
func (u *KeyboardUnit) SetKey(keyIndex uint8, pressed bool) {
	if keyIndex > 7 {
		return
	}
	if pressed {
		u.keyRows[keyIndex] = 0x00
	} else {
		u.keyRows[keyIndex] = 0x1F
	}
	u.rebuildScanKey()
}

// SetMatrixKey sets/clears a single key in the matrix (active low: 0 = pressed).
func (u *KeyboardUnit) SetMatrixKey(row uint8, col uint8, pressed bool) {
	if row > 7 || col > 4 {
		return
	}
	bit := uint8(1) << col
	if pressed {
		u.keyRows[row] &^= bit
	} else {
		u.keyRows[row] |= bit
	}
	u.rebuildScanKey()
}

// GetKeyRows returns a copy of the keyboard matrix state.
func (u *KeyboardUnit) GetKeyRows() [8]uint8 {
	return u.keyRows
}

// RebuildKeyScanLUT recomputes the 256-entry keyboard scan LUT.
//
// For each possible high byte of the port address, the LUT holds the AND of
// every row whose select bit is low (rows are active low):
//
//	lut[hi] = AND{ keyRows[i] : (hi >> i) & 1 == 0, i in 0..7 }
func (u *KeyboardUnit) rebuildScanKey() {
	for hi := 0; hi < 256; hi++ {
		v := uint8(0x1F)
		for i := 0; i < 8; i++ {
			if (hi>>uint(i))&1 == 0 {
				v &= u.keyRows[i]
			}
		}
		u.keyScanLUT[hi] = v
	}
}
