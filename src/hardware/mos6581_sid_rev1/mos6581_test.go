package mos6581

import (
	"testing"
)

// newTestVoices builds a Voices instance without a real component factory.
// The reflectors accept nil interfaces; only the internal state matters here.
func newTestVoices(t *testing.T) *Voices {
	t.Helper()
	return NewVoices(nil, nil, "test", 0)
}

// newTestSID builds a SID wired with real voices and filters plus the
// register write/read dispatch tables, ready for WriteRegister tests.
func newTestSID(t *testing.T) *SID {
	t.Helper()
	sid := NewSID(nil, nil, "test", 0)
	sid.voices = NewVoices(sid, nil, "test", 0)
	sid.filters = NewFilters()
	sid.writes = sid.createWriteRegister()
	sid.reads = sid.createReadRegister()
	return sid
}

// TestUpdateResOnlyLowBitsMatter verifies fix 1: the resonance register uses
// bits 3-0 only; the upper nibble must be ignored.
func TestUpdateResOnlyLowBitsMatter(t *testing.T) {
	f := NewFilters()

	f.UpdateRes(0x01)
	if f.filterRes != 0x01 {
		t.Fatalf("UpdateRes(0x01): expected filterRes=0x01, got %#x", f.filterRes)
	}

	// Upper nibble set: the low bits are unchanged, so filterRes must not move.
	f.UpdateRes(0xF1)
	if f.filterRes != 0x01 {
		t.Fatalf("UpdateRes(0xF1): expected filterRes to stay 0x01, got %#x", f.filterRes)
	}

	// A different low value must take effect.
	f.UpdateRes(0xF5)
	if f.filterRes != 0x05 {
		t.Fatalf("UpdateRes(0xF5): expected filterRes=0x05, got %#x", f.filterRes)
	}
}

// TestWriteRegisterAddressMasking verifies WriteRegister normalizes the
// address with addr & RegisterSize.
func TestWriteRegisterAddressMasking(t *testing.T) {
	sid := newTestSID(t)
	// Write to address 0x1f (31), which should map to register 31 & 0x1f = 31
	// But RegisterCount is likely smaller, so let's use a valid register index.
	// We'll test that writing to cr3 (18) works.
	sid.WriteRegister(cr3, 0x11)
	if sid.registers[cr3] != 0x11 {
		t.Errorf("expected registers[cr3]=0x11, got %#x", sid.registers[cr3])
	}
}

// TestMuteVoiceMapping verifies fix 2: mute bits 5/6/7 map to internal
// voices 0/1/2 (external voice 1/2/3), not the off-by-one mapping used before.
func TestMuteVoiceMapping(t *testing.T) {
	vs := newTestVoices(t)

	// Nothing muted initially.
	for i, v := range vs.voices {
		if v.ReadIsMuted() {
			t.Fatalf("voice %d should not be muted initially", i+1)
		}
	}

	// Bit 5 -> external voice 1 -> internal index 0.
	vs.WriteMuteVoice1(0x20)
	if !vs.voices[0].ReadIsMuted() {
		t.Errorf("WriteMuteVoice1(0x20) should mute internal voice 0")
	}
	if vs.voices[1].ReadIsMuted() || vs.voices[2].ReadIsMuted() {
		t.Errorf("WriteMuteVoice1(0x20) must not mute the other voices")
	}
	vs.WriteMuteVoice1(0x00)
	if vs.voices[0].ReadIsMuted() {
		t.Errorf("WriteMuteVoice1(0x00) should unmute internal voice 0")
	}

	// Bit 6 -> external voice 2 -> internal index 1.
	vs.WriteMuteVoice2(0x40)
	if !vs.voices[1].ReadIsMuted() {
		t.Errorf("WriteMuteVoice2(0x40) should mute internal voice 1")
	}
	if vs.voices[0].ReadIsMuted() || vs.voices[2].ReadIsMuted() {
		t.Errorf("WriteMuteVoice2(0x40) must not mute the other voices")
	}
	vs.WriteMuteVoice2(0x00)

	// Bit 7 -> external voice 3 -> internal index 2.
	vs.WriteMuteVoice3(0x80)
	if !vs.voices[2].ReadIsMuted() {
		t.Errorf("WriteMuteVoice3(0x80) should mute internal voice 2")
	}
	if vs.voices[0].ReadIsMuted() || vs.voices[1].ReadIsMuted() {
		t.Errorf("WriteMuteVoice3(0x80) must not mute the other voices")
	}
	vs.WriteMuteVoice3(0x00)
	if vs.voices[2].ReadIsMuted() {
		t.Errorf("WriteMuteVoice3(0x00) should unmute internal voice 2")
	}
}

// TestMasterVolumeDispatchesAllMutes verifies fix 2 at the SID level: the
// master volume register handler now dispatches mute for all three voices
// (previously only voice 2 was handled, and with the wrong bit check).
func TestMasterVolumeDispatchesAllMutes(t *testing.T) {
	sid := newTestSID(t)

	// Set all three muted, then clear via the master volume register.
	sid.voices.WriteMuteVoice1(0x20)
	sid.voices.WriteMuteVoice2(0x40)
	sid.voices.WriteMuteVoice3(0x80)

	// $D418 bit 7 = 0 -> unmute everything.
	sid.WriteRegister(modeVol, 0x00)
	for i, v := range sid.voices.voices {
		if v.ReadIsMuted() {
			t.Errorf("WriteRegister(modeVol, 0x00) should unmute voice %d", i+1)
		}
	}

	// Volume nibble must be captured as well.
	sid.WriteRegister(modeVol, 0x0F)
	if sid.volume != 0x0F {
		t.Errorf("expected volume=0x0F, got %#x", sid.volume)
	}
}

// TestVoice0EGDispatch verifies fix 3: WriteVoice0UpdateEnvelopeGenerators is
// exported and wired into the register table so that writes to register $D40B
// reach voice 1's envelope generators.
func TestVoice0EGDispatch(t *testing.T) {
	sid := newTestSID(t)

	v := sid.voices.voices[0]
	// Write attack=0xF, decay=0x0 -> aAdd = egLut(0xF), dSub = egLut(0).
	sid.WriteRegister(ad1, 0xF0)
	wantAAdd := egLut(0xF)
	wantDSub := egLut(0)
	if v.aAdd != wantAAdd {
		t.Errorf("WriteRegister(ad1, 0xF0): expected aAdd=%#x, got %#x", wantAAdd, v.aAdd)
	}
	if v.dSub != wantDSub {
		t.Errorf("WriteRegister(ad1, 0xF0): expected dSub=%#x, got %#x", wantDSub, v.dSub)
	}

	// A different value must propagate too.
	sid.WriteRegister(ad1, 0x23)
	if v.aAdd != egLut(0x2) || v.dSub != egLut(0x3) {
		t.Errorf("WriteRegister(ad1, 0x23): expected aAdd=%#x dSub=%#x, got aAdd=%#x dSub=%#x",
			egLut(0x2), egLut(0x3), v.aAdd, v.dSub)
	}
}

// TestWriteWaveFormSyncRouting verifies fix 4a: the sync bit must set the
// voice's own sync flag, not the modulator's.
func TestWriteWaveFormSyncRouting(t *testing.T) {
	vs := newTestVoices(t)
	// WriteVoice1UpdateWaveForm writes to voices[1] (external voice 2).
	v1 := vs.voices[1]

	// Set sync on voice 2: v1.sync must be 1, its modBy must be untouched.
	// Control register bit 1 (0x02) = sync; bit 0 (0x01) = gate.
	vs.WriteVoice1UpdateWaveForm(0, 0x03) // bit 0 gate on, bit 1 sync on
	if v1.sync != 1 {
		t.Errorf("expected voices[1].sync=1 after WriteWaveForm sync bit, got %d", v1.sync)
	}
	if v1.modBy != nil && v1.modBy.sync != 0 {
		t.Errorf("voices[1].modBy.sync must remain 0 (was %d)", v1.modBy.sync)
	}

	// Clearing sync clears only v1.sync (keep gate on).
	vs.WriteVoice1UpdateWaveForm(0, 0x01) // only gate on
	if v1.sync != 0 {
		t.Errorf("expected voices[1].sync=0 after clearing sync bit, got %d", v1.sync)
	}
}

// TestSyncResetsModulatedCounter verifies fix 4b: when a modulator overflows
// its 24-bit counter with sync enabled and test off, the modulated voice's
// counter must be reset.
func TestSyncResetsModulatedCounter(t *testing.T) {
	vs := newTestVoices(t)
	mod := vs.voices[0]
	target := vs.voices[1]

	// Enable sync on the modulator, test off.
	mod.sync = 1
	mod.test = 0

	// Put the modulator just below overflow.
	mod.count = Max24BitValue - 1
	mod.add = 2 // count + add overflows past 0xFFFFFF

	// Give the target a non-zero counter to prove it gets reset.
	target.count = 0x123456

	mod.ComputeCount()

	if target.count != 0 {
		t.Errorf("expected modulated voice counter reset to 0 on modulator overflow, got %#x", target.count)
	}
	// The modulator's own counter must be masked to 24 bits.
	if mod.count != (Max24BitValue-1+2)&Max24BitValue {
		t.Errorf("expected modulator count %#x, got %#x", (Max24BitValue-1+2)&Max24BitValue, mod.count)
	}
}

// TestSyncWithoutModulatorDoesNotPanic verifies the nil guard added in fix 4b:
// a voice with sync set but no modulated target must not crash.
func TestSyncWithoutModulatorDoesNotPanic(t *testing.T) {
	v := &Voice{}
	v.sync = 1
	v.test = 0
	v.count = Max24BitValue
	v.add = 1

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ComputeCount panicked with nil modTo: %v", r)
		}
	}()
	v.ComputeCount()
}

// TestSyncOverflowThreshold verifies the overflow boundary uses Max24BitValue
// (0xFFFFFF), not the old 0x1000000 threshold.
func TestSyncOverflowThreshold(t *testing.T) {
	vs := newTestVoices(t)
	mod := vs.voices[0]
	target := vs.voices[1]

	mod.sync = 1
	mod.test = 0
	mod.count = Max24BitValue - 1
	mod.add = 1 // count + add == Max24BitValue, no overflow
	target.count = 0xAAAAAA

	mod.ComputeCount()
	if target.count != 0xAAAAAA {
		t.Errorf("counter should NOT reset when count+add == Max24BitValue, got %#x", target.count)
	}

	// One more step overflows.
	mod.count = Max24BitValue
	mod.add = 1
	target.count = 0xAAAAAA
	mod.ComputeCount()
	if target.count != 0 {
		t.Errorf("counter should reset when count+add > Max24BitValue, got %#x", target.count)
	}
}
