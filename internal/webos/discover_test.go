package webos

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDiscoverTVsViaSSDP(t *testing.T) {
	// Mock UPnP device description XML server.
	descSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		_, _ = fmt.Fprint(w, `<?xml version="1.0"?>
<root>
  <device>
    <friendlyName>[LG] webOS TV OLED42C2PSA</friendlyName>
    <manufacturer>LG Electronics</manufacturer>
    <modelName>OLED42C2PSA</modelName>
  </device>
</root>`)
	}))
	defer descSrv.Close()

	// Mock SSDP UDP responder on localhost.
	ssdpConn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatalf("ListenUDP: %v", err)
	}
	defer ssdpConn.Close()

	go func() {
		buf := make([]byte, 4096)
		for {
			n, raddr, err := ssdpConn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			if strings.Contains(string(buf[:n]), webosSSDPST) {
				reply := fmt.Sprintf(
					"HTTP/1.1 200 OK\r\n"+
						"CACHE-CONTROL: max-age=1800\r\n"+
						"LOCATION: %s\r\n"+
						"SERVER: Linux/4.4 UPnP/1.0 webOS/7.0\r\n"+
						"ST: %s\r\n"+
						"USN: uuid:1234::%s\r\n\r\n",
					descSrv.URL, webosSSDPST, webosSSDPST,
				)
				_, _ = ssdpConn.WriteToUDP([]byte(reply), raddr)
			}
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tvs, err := discoverTVsOnAddr(ctx, ssdpConn.LocalAddr().String(), 400*time.Millisecond)
	if err != nil {
		t.Fatalf("discoverTVsOnAddr: %v", err)
	}
	if len(tvs) != 1 {
		t.Fatalf("expected 1 TV, got %d: %+v", len(tvs), tvs)
	}
	if tvs[0].Host != "127.0.0.1" {
		t.Errorf("Host = %q, want 127.0.0.1", tvs[0].Host)
	}
	if tvs[0].Name != "[LG] webOS TV OLED42C2PSA" {
		t.Errorf("Name = %q, want [LG] webOS TV OLED42C2PSA", tvs[0].Name)
	}
	if tvs[0].Model != "OLED42C2PSA" {
		t.Errorf("Model = %q, want OLED42C2PSA", tvs[0].Model)
	}
}
