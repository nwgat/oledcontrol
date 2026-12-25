package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/nwgat/oledcontrol/internal/webos"
)

// InputPreset stores a named, user-saved combination of HDMI input settings
// and full SDR + HDR picture settings (Picture Mode, Brightness, Color,
// Clarity, Aspect Ratio, and AI Picture).
type InputPreset struct {
	Name                string                 `json:"name"`
	Icon                string                 `json:"icon"`
	Label               string                 `json:"label"`
	PictureMode         string                 `json:"picture_mode,omitempty"`
	UHDDeepColor        bool                   `json:"uhd_deep_color"`
	HDMIPCMode          bool                   `json:"hdmi_pc_mode"`
	GameOptimizer       bool                   `json:"game_optimizer"`
	InstantGameResponse bool                   `json:"instant_game_response"`
	FreeSyncOLED        bool                   `json:"freesync_oled"`
	SDRPicture          *webos.PictureSettings `json:"sdr_picture,omitempty"`
	HDRPicture          *webos.PictureSettings `json:"hdr_picture,omitempty"`
}

// PictureForRange returns the PictureSettings for "sdr" or "hdr", falling back
// to sensible defaults (and legacy PictureMode if present).
func (p InputPreset) PictureForRange(dynamicRange string) webos.PictureSettings {
	if strings.EqualFold(dynamicRange, "hdr") {
		if p.HDRPicture != nil {
			return *p.HDRPicture
		}
		return defaultHDRPicture(p.PictureMode)
	}
	if p.SDRPicture != nil {
		return *p.SDRPicture
	}
	return defaultSDRPicture(p.PictureMode)
}

// SetPictureForRange updates either the SDR or HDR PictureSettings on p.
func (p *InputPreset) SetPictureForRange(dynamicRange string, ps webos.PictureSettings) {
	copyPS := ps
	if strings.EqualFold(dynamicRange, "hdr") {
		p.HDRPicture = &copyPS
		return
	}
	p.SDRPicture = &copyPS
	p.PictureMode = ps.PictureMode
}

func defaultSDRPicture(mode string) webos.PictureSettings {
	ps := webos.DefaultPictureSettings()
	if mode != "" && !strings.HasPrefix(strings.ToLower(mode), "hdr") && !strings.HasPrefix(strings.ToLower(mode), "dolby") {
		ps.PictureMode = mode
	}
	return ps
}

func defaultHDRPicture(mode string) webos.PictureSettings {
	ps := webos.DefaultPictureSettings()
	ps.PictureMode = "hdrGame"
	if strings.HasPrefix(strings.ToLower(mode), "hdr") || strings.HasPrefix(strings.ToLower(mode), "dolby") {
		ps.PictureMode = mode
	} else if strings.EqualFold(mode, "filmMaker") {
		ps.PictureMode = "hdrFilmMaker"
	} else if strings.EqualFold(mode, "cinema") {
		ps.PictureMode = "hdrCinema"
	}
	ps.Backlight = 100
	ps.Contrast = 100
	ps.PeakBrightness = "high"
	ps.HDRDynamicToneMapping = "HGIG"
	return ps
}

// Config holds persisted user settings for oledcontrol.
type Config struct {
	TVHost       string            `json:"tv_host"`
	ClientKeys   map[string]string `json:"client_keys,omitempty"`
	SelectedHDMI int               `json:"selected_hdmi"`
	SimpleMode   bool              `json:"simple_mode,omitempty"`
	Presets      []InputPreset     `json:"presets,omitempty"`
}

// Default returns a Config with sensible defaults and no pre-populated presets.
func Default() Config {
	return Config{
		ClientKeys:   make(map[string]string),
		SelectedHDMI: 1,
		Presets:      []InputPreset{},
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
	if cfg.Presets == nil {
		cfg.Presets = []InputPreset{}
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

// DeletePreset removes the preset at idx.
func (c *Config) DeletePreset(idx int) bool {
	if idx < 0 || idx >= len(c.Presets) {
		return false
	}
	c.Presets = append(c.Presets[:idx], c.Presets[idx+1:]...)
	return true
}
