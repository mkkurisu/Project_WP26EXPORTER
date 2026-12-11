package main

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type testResolver map[string]string

func (s testResolver) GetMediaRoot(chatID string) (string, error) {
	root, ok := s[chatID]
	if !ok {
		return "", errors.New("not found")
	}
	return root, nil
}

func startTestServer(t *testing.T) *mediaServer {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "PTT-1.opus"), []byte("0123456789abcdef"), 0o644); err != nil {
		t.Fatal(err)
	}
	ms, err := newMediaServer(testResolver{"chat1": root})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ms.Close)
	return ms
}

func doGet(t *testing.T, url, rangeHdr string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rangeHdr != "" {
		req.Header.Set("Range", rangeHdr)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp, string(body)
}

func TestMediaServerTokenAndOrigin(t *testing.T) {
	ms := startTestServer(t)
	if len(ms.token) != 32 {
		t.Fatalf("token length = %d, want 32 hex chars", len(ms.token))
	}
	if !strings.HasPrefix(ms.Origin(), "http://127.0.0.1:") {
		t.Fatalf("origin not loopback: %s", ms.Origin())
	}
	base := strings.TrimSuffix(ms.Origin(), ms.token)
	for _, bad := range []string{
		base + strings.Repeat("0", 32) + "/chat1/PTT-1.opus",
		base + "/chat1/PTT-1.opus",
		strings.TrimSuffix(base, "/m/") + "/chat1/PTT-1.opus",
	} {
		resp, _ := doGet(t, bad, "")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s: expected 404, got %d", bad, resp.StatusCode)
		}
	}
}

func TestMediaServerRangeAndMIME(t *testing.T) {
	ms := startTestServer(t)
	url := ms.Origin() + "/chat1/PTT-1.opus"

	resp, body := doGet(t, url, "")
	if resp.StatusCode != http.StatusOK || body != "0123456789abcdef" {
		t.Fatalf("full GET: code=%d body=%q", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "audio/ogg; codecs=opus" {
		t.Fatalf("opus MIME = %q", ct)
	}
	if resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("missing CORS header")
	}

	resp, body = doGet(t, url, "bytes=4-7")
	if resp.StatusCode != http.StatusPartialContent || body != "4567" {
		t.Fatalf("range GET: code=%d body=%q", resp.StatusCode, body)
	}

	req, _ := http.NewRequest(http.MethodOptions, url, nil)
	opt, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	opt.Body.Close()
	if opt.StatusCode != http.StatusNoContent ||
		!strings.Contains(opt.Header.Get("Access-Control-Allow-Methods"), "OPTIONS") {
		t.Fatalf("OPTIONS preflight: code=%d", opt.StatusCode)
	}
}
