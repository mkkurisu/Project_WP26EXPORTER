package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/mkkurisu/NekoParse/core/models"
)

// BulkBatchSize bounds rows committed per SQLite transaction during bulk import.
const BulkBatchSize = 50_000

// BulkResult summarizes timings and counts produced by BulkWriter.Finish.
type BulkResult struct {
	MessageCount     int64
	ParticipantCount int
	DBInsertDuration time.Duration
	FTSDuration      time.Duration
}

type partState struct {
	id    int64
	count int64
}

// BulkWriter streams parsed messages into SQLite at maximum throughput.
type BulkWriter struct {
	db           *Database
	chatID       string
	tx           *sql.Tx
	msgStmt      *sql.Stmt
	partStmt     *sql.Stmt
	participants map[string]*partState
	seqID        int64
	batchCount   int
	insertDur    time.Duration
	closed       bool
}

const bulkInsertMsgSQL = `
INSERT INTO messages (
	chat_id, seq_id, timestamp_ms, date_key, sender_id, body,
	media_filename, media_type, is_starred, is_system,
	is_edited, is_deleted, is_empty_placeholder
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?)`

// BeginBulkImport enters fast bulk-insert mode (triggers & secondary indexes dropped).
func (d *Database) BeginBulkImport(chatID, title, mediaRootPath string, createdAtMs int64) (*BulkWriter, error) {
	d.mu.Lock()

	if _, err := d.conn.Exec(`
		PRAGMA journal_mode = WAL;
		PRAGMA synchronous = OFF;
		PRAGMA temp_store = MEMORY;
		PRAGMA cache_size = -64000;
	`); err != nil {
		d.mu.Unlock()
		return nil, fmt.Errorf("apply bulk pragmas: %w", err)
	}
	if _, err := d.conn.Exec(dropFTSTriggersDDL + `
		DROP INDEX IF EXISTS idx_messages_chat_date;
		DROP INDEX IF EXISTS idx_messages_chat_media;
	`); err != nil {
		_ = d.restoreAfterBulk()
		d.mu.Unlock()
		return nil, fmt.Errorf("drop bulk indexes: %w", err)
	}
	if _, err := d.conn.Exec(
		`INSERT INTO chats (id, title, media_root_path, message_count, created_at_ms) VALUES (?, ?, ?, 0, ?)`,
		chatID, title, mediaRootPath, createdAtMs,
	); err != nil {
		_ = d.restoreAfterBulk()
		d.mu.Unlock()
		return nil, fmt.Errorf("insert chat header: %w", err)
	}

	bw := &BulkWriter{
		db:           d,
		chatID:       chatID,
		participants: make(map[string]*partState, 32),
	}
	if err := bw.openBatchTx(); err != nil {
		_, _ = d.conn.Exec(`DELETE FROM chats WHERE id = ?`, chatID)
		_ = d.restoreAfterBulk()
		d.mu.Unlock()
		return nil, err
	}
	return bw, nil
}

func (bw *BulkWriter) openBatchTx() error {
	tx, err := bw.db.conn.Begin()
	if err != nil {
		return fmt.Errorf("begin bulk tx: %w", err)
	}
	msgStmt, err := tx.Prepare(bulkInsertMsgSQL)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("prepare msg insert: %w", err)
	}
	partStmt, err := tx.Prepare(`INSERT INTO participants (chat_id, name, message_count) VALUES (?, ?, 0)`)
	if err != nil {
		_ = msgStmt.Close()
		_ = tx.Rollback()
		return fmt.Errorf("prepare participant insert: %w", err)
	}
	bw.tx = tx
	bw.msgStmt = msgStmt
	bw.partStmt = partStmt
	bw.batchCount = 0
	return nil
}

func (bw *BulkWriter) closeBatchTx(commit bool) error {
	if bw.msgStmt != nil {
		_ = bw.msgStmt.Close()
		bw.msgStmt = nil
	}
	if bw.partStmt != nil {
		_ = bw.partStmt.Close()
		bw.partStmt = nil
	}
	if bw.tx == nil {
		return nil
	}
	var err error
	if commit {
		err = bw.tx.Commit()
	} else {
		_ = bw.tx.Rollback()
	}
	bw.tx = nil
	return err
}

// WriteMessage buffers and inserts one parsed message inside the current batch transaction.
func (bw *BulkWriter) WriteMessage(msg models.ParsedMessage) error {
	start := time.Now()
	defer func() { bw.insertDur += time.Since(start) }()

	var senderID any
	if msg.HasSender && msg.Sender != "" {
		st, ok := bw.participants[msg.Sender]
		if !ok {
			res, err := bw.partStmt.Exec(bw.chatID, msg.Sender)
			if err != nil {
				return fmt.Errorf("insert participant %q: %w", msg.Sender, err)
			}
			pid, err := res.LastInsertId()
			if err != nil {
				return fmt.Errorf("participant last insert id: %w", err)
			}
			st = &partState{id: pid}
			bw.participants[msg.Sender] = st
		}
		st.count++
		senderID = st.id
	}

	bw.seqID++
	var mediaFilename any
	var mediaType any
	if msg.HasMedia && msg.MediaFilename != "" {
		mediaFilename = msg.MediaFilename
		mediaType = string(msg.MediaType)
	}

	if _, err := bw.msgStmt.Exec(
		bw.chatID,
		bw.seqID,
		msg.TimestampMs,
		msg.DateKey,
		senderID,
		msg.Body,
		mediaFilename,
		mediaType,
		boolToInt(msg.IsSystem),
		boolToInt(msg.IsEdited),
		boolToInt(msg.IsDeleted),
		boolToInt(msg.IsEmptyPlaceholder),
	); err != nil {
		return fmt.Errorf("insert message seq %d: %w", bw.seqID, err)
	}

	bw.batchCount++
	if bw.batchCount >= BulkBatchSize {
		if err := bw.closeBatchTx(true); err != nil {
			return fmt.Errorf("commit bulk batch: %w", err)
		}
		if err := bw.openBatchTx(); err != nil {
			return err
		}
	}
	return nil
}
