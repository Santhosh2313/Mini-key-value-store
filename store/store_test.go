package store

import (
	"os"
	"testing"
)

func TestStore(t *testing.T) {
	logFile := "test.log"
	// Ensure clean start
	os.Remove(logFile)
	defer os.Remove(logFile)

	s, err := NewStore(logFile)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}

	// Test SET and GET
	key, value := "hello", "world"
	if err := s.Set(key, value); err != nil {
		t.Errorf("Set failed: %v", err)
	}

	got, ok := s.Get(key)
	if !ok || got != value {
		t.Errorf("Get failed: expected %s, got %s", value, got)
	}

	// Close and reopen to test persistence (WAL replay)
	s.Close()

	s2, err := NewStore(logFile)
	if err != nil {
		t.Fatalf("Failed to reopen store: %v", err)
	}
	defer s2.Close()

	got, ok = s2.Get(key)
	if !ok || got != value {
		t.Errorf("Persistence check failed: expected %s, got %s", value, got)
	}

	// Test DELETE
	if err := s2.Delete(key); err != nil {
		t.Errorf("Delete failed: %v", err)
	}

	_, ok = s2.Get(key)
	if ok {
		t.Errorf("Delete check failed: key still exists")
	}
}
