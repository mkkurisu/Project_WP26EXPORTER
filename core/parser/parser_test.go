package parser

import (
	"strings"
	"testing"

	"github.com/mkkurisu/NekoParse/core/models"
)

func TestParserRealWorldEdgeCases(t *testing.T) {
	transcript := "\ufeff\u200e4.06.2026 00:08 - Mesajlar ve aramalar uçtan uca şifrelidir.\n" +
		"\u200f15.06.2026 21:53 - Ayşe Yılmaz: Selam!\n\nİkinci paragraf burada.\n" +
		"15.06.2026 21:54 - Mehmet: İlk hali <Bu mesaj düzenlendi>\n" +
		"[04/06/2026, 9:05:12 PM] Alice: Edited EN <This message was edited>\n" +
		"[4.06.2026, 21:06] Lukas: Bearbeitet <Diese Nachricht wurde bearbeitet>\n" +
		"15.06.2026 21:55 - Ayşe Yılmaz: Bu mesaj silindi\n" +
		"15.06.2026 21:56 - Alice: This message was deleted.\n" +
		"15.06.2026 21:57 - Lukas: Diese Nachricht wurde gelöscht\n" +
		"15.06.2026 21:58 - Ayşe Yılmaz:\n" +
		"15.06.2026 21:59 - Ayşe Yılmaz: \u200eIMG-20260615-WA0001.jpg (dosya ekli)\nHarika manzara!\n" +
		"15.06.2026 22:00 - Ayşe Yılmaz: \u200eSTK-20261121-WA0012.webp (dosya eklendi)\n" +
		"15.06.2026 22:01 - Mehmet: \u200eSTK-20261121-WA0012.webp (file attached)\n" +
		"15.06.2026 22:02 - Lukas: <attached: AUD-20260615-WA0002.opus>\n" +
		"15.06.2026 22:03 - Lukas: VID-20260615-WA0003.mp4 (Datei angehängt)\nKlip başlığı\n"

	files := BuildMediaIndex([]string{
		"\u200eIMG-20260615-WA0001.jpg",
		"STK-20261121-WA0012.webp",
		"AUD-20260615-WA0002.opus",
		"VID-20260615-WA0003.mp4",
	})

	var got []models.ParsedMessage
	stats, err := ParseReader(strings.NewReader(transcript), files, func(m models.ParsedMessage) error {
		got = append(got, m)
		return nil
	})
	if err != nil {
		t.Fatalf("ParseReader failed: %v", err)
	}
	if stats.MessageCount != 14 || len(got) != 14 {
		t.Fatalf("expected 14 messages, got count=%d len=%d", stats.MessageCount, len(got))
	}
	if stats.MediaBoundCount != 5 {
		t.Fatalf("expected 5 bound media, got %d", stats.MediaBoundCount)
	}

	if !got[0].IsSystem || got[0].DateKey != "2026-06-04" {
		t.Fatalf("unexpected msg[0]: %+v", got[0])
	}
	if got[1].Body != "Selam!\n\nİkinci paragraf burada." {
		t.Fatalf("blank line not preserved: %q", got[1].Body)
	}
	if !got[2].IsEdited || got[2].Body != "İlk hali" {
		t.Fatalf("TR edited marker failed: %+v", got[2])
	}
	if !got[3].IsEdited || got[3].Body != "Edited EN" || got[3].DateKey != "2026-06-04" {
		t.Fatalf("EN iOS edited failed: %+v", got[3])
	}
	if !got[4].IsEdited || got[4].Body != "Bearbeitet" {
		t.Fatalf("DE edited failed: %+v", got[4])
	}
	if !got[5].IsDeleted || !got[6].IsDeleted || !got[7].IsDeleted {
		t.Fatalf("deleted placeholders failed: %v %v %v", got[5].IsDeleted, got[6].IsDeleted, got[7].IsDeleted)
	}
	if !got[8].IsEmptyPlaceholder || got[8].Body != "" {
		t.Fatalf("empty placeholder failed: %+v", got[8])
	}
	if !got[9].HasMedia || got[9].MediaType != models.MediaImage || got[9].Body != "Harika manzara!" {
		t.Fatalf("image caption stripping failed: %+v", got[9])
	}
	if got[10].MediaFilename != "STK-20261121-WA0012.webp" || got[10].MediaType != models.MediaSticker || got[10].Body != "" {
		t.Fatalf("sticker 1 failed: %+v", got[10])
	}
	if got[11].MediaFilename != "STK-20261121-WA0012.webp" || got[11].MediaType != models.MediaSticker {
		t.Fatalf("duplicate sticker binding failed: %+v", got[11])
	}
	if got[12].MediaFilename != "AUD-20260615-WA0002.opus" || got[12].MediaType != models.MediaAudio {
		t.Fatalf("iOS attached opus failed: %+v", got[12])
	}
	if got[13].MediaFilename != "VID-20260615-WA0003.mp4" || got[13].MediaType != models.MediaVideo || got[13].Body != "Klip başlığı" {
		t.Fatalf("DE video caption failed: %+v", got[13])
	}
}
