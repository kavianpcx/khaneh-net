package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

func mockTarget() target {
	return target{ip: netip.MustParseAddr("192.168.10.1"), source: netip.MustParseAddr("192.168.10.42"), device: "test", profile: "owned-test"}
}
func testHandler() *server {
	return &server{host: "127.0.0.1:41238", token: "testtoken",
		route: func(context.Context) (target, error) { return mockTarget(), nil },
		wifi: func(context.Context) ([]wifi, error) {
			return []wifi{{SSID: "<img src=x>", Signal: 72, Security: "WPA2", Active: true}}, nil
		},
		dial: func(context.Context, target, int) (time.Duration, error) { return 6 * time.Millisecond, nil }}
}
func request(s *server, method, path, origin, csrf, scope string) *http.Request {
	r := httptest.NewRequest(method, "http://"+s.host+path, nil)
	r.RemoteAddr = "127.0.0.1:34343"
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	if csrf != "" {
		r.Header.Set("X-Khaneh-Token", csrf)
	}
	if scope != "" {
		r.Header.Set("X-Khaneh-Scope", scope)
	}
	return r
}
func response(s *server, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}
func TestLocalProtection(t *testing.T) {
	for _, tc := range []struct {
		name   string
		modify func(*http.Request)
		status int
	}{
		{"exact host", func(r *http.Request) { r.Host = "attacker.example:41238" }, 403},
		{"loopback client", func(r *http.Request) { r.RemoteAddr = "192.168.1.15:443" }, 403},
		{"exact origin", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:9999") }, 403},
		{"missing origin", func(r *http.Request) { r.Header.Del("Origin") }, 403},
		{"csrf", func(r *http.Request) { r.Header.Del("X-Khaneh-Token") }, 403},
		{"stale scope", func(r *http.Request) { r.Header.Set("X-Khaneh-Scope", "stale") }, 409},
		{"supplied target", func(r *http.Request) { r.URL.RawQuery = "target=192.168.1.42" }, 400},
		{"supplied payload", func(r *http.Request) { r.Body = http.NoBody; r.ContentLength = 18 }, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testHandler()
			s.dial = func(context.Context, target, int) (time.Duration, error) { t.Fatal("unexpected dial"); return 0, nil }
			r := request(s, "POST", "/api/audit", "http://"+s.host, s.token, s.scope(mockTarget()))
			tc.modify(r)
			if w := response(s, r); w.Code != tc.status {
				t.Fatalf("status %d: %s", w.Code, w.Body)
			}
		})
	}
}
func TestAuditResultsAndCooldown(t *testing.T) {
	s := testHandler()
	seen := []int{}
	s.dial = func(_ context.Context, a target, p int) (time.Duration, error) {
		if a != mockTarget() {
			t.Fatal(a)
		}
		seen = append(seen, p)
		if p == 443 {
			return 3 * time.Millisecond, syscall.ECONNREFUSED
		}
		if p == 22 {
			return 0, context.DeadlineExceeded
		}
		return 3 * time.Millisecond, nil
	}
	r := request(s, "GET", "/api/status", "", "", "")
	var d dashboard
	w := response(s, r)
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &d) != nil || d.Scope == "" || d.Networks[0].SSID != "<img src=x>" {
		t.Fatal(w.Code, w.Body)
	}
	makePost := func() *http.Request { return request(s, "POST", "/api/audit", "http://"+s.host, d.Token, d.Scope) }
	w = response(s, makePost())
	var res report
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &res) != nil || len(res.Ports) != 5 || res.Ports[0].State != "open" || res.Ports[0].MS != 3 || res.Ports[1].State != "refused" || res.Ports[2].State != "unknown" {
		t.Fatal(w.Code, w.Body)
	}
	if !reflect.DeepEqual(seen, []int{80, 443, 22, 23, 53}) {
		t.Fatal(seen)
	}
	if w = response(s, makePost()); w.Code != 429 {
		t.Fatal(w.Code, w.Body)
	}
}
func TestConnectionChangesAbortAndStillCooldown(t *testing.T) {
	s := testHandler()
	routes, attempts := 0, 0
	s.route = func(context.Context) (target, error) {
		routes++
		x := mockTarget()
		if routes > 1 {
			x.profile = "changed"
		}
		return x, nil
	}
	s.dial = func(context.Context, target, int) (time.Duration, error) { attempts++; return 0, nil }
	makePost := func() *http.Request {
		return request(s, "POST", "/api/audit", "http://"+s.host, s.token, s.scope(mockTarget()))
	}
	if w := response(s, makePost()); w.Code != 409 || attempts != 1 {
		t.Fatal(w.Code, w.Body, attempts)
	}
	if w := response(s, makePost()); w.Code != 429 || attempts != 1 {
		t.Fatal(w.Code, w.Body, attempts)
	}
}
func TestNotPublicAndTie(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "8.8.8.8", "169.254.1.1", "100.64.0.1", "::1", "fc00::1"} {
		if homeIP(netip.MustParseAddr(ip)) {
			t.Fatal(ip)
		}
	}
	if _, ok := chooseRow([]routeRow{{Gateway: "192.168.1.1", Metric: 1}, {Gateway: "10.0.0.1", Metric: 1}}); ok {
		t.Fatal("accepted ambiguous route")
	}
	if r, ok := chooseRow([]routeRow{{Gateway: "192.168.1.1", Metric: 2}, {Gateway: "10.0.0.1", Metric: 1}}); !ok || r.Gateway != "10.0.0.1" {
		t.Fatal(r)
	}
}
func TestWiFiParsers(t *testing.T) {
	n := linuxWiFi("*:home\\:5G:78:WPA2 WPA3\n:home\\:5G:85:WPA2 WPA3\n:guest\\\\wifi:31:--\n::34:WPA2\n")
	if len(n) != 2 || n[0].SSID != "home:5G" || n[0].Signal != 85 || !n[0].Active || n[1].SSID != "guest\\wifi" || n[1].Security != "OPEN" {
		t.Fatal(n)
	}
	n = windowsWiFi("SSID 1 : Network One\r\n Authentication : WPA3-Personal\r\n BSSID 1 : 01\r\n Signal : 80%\r\n BSSID 2 : 01\r\n Signal : 63%\r\n SSID 2 : <img src=x>\r\n Signal : 50%\r\n")
	if len(n) != 2 || n[0].SSID != "Network One" || n[0].Signal != 80 || n[0].Security != "WPA3-Personal" || n[1].SSID != "<img src=x>" {
		t.Fatal(n)
	}
	if p := wifiProfile("eth0:ethernet:connected:wired\nwlan0:wifi:connected:home\\:5G\n", "wlan0"); p != "home:5G" {
		t.Fatal(p)
	}
}
func TestEmbeddedInterface(t *testing.T) {
	s := testHandler()
	for _, path := range []string{"/", "/style.css", "/app.js", "/icon.svg", "/vazirmatn.woff2", "/font-license"} {
		w := response(s, request(s, "GET", path, "", "", ""))
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") || w.Body.Len() == 0 {
			t.Fatal(path, w.Code, w.Body.Len())
		}
	}
}
func TestDialLoopbackFixtureOnly(t *testing.T) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	a := netip.MustParseAddr("127.0.0.1")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, e = dialPort(ctx, target{ip: a, source: a}, l.Addr().(*net.TCPAddr).Port); e != nil {
		t.Fatal(e)
	}
}
