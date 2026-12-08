package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"debug/elf"
	"debug/pe"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	updateRepoWeb       = "https://github.com/kavianpcx/khaneh-net"
	updateReleases      = "https://api.github.com/repos/kavianpcx/khaneh-net/releases?per_page=30"
	maxUpdateArchive    = 32 << 20
	maxUpdateExecutable = 24 << 20
	maxUpdateExpanded   = 40 << 20
	maxUpdateIndex      = 2 << 20
)

type updateInfo struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
}

type stagedUpdate struct {
	Started bool   `json:"started"`
	Version string `json:"version"`
	Path    string `json:"path"`
}

type releaseAsset struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
	URL    string `json:"browser_download_url"`
}

type updateRelease struct {
	Tag        string         `json:"tag_name"`
	URL        string         `json:"html_url"`
	Draft      bool           `json:"draft"`
	Prerelease bool           `json:"prerelease"`
	Assets     []releaseAsset `json:"assets"`
}

type updateCandidate struct {
	version versionParts
	tag     string
	asset   releaseAsset
	digest  [sha256.Size]byte
}

type updater struct {
	version, system, arch string
	metadata, download    *http.Client
	mu                    sync.Mutex
	candidate             *updateCandidate
	expires               time.Time
	staging               bool
}

type updaterError string

func (e updaterError) Error() string { return string(e) }

const (
	updateOffline      updaterError = "update_offline"
	updateNoCandidate  updaterError = "update_no_candidate"
	updateInvalidAsset updaterError = "update_invalid_asset"
	updateStageFailed  updaterError = "update_stage_failed"
	updateUnsupported  updaterError = "update_unsupported"
	updateBusy         updaterError = "update_busy"
)

func updateErrorCode(err error) string {
	var code updaterError
	if errors.As(err, &code) {
		return string(code)
	}
	return string(updateStageFailed)
}

func newUpdater(version string) *updater {
	tr := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout: 8 * time.Second, ResponseHeaderTimeout: 10 * time.Second,
		IdleConnTimeout: 30 * time.Second,
	}
	return &updater{
		version: version, system: runtime.GOOS, arch: runtime.GOARCH,
		metadata: &http.Client{Transport: tr, Timeout: 12 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }},
		download: &http.Client{Transport: tr, Timeout: 45 * time.Second, CheckRedirect: updateRedirect},
	}
}

func updateRedirect(req *http.Request, via []*http.Request) error {
	u := req.URL
	if len(via) >= 4 || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Fragment != "" {
		return errors.New("release redirect rejected")
	}
	// The production redirect carries the immutable repository ID.
	if u.Host == "release-assets.githubusercontent.com" || u.Host == "objects.githubusercontent.com" {
		for _, prefix := range []string{
			"/github-production-release-asset/1488912649/",
			"/github-production-release-asset-2e65be/1488912649/",
		} {
			if strings.HasPrefix(u.Path, prefix) && len(u.Path) > len(prefix) &&
				!strings.Contains(u.Path[len(prefix):], "/") && u.RawPath == "" {
				return nil
			}
		}
	}
	return errors.New("release redirect rejected")
}

type versionParts struct {
	nums   [3]uint64
	suffix []string
}

var versionPattern = regexp.MustCompile(`^v?(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)

func parseUpdateVersion(s string) (versionParts, bool) {
	var p versionParts
	if len(s) > 80 {
		return p, false
	}
	m := versionPattern.FindStringSubmatch(s)
	if m == nil {
		return p, false
	}
	for i := range p.nums {
		p.nums[i], _ = strconv.ParseUint(m[i+1], 10, 64)
	}
	if m[4] != "" {
		p.suffix = strings.Split(m[4], ".")
		for _, id := range p.suffix {
			if numericID(id) && len(id) > 1 && id[0] == '0' {
				return versionParts{}, false
			}
		}
	}
	return p, true
}

func numericID(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s != ""
}

func (p versionParts) greater(q versionParts) bool {
	for i := range p.nums {
		if p.nums[i] != q.nums[i] {
			return p.nums[i] > q.nums[i]
		}
	}
	if len(p.suffix) == 0 {
		return len(q.suffix) > 0
	}
	if len(q.suffix) == 0 {
		return false
	}
	for i, s := range p.suffix {
		if i >= len(q.suffix) {
			return true
		}
		t := q.suffix[i]
		if s == t {
			continue
		}
		ns, nt := numericID(s), numericID(t)
		if ns && nt {
			if len(s) != len(t) {
				return len(s) > len(t)
			}
			return s > t
		}
		if ns != nt {
			return !ns
		}
		return s > t
	}
	return false
}

func updatePlatform(system, arch string) (asset, executable string, ok bool) {
	if arch != "amd64" {
		return "", "", false
	}
	switch system {
	case "windows":
		return "khaneh-net-windows-amd64.zip", "Khaneh-Net.exe", true
	case "linux":
		return "khaneh-net-linux-amd64.tar.gz", "khaneh-net", true
	}
	return "", "", false
}

func selectUpdate(index []updateRelease, current versionParts, assetName string) *updateCandidate {
	var best *updateCandidate
	for _, r := range index {
		// This project currently labels plain vX.Y.Z releases as GitHub
		// prereleases. This updater intentionally follows both release types,
		// but only strictly newer tags. Drafts are never considered.
		v, ok := parseUpdateVersion(r.Tag)
		if !ok || r.Draft || !strings.HasPrefix(r.Tag, "v") || !v.greater(current) || r.URL != updateRepoWeb+"/releases/tag/"+r.Tag {
			continue
		}
		var a releaseAsset
		matches := 0
		for _, asset := range r.Assets {
			if asset.Name == assetName {
				a = asset
				matches++
			}
		}
		if matches != 1 || a.URL != updateRepoWeb+"/releases/download/"+r.Tag+"/"+assetName ||
			a.State != "uploaded" || a.Size <= 0 || a.Size > maxUpdateArchive || !strings.HasPrefix(a.Digest, "sha256:") {
			continue
		}
		d, e := hex.DecodeString(strings.TrimPrefix(a.Digest, "sha256:"))
		if e != nil || len(d) != sha256.Size {
			continue
		}
		if best == nil || v.greater(best.version) {
			var digest [sha256.Size]byte
			copy(digest[:], d)
			best = &updateCandidate{version: v, tag: r.Tag, asset: a, digest: digest}
		}
	}
	return best
}

func (u *updater) Check(ctx context.Context) (updateInfo, error) {
	result := updateInfo{Current: u.version}
	asset, _, ok := updatePlatform(u.system, u.arch)
	current, vOK := parseUpdateVersion(u.version)
	if !ok || !vOK {
		return result, updateUnsupported
	}
	u.mu.Lock()
	if u.staging {
		u.mu.Unlock()
		return result, updateBusy
	}
	u.candidate = nil
	u.mu.Unlock()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, updateReleases, nil)
	if err != nil {
		return result, updateOffline
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Khaneh-Net")
	resp, err := u.metadata.Do(req)
	if err != nil {
		return result, updateOffline
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return result, updateOffline
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxUpdateIndex+1))
	if err != nil || len(raw) > maxUpdateIndex {
		return result, updateInvalidAsset
	}
	var index []updateRelease
	if err = json.Unmarshal(raw, &index); err != nil || index == nil || len(index) > 30 {
		return result, updateInvalidAsset
	}
	candidate := selectUpdate(index, current, asset)
	if candidate != nil {
		result.Available = true
		result.Latest = strings.TrimPrefix(candidate.tag, "v")
		u.mu.Lock()
		u.candidate = candidate
		u.expires = time.Now().Add(10 * time.Minute)
		u.mu.Unlock()
	}
	return result, nil
}

func (u *updater) Stage(ctx context.Context) (stagedUpdate, error) {
	var result stagedUpdate
	_, name, ok := updatePlatform(u.system, u.arch)
	if !ok {
		return result, updateUnsupported
	}
	u.mu.Lock()
	if u.staging {
		u.mu.Unlock()
		return result, updateBusy
	}
	c := u.candidate
	if c == nil || time.Now().After(u.expires) {
		u.mu.Unlock()
		return result, updateNoCandidate
	}
	u.staging = true
	u.mu.Unlock()
	defer func() { u.mu.Lock(); u.staging = false; u.mu.Unlock() }()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.asset.URL, nil)
	if err != nil {
		return result, updateInvalidAsset
	}
	req.Header.Set("User-Agent", "Khaneh-Net")
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := u.download.Do(req)
	if err != nil {
		return result, updateOffline
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength >= 0 && resp.ContentLength != c.asset.Size {
		return result, updateInvalidAsset
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, c.asset.Size+1))
	if err != nil || int64(len(raw)) != c.asset.Size || sha256.Sum256(raw) != c.digest {
		return result, updateInvalidAsset
	}

	executable, err := updateExecutable(raw, u.system, name)
	if err != nil {
		return result, updateInvalidAsset
	}
	path, err := stageExecutable(executable, c.tag, name)
	if err != nil {
		return result, updateStageFailed
	}
	u.mu.Lock()
	u.candidate = nil
	u.mu.Unlock()
	return stagedUpdate{Started: true, Version: strings.TrimPrefix(c.tag, "v"), Path: path}, nil
}

func updateExecutable(archive []byte, system, name string) ([]byte, error) {
	var out []byte
	var expanded int64
	seen := map[string]bool{}
	validMember := func(n string, size int64) bool {
		if (n != name && n != "README.md" && n != "LICENSE") || seen[n] || size < 0 {
			return false
		}
		if n == name && (size == 0 || size > maxUpdateExecutable) || n != name && size > 1<<20 {
			return false
		}
		expanded += size
		seen[n] = true
		return expanded <= maxUpdateExpanded
	}
	if system == "windows" {
		z, e := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if e != nil || len(z.File) > 3 {
			return nil, updateInvalidAsset
		}
		for _, f := range z.File {
			if f.UncompressedSize64 > maxUpdateExpanded || !f.Mode().IsRegular() || !validMember(f.Name, int64(f.UncompressedSize64)) {
				return nil, updateInvalidAsset
			}
			if f.Name != name {
				continue
			}
			r, e := f.Open()
			if e != nil {
				return nil, updateInvalidAsset
			}
			out, e = io.ReadAll(io.LimitReader(r, int64(f.UncompressedSize64)+1))
			r.Close()
			if e != nil || len(out) != int(f.UncompressedSize64) {
				return nil, updateInvalidAsset
			}
		}
		if len(out) == 0 {
			return nil, updateInvalidAsset
		}
		p, e := pe.NewFile(bytes.NewReader(out))
		if e != nil {
			return nil, updateInvalidAsset
		}
		_, is64 := p.OptionalHeader.(*pe.OptionalHeader64)
		if p.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || !is64 || p.Characteristics&pe.IMAGE_FILE_DLL != 0 {
			return nil, updateInvalidAsset
		}
	} else if system == "linux" {
		gz, e := gzip.NewReader(bytes.NewReader(archive))
		if e != nil {
			return nil, updateInvalidAsset
		}
		defer gz.Close()
		tr := tar.NewReader(io.LimitReader(gz, maxUpdateExpanded))
		for {
			h, e := tr.Next()
			if e == io.EOF {
				break
			}
			if e != nil || h.Typeflag != tar.TypeReg || !validMember(h.Name, h.Size) {
				return nil, updateInvalidAsset
			}
			if h.Name != name {
				continue
			}
			out, e = io.ReadAll(io.LimitReader(tr, h.Size+1))
			if e != nil || int64(len(out)) != h.Size {
				return nil, updateInvalidAsset
			}
		}
		if len(out) == 0 {
			return nil, updateInvalidAsset
		}
		x, e := elf.NewFile(bytes.NewReader(out))
		if e != nil || x.Machine != elf.EM_X86_64 || x.Class != elf.ELFCLASS64 || (x.Type != elf.ET_EXEC && x.Type != elf.ET_DYN) {
			return nil, updateInvalidAsset
		}
	} else {
		return nil, updateUnsupported
	}
	return out, nil
}

func stageExecutable(executable []byte, tag, name string) (path string, err error) {
	dir, e := os.MkdirTemp("", "Khaneh-Net-"+tag+"-")
	if e != nil {
		return "", e
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir)
		}
	}()
	path = filepath.Join(dir, name)
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if e != nil {
		return "", e
	}
	_, writeErr := f.Write(executable)
	syncErr := f.Sync()
	closeErr := f.Close()
	if e = errors.Join(writeErr, syncErr, closeErr); e != nil {
		return "", e
	}
	return path, nil
}
