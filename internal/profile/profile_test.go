package profile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nwgat/oledcontrol/internal/webos"
)

func TestProfileSaveAndLoadRoundTrip(t *testing.T) {
	inputs := map[string]webos.ExternalInput{
		"HDMI_1": {ID: "HDMI_1", Label: "Gaming PC", Icon: "pc.png", Port: 1, Connected: true},
		"HDMI_2": {ID: "HDMI_2", Label: "Xiaomi OTT", Icon: "streamingbox.png", Port: 2, Connected: true},
	}
	hdmiSettings := map[int]webos.HDMIInputSettings{
		1: {Port: 1, UHDDeepColor: true, HDMIPCMode: true, GameOptimizer: true, InstantGameResponse: true},
		2: {Port: 2, UHDDeepColor: true},
	}
	pic := webos.DefaultPictureSettings()
	pic.PictureMode = "hdrGame"
	pic.Backlight = 95
	pic.HDRDynamicToneMapping = "HGIG"
	pic.TruMotionMode = "off"

	p := New("192.168.1.10", 2, inputs, hdmiSettings, pic)
	path := filepath.Join(t.TempDir(), "oled-c2-backup.json")

	if err := Save(path, p); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Version != CurrentVersion {
		t.Errorf("Version = %d, want %d", loaded.Version, CurrentVersion)
	}
	if loaded.SelectedHDMI != 2 {
		t.Errorf("SelectedHDMI = %d, want 2", loaded.SelectedHDMI)
	}
	if len(loaded.HDMIInputs) != 4 {
		t.Fatalf("len(HDMIInputs) = %d, want 4", len(loaded.HDMIInputs))
	}
	if loaded.HDMIInputs[0].Label != "Gaming PC" || loaded.HDMIInputs[0].Icon != "pc" || !loaded.HDMIInputs[0].HDMIPCMode {
		t.Errorf("unexpected HDMI 1 profile: %+v", loaded.HDMIInputs[0])
	}
	if loaded.Picture.PictureMode != "hdrGame" || loaded.Picture.Backlight != 95 {
		t.Errorf("unexpected picture profile: %+v", loaded.Picture)
	}
}

func TestPictureProfileSaveAndLoadRoundTrip(t *testing.T) {
	pic := webos.DefaultPictureSettings()
	pic.PictureMode = "filmMaker"
	pic.Backlight = 65
	pic.Contrast = 90
	pic.Brightness = 48
	pic.Color = 55
	pic.Tint = -3
	pic.ColorTemperature = -15
	pic.WhiteBalanceColorTemperature = "warm2"
	pic.Sharpness = 10
	pic.RealCinema = true
	pic.TruMotionMode = "cinemaClear"
	pic.TruMotionJudder = 2
	pic.TruMotionBlur = 4
	pic.AspectRatio = "just_scan"
	pic.JustScan = "on"
	pic.AIPicture = true

	p := NewPictureProfile("192.168.1.50", pic)
	path := filepath.Join(t.TempDir(), "oled-picture-settings.json")

	if err := SavePicture(path, p); err != nil {
		t.Fatalf("SavePicture: %v", err)
	}

	loaded, err := LoadPicture(path)
	if err != nil {
		t.Fatalf("LoadPicture: %v", err)
	}
	if loaded.Version != CurrentVersion {
		t.Errorf("Version = %d, want %d", loaded.Version, CurrentVersion)
	}
	if loaded.TVHost != "192.168.1.50" {
		t.Errorf("TVHost = %q, want 192.168.1.50", loaded.TVHost)
	}
	if loaded.PictureMode != "filmMaker" {
		t.Errorf("PictureMode = %q, want filmMaker", loaded.PictureMode)
	}
	if loaded.Picture != pic {
		t.Errorf("Picture mismatch:\ngot:  %+v\nwant: %+v", loaded.Picture, pic)
	}
}

func TestLoadPictureFromFullProfile(t *testing.T) {
	pic := webos.DefaultPictureSettings()
	pic.PictureMode = "hdrCinema"
	pic.Backlight = 100
	pic.HDRDynamicToneMapping = "on"

	full := New("192.168.1.10", 1, nil, nil, pic)
	path := filepath.Join(t.TempDir(), "full-profile.json")
	if err := Save(path, full); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := LoadPicture(path)
	if err != nil {
		t.Fatalf("LoadPicture: %v", err)
	}
	if loaded.PictureMode != "hdrCinema" || loaded.Picture.Backlight != 100 || loaded.Picture.HDRDynamicToneMapping != "on" {
		t.Errorf("unexpected picture loaded from full profile: %+v", loaded)
	}
}

func TestLoadPictureDefaultsAndVersionValidation(t *testing.T) {
	dir := t.TempDir()

	partialPath := filepath.Join(dir, "partial.json")
	if err := os.WriteFile(partialPath, []byte(`{"version": 1, "picture": {"Backlight": 42}}`), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	loaded, err := LoadPicture(partialPath)
	if err != nil {
		t.Fatalf("LoadPicture partial: %v", err)
	}
	defaults := webos.DefaultPictureSettings()
	if loaded.Picture.Backlight != 42 {
		t.Errorf("Backlight = %d, want 42", loaded.Picture.Backlight)
	}
	if loaded.Picture.Contrast != defaults.Contrast {
		t.Errorf("Contrast = %d, want default %d", loaded.Picture.Contrast, defaults.Contrast)
	}
	if loaded.PictureMode != defaults.PictureMode {
		t.Errorf("PictureMode = %q, want default %q", loaded.PictureMode, defaults.PictureMode)
	}

	badPath := filepath.Join(dir, "bad-version.json")
	if err := os.WriteFile(badPath, []byte(`{"version": 99, "picture": {}}`), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := LoadPicture(badPath); err == nil {
		t.Errorf("expected error for unsupported version, got nil")
	}
}

func TestProfileTargetModesAndNameRoundTrip(t *testing.T) {
	pic := webos.DefaultPictureSettings()
	pic.Backlight = 80
	pic.Color = 52

	p := New("192.168.1.25", 1, nil, nil, pic)
	p.Name = "Gaming HDR"
	p.TargetModes = []string{"game", "hdrGame", "dolbyHdrGame"}

	path := filepath.Join(t.TempDir(), "gaming-hdr.json")
	if err := Save(path, p); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Name != "Gaming HDR" {
		t.Errorf("Name = %q, want Gaming HDR", loaded.Name)
	}
	if len(loaded.TargetModes) != 3 || loaded.TargetModes[0] != "game" || loaded.TargetModes[1] != "hdrGame" || loaded.TargetModes[2] != "dolbyHdrGame" {
		t.Errorf("TargetModes = %v, want [game hdrGame dolbyHdrGame]", loaded.TargetModes)
	}
	if loaded.Picture.Backlight != 80 || loaded.Picture.Color != 52 {
		t.Errorf("unexpected picture settings: %+v", loaded.Picture)
	}
}
