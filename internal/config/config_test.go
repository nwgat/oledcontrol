package config

import (
	"path/filepath"
	"testing"

	"github.com/nwgat/oledcontrol/internal/webos"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "oledcontrol", "config.json")

	// Missing file returns defaults including starter presets with SDR & HDR picture settings.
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
	if got := cfg.Presets[0].PictureForRange("sdr"); got.Backlight != 65 || got.PictureMode != "game" {
		t.Errorf("unexpected default PC SDR picture: %+v", got)
	}
	if got := cfg.Presets[0].PictureForRange("hdr"); got.Backlight != 100 || got.PictureMode != "hdrGame" || got.HDRDynamicToneMapping != "HGIG" {
		t.Errorf("unexpected default PC HDR picture: %+v", got)
	}

	cfg.TVHost = "192.168.1.42"
	cfg.SelectedHDMI = 3
	cfg.SetClientKey("192.168.1.42", "abc123key")

	sdrPic := webos.DefaultPictureSettings()
	sdrPic.PictureMode = "expert2"
	sdrPic.Backlight = 45
	sdrPic.Color = 52
	sdrPic.Sharpness = 0

	hdrPic := webos.DefaultPictureSettings()
	hdrPic.PictureMode = "hdrGame"
	hdrPic.Backlight = 100
	hdrPic.PeakBrightness = "high"
	hdrPic.HDRDynamicToneMapping = "HGIG"
	hdrPic.AIPicture = false

	custom := InputPreset{
		Name:          "Custom Dual Range",
		Icon:          "pc",
		Label:         "HDR PC",
		UHDDeepColor:  true,
		HDMIPCMode:    true,
		GameOptimizer: true,
		FreeSyncOLED:  true,
	}
	custom.SetPictureForRange("sdr", sdrPic)
	custom.SetPictureForRange("hdr", hdrPic)

	idx := cfg.UpsertPreset(custom)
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
	gotPreset := loaded.Presets[idx]
	if gotPreset.PictureForRange("sdr").Backlight != 45 || gotPreset.PictureForRange("sdr").PictureMode != "expert2" {
		t.Errorf("unexpected loaded SDR picture: %+v", gotPreset.PictureForRange("sdr"))
	}
	if gotPreset.PictureForRange("hdr").Backlight != 100 || gotPreset.PictureForRange("hdr").PeakBrightness != "high" {
		t.Errorf("unexpected loaded HDR picture: %+v", gotPreset.PictureForRange("hdr"))
	}

	if !loaded.DeletePreset(idx) {
		t.Fatalf("expected DeletePreset(%d) to succeed", idx)
	}
}
