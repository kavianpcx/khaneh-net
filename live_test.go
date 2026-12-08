package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestLiveAuditFlushesBeforeLaterResult(t *testing.T) {
	s := testHandler()
	unblock := make(chan struct{})
	defer close(unblock)
	var calls atomic.Int32
	s.dial = func(ctx context.Context, _ target, _ int) (time.Duration, error) {
		if calls.Add(1) >= 2 {
			select {
			case <-ctx.Done():
				return 0, ctx.Err()
			case <-unblock:
			}
		}
		return time.Millisecond, nil
	}
	appURL := httptest.NewUnstartedServer(s)
	s.host = appURL.Listener.Addr().String()
	appURL.Start()
	defer appURL.Close()
	req, err := http.NewRequest(http.MethodPost, appURL.URL+"/api/audit/live", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", appURL.URL)
	req.Header.Set("X-Khaneh-Token", s.token)
	req.Header.Set("X-Khaneh-Scope", s.scope(mockTarget()))
	client := appURL.Client()
	client.Timeout = 2 * time.Second
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/x-ndjson; charset=utf-8" {
		t.Fatal(res.Status, res.Header)
	}
	d := json.NewDecoder(res.Body)
	for _, want := range []string{"start", "port"} {
		var event map[string]any
		if err := d.Decode(&event); err != nil || event["type"] != want {
			t.Fatalf("expected early %s, got %v (%v)", want, event, err)
		}
	}
	if calls.Load() > 2 {
		t.Fatal("later probe was not blocked")
	}
}

func TestLiveAuditStopsOnRouteChange(t *testing.T) {
	s := testHandler()
	calls := 0
	s.route = func(context.Context) (target, error) {
		calls++
		if calls > 1 {
			return target{}, noRoute
		}
		return mockTarget(), nil
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, request(s, http.MethodPost, "/api/audit/live", "http://"+s.host, s.token, s.scope(mockTarget())))
	d := json.NewDecoder(w.Body)
	for _, want := range []string{"start", "port", "error"} {
		var event map[string]any
		if err := d.Decode(&event); err != nil || event["type"] != want {
			t.Fatal(want, event, err)
		}
		if want == "error" && event["code"] != "route_changed" {
			t.Fatal(event)
		}
	}
	w = httptest.NewRecorder()
	s.ServeHTTP(w, request(s, http.MethodPost, "/api/audit/live", "http://"+s.host, "wrong", ""))
	if w.Code != 403 {
		t.Fatal("unauthorized live audit")
	}
}
