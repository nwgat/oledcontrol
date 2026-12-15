package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Config holds persisted user settings for oledcontrol.
type Config struct {
	TVHost       string            `json:"tv_host"`
	ClientKeys   map[string]string `json:"client_keys,omitempty"`
	SelectedHDMI int               `json:"selected_hdmi"`
}

// Default returns a Config with sensible defaults.
func Default() Config {
	return Config{
		ClientKeys:   make(map[string]string),
		SelectedHDMI: 1,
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
