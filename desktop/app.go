package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"sync"

	"github.com/mkkurisu/NekoParse/core/db"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// PlatformInfo describes the host OS and the tokenized loopback media origin.
type PlatformInfo struct {
	OS          string `json:"os"`
	MediaOrigin string `json:"mediaOrigin"`
}

// App is the Wails-bound backend facade over the shared Go core.
type App struct {
	ctx      context.Context
	mu       sync.Mutex
	database *db.Database
	chatsDir string
	media    *mediaServer
	initErr  error
}

// NewApp creates an uninitialized App; resources are opened in startup.
func NewApp() *App {
	return &App{}
}

func appDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "NekoParse"), nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.mu.Lock()
	defer a.mu.Unlock()
	a.initErr = a.openResources()
	if a.initErr != nil {
		fmt.Println("startup:", a.initErr)
	}
}

func (a *App) openResources() error {
	dir, err := appDataDir()
	if err != nil {
		return fmt.Errorf("config dir: %w", err)
	}
	chatsDir := filepath.Join(dir, "chats")
	if err := os.MkdirAll(chatsDir, 0o755); err != nil {
		return fmt.Errorf("create chats dir: %w", err)
	}
	database, err := db.Open(filepath.Join(dir, "nekoparse.db"))
	if err != nil {
		return err
	}
	ms, err := newMediaServer(database)
	if err != nil {
		_ = database.Close()
		return err
	}
	a.database, a.chatsDir, a.media = database, chatsDir, ms
	return nil
}

func (a *App) shutdown(_ context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.media != nil {
		a.media.Close()
		a.media = nil
	}
	if a.database != nil {
		_ = a.database.Close()
		a.database = nil
	}
}

func (a *App) requireDB() (*db.Database, string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.initErr != nil {
		return nil, "", a.initErr
	}
	if a.database == nil {
		return nil, "", errors.New("database is not initialized")
	}
	return a.database, a.chatsDir, nil
}

// GetPlatformInfo returns the OS name and media server origin.
func (a *App) GetPlatformInfo() PlatformInfo {
	a.mu.Lock()
	defer a.mu.Unlock()
	info := PlatformInfo{OS: goruntime.GOOS}
	if a.media != nil {
		info.MediaOrigin = a.media.Origin()
	}
	return info
}

// PickZipFile opens a native file dialog filtered to ZIP archives.
func (a *App) PickZipFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Filters: []runtime.FileFilter{{DisplayName: "*.zip", Pattern: "*.zip"}},
	})
}

// PickFolder opens a native directory dialog.
func (a *App) PickFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{})
}

// ExitApp quits the application.
func (a *App) ExitApp() {
	runtime.Quit(a.ctx)
}
