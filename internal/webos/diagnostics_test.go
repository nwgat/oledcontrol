package webos

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestDiagnosticsRedactsClientKeyAndExportsJSON(t *testing.T) {
	client := NewClient()
	client.recordLog(DebugLogEntry{
		Direction: "request",
		URI:       "register",
		Payload: map[string]any{
			"client-key": "super-secret-key",
			"nested": map[string]any{
				"clientKey": "another-secret",
				"keep":      "visible",
			},
		},
	})

	logs := client.DebugLogs()
	if len(logs) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(logs))
	}
	raw, err := json.Marshal(logs[0].Payload)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	s := string(raw)
	if strings.Contains(s, "super-secret-key") || strings.Contains(s, "another-secret") {
		t.Fatalf("expected client keys to be redacted, got %s", s)
	}
	var decodedPayload struct {
		ClientKey string `json:"client-key"`
		Nested    struct {
			ClientKey string `json:"clientKey"`
			Keep      string `json:"keep"`
		} `json:"nested"`
	}
	if err := json.Unmarshal(raw, &decodedPayload); err != nil {
		t.Fatalf("json.Unmarshal payload: %v", err)
	}
	if decodedPayload.ClientKey != "<redacted>" || decodedPayload.Nested.ClientKey != "<redacted>" || decodedPayload.Nested.Keep != "visible" {
		t.Fatalf("unexpected redacted payload: %s", s)
	}

	// Offline diagnostics should still produce a valid JSON file.
	report := client.CollectDiagnostics(context.Background(), "192.168.1.99")
	if report.Connected {
		t.Errorf("expected Connected=false when offline")
	}
	if report.TVHost != "192.168.1.99" {
		t.Errorf("TVHost = %q, want 192.168.1.99", report.TVHost)
	}

	outPath := filepath.Join(t.TempDir(), "diag.json")
	if err := SaveDiagnostics(outPath, report); err != nil {
		t.Fatalf("SaveDiagnostics: %v", err)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var decoded DiagnosticsReport
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal diagnostics: %v", err)
	}
	if decoded.App != "oledcontrol" || len(decoded.ProtocolLogs) != 1 {
		t.Errorf("unexpected decoded diagnostics: %+v", decoded)
	}
}

func TestCollectDiagnosticsConnected(t *testing.T) {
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
				Type string `json:"type"`
				ID   string `json:"id"`
				URI  string `json:"uri"`
			}
			if err := json.Unmarshal(data, &req); err != nil {
				continue
			}
			if req.Type == "register" {
				_ = conn.WriteJSON(map[string]any{
					"type":    "registered",
					"id":      req.ID,
					"payload": map[string]any{"client-key": "diag-secret-key"},
				})
				continue
			}
			switch req.URI {
			case "ssap://system/getSystemInfo":
				_ = conn.WriteJSON(map[string]any{
					"type":    "response",
					"id":      req.ID,
					"payload": map[string]any{"returnValue": true, "modelName": "OLED42C2PSA"},
				})
			case "ssap://com.webos.service.update/getCurrentSWInformation":
				_ = conn.WriteJSON(map[string]any{
					"type":    "response",
					"id":      req.ID,
					"payload": map[string]any{"returnValue": true, "product_name": "webOSTV 22"},
				})
			case "ssap://com.webos.applicationManager/getForegroundAppInfo":
				_ = conn.WriteJSON(map[string]any{
					"type":    "response",
					"id":      req.ID,
					"payload": map[string]any{"returnValue": true, "appId": "com.webos.app.hdmi1"},
				})
			case "ssap://tv/getExternalInputList":
				_ = conn.WriteJSON(map[string]any{
					"type":    "response",
					"id":      req.ID,
					"payload": map[string]any{"returnValue": true, "devices": []map[string]any{}},
				})
			case "ssap://settings/getSystemSettings":
				_ = conn.WriteJSON(map[string]any{
					"type":    "response",
					"id":      req.ID,
					"payload": map[string]any{"returnValue": true, "settings": map[string]any{}},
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
	if _, err := client.Connect(ctx, wsURL, "", nil); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	report := client.CollectDiagnostics(ctx, "")
	if !report.Connected || !report.ClientKeyPresent {
		t.Fatalf("expected Connected and ClientKeyPresent true, got %+v", report)
	}
	if got := report.SystemInfo["modelName"]; got != "OLED42C2PSA" {
		t.Errorf("modelName = %v, want OLED42C2PSA", got)
	}
	if got := report.SWInformation["product_name"]; got != "webOSTV 22" {
		t.Errorf("product_name = %v, want webOSTV 22", got)
	}
	if report.Probe == nil || report.Probe.ActiveInput != "HDMI_1" {
		t.Errorf("unexpected Probe in diagnostics: %+v", report.Probe)
	}

	raw, _ := json.Marshal(report)
	if strings.Contains(string(raw), "diag-secret-key") {
		t.Fatalf("diagnostics JSON leaked raw client key!")
	}
}
