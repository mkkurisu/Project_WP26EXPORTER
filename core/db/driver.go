package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// SQLiteDriverName identifies the registered pure-Go SQLite driver.
const SQLiteDriverName = "sqlite"

func openSQLite(dbPath string) (*sql.DB, error) {
	conn, err := sql.Open(SQLiteDriverName, dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)
	if _, err := conn.Exec(`
		PRAGMA journal_mode = WAL;
		PRAGMA synchronous = NORMAL;
		PRAGMA foreign_keys = ON;
		PRAGMA busy_timeout = 5000;
	`); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("init sqlite pragmas: %w", err)
	}
	return conn, nil
}
