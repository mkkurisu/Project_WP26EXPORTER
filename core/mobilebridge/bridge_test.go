package mobilebridge

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/mkkurisu/NekoParse/core/models"
)

type spyListener struct {
	mu     sync.Mutex
	events []models.ImportProgress
}

func (s *spyListener) OnProgress(payload string) {
	var p models.ImportProgress
	if err := json.Unmarshal([]byte(payload), &p); err == nil {
		s.mu.Lock()
		s.events = append(s.events, p)
		s.mu.Unlock()
	}
}

func writeZipFile(t *testing.T, zipPath string) {
	t.Helper()
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w1, _ := zw.Create("_chat.txt")
	_, _ = w1.Write([]byte("15.06.2026 10:00 - Alice: Merhaba dünya\n15.06.2026 10:01 - Bob: IMG-1.jpg (file attached)\n"))
	w2, _ := zw.Create("IMG-1.jpg")
	_, _ = w2.Write([]byte("img"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMobileCoreJSONRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	zipPath := filepath.Join(tmp, "chat.zip")
	writeZipFile(t, zipPath)

	mc := NewMobileCore()
	if err := mc.Init(filepath.Join(tmp, "mobile.db"), filepath.Join(tmp, "chats")); err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer mc.Close()

	listener := &spyListener{}
	sumJSON, err := mc.ImportZipPath(zipPath, listener)
	if err != nil {
		t.Fatalf("ImportZipPath: %v", err)
	}
	var sum models.ImportSummary
	if err := json.Unmarshal([]byte(sumJSON), &sum); err != nil || sum.Chat.MessageCount != 2 {
		t.Fatalf("bad summary JSON %q: %v", sumJSON, err)
	}
	if len(listener.events) == 0 {
		t.Fatalf("expected progress events")
	}

	// Test ImportZipFD via duplicated file descriptor
	zf, err := os.Open(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	fdSumJSON, err := mc.ImportZipFD(int(zf.Fd()), 0, "fd_chat.zip", nil)
	if err != nil {
		t.Fatalf("ImportZipFD: %v", err)
	}
	var fdSum models.ImportSummary
	if err := json.Unmarshal([]byte(fdSumJSON), &fdSum); err != nil || fdSum.Chat.MessageCount != 2 {
		t.Fatalf("bad FD summary JSON: %v", err)
	}

	chatsJSON, err := mc.ListChats()
	if err != nil {
		t.Fatal(err)
	}
	var chats []models.ChatRecord
	if err := json.Unmarshal([]byte(chatsJSON), &chats); err != nil || len(chats) != 2 {
		t.Fatalf("ListChats JSON failed: %v", err)
	}

	partsJSON, err := mc.ListParticipants(sum.Chat.ID)
	if err != nil {
		t.Fatal(err)
	}
	var parts []models.Participant
	if err := json.Unmarshal([]byte(partsJSON), &parts); err != nil || len(parts) != 2 {
		t.Fatalf("ListParticipants JSON failed: %v", err)
	}
	if err := mc.SetSelfParticipant(sum.Chat.ID, parts[0].ID); err != nil {
		t.Fatalf("SetSelfParticipant: %v", err)
	}
	if err := mc.SetLastReadSeq(sum.Chat.ID, 2); err != nil {
		t.Fatalf("SetLastReadSeq: %v", err)
	}

	pageJSON, err := mc.GetMessagesPage(sum.Chat.ID, "latest", 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	var page models.PageResult
	if err := json.Unmarshal([]byte(pageJSON), &page); err != nil || len(page.Messages) != 2 {
		t.Fatalf("GetMessagesPage JSON failed: %v", err)
	}

	starJSON, err := mc.ToggleStar(page.Messages[0].ID)
	if err != nil || starJSON != `{"is_starred":true}` {
		t.Fatalf("ToggleStar: %q %v", starJSON, err)
	}
	if _, err := mc.ListStarred(sum.Chat.ID, 10, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := mc.SearchMessages(sum.Chat.ID, "Merhaba", 10, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := mc.ListAvailableDates(sum.Chat.ID); err != nil {
		t.Fatal(err)
	}
	if seqJSON, err := mc.GetFirstSeqForDate(sum.Chat.ID, "2026-06-15"); err != nil || seqJSON != `{"seq_id":1}` {
		t.Fatalf("GetFirstSeqForDate: %q %v", seqJSON, err)
	}
	galJSON, err := mc.ListMediaGallery(sum.Chat.ID, "image", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	var gal models.GalleryPage
	if err := json.Unmarshal([]byte(galJSON), &gal); err != nil || gal.Total != 1 {
		t.Fatalf("ListMediaGallery: %v", err)
	}

	if err := mc.DeleteChat(sum.Chat.ID); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}
}
