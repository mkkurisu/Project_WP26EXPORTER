package db

import (
	"fmt"
	"time"
)

// Finish commits the final batch, recreates indexes, populates FTS5 in one query, and restores pragmas.
func (bw *BulkWriter) Finish() (BulkResult, error) {
	if bw.closed {
		return BulkResult{}, nil
	}
	bw.closed = true
	defer bw.db.mu.Unlock()

	finStart := time.Now()
	if err := bw.closeBatchTx(true); err != nil {
		bw.cleanupFailedLocked()
		return BulkResult{}, fmt.Errorf("commit final bulk batch: %w", err)
	}
	if err := bw.updateCounts(); err != nil {
		bw.cleanupFailedLocked()
		return BulkResult{}, err
	}
	if _, err := bw.db.conn.Exec(`
		CREATE INDEX IF NOT EXISTS idx_messages_chat_date ON messages(chat_id, date_key, seq_id);
		CREATE INDEX IF NOT EXISTS idx_messages_chat_media ON messages(chat_id, media_type, seq_id);
	`); err != nil {
		bw.cleanupFailedLocked()
		return BulkResult{}, fmt.Errorf("recreate indexes: %w", err)
	}
	bw.insertDur += time.Since(finStart)

	ftsStart := time.Now()
	if _, err := bw.db.conn.Exec(
		`INSERT INTO messages_fts(rowid, body) SELECT id, body FROM messages WHERE chat_id = ?`,
		bw.chatID,
	); err != nil {
		bw.cleanupFailedLocked()
		return BulkResult{}, fmt.Errorf("bulk fts populate: %w", err)
	}
	ftsDur := time.Since(ftsStart)

	if err := bw.db.restoreAfterBulk(); err != nil {
		return BulkResult{}, err
	}
	return BulkResult{
		MessageCount:     bw.seqID,
		ParticipantCount: len(bw.participants),
		DBInsertDuration: bw.insertDur,
		FTSDuration:      ftsDur,
	}, nil
}

func (bw *BulkWriter) updateCounts() error {
	tx, err := bw.db.conn.Begin()
	if err != nil {
		return fmt.Errorf("begin counts tx: %w", err)
	}
	if _, err := tx.Exec(`UPDATE chats SET message_count = ? WHERE id = ?`, bw.seqID, bw.chatID); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("update chat count: %w", err)
	}
	stmt, err := tx.Prepare(`UPDATE participants SET message_count = ? WHERE id = ?`)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("prepare participant count: %w", err)
	}
	for _, st := range bw.participants {
		if _, err := stmt.Exec(st.count, st.id); err != nil {
			_ = stmt.Close()
			_ = tx.Rollback()
			return fmt.Errorf("update participant count: %w", err)
		}
	}
	_ = stmt.Close()
	return tx.Commit()
}

// Abort rolls back an incomplete bulk import and restores indexes, triggers, and pragmas.
func (bw *BulkWriter) Abort() {
	if bw.closed {
		return
	}
	bw.closed = true
	defer bw.db.mu.Unlock()
	_ = bw.closeBatchTx(false)
	bw.cleanupFailedLocked()
}

func (bw *BulkWriter) cleanupFailedLocked() {
	_, _ = bw.db.conn.Exec(`DELETE FROM messages WHERE chat_id = ?`, bw.chatID)
	_, _ = bw.db.conn.Exec(`DELETE FROM participants WHERE chat_id = ?`, bw.chatID)
	_, _ = bw.db.conn.Exec(`DELETE FROM chats WHERE id = ?`, bw.chatID)
	_ = bw.db.restoreAfterBulk()
}

func (d *Database) restoreAfterBulk() error {
	if _, err := d.conn.Exec(`
		CREATE INDEX IF NOT EXISTS idx_messages_chat_date ON messages(chat_id, date_key, seq_id);
		CREATE INDEX IF NOT EXISTS idx_messages_chat_media ON messages(chat_id, media_type, seq_id);
	`); err != nil {
		return fmt.Errorf("restore indexes: %w", err)
	}
	if _, err := d.conn.Exec(ftsTriggersDDL); err != nil {
		return fmt.Errorf("restore fts triggers: %w", err)
	}
	if _, err := d.conn.Exec(`PRAGMA synchronous = NORMAL;`); err != nil {
		return fmt.Errorf("restore synchronous pragma: %w", err)
	}
	return nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
