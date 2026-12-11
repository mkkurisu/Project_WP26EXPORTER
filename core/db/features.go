package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/mkkurisu/NekoParse/core/models"
)

// ListAvailableDates returns message counts grouped by YYYY-MM-DD ascending.
func (d *Database) ListAvailableDates(chatID string) ([]models.DateCount, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	rows, err := d.conn.Query(`
		SELECT date_key, MIN(seq_id), COUNT(*)
		FROM messages WHERE chat_id = ?
		GROUP BY date_key ORDER BY date_key ASC`, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.DateCount, 0)
	for rows.Next() {
		var dc models.DateCount
		if err := rows.Scan(&dc.DateKey, &dc.FirstSeqID, &dc.Count); err != nil {
			return nil, err
		}
		out = append(out, dc)
	}
	return out, rows.Err()
}

// GetFirstSeqForDate returns the first seq_id matching a YYYY-MM-DD date_key.
func (d *Database) GetFirstSeqForDate(chatID, dateKey string) (*int64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	var seq int64
	err := d.conn.QueryRow(
		`SELECT seq_id FROM messages WHERE chat_id = ? AND date_key = ? ORDER BY seq_id ASC LIMIT 1`,
		chatID, dateKey,
	).Scan(&seq)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &seq, nil
}

// ToggleStar flips is_starred for a message and returns the new state.
func (d *Database) ToggleStar(messageID int64) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	var starred int
	err := d.conn.QueryRow(
		`UPDATE messages SET is_starred = 1 - is_starred WHERE id = ? RETURNING is_starred`,
		messageID,
	).Scan(&starred)
	if errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("message %d: %w", messageID, ErrNotFound)
	}
	if err != nil {
		return false, err
	}
	return starred != 0, nil
}

// ListStarredMessages returns starred messages newest first.
func (d *Database) ListStarredMessages(chatID string, limit, offset int) ([]models.MessageRecord, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if limit <= 0 {
		limit = 50
	}
	return d.queryMessages(
		msgSelectSQL+` WHERE m.chat_id = ? AND m.is_starred = 1 ORDER BY m.seq_id DESC LIMIT ? OFFSET ?`,
		chatID, limit, max(offset, 0),
	)
}

// ListMediaGallery returns paginated media filtered by optional GalleryCategory.
func (d *Database) ListMediaGallery(chatID string, category *models.GalleryCategory, limit, offset int) (models.GalleryPage, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if limit <= 0 {
		limit = 48
	}
	offset = max(offset, 0)

	var total int64
	var items []models.MessageRecord
	var err error

	switch {
	case category != nil && *category == models.MediaSticker:
		err = d.conn.QueryRow(
			`SELECT COUNT(DISTINCT media_filename) FROM messages WHERE chat_id = ? AND media_filename IS NOT NULL AND media_type = 'sticker'`,
			chatID,
		).Scan(&total)
		if err == nil {
			items, err = d.queryMessages(msgSelectSQL+`
				WHERE m.id IN (
					SELECT MAX(id) FROM messages
					WHERE chat_id = ? AND media_filename IS NOT NULL AND media_type = 'sticker'
					GROUP BY media_filename
				) ORDER BY m.seq_id DESC LIMIT ? OFFSET ?`, chatID, limit, offset)
		}
	case category != nil:
		err = d.conn.QueryRow(
			`SELECT COUNT(*) FROM messages WHERE chat_id = ? AND media_filename IS NOT NULL AND media_type = ?`,
			chatID, string(*category),
		).Scan(&total)
		if err == nil {
			items, err = d.queryMessages(
				msgSelectSQL+` WHERE m.chat_id = ? AND m.media_filename IS NOT NULL AND m.media_type = ? ORDER BY m.seq_id DESC LIMIT ? OFFSET ?`,
				chatID, string(*category), limit, offset,
			)
		}
	default:
		err = d.conn.QueryRow(
			`SELECT COUNT(*) FROM messages WHERE chat_id = ? AND media_filename IS NOT NULL`,
			chatID,
		).Scan(&total)
		if err == nil {
			items, err = d.queryMessages(
				msgSelectSQL+` WHERE m.chat_id = ? AND m.media_filename IS NOT NULL ORDER BY m.seq_id DESC LIMIT ? OFFSET ?`,
				chatID, limit, offset,
			)
		}
	}
	if err != nil {
		return models.GalleryPage{}, err
	}

	return models.GalleryPage{
		Items:   items,
		Total:   total,
		HasMore: int64(offset+len(items)) < total,
	}, nil
}
