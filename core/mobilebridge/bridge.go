package mobilebridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/mkkurisu/NekoParse/core/db"
	"github.com/mkkurisu/NekoParse/core/importer"
	"github.com/mkkurisu/NekoParse/core/models"
)

// ProgressListener receives JSON-encoded models.ImportProgress payloads on Android/iOS.
type ProgressListener interface {
	OnProgress(jsonPayload string)
}

// MobileCore exposes a gomobile-bind-compatible JSON facade over the shared Go core.
type MobileCore struct {
	mu              sync.Mutex
	database        *db.Database
	managedChatsDir string
}

// NewMobileCore constructs an uninitialized MobileCore instance.
func NewMobileCore() *MobileCore {
	return &MobileCore{}
}

// Init opens the SQLite database and configures the managed chat media root directory.
func (m *MobileCore) Init(dbPath, managedChatsDir string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.database != nil {
		_ = m.database.Close()
		m.database = nil
	}
	if managedChatsDir != "" {
		if err := os.MkdirAll(managedChatsDir, 0o755); err != nil {
			return fmt.Errorf("create managed chats dir: %w", err)
		}
	}
	database, err := db.Open(dbPath)
	if err != nil {
		return err
	}
	m.database = database
	m.managedChatsDir = managedChatsDir
	return nil
}

// Close closes the database handle.
func (m *MobileCore) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.database == nil {
		return nil
	}
	err := m.database.Close()
	m.database = nil
	return err
}

func (m *MobileCore) requireDB() (*db.Database, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.database == nil {
		return nil, "", errors.New("MobileCore is not initialized")
	}
	return m.database, m.managedChatsDir, nil
}

// ImportZipPath imports a ZIP archive at zipPath and returns JSON models.ImportSummary.
func (m *MobileCore) ImportZipPath(zipPath string, listener ProgressListener) (string, error) {
	database, chatsDir, err := m.requireDB()
	if err != nil {
		return "", err
	}
	summary, err := importer.ImportZip(context.Background(), database, chatsDir, zipPath, wrapProgress(listener))
	if err != nil {
		return "", err
	}
	return marshalJSON(summary)
}

// ImportZipFD imports a ZIP archive directly from an OS file descriptor (e.g. Android ContentResolver FD).
func (m *MobileCore) ImportZipFD(fd int, size int64, sourceName string, listener ProgressListener) (string, error) {
	database, chatsDir, err := m.requireDB()
	if err != nil {
		return "", err
	}
	if fd < 0 {
		return "", errors.New("invalid file descriptor")
	}
	f := os.NewFile(uintptr(fd), sourceName)
	if f == nil {
		return "", errors.New("failed to wrap file descriptor")
	}
	defer f.Close()

	if size <= 0 {
		st, err := f.Stat()
		if err != nil {
			return "", fmt.Errorf("stat fd: %w", err)
		}
		size = st.Size()
	}
	summary, err := importer.ImportZipReader(
		context.Background(), database, chatsDir, f, size, sourceName, wrapProgress(listener),
	)
	if err != nil {
		return "", err
	}
	return marshalJSON(summary)
}

func wrapProgress(listener ProgressListener) importer.ProgressFunc {
	if listener == nil {
		return nil
	}
	return func(p models.ImportProgress) {
		if b, err := json.Marshal(p); err == nil {
			listener.OnProgress(string(b))
		}
	}
}

func marshalJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
