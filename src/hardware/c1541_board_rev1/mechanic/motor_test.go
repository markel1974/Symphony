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
}

func TestMotorReset(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)
	m.active = true
	m.spinUpTime = 100

	m.Reset()

	if m.active {
		t.Error("after Reset active = true, want false")
	}
	if m.spinUpTime != 0 {
		t.Errorf("after Reset spinUpTime = %d, want 0", m.spinUpTime)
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

func TestMotorSpinningUp(t *testing.T) {
	m := NewMotor(nil, nil, "TEST", 0)
	if m.SpinningUp() {
		t.Error("SpinningUp() = true when stopped with no spin-up pending")
	}
	m.SetActive(true)
	if !m.SpinningUp() {
		t.Error("SpinningUp() = false right after activation")
	}
	before := m.spinUpTime
	_ = m.SpinningUp()
	if m.spinUpTime != before {
		t.Error("SpinningUp() must not consume spin-up time")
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
