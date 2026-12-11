package media

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

type staticResolver map[string]string

func (s staticResolver) GetMediaRoot(chatID string) (string, error) {
	root, ok := s[chatID]
	if !ok {
		return "", errors.New("not found")
	}
	return root, nil
}

func TestMediaHandlerRangeMIMEAndTraversal(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "AUD-1.opus"), []byte("0123456789abcdef"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "STK-1.webp"), []byte("webpdata"), 0o644); err != nil {
		t.Fatal(err)
	}

	h := NewHandler(staticResolver{"chat1": root})

	// 200 + explicit .opus MIME
	req := httptest.NewRequest(http.MethodGet, "/chat1/AUD-1.opus", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "audio/ogg; codecs=opus" {
		t.Fatalf("opus 200/MIME failed: code=%d ct=%q", rec.Code, rec.Header().Get("Content-Type"))
	}

	// .webp MIME
	reqWebp := httptest.NewRequest(http.MethodGet, "/chat1/STK-1.webp", nil)
	recWebp := httptest.NewRecorder()
	h.ServeHTTP(recWebp, reqWebp)
	if recWebp.Code != http.StatusOK || recWebp.Header().Get("Content-Type") != "image/webp" {
		t.Fatalf("webp MIME failed: code=%d ct=%q", recWebp.Code, recWebp.Header().Get("Content-Type"))
	}

	// 206 Partial Content
	reqRange := httptest.NewRequest(http.MethodGet, "/chat1/AUD-1.opus", nil)
	reqRange.Header.Set("Range", "bytes=2-5")
	recRange := httptest.NewRecorder()
	h.ServeHTTP(recRange, reqRange)
	if recRange.Code != http.StatusPartialContent || recRange.Body.String() != "2345" {
		t.Fatalf("range 206 failed: code=%d body=%q", recRange.Code, recRange.Body.String())
	}

	// 416 Range Not Satisfiable
	reqBadRange := httptest.NewRequest(http.MethodGet, "/chat1/AUD-1.opus", nil)
	reqBadRange.Header.Set("Range", "bytes=999-1005")
	recBadRange := httptest.NewRecorder()
	h.ServeHTTP(recBadRange, reqBadRange)
	if recBadRange.Code != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("expected 416, got %d", recBadRange.Code)
	}

	// Traversal -> 400
	for _, badPath := range []string{"/chat1/../secret.txt", "/chat1/sub/file.jpg", "/../AUD-1.opus"} {
		reqTrav := httptest.NewRequest(http.MethodGet, badPath, nil)
		recTrav := httptest.NewRecorder()
		h.ServeHTTP(recTrav, reqTrav)
		if recTrav.Code != http.StatusBadRequest {
			t.Fatalf("traversal %q expected 400, got %d", badPath, recTrav.Code)
		}
	}

	// Missing -> 404
	reqMiss := httptest.NewRequest(http.MethodGet, "/chat1/missing.jpg", nil)
	recMiss := httptest.NewRecorder()
	h.ServeHTTP(recMiss, reqMiss)
	if recMiss.Code != http.StatusNotFound {
		t.Fatalf("missing expected 404, got %d", recMiss.Code)
	}
}
