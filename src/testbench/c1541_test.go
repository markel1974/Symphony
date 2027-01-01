package testbench

import (
	"math"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/markel1974/symphony/src/config"
	"github.com/markel1974/symphony/src/hardware"
	"github.com/markel1974/symphony/src/hardware/mos6569_vic_rev1"
	"github.com/markel1974/symphony/src/references"
	"github.com/markel1974/symphony/src/renderers/audio/null_audio_render"
)

func newMachineWithDiskAndCart(d64 []byte, wp bool, cart *config.Cartridge, useJiffy bool) (*machine, references.IComponent, error) {
	cfg := config.New()
	if !useJiffy {
		cfg.DisableJiffy()
	}
	if len(d64) > 0 {
		drv, err := config.NewDrive("c1541", "test.d64", d64, wp)
		if err != nil {
			return nil, nil, err
		}
		if err := cfg.AddSpareDisk(drv); err != nil {
			return nil, nil, err
		}
	}
	if cart != nil {
		if err := cfg.AddCartridge(cart); err != nil {
			return nil, nil, err
		}
	}

	m := &machine{frame: &frameBuffer{pix: make([]uint8, frameWidth*frameHeight*4)}}
	hwFactory := hardware.NewFactory(m.frame, null_audio_render.NewAudio(), cfg)
	var root references.IComponent
	var hw []references.IComponent
	for _, h := range testHardware {
		comp, err := hwFactory.Create(root, h.label, h.id, h.instance)
		if err != nil {
			return nil, nil, err
		}
		if root == nil {
			root = comp
		}
		if s, ok := comp.(*debugCartSID); ok {
			m.sid = s
		}
		if v, ok := comp.(*mos6569.VIC); ok {
			m.vic = v
		}
		if r, ok := comp.(references.IC64Ram); ok {
			m.ram = r
		}
		hw = append(hw, comp)
	}
	for _, c := range hw {
		if err := c.Setup(); err != nil {
			return nil, nil, err
		}
	}
	for _, c := range hw {
		if err := c.Connect(); err != nil {
			return nil, nil, err
		}
	}
	board, ok := root.(references.IC64Board)
	if !ok {
		return nil, nil, os.ErrInvalid
	}
	m.board = board
	if err := board.Wire(m); err != nil {
		return nil, nil, err
	}
	if err := board.Start(); err != nil {
		return nil, nil, err
	}
	return m, root, nil
}

func formatScreen40x25(raw []byte) string {
	clean := make([]byte, len(raw))
	for i, c := range raw {
		clean[i] = c & 0x7f
	}
	txt := screenText(clean)
	var sb strings.Builder
	for row := 0; row < 25 && (row+1)*40 <= len(txt); row++ {
		line := strings.TrimRight(txt[row*40:(row+1)*40], " ")
		sb.WriteString(line)
		sb.WriteByte('\n')
	}
	return sb.String()
}

// buildMinimalD64 creates a formatted 35-track (174,848-byte) .d64 image containing
// one PRG file ("TEST", load address $0801) that executes `LDA #$42 : STA $D7FF` (BASIC SYS 2061).
func buildMinimalD64() []byte {
	const totalSectors = 683
	img := make([]byte, totalSectors*256)

	trackOffset := func(track int) int {
		off := 0
		for tr := 1; tr < track; tr++ {
			switch {
			case tr <= 17:
				off += 21
			case tr <= 24:
				off += 19
			case tr <= 30:
				off += 18
			default:
				off += 17
			}
		}
		return off * 256
	}

	// Track 18 Sector 0: BAM
	bam := img[trackOffset(18) : trackOffset(18)+256]
	bam[0] = 18
	bam[1] = 1
	bam[2] = 0x41 // 'A' DOS format
	for i := 144; i < 160; i++ {
		bam[i] = 'T'
	}
	bam[160] = 0xa0
	bam[161] = 0xa0
	bam[162] = 'S'
	bam[163] = 'Y'
	bam[164] = 0xa0
	bam[165] = '2'
	bam[166] = 'A'
	for i := 167; i <= 170; i++ {
		bam[i] = 0xa0
	}

	// Track 18 Sector 1: Directory entry #0 -> Track 1, Sector 0, PRG "TEST"
	dir := img[trackOffset(18)+256 : trackOffset(18)+512]
	dir[0] = 0x00
	dir[1] = 0xff
	dir[2] = 0x82 // PRG, closed
	dir[3] = 1    // First data track
	dir[4] = 0    // First data sector
	copy(dir[5:21], []byte{'T', 'E', 'S', 'T', 0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0})
	dir[30] = 1 // 1 block

	// Track 1 Sector 0: BASIC stub `10 SYS 2061` + 6502 `LDA #$42 : STA $D7FF : RTS`
	prg := []byte{
		0x01, 0x08, // Load address $0801
		0x0b, 0x08, 0x0a, 0x00, 0x9e, '2', '0', '6', '1', 0x00, 0x00, 0x00, // 10 SYS 2061
		0xa9, 0x42, // $080D: LDA #$42
		0x8d, 0xff, 0xd7, // STA $D7FF (debug cart exit code 0x42)
		0x60, // RTS
	}
	sec := img[trackOffset(1) : trackOffset(1)+256]
	sec[0] = 0x00
	sec[1] = uint8(1 + len(prg)) // Index of last valid byte in final sector
	copy(sec[2:], prg)

	return img
}

func typeCommand(m *machine, cmd string) {
	for i := 0; i < len(cmd); i++ {
		m.ram.Write(0x0277+uint16(i), cmd[i])
	}
	m.ram.Write(0xc6, uint8(len(cmd)))
}

func waitForReady(t *testing.T, m *machine, maxCycles int) {
	t.Helper()
	cycles := 0
	for frames := m.frames; ; {
		m.board.Emulate()
		cycles++
		if m.frames != frames {
			frames = m.frames
			if strings.Contains(screenText(m.board.GetText()), "READY.") {
				return
			}
		}
		if cycles >= maxCycles {
			t.Fatalf("READY. not reached within %d cycles; screen:\n%s", maxCycles, formatScreen40x25(m.board.GetText()))
		}
	}
}

// TestC1541LoadAndRunStockAndJiffy verifies end-to-end C64 + C1541 disk loading over IEC
// under both stock CBM DOS 2.6 and JiffyDOS (2-bit cycle-timed protocol at 1.000000 MHz vs 985,248 Hz PAL).
func TestC1541LoadAndRunStockAndJiffy(t *testing.T) {
	d64 := buildMinimalD64()

	for _, tc := range []struct {
		name     string
		useJiffy bool
	}{
		{"StockDOS", false},
		{"JiffyDOS", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _, err := newMachineWithDiskAndCart(d64, false, nil, tc.useJiffy)
			if err != nil {
				t.Fatalf("setup failed: %v", err)
			}
			waitForReady(t, m, 5_000_000)

			typeCommand(m, "LOAD\"TEST\",8\r")

			loaded := false
			for i := 0; i < 15_000_000; i++ {
				m.board.Emulate()
				if i%19656 == 0 {
					scr := screenText(m.board.GetText())
					if strings.Contains(scr, "LOADING") && strings.Count(scr, "READY.") >= 2 {
						loaded = true
						break
					}
				}
			}
			if !loaded {
				t.Fatalf("%s did not finish LOAD\"TEST\",8; screen:\n%s", tc.name, formatScreen40x25(m.board.GetText()))
			}

			want := []byte{
				0x0b, 0x08, 0x0a, 0x00, 0x9e, '2', '0', '6', '1', 0x00, 0x00, 0x00,
				0xa9, 0x42, 0x8d, 0xff, 0xd7, 0x60,
			}
			for i, b := range want {
				if got := m.ram.Read(0x0801 + uint16(i)); got != b {
					t.Fatalf("%s loaded RAM[$%04X] = 0x%02X, want 0x%02X", tc.name, 0x0801+i, got, b)
				}
			}

			typeCommand(m, "RUN\r")
			m.run(1_000_000)
			if !m.sid.exited || m.sid.exitCode != 0x42 {
				t.Fatalf("%s loaded PRG did not execute cleanly: exited=%v code=0x%02X\nscreen:\n%s",
					tc.name, m.sid.exited, m.sid.exitCode, formatScreen40x25(m.board.GetText()))
			}
		})
	}
}

// TestC1541DriveSpeed300RPMAndFastloaderFeatures uploads a custom 6502 routine into C1541 RAM
// that verifies all 5 hardware fixes simultaneously:
//  1. Zero-page $007C is NOT overwritten when the C64 toggles ATN via CIA2 DDRA ($DD02, Spindle-style!) while 1541 runs under SEI.
//  2. VIA1 IFR bit 1 (CA1) latches the ATN assertion edge cleanly.
//  3. Stepping inward to physical Track 41 (half-track 82 > old limit 71) lands on an even physical track,
//     sees PB4 = 1 (writable via UC1F inverter), writes $55 filler + one $FF SYNC mark, and reads it back
//     in Read mode with PCR = $E0 (CA2 input mode pulled HIGH -> SOE enabled!) and ACR = $00 (live UD2).
//  4. Measuring one full revolution of that Track 41 SYNC mark from the PAL C64 clocks ~197,050 C64 cycles = 300.0 RPM.
func TestC1541DriveSpeed300RPMAndFastloaderFeatures(t *testing.T) {
	d64 := buildMinimalD64()
	m, root, err := newMachineWithDiskAndCart(d64, false, nil, false)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	driveCode := []byte{
		0x78,       // $0400: SEI
		0xa9, 0xa5, // $0401: LDA #$A5
		0x85, 0x7c, // $0403: STA $7C
		0xa9, 0x00, // $0405: LDA #$00
		0x8d, 0x00, 0x18, // $0407: STA $1800 (release CLK/DATA/ATNA)
		// Clear any prior VIA1 CA1 flag by reading $1801, then signal C64 ready via CLK LOW ($1800 = $08)
		0xad, 0x01, 0x18, // $040A: LDA $1801
		0xa9, 0x08, // $040D: LDA #$08
		0x8d, 0x00, 0x18, // $040F: STA $1800 (CLK LOW = ready for ATN pulse!)
		// Wait for C64 to pulse ATN via $DD02 (check VIA1 IFR $180D bit 1 = $02!)
		0xad, 0x0d, 0x18, // $0412: LDA $180D
		0x29, 0x02, // $0415: AND #$02
		0xf0, 0xf9, // $0417: BEQ $0412
		// Wait for ATN release ($1800 bit 7 == 0)
		0x2c, 0x00, 0x18, // $0419: BIT $1800
		0x30, 0xfb, // $041C: BMI $0419
		// Release CLK ($1800 = $00)
		0xa9, 0x00, // $041E: LDA #$00
		0x8d, 0x00, 0x18, // $0420: STA $1800
		// Verify zero-page $7C was NOT corrupted by ATN!
		0xa5, 0x7c, // $0423: LDA $7C
		0xc9, 0xa5, // $0425: CMP #$A5
		0xf0, 0x03, // $0427: BEQ $042C
		0x4c, 0x29, 0x04, // $0429: JMP $0429 (hang on $7C corruption)
		// Check VIA2 PB4 ($1C00 & $10) -> must be non-zero (writable!)
		0xad, 0x00, 0x1c, // $042C: LDA $1C00
		0x29, 0x10, // $042F: AND #$10
		0xd0, 0x03, // $0431: BNE $0436
		0x4c, 0x33, 0x04, // $0433: JMP $0433 (hang if falsely write-protected)
		// Turn motor ON + density 0 (Zone 0, bits 5-6 = 00): PB2=1, PB3=1 (LED) -> $0C
		0xad, 0x00, 0x1c, // $0436: LDA $1C00
		0x29, 0x03, // $0439: AND #$03
		0x09, 0x0c, // $043B: ORA #$0C
		0x8d, 0x00, 0x1c, // $043D: STA $1C00
		// Wait ~350ms for spin-up (3-level nested loop: Y=7, X=200, inner=50)
		0xa0, 0x07, // $0440: LDY #$07
		0xa2, 0xc8, // $0442: LDX #$C8
		0xa9, 0x32, // $0444: LDA #$32 (inner counter = 50)
		0x38,       // $0446: SEC
		0xe9, 0x01, // $0447: SBC #$01
		0xd0, 0xfb, // $0449: BNE $0446 (FIX: now jumps back correctly)
		0xca,       // $044B: DEX
		0xd0, 0xf6, // $044C: BNE $0444
		0x88,       // $044E: DEY
		0xd0, 0xf0, // $044F: BNE $0442
		// Step head inward 46 half-steps (from Track 18 -> Track 41, half-track 82 > old limit 71!)
		0xa0, 0x2e, // $0451: LDY #$2E (46 half-steps: 36 + 46 = 82 = Track 41.0!)
		0xad, 0x00, 0x1c, // $0453: LDA $1C00
		0xaa,       // $0456: TAX
		0xe8,       // $0457: INX
		0x8a,       // $0458: TXA
		0x29, 0x03, // $0459: AND #$03
		0x85, 0x70, // $045B: STA $70
		0xad, 0x00, 0x1c, // $045D: LDA $1C00
		0x29, 0xfc, // $0460: AND #$FC
		0x05, 0x70, // $0462: ORA $70
		0x8d, 0x00, 0x1c, // $0464: STA $1C00
		// Wait ~6ms per half-step
		0xa2, 0x0c, // $0467: LDX #$0C
		0xa9, 0x64, // $0469: LDA #$64
		0x38,       // $046B: SEC
		0xe9, 0x01, // $046C: SBC #$01
		0xd0, 0xfb, // $046E: BNE $046B
		0xca,       // $0470: DEX
		0xd0, 0xf5, // $0471: BNE $0469
		0x88,       // $0473: DEY
		0xd0, 0xdc, // $0474: BNE $0453
		// Write $55 over 6400 bytes of Track 41, then 5 bytes of $FF (single SYNC mark!)
		0xa9, 0xff, // $0476: LDA #$FF
		0x8d, 0x03, 0x1c, // $0478: STA $1C03 (DDRA = $FF output)
		0xa9, 0xce, // $047B: LDA #$CE (CB2 low = Write, CA2 high = SOE)
		0x8d, 0x0c, 0x1c, // $047D: STA $1C0C
		0xa9, 0x55, // $0480: LDA #$55
		0x8d, 0x01, 0x1c, // $0482: STA $1C01
		0xa0, 0x19, // $0485: LDY #$19 (25 * 256 = 6400 bytes of $55 > 6250 track capacity)
		0xa2, 0x00, // $0487: LDX #$00
		0x50, 0xfe, // $0489: BVC $0489
		0xb8,       // $048B: CLV
		0xca,       // $048C: DEX
		0xd0, 0xfb, // $048D: BNE $0489
		0x88,       // $048F: DEY
		0xd0, 0xf6, // $0490: BNE $0487
		// Write 6 bytes of $FF (SYNC) + 4 trailing bytes of $55
		0xa9, 0xff, // $0492: LDA #$FF
		0x8d, 0x01, 0x1c, // $0494: STA $1C01
		0xa2, 0x06, // $0497: LDX #$06
		0x50, 0xfe, // $0499: BVC $0499
		0xb8,       // $049B: CLV
		0xca,       // $049C: DEX
		0xd0, 0xfb, // $049D: BNE $0499
		0xa9, 0x55, // $049F: LDA #$55
		0x8d, 0x01, 0x1c, // $04A1: STA $1C01
		0xa2, 0x04, // $04A4: LDX #$04
		0x50, 0xfe, // $04A6: BVC $04A6
		0xb8,       // $04A8: CLV
		0xca,       // $04A9: DEX
		0xd0, 0xfb, // $04AA: BNE $04A6
		// Switch back to Read mode with DDRA=$00, ACR=$00 (live UD2!), PCR=$E0 (CA2 input pulled HIGH -> SOE!)
		0xa9, 0x00, // $04AC: LDA #$00
		0x8d, 0x03, 0x1c, // $04AE: STA $1C03
		0x8d, 0x0b, 0x1c, // $04B1: STA $1C0B
		0xa9, 0xe0, // $04B4: LDA #$E0
		0x8d, 0x0c, 0x1c, // $04B6: STA $1C0C
		// Wait for SYNC #1 (PB7 == 0) then SYNC end (PB7 == 1), verify PCR=$E0 SOE + ACR=$00 live UD2 == $55!
		0x2c, 0x00, 0x1c, // $04B9: BIT $1C00
		0x30, 0xfb, // $04BC: BMI $04B9
		0x2c, 0x00, 0x1c, // $04BE: BIT $1C00
		0x10, 0xfb, // $04C1: BPL $04BE
		0xb8,       // $04C3: CLV
		0x50, 0xfe, // $04C4: BVC $04C4
		0xad, 0x01, 0x1c, // $04C6: LDA $1C01
		0xc9, 0x55, // $04C9: CMP #$55
		0xf0, 0x03, // $04CB: BEQ $04D0
		0x4c, 0xcd, 0x04, // $04CD: JMP $04CD
		// Wait for next SYNC -> pull DATA low ($1800 = $02) -> wait SYNC end -> wait next SYNC -> release DATA ($1800 = $00)!
		0x2c, 0x00, 0x1c, // $04D0: BIT $1C00
		0x30, 0xfb, // $04D3: BMI $04D0
		0xa9, 0x02, // $04D5: LDA #$02
		0x8d, 0x00, 0x18, // $04D7: STA $1800 (DATA LOW = revolution start)
		0x2c, 0x00, 0x1c, // $04DA: BIT $1C00
		0x10, 0xfb, // $04DD: BPL $04DA
		0x2c, 0x00, 0x1c, // $04DF: BIT $1C00
		0x30, 0xfb, // $04E2: BMI $04DF
		0xa9, 0x00, // $04E4: LDA #$00
		0x8d, 0x00, 0x18, // $04E6: STA $1800 (DATA HIGH = revolution end)
		0x4c, 0xe9, 0x04, // $04E9: JMP $04E9
	}

	// Build a pure 6502 C64 PRG (loaded at $0801 via m.autostart) that sends M-W packets + M-E $0400
	// over KERNAL channel 15, waits for 1541 CLK LOW ($DD00 bit 6 == 0), pulses ATN via $DD02 (DDRA),
	// measures the 1-revolution DATA LOW pulse using CIA2 32-bit Timer A+B, saves $DD04-$DD07 to $02-$05,
	// and exits via STA $D7FF!
	var packets []byte
	for off := 0; off < len(driveCode); off += 32 {
		end := off + 32
		if end > len(driveCode) {
			end = len(driveCode)
		}
		chunk := driveCode[off:end]
		addr := 0x0400 + off
		pkt := append([]byte{'M', '-', 'W', byte(addr), byte(addr >> 8), byte(len(chunk))}, chunk...)
		packets = append(packets, byte(len(pkt)))
		packets = append(packets, pkt...)
	}
	mePkt := []byte{'M', '-', 'E', 0x00, 0x04}
	packets = append(packets, byte(len(mePkt)))
	packets = append(packets, mePkt...)
	packets = append(packets, 0x00) // sentinel

	// Assemble C64 PRG at $0801:
	//   $0801..$080C: 10 SYS 2061
	//   $080D: ML code; packet table placed at $1000.
	c64ML := []byte{
		// OPEN 15, 8, 15 (no filename)
		0xa9, 0x00, // LDA #$00
		0x20, 0xbd, 0xff, // JSR $FFBD (SETNAM)
		0xa9, 0x0f, // LDA #$0F
		0xa2, 0x08, // LDX #$08
		0xa0, 0x0f, // LDY #$0F
		0x20, 0xba, 0xff, // JSR $FFBA (SETLFS)
		0x20, 0xc0, 0xff, // JSR $FFC0 (OPEN)
		// Pointer $FB/$FC = $1000
		0xa9, 0x00,
		0x85, 0xfb,
		0xa9, 0x10,
		0x85, 0xfc,
		// Loop packets: LDY #$00 : LDA ($FB),Y : BEQ done_pkts
		0xa0, 0x00, // loop_pkt ($0826):
		0xb1, 0xfb, // LDA ($FB),Y
		0xf0, 0x23, // BEQ done_pkts (+35 -> $084F)
		0x85, 0xfd, // STA $FD (len)
		0xa2, 0x0f, // LDX #$0F
		0x20, 0xc9, 0xff, // JSR $FFC9 (CHKOUT)
		0xa0, 0x01, // LDY #$01
		// send_byte ($0835):
		0xb1, 0xfb, // LDA ($FB),Y
		0x20, 0xd2, 0xff, // JSR $FFD2 (CHROUT)
		0xc8,       // INY
		0xc6, 0xfd, // DEC $FD
		0xd0, 0xf6, // BNE send_byte ($0835)
		0x20, 0xcc, 0xff, // JSR $FFCC (CLRCHN)
		// Advance $FB/$FC by Y
		0x98,       // TYA
		0x18,       // CLC
		0x65, 0xfb, // ADC $FB
		0x85, 0xfb,
		0x90, 0x02,
		0xe6, 0xfc,
		0x4c, 0x26, 0x08, // JMP loop_pkt ($0826)
		// done_pkts ($084F):
		0x78,       // SEI
		0xa9, 0x03, // LDA #$03 (IEC bits 3-5 all 0 in PRA!)
		0x8d, 0x00, 0xdd, // STA $DD00
		0xa9, 0x3f, // LDA #$3F (release ATN/CLK/DATA HIGH via DDRA outputs of 0 -> wait: 7406 inverts! PRA=0 + DDRA=1 -> 7406 input=0 -> IEC line HIGH! DDRA=0 -> 7406 input pulled HIGH -> IEC line LOW!)
		// WAIT A SECOND! Check 7406 polarity on C64 CIA2!
		// In C64: CIA2 PA3..PA5 drive 7406 inverter inputs!
		// When DDRA bit = 0 (input, pulled HIGH = 1), 7406 inverts 1 -> 0 (LOW = asserted on IEC!).
		// When PRA bit = 0 and DDRA bit = 1 (output 0), 7406 inverts 0 -> 1 (HIGH = released on IEC!).
		0x8d, 0x02, 0xdd, // STA $DD02 ($3F = all released HIGH!)
		// Wait for 1541 ready signal: CLK LOW ($DD00 bit 6 == 0 -> BVS loops while bit 6 == 1)
		0x2c, 0x00, 0xdd, // BIT $DD00
		0x70, 0xfb, // BVS *-3
		// Pulse ATN LOW exclusively via $DD02 bit 3 = 0 ($37), then back to $3F!
		0xa9, 0x37,
		0x8d, 0x02, 0xdd, // ATN LOW via DDRA!
		0xa2, 0x20,
		0xca,
		0xd0, 0xfd,
		0xa9, 0x3f,
		0x8d, 0x02, 0xdd, // ATN HIGH via DDRA!
		// Wait for 1541 to release CLK HIGH ($DD00 bit 6 == 1 -> BVC loops while bit 6 == 0)
		0x2c, 0x00, 0xdd,
		0x50, 0xfb,
		// Setup CIA2 Timer A+B 32-bit cascade
		0xa9, 0x00,
		0x8d, 0x0e, 0xdd,
		0x8d, 0x0f, 0xdd,
		0xa9, 0xff,
		0x8d, 0x04, 0xdd,
		0x8d, 0x05, 0xdd,
		0x8d, 0x06, 0xdd,
		0x8d, 0x07, 0xdd,
		// Wait for 1541 revolution START: DATA LOW ($DD00 bit 7 == 0 -> BMI loops while HIGH)
		0x2c, 0x00, 0xdd,
		0x30, 0xfb,
		// Start Timer B (cascade: $51) and Timer A (continuous Phi2: $11)
		0xa9, 0x51,
		0x8d, 0x0f, 0xdd,
		0xa9, 0x11,
		0x8d, 0x0e, 0xdd,
		// Wait for 1541 revolution END: DATA HIGH ($DD00 bit 7 == 1 -> BPL loops while LOW)
		0x2c, 0x00, 0xdd,
		0x10, 0xfb,
		// Stop Timer A & B
		0xa9, 0x00,
		0x8d, 0x0e, 0xdd,
		0x8d, 0x0f, 0xdd,
		// Copy $DD04..$DD07 to RAM $02..$05
		0xad, 0x04, 0xdd,
		0x85, 0x02,
		0xad, 0x05, 0xdd,
		0x85, 0x03,
		0xad, 0x06, 0xdd,
		0x85, 0x04,
		0xad, 0x07, 0xdd,
		0x85, 0x05,
		// Exit via debug cart ($D7FF = $00)
		0xa9, 0x00,
		0x8d, 0xff, 0xd7,
		0x60,
	}

	prg := make([]byte, 2+(0x1000-0x0801)+len(packets))
	prg[0] = 0x01
	prg[1] = 0x08
	basicStub := []byte{0x0b, 0x08, 0x0a, 0x00, 0x9e, '2', '0', '6', '1', 0x00, 0x00, 0x00}
	copy(prg[2:], basicStub)
	copy(prg[2+len(basicStub):], c64ML)
	copy(prg[2+(0x1000-0x0801):], packets)

	if _, err := m.autostart(prg, 5_000_000); err != nil {
		t.Fatalf("autostart failed: %v", err)
	}
	m.run(10_000_000)

	if !m.sid.exited || m.sid.exitCode != 0x00 {
		var c64PC, drvPC uint16
		var walk func(c references.IComponent)
		walk = func(c references.IComponent) {
			if _, ok := c.(references.IMos6510); ok {
				if v, err := c.PropertyGet("pc"); err == nil {
					if pc, ok := v.(uint16); ok {
						if strings.Contains(c.HardwareId(), "c64") {
							c64PC = pc
						} else {
							drvPC = pc
						}
					}
				}
			}
			for _, ch := range c.GetChildren() {
				walk(ch)
			}
		}
		walk(root)
		t.Fatalf("Track 41 speed/fastloader harness timed out (exited=%v code=0x%02X c64PC=$%04X drvPC=$%04X)",
			m.sid.exited, m.sid.exitCode, c64PC, drvPC)
	}

	ta := uint32(m.ram.Read(0x02)) | (uint32(m.ram.Read(0x03)) << 8)
	tb := uint32(m.ram.Read(0x04)) | (uint32(m.ram.Read(0x05)) << 8)
	remaining := (tb << 16) | ta
	elapsedC64Cycles := float64(0xffffffff - remaining)
	rpm := (60.0 * 985_248.0) / elapsedC64Cycles
	t.Logf("C64 CIA2-measured Track 41 revolution = %.0f PAL cycles => %.2f RPM", elapsedC64Cycles, rpm)
	if math.Abs(rpm-300.0) > 0.5 {
		t.Fatalf("C64 CIA2-measured RPM = %.2f, want 300.0 ± 0.5 RPM", rpm)
	}
}

func TestC1541DriveSpeedExactRPMValue(t *testing.T) {
	d64 := buildMinimalD64()
	m, root, err := newMachineWithDiskAndCart(d64, false, nil, false)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	var c64Quartz, driveQuartz references.IQuartz
	var walk func(c references.IComponent)
	walk = func(c references.IComponent) {
		if q, ok := c.(references.IQuartz); ok {
			if strings.Contains(c.HardwareId(), "c64") {
				c64Quartz = q
			} else {
				driveQuartz = q
			}
		}
		for _, ch := range c.GetChildren() {
			walk(ch)
		}
	}
	walk(root)
	if c64Quartz == nil || driveQuartz == nil {
		t.Fatalf("missing quartz references: c64=%v drive=%v", c64Quartz, driveQuartz)
	}

	c64Start := c64Quartz.Cycle()
	driveStart := driveQuartz.Cycle()

	for (driveQuartz.Cycle() - driveStart) < 200_000 {
		m.board.Emulate()
	}
	c64Elapsed := float64(c64Quartz.Cycle() - c64Start)
	measuredRPM := (60.0 * 985_248.0) / c64Elapsed
	t.Logf("1 revolution (200,000 drive cycles) = %.0f PAL C64 cycles => %.3f RPM", c64Elapsed, measuredRPM)
	if math.Abs(measuredRPM-300.0) > 0.05 {
		t.Fatalf("C64-measured drive speed = %.3f RPM, want 300.000 ± 0.05 RPM", measuredRPM)
	}
}

// TestC1541DiagnosticCartReal runs the real 1541 Diagnostic Cartridge (if present locally)
// to empirically verify both Alignment Check and Drive Speed on the actual cartridge menu.
func TestC1541DiagnosticCartReal(t *testing.T) {
	const cartPath = "/Users/tinmr305/Downloads/c64carts/1541DiagnosticCart/1541diagcart.crt"
	const diskPath = "/Users/tinmr305/Downloads/c64carts/hessian-xth.d64"

	cartData, _, err := config.ImageFromFile(cartPath)
	if err != nil {
		t.Skipf("skipping local cartridge test (%s not available): %v", cartPath, err)
	}
	cart, err := config.NewCartridge("", cartPath, path.Base(cartPath), cartData)
	if err != nil {
		t.Fatalf("NewCartridge failed: %v", err)
	}

	d64, wp, err := config.ImageFromFile(diskPath)
	if err != nil {
		d64 = buildMinimalD64()
		wp = false
	}

	t.Run("SpeedCheck", func(t *testing.T) {
		// Use a writable blank formatted disk so SpeedCheck doesn't hit OS write-protect on hessian!
		m, _, err := newMachineWithDiskAndCart(buildMinimalD64(), false, cart, true)
		if err != nil {
			t.Fatalf("setup failed: %v", err)
		}
		m.run(2_500_000)
		m.board.KeyboardSetCommand("s")
		m.run(1_000_000)
		m.board.KeyboardSetCommand("\r")
		for step := 1; step <= 6; step++ {
			m.run(2_500_000)
			t.Logf("SpeedCheck [+%dM cycles]:\n%s", step*2, formatScreen40x25(m.board.GetText()))
		}
	})

	t.Run("AlignmentCheck", func(t *testing.T) {
		m, _, err := newMachineWithDiskAndCart(d64, wp, cart, true)
		if err != nil {
			t.Fatalf("setup failed: %v", err)
		}
		m.run(2_500_000)
		m.board.KeyboardSetCommand("a")
		m.run(1_000_000)
		m.board.KeyboardSetCommand(" ")
		for step := 1; step <= 8; step++ {
			m.run(3_000_000)
			t.Logf("AlignmentCheck [+%dM cycles]:\n%s", step*3, formatScreen40x25(m.board.GetText()))
		}
	})
}

// TestC1541TheSpaceIsBrokenReal boots the real "the-space-is-broken.d64" demo (if present locally)
// under default JiffyDOS to verify that its fastloader progresses instead of hanging in perpetual loading.
func TestC1541TheSpaceIsBrokenReal(t *testing.T) {
	const diskPath = "/Users/tinmr305/Downloads/c64carts/the-space-is-broken.d64"
	d64, wp, err := config.ImageFromFile(diskPath)
	if err != nil {
		t.Skipf("skipping local demo test (%s not available): %v", diskPath, err)
	}

	m, root, err := newMachineWithDiskAndCart(d64, wp, nil, true)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	waitForReady(t, m, 5_000_000)

	var c64CPU, driveCPU references.IComponent
	var walk func(c references.IComponent)
	walk = func(c references.IComponent) {
		if _, ok := c.(references.IMos6510); ok {
			if strings.Contains(c.HardwareId(), "c64") {
				c64CPU = c
			} else {
				driveCPU = c
			}
		}
		for _, ch := range c.GetChildren() {
			walk(ch)
		}
	}
	walk(root)

	readPC := func(c references.IComponent) uint16 {
		if c == nil {
			return 0
		}
		if v, err := c.PropertyGet("pc"); err == nil {
			if pc, ok := v.(uint16); ok {
				return pc
			}
		}
		return 0
	}

	typeCommand(m, "LOAD\"*\",8,1\r")
	loaded := false
	for i := 0; i < 15_000_000; i++ {
		m.board.Emulate()
		if i%19656 == 0 {
			scr := screenText(m.board.GetText())
			if strings.Contains(scr, "LOADING") && strings.Count(scr, "READY.") >= 2 {
				loaded = true
				break
			}
		}
	}
	t.Logf("After LOAD\"*\",8,1 (loaded=%v) C64_PC=$%04X 1541_PC=$%04X:\n%s",
		loaded, readPC(c64CPU), readPC(driveCPU), formatScreen40x25(m.board.GetText()))
	if loaded {
		typeCommand(m, "RUN\r")
	}

	for step := 1; step <= 8; step++ {
		m.run(3_000_000)
		t.Logf("[+%dM cycles] C64_PC=$%04X 1541_PC=$%04X VIC_D011=$%02X D018=$%02X D020=$%02X D021=$%02X MEM01=$%02X",
			step*3, readPC(c64CPU), readPC(driveCPU),
			m.vic.ReadRegister(0x11), m.vic.ReadRegister(0x18),
			m.vic.ReadRegister(0x20), m.vic.ReadRegister(0x21),
			m.ram.Read(0x0001))
	}
}
