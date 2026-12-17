package webos

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// ExternalInput describes an external input reported by ssap://tv/getExternalInputList.
type ExternalInput struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Port      int    `json:"port"`
	AppID     string `json:"appId"`
	Icon      string `json:"icon"`
	Connected bool   `json:"connected"`
	Favorite  bool   `json:"favorite"`
}

// InputIconPreset represents a valid LG webOS HDMI input icon and default label.
// Setting an HDMI port's icon to "pc" enables 4:4:4 chroma subsampling and
// low-latency PC Mode on LG OLED C2 TVs.
type InputIconPreset struct {
	ID           string
	DisplayName  string
	DefaultLabel string
}

// InputIconPresets lists the supported LG OLED C2 HDMI input icon presets.
var InputIconPresets = []InputIconPreset{
	{ID: "pc", DisplayName: "PC (4:4:4)", DefaultLabel: "PC"},
	{ID: "gameconsole", DisplayName: "Game Console", DefaultLabel: "Game Console"},
	{ID: "HDMI_1", DisplayName: "HDMI 1", DefaultLabel: "HDMI 1"},
	{ID: "HDMI_2", DisplayName: "HDMI 2", DefaultLabel: "HDMI 2"},
	{ID: "HDMI_3", DisplayName: "HDMI 3", DefaultLabel: "HDMI 3"},
	{ID: "HDMI_4", DisplayName: "HDMI 4", DefaultLabel: "HDMI 4"},
	{ID: "settopbox", DisplayName: "Set-Top Box", DefaultLabel: "Set-Top Box"},
	{ID: "bluray", DisplayName: "Blu-ray Player", DefaultLabel: "Blu-ray Player"},
	{ID: "hometheater", DisplayName: "Home Theater", DefaultLabel: "Home Theater"},
	{ID: "streamingbox", DisplayName: "Streaming Box", DefaultLabel: "Streaming Box"},
	{ID: "dvd", DisplayName: "DVD Player", DefaultLabel: "DVD Player"},
	{ID: "satellite", DisplayName: "Satellite", DefaultLabel: "Satellite"},
	{ID: "camera", DisplayName: "Camera", DefaultLabel: "Camera"},
	{ID: "mobile", DisplayName: "Mobile Device", DefaultLabel: "Mobile Device"},
}

// HDMIInputSettings represents per-HDMI input settings on LG OLED C2 (webOS 22).
type HDMIInputSettings struct {
	Port                int
	UHDDeepColor        bool // uhdDeepColorHDMI{N} (HDMI Deep Color / 4K HDR)
	HDMIPCMode          bool // hdmiPcMode_hdmi{N} (HDMI PC Mode)
	GameOptimizer       bool // gameMode_hdmi{N} (Game Optimizer)
	InstantGameResponse bool // gameOptimizationHDMI{N} (VRR / G-Sync / ALLM)
	FreeSyncOLED        bool // freesyncOLEDHDMI{N} (AMD FreeSync Premium)
}

// InputID returns the LG webOS input ID (e.g. "HDMI_1") for a 1-based HDMI port.
func InputID(port int) (string, error) {
	if port < 1 || port > 4 {
		return "", fmt.Errorf("invalid HDMI port %d (must be 1..4)", port)
	}
	return fmt.Sprintf("HDMI_%d", port), nil
}

// IconName extracts the base icon identifier (e.g. "streamingbox" or "pc")
// from either a bare filename ("pc.png") or a full TV resource URL
// ("https://192.168.1.10:3001/resources/.../streamingbox.png").
func IconName(rawIcon string) string {
	s := strings.TrimSpace(rawIcon)
	if idx := strings.LastIndex(s, "/"); idx >= 0 {
		s = s[idx+1:]
	}
	if idx := strings.Index(s, "?"); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSuffix(s, ".png")
}

// GetExternalInputs queries ssap://tv/getExternalInputList.
func (c *Client) GetExternalInputs(ctx context.Context) ([]ExternalInput, error) {
	raw, err := c.Request(ctx, "tv/getExternalInputList", nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Devices []ExternalInput `json:"devices"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode external input list: %w", err)
	}
	return resp.Devices, nil
}

// GetActiveInput returns the currently active HDMI input ID (e.g. "HDMI_1")
// or the foreground app ID if a non-HDMI app is active.
func (c *Client) GetActiveInput(ctx context.Context) (string, error) {
	raw, err := c.Request(ctx, "com.webos.applicationManager/getForegroundAppInfo", nil)
	if err != nil {
		return "", err
	}
	var resp struct {
		AppID string `json:"appId"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", fmt.Errorf("decode foreground app: %w", err)
	}
	switch strings.ToLower(resp.AppID) {
	case "com.webos.app.hdmi1":
		return "HDMI_1", nil
	case "com.webos.app.hdmi2":
		return "HDMI_2", nil
	case "com.webos.app.hdmi3":
		return "HDMI_3", nil
	case "com.webos.app.hdmi4":
		return "HDMI_4", nil
	default:
		return resp.AppID, nil
	}
}

// SwitchInput switches the TV to the specified input ID (e.g. "HDMI_1").
func (c *Client) SwitchInput(ctx context.Context, inputID string) error {
	_, err := c.Request(ctx, "tv/switchInput", map[string]any{
		"inputId": inputID,
	})
	return err
}

// SetDeviceInfo changes an HDMI input's icon and custom label.
// Setting icon to "pc" switches the HDMI input into PC Mode (4:4:4 chroma).
// If direct SSAP access is denied (401), it automatically falls back to the
// Luna alert bridge.
func (c *Client) SetDeviceInfo(ctx context.Context, inputID, icon, label string) error {
	iconFile := icon
	if iconFile != "" && !strings.HasSuffix(strings.ToLower(iconFile), ".png") {
		iconFile += ".png"
	}
	params := map[string]any{
		"id":    inputID,
		"icon":  iconFile,
		"label": label,
	}

	_, err := c.Request(ctx, "com.webos.service.eim/setDeviceInfo", params)
	if err != nil && IsPermissionError(err) {
		return c.LunaRequest(ctx, "com.webos.service.eim/setDeviceInfo", params)
	}
	return err
}

// GetHDMIInputSettings reads the per-HDMI input settings for port 1..4
// from the "other" system settings category.
func (c *Client) GetHDMIInputSettings(ctx context.Context, port int) (HDMIInputSettings, error) {
	if port < 1 || port > 4 {
		return HDMIInputSettings{}, fmt.Errorf("invalid HDMI port %d (must be 1..4)", port)
	}

	keys := hdmiSettingKeys(port)
	vals, _, err := c.probeSystemSettingsCategory(ctx, "other", []string{
		keys.uhdDeepColor,
		keys.hdmiPCMode,
		keys.gameMode,
		keys.gameOptimization,
		keys.freesyncOLED,
	})
	if err != nil {
		return HDMIInputSettings{}, err
	}

	return HDMIInputSettings{
		Port:                port,
		UHDDeepColor:        isSettingOn(vals[keys.uhdDeepColor]),
		HDMIPCMode:          isSettingOn(vals[keys.hdmiPCMode]),
		GameOptimizer:       isSettingOn(vals[keys.gameMode]),
		InstantGameResponse: isSettingOn(vals[keys.gameOptimization]),
		FreeSyncOLED:        isSettingOn(vals[keys.freesyncOLED]),
	}, nil
}

// SetHDMIInputSettings updates the per-HDMI input settings for settings.Port (1..4).
// On LG OLED C2 (webOS 22+), only uhdDeepColorHDMI{N} is exposed on the public
// SSAP settings API; AMD FreeSync Premium, Game Optimizer, VRR/Instant Game
// Response, and HDMI PC Mode are private Luna settings and are written through
// the Luna alert bridge using the exact C2 schema (including nested gameMode
// and hdmiPcMode maps, plus both per-port and active freesync/gameOptimization
// keys).
func (c *Client) SetHDMIInputSettings(ctx context.Context, s HDMIInputSettings) error {
	if s.Port < 1 || s.Port > 4 {
		return fmt.Errorf("invalid HDMI port %d (must be 1..4)", s.Port)
	}

	// LG OLED C2 requires HDMI Deep Color (4K) and Game Optimizer for AMD FreeSync Premium.
	if s.FreeSyncOLED {
		s.UHDDeepColor = true
		s.GameOptimizer = true
	}

	keys := hdmiSettingKeys(s.Port)
	portKey := fmt.Sprintf("hdmi%d", s.Port)

	// Publicly writable (with automatic Luna fallback if 401/-1000).
	if err := c.setSystemSettingsCategory(ctx, "other", map[string]any{
		keys.uhdDeepColor: onOff(s.UHDDeepColor),
	}); err != nil {
		return err
	}

	// Private C2 Luna settings in category "other".
	lunaPayload := map[string]any{
		"category": "other",
		"settings": map[string]any{
			"gameMode":            map[string]any{portKey: onOff(s.GameOptimizer)},
			"hdmiPcMode":          map[string]any{portKey: s.HDMIPCMode},
			keys.gameOptimization: onOff(s.InstantGameResponse),
			"gameOptimization":    onOff(s.InstantGameResponse),
			keys.freesyncOLED:     onOff(s.FreeSyncOLED),
			"freesync":            onOff(s.FreeSyncOLED),
		},
	}
	return c.LunaRequest(ctx, "com.webos.settingsservice/setSystemSettings", lunaPayload)
}

// ApplyPCGamingPreset configures the selected HDMI port for optimal LG OLED C2
// PC monitor / gaming usage (PC icon, UHD Deep Color, PC Mode, Game Optimizer,
// Instant Game Response / VRR).
func (c *Client) ApplyPCGamingPreset(ctx context.Context, port int) error {
	inputID, err := InputID(port)
	if err != nil {
		return err
	}
	if err := c.SetDeviceInfo(ctx, inputID, "pc", "PC"); err != nil {
		return fmt.Errorf("set PC icon/label: %w", err)
	}
	return c.SetHDMIInputSettings(ctx, HDMIInputSettings{
		Port:                port,
		UHDDeepColor:        true,
		HDMIPCMode:          true,
		GameOptimizer:       true,
		InstantGameResponse: true,
		FreeSyncOLED:        false,
	})
}

type hdmiKeys struct {
	uhdDeepColor     string
	hdmiPCMode       string
	gameMode         string
	gameOptimization string
	freesyncOLED     string
}

func hdmiSettingKeys(port int) hdmiKeys {
	return hdmiKeys{
		uhdDeepColor:     fmt.Sprintf("uhdDeepColorHDMI%d", port),
		hdmiPCMode:       fmt.Sprintf("hdmiPcMode_hdmi%d", port),
		gameMode:         fmt.Sprintf("gameMode_hdmi%d", port),
		gameOptimization: fmt.Sprintf("gameOptimizationHDMI%d", port),
		freesyncOLED:     fmt.Sprintf("freesyncOLEDHDMI%d", port),
	}
}

func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

func isSettingOn(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case string:
		s := strings.ToLower(strings.TrimSpace(val))
		return s == "on" || s == "true" || s == "4k" || s == "high"
	default:
		return false
	}
}
