package entity

import (
	"strings"
	"testing"
)

func TestNewID(t *testing.T) {
	seen := map[string]bool{}

	for range 1000 {
		id := NewID()

		if len(id) != idLength {
			t.Fatalf("id %q has length %d, want %d", id, len(id), idLength)
		}

		if strings.Trim(id, alphabets) != "" {
			t.Fatalf("id %q has characters outside the alphabet", id)
		}

		if seen[id] {
			t.Fatalf("duplicate id %q", id)
		}

		seen[id] = true
	}
}

func TestGenerateUuid(t *testing.T) {
	if id := generateUuid(); len(id) != idLength {
		t.Errorf("uuid fallback %q has length %d, want %d", id, len(id), idLength)
	}
}
