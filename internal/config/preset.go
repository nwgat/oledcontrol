package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/nwgat/oledcontrol/internal/webos"
)

// PresetBundle wraps one or more presets when stored in a JSON file with a
// top-level "presets" array.
type PresetBundle struct {
	Presets []InputPreset `json:"presets"`
}

// PresetsDir returns the directory next to cfgPath used for user-managed JSON
// preset files (e.g. ~/.config/oledcontrol/presets).
func PresetsDir(cfgPath string) string {
	cfgPath = strings.TrimSpace(cfgPath)
	if cfgPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(cfgPath), "presets")
}

// SavePresetJSON writes a single InputPreset as pretty-printed JSON atomically.
func SavePresetJSON(path string, p InputPreset) error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return errors.New("preset name is required")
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

// LoadPresetJSON reads one or more InputPreset entries from a JSON file.
// It accepts:
//   - a single InputPreset JSON object: {"name": "Gaming", ...}
//   - a JSON array of InputPreset objects: [{"name": "Gaming", ...}, ...]
//   - a wrapper object: {"presets": [...]}
func LoadPresetJSON(path string) ([]InputPreset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("preset JSON file %s is empty", filepath.Base(path))
	}

	fallbackName := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))

	var out []InputPreset
	switch trimmed[0] {
	case '[':
		if err := json.Unmarshal(trimmed, &out); err != nil {
			return nil, fmt.Errorf("parse preset array JSON: %w", err)
		}
	case '{':
		// Check for {"presets": [...]} bundle wrapper first.
		var rawMap map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &rawMap); err != nil {
			return nil, fmt.Errorf("parse preset JSON: %w", err)
		}
		if _, hasPresets := rawMap["presets"]; hasPresets {
			var bundle PresetBundle
			if err := json.Unmarshal(trimmed, &bundle); err != nil {
				return nil, fmt.Errorf("parse preset bundle JSON: %w", err)
			}
			out = bundle.Presets
		} else {
			var single InputPreset
			if err := json.Unmarshal(trimmed, &single); err != nil {
				return nil, fmt.Errorf("parse preset JSON: %w", err)
			}
			out = []InputPreset{single}
		}
	default:
		return nil, fmt.Errorf("invalid JSON in %s: expected object or array", filepath.Base(path))
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("no presets found in %s", filepath.Base(path))
	}

	for i := range out {
		out[i].Name = strings.TrimSpace(out[i].Name)
		if out[i].Name == "" {
			if len(out) == 1 {
				out[i].Name = fallbackName
			} else {
				out[i].Name = fmt.Sprintf("%s %d", fallbackName, i+1)
			}
		}
		normalizePresetPicture(out[i].SDRPicture)
		normalizePresetPicture(out[i].HDRPicture)
	}
	return out, nil
}

func normalizePresetPicture(ps *webos.PictureSettings) {
	if ps == nil {
		return
	}
	if strings.TrimSpace(ps.PictureMode) == "" {
		ps.PictureMode = webos.DefaultPictureSettings().PictureMode
	}
}

// LoadPresetsFromDir scans dir for *.json files (sorted by name) and loads all
// presets found. If dir does not exist, an empty slice and nil error are returned.
func LoadPresetsFromDir(dir string) ([]InputPreset, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}
	sort.Strings(files)

	var all []InputPreset
	for _, f := range files {
		loaded, err := LoadPresetJSON(f)
		if err != nil {
			return all, fmt.Errorf("%s: %w", filepath.Base(f), err)
		}
		all = append(all, loaded...)
	}
	return all, nil
}

// PresetSummary returns a concise one-line human-readable summary of a preset
// for display in Simple Mode cards.
func PresetSummary(p InputPreset) string {
	var parts []string
	if lbl := strings.TrimSpace(p.Label); lbl != "" {
		parts = append(parts, "Label: "+lbl)
	}
	if icon := strings.TrimSpace(webos.IconName(p.Icon)); icon != "" {
		parts = append(parts, "Icon: "+icon)
	}
	var flags []string
	if p.UHDDeepColor {
		flags = append(flags, "Deep Color")
	}
	if p.HDMIPCMode {
		flags = append(flags, "PC Mode")
	}
	if p.GameOptimizer {
		flags = append(flags, "Game Opt")
	}
	if p.InstantGameResponse {
		flags = append(flags, "VRR/ALLM")
	}
	if p.FreeSyncOLED {
		flags = append(flags, "FreeSync")
	}
	if len(flags) > 0 {
		parts = append(parts, strings.Join(flags, ", "))
	}
	sdr := p.PictureForRange("sdr")
	hdr := p.PictureForRange("hdr")
	parts = append(parts, fmt.Sprintf("SDR: %s (BL %d)", sdr.PictureMode, sdr.Backlight))
	parts = append(parts, fmt.Sprintf("HDR: %s (BL %d)", hdr.PictureMode, hdr.Backlight))
	return strings.Join(parts, "  ·  ")
}

// PresetFileName converts a preset name into a safe lowercase .json filename.
func PresetFileName(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			lastDash = false
		case !lastDash && b.Len() > 0:
			b.WriteByte('-')
			lastDash = true
		}
	}
	res := strings.Trim(b.String(), "-")
	if res == "" {
		res = "preset"
	}
	return res + ".json"
}
