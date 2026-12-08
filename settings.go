package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
)

const appVersion = "0.2.1"

type appPreferences struct {
	Language string `json:"language"`
}

type prefsStore struct {
	path string
	mu   sync.Mutex
}

func allowedLanguage(language string) bool { return language == "fa" || language == "en" }

func defaultStore() *prefsStore {
	base, err := os.UserConfigDir()
	if err != nil {
		return &prefsStore{}
	}
	return &prefsStore{path: filepath.Join(base, "KhanehNet", "settings.json")}
}

func (p *prefsStore) language() string {
	if p == nil || p.path == "" {
		return "fa"
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	f, err := os.Open(p.path)
	if err != nil {
		return "fa"
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 4097))
	var v appPreferences
	if err != nil || len(b) > 4096 || json.Unmarshal(b, &v) != nil || !allowedLanguage(v.Language) {
		return "fa"
	}
	return v.Language
}

func (p *prefsStore) save(language string) error {
	if !allowedLanguage(language) || p == nil || p.path == "" {
		return errors.New("settings unavailable")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	dir := filepath.Dir(p.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	err = json.NewEncoder(f).Encode(appPreferences{Language: language})
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(name, p.path)
}

type updateProvider interface {
	Check(context.Context) (updateInfo, error)
	Stage(context.Context) (stagedUpdate, error)
}
