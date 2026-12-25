package webos

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const maxDebugLogs = 500

// DebugLogEntry records a single SSAP/Luna event or request/response for
// troubleshooting LG webOS connectivity and firmware permissions.
type DebugLogEntry struct {
	Timestamp  string `json:"timestamp"`
	Direction  string `json:"direction"` // "connect", "request", "response", "error", "luna", "info"
	URI        string `json:"uri,omitempty"`
	ID         string `json:"id,omitempty"`
	DurationMs int64  `json:"duration_ms,omitempty"`
	Payload    any    `json:"payload,omitempty"`
	Error      string `json:"error,omitempty"`
}

// DiagnosticsReport is a shareable JSON snapshot of TV metadata, probed
// settings, unsupported firmware keys, and recent protocol logs.
// Pairing client keys are never included.
type DiagnosticsReport struct {
	ExportedAt       string            `json:"exported_at"`
	App              string            `json:"app"`
	OS               string            `json:"os"`
	Arch             string            `json:"arch"`
	GoVersion        string            `json:"go_version"`
	TVHost           string            `json:"tv_host,omitempty"`
	Connected        bool              `json:"connected"`
	ClientKeyPresent bool              `json:"client_key_present"`
	SystemInfo       map[string]any    `json:"system_info,omitempty"`
	SWInformation    map[string]any    `json:"sw_information,omitempty"`
	ForegroundApp    map[string]any    `json:"foreground_app,omitempty"`
	Probe            *ProbeResult      `json:"probe,omitempty"`
	EndpointErrors   map[string]string `json:"endpoint_errors,omitempty"`
	ProtocolLogs     []DebugLogEntry   `json:"protocol_logs,omitempty"`
}

// recordLog appends a redacted DebugLogEntry to the client's bounded ring buffer.
func (c *Client) recordLog(entry DebugLogEntry) {
	if entry.Timestamp == "" {
		entry.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}
	entry.Payload = redactSensitive(entry.Payload)

	c.logMu.Lock()
	defer c.logMu.Unlock()
	if len(c.debugLogs) >= maxDebugLogs {
		// Drop the oldest entry while keeping slice capacity bounded.
		copy(c.debugLogs, c.debugLogs[1:])
		c.debugLogs[len(c.debugLogs)-1] = entry
		return
	}
	c.debugLogs = append(c.debugLogs, entry)
}

// DebugLogs returns a copy of the recorded protocol/debug log entries.
func (c *Client) DebugLogs() []DebugLogEntry {
	c.logMu.Lock()
	defer c.logMu.Unlock()
	if len(c.debugLogs) == 0 {
		return nil
	}
	out := make([]DebugLogEntry, len(c.debugLogs))
	copy(out, c.debugLogs)
	return out
}

// ClearDebugLogs removes all recorded protocol/debug log entries.
func (c *Client) ClearDebugLogs() {
	c.logMu.Lock()
	c.debugLogs = nil
	c.logMu.Unlock()
}

// redactSensitive replaces client-key fields in maps or raw JSON payloads so
// exported diagnostics files are safe to share.
func redactSensitive(v any) any {
	switch val := v.(type) {
	case nil:
		return nil
	case json.RawMessage:
		if len(val) == 0 {
			return nil
		}
		var parsed any
		if err := json.Unmarshal(val, &parsed); err != nil {
			return string(val)
		}
		return redactSensitive(parsed)
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, item := range val {
			if strings.EqualFold(k, "client-key") || strings.EqualFold(k, "clientKey") {
				if s, ok := item.(string); ok && s != "" {
					out[k] = "<redacted>"
				} else {
					out[k] = ""
				}
				continue
			}
			out[k] = redactSensitive(item)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = redactSensitive(item)
		}
		return out
	default:
		return val
	}
}

// CollectDiagnostics gathers a read-only diagnostics snapshot from the TV
// (when connected) along with runtime metadata and recent protocol logs.
func (c *Client) CollectDiagnostics(ctx context.Context, fallbackHost string) DiagnosticsReport {
	connected := c.Connected()
	host := c.Host()
	if strings.TrimSpace(host) == "" {
		host = strings.TrimSpace(fallbackHost)
	}

	report := DiagnosticsReport{
		ExportedAt:       time.Now().UTC().Format(time.RFC3339),
		App:              "oledcontrol",
		OS:               runtime.GOOS,
		Arch:             runtime.GOARCH,
		GoVersion:        runtime.Version(),
		TVHost:           host,
		Connected:        connected,
		ClientKeyPresent: c.ClientKey() != "",
		EndpointErrors:   make(map[string]string),
	}

	if connected {
		if sysInfo, err := c.requestJSONMap(ctx, "system/getSystemInfo", nil); err != nil {
			report.EndpointErrors["system/getSystemInfo"] = err.Error()
		} else {
			report.SystemInfo = sysInfo
		}

		if swInfo, err := c.requestJSONMap(ctx, "com.webos.service.update/getCurrentSWInformation", nil); err != nil {
			report.EndpointErrors["com.webos.service.update/getCurrentSWInformation"] = err.Error()
		} else {
			report.SWInformation = swInfo
		}

		if fgApp, err := c.requestJSONMap(ctx, "com.webos.applicationManager/getForegroundAppInfo", nil); err != nil {
			report.EndpointErrors["com.webos.applicationManager/getForegroundAppInfo"] = err.Error()
		} else {
			report.ForegroundApp = fgApp
		}

		probe, err := c.ProbeAllSettings(ctx)
		if err != nil {
			report.EndpointErrors["probeAllSettings"] = err.Error()
		} else {
			report.Probe = &probe
		}
	}

	if len(report.EndpointErrors) == 0 {
		report.EndpointErrors = nil
	}
	report.ProtocolLogs = c.DebugLogs()
	return report
}

func (c *Client) requestJSONMap(ctx context.Context, uri string, payload any) (map[string]any, error) {
	raw, err := c.Request(ctx, uri, payload)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, nil
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SaveDiagnostics writes report as pretty-printed JSON to path atomically.
func SaveDiagnostics(path string, report DiagnosticsReport) error {
	if report.ExportedAt == "" {
		report.ExportedAt = time.Now().UTC().Format(time.RFC3339)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(report, "", "  ")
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
