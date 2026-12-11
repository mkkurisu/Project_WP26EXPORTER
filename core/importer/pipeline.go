package importer

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/mkkurisu/NekoParse/core/db"
	"github.com/mkkurisu/NekoParse/core/models"
	"github.com/mkkurisu/NekoParse/core/parser"
)

func runParseAndInsert(
	ctx context.Context,
	database *db.Database,
	chatID string,
	title string,
	mediaRootPath string,
	txtPath string,
	availableFiles map[string]string,
	copyDur time.Duration,
	totalStart time.Time,
	emitter *progressEmitter,
) (models.ImportSummary, error) {
	f, err := os.Open(txtPath)
	if err != nil {
		return models.ImportSummary{}, err
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return models.ImportSummary{}, err
	}
	txtSize := stat.Size()

	createdAtMs := time.Now().UnixMilli()
	bw, err := database.BeginBulkImport(chatID, title, mediaRootPath, createdAtMs)
	if err != nil {
		return models.ImportSummary{}, err
	}

	emitter.Emit("parsing", 0, txtSize, "Parsing chat transcript", true)

	var parseDur time.Duration
	var count int64
	cr := &countingReader{r: f}

	parseStart := time.Now()
	stats, parseErr := parser.ParseReader(cr, availableFiles, func(msg models.ParsedMessage) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		count++
		if count%1000 == 0 {
			emitter.Emit("parsing", cr.readBytes, txtSize, fmt.Sprintf("Parsed %d messages", count), false)
		}
		return bw.WriteMessage(msg)
	})
	totalParseAndInsert := time.Since(parseStart)

	if parseErr != nil {
		bw.Abort()
		return models.ImportSummary{}, parseErr
	}

	emitter.Emit("indexing", stats.MessageCount, stats.MessageCount, "Building full-text index", true)
	bulkRes, err := bw.Finish()
	if err != nil {
		return models.ImportSummary{}, err
	}

	if totalParseAndInsert > bulkRes.DBInsertDuration {
		parseDur = totalParseAndInsert - bulkRes.DBInsertDuration
	}

	chat, err := database.GetChat(chatID)
	if err != nil {
		return models.ImportSummary{}, err
	}
	emitter.Emit("done", stats.MessageCount, stats.MessageCount, "Import complete", true)

	return models.ImportSummary{
		Chat:             chat,
		ParticipantCount: bulkRes.ParticipantCount,
		MediaBoundCount:  stats.MediaBoundCount,
		SkippedLines:     stats.SkippedLines,
		Timings: models.ImportTimings{
			CopyMs:     copyDur.Milliseconds(),
			ParseMs:    parseDur.Milliseconds(),
			DBInsertMs: bulkRes.DBInsertDuration.Milliseconds(),
			FTSMs:      bulkRes.FTSDuration.Milliseconds(),
			TotalMs:    time.Since(totalStart).Milliseconds(),
		},
	}, nil
}

type countingReader struct {
	r         io.Reader
	readBytes int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.readBytes += int64(n)
	return n, err
}
