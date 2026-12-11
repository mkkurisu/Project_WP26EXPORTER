package importer

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/mkkurisu/NekoParse/core/db"
	"github.com/mkkurisu/NekoParse/core/models"
)

func buildTestZipBytes(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImportFolderZeroCopyAndCopy(t *testing.T) {
	tmp := t.TempDir()
	srcDir := filepath.Join(tmp, "WhatsApp Chat - Demo")
	managedDir := filepath.Join(tmp, "managed_chats")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	txt := "15.06.2026 12:00 - Alice: \u200eIMG-1.jpg (file attached)\nCaption\n15.06.2026 12:01 - Bob: Selam\n"
	if err := os.WriteFile(filepath.Join(srcDir, "_chat.txt"), []byte(txt), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "IMG-1.jpg"), []byte("jpegdata"), 0o644); err != nil {
		t.Fatal(err)
	}

	d, err := db.Open(filepath.Join(tmp, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	sumZero, err := ImportFolder(context.Background(), d, managedDir, srcDir, false, nil)
	if err != nil {
		t.Fatalf("ImportFolder zero-copy: %v", err)
	}
	if sumZero.Chat.MediaRootPath != srcDir || sumZero.Timings.CopyMs != 0 {
		t.Fatalf("expected zero-copy link to %s with CopyMs=0, got %+v", srcDir, sumZero)
	}
	if _, err := os.Stat(managedDir); !os.IsNotExist(err) {
		t.Fatalf("zero-copy must not create managed dir")
	}

	sumCopy, err := ImportFolder(context.Background(), d, managedDir, srcDir, true, nil)
	if err != nil {
		t.Fatalf("ImportFolder copy: %v", err)
	}
	if sumCopy.Chat.MediaRootPath == srcDir {
		t.Fatalf("copy mode must use managed dir")
	}
	if _, err := os.Stat(filepath.Join(sumCopy.Chat.MediaRootPath, "IMG-1.jpg")); err != nil {
		t.Fatalf("copied media missing: %v", err)
	}
}

func TestImportZipReaderStagesAndZipSlip(t *testing.T) {
	tmp := t.TempDir()
	managedDir := filepath.Join(tmp, "managed")
	d, err := db.Open(filepath.Join(tmp, "zip.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	goodZip := buildTestZipBytes(t, map[string]string{
		"_chat.txt":                 "4.06.2026 09:00 - Ali: Merhaba\n4.06.2026 09:01 - Veli: AUD-1.opus (dosya ekli)\n",
		"AUD-1.opus":                "opusbytes",
		"__MACOSX/._AUD-1.opus":     "junk",
	})

	var mu sync.Mutex
	stages := make(map[string]bool)
	sum, err := ImportZipReader(context.Background(), d, managedDir, bytes.NewReader(goodZip), int64(len(goodZip)), "export.zip", func(p models.ImportProgress) {
		mu.Lock()
		stages[p.Stage] = true
		mu.Unlock()
	})
	if err != nil {
		t.Fatalf("ImportZipReader: %v", err)
	}
	if sum.Chat.MessageCount != 2 || sum.MediaBoundCount != 1 {
		t.Fatalf("unexpected zip summary: %+v", sum)
	}
	for _, s := range []string{"preparing", "extracting", "parsing", "indexing", "done"} {
		if !stages[s] {
			t.Fatalf("missing progress stage %q in %v", s, stages)
		}
	}

	badZip := buildTestZipBytes(t, map[string]string{
		"../../evil.txt": "pwned",
	})
	if _, err := ImportZipReader(context.Background(), d, managedDir, bytes.NewReader(badZip), int64(len(badZip)), "evil.zip", nil); err == nil {
		t.Fatalf("expected zip-slip error")
	}
}
