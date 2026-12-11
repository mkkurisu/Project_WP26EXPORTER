package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/mkkurisu/NekoParse/core/media"
)

// mediaServer is an ephemeral loopback HTTP server exposing chat media with Range support.
type mediaServer struct {
	ln      net.Listener
	srv     *http.Server
	token   string
	handler *media.Handler
}

func newMediaToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// newMediaServer binds 127.0.0.1:0 and starts serving in the background.
func newMediaServer(resolver media.RootResolver) (*mediaServer, error) {
	token, err := newMediaToken()
	if err != nil {
		return nil, fmt.Errorf("media token: %w", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("media listen: %w", err)
	}
	ms := &mediaServer{ln: ln, token: token, handler: media.NewHandler(resolver)}
	ms.srv = &http.Server{Handler: ms, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := ms.srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("media server:", err)
		}
	}()
	return ms, nil
}

// Origin returns the tokenized base URL; media lives at <origin>/<chatID>/<filename>.
func (m *mediaServer) Origin() string {
	return "http://" + m.ln.Addr().String() + "/m/" + m.token
}

func setCORS(h http.Header) {
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	h.Set("Access-Control-Allow-Headers", "Range")
	h.Set("Access-Control-Expose-Headers", "Content-Range, Content-Length, Accept-Ranges")
}

func (m *mediaServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rest, ok := strings.CutPrefix(r.URL.Path, "/m/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	token, tail, ok := strings.Cut(rest, "/")
	if !ok || subtle.ConstantTimeCompare([]byte(token), []byte(m.token)) != 1 {
		http.NotFound(w, r)
		return
	}
	setCORS(w.Header())
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	r2 := r.Clone(r.Context())
	r2.URL.Path = "/" + tail
	r2.URL.RawPath = ""
	m.handler.ServeHTTP(w, r2)
}

// InvalidateChat evicts cached media roots for a deleted chat.
func (m *mediaServer) InvalidateChat(chatID string) {
	m.handler.InvalidateChat(chatID)
}

// Close gracefully shuts down the server.
func (m *mediaServer) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = m.srv.Shutdown(ctx)
}
