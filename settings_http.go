package main

import (
	"context"
	"crypto/subtle"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func apiError(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]string{"code": code, "error": code})
}

func (s *server) serveSettings(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/settings" {
		if r.Method != "GET" || r.URL.RawQuery != "" {
			apiError(w, 405, "invalid_request")
			return
		}
		reply(w, 200, map[string]string{"language": s.prefs.language(), "version": appVersion, "token": s.token, "platform": runtime.GOOS})
		return
	}
	if r.Method != "POST" {
		apiError(w, 405, "invalid_request")
		return
	}
	if r.Header.Get("Origin") != "http://"+s.host || s.token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Khaneh-Token")), []byte(s.token)) != 1 {
		apiError(w, 403, "forbidden")
		return
	}
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		apiError(w, 400, "invalid_request")
		return
	}
	if r.URL.Path == "/api/settings/language" {
		q, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(q) != 1 || len(q["language"]) != 1 || !allowedLanguage(q.Get("language")) {
			apiError(w, 400, "invalid_language")
			return
		}
		if s.prefs.save(q.Get("language")) != nil {
			apiError(w, 500, "settings_save_failed")
			return
		}
		reply(w, 200, map[string]string{"language": q.Get("language")})
		return
	}
	if r.URL.RawQuery != "" {
		apiError(w, 400, "invalid_request")
		return
	}
	if r.URL.Path == "/api/settings/location" {
		if runtime.GOOS != "windows" {
			apiError(w, http.StatusNotImplemented, "location_unavailable")
			return
		}
		if err := openLocationSettings(); err != nil {
			apiError(w, http.StatusInternalServerError, "location_open_failed")
			return
		}
		reply(w, http.StatusOK, map[string]bool{"opened": true})
		return
	}
	if s.updater == nil {
		apiError(w, 503, "update_unsupported")
		return
	}
	if !s.updateMu.TryLock() {
		apiError(w, 429, "update_busy")
		return
	}
	defer s.updateMu.Unlock()
	switch r.URL.Path {
	case "/api/update/check":
		// Avoid repeated requests even from another tab showing the local API.
		now := time.Now()
		if now.Sub(s.lastUpdateCheck) < 3*time.Second {
			apiError(w, 429, "update_busy")
			return
		}
		s.lastUpdateCheck = now
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		info, err := s.updater.Check(ctx)
		if err != nil {
			apiError(w, 502, updateErrorCode(err))
			return
		}
		reply(w, 200, info)
	case "/api/update/install":
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		staged, err := s.updater.Stage(ctx)
		if err != nil {
			apiError(w, 502, updateErrorCode(err))
			return
		}
		s.lastStaged = staged.Path
		reply(w, 200, staged)
	case "/api/update/open-folder":
		if s.lastStaged == "" || !filepath.IsAbs(s.lastStaged) {
			apiError(w, 409, "update_not_checked")
			return
		}
		if st, err := os.Lstat(s.lastStaged); err != nil || !st.Mode().IsRegular() {
			apiError(w, 409, "update_open_failed")
			return
		}
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "windows":
			cmd = exec.Command("explorer.exe", filepath.Dir(s.lastStaged))
		case "linux":
			cmd = exec.Command("xdg-open", filepath.Dir(s.lastStaged))
		default:
			apiError(w, 503, "update_open_failed")
			return
		}
		if err := cmd.Start(); err != nil {
			apiError(w, 500, "update_open_failed")
			return
		}
		go cmd.Wait()
		reply(w, 200, map[string]bool{"opened": true})
	default:
		apiError(w, 404, "invalid_request")
	}
}
