package config

import (
	"path/filepath"
	"testing"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "oledcontrol", "config.json")

	// Missing file returns defaults including starter presets.
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load missing file: %v", err)
	}
	if cfg.SelectedHDMI != 1 {
		t.Fatalf("expected default SelectedHDMI=1, got %d", cfg.SelectedHDMI)
	}
	if len(cfg.Presets) == 0 {
		t.Fatalf("expected default presets to be populated")
	}

	cfg.TVHost = "192.168.1.42"
	cfg.SelectedHDMI = 3
	cfg.SetClientKey("192.168.1.42", "abc123key")

	// Update existing preset and add a custom one.
	idx := cfg.UpsertPreset(InputPreset{
		Name:          "Custom HDR",
		Icon:          "pc",
		Label:         "HDR PC",
		PictureMode:   "hdrGame",
		UHDDeepColor:  true,
		HDMIPCMode:    true,
		GameOptimizer: true,
		FreeSyncOLED:  true,
	})
	if idx < 0 {
		t.Fatalf("UpsertPreset returned -1")
	}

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
	if got := loaded.Presets[idx]; got.Name != "Custom HDR" || got.PictureMode != "hdrGame" || !got.FreeSyncOLED {
		t.Errorf("unexpected custom preset: %+v", got)
	}

	if !loaded.DeletePreset(idx) {
		t.Fatalf("expected DeletePreset(%d) to succeed", idx)
	}
}
