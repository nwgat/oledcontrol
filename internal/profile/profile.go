package profile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nwgat/oledcontrol/internal/webos"
)

// CurrentVersion is the schema version written to exported profile files.
const CurrentVersion = 1

// HDMIProfile holds the exported configuration for a single HDMI port (1..4).
type HDMIProfile struct {
	Port                int    `json:"port"`
	ID                  string `json:"id"`
	Label               string `json:"label,omitempty"`
	Icon                string `json:"icon,omitempty"`
	UHDDeepColor        bool   `json:"uhd_deep_color"`
	HDMIPCMode          bool   `json:"hdmi_pc_mode"`
	GameOptimizer       bool   `json:"game_optimizer"`
	InstantGameResponse bool   `json:"instant_game_response"`
	FreeSyncOLED        bool   `json:"freesync_oled"`
}

// Profile is a portable JSON snapshot of LG OLED C2 HDMI input and picture settings.
type Profile struct {
	Version      int                   `json:"version"`
	ExportedAt   string                `json:"exported_at"`
	TVHost       string                `json:"tv_host,omitempty"`
	SelectedHDMI int                   `json:"selected_hdmi"`
	HDMIInputs   []HDMIProfile         `json:"hdmi_inputs"`
	Picture      webos.PictureSettings `json:"picture"`
}

// New creates a Profile stamped with CurrentVersion and the current UTC time.
func New(tvHost string, selectedHDMI int, inputsByID map[string]webos.ExternalInput, hdmiSettings map[int]webos.HDMIInputSettings, pic webos.PictureSettings) Profile {
	if selectedHDMI < 1 || selectedHDMI > 4 {
		selectedHDMI = 1
	}

	hdmiList := make([]HDMIProfile, 0, 4)
	for port := 1; port <= 4; port++ {
		id := fmt.Sprintf("HDMI_%d", port)
		hp := HDMIProfile{
			Port: port,
			ID:   id,
		}
		if ext, ok := inputsByID[id]; ok {
			hp.Label = ext.Label
			hp.Icon = strings.TrimSuffix(ext.Icon, ".png")
		}
		if hs, ok := hdmiSettings[port]; ok {
			hp.UHDDeepColor = hs.UHDDeepColor
			hp.HDMIPCMode = hs.HDMIPCMode
			hp.GameOptimizer = hs.GameOptimizer
			hp.InstantGameResponse = hs.InstantGameResponse
			hp.FreeSyncOLED = hs.FreeSyncOLED
		}
		hdmiList = append(hdmiList, hp)
	}

	return Profile{
		Version:      CurrentVersion,
		ExportedAt:   time.Now().UTC().Format(time.RFC3339),
		TVHost:       strings.TrimSpace(tvHost),
		SelectedHDMI: selectedHDMI,
		HDMIInputs:   hdmiList,
		Picture:      pic,
	}
}

// Save writes p as pretty-printed JSON to path atomically.
func Save(path string, p Profile) error {
	if p.Version == 0 {
		p.Version = CurrentVersion
	}
	if p.ExportedAt == "" {
		p.ExportedAt = time.Now().UTC().Format(time.RFC3339)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Load reads and validates a Profile from path.
func Load(path string) (Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, err
	}

	p := Profile{
		SelectedHDMI: 1,
		Picture:      webos.DefaultPictureSettings(),
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return Profile{}, fmt.Errorf("parse profile JSON: %w", err)
	}
	if p.Version < 1 || p.Version > CurrentVersion {
		return Profile{}, fmt.Errorf("unsupported profile version %d", p.Version)
	}
	if p.SelectedHDMI < 1 || p.SelectedHDMI > 4 {
		p.SelectedHDMI = 1
	}
	return p, nil
}
