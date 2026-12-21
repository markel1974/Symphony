package mechanic

import (
	"testing"
)

func TestFactoryCreateAsync(t *testing.T) {
	f := NewFactory()
	m := f.Create(nil, nil, "TEST", 0, "async")

	if _, ok := m.(*Async); !ok {
		t.Errorf("Create(kind=\"async\") returned %T, want *Async", m)
	}
}

func TestFactoryCreateSync(t *testing.T) {
	f := NewFactory()

	// Explicit "sync"
	m := f.Create(nil, nil, "TEST", 0, "sync")
	if _, ok := m.(*Sync); !ok {
		t.Errorf("Create(kind=\"sync\") returned %T, want *Sync", m)
	}

	// Any other kind falls back to Sync
	m = f.Create(nil, nil, "TEST", 0, "unknown")
	if _, ok := m.(*Sync); !ok {
		t.Errorf("Create(kind=\"unknown\") returned %T, want *Sync", m)
	}
}
