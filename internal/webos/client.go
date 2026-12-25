package webos

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// DefaultSecurePort is the TLS WebSocket port used by LG webOS 22+ (OLED C2).
	DefaultSecurePort = "3001"
	// DefaultPlainPort is the plaintext WebSocket port used as fallback.
	DefaultPlainPort = "3000"
)

// Message represents a raw SSAP JSON frame exchanged with the LG webOS TV.
type Message struct {
	Type    string          `json:"type"`
	ID      string          `json:"id,omitempty"`
	URI     string          `json:"uri,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// Error represents an error returned by the LG webOS TV for a request.
type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("webos error %d: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("webos error: %s", e.Message)
}

// IsPermissionError reports whether err indicates a 401/403/-1000 permission or
// key-not-allowed rejection from the TV that can be retried through the Luna
// alert bridge.
func IsPermissionError(err error) bool {
	if err == nil {
		return false
	}
	var werr *Error
	if errors.As(err, &werr) {
		if werr.Code == 401 || werr.Code == 403 || werr.Code == -1000 {
			return true
		}
		lower := strings.ToLower(werr.Message)
		return strings.Contains(lower, "401") ||
			strings.Contains(lower, "permission") ||
			strings.Contains(lower, "not permitted") ||
			strings.Contains(lower, "not allowed") ||
			strings.Contains(lower, "insufficient")
	}
	return false
}

// Client manages a WebSocket SSAP session to an LG webOS TV.
type Client struct {
	mu        sync.Mutex
	writeMu   sync.Mutex
	logMu     sync.Mutex
	conn      *websocket.Conn
	pending   map[string]chan Message
	nextID    atomic.Uint64
	closed    chan struct{}
	host      string
	key       string
	debugLogs []DebugLogEntry
}

// NewClient creates an unconnected LG webOS Client.
func NewClient() *Client {
	return &Client{
		pending: make(map[string]chan Message),
	}
}

// Host returns the currently connected TV host, if any.
func (c *Client) Host() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.host
}

// ClientKey returns the pairing client-key negotiated with the TV.
func (c *Client) ClientKey() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.key
}

// Connected reports whether the WebSocket connection is active.
func (c *Client) Connected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conn != nil
}

// Connect dials the LG webOS TV and completes SSAP registration/pairing.
//
// host may be an IP/hostname (e.g. "192.168.1.42"), host:port, or an explicit
// ws:// or wss:// URL. When no scheme/port is specified, Connect tries
// wss://<host>:3001 first (required on OLED C2 / webOS 22+) and falls back to
// ws://<host>:3000.
//
// If the TV displays a pairing prompt, onPrompt (if non-nil) is invoked while
// waiting for the user to accept on the TV.
// Connect returns the negotiated client-key so callers can persist it.
func (c *Client) Connect(ctx context.Context, host, clientKey string, onPrompt func()) (string, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return "", errors.New("TV IP address or hostname is required")
	}

	_ = c.Close()

	urls := candidateURLs(host)
	var (
		conn    *websocket.Conn
		dialErr error
	)

	dialer := websocket.Dialer{
		HandshakeTimeout: 5 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // LG webOS TVs use a self-signed certificate on port 3001.
		},
	}

	for _, u := range urls {
		var resp *http.Response
		start := time.Now()
		conn, resp, dialErr = dialer.DialContext(ctx, u, nil)
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if dialErr == nil {
			c.recordLog(DebugLogEntry{
				Direction:  "connect",
				URI:        u,
				DurationMs: time.Since(start).Milliseconds(),
			})
			break
		}
		c.recordLog(DebugLogEntry{
			Direction:  "error",
			URI:        u,
			DurationMs: time.Since(start).Milliseconds(),
			Error:      dialErr.Error(),
		})
	}
	if conn == nil {
		return "", fmt.Errorf("connect to LG TV (%s): %w", host, dialErr)
	}

	closed := make(chan struct{})
	c.mu.Lock()
	c.conn = conn
	c.pending = make(map[string]chan Message)
	c.closed = closed
	c.host = host
	c.mu.Unlock()

	go c.readLoop(conn, closed)

	newKey, err := c.register(ctx, clientKey, onPrompt)
	if err != nil {
		c.recordLog(DebugLogEntry{
			Direction: "error",
			URI:       "register",
			Error:     err.Error(),
		})
		_ = c.Close()
		return "", err
	}

	c.mu.Lock()
	c.key = newKey
	c.mu.Unlock()

	c.recordLog(DebugLogEntry{
		Direction: "info",
		URI:       "register",
		Payload:   map[string]any{"registered": true, "has_client_key": newKey != ""},
	})

	return newKey, nil
}

// Close closes the active WebSocket connection and unblocks pending requests.
func (c *Client) Close() error {
	c.mu.Lock()
	conn := c.conn
	c.conn = nil
	c.host = ""
	for id, ch := range c.pending {
		close(ch)
		delete(c.pending, id)
	}
	c.mu.Unlock()

	if conn != nil {
		return conn.Close()
	}
	return nil
}

// Request sends an SSAP request to uri (with or without leading "ssap://") and
// returns the response payload.
func (c *Client) Request(ctx context.Context, uri string, payload any) (json.RawMessage, error) {
	if !strings.HasPrefix(uri, "ssap://") {
		uri = "ssap://" + strings.TrimPrefix(uri, "/")
	}

	id := c.allocID()
	ch := make(chan Message, 4)

	c.mu.Lock()
	conn := c.conn
	closed := c.closed
	if conn == nil {
		c.mu.Unlock()
		return nil, errors.New("not connected to TV")
	}
	c.pending[id] = ch
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}()

	req := map[string]any{
		"type": "request",
		"id":   id,
		"uri":  uri,
	}
	if payload != nil {
		req["payload"] = payload
	}

	start := time.Now()
	c.recordLog(DebugLogEntry{
		Direction: "request",
		ID:        id,
		URI:       uri,
		Payload:   payload,
	})

	if err := c.writeJSON(conn, req); err != nil {
		c.recordLog(DebugLogEntry{
			Direction:  "error",
			ID:         id,
			URI:        uri,
			DurationMs: time.Since(start).Milliseconds(),
			Error:      err.Error(),
		})
		return nil, fmt.Errorf("send %s: %w", uri, err)
	}

	select {
	case <-ctx.Done():
		c.recordLog(DebugLogEntry{
			Direction:  "error",
			ID:         id,
			URI:        uri,
			DurationMs: time.Since(start).Milliseconds(),
			Error:      ctx.Err().Error(),
		})
		return nil, ctx.Err()
	case <-closed:
		err := errors.New("connection to TV closed")
		c.recordLog(DebugLogEntry{
			Direction:  "error",
			ID:         id,
			URI:        uri,
			DurationMs: time.Since(start).Milliseconds(),
			Error:      err.Error(),
		})
		return nil, err
	case msg, ok := <-ch:
		if !ok {
			err := errors.New("connection to TV closed")
			c.recordLog(DebugLogEntry{
				Direction:  "error",
				ID:         id,
				URI:        uri,
				DurationMs: time.Since(start).Milliseconds(),
				Error:      err.Error(),
			})
			return nil, err
		}
		respPayload, err := parseResponse(msg)
		if err != nil {
			c.recordLog(DebugLogEntry{
				Direction:  "error",
				ID:         id,
				URI:        uri,
				DurationMs: time.Since(start).Milliseconds(),
				Payload:    msg.Payload,
				Error:      err.Error(),
			})
			return nil, err
		}
		c.recordLog(DebugLogEntry{
			Direction:  "response",
			ID:         id,
			URI:        uri,
			DurationMs: time.Since(start).Milliseconds(),
			Payload:    respPayload,
		})
		return respPayload, nil
	}
}

// LunaRequest invokes an internal luna:// service URI through the LG webOS
// alert bridge (createAlert + closeAlert). This is used as a fallback on
// webOS 22+ TVs when direct SSAP calls return 401 insufficient permissions.
func (c *Client) LunaRequest(ctx context.Context, lunaURI string, params map[string]any) error {
	if !strings.HasPrefix(lunaURI, "luna://") {
		lunaURI = "luna://" + strings.TrimPrefix(lunaURI, "/")
	}
	if params == nil {
		params = map[string]any{}
	}

	c.recordLog(DebugLogEntry{
		Direction: "luna",
		URI:       lunaURI,
		Payload:   params,
	})

	alertPayload := map[string]any{
		"message": " ",
		"buttons": []map[string]any{
			{
				"label":   "",
				"onClick": lunaURI,
				"params":  params,
			},
		},
		"onclose": map[string]any{
			"uri":    lunaURI,
			"params": params,
		},
		"onfail": map[string]any{
			"uri":    lunaURI,
			"params": params,
		},
	}

	raw, err := c.Request(ctx, "system.notifications/createAlert", alertPayload)
	if err != nil {
		return fmt.Errorf("luna createAlert (%s): %w", lunaURI, err)
	}

	var resp struct {
		AlertID string `json:"alertId"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || resp.AlertID == "" {
		return fmt.Errorf("luna createAlert (%s): missing alertId in response", lunaURI)
	}

	_, err = c.Request(ctx, "system.notifications/closeAlert", map[string]any{
		"alertId": resp.AlertID,
	})
	if err != nil {
		return fmt.Errorf("luna closeAlert (%s): %w", lunaURI, err)
	}
	return nil
}

func (c *Client) register(ctx context.Context, clientKey string, onPrompt func()) (string, error) {
	id := c.allocID()
	ch := make(chan Message, 4)

	c.mu.Lock()
	conn := c.conn
	closed := c.closed
	if conn == nil {
		c.mu.Unlock()
		return "", errors.New("not connected to TV")
	}
	c.pending[id] = ch
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}()

	reg := map[string]any{
		"type":    "register",
		"id":      id,
		"payload": registrationPayload(clientKey),
	}
	if err := c.writeJSON(conn, reg); err != nil {
		return "", fmt.Errorf("send register: %w", err)
	}

	prompted := false
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-closed:
			return "", errors.New("TV closed connection during pairing")
		case msg, ok := <-ch:
			if !ok {
				return "", errors.New("TV closed connection during pairing")
			}
			switch msg.Type {
			case "registered":
				var payload struct {
					ClientKey string `json:"client-key"`
				}
				if err := json.Unmarshal(msg.Payload, &payload); err != nil {
					return "", fmt.Errorf("decode registered payload: %w", err)
				}
				return payload.ClientKey, nil
			case "error":
				return "", parseErrorMessage(msg)
			case "response":
				var payload struct {
					PairingType string `json:"pairingType"`
					ReturnValue *bool  `json:"returnValue"`
				}
				_ = json.Unmarshal(msg.Payload, &payload)
				if payload.PairingType == "PROMPT" && !prompted {
					prompted = true
					if onPrompt != nil {
						onPrompt()
					}
				}
			}
		}
	}
}

func (c *Client) readLoop(conn *websocket.Conn, closed chan struct{}) {
	defer func() {
		close(closed)
		c.mu.Lock()
		if c.conn == conn {
			c.conn = nil
			for id, ch := range c.pending {
				close(ch)
				delete(c.pending, id)
			}
		}
		c.mu.Unlock()
	}()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var msg Message
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		if msg.ID == "" {
			continue
		}
		c.mu.Lock()
		ch, ok := c.pending[msg.ID]
		c.mu.Unlock()
		if ok {
			select {
			case ch <- msg:
			default:
			}
		}
	}
}

func (c *Client) writeJSON(conn *websocket.Conn, v any) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return conn.WriteJSON(v)
}

func (c *Client) allocID() string {
	n := c.nextID.Add(1)
	return fmt.Sprintf("oled_%d", n)
}

func parseResponse(msg Message) (json.RawMessage, error) {
	if msg.Type == "error" {
		return nil, parseErrorMessage(msg)
	}
	var meta struct {
		ReturnValue *bool  `json:"returnValue"`
		ErrorCode   int    `json:"errorCode"`
		ErrorText   string `json:"errorText"`
	}
	if len(msg.Payload) > 0 && json.Unmarshal(msg.Payload, &meta) == nil {
		if meta.ReturnValue != nil && !*meta.ReturnValue {
			text := meta.ErrorText
			if text == "" {
				text = msg.Error
			}
			if text == "" {
				text = "request failed"
			}
			return nil, &Error{Code: meta.ErrorCode, Message: text}
		}
	}
	return msg.Payload, nil
}

func parseErrorMessage(msg Message) error {
	var payload struct {
		ErrorCode int    `json:"errorCode"`
		ErrorText string `json:"errorText"`
	}
	_ = json.Unmarshal(msg.Payload, &payload)
	text := payload.ErrorText
	if text == "" {
		text = msg.Error
	}
	if text == "" {
		text = "unknown error"
	}
	return &Error{Code: payload.ErrorCode, Message: text}
}

func candidateURLs(host string) []string {
	if strings.HasPrefix(host, "ws://") || strings.HasPrefix(host, "wss://") {
		return []string{host}
	}
	if _, _, err := net.SplitHostPort(host); err == nil {
		return []string{"wss://" + host, "ws://" + host}
	}
	return []string{
		"wss://" + net.JoinHostPort(host, DefaultSecurePort),
		"ws://" + net.JoinHostPort(host, DefaultPlainPort),
	}
}
