package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/mkkurisu/NekoParse/core/models"
)

const msgSelectSQL = `
SELECT m.id, m.chat_id, m.seq_id, m.timestamp_ms, m.date_key, m.sender_id,
       p.name, m.body, m.media_filename, m.media_type, m.is_starred, m.is_system,
       m.is_edited, m.is_deleted, m.is_empty_placeholder
FROM messages m
LEFT JOIN participants p ON p.id = m.sender_id`

func scanMessageRow(row rowScanner) (models.MessageRecord, error) {
	var m models.MessageRecord
	var senderID sql.NullInt64
	var senderName, mediaFile, mediaType sql.NullString
	var starred, sys, edited, deleted, empty int
	err := row.Scan(
		&m.ID, &m.ChatID, &m.SeqID, &m.TimestampMs, &m.DateKey, &senderID,
		&senderName, &m.Body, &mediaFile, &mediaType,
		&starred, &sys, &edited, &deleted, &empty,
	)
	if err != nil {
		return m, err
	}
	if senderID.Valid {
		v := senderID.Int64
		m.SenderID = &v
	}
	if senderName.Valid {
		v := senderName.String
		m.SenderName = &v
	}
	if mediaFile.Valid {
		v := mediaFile.String
		m.MediaFilename = &v
	}
	if mediaType.Valid {
		if mt, ok := models.ParseMediaType(mediaType.String); ok {
			m.MediaType = &mt
		}
	}
	m.IsStarred = starred != 0
	m.IsSystem = sys != 0
	m.IsEdited = edited != 0
	m.IsDeleted = deleted != 0
	m.IsEmptyPlaceholder = empty != 0
	return m, nil
}

func (d *Database) queryMessages(query string, args ...any) ([]models.MessageRecord, error) {
	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.MessageRecord, 0)
	for rows.Next() {
		m, err := scanMessageRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func reverseMessages(items []models.MessageRecord) {
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
}

// GetMessagesPage fetches keyset-paginated messages in ascending seq_id order.
func (d *Database) GetMessagesPage(chatID string, q models.PageQuery) (models.PageResult, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	limit := models.NormalizePageSize(q.PageSize)
	var totalCount int64
	err := d.conn.QueryRow(`SELECT message_count FROM chats WHERE id = ?`, chatID).Scan(&totalCount)
	if errors.Is(err, sql.ErrNoRows) {
		return models.PageResult{}, fmt.Errorf("chat %s: %w", chatID, ErrNotFound)
	}
	if err != nil {
		return models.PageResult{}, err
	}

	var msgs []models.MessageRecord
	switch q.Mode {
	case models.PageOldest:
		msgs, err = d.queryMessages(msgSelectSQL+` WHERE m.chat_id = ? ORDER BY m.seq_id ASC LIMIT ?`, chatID, limit)
	case models.PageBefore:
		msgs, err = d.queryMessages(msgSelectSQL+` WHERE m.chat_id = ? AND m.seq_id < ? ORDER BY m.seq_id DESC LIMIT ?`, chatID, q.AnchorSeq, limit)
		reverseMessages(msgs)
	case models.PageAfter:
		msgs, err = d.queryMessages(msgSelectSQL+` WHERE m.chat_id = ? AND m.seq_id > ? ORDER BY m.seq_id ASC LIMIT ?`, chatID, q.AnchorSeq, limit)
	case models.PageAround:
		half := max(limit/2, 1)
		msgs, err = d.queryMessages(msgSelectSQL+` WHERE m.chat_id = ? AND m.seq_id <= ? ORDER BY m.seq_id DESC LIMIT ?`, chatID, q.AnchorSeq, half)
		if err == nil {
			reverseMessages(msgs)
			rem := max(limit-len(msgs), 1)
			var after []models.MessageRecord
			after, err = d.queryMessages(msgSelectSQL+` WHERE m.chat_id = ? AND m.seq_id > ? ORDER BY m.seq_id ASC LIMIT ?`, chatID, q.AnchorSeq, rem)
			if err == nil {
				msgs = append(msgs, after...)
			}
		}
	default:
		msgs, err = d.queryMessages(msgSelectSQL+` WHERE m.chat_id = ? ORDER BY m.seq_id DESC LIMIT ?`, chatID, limit)
		reverseMessages(msgs)
	}
	if err != nil {
		return models.PageResult{}, err
	}

	var hasBefore, hasAfter bool
	if len(msgs) > 0 {
		if err := d.conn.QueryRow(
			`SELECT EXISTS(SELECT 1 FROM messages WHERE chat_id = ? AND seq_id < ?)`,
			chatID, msgs[0].SeqID,
		).Scan(&hasBefore); err != nil {
			return models.PageResult{}, err
		}
		if err := d.conn.QueryRow(
			`SELECT EXISTS(SELECT 1 FROM messages WHERE chat_id = ? AND seq_id > ?)`,
			chatID, msgs[len(msgs)-1].SeqID,
		).Scan(&hasAfter); err != nil {
			return models.PageResult{}, err
		}
	}

	return models.PageResult{
		Messages:      msgs,
		HasMoreBefore: hasBefore,
		HasMoreAfter:  hasAfter,
		TotalCount:    totalCount,
	}, nil
}
