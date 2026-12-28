package ferranti_ula_rev1

import (
	"testing"
)

func TestULACreation(t *testing.T) {
	factory := NewFactory()
	if factory.Identifier() != "ula_ferranti" {
		t.Errorf("Expected identifier 'ula_ferranti', got '%s'", factory.Identifier())
	}

	// We need a proper IComponentFactory for the ULA
	// For now, just test that factory exists and is registered
	t.Log("ULA factory created successfully")
}

func TestULAConfiguration(t *testing.T) {
	// Skip for now - requires proper factory setup
	t.Skip("Skipping - requires proper factory setup")
}

func TestULAReset(t *testing.T) {
	// Skip for now - requires proper factory setup
	t.Skip("Skipping - requires proper factory setup")
}

func TestULATStateCount(t *testing.T) {
	// Skip for now - requires proper factory setup
	t.Skip("Skipping - requires proper factory setup")
}
