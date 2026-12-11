package db

import (
	"database/sql"
	"strings"

	"github.com/mkkurisu/NekoParse/core/models"
)

// SearchMessages performs FTS5 prefix search with Turkish-aware substring fallback.
func (d *Database) SearchMessages(chatID, query string, limit, offset int) (models.SearchResult, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return models.SearchResult{Items: make([]models.SearchHit, 0)}, nil
	}
	if limit <= 0 {
		limit = 50
	}
	offset = max(offset, 0)

	rawTokens := strings.Fields(trimmed)
	ftsExpr := BuildFTSQuery(trimmed)
	var ftsTotal int64
	if ftsExpr != "" {
		if err := d.conn.QueryRow(`
			SELECT COUNT(*) FROM messages_fts
			JOIN messages m ON m.id = messages_fts.rowid
			WHERE m.chat_id = ? AND messages_fts MATCH ?`,
			chatID, ftsExpr,
		).Scan(&ftsTotal); err != nil {
			return models.SearchResult{}, err
		}
	}

	needsFallback := ftsExpr == "" ||
		ftsTotal == 0 ||
		strings.ContainsAny(trimmed, "ıİ") ||
		(len(rawTokens) == 1 && ftsTotal < int64(limit))

	if !needsFallback {
		return d.searchFTSPageLocked(chatID, ftsExpr, ftsTotal, limit, offset)
	}
	return d.searchSubstringFallbackLocked(chatID, rawTokens, limit, offset)
}

func (d *Database) searchFTSPageLocked(chatID, ftsExpr string, total int64, limit, offset int) (models.SearchResult, error) {
	rows, err := d.conn.Query(`
		SELECT m.id, m.chat_id, m.seq_id, m.timestamp_ms, m.date_key, m.sender_id,
		       p.name, m.body, m.media_filename, m.media_type, m.is_starred, m.is_system,
		       m.is_edited, m.is_deleted, m.is_empty_placeholder,
		       snippet(messages_fts, 0, '[', ']', '...', 12)
		FROM messages_fts
		JOIN messages m ON m.id = messages_fts.rowid
		LEFT JOIN participants p ON p.id = m.sender_id
		WHERE m.chat_id = ? AND messages_fts MATCH ?
		ORDER BY m.seq_id DESC LIMIT ? OFFSET ?`,
		chatID, ftsExpr, limit, offset,
	)
	if err != nil {
		return models.SearchResult{}, err
	}
	defer rows.Close()

	items := make([]models.SearchHit, 0)
	for rows.Next() {
		var hit models.SearchHit
		var senderID sql.NullInt64
		var senderName, mediaFile, mediaType sql.NullString
		var starred, sys, edited, deleted, empty int
		if err := rows.Scan(
			&hit.Message.ID, &hit.Message.ChatID, &hit.Message.SeqID, &hit.Message.TimestampMs,
			&hit.Message.DateKey, &senderID, &senderName, &hit.Message.Body,
			&mediaFile, &mediaType, &starred, &sys, &edited, &deleted, &empty,
			&hit.Snippet,
		); err != nil {
			return models.SearchResult{}, err
		}
		if senderID.Valid {
			v := senderID.Int64
			hit.Message.SenderID = &v
		}
		if senderName.Valid {
			v := senderName.String
			hit.Message.SenderName = &v
		}
		if mediaFile.Valid {
			v := mediaFile.String
			hit.Message.MediaFilename = &v
		}
		if mediaType.Valid {
			if mt, ok := models.ParseMediaType(mediaType.String); ok {
				hit.Message.MediaType = &mt
			}
		}
		hit.Message.IsStarred = starred != 0
		hit.Message.IsSystem = sys != 0
		hit.Message.IsEdited = edited != 0
		hit.Message.IsDeleted = deleted != 0
		hit.Message.IsEmptyPlaceholder = empty != 0
		items = append(items, hit)
	}
	return models.SearchResult{Items: items, Total: total, HasMore: int64(offset+len(items)) < total}, rows.Err()
}

func (d *Database) searchSubstringFallbackLocked(chatID string, rawTokens []string, limit, offset int) (models.SearchResult, error) {
	foldedTerms := make([]string, 0, len(rawTokens))
	for _, tok := range rawTokens {
		if f := foldTurkishStr(tok); f != "" {
			foldedTerms = append(foldedTerms, f)
		}
	}
	if len(foldedTerms) == 0 {
		return models.SearchResult{Items: make([]models.SearchHit, 0)}, nil
	}

	rows, err := d.conn.Query(`SELECT id, body FROM messages WHERE chat_id = ? ORDER BY seq_id DESC`, chatID)
	if err != nil {
		return models.SearchResult{}, err
	}
	defer rows.Close()

	type hitRef struct {
		id      int64
		snippet string
	}
	var total int64
	pageHits := make([]hitRef, 0, limit)
	for rows.Next() {
		var id int64
		var body string
		if err := rows.Scan(&id, &body); err != nil {
			return models.SearchResult{}, err
		}
		if body == "" {
			continue
		}
		foldedBody := foldTurkishStr(body)
		allMatch := true
		for _, term := range foldedTerms {
			if !strings.Contains(foldedBody, term) {
				allMatch = false
				break
			}
		}
		if allMatch {
			idx := int(total)
			total++
			if idx >= offset && len(pageHits) < limit {
				pageHits = append(pageHits, hitRef{id: id, snippet: buildCharSnippet(body, foldedTerms)})
			}
		}
	}
	if err := rows.Err(); err != nil {
		return models.SearchResult{}, err
	}
	rows.Close()

	items := make([]models.SearchHit, 0, len(pageHits))
	stmt, err := d.conn.Prepare(msgSelectSQL + ` WHERE m.id = ?`)
	if err != nil {
		return models.SearchResult{}, err
	}
	defer stmt.Close()

	for _, ref := range pageHits {
		msg, err := scanMessageRow(stmt.QueryRow(ref.id))
		if err != nil {
			return models.SearchResult{}, err
		}
		items = append(items, models.SearchHit{Message: msg, Snippet: ref.snippet})
	}
	return models.SearchResult{
		Items:   items,
		Total:   total,
		HasMore: int64(offset+len(items)) < total,
	}, nil
}
