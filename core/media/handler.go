package media

import (
	"errors"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// RootResolver resolves the media directory for a chat ID.
type RootResolver interface {
	GetMediaRoot(chatID string) (string, error)
}

var explicitMIME = map[string]string{
	".opus": "audio/ogg; codecs=opus",
	".ogg":  "audio/ogg",
	".oga":  "audio/ogg",
	".webp": "image/webp",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".bmp":  "image/bmp",
	".avif": "image/avif",
	".heic": "image/heic",
	".heif": "image/heif",
	".mp4":  "video/mp4",
	".m4v":  "video/mp4",
	".mov":  "video/quicktime",
	".webm": "video/webm",
	".mkv":  "video/x-matroska",
	".3gp":  "video/3gpp",
	".mp3":  "audio/mpeg",
	".m4a":  "audio/mp4",
	".aac":  "audio/aac",
	".wav":  "audio/wav",
	".flac": "audio/flac",
	".amr":  "audio/amr",
	".pdf":  "application/pdf",
}

// Handler serves local chat media files at /<chatID>/<filename> with HTTP Range support.
type Handler struct {
	resolver  RootResolver
	mu        sync.RWMutex
	rootCache map[string]string
}

// NewHandler creates a traversal-safe HTTP Range media handler.
func NewHandler(resolver RootResolver) *Handler {
	return &Handler{
		resolver:  resolver,
		rootCache: make(map[string]string),
	}
}

// InvalidateChat evicts a cached media root (e.g. on chat deletion).
func (h *Handler) InvalidateChat(chatID string) {
	h.mu.Lock()
	delete(h.rootCache, chatID)
	h.mu.Unlock()
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	chatID, filename, ok := parseMediaPath(r.URL.Path)
	if !ok {
		http.Error(w, "invalid media path", http.StatusBadRequest)
		return
	}

	root, err := h.resolveRoot(chatID)
	if err != nil {
		http.Error(w, "chat not found", http.StatusNotFound)
		return
	}

	targetPath, ok := safeJoinFile(root, filename)
	if !ok {
		http.Error(w, "invalid media path", http.StatusBadRequest)
		return
	}

	f, err := os.Open(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.Error(w, "media not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to open media", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.Error(w, "media not found", http.StatusNotFound)
		return
	}

	if ct := detectMIME(filename); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeContent(w, r, filename, info.ModTime(), f)
}

func (h *Handler) resolveRoot(chatID string) (string, error) {
	h.mu.RLock()
	root, cached := h.rootCache[chatID]
	h.mu.RUnlock()
	if cached {
		return root, nil
	}

	root, err := h.resolver.GetMediaRoot(chatID)
	if err != nil {
		return "", err
	}
	h.mu.Lock()
	h.rootCache[chatID] = root
	h.mu.Unlock()
	return root, nil
}

func parseMediaPath(rawPath string) (chatID, filename string, ok bool) {
	if strings.ContainsRune(rawPath, '\\') || strings.ContainsRune(rawPath, '\x00') {
		return "", "", false
	}
	trimmed := strings.TrimPrefix(rawPath, "/")
	parts := strings.Split(trimmed, "/")
	if len(parts) != 2 {
		return "", "", false
	}
	chatID, filename = parts[0], parts[1]
	if !isSafeSegment(chatID) || !isSafeSegment(filename) {
		return "", "", false
	}
	return chatID, filename, true
}

func isSafeSegment(seg string) bool {
	if seg == "" || seg == "." || seg == ".." || strings.Contains(seg, "..") {
		return false
	}
	return !strings.ContainsAny(seg, `/\:`)
}

func safeJoinFile(root, filename string) (string, bool) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", false
	}
	target := filepath.Join(absRoot, filepath.Base(filename))
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return absTarget, true
}

func detectMIME(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if ct, ok := explicitMIME[ext]; ok {
		return ct
	}
	return mime.TypeByExtension(ext)
}
