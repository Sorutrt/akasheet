package config

import (
	"os"
	"path/filepath"
	"testing"

	"akasheet/internal/filter"
)

func TestLoadReturnsDefaultsWhenMissing(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStorage(dir)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Hotkeys.Toggle != "Ctrl+Alt+R" {
		t.Fatalf("unexpected default toggle hotkey: %q", cfg.Hotkeys.Toggle)
	}
}

func TestLoadBrokenJSONFallsBackToDefaults(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(store.path()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.path(), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ReplacementMode != filter.ReplacementWhite {
		t.Fatalf("expected default replacement mode, got %q", cfg.ReplacementMode)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg := Default()
	cfg.ReplacementMode = filter.ReplacementBlack
	cfg.LastCaptureMode = "fullscreen-fallback"
	cfg.Hotkeys.Resample = "Ctrl+Shift+S"

	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ReplacementMode != filter.ReplacementBlack {
		t.Fatalf("expected black replacement mode, got %q", loaded.ReplacementMode)
	}
	if loaded.LastCaptureMode != "fullscreen-fallback" {
		t.Fatalf("expected capture mode to round-trip, got %q", loaded.LastCaptureMode)
	}
	if loaded.Hotkeys.Resample != "Ctrl+Shift+S" {
		t.Fatalf("expected resample hotkey to round-trip, got %q", loaded.Hotkeys.Resample)
	}
}
