package config

import (
	"testing"
)

func TestLoad(t *testing.T) {

	// Random port test
	t.Setenv("PORT", "9000")
	cfg := Load()

	if cfg.Port != "9000" {
		t.Fatalf("Port = %q, want %q", cfg.Port, "9000")
	}

	// Deafault fallback test
	t.Setenv("PORT", "")
	cfg = Load()

	if cfg.Port != "8080" {
		t.Fatalf("Port = %q, want %q", cfg.Port, "8080")
	}

}
