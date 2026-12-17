package webos

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestProbeAllSettingsSkipsDisallowedError1000Keys(t *testing.T) {
	disallowed := map[string]bool{
		"whiteBalanceColorTemperature": true,
		"dolbyPrecisionDetail":         true,
	}

	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var req struct {
				Type    string         `json:"type"`
				ID      string         `json:"id"`
				URI     string         `json:"uri"`
				Payload map[string]any `json:"payload"`
			}
			if err := json.Unmarshal(data, &req); err != nil {
				continue
			}

			if req.Type == "register" {
				_ = conn.WriteJSON(map[string]any{
					"type":    "registered",
					"id":      req.ID,
					"payload": map[string]any{"client-key": "probe-key"},
				})
				continue
			}

			switch req.URI {
			case "ssap://tv/getExternalInputList":
				_ = conn.WriteJSON(map[string]any{
					"type": "response",
					"id":   req.ID,
					"payload": map[string]any{
						"returnValue": true,
						"devices": []map[string]any{
							{"id": "HDMI_2", "label": "Xiaomi OTT", "port": 2, "icon": "streamingbox.png", "connected": true},
						},
					},
				})
			case "ssap://com.webos.applicationManager/getForegroundAppInfo":
				_ = conn.WriteJSON(map[string]any{
					"type":    "response",
					"id":      req.ID,
					"payload": map[string]any{"returnValue": true, "appId": "com.webos.app.hdmi2"},
				})
			case "ssap://settings/getSystemSettings":
				keysRaw, _ := req.Payload["keys"].([]any)
				var rejected []string
				for _, kr := range keysRaw {
					if ks, ok := kr.(string); ok && disallowed[ks] {
						rejected = append(rejected, ks)
					}
				}
				if len(rejected) > 0 {
					_ = conn.WriteJSON(map[string]any{
						"type": "response",
						"id":   req.ID,
						"payload": map[string]any{
							"returnValue": false,
							"errorCode":   -1000,
							"errorText":   "Some keys are not allowed for the request. ( " + rejected[0] + " )",
						},
					})
					continue
				}
				cat, _ := req.Payload["category"].(string)
				out := map[string]any{}
				switch cat {
				case "other":
					out["uhdDeepColorHDMI2"] = "on"
					out["gameMode_hdmi2"] = "on"
				case "picture":
					out["pictureMode"] = "cinema"
					out["backlight"] = 72
					out["contrast"] = 85
				case "aspectRatio":
					out["arcPerApp"] = "original"
					out["justScan"] = "auto"
				case "aiPicture":
					out["ai_Picture"] = "off"
				}
				_ = conn.WriteJSON(map[string]any{
					"type":    "response",
					"id":      req.ID,
					"payload": map[string]any{"returnValue": true, "settings": out},
				})
			default:
				t.Errorf("unexpected non-read-only URI during probe: %s", req.URI)
			}
		}
	}))
	defer srv.Close()

	client := NewClient()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	if _, err := client.Connect(ctx, wsURL, "probe-key", nil); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	probe, err := client.ProbeAllSettings(ctx)
	if err != nil {
		t.Fatalf("ProbeAllSettings: %v", err)
	}

	if probe.ActiveInput != "HDMI_2" {
		t.Errorf("ActiveInput = %q, want HDMI_2", probe.ActiveInput)
	}
	if !probe.HDMISettings[2].UHDDeepColor || !probe.HDMISettings[2].GameOptimizer {
		t.Errorf("unexpected HDMI 2 settings: %+v", probe.HDMISettings[2])
	}
	if probe.Picture.PictureMode != "cinema" || probe.Picture.Backlight != 72 {
		t.Errorf("unexpected Picture settings: %+v", probe.Picture)
	}
	if len(probe.Unsupported) != 2 {
		t.Errorf("expected 2 unsupported keys, got %v", probe.Unsupported)
	}
}

func TestIconNameAndFormatSettingValue(t *testing.T) {
	if got := IconName("https://192.168.1.10:3001/resources/21b42f65983c3b3a9332e7932e4ca1aebd6aa13c/streamingbox.png"); got != "streamingbox" {
		t.Errorf("IconName URL = %q, want streamingbox", got)
	}
	if got := IconName("pc.png"); got != "pc" {
		t.Errorf("IconName file = %q, want pc", got)
	}

	blackLevel := map[string]any{
		"ntsc":    "auto",
		"ntsc443": "auto",
		"pal":     "auto",
		"unknown": "auto",
	}
	if got := FormatSettingValue(blackLevel); got != "auto" {
		t.Errorf("FormatSettingValue(blackLevel) = %q, want auto", got)
	}
}
