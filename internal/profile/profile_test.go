package profile

import (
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
