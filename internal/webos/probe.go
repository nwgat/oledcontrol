package webos

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// ProbedSetting represents a single read-only setting value probed from the TV.
type ProbedSetting struct {
	Category  string
	Key       string
	Value     string
	Supported bool
}

// ProbeResult contains a complete read-only snapshot of an LG OLED TV's
// HDMI inputs and picture settings.
type ProbeResult struct {
	ExternalInputs []ExternalInput
	ActiveInput    string
	HDMISettings   map[int]HDMIInputSettings
	Picture        PictureSettings
	Entries        []ProbedSetting
	Unsupported    []string
}

// ProbeAllSettings performs a strictly read-only probe of external inputs,
// active input, per-HDMI (1..4) settings, and all picture/aspect/AI settings.
// Disallowed keys (such as webOS error -1000) are gracefully skipped and
// recorded in ProbeResult.Unsupported instead of aborting the probe.
func (c *Client) ProbeAllSettings(ctx context.Context) (ProbeResult, error) {
	res := ProbeResult{
		HDMISettings: make(map[int]HDMIInputSettings, 4),
		Picture:      DefaultPictureSettings(),
	}

	if inputs, err := c.GetExternalInputs(ctx); err == nil {
		res.ExternalInputs = inputs
	}
	if active, err := c.GetActiveInput(ctx); err == nil {
		res.ActiveInput = active
	}

	// Probe all 4 HDMI ports (other category).
	allHDMIKeys := make([]string, 0, 20)
	for port := 1; port <= 4; port++ {
		k := hdmiSettingKeys(port)
		allHDMIKeys = append(allHDMIKeys,
			k.uhdDeepColor,
			k.hdmiPCMode,
			k.gameMode,
			k.gameOptimization,
			k.freesyncOLED,
		)
	}
	otherVals, otherDisallowed, _ := c.probeSystemSettingsCategory(ctx, "other", allHDMIKeys)
	for port := 1; port <= 4; port++ {
		k := hdmiSettingKeys(port)
		res.HDMISettings[port] = HDMIInputSettings{
			Port:                port,
			UHDDeepColor:        isSettingOn(otherVals[k.uhdDeepColor]),
			HDMIPCMode:          isSettingOn(otherVals[k.hdmiPCMode]),
			GameOptimizer:       isSettingOn(otherVals[k.gameMode]),
			InstantGameResponse: isSettingOn(otherVals[k.gameOptimization]),
			FreeSyncOLED:        isSettingOn(otherVals[k.freesyncOLED]),
		}
	}
	res.appendEntries("other", allHDMIKeys, otherVals, otherDisallowed)

	// Probe picture, aspectRatio, and aiPicture categories.
	picVals, picDisallowed, err := c.probeSystemSettingsCategory(ctx, "picture", pictureCategoryKeys)
	if err == nil {
		applyPictureMap(&res.Picture, picVals)
	}
	res.appendEntries("picture", pictureCategoryKeys, picVals, picDisallowed)

	arKeys := []string{"arcPerApp", "justScan"}
	arVals, arDisallowed, arErr := c.probeSystemSettingsCategory(ctx, "aspectRatio", arKeys)
	if arErr == nil {
		res.Picture.AspectRatio = stringSetting(arVals, "arcPerApp", res.Picture.AspectRatio)
		res.Picture.JustScan = stringSetting(arVals, "justScan", res.Picture.JustScan)
	}
	res.appendEntries("aspectRatio", arKeys, arVals, arDisallowed)

	aiKeys := []string{"ai_Picture", "ai_Brightness", "ai_Genre"}
	aiVals, aiDisallowed, aiErr := c.probeSystemSettingsCategory(ctx, "aiPicture", aiKeys)
	if aiErr == nil {
		if v, ok := aiVals["ai_Picture"]; ok {
			res.Picture.AIPicture = isSettingOn(v)
		}
		if v, ok := aiVals["ai_Brightness"]; ok {
			res.Picture.AIBrightness = isSettingOn(v)
		}
		if v, ok := aiVals["ai_Genre"]; ok {
			res.Picture.AIGenre = isSettingOn(v)
		}
	}
	res.appendEntries("aiPicture", aiKeys, aiVals, aiDisallowed)

	sort.Strings(res.Unsupported)
	return res, nil
}

func (r *ProbeResult) appendEntries(category string, keys []string, values map[string]any, disallowed []string) {
	disallowedSet := make(map[string]struct{}, len(disallowed))
	for _, k := range disallowed {
		disallowedSet[k] = struct{}{}
		r.Unsupported = append(r.Unsupported, category+"."+k)
	}
	for _, k := range keys {
		if _, bad := disallowedSet[k]; bad {
			r.Entries = append(r.Entries, ProbedSetting{
				Category:  category,
				Key:       k,
				Value:     "(not allowed by TV)",
				Supported: false,
			})
			continue
		}
		val, ok := values[k]
		if !ok {
			continue
		}
		r.Entries = append(r.Entries, ProbedSetting{
			Category:  category,
			Key:       k,
			Value:     fmt.Sprintf("%v", val),
			Supported: true,
		})
	}
}

// probeSystemSettingsCategory reads keys from a webOS settings category without
// failing the whole call when one or more keys are rejected with error -1000
// ("Some keys are not allowed for the request. ( keyName )").
func (c *Client) probeSystemSettingsCategory(ctx context.Context, category string, keys []string) (map[string]any, []string, error) {
	remaining := append([]string(nil), keys...)
	var disallowed []string

	// Fast path: batch request, stripping any disallowed keys reported by webOS.
	for attempt := 0; attempt < len(keys) && len(remaining) > 0; attempt++ {
		vals, err := c.getSystemSettingsCategory(ctx, category, remaining)
		if err == nil {
			return vals, disallowed, nil
		}

		badKeys := parseDisallowedKeys(err)
		if len(badKeys) == 0 {
			break
		}
		badSet := make(map[string]struct{}, len(badKeys))
		for _, bk := range badKeys {
			badSet[bk] = struct{}{}
		}

		next := make([]string, 0, len(remaining))
		removedAny := false
		for _, k := range remaining {
			if _, isBad := badSet[k]; isBad {
				disallowed = append(disallowed, k)
				removedAny = true
				continue
			}
			next = append(next, k)
		}
		if !removedAny {
			break
		}
		remaining = next
	}

	if len(remaining) == 0 {
		return map[string]any{}, disallowed, nil
	}

	// Fallback: probe remaining keys individually so one bad key never blocks others.
	combined := make(map[string]any, len(remaining))
	var lastErr error
	for _, k := range remaining {
		vals, err := c.getSystemSettingsCategory(ctx, category, []string{k})
		if err != nil {
			disallowed = append(disallowed, k)
			lastErr = err
			continue
		}
		for rk, rv := range vals {
			combined[rk] = rv
		}
	}
	if len(combined) == 0 && lastErr != nil {
		return combined, disallowed, lastErr
	}
	return combined, disallowed, nil
}

// parseDisallowedKeys extracts key names from LG webOS error -1000 messages like:
// "webos error -1000: Some keys are not allowed for the request. ( whiteBalanceColorTemperature )"
func parseDisallowedKeys(err error) []string {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if !strings.Contains(strings.ToLower(msg), "not allowed") {
		return nil
	}
	start := strings.LastIndex(msg, "(")
	end := strings.LastIndex(msg, ")")
	if start == -1 || end <= start+1 {
		return nil
	}
	inside := msg[start+1 : end]
	parts := strings.Split(inside, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
