package webos

import (
	"bufio"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	ssdpMulticastAddr = "239.255.255.250:1900"
	webosSSDPST       = "urn:lge-com:service:webos-second-screen:1"
)

// DiscoveredTV describes an LG webOS TV discovered on the local network via SSDP.
type DiscoveredTV struct {
	Host     string
	Name     string
	Model    string
	Location string
}

// DisplayLabel returns a compact label for UI display.
func (d DiscoveredTV) DisplayLabel() string {
	switch {
	case d.Name != "" && d.Model != "" && !strings.Contains(strings.ToLower(d.Name), strings.ToLower(d.Model)):
		return fmt.Sprintf("%s (%s) — %s", d.Name, d.Model, d.Host)
	case d.Name != "":
		return fmt.Sprintf("%s — %s", d.Name, d.Host)
	case d.Model != "":
		return fmt.Sprintf("%s — %s", d.Model, d.Host)
	default:
		return d.Host
	}
}

// DiscoverTVs broadcasts an SSDP M-SEARCH on the local network to find LG webOS TVs.
func DiscoverTVs(ctx context.Context, timeout time.Duration) ([]DiscoveredTV, error) {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	return discoverTVsOnAddr(ctx, ssdpMulticastAddr, timeout)
}

func discoverTVsOnAddr(ctx context.Context, targetAddr string, timeout time.Duration) ([]DiscoveredTV, error) {
	dst, err := net.ResolveUDPAddr("udp4", targetAddr)
	if err != nil {
		return nil, fmt.Errorf("resolve SSDP addr: %w", err)
	}

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return nil, fmt.Errorf("open UDP socket: %w", err)
	}
	defer conn.Close()

	mx := int(timeout.Seconds())
	if mx < 1 {
		mx = 1
	}
	if mx > 5 {
		mx = 5
	}

	// Send targeted LG webOS search first, plus a rootdevice search as backup.
	for _, st := range []string{webosSSDPST, "upnp:rootdevice"} {
		msg := buildMSearch(targetAddr, st, mx)
		_, _ = conn.WriteToUDP([]byte(msg), dst)
	}

	deadline := time.Now().Add(timeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = conn.SetReadDeadline(deadline)

	found := make(map[string]DiscoveredTV)
	buf := make([]byte, 8192)

	for {
		if ctx.Err() != nil {
			break
		}
		n, raddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				break
			}
			break
		}

		headers := parseSSDPHeaders(string(buf[:n]))
		if !looksLikeLGTV(headers) {
			continue
		}

		loc := headers["location"]
		host := hostFromLocationOrAddr(loc, raddr)
		if host == "" {
			continue
		}

		if existing, exists := found[host]; exists && existing.Location != "" {
			continue
		}

		tv := DiscoveredTV{
			Host:     host,
			Location: loc,
		}
		found[host] = tv
	}

	results := make([]DiscoveredTV, 0, len(found))
	for _, tv := range found {
		if tv.Location != "" {
			if name, model, ok := fetchDeviceDescription(ctx, tv.Location); ok {
				tv.Name = name
				tv.Model = model
			}
		}
		results = append(results, tv)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Host < results[j].Host
	})
	return results, nil
}

func buildMSearch(host, st string, mx int) string {
	return fmt.Sprintf(
		"M-SEARCH * HTTP/1.1\r\n"+
			"HOST: %s\r\n"+
			"MAN: \"ssdp:discover\"\r\n"+
			"MX: %d\r\n"+
			"ST: %s\r\n"+
			"USER-AGENT: oledcontrol/1.0\r\n\r\n",
		host, mx, st,
	)
}

func parseSSDPHeaders(raw string) map[string]string {
	headers := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		idx := strings.Index(line, ":")
		if idx <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:idx]))
		val := strings.TrimSpace(line[idx+1:])
		if key != "" && val != "" {
			headers[key] = val
		}
	}
	return headers
}

func looksLikeLGTV(headers map[string]string) bool {
	st := strings.ToLower(headers["st"])
	usn := strings.ToLower(headers["usn"])
	server := strings.ToLower(headers["server"])

	if strings.Contains(st, "lge-com") || strings.Contains(st, "webos") {
		return true
	}
	if strings.Contains(usn, "lge-com") || strings.Contains(usn, "webos") {
		return true
	}
	if strings.Contains(server, "webos") || strings.Contains(server, "lg electronics") {
		return true
	}
	return false
}

func hostFromLocationOrAddr(location string, raddr *net.UDPAddr) string {
	if location != "" {
		if u, err := url.Parse(location); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
	}
	if raddr != nil && raddr.IP != nil {
		return raddr.IP.String()
	}
	return ""
}

func fetchDeviceDescription(ctx context.Context, location string) (name, model string, ok bool) {
	reqCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, location, nil)
	if err != nil {
		return "", "", false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", false
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return "", "", false
	}

	var root struct {
		Device struct {
			FriendlyName string `xml:"friendlyName"`
			ModelName    string `xml:"modelName"`
			Manufacturer string `xml:"manufacturer"`
		} `xml:"device"`
	}
	if err := xml.Unmarshal(body, &root); err != nil {
		return "", "", false
	}
	return strings.TrimSpace(root.Device.FriendlyName), strings.TrimSpace(root.Device.ModelName), true
}
