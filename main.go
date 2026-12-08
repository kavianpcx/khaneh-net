package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed web/* OFL-Vazirmatn.txt
var assets embed.FS

type wifi struct {
	SSID         string `json:"ssid"`
	Signal       int    `json:"signal"`
	Security     string `json:"security"`
	Active       bool   `json:"active"`
	Channel      int    `json:"channel"`
	Band         string `json:"band"`
	FrequencyMHz int    `json:"frequency_mhz"`
	APs          int    `json:"aps"`
}
type target struct {
	ip, source      netip.Addr
	device, profile string
}
type port struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
	State  string `json:"state"`
	MS     int64  `json:"ms"`
}
type dashboard struct {
	Networks   []wifi `json:"networks"`
	Gateway    string `json:"gateway"`
	Notice     string `json:"notice"`
	NoticeCode string `json:"notice_code"`
	Scope      string `json:"scope"`
	Token      string `json:"token"`
}
type report struct {
	Gateway string `json:"gateway"`
	Ports   []port `json:"ports"`
}
type server struct {
	host, token     string
	route           func(context.Context) (target, error)
	wifi            func(context.Context) ([]wifi, error)
	wifiRefresh     func(context.Context) ([]wifi, error)
	wifiRefreshMu   sync.Mutex
	lastWiFiRefresh time.Time
	dial            func(context.Context, target, int) (time.Duration, error)
	mu              sync.Mutex
	busy            bool
	nextAudit       time.Time
	prefs           *prefsStore
	updater         updateProvider
	updateMu        sync.Mutex
	lastStaged      string
	lastUpdateCheck time.Time
}

var noRoute = errors.New("دروازهٔ خصوصی روی اتصال فعال وای‌فای پیدا نشد. ابتدا به وای‌فای خانه وصل شوید و VPN را بررسی کنید.")
var errOS = errors.New("خواندن فهرست وای‌فای ممکن نشد. مجوز مکان ویندوز یا NetworkManager لینوکس را بررسی کنید.")

func dialPort(ctx context.Context, t target, p int) (time.Duration, error) {
	d := &net.Dialer{Timeout: 450 * time.Millisecond, LocalAddr: &net.TCPAddr{IP: net.IP(t.source.AsSlice())}}
	start := time.Now()
	c, e := d.DialContext(ctx, "tcp4", fmt.Sprintf("%s:%d", t.ip, p))
	if e == nil {
		c.Close()
	}
	return time.Since(start), e
}
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; connect-src 'self'; img-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	ip, _, e := net.SplitHostPort(r.RemoteAddr)
	if e != nil || ip != "127.0.0.1" || r.Host != s.host {
		http.Error(w, "Forbidden", 403)
		return
	}
	origin := r.Header.Get("Origin")
	if (origin != "" && origin != "http://"+s.host) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "Forbidden", 403)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	switch r.URL.Path {
	case "/", "/style.css", "/app.js", "/icon.svg", "/vazirmatn.woff2":
		if r.Method != "GET" {
			http.Error(w, "Method not allowed", 405)
			return
		}
		file := strings.TrimPrefix(r.URL.Path, "/")
		if file == "" {
			file = "index.html"
		}
		data, e := fs.ReadFile(assets, "web/"+file)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", map[string]string{".html": "text/html; charset=utf-8", ".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".svg": "image/svg+xml", ".woff2": "font/woff2"}[filepath.Ext(file)])
		w.Write(data)
	case "/font-license":
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", 405)
			return
		}
		doc, err := fs.ReadFile(assets, "OFL-Vazirmatn.txt")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write(doc)
	case "/api/settings", "/api/settings/language", "/api/settings/location", "/api/update/check", "/api/update/install", "/api/update/open-folder":
		s.serveSettings(w, r)
	case "/api/status":
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		reply(w, http.StatusOK, s.collectDashboard(ctx, s.wifi))
	case "/api/wifi/refresh":
		if r.Method != http.MethodPost {
			apiError(w, http.StatusMethodNotAllowed, "invalid_request")
			return
		}
		if origin != "http://"+s.host || s.token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Khaneh-Token")), []byte(s.token)) != 1 {
			apiError(w, http.StatusForbidden, "forbidden")
			return
		}
		if r.ContentLength != 0 || len(r.TransferEncoding) != 0 || r.URL.RawQuery != "" {
			apiError(w, http.StatusBadRequest, "invalid_request")
			return
		}
		if !s.wifiRefreshMu.TryLock() {
			apiError(w, http.StatusTooManyRequests, "wifi_refresh_busy")
			return
		}
		defer s.wifiRefreshMu.Unlock()
		now := time.Now()
		if now.Sub(s.lastWiFiRefresh) < 4*time.Second {
			w.Header().Set("Retry-After", "4")
			apiError(w, http.StatusTooManyRequests, "wifi_refresh_busy")
			return
		}
		s.lastWiFiRefresh = now
		reply(w, http.StatusOK, s.collectDashboard(ctx, s.wifiRefresh))
	case "/api/audit", "/api/audit/live":
		live := r.URL.Path == "/api/audit/live"
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", 405)
			return
		}
		if origin != "http://"+s.host || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Khaneh-Token")), []byte(s.token)) != 1 {
			http.Error(w, "Forbidden", 403)
			return
		}
		// No request payload or user-supplied host/ports accepted.
		if r.ContentLength != 0 || len(r.TransferEncoding) != 0 || r.URL.RawQuery != "" {
			http.Error(w, "Unexpected parameters", 400)
			return
		}
		begin := time.Now()
		s.mu.Lock()
		allowed := !s.busy && !begin.Before(s.nextAudit)
		if allowed {
			s.busy = true
			s.nextAudit = begin.Add(15 * time.Second)
		}
		s.mu.Unlock()
		if !allowed {
			w.Header().Set("Retry-After", "15")
			reply(w, 429, map[string]string{"code": "audit_busy", "error": "برای بررسی دوباره، دست‌کم ۱۵ ثانیه از شروع نوبت قبلی صبر کن."})
			return
		}
		defer func() { s.mu.Lock(); s.busy = false; s.mu.Unlock() }()

		t, e := s.route(ctx)
		if e != nil || !homeIP(t.ip) || !homeIP(t.source) {
			reply(w, 409, map[string]string{"code": "no_route", "error": noRoute.Error()})
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Khaneh-Scope")), []byte(s.scope(t))) != 1 {
			reply(w, 409, map[string]string{"code": "stale_scope", "error": "اتصال فعلی با پیش‌نمایش یکسان نیست؛ فهرست را تازه کنید."})
			return
		}
		result := report{Gateway: t.ip.String(), Ports: []port{
			{Number: 80, Name: "HTTP"}, {Number: 443, Name: "HTTPS"}, {Number: 22, Name: "SSH"}, {Number: 23, Name: "Telnet"}, {Number: 53, Name: "DNS (TCP)"},
		}}
		emit := func(event map[string]any) bool {
			if !live {
				return true
			}
			if ctx.Err() != nil && event["type"] != "error" {
				return false
			}
			if json.NewEncoder(w).Encode(event) != nil {
				return false
			}
			return http.NewResponseController(w).Flush() == nil
		}
		fail := func(status int, code, message string) {
			if live {
				emit(map[string]any{"type": "error", "code": code})
				return
			}
			reply(w, status, map[string]string{"code": code, "error": message})
		}
		if live {
			w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
			if !emit(map[string]any{"type": "start", "gateway": result.Gateway, "total": len(result.Ports)}) {
				return
			}
		}
		for i := range result.Ports {
			if i != 0 {
				select {
				case <-ctx.Done():
					fail(504, "audit_timeout", "مهلت بررسی تمام شد.")
					return
				case <-time.After(300 * time.Millisecond):
				}
				actual, e := s.route(ctx)
				if e != nil || actual != t {
					fail(409, "route_changed", "اتصال شبکه عوض شد؛ بررسی متوقف شد.")
					return
				}
			}
			if ctx.Err() != nil {
				fail(504, "audit_timeout", "مهلت بررسی تمام شد.")
				return
			}
			p := &result.Ports[i]
			dur, e := s.dial(ctx, t, p.Number)
			switch {
			case e == nil:
				p.State = "open"
				p.MS = dur.Milliseconds()
			case refused(e):
				p.State = "refused"
			default:
				p.State = "unknown"
			}
			if ctx.Err() != nil {
				fail(504, "audit_timeout", "مهلت بررسی تمام شد.")
				return
			}
			if !emit(map[string]any{"type": "port", "port": *p}) {
				return
			}
		}
		if live {
			emit(map[string]any{"type": "done"})
			return
		}
		reply(w, 200, result)
	default:
		http.NotFound(w, r)
	}
}

// Keep Wi-Fi inventory errors separate from private-gateway availability.
func (s *server) collectDashboard(ctx context.Context, inventory func(context.Context) ([]wifi, error)) dashboard {
	result := dashboard{Networks: []wifi{}, Token: s.token}
	if inventory != nil {
		nets, err := inventory(ctx)
		if len(nets) > 0 {
			result.Networks = nets
		}
		if err != nil {
			result.NoticeCode = wifiErrorCode(err)
			result.Notice = err.Error()
		} else if len(nets) == 0 {
			result.NoticeCode = "wifi_none"
		}
	} else {
		result.NoticeCode = "wifi_unavailable"
	}
	if s.route != nil {
		gateway, err := s.route(ctx)
		if err == nil {
			result.Gateway = gateway.ip.String()
			result.Scope = s.scope(gateway)
		} else if result.NoticeCode == "" {
			result.NoticeCode = "no_route"
			result.Notice = err.Error()
		}
	}
	return result
}
func (s *server) scope(t target) string {
	m := hmac.New(sha256.New, []byte(s.token))
	fmt.Fprintf(m, "%s|%s|%q|%q", t.ip, t.source, t.device, t.profile)
	return hex.EncodeToString(m.Sum(nil))
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func homeIP(a netip.Addr) bool { return a.Is4() && a.IsPrivate() }
func main() {
	if len(os.Args) > 2 || (len(os.Args) == 2 && os.Args[1] != "--no-browser") {
		fmt.Fprintln(os.Stderr, "Usage: khaneh-net [--no-browser]")
		os.Exit(2)
	}
	token := make([]byte, 32)
	if _, e := rand.Read(token); e != nil {
		panic(e)
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	s := &server{host: l.Addr().String(), token: hex.EncodeToString(token), route: findRoute, wifi: findWiFi, wifiRefresh: findWiFiRefresh, dial: dialPort, prefs: defaultStore(), updater: newUpdater(appVersion)}
	url := "http://" + s.host
	h := &http.Server{Handler: s, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 100 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	if len(os.Args) == 2 {
		fmt.Println("Khaneh Net •", url)
		if e = h.Serve(l); e != nil && !errors.Is(e, http.ErrServerClosed) {
			panic(e)
		}
		return
	}
	go func() { _ = h.Serve(l) }()
	defer h.Close()
	if e := runDesktop(url); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
