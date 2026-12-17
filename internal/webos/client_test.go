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

type mockTV struct {
	server *httptest.Server

	mu              sync.Mutex
	denyDirectWrite bool
	lastSwitched    string
	deviceIcon      string
	deviceLabel     string
	settings        map[string]string
	lunaCalls       []string
}

func newMockTV(t *testing.T, denyDirectWrite bool) *mockTV {
	t.Helper()
	tv := &mockTV{
		denyDirectWrite: denyDirectWrite,
		settings: map[string]string{
			"uhdDeepColorHDMI1":     "on",
			"hdmiPcMode_hdmi1":      "off",
			"gameMode_hdmi1":        "on",
			"gameOptimizationHDMI1": "on",
			"freesyncOLEDHDMI1":     "off",
		},
	}

	upgrader := websocket.Upgrader{}
	tv.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

			switch req.Type {
			case "register":
				// Simulate TV prompt then acceptance.
				_ = conn.WriteJSON(map[string]any{
					"type":    "response",
					"id":      req.ID,
					"payload": map[string]any{"pairingType": "PROMPT", "returnValue": true},
				})
				_ = conn.WriteJSON(map[string]any{
					"type":    "registered",
					"id":      req.ID,
					"payload": map[string]any{"client-key": "test-client-key-c2"},
				})
			case "request":
				tv.handleRequest(conn, req.ID, req.URI, req.Payload)
			}
		}
	}))
	t.Cleanup(tv.server.Close)
	return tv
}

func (tv *mockTV) wsURL() string {
	return "ws" + strings.TrimPrefix(tv.server.URL, "http")
}

func (tv *mockTV) handleRequest(conn *websocket.Conn, id, uri string, payload map[string]any) {
	tv.mu.Lock()
	defer tv.mu.Unlock()

	switch uri {
	case "ssap://tv/getExternalInputList":
		_ = conn.WriteJSON(map[string]any{
			"type": "response",
			"id":   id,
			"payload": map[string]any{
				"returnValue": true,
				"devices": []map[string]any{
					{"id": "HDMI_1", "label": "PC", "port": 1, "appId": "com.webos.app.hdmi1", "icon": "pc.png", "connected": true},
					{"id": "HDMI_2", "label": "HDMI 2", "port": 2, "appId": "com.webos.app.hdmi2", "icon": "HDMI_2.png", "connected": false},
				},
			},
		})
	case "ssap://com.webos.applicationManager/getForegroundAppInfo":
		_ = conn.WriteJSON(map[string]any{
			"type": "response",
			"id":   id,
			"payload": map[string]any{
				"returnValue": true,
				"appId":       "com.webos.app.hdmi1",
			},
		})
	case "ssap://tv/switchInput":
		tv.lastSwitched, _ = payload["inputId"].(string)
		_ = conn.WriteJSON(map[string]any{
			"type":    "response",
			"id":      id,
			"payload": map[string]any{"returnValue": true},
		})
	case "ssap://com.webos.service.eim/setDeviceInfo":
		if tv.denyDirectWrite {
			_ = conn.WriteJSON(map[string]any{
				"type":    "error",
				"id":      id,
				"error":   "401 insufficient permissions",
				"payload": map[string]any{"returnValue": false, "errorCode": 401, "errorText": "insufficient permissions"},
			})
			return
		}
		tv.deviceIcon, _ = payload["icon"].(string)
		tv.deviceLabel, _ = payload["label"].(string)
		_ = conn.WriteJSON(map[string]any{
			"type":    "response",
			"id":      id,
			"payload": map[string]any{"returnValue": true},
		})
	case "ssap://settings/getSystemSettings":
		_ = conn.WriteJSON(map[string]any{
			"type": "response",
			"id":   id,
			"payload": map[string]any{
				"returnValue": true,
				"settings":    tv.settings,
			},
		})
	case "ssap://settings/setSystemSettings":
		if tv.denyDirectWrite {
			_ = conn.WriteJSON(map[string]any{
				"type":    "error",
				"id":      id,
				"error":   "401 insufficient permissions",
				"payload": map[string]any{"returnValue": false, "errorCode": 401, "errorText": "insufficient permissions"},
			})
			return
		}
		if s, ok := payload["settings"].(map[string]any); ok {
			for k, v := range s {
				if sv, ok := v.(string); ok {
					tv.settings[k] = sv
				}
			}
		}
		_ = conn.WriteJSON(map[string]any{
			"type":    "response",
			"id":      id,
			"payload": map[string]any{"returnValue": true},
		})
	case "ssap://system.notifications/createAlert":
		if onclose, ok := payload["onclose"].(map[string]any); ok {
			if lunaURI, ok := onclose["uri"].(string); ok {
				tv.lunaCalls = append(tv.lunaCalls, lunaURI)
				if params, ok := onclose["params"].(map[string]any); ok {
					if lunaURI == "luna://com.webos.service.eim/setDeviceInfo" {
						tv.deviceIcon, _ = params["icon"].(string)
						tv.deviceLabel, _ = params["label"].(string)
					}
					if lunaURI == "luna://com.webos.settingsservice/setSystemSettings" {
						if s, ok := params["settings"].(map[string]any); ok {
							for k, v := range s {
								switch val := v.(type) {
								case string:
									tv.settings[k] = val
								case map[string]any:
									for subK, subV := range val {
										tv.settings[k+"."+subK] = FormatSettingValue(subV)
									}
								}
							}
						}
					}
				}
			}
		}
		_ = conn.WriteJSON(map[string]any{
			"type":    "response",
			"id":      id,
			"payload": map[string]any{"returnValue": true, "alertId": "alert-1"},
		})
	case "ssap://system.notifications/closeAlert":
		_ = conn.WriteJSON(map[string]any{
			"type":    "response",
			"id":      id,
			"payload": map[string]any{"returnValue": true},
		})
	default:
		_ = conn.WriteJSON(map[string]any{
			"type":    "error",
			"id":      id,
			"error":   "404 not found",
			"payload": map[string]any{"returnValue": false},
		})
	}
}

func TestClientConnectAndInputControls(t *testing.T) {
	tv := newMockTV(t, false)
	client := NewClient()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	prompted := false
	key, err := client.Connect(ctx, tv.wsURL(), "", func() { prompted = true })
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if !prompted {
		t.Error("expected pairing prompt callback to fire")
	}
	if key != "test-client-key-c2" {
		t.Errorf("client key = %q, want %q", key, "test-client-key-c2")
	}

	inputs, err := client.GetExternalInputs(ctx)
	if err != nil {
		t.Fatalf("GetExternalInputs: %v", err)
	}
	if len(inputs) != 2 || inputs[0].ID != "HDMI_1" {
		t.Fatalf("unexpected inputs: %+v", inputs)
	}

	active, err := client.GetActiveInput(ctx)
	if err != nil {
		t.Fatalf("GetActiveInput: %v", err)
	}
	if active != "HDMI_1" {
		t.Errorf("active = %q, want HDMI_1", active)
	}

	if err := client.SwitchInput(ctx, "HDMI_2"); err != nil {
		t.Fatalf("SwitchInput: %v", err)
	}
	if tv.lastSwitched != "HDMI_2" {
		t.Errorf("lastSwitched = %q, want HDMI_2", tv.lastSwitched)
	}

	got, err := client.GetHDMIInputSettings(ctx, 1)
	if err != nil {
		t.Fatalf("GetHDMIInputSettings: %v", err)
	}
	if !got.UHDDeepColor || got.HDMIPCMode || !got.GameOptimizer || !got.InstantGameResponse || got.FreeSyncOLED {
		t.Errorf("unexpected initial settings: %+v", got)
	}

	if err := client.ApplyPCGamingPreset(ctx, 1); err != nil {
		t.Fatalf("ApplyPCGamingPreset: %v", err)
	}
	if tv.deviceIcon != "pc.png" || tv.deviceLabel != "PC" {
		t.Errorf("device info = (%q, %q), want (pc.png, PC)", tv.deviceIcon, tv.deviceLabel)
	}
	if tv.settings["hdmiPcMode.hdmi1"] != "true" || tv.settings["gameMode.hdmi1"] != "on" || tv.settings["uhdDeepColorHDMI1"] != "on" {
		t.Errorf("unexpected updated settings: %+v", tv.settings)
	}
}

func TestClientLunaAlertFallbackOn401(t *testing.T) {
	tv := newMockTV(t, true)
	client := NewClient()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := client.Connect(ctx, tv.wsURL(), "saved-key", nil); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	if err := client.SetDeviceInfo(ctx, "HDMI_1", "pc", "Workstation"); err != nil {
		t.Fatalf("SetDeviceInfo with Luna fallback: %v", err)
	}
	if tv.deviceIcon != "pc.png" || tv.deviceLabel != "Workstation" {
		t.Errorf("device info = (%q, %q), want (pc.png, Workstation)", tv.deviceIcon, tv.deviceLabel)
	}

	err := client.SetHDMIInputSettings(ctx, HDMIInputSettings{
		Port:                1,
		UHDDeepColor:        false,
		HDMIPCMode:          true,
		GameOptimizer:       false,
		InstantGameResponse: true,
		FreeSyncOLED:        true,
	})
	if err != nil {
		t.Fatalf("SetHDMIInputSettings with Luna fallback: %v", err)
	}
	if tv.settings["freesyncOLEDHDMI1"] != "on" || tv.settings["freesync"] != "on" {
		t.Errorf("expected freesyncOLEDHDMI1 and freesync on, got: %+v", tv.settings)
	}
	if tv.settings["uhdDeepColorHDMI1"] != "on" || tv.settings["gameMode.hdmi1"] != "on" {
		t.Errorf("expected FreeSync to auto-enable uhdDeepColorHDMI1 and gameMode.hdmi1, got: %+v", tv.settings)
	}
	if len(tv.lunaCalls) < 3 {
		t.Errorf("expected at least 3 luna calls, got %d: %v", len(tv.lunaCalls), tv.lunaCalls)
	}
}
