package domain

import "testing"

func TestExternalReferenceTrimsSurroundingWhitespace(t *testing.T) {
	got, err := NormalizeExternalRef("  rider-2026-001  ")
	if err != nil {
		t.Fatalf("normalize external reference: %v", err)
	}
	if got != "rider-2026-001" {
		t.Fatalf("unexpected normalized reference: %q", got)
	}
}
