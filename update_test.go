package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type updaterRoundTrip func(*http.Request) (*http.Response, error)

func (f updaterRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func sampleUpdateArchive(t *testing.T, data []byte, name string) []byte {
	t.Helper()
	var b bytes.Buffer
	writeErr := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	if runtime.GOOS == "windows" {
		w := zip.NewWriter(&b)
		f, e := w.Create(name)
		writeErr(e)
		_, e = f.Write(data)
		writeErr(e)
		writeErr(w.Close())
	} else {
		gz, e := gzip.NewWriterLevel(&b, gzip.BestSpeed)
		writeErr(e)
		w := tar.NewWriter(gz)
		writeErr(w.WriteHeader(&tar.Header{Name: name, Mode: 0700, Typeflag: tar.TypeReg, Size: int64(len(data))}))
		_, e = w.Write(data)
		writeErr(e)
		writeErr(w.Close())
		writeErr(gz.Close())
	}
	return b.Bytes()
}

func sampleRelease(tag, asset string, raw []byte) updateRelease {
	return updateRelease{
		Tag: tag, URL: updateRepoWeb + "/releases/tag/" + tag,
		Assets: []releaseAsset{{Name: asset, State: "uploaded", Size: int64(len(raw)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(raw)), URL: updateRepoWeb + "/releases/download/" + tag + "/" + asset}},
	}
}
func updateResponse(req *http.Request, code int, b []byte) *http.Response {
	return &http.Response{Request: req, StatusCode: code, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(b)), ContentLength: int64(len(b))}
}
func TestUpdateCandidateGuards(t *testing.T) {
	c, ok := parseUpdateVersion("0.2.0")
	if !ok {
		t.Fatal("valid current version rejected")
	}
	asset := "khaneh-net-windows-amd64.zip"
	good := sampleRelease("v0.2.1", asset, []byte("fixture"))
	draft := sampleRelease("v100.1.1", asset, []byte("fixture"))
	draft.Draft = true
	wrongRepo := sampleRelease("v1.0.0", asset, []byte("fixture"))
	wrongRepo.Assets[0].URL = strings.ReplaceAll(wrongRepo.Assets[0].URL, "/kavianpcx/", "/other/")
	noDigest := sampleRelease("v1.0.1", asset, []byte("fixture"))
	noDigest.Assets[0].Digest = ""
	wrongTag := sampleRelease("v1.0.2", asset, []byte("fixture"))
	wrongTag.URL = updateRepoWeb + "/releases/tag/v1.0.3"
	duplicate := sampleRelease("v1.0.3", asset, []byte("fixture"))
	duplicate.Assets = append(duplicate.Assets, duplicate.Assets[0])
	malformed := sampleRelease("v1.0.4-rc.01", asset, []byte("fixture"))
	above := selectUpdate([]updateRelease{draft, wrongRepo, noDigest, wrongTag, duplicate, malformed, sampleRelease("v0.1.0", asset, []byte("fixture")), sampleRelease("v0.2.0", asset, []byte("fixture")), good}, c, asset)
	if above == nil || above.tag != "v0.2.1" {
		t.Fatalf("got %#v, want 0.2.1", above)
	}
	for _, x := range []struct {
		a, b string
		want bool
	}{
		{"v0.9.9", "v0.10.0", false}, {"v1.0.0", "v1.0.0-rc.5", true}, {"v1.0.0-rc.10", "v1.0.0-rc.2", true},
		{"v1.0.0-rc", "v1.0.0-rc.0", false}, {"v1.0.0-2", "v1.0.0-a", false}, {"v1.0.0-rc.2", "v1.0.0", false},
	} {
		a, aok := parseUpdateVersion(x.a)
		b, bok := parseUpdateVersion(x.b)
		if !aok || !bok || a.greater(b) != x.want {
			t.Fatalf("bad comparison: %+v", x)
		}
	}
}
func TestUpdateRedirectGuards(t *testing.T) {
	for _, x := range []struct {
		url     string
		allowed bool
	}{
		{"https://release-assets.githubusercontent.com/github-production-release-asset/1488912649/8f210ab?x=y", true},
		{"https://objects.githubusercontent.com/github-production-release-asset-2e65be/1488912649/asset", true},
		{"http://release-assets.githubusercontent.com/github-production-release-asset/1488912649/asset", false},
		{"https://release-assets.githubusercontent.com/github-production-release-asset/1/asset", false},
		{"https://release-assets.githubusercontent.com.invalid/github-production-release-asset/1488912649/asset", false},
		{"https://release-assets.githubusercontent.com:443/github-production-release-asset/1488912649/asset", false},
		{"https://user@release-assets.githubusercontent.com/github-production-release-asset/1488912649/asset", false},
		{"https://release-assets.githubusercontent.com/github-production-release-asset/1488912649/%61sset", false},
		{"https://release-assets.githubusercontent.com/github-production-release-asset/1488912649/../2", false},
	} {
		req, e := http.NewRequest(http.MethodGet, x.url, nil)
		if e != nil {
			t.Fatal(e)
		}
		if allowed := updateRedirect(req, nil) == nil; allowed != x.allowed {
			t.Errorf("%s allowed: %v", x.url, allowed)
		}
	}
}
func TestVerifiedStageDoesNotModifyRunningBinary(t *testing.T) {
	asset, name, ok := updatePlatform(runtime.GOOS, runtime.GOARCH)
	if !ok {
		t.Skip("no supported portable format")
	}
	self, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	exe, e := os.ReadFile(self)
	if e != nil {
		t.Fatal(e)
	}
	raw := sampleUpdateArchive(t, exe, name)
	r := sampleRelease("v0.2.1", asset, raw)
	idx, e := json.Marshal([]updateRelease{r})
	if e != nil {
		t.Fatal(e)
	}
	u := newUpdater("0.2.0")
	corrupted := true
	dlCalls := 0
	u.metadata = &http.Client{Transport: updaterRoundTrip(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != updateReleases {
			t.Fatalf("metadata URL: %s", req.URL)
		}
		return updateResponse(req, http.StatusOK, idx), nil
	})}
	u.download = &http.Client{Transport: updaterRoundTrip(func(req *http.Request) (*http.Response, error) {
		dlCalls++
		if req.URL.String() != r.Assets[0].URL {
			t.Fatalf("download URL: %s", req.URL)
		}
		b := raw
		if corrupted {
			b = append([]byte{}, raw...)
			b[0] ^= 1
		}
		return updateResponse(req, http.StatusOK, b), nil
	})}
	if _, e = u.Stage(context.Background()); e != updateNoCandidate || dlCalls != 0 {
		t.Fatalf("stage before check: %v,%d", e, dlCalls)
	}
	info, e := u.Check(context.Background())
	if e != nil || !info.Available || info.Latest != "0.2.1" || dlCalls != 0 {
		t.Fatalf("check: %+v, %v, %d", info, e, dlCalls)
	}
	if staged, e := u.Stage(context.Background()); e != updateInvalidAsset || staged.Path != "" {
		t.Fatalf("corrupted stage: %+v, %v", staged, e)
	}
	corrupted = false
	stage, e := u.Stage(context.Background())
	if e != nil || !stage.Started || stage.Version != "0.2.1" || !filepath.IsAbs(stage.Path) || stage.Path == self {
		t.Fatalf("verified stage: %+v, %v", stage, e)
	}
	defer os.RemoveAll(filepath.Dir(stage.Path))
	got, e := os.ReadFile(stage.Path)
	if e != nil || !bytes.Equal(got, exe) {
		t.Fatalf("unexpected staged bytes, err %v", e)
	}
	old, e := os.ReadFile(self)
	if e != nil || !bytes.Equal(old, exe) {
		t.Fatalf("existing executable changed, err %v", e)
	}
	if _, e := u.Stage(context.Background()); e != updateNoCandidate || dlCalls != 2 {
		t.Fatalf("duplicate install was not gated: %v, %d", e, dlCalls)
	}
}
func TestUpdateArchiveRejectsUnexpectedMember(t *testing.T) {
	_, name, ok := updatePlatform(runtime.GOOS, runtime.GOARCH)
	if !ok {
		t.Skip("no supported portable format")
	}
	raw := sampleUpdateArchive(t, []byte("harmless test"), "unrelated.txt")
	if _, e := updateExecutable(raw, runtime.GOOS, name); e != updateInvalidAsset {
		t.Fatalf("archive accepted unexpected entry: %v", e)
	}
	raw = sampleUpdateArchive(t, []byte("not an executable"), name)
	if _, e := updateExecutable(raw, runtime.GOOS, name); e != updateInvalidAsset {
		t.Fatalf("archive accepted faux executable: %v", e)
	}
}
