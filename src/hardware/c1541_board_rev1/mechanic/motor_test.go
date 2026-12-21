package mechanic

import (
	"testing"
)

func TestNewMotor(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)

	if m.active {
		t.Error("active = true, want false")
	}
	if m.spinUpTime != 0 {
		t.Errorf("spinUpTime = %d, want 0", m.spinUpTime)
	}
	if m.rotationCycles != 0 {
		t.Errorf("rotationCycles = %d, want 0", m.rotationCycles)
	}
}

func TestMotorReset(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)
	m.active = true
	m.spinUpTime = 100
	m.rotationCycles = 50

	m.Reset()

	if m.active {
		t.Error("after Reset active = true, want false")
	}
	if m.spinUpTime != 0 {
		t.Errorf("after Reset spinUpTime = %d, want 0", m.spinUpTime)
	}
	if m.rotationCycles != 0 {
		t.Errorf("after Reset rotationCycles = %d, want 0", m.rotationCycles)
	}
}

func TestMotorSetActive(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)

	// Activate: should set spinUpTime
	m.SetActive(true)
	if !m.active {
		t.Error("active = false after SetActive(true)")
	}
	if m.spinUpTime != motorSpinUpDelay {
		t.Errorf("spinUpTime = %d, want %d", m.spinUpTime, motorSpinUpDelay)
	}

	// Deactivate
	m.SetActive(false)
	if m.active {
		t.Error("active = true after SetActive(false)")
	}

	// Re-activate: spinUpTime should be reset
	m.spinUpTime = 0
	m.SetActive(true)
	if m.spinUpTime != motorSpinUpDelay {
		t.Errorf("spinUpTime = %d, want %d on re-activation", m.spinUpTime, motorSpinUpDelay)
	}
}

func TestMotorSpinUp(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)
	m.active = true
	m.spinUpTime = 3

	// Should return true while spinning up
	for i := 0; i < 3; i++ {
		if !m.SpinUp() {
			t.Errorf("SpinUp() = false at iteration %d, want true", i)
		}
	}

	// Should return false when spin-up complete
	if m.SpinUp() {
		t.Error("SpinUp() = true after spin-up complete, want false")
	}
	if m.spinUpTime != 0 {
		t.Errorf("spinUpTime = %d, want 0", m.spinUpTime)
	}
}

func TestMotorTryRotate(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)

	// With 0 rotation cycles, TryRotate should return true immediately
	if !m.TryRotate() {
		t.Error("TryRotate() = false with 0 cycles, want true")
	}

	// TryRotate decrements rotationCycles: from 3 -> 2, returns false
	m.rotationCycles = 3
	if m.TryRotate() {
		t.Error("TryRotate() = true with cycles 3, want false")
	}
	if m.rotationCycles != 2 {
		t.Errorf("rotationCycles = %d, want 2", m.rotationCycles)
	}
	if m.TryRotate() {
		t.Error("TryRotate() = true with cycles 1, want false")
	}
	if m.rotationCycles != 1 {
		t.Errorf("rotationCycles = %d, want 1", m.rotationCycles)
	}
	if !m.TryRotate() {
		t.Error("TryRotate() = false when cycles reach 0, want true")
	}
	if m.rotationCycles != 0 {
		t.Errorf("rotationCycles = %d, want 0", m.rotationCycles)
	}
}

func TestMotorRotate(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)
	d := newStubDisk()
	d.data = make([]byte, 100) // non-empty so Rotate() doesn't divide by zero
	d.microSecPB = 32

	m.Rotate(d)

	if m.rotationCycles != 32 {
		t.Errorf("rotationCycles = %d, want 32", m.rotationCycles)
	}
	if d.rotateCalls != 1 {
		t.Errorf("disk.Rotate() calls = %d, want 1", d.rotateCalls)
	}
}

func TestMotorEmulateNoop(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)
	m.Emulate() // should not panic or change state
}

func TestMotorSetupConnect(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)
	if err := m.Setup(); err != nil {
		t.Errorf("Setup() returned error: %v", err)
	}
	if err := m.Connect(); err != nil {
		t.Errorf("Connect() returned error: %v", err)
	}
	if m.EmulationRequired() {
		t.Error("EmulationRequired() should be false for Motor")
	}
	if !m.Internal() {
		t.Error("Internal() should be true for Motor")
	}
}

func TestMotorIsActive(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)

	if m.IsActive() {
		t.Error("IsActive() = true initially, want false")
	}

	m.SetActive(true)
	if !m.IsActive() {
		t.Error("IsActive() = false after SetActive(true), want true")
	}

	m.SetActive(false)
	if m.IsActive() {
		t.Error("IsActive() = true after SetActive(false), want false")
	}
}
