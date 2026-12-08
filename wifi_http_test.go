package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExplicitWifiRefreshRequiresGestureAndUpdatesInventory(t *testing.T) {
	s := testHandler()
	reads, refreshes := 0, 0
	s.wifi = func(context.Context) ([]wifi, error) { reads++; return nil, errOS }
	s.wifiRefresh = func(context.Context) ([]wifi, error) {
		refreshes++
		return []wifi{{SSID: "Fixture Home", Signal: 80}}, nil
	}
	s.route = func(context.Context) (target, error) { return target{}, noRoute }
	call := func(method, path, origin, token string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, request(s, method, path, origin, token, ""))
		return w
	}
	var cached dashboard
	res := call("GET", "/api/status", "", "")
	if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &cached) != nil || cached.NoticeCode != "wifi_unavailable" || cached.Gateway != "" {
		t.Fatal(res.Code, res.Body)
	}
	if reads != 1 || refreshes != 0 {
		t.Fatal("cached read initiated refresh")
	}
	for _, tc := range []struct {
		method, path, origin, token string
		want                        int
	}{
		{"GET", "/api/wifi/refresh", "", "", 405},
		{"POST", "/api/wifi/refresh", "", "", 403},
		{"POST", "/api/wifi/refresh", "http://" + s.host, "wrong", 403},
		{"POST", "/api/wifi/refresh?host=private.invalid", "http://" + s.host, s.token, 400},
		{"POST", "/api/settings/location", "http://" + s.host, "wrong", 403},
		{"GET", "/api/settings/location", "", "", 405},
		{"POST", "/api/settings/location?uri=arbitrary", "http://" + s.host, s.token, 400},
	} {
		if w := call(tc.method, tc.path, tc.origin, tc.token); w.Code != tc.want {
			t.Errorf("%+v => %d (%s)", tc, w.Code, w.Body)
		}
	}
	if refreshes != 0 {
		t.Fatal("rejected requests started Wi-Fi refresh")
	}
	res = call(http.MethodPost, "/api/wifi/refresh", "http://"+s.host, s.token)
	var got dashboard
	if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &got) != nil || got.NoticeCode != "no_route" || got.Scope != "" || len(got.Networks) != 1 || got.Networks[0].SSID != "Fixture Home" {
		t.Fatal(res.Code, res.Body)
	}
	if another := call(http.MethodPost, "/api/wifi/refresh", "http://"+s.host, s.token); another.Code != 429 || refreshes != 1 {
		t.Fatal(another.Code, refreshes)
	}
}
