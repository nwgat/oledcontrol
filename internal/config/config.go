package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// InputPreset stores a named, editable combination of HDMI input & picture mode settings.
type InputPreset struct {
	Name                string `json:"name"`
	Icon                string `json:"icon"`
	Label               string `json:"label"`
	PictureMode         string `json:"picture_mode"`
	UHDDeepColor        bool   `json:"uhd_deep_color"`
	HDMIPCMode          bool   `json:"hdmi_pc_mode"`
	GameOptimizer       bool   `json:"game_optimizer"`
	InstantGameResponse bool   `json:"instant_game_response"`
	FreeSyncOLED        bool   `json:"freesync_oled"`
}

// Config holds persisted user settings for oledcontrol.
type Config struct {
	TVHost       string            `json:"tv_host"`
	ClientKeys   map[string]string `json:"client_keys,omitempty"`
	SelectedHDMI int               `json:"selected_hdmi"`
	Presets      []InputPreset     `json:"presets,omitempty"`
}

// DefaultPresets returns the built-in starter presets for LG OLED C2 inputs.
func DefaultPresets() []InputPreset {
	return []InputPreset{
		{
			Name:                "PC Monitor (4:4:4)",
			Icon:                "pc",
			Label:               "PC",
			PictureMode:         "game",
			UHDDeepColor:        true,
			HDMIPCMode:          true,
			GameOptimizer:       true,
			InstantGameResponse: true,
			FreeSyncOLED:        false,
		},
		{
			Name:                "PC Gaming (FreeSync)",
			Icon:                "pc",
			Label:               "PC",
			PictureMode:         "game",
			UHDDeepColor:        true,
			HDMIPCMode:          true,
			GameOptimizer:       true,
			InstantGameResponse: true,
			FreeSyncOLED:        true,
		},
		{
			Name:                "Console Gaming",
			Icon:                "gameconsole",
			Label:               "Game Console",
			PictureMode:         "game",
			UHDDeepColor:        true,
			HDMIPCMode:          false,
			GameOptimizer:       true,
			InstantGameResponse: true,
			FreeSyncOLED:        false,
		},
		{
			Name:                "Movie / Streaming",
			Icon:                "streamingbox",
			Label:               "Streaming Box",
			PictureMode:         "filmMaker",
			UHDDeepColor:        true,
			HDMIPCMode:          false,
			GameOptimizer:       false,
			InstantGameResponse: false,
			FreeSyncOLED:        false,
		},
	}
}

// Default returns a Config with sensible defaults.
func Default() Config {
	return Config{
		ClientKeys:   make(map[string]string),
		SelectedHDMI: 1,
		Presets:      DefaultPresets(),
	}
}

// DefaultPath returns ~/.config/oledcontrol/config.json (or OS equivalent).
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "oledcontrol", "config.json"), nil
}

// Load reads Config from path. If the file does not exist, Default() is returned with no error.
func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), err
	}
	if cfg.ClientKeys == nil {
		cfg.ClientKeys = make(map[string]string)
	}
	if cfg.SelectedHDMI < 1 || cfg.SelectedHDMI > 4 {
		cfg.SelectedHDMI = 1
	}
	if len(cfg.Presets) == 0 {
		cfg.Presets = DefaultPresets()
	}
	return cfg, nil
}

// Save writes Config to path atomically, creating parent directories as needed.
func Save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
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

// ClientKey returns the stored webOS pairing key for the given TV host.
func (c *Config) ClientKey(host string) string {
	if c.ClientKeys == nil {
		return ""
	}
	return c.ClientKeys[host]
}

// SetClientKey stores the webOS pairing key for the given TV host.
func (c *Config) SetClientKey(host, key string) {
	if c.ClientKeys == nil {
		c.ClientKeys = make(map[string]string)
	}
	if key == "" {
		delete(c.ClientKeys, host)
		return
	}
	c.ClientKeys[host] = key
}

// UpsertPreset updates an existing preset with matching name (case-insensitive)
// or appends a new preset, returning its index.
func (c *Config) UpsertPreset(p InputPreset) int {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return -1
	}
	for i, existing := range c.Presets {
		if strings.EqualFold(existing.Name, p.Name) {
			c.Presets[i] = p
			return i
		}
	}
	c.Presets = append(c.Presets, p)
	return len(c.Presets) - 1
}

// DeletePreset removes the preset at idx if more than one preset exists.
func (c *Config) DeletePreset(idx int) bool {
	if len(c.Presets) <= 1 || idx < 0 || idx >= len(c.Presets) {
		return false
	}
	c.Presets = append(c.Presets[:idx], c.Presets[idx+1:]...)
	return true
}
