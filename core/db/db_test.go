package db

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mkkurisu/NekoParse/core/models"
)

func seedTestChat(t *testing.T, d *Database, chatID, mediaRoot string) {
	t.Helper()
	bw, err := d.BeginBulkImport(chatID, "Test Sohbet", mediaRoot, 1700000000000)
	if err != nil {
		t.Fatalf("BeginBulkImport: %v", err)
	}
	msgs := []models.ParsedMessage{
		{TimestampMs: 1000, DateKey: "2026-06-04", Sender: "Ayşe", HasSender: true, Body: "Günaydın Işık ve İstanbul"},
		{TimestampMs: 2000, DateKey: "2026-06-04", Sender: "Mehmet", HasSender: true, Body: "foto", HasMedia: true, MediaFilename: "IMG-1.jpg", MediaType: models.MediaImage},
		{TimestampMs: 3000, DateKey: "2026-06-05", Sender: "Ayşe", HasSender: true, Body: "", HasMedia: true, MediaFilename: "STK-1.webp", MediaType: models.MediaSticker},
		{TimestampMs: 4000, DateKey: "2026-06-05", Sender: "Mehmet", HasSender: true, Body: "", HasMedia: true, MediaFilename: "STK-1.webp", MediaType: models.MediaSticker},
		{TimestampMs: 5000, DateKey: "2026-06-06", Sender: "Ayşe", HasSender: true, Body: "", HasMedia: true, MediaFilename: "VID-1.mp4", MediaType: models.MediaVideo},
		{TimestampMs: 6000, DateKey: "2026-06-06", Sender: "Mehmet", HasSender: true, Body: "", HasMedia: true, MediaFilename: "AUD-1.opus", MediaType: models.MediaAudio},
		{TimestampMs: 7000, DateKey: "2026-06-06", Sender: "Ayşe", HasSender: true, Body: "", HasMedia: true, MediaFilename: "clip.gif", MediaType: models.MediaGif},
		{TimestampMs: 8000, DateKey: "2026-06-06", Sender: "Mehmet", HasSender: true, Body: "rapor", HasMedia: true, MediaFilename: "doc.pdf", MediaType: models.MediaDocument},
	}
	for _, m := range msgs {
		if err := bw.WriteMessage(m); err != nil {
			t.Fatalf("WriteMessage: %v", err)
		}
	}
	if _, err := bw.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
}

func TestDBQueriesSearchGalleryAndSafeDelete(t *testing.T) {
	tmp := t.TempDir()
	managedRoot := filepath.Join(tmp, "chats")
	managedChatDir := filepath.Join(managedRoot, "chat-managed")
	externalDir := filepath.Join(tmp, "user-external")
	if err := os.MkdirAll(managedChatDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(externalDir, 0o755); err != nil {
		t.Fatal(err)
	}

	d, err := Open(filepath.Join(tmp, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	seedTestChat(t, d, "chat-managed", managedChatDir)
	seedTestChat(t, d, "chat-external", externalDir)

	chats, err := d.ListChats()
	if err != nil || len(chats) != 2 {
		t.Fatalf("ListChats got %d, err=%v", len(chats), err)
	}

	page, err := d.GetMessagesPage("chat-managed", models.PageQuery{Mode: models.PageAround, AnchorSeq: 4, PageSize: 50})
	if err != nil || len(page.Messages) != 8 || page.TotalCount != 8 {
		t.Fatalf("GetMessagesPage failed: len=%d total=%d err=%v", len(page.Messages), page.TotalCount, err)
	}

	// Turkish-aware fallback search ("ışık" matches "Işık")
	res, err := d.SearchMessages("chat-managed", "ışık", 10, 0)
	if err != nil || res.Total != 1 || len(res.Items) != 1 {
		t.Fatalf("Turkish search failed: total=%d len=%d err=%v", res.Total, len(res.Items), err)
	}

	dates, err := d.ListAvailableDates("chat-managed")
	if err != nil || len(dates) != 3 {
		t.Fatalf("ListAvailableDates failed: %d err=%v", len(dates), err)
	}
	seq, err := d.GetFirstSeqForDate("chat-managed", "2026-06-05")
	if err != nil || seq == nil || *seq != 3 {
		t.Fatalf("GetFirstSeqForDate expected 3, got %v err=%v", seq, err)
	}

	starred, err := d.ToggleStar(page.Messages[0].ID)
	if err != nil || !starred {
		t.Fatalf("ToggleStar failed: %v %v", starred, err)
	}
	starList, err := d.ListStarredMessages("chat-managed", 10, 0)
	if err != nil || len(starList) != 1 {
		t.Fatalf("ListStarredMessages failed: %d %v", len(starList), err)
	}

	// Sticker deduped across 2 messages -> total 1
	stkCat := models.MediaSticker
	stkPage, err := d.ListMediaGallery("chat-managed", &stkCat, 48, 0)
	if err != nil || stkPage.Total != 1 {
		t.Fatalf("sticker dedupe failed: total=%d err=%v", stkPage.Total, err)
	}
	for _, cat := range []models.GalleryCategory{models.MediaImage, models.MediaGif, models.MediaVideo, models.MediaAudio, models.MediaDocument} {
		c := cat
		gp, err := d.ListMediaGallery("chat-managed", &c, 48, 0)
		if err != nil || gp.Total != 1 {
			t.Fatalf("gallery %s expected 1, got %d err=%v", cat, gp.Total, err)
		}
	}

	// Delete managed chat -> dir MUST be removed
	if err := d.DeleteChat("chat-managed", managedRoot); err != nil {
		t.Fatalf("DeleteChat managed: %v", err)
	}
	if _, err := os.Stat(managedChatDir); !os.IsNotExist(err) {
		t.Fatalf("managed dir should be deleted, stat err=%v", err)
	}
	// Delete external chat -> external user folder MUST be preserved
	if err := d.DeleteChat("chat-external", managedRoot); err != nil {
		t.Fatalf("DeleteChat external: %v", err)
	}
	if _, err := os.Stat(externalDir); err != nil {
		t.Fatalf("external user dir must NOT be deleted: %v", err)
	}
	if err := d.CheckFTSIntegrity(); err != nil {
		t.Fatalf("FTS integrity failed: %v", err)
	}
}
