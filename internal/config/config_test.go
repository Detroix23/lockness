// Package config_test verifies configuration behavior from outside the config package.
package config_test

import (
	"path/filepath"
	"testing"

	"github.com/Detroix23/lockness/internal/config"
)

// TestLoadSaveRoundTrip verifies that Save and Load preserve connection settings.
func TestLoadSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.toml")
	t.Setenv("LOCKNESS_CONFIG", path)

	cfg := config.Default()
	cfg.Active = "box"
	cfg.Connections = append(cfg.Connections, config.Connection{Name: "box", IP: "192.168.1.20", Port: 8080})

	if err := config.Save(cfg); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := config.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if got.Active != "box" {
		t.Errorf("Active = %q, want %q", got.Active, "box")
	}
	if len(got.Connections) != 2 {
		t.Fatalf("got %d connections, want 2", len(got.Connections))
	}
	if got.Connections[1].URL() != "http://192.168.1.20:8080/v1" {
		t.Errorf("URL = %q, want %q", got.Connections[1].URL(), "http://192.168.1.20:8080/v1")
	}
}

// TestLoadMissingFileReturnsDefault verifies that a missing file yields defaults.
func TestLoadMissingFileReturnsDefault(t *testing.T) {
	t.Setenv("LOCKNESS_CONFIG", filepath.Join(t.TempDir(), "does-not-exist.toml"))

	got, err := config.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.Active != "localhost" || len(got.Connections) != 1 {
		t.Errorf("got %+v, want default config", got)
	}
}

// TestConnectionUnknownName verifies that an unknown connection returns an error.
func TestConnectionUnknownName(t *testing.T) {
	cfg := config.Default()
	if _, err := cfg.Connection("nope"); err == nil {
		t.Error("expected error for unknown connection name")
	}
}
