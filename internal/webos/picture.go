package webos

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// EnumOption represents a display label and webOS API value for a setting.
type EnumOption struct {
	Value string
	Label string
}

// LG OLED C2 (webOS 22) Picture Mode & Advanced Picture Option enums.
var (
	PictureModeOptions = []EnumOption{
		{Value: "game", Label: "Game Optimizer (SDR)"},
		{Value: "filmMaker", Label: "Filmmaker Mode (SDR)"},
		{Value: "cinema", Label: "Cinema (SDR)"},
		{Value: "expert1", Label: "ISF Expert Bright (SDR)"},
		{Value: "expert2", Label: "ISF Expert Dark (SDR)"},
		{Value: "normal", Label: "Standard (SDR)"},
		{Value: "vivid", Label: "Vivid (SDR)"},
		{Value: "eco", Label: "APS / Eco (SDR)"},
		{Value: "sports", Label: "Sports (SDR)"},
		{Value: "personalized", Label: "Personalized (SDR)"},
		{Value: "creator", Label: "Creator (SDR)"},
		{Value: "photo", Label: "Photo (SDR)"},
		{Value: "hdrGame", Label: "Game Optimizer (HDR)"},
		{Value: "hdrFilmMaker", Label: "Filmmaker Mode (HDR)"},
		{Value: "hdrCinema", Label: "Cinema (HDR)"},
		{Value: "hdrCinemaBright", Label: "Cinema Home (HDR)"},
		{Value: "hdrStandard", Label: "Standard (HDR)"},
		{Value: "hdrVivid", Label: "Vivid (HDR)"},
		{Value: "hdrEco", Label: "APS / Eco (HDR)"},
		{Value: "hdrExternal", Label: "External (HDR)"},
		{Value: "hdrPersonalized", Label: "Personalized (HDR)"},
		{Value: "hdrCreator", Label: "Creator (HDR)"},
		{Value: "dolbyHdrGame", Label: "Game Optimizer (Dolby Vision)"},
		{Value: "dolbyHdrCinema", Label: "Cinema (Dolby Vision)"},
		{Value: "dolbyHdrCinemaBright", Label: "Cinema Home (Dolby Vision)"},
		{Value: "dolbyHdrDarkAmazon", Label: "Cinema Dark / Precision (DV)"},
		{Value: "dolbyHdrStandard", Label: "Standard (Dolby Vision)"},
		{Value: "dolbyHdrVivid", Label: "Vivid (Dolby Vision)"},
		{Value: "dolbyHdrPersonalized", Label: "Personalized (Dolby Vision)"},
		{Value: "dolbyHdrCreator", Label: "Creator (Dolby Vision)"},
	}

	OffLowMedHighOptions = []EnumOption{
		{Value: "off", Label: "Off"},
		{Value: "low", Label: "Low"},
		{Value: "medium", Label: "Medium"},
		{Value: "high", Label: "High"},
	}

	NoiseReductionOptions = []EnumOption{
		{Value: "off", Label: "Off"},
		{Value: "low", Label: "Low"},
		{Value: "medium", Label: "Medium"},
		{Value: "high", Label: "High"},
		{Value: "auto", Label: "Auto"},
	}

	HDRToneMappingOptions = []EnumOption{
		{Value: "off", Label: "Off"},
		{Value: "on", Label: "On"},
		{Value: "HGIG", Label: "HGiG"},
	}

	GammaOptions = []EnumOption{
		{Value: "low", Label: "1.9 (Low)"},
		{Value: "medium", Label: "2.2 (Medium)"},
		{Value: "high1", Label: "2.4 (High 1)"},
		{Value: "high2", Label: "BT.1886 (High 2)"},
	}

	BlackLevelOptions = []EnumOption{
		{Value: "auto", Label: "Auto"},
		{Value: "limited", Label: "Limited"},
		{Value: "full", Label: "Full"},
		{Value: "low", Label: "Low"},
		{Value: "medium", Label: "Medium"},
		{Value: "high", Label: "High"},
	}

	EnergySavingOptions = []EnumOption{
		{Value: "off", Label: "Off"},
		{Value: "auto", Label: "Auto"},
		{Value: "min", Label: "Minimum"},
		{Value: "med", Label: "Medium"},
		{Value: "max", Label: "Maximum"},
		{Value: "screen_off", Label: "Screen Off"},
	}

	ColorGamutOptions = []EnumOption{
		{Value: "auto", Label: "Auto Detect"},
		{Value: "native", Label: "Native"},
		{Value: "extended", Label: "Extended"},
		{Value: "wide", Label: "Wide"},
		{Value: "srgb", Label: "sRGB"},
	}

	WhiteBalancePresetOptions = []EnumOption{
		{Value: "cool", Label: "Cool"},
		{Value: "medium", Label: "Medium"},
		{Value: "warm1", Label: "Warm 1"},
		{Value: "warm2", Label: "Warm 2"},
		{Value: "warm3", Label: "Warm 3"},
	}

	TruMotionModeOptions = []EnumOption{
		{Value: "off", Label: "Off"},
		{Value: "cinemaClear", Label: "Cinematic Movement"},
		{Value: "natural", Label: "Natural"},
		{Value: "smooth", Label: "Smooth Movement"},
		{Value: "clear", Label: "Clear"},
		{Value: "clearPlus", Label: "Clear Plus"},
		{Value: "user", Label: "User Selection"},
	}

	AspectRatioOptions = []EnumOption{
		{Value: "original", Label: "Original"},
		{Value: "16x9", Label: "16:9"},
		{Value: "just_scan", Label: "Just Scan"},
		{Value: "4x3", Label: "4:3"},
		{Value: "21x9", Label: "21:9"},
		{Value: "32x9", Label: "32:9"},
		{Value: "full_wide", Label: "Full Wide"},
		{Value: "zoom", Label: "Zoom"},
		{Value: "cinema_zoom", Label: "Cinema Zoom"},
	}

	JustScanOptions = []EnumOption{
		{Value: "auto", Label: "Auto"},
		{Value: "on", Label: "On"},
		{Value: "off", Label: "Off"},
	}
)

// PictureSettings holds all LG OLED C2 Picture Mode and Advanced Picture Options.
type PictureSettings struct {
	// Picture Mode
	PictureMode string

	// Brightness
	Backlight             int    // OLED Pixel Brightness (0..100)
	Contrast              int    // Adjust Contrast (0..100)
	Brightness            int    // Screen Brightness / Black Level (0..100)
	DynamicContrast       string // off, low, medium, high
	HDRDynamicToneMapping string // off, on, HGIG
	PeakBrightness        string // off, low, medium, high
	Gamma                 string // low, medium, high1, high2
	BlackLevel            string // auto, limited, full, low, medium, high
	MotionEyeCare         bool   // off, on
	EnergySaving          string // off, auto, min, med, max, screen_off

	// Color
	Color                        int    // Color Depth (0..100)
	Tint                         int    // Tint (-50..50)
	ColorGamut                   string // auto, native, extended, wide, srgb
	DynamicColor                 string // off, low, medium, high
	ColorTemperature             int    // White Balance Color Temp (-50..50)
	WhiteBalanceColorTemperature string // cool, medium, warm1, warm2, warm3
	EyeComfortMode               bool   // Reduce Blue Light (off, on)

	// Clarity & Motion
	Sharpness            int    // Adjust Sharpness (0..50)
	SuperResolution      string // off, low, medium, high
	NoiseReduction       string // off, low, medium, high, auto
	MPEGNoiseReduction   string // off, low, medium, high, auto
	SmoothGradation      string // off, low, medium, high
	RealCinema           bool   // Cinema Screen (off, on)
	TruMotionMode        string // off, cinemaClear, natural, smooth, clear, clearPlus, user
	TruMotionJudder      int    // De-Judder (0..10)
	TruMotionBlur        int    // De-Blur (0..10)
	MotionProOLED        string // OLED Motion Pro (off, low, medium, high)
	DolbyPrecisionDetail bool   // Dolby Vision Precision Detail (off, on)

	// Aspect Ratio & AI Picture
	AspectRatio  string // arcPerApp
	JustScan     string // auto, on, off
	AIPicture    bool   // ai_Picture
	AIBrightness bool   // ai_Brightness
	AIGenre      bool   // ai_Genre
}

// DefaultPictureSettings returns sensible OLED C2 defaults before loading from TV.
func DefaultPictureSettings() PictureSettings {
	return PictureSettings{
		PictureMode:                  "game",
		Backlight:                    80,
		Contrast:                     85,
		Brightness:                   50,
		DynamicContrast:              "off",
		HDRDynamicToneMapping:        "HGIG",
		PeakBrightness:               "off",
		Gamma:                        "medium",
		BlackLevel:                   "auto",
		MotionEyeCare:                false,
		EnergySaving:                 "off",
		Color:                        50,
		Tint:                         0,
		ColorGamut:                   "auto",
		DynamicColor:                 "off",
		ColorTemperature:             0,
		WhiteBalanceColorTemperature: "warm2",
		EyeComfortMode:               false,
		Sharpness:                    0,
		SuperResolution:              "off",
		NoiseReduction:               "off",
		MPEGNoiseReduction:           "off",
		SmoothGradation:              "off",
		RealCinema:                   true,
		TruMotionMode:                "off",
		TruMotionJudder:              0,
		TruMotionBlur:                0,
		MotionProOLED:                "off",
		DolbyPrecisionDetail:         false,
		AspectRatio:                  "original",
		JustScan:                     "auto",
		AIPicture:                    false,
		AIBrightness:                 false,
		AIGenre:                      false,
	}
}

var pictureCategoryKeys = []string{
	"pictureMode",
	"backlight",
	"contrast",
	"brightness",
	"dynamicContrast",
	"hdrDynamicToneMapping",
	"peakBrightness",
	"gamma",
	"blackLevel",
	"motionEyeCare",
	"energySaving",
	"color",
	"tint",
	"colorGamut",
	"dynamicColor",
	"colorTemperature",
	"whiteBalanceColorTemperature",
	"eyeComfortMode",
	"sharpness",
	"superResolution",
	"noiseReduction",
	"mpegNoiseReduction",
	"smoothGradation",
	"realCinema",
	"truMotionMode",
	"truMotionJudder",
	"truMotionBlur",
	"motionProOLED",
	"dolbyPrecisionDetail",
}

// GetPictureSettings reads all picture, aspectRatio, and aiPicture settings
// from the TV. Disallowed keys (webOS error -1000) are skipped automatically
// and missing keys retain defaults.
func (c *Client) GetPictureSettings(ctx context.Context) (PictureSettings, error) {
	ps := DefaultPictureSettings()

	picMap, _, err := c.probeSystemSettingsCategory(ctx, "picture", pictureCategoryKeys)
	if err != nil {
		return ps, err
	}
	applyPictureMap(&ps, picMap)

	// Best-effort reads for aspectRatio and aiPicture categories.
	if arMap, _, err := c.probeSystemSettingsCategory(ctx, "aspectRatio", []string{"arcPerApp", "justScan"}); err == nil {
		ps.AspectRatio = stringSetting(arMap, "arcPerApp", ps.AspectRatio)
		ps.JustScan = stringSetting(arMap, "justScan", ps.JustScan)
	}
	if aiMap, _, err := c.probeSystemSettingsCategory(ctx, "aiPicture", []string{"ai_Picture", "ai_Brightness", "ai_Genre"}); err == nil {
		if v, ok := aiMap["ai_Picture"]; ok {
			ps.AIPicture = isSettingOn(v)
		}
		if v, ok := aiMap["ai_Brightness"]; ok {
			ps.AIBrightness = isSettingOn(v)
		}
		if v, ok := aiMap["ai_Genre"]; ok {
			ps.AIGenre = isSettingOn(v)
		}
	}

	return ps, nil
}

func applyPictureMap(ps *PictureSettings, picMap map[string]any) {
	ps.PictureMode = stringSetting(picMap, "pictureMode", ps.PictureMode)
	ps.Backlight = intSetting(picMap, "backlight", ps.Backlight)
	ps.Contrast = intSetting(picMap, "contrast", ps.Contrast)
	ps.Brightness = intSetting(picMap, "brightness", ps.Brightness)
	ps.DynamicContrast = stringSetting(picMap, "dynamicContrast", ps.DynamicContrast)
	ps.HDRDynamicToneMapping = stringSetting(picMap, "hdrDynamicToneMapping", ps.HDRDynamicToneMapping)
	ps.PeakBrightness = stringSetting(picMap, "peakBrightness", ps.PeakBrightness)
	ps.Gamma = stringSetting(picMap, "gamma", ps.Gamma)
	ps.BlackLevel = stringSetting(picMap, "blackLevel", ps.BlackLevel)
	if v, ok := picMap["motionEyeCare"]; ok {
		ps.MotionEyeCare = isSettingOn(v)
	}
	ps.EnergySaving = stringSetting(picMap, "energySaving", ps.EnergySaving)

	ps.Color = intSetting(picMap, "color", ps.Color)
	ps.Tint = intSetting(picMap, "tint", ps.Tint)
	ps.ColorGamut = stringSetting(picMap, "colorGamut", ps.ColorGamut)
	ps.DynamicColor = stringSetting(picMap, "dynamicColor", ps.DynamicColor)
	ps.ColorTemperature = intSetting(picMap, "colorTemperature", ps.ColorTemperature)
	ps.WhiteBalanceColorTemperature = stringSetting(picMap, "whiteBalanceColorTemperature", ps.WhiteBalanceColorTemperature)
	if v, ok := picMap["eyeComfortMode"]; ok {
		ps.EyeComfortMode = isSettingOn(v)
	}

	ps.Sharpness = intSetting(picMap, "sharpness", ps.Sharpness)
	ps.SuperResolution = stringSetting(picMap, "superResolution", ps.SuperResolution)
	ps.NoiseReduction = stringSetting(picMap, "noiseReduction", ps.NoiseReduction)
	ps.MPEGNoiseReduction = stringSetting(picMap, "mpegNoiseReduction", ps.MPEGNoiseReduction)
	ps.SmoothGradation = stringSetting(picMap, "smoothGradation", ps.SmoothGradation)
	if v, ok := picMap["realCinema"]; ok {
		ps.RealCinema = isSettingOn(v)
	}
	ps.TruMotionMode = stringSetting(picMap, "truMotionMode", ps.TruMotionMode)
	ps.TruMotionJudder = intSetting(picMap, "truMotionJudder", ps.TruMotionJudder)
	ps.TruMotionBlur = intSetting(picMap, "truMotionBlur", ps.TruMotionBlur)
	ps.MotionProOLED = stringSetting(picMap, "motionProOLED", ps.MotionProOLED)
	if v, ok := picMap["dolbyPrecisionDetail"]; ok {
		ps.DolbyPrecisionDetail = isSettingOn(v)
	}
}

// SetPictureMode sets the active picture mode (e.g. "game", "filmMaker", "hdrGame").
func (c *Client) SetPictureMode(ctx context.Context, mode string) error {
	return c.setSystemSettingsCategory(ctx, "picture", map[string]any{
		"pictureMode": mode,
	})
}

// SetBrightnessSettings applies all Brightness advanced picture options.
func (c *Client) SetBrightnessSettings(ctx context.Context, ps PictureSettings) error {
	return c.setSystemSettingsCategory(ctx, "picture", map[string]any{
		"backlight":             clampInt(ps.Backlight, 0, 100),
		"contrast":              clampInt(ps.Contrast, 0, 100),
		"brightness":            clampInt(ps.Brightness, 0, 100),
		"dynamicContrast":       ps.DynamicContrast,
		"hdrDynamicToneMapping": ps.HDRDynamicToneMapping,
		"peakBrightness":        ps.PeakBrightness,
		"gamma":                 ps.Gamma,
		"blackLevel":            ps.BlackLevel,
		"motionEyeCare":         onOff(ps.MotionEyeCare),
		"energySaving":          ps.EnergySaving,
	})
}

// SetColorSettings applies all Color & White Balance advanced picture options.
func (c *Client) SetColorSettings(ctx context.Context, ps PictureSettings) error {
	return c.setSystemSettingsCategory(ctx, "picture", map[string]any{
		"color":                        clampInt(ps.Color, 0, 100),
		"tint":                         clampInt(ps.Tint, -50, 50),
		"colorGamut":                   ps.ColorGamut,
		"dynamicColor":                 ps.DynamicColor,
		"colorTemperature":             clampInt(ps.ColorTemperature, -50, 50),
		"whiteBalanceColorTemperature": ps.WhiteBalanceColorTemperature,
		"eyeComfortMode":               onOff(ps.EyeComfortMode),
	})
}

// SetClaritySettings applies all Clarity, Noise Reduction, and TruMotion options.
func (c *Client) SetClaritySettings(ctx context.Context, ps PictureSettings) error {
	return c.setSystemSettingsCategory(ctx, "picture", map[string]any{
		"sharpness":            clampInt(ps.Sharpness, 0, 50),
		"superResolution":      ps.SuperResolution,
		"noiseReduction":       ps.NoiseReduction,
		"mpegNoiseReduction":   ps.MPEGNoiseReduction,
		"smoothGradation":      ps.SmoothGradation,
		"realCinema":           onOff(ps.RealCinema),
		"truMotionMode":        ps.TruMotionMode,
		"truMotionJudder":      clampInt(ps.TruMotionJudder, 0, 10),
		"truMotionBlur":        clampInt(ps.TruMotionBlur, 0, 10),
		"motionProOLED":        ps.MotionProOLED,
		"dolbyPrecisionDetail": onOff(ps.DolbyPrecisionDetail),
	})
}

// SetAspectAndAISettings applies Aspect Ratio, Just Scan, and AI Picture options.
func (c *Client) SetAspectAndAISettings(ctx context.Context, ps PictureSettings) error {
	if err := c.setSystemSettingsCategory(ctx, "aspectRatio", map[string]any{
		"arcPerApp": ps.AspectRatio,
		"justScan":  ps.JustScan,
	}); err != nil {
		return err
	}
	return c.setSystemSettingsCategory(ctx, "aiPicture", map[string]any{
		"ai_Picture":    onOff(ps.AIPicture),
		"ai_Brightness": onOff(ps.AIBrightness),
		"ai_Genre":      onOff(ps.AIGenre),
	})
}

// SetAllPictureSettings applies Picture Mode, Brightness, Color, Clarity,
// Aspect Ratio, and AI Picture settings in sequence.
func (c *Client) SetAllPictureSettings(ctx context.Context, ps PictureSettings) error {
	if err := c.SetPictureMode(ctx, ps.PictureMode); err != nil {
		return fmt.Errorf("picture mode: %w", err)
	}
	if err := c.SetBrightnessSettings(ctx, ps); err != nil {
		return fmt.Errorf("brightness settings: %w", err)
	}
	if err := c.SetColorSettings(ctx, ps); err != nil {
		return fmt.Errorf("color settings: %w", err)
	}
	if err := c.SetClaritySettings(ctx, ps); err != nil {
		return fmt.Errorf("clarity settings: %w", err)
	}
	if err := c.SetAspectAndAISettings(ctx, ps); err != nil {
		return fmt.Errorf("aspect/AI settings: %w", err)
	}
	return nil
}

// SetPictureSettingsForMode writes Brightness, Color, and Clarity/Motion
// settings directly to a specific picture mode (e.g. "cinema", "filmMaker",
// "hdrGame", "dolbyHdrCinema") on tvInput (e.g. "hdmi1", "hdmi1_pc", "default")
// via the Luna settings service dimension syntax:
//
//	category: "picture$<tvInput>.<mode>.2d.x"
func (c *Client) SetPictureSettingsForMode(ctx context.Context, mode, tvInput string, ps PictureSettings) error {
	mode = strings.TrimSpace(mode)
	if mode == "" {
		return fmt.Errorf("picture mode is required")
	}
	tvInput = strings.TrimSpace(tvInput)
	if tvInput == "" {
		tvInput = "default"
	}

	category := fmt.Sprintf("picture$%s.%s.2d.x", tvInput, mode)
	settings := map[string]any{
		// Brightness
		"backlight":             clampInt(ps.Backlight, 0, 100),
		"contrast":              clampInt(ps.Contrast, 0, 100),
		"brightness":            clampInt(ps.Brightness, 0, 100),
		"dynamicContrast":       ps.DynamicContrast,
		"hdrDynamicToneMapping": ps.HDRDynamicToneMapping,
		"peakBrightness":        ps.PeakBrightness,
		"gamma":                 ps.Gamma,
		"blackLevel":            ps.BlackLevel,
		"motionEyeCare":         onOff(ps.MotionEyeCare),
		"energySaving":          ps.EnergySaving,
		// Color
		"color":                        clampInt(ps.Color, 0, 100),
		"tint":                         clampInt(ps.Tint, -50, 50),
		"colorGamut":                   ps.ColorGamut,
		"dynamicColor":                 ps.DynamicColor,
		"colorTemperature":             clampInt(ps.ColorTemperature, -50, 50),
		"whiteBalanceColorTemperature": ps.WhiteBalanceColorTemperature,
		"eyeComfortMode":               onOff(ps.EyeComfortMode),
		// Clarity & Motion
		"sharpness":            clampInt(ps.Sharpness, 0, 50),
		"superResolution":      ps.SuperResolution,
		"noiseReduction":       ps.NoiseReduction,
		"mpegNoiseReduction":   ps.MPEGNoiseReduction,
		"smoothGradation":      ps.SmoothGradation,
		"realCinema":           onOff(ps.RealCinema),
		"truMotionMode":        ps.TruMotionMode,
		"truMotionJudder":      clampInt(ps.TruMotionJudder, 0, 10),
		"truMotionBlur":        clampInt(ps.TruMotionBlur, 0, 10),
		"motionProOLED":        ps.MotionProOLED,
		"dolbyPrecisionDetail": onOff(ps.DolbyPrecisionDetail),
	}

	return c.LunaRequest(ctx, "com.webos.settingsservice/setSystemSettings", map[string]any{
		"category": category,
		"settings": settings,
	})
}

func (c *Client) getSystemSettingsCategory(ctx context.Context, category string, keys []string) (map[string]any, error) {
	raw, err := c.Request(ctx, "settings/getSystemSettings", map[string]any{
		"category": category,
		"keys":     keys,
	})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Settings map[string]any `json:"settings"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode %s settings: %w", category, err)
	}
	if resp.Settings == nil {
		return map[string]any{}, nil
	}
	return resp.Settings, nil
}

func (c *Client) setSystemSettingsCategory(ctx context.Context, category string, settings map[string]any) error {
	payload := map[string]any{
		"category": category,
		"settings": settings,
	}
	_, err := c.Request(ctx, "settings/setSystemSettings", payload)
	if err != nil && IsPermissionError(err) {
		return c.LunaRequest(ctx, "com.webos.settingsservice/setSystemSettings", payload)
	}
	return err
}

func stringSetting(m map[string]any, key, fallback string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return fallback
	}
	if s := FormatSettingValue(v); s != "" {
		return s
	}
	return fallback
}

// FormatSettingValue formats a raw webOS setting value for display or matching.
// For map-valued settings like blackLevel ({"ntsc":"auto","pal":"auto",...}),
// if all entries share a single value it returns that value directly; otherwise
// it prefers "ntsc" / "unknown" or returns a compact summary.
func FormatSettingValue(v any) string {
	switch val := v.(type) {
	case string:
		return strings.TrimSpace(val)
	case map[string]any:
		if len(val) == 0 {
			return ""
		}
		first := ""
		allSame := true
		for _, mv := range val {
			ms := strings.TrimSpace(fmt.Sprintf("%v", mv))
			if first == "" {
				first = ms
			} else if ms != first {
				allSame = false
			}
		}
		if allSame && first != "" {
			return first
		}
		for _, pref := range []string{"ntsc", "unknown", "pal"} {
			if mv, ok := val[pref]; ok {
				if ms := strings.TrimSpace(fmt.Sprintf("%v", mv)); ms != "" {
					return ms
				}
			}
		}
		return first
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", val))
	}
}

func intSetting(m map[string]any, key string, fallback int) int {
	v, ok := m[key]
	if !ok || v == nil {
		return fallback
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case string:
		if parsed, err := strconv.Atoi(strings.TrimSpace(n)); err == nil {
			return parsed
		}
	}
	return fallback
}

func clampInt(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
