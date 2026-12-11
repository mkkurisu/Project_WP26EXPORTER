package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// ErrNotFound is returned when a requested chat or message does not exist.
var ErrNotFound = errors.New("not found")

// Database wraps a serialized SQLite connection with FTS5 and bulk import support.
type Database struct {
	conn *sql.DB
	mu   sync.Mutex
}

const schemaDDL = `
CREATE TABLE IF NOT EXISTS chats (
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	media_root_path TEXT NOT NULL,
	self_participant_id INTEGER,
	last_read_seq_id INTEGER,
	message_count INTEGER NOT NULL DEFAULT 0,
	created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS participants (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	chat_id TEXT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	message_count INTEGER NOT NULL DEFAULT 0,
	UNIQUE(chat_id, name)
);

CREATE TABLE IF NOT EXISTS messages (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	chat_id TEXT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
	seq_id INTEGER NOT NULL,
	timestamp_ms INTEGER NOT NULL,
	date_key TEXT NOT NULL,
	sender_id INTEGER REFERENCES participants(id) ON DELETE SET NULL,
	body TEXT NOT NULL DEFAULT '',
	media_filename TEXT,
	media_type TEXT,
	is_starred INTEGER NOT NULL DEFAULT 0,
	is_system INTEGER NOT NULL DEFAULT 0,
	is_edited INTEGER NOT NULL DEFAULT 0,
	is_deleted INTEGER NOT NULL DEFAULT 0,
	is_empty_placeholder INTEGER NOT NULL DEFAULT 0,
	UNIQUE(chat_id, seq_id)
);

CREATE INDEX IF NOT EXISTS idx_messages_chat_date ON messages(chat_id, date_key, seq_id);
CREATE INDEX IF NOT EXISTS idx_messages_chat_media ON messages(chat_id, media_type, seq_id);

CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5(
	body,
	content='messages',
	content_rowid='id',
	tokenize='unicode61'
);
`

const ftsTriggersDDL = `
CREATE TRIGGER IF NOT EXISTS messages_ai AFTER INSERT ON messages BEGIN
	INSERT INTO messages_fts(rowid, body) VALUES (new.id, new.body);
END;
CREATE TRIGGER IF NOT EXISTS messages_ad AFTER DELETE ON messages BEGIN
	INSERT INTO messages_fts(messages_fts, rowid, body) VALUES ('delete', old.id, old.body);
END;
CREATE TRIGGER IF NOT EXISTS messages_au AFTER UPDATE OF body ON messages BEGIN
	INSERT INTO messages_fts(messages_fts, rowid, body) VALUES ('delete', old.id, old.body);
	INSERT INTO messages_fts(rowid, body) VALUES (new.id, new.body);
END;
`

const dropFTSTriggersDDL = `
DROP TRIGGER IF EXISTS messages_ai;
DROP TRIGGER IF EXISTS messages_ad;
DROP TRIGGER IF EXISTS messages_au;
`

// Open opens or initializes the SQLite database at dbPath.
func Open(dbPath string) (*Database, error) {
	if dbPath != ":memory:" {
		if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create db dir: %w", err)
			}
		}
	}
	conn, err := openSQLite(dbPath)
	if err != nil {
		return nil, err
	}
	if _, err := conn.Exec(schemaDDL); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	if _, err := conn.Exec(ftsTriggersDDL); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("init fts triggers: %w", err)
	}
	return &Database{conn: conn}, nil
}

// Close closes the underlying SQLite connection.
func (d *Database) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.conn == nil {
		return nil
	}
	err := d.conn.Close()
	d.conn = nil
	return err
}

// GetMediaRoot returns the media_root_path for a chat (satisfies media.RootResolver).
func (d *Database) GetMediaRoot(chatID string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	var root string
	err := d.conn.QueryRow(`SELECT media_root_path FROM chats WHERE id = ?`, chatID).Scan(&root)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("chat %s: %w", chatID, ErrNotFound)
	}
	if err != nil {
		return "", err
	}
	return root, nil
}

// CheckFTSIntegrity runs SQLite FTS5 integrity-check (useful in tests).
func (d *Database) CheckFTSIntegrity() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err := d.conn.Exec(`INSERT INTO messages_fts(messages_fts) VALUES ('integrity-check')`)
	return err
}
