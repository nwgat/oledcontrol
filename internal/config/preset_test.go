package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nwgat/oledcontrol/internal/webos"
)

func TestPresetJSONSaveLoadAndFormats(t *testing.T) {
	dir := t.TempDir()

	// Single preset round-trip
	sdr := webos.DefaultPictureSettings()
	sdr.PictureMode = "expert2"
	sdr.Backlight = 40

	p := InputPreset{
		Name:                "Night Movies",
		Icon:                "bluray",
		Label:               "Movies",
		UHDDeepColor:        true,
		HDMIPCMode:          false,
		GameOptimizer:       false,
		InstantGameResponse: false,
	}
	p.SetPictureForRange("sdr", sdr)

	singlePath := filepath.Join(dir, PresetFileName(p.Name))
	if filepath.Base(singlePath) != "night-movies.json" {
		t.Fatalf("PresetFileName = %q, want night-movies.json", filepath.Base(singlePath))
	}
	if err := SavePresetJSON(singlePath, p); err != nil {
		t.Fatalf("SavePresetJSON: %v", err)
	}

	loaded, err := LoadPresetJSON(singlePath)
	if err != nil {
		t.Fatalf("LoadPresetJSON(single): %v", err)
	}
	if len(loaded) != 1 || loaded[0].Name != "Night Movies" || loaded[0].PictureForRange("sdr").Backlight != 40 {
		t.Fatalf("unexpected single loaded preset: %+v", loaded)
	}

	// JSON array format
	arrayPath := filepath.Join(dir, "array.json")
	if err := os.WriteFile(arrayPath, []byte(`[{"name":"PC Gaming","icon":"pc","label":"PC","uhd_deep_color":true,"hdmi_pc_mode":true},{"icon":"gameconsole","label":"PS5"}]`), 0o600); err != nil {
		t.Fatalf("write array.json: %v", err)
	}
	arrLoaded, err := LoadPresetJSON(arrayPath)
	if err != nil {
		t.Fatalf("LoadPresetJSON(array): %v", err)
	}
	if len(arrLoaded) != 2 {
		t.Fatalf("expected 2 presets from array, got %d", len(arrLoaded))
	}
	if arrLoaded[1].Name != "array 2" {
		t.Errorf("fallback name = %q, want %q", arrLoaded[1].Name, "array 2")
	}

	// Bundle format {"presets": [...]}
	bundlePath := filepath.Join(dir, "bundle.json")
	if err := os.WriteFile(bundlePath, []byte(`{"presets":[{"name":"Desktop Work","icon":"pc","label":"Work","hdmi_pc_mode":true}]}`), 0o600); err != nil {
		t.Fatalf("write bundle.json: %v", err)
	}
	bundleLoaded, err := LoadPresetJSON(bundlePath)
	if err != nil {
		t.Fatalf("LoadPresetJSON(bundle): %v", err)
	}
	if len(bundleLoaded) != 1 || bundleLoaded[0].Name != "Desktop Work" {
		t.Fatalf("unexpected bundle loaded preset: %+v", bundleLoaded)
	}

	// Directory loading across all three files
	all, err := LoadPresetsFromDir(dir)
	if err != nil {
		t.Fatalf("LoadPresetsFromDir: %v", err)
	}
	if len(all) != 4 {
		t.Fatalf("expected 4 presets from dir, got %d", len(all))
	}

	// Missing directory returns nil, nil
	missing, err := LoadPresetsFromDir(filepath.Join(dir, "does-not-exist"))
	if err != nil || len(missing) != 0 {
		t.Fatalf("expected empty result for missing dir, got (%v, %v)", missing, err)
	}

	// Summary includes key metadata
	summary := PresetSummary(p)
	if !strings.Contains(summary, "Label: Movies") || !strings.Contains(summary, "Deep Color") || !strings.Contains(summary, "BL 40") {
		t.Errorf("unexpected PresetSummary: %q", summary)
	}
}

func TestPresetsDirAndSimpleModeConfig(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "oledcontrol", "config.json")
	gotDir := PresetsDir(cfgPath)
	wantDir := filepath.Join(filepath.Dir(cfgPath), "presets")
	if gotDir != wantDir {
		t.Errorf("PresetsDir = %q, want %q", gotDir, wantDir)
	}

	cfg := Default()
	cfg.SimpleMode = true
	if err := Save(cfgPath, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !loaded.SimpleMode {
		t.Errorf("expected SimpleMode=true after round-trip")
	}
}
