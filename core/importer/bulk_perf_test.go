package importer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mkkurisu/NekoParse/core/db"
)

func TestBulkImport50k(t *testing.T) {
	tmp := t.TempDir()
	srcDir := filepath.Join(tmp, "Bulk50k")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}

	const totalMsgs = 50_000
	var b strings.Builder
	b.Grow(totalMsgs * 64)
	for i := 0; i < totalMsgs; i++ {
		day := (i % 28) + 1
		hour := (i / 60) % 24
		min := i % 60
		sender := "Ayşe"
		if i%2 == 1 {
			sender = "Mehmet"
		}
		fmt.Fprintf(&b, "%d.06.2026 %02d:%02d - %s: Sentetik mesaj numarası #%d benchmark_token_%d\n",
			day, hour, min, sender, i+1, i%250)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "_chat.txt"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	d, err := db.Open(filepath.Join(tmp, "bulk50k.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	sum, err := ImportFolder(context.Background(), d, filepath.Join(tmp, "managed"), srcDir, false, nil)
	if err != nil {
		t.Fatalf("ImportFolder 50k failed: %v", err)
	}
	if sum.Chat.MessageCount != totalMsgs {
		t.Fatalf("expected %d messages, got %d", totalMsgs, sum.Chat.MessageCount)
	}

	t.Logf("50k ImportTimings: copy_ms=%d parse_ms=%d db_insert_ms=%d fts_ms=%d total_ms=%d",
		sum.Timings.CopyMs, sum.Timings.ParseMs, sum.Timings.DBInsertMs, sum.Timings.FTSMs, sum.Timings.TotalMs)

	if sum.Timings.TotalMs >= 15_000 {
		t.Fatalf("50k bulk import too slow: total_ms=%d", sum.Timings.TotalMs)
	}

	res, err := d.SearchMessages(sum.Chat.ID, "benchmark_token_42", 20, 0)
	if err != nil || res.Total == 0 {
		t.Fatalf("FTS5 search after 50k import failed: total=%d err=%v", res.Total, err)
	}
}
