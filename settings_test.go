package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsPersistAcrossServerInstances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prefs", "settings.json")
	s := testHandler()
	s.prefs = &prefsStore{path: path}
	get := func(s *server) string {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, request(s, "GET", "/api/settings", "", "", ""))
		var got map[string]string
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || got["version"] != appVersion || got["token"] != s.token {
			t.Fatalf("GET settings: %d %s", w.Code, w.Body)
		}
		return got["language"]
	}
	if get(s) != "en" {
		t.Fatal("default language")
	}
	for _, tc := range []struct {
		query, origin, token string
		want                 int
	}{
		{"language=en", "", "", 403},
		{"language=en", "http://" + s.host, "wrong", 403},
		{"language=de", "http://" + s.host, s.token, 400},
		{"language=fa&language=en", "http://" + s.host, s.token, 400},
		{"language=en&dest=x", "http://" + s.host, s.token, 400},
		{"language=fa", "http://" + s.host, s.token, 200},
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, request(s, "POST", "/api/settings/language?"+tc.query, tc.origin, tc.token, ""))
		if w.Code != tc.want {
			t.Errorf("%+v => %d (%s)", tc, w.Code, w.Body)
		}
	}
	restarted := testHandler()
	restarted.prefs = &prefsStore{path: path}
	if get(restarted) != "fa" {
		t.Fatal("did not persist")
	}
	if err := os.WriteFile(path, []byte(`{"language":"not-allowed"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if get(restarted) != "en" {
		t.Fatal("invalid setting should recover")
	}
}

type stubUpdate struct{ checks, stages int }

func (s *stubUpdate) Check(context.Context) (updateInfo, error) {
	s.checks++
	return updateInfo{Current: appVersion, Latest: "0.2.1", Available: true}, nil
}
func (s *stubUpdate) Stage(context.Context) (stagedUpdate, error) {
	s.stages++
	return stagedUpdate{Started: true, Version: "0.2.1", Path: "not-a-real-executable"}, nil
}

func TestUpdateHTTPRejectsCrossOriginAndUserTargets(t *testing.T) {
	s := testHandler()
	u := &stubUpdate{}
	s.updater = u
	for _, path := range []string{"/api/update/check", "/api/update/install", "/api/update/open-folder"} {
		for _, tc := range []struct {
			method, path, origin, token, body string
			want                              int
		}{
			{http.MethodGet, path, "", "", "", 405},
			{http.MethodPost, path, "http://wrong.example", s.token, "", 403},
			{http.MethodPost, path, "http://" + s.host, "wrong", "", 403},
			{http.MethodPost, path + "?url=http://wrong.example", "http://" + s.host, s.token, "", 400},
			{http.MethodPost, path, "http://" + s.host, s.token, "{}", 400},
		} {
			r := request(s, tc.method, tc.path, tc.origin, tc.token, "")
			if tc.body != "" {
				r.Body = ioReadCloser{strings.NewReader(tc.body)}
				r.ContentLength = int64(len(tc.body))
			}
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("%+v => %d %s", tc, w.Code, w.Body)
			}
		}
	}
	if u.checks != 0 || u.stages != 0 {
		t.Fatal("unauthorized upstream action")
	}
	for _, p := range []string{"/api/update/check", "/api/update/install"} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, request(s, http.MethodPost, p, "http://"+s.host, s.token, ""))
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
	}
	if u.checks != 1 || u.stages != 1 {
		t.Fatal("authorized workflow not reached")
	}
}

type ioReadCloser struct{ *strings.Reader }

func (ioReadCloser) Close() error { return nil }
