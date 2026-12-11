package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mkkurisu/NekoParse/core/models"
)

type rowScanner interface {
	Scan(dest ...any) error
}

func scanChatRow(row rowScanner) (models.ChatRecord, error) {
	var c models.ChatRecord
	var selfID, lastRead sql.NullInt64
	err := row.Scan(&c.ID, &c.Title, &c.MediaRootPath, &selfID, &lastRead, &c.MessageCount, &c.CreatedAtMs)
	if err != nil {
		return c, err
	}
	if selfID.Valid {
		v := selfID.Int64
		c.SelfParticipantID = &v
	}
	if lastRead.Valid {
		v := lastRead.Int64
		c.LastReadSeqID = &v
	}
	return c, nil
}

// ListChats returns all chats ordered newest-imported first.
func (d *Database) ListChats() ([]models.ChatRecord, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	rows, err := d.conn.Query(`
		SELECT id, title, media_root_path, self_participant_id, last_read_seq_id, message_count, created_at_ms
		FROM chats ORDER BY created_at_ms DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.ChatRecord, 0)
	for rows.Next() {
		c, err := scanChatRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetChat returns one chat record by ID.
func (d *Database) GetChat(chatID string) (models.ChatRecord, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	row := d.conn.QueryRow(`
		SELECT id, title, media_root_path, self_participant_id, last_read_seq_id, message_count, created_at_ms
		FROM chats WHERE id = ?`, chatID)
	c, err := scanChatRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return c, fmt.Errorf("chat %s: %w", chatID, ErrNotFound)
	}
	return c, err
}

// ListParticipants returns all participants of a chat ordered by message count descending.
func (d *Database) ListParticipants(chatID string) ([]models.Participant, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	rows, err := d.conn.Query(`
		SELECT id, chat_id, name, message_count
		FROM participants WHERE chat_id = ?
		ORDER BY message_count DESC, name ASC`, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.Participant, 0)
	for rows.Next() {
		var p models.Participant
		if err := rows.Scan(&p.ID, &p.ChatID, &p.Name, &p.MessageCount); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// SetSelfParticipant updates self_participant_id (nil clears the selection).
func (d *Database) SetSelfParticipant(chatID string, participantID *int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if participantID != nil {
		var exists int64
		err := d.conn.QueryRow(
			`SELECT id FROM participants WHERE id = ? AND chat_id = ?`,
			*participantID, chatID,
		).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("participant %d does not belong to chat %s", *participantID, chatID)
		}
		if err != nil {
			return err
		}
	}

	var val any
	if participantID != nil {
		val = *participantID
	}
	res, err := d.conn.Exec(`UPDATE chats SET self_participant_id = ? WHERE id = ?`, val, chatID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("chat %s: %w", chatID, ErrNotFound)
	}
	return nil
}

// SetLastReadSeq updates last_read_seq_id (nil clears it).
func (d *Database) SetLastReadSeq(chatID string, seqID *int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	var val any
	if seqID != nil {
		val = *seqID
	}
	res, err := d.conn.Exec(`UPDATE chats SET last_read_seq_id = ? WHERE id = ?`, val, chatID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("chat %s: %w", chatID, ErrNotFound)
	}
	return nil
}

// DeleteChat removes a chat, its messages, participants, and FTS5 rows, and deletes
// media_root_path ONLY if it resides strictly inside managedChatsDir.
func (d *Database) DeleteChat(chatID, managedChatsDir string) error {
	d.mu.Lock()
	var mediaRoot string
	err := d.conn.QueryRow(`SELECT media_root_path FROM chats WHERE id = ?`, chatID).Scan(&mediaRoot)
	if errors.Is(err, sql.ErrNoRows) {
		d.mu.Unlock()
		return fmt.Errorf("chat %s: %w", chatID, ErrNotFound)
	}
	if err != nil {
		d.mu.Unlock()
		return err
	}

	tx, err := d.conn.Begin()
	if err != nil {
		d.mu.Unlock()
		return err
	}
	if _, err := tx.Exec(`DROP TRIGGER IF EXISTS messages_ad;`); err != nil {
		_ = tx.Rollback()
		d.mu.Unlock()
		return err
	}
	if _, err := tx.Exec(
		`INSERT INTO messages_fts(messages_fts, rowid, body) SELECT 'delete', id, body FROM messages WHERE chat_id = ?`,
		chatID,
	); err != nil {
		_ = tx.Rollback()
		d.mu.Unlock()
		return err
	}
	for _, q := range []string{
		`DELETE FROM messages WHERE chat_id = ?`,
		`DELETE FROM participants WHERE chat_id = ?`,
		`DELETE FROM chats WHERE id = ?`,
	} {
		if _, err := tx.Exec(q, chatID); err != nil {
			_ = tx.Rollback()
			d.mu.Unlock()
			return err
		}
	}
	if _, err := tx.Exec(ftsTriggersDDL); err != nil {
		_ = tx.Rollback()
		d.mu.Unlock()
		return err
	}
	if err := tx.Commit(); err != nil {
		d.mu.Unlock()
		return err
	}
	d.mu.Unlock()

	if isManagedSubdir(mediaRoot, managedChatsDir) {
		_ = os.RemoveAll(mediaRoot)
	}
	return nil
}

func isManagedSubdir(target, managedRoot string) bool {
	if strings.TrimSpace(target) == "" || strings.TrimSpace(managedRoot) == "" {
		return false
	}
	absRoot, err1 := filepath.Abs(managedRoot)
	absTarget, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return false
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return !filepath.IsAbs(rel)
}
