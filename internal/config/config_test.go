package config

import (
	"path/filepath"
	"testing"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "oledcontrol", "config.json")

	// Missing file returns defaults.
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load missing file: %v", err)
	}
	if cfg.SelectedHDMI != 1 {
		t.Fatalf("expected default SelectedHDMI=1, got %d", cfg.SelectedHDMI)
	}

	cfg.TVHost = "192.168.1.42"
	cfg.SelectedHDMI = 3
	cfg.SetClientKey("192.168.1.42", "abc123key")

	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load saved file: %v", err)
	}
	if loaded.TVHost != "192.168.1.42" {
		t.Errorf("TVHost = %q, want %q", loaded.TVHost, "192.168.1.42")
	}
	if loaded.SelectedHDMI != 3 {
		t.Errorf("SelectedHDMI = %d, want 3", loaded.SelectedHDMI)
	}
	if got := loaded.ClientKey("192.168.1.42"); got != "abc123key" {
		t.Errorf("ClientKey = %q, want %q", got, "abc123key")
	}
}
