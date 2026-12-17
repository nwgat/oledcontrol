package webos

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestPictureSettingsReadWriteAndLunaFallback(t *testing.T) {
	for _, denyDirect := range []bool{false, true} {
		name := "direct"
		if denyDirect {
			name = "luna_fallback"
		}
		t.Run(name, func(t *testing.T) {
			var (
				mu         sync.Mutex
				categories = map[string]map[string]any{
					"picture": {
						"pictureMode":                  "filmMaker",
						"backlight":                    "65",
						"contrast":                     90,
						"brightness":                   50,
						"dynamicContrast":              "low",
						"hdrDynamicToneMapping":        "HGIG",
						"peakBrightness":               "high",
						"gamma":                        "high2",
						"blackLevel":                   "full",
						"motionEyeCare":                "off",
						"energySaving":                 "off",
						"color":                        55,
						"tint":                         -2,
						"colorGamut":                   "native",
						"dynamicColor":                 "off",
						"colorTemperature":             -45,
						"whiteBalanceColorTemperature": "warm2",
						"eyeComfortMode":               "on",
						"sharpness":                    10,
						"superResolution":              "low",
						"noiseReduction":               "auto",
						"mpegNoiseReduction":           "off",
						"smoothGradation":              "low",
						"realCinema":                   "on",
						"truMotionMode":                "user",
						"truMotionJudder":              3,
						"truMotionBlur":                7,
						"motionProOLED":                "medium",
						"dolbyPrecisionDetail":         "on",
					},
					"aspectRatio": {
						"arcPerApp": "16x9",
						"justScan":  "on",
					},
					"aiPicture": {
						"ai_Picture":    "off",
						"ai_Brightness": "on",
						"ai_Genre":      "off",
					},
				}
				lunaCalls int
			)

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
							"payload": map[string]any{"client-key": "pic-key"},
						})
						continue
					}

					mu.Lock()
					switch req.URI {
					case "ssap://settings/getSystemSettings":
						cat, _ := req.Payload["category"].(string)
						_ = conn.WriteJSON(map[string]any{
							"type":    "response",
							"id":      req.ID,
							"payload": map[string]any{"returnValue": true, "settings": categories[cat]},
						})
					case "ssap://settings/setSystemSettings":
						if denyDirect {
							_ = conn.WriteJSON(map[string]any{
								"type":    "error",
								"id":      req.ID,
								"error":   "401 insufficient permissions",
								"payload": map[string]any{"returnValue": false, "errorCode": 401, "errorText": "insufficient permissions"},
							})
						} else {
							cat, _ := req.Payload["category"].(string)
							if s, ok := req.Payload["settings"].(map[string]any); ok {
								for k, v := range s {
									categories[cat][k] = v
								}
							}
							_ = conn.WriteJSON(map[string]any{
								"type":    "response",
								"id":      req.ID,
								"payload": map[string]any{"returnValue": true},
							})
						}
					case "ssap://system.notifications/createAlert":
						lunaCalls++
						if onclose, ok := req.Payload["onclose"].(map[string]any); ok {
							if params, ok := onclose["params"].(map[string]any); ok {
								cat, _ := params["category"].(string)
								if s, ok := params["settings"].(map[string]any); ok {
									for k, v := range s {
										categories[cat][k] = v
									}
								}
							}
						}
						_ = conn.WriteJSON(map[string]any{
							"type":    "response",
							"id":      req.ID,
							"payload": map[string]any{"returnValue": true, "alertId": "a1"},
						})
					case "ssap://system.notifications/closeAlert":
						_ = conn.WriteJSON(map[string]any{
							"type":    "response",
							"id":      req.ID,
							"payload": map[string]any{"returnValue": true},
						})
					}
					mu.Unlock()
				}
			}))
			defer srv.Close()

			client := NewClient()
			defer client.Close()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
			if _, err := client.Connect(ctx, wsURL, "pic-key", nil); err != nil {
				t.Fatalf("Connect: %v", err)
			}

			got, err := client.GetPictureSettings(ctx)
			if err != nil {
				t.Fatalf("GetPictureSettings: %v", err)
			}
			if got.PictureMode != "filmMaker" || got.Backlight != 65 || got.ColorTemperature != -45 || !got.EyeComfortMode {
				t.Fatalf("unexpected initial picture settings: %+v", got)
			}
			if got.AspectRatio != "16x9" || got.JustScan != "on" || !got.AIBrightness {
				t.Fatalf("unexpected aspect/AI settings: %+v", got)
			}

			// Update all sections and verify persistence.
			got.PictureMode = "hdrGame"
			got.Backlight = 100
			got.HDRDynamicToneMapping = "on"
			got.Color = 60
			got.Tint = 5
			got.Sharpness = 0
			got.TruMotionMode = "cinemaClear"
			got.AspectRatio = "original"
			got.AIPicture = true

			if err := client.SetAllPictureSettings(ctx, got); err != nil {
				t.Fatalf("SetAllPictureSettings: %v", err)
			}

			reloaded, err := client.GetPictureSettings(ctx)
			if err != nil {
				t.Fatalf("reload GetPictureSettings: %v", err)
			}
			if reloaded.PictureMode != "hdrGame" || reloaded.Backlight != 100 || reloaded.Color != 60 || reloaded.Tint != 5 || reloaded.TruMotionMode != "cinemaClear" || reloaded.AspectRatio != "original" || !reloaded.AIPicture {
				t.Fatalf("unexpected reloaded settings: %+v", reloaded)
			}

			if denyDirect && lunaCalls == 0 {
				t.Fatalf("expected Luna fallback calls when direct write is denied")
			}
		})
	}
}

func TestSetPictureSettingsForMode(t *testing.T) {
	var (
		mu         sync.Mutex
		categories []string
		backlights []float64
	)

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
					"payload": map[string]any{"client-key": "mode-key"},
				})
				continue
			}
			switch req.URI {
			case "ssap://system.notifications/createAlert":
				if onclose, ok := req.Payload["onclose"].(map[string]any); ok {
					if params, ok := onclose["params"].(map[string]any); ok {
						mu.Lock()
						cat, _ := params["category"].(string)
						categories = append(categories, cat)
						if s, ok := params["settings"].(map[string]any); ok {
							if bl, ok := s["backlight"].(float64); ok {
								backlights = append(backlights, bl)
							}
						}
						mu.Unlock()
					}
				}
				_ = conn.WriteJSON(map[string]any{
					"type":    "response",
					"id":      req.ID,
					"payload": map[string]any{"returnValue": true, "alertId": "a1"},
				})
			case "ssap://system.notifications/closeAlert":
				_ = conn.WriteJSON(map[string]any{
					"type":    "response",
					"id":      req.ID,
					"payload": map[string]any{"returnValue": true},
				})
			}
		}
	}))
	defer srv.Close()

	client := NewClient()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	if _, err := client.Connect(ctx, wsURL, "mode-key", nil); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	ps := DefaultPictureSettings()
	ps.Backlight = 77
	if err := client.SetPictureSettingsForMode(ctx, "filmMaker", "hdmi2", ps); err != nil {
		t.Fatalf("SetPictureSettingsForMode(filmMaker): %v", err)
	}
	ps.Backlight = 100
	if err := client.SetPictureSettingsForMode(ctx, "hdrGame", "hdmi1_pc", ps); err != nil {
		t.Fatalf("SetPictureSettingsForMode(hdrGame): %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(categories) != 2 || categories[0] != "picture$hdmi2.filmMaker.2d.x" || categories[1] != "picture$hdmi1_pc.hdrGame.2d.x" {
		t.Fatalf("unexpected categories: %v", categories)
	}
	if len(backlights) != 2 || backlights[0] != 77 || backlights[1] != 100 {
		t.Fatalf("unexpected backlights: %v", backlights)
	}
}
