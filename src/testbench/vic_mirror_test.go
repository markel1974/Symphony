package testbench

import "testing"

// vicMirrorProgram is a 6510 program that writes the border color $D020
// through each of the 16 VIC mirrors ($D020, $D060, ..., $D3E0) and reads it
// back through $D020 and through the mirror. Exit code on the debug cart:
// $00 pass, $FF fail. It goes through CPU -> PLA -> VIC like real software.
var vicMirrorProgram = []byte{
	0x01, 0x08, // load address $0801
	// BASIC: 10 SYS 2061
	0x0b, 0x08, 0x0a, 0x00, 0x9e, 0x32, 0x30, 0x36, 0x31, 0x00, 0x00, 0x00,
	0xa9, 0x00, //       $080D LDA #$00
	0x85, 0xfd, //       $080F STA $FD       ; mirror index = color
	0xa9, 0x20, //       $0811 LDA #$20
	0x85, 0xfb, //       $0813 STA $FB
	0xa9, 0xd0, //       $0815 LDA #$D0
	0x85, 0xfc, //       $0817 STA $FC       ; ($FB) = $D020
	0xa0, 0x00, //       $0819 LDY #$00
	0xa5, 0xfd, // loop: $081B LDA $FD
	0x91, 0xfb, //       $081D STA ($FB),Y   ; write through the mirror
	0xad, 0x20, 0xd0, // $081F LDA $D020     ; read canonical
	0x29, 0x0f, //       $0822 AND #$0F
	0xc5, 0xfd, //       $0824 CMP $FD
	0xd0, 0x25, //       $0826 BNE fail
	0xb1, 0xfb, //       $0828 LDA ($FB),Y   ; read through the mirror
	0x29, 0x0f, //       $082A AND #$0F
	0xc5, 0xfd, //       $082C CMP $FD
	0xd0, 0x1d, //       $082E BNE fail
	0x18,       //       $0830 CLC
	0xa5, 0xfb, //       $0831 LDA $FB
	0x69, 0x40, //       $0833 ADC #$40      ; next mirror
	0x85, 0xfb, //       $0835 STA $FB
	0xa5, 0xfc, //       $0837 LDA $FC
	0x69, 0x00, //       $0839 ADC #$00
	0x85, 0xfc, //       $083B STA $FC
	0xe6, 0xfd, //       $083D INC $FD
	0xa5, 0xfd, //       $083F LDA $FD
	0xc9, 0x10, //       $0841 CMP #$10
	0xd0, 0xd6, //       $0843 BNE loop
	0xa9, 0x00, //       $0845 LDA #$00
	0x8d, 0xff, 0xd7, // $0847 STA $D7FF     ; pass
	0x4c, 0x4a, 0x08, // $084A JMP *
	0xa9, 0xff, // fail: $084D LDA #$FF
	0x8d, 0xff, 0xd7, // $084F STA $D7FF     ; fail
	0x4c, 0x52, 0x08, // $0852 JMP *
}

// TestVICRegisterMirrorsThroughCPU runs vicMirrorProgram on the complete machine.
func TestVICRegisterMirrorsThroughCPU(t *testing.T) {
	m, err := newMachine()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = m.autostart(vicMirrorProgram, 5_000_000); err != nil {
		t.Fatal(err)
	}
	m.run(2_000_000)
	if !m.sid.exited {
		t.Fatalf("program did not finish")
	}
	if m.sid.exitCode != 0x00 {
		t.Fatalf("VIC mirror test failed through the CPU bus (exit code $%02X)", m.sid.exitCode)
	}
}
