package parser

import (
	"bufio"
	"io"
	"strings"

	"github.com/mkkurisu/NekoParse/core/models"
)

// ParseStats summarizes a streaming WhatsApp transcript parse.
type ParseStats struct {
	MessageCount    int64
	MediaBoundCount int64
	SkippedLines    int64
}

var editedMarkers = []string{
	"<Bu mesaj düzenlendi>",
	"<This message was edited>",
	"<Diese Nachricht wurde bearbeitet>",
}

var deletedPlaceholders = map[string]struct{}{
	"Bu mesaj silindi":               {},
	"Bu mesajı sildiniz":             {},
	"This message was deleted":       {},
	"You deleted this message":       {},
	"Diese Nachricht wurde gelöscht": {},
	"Du hast diese Nachricht gelöscht": {},
}

// ParseReader streams a WhatsApp .txt export and emits normalized messages in order.
func ParseReader(r io.Reader, availableFiles map[string]string, onMessage func(models.ParsedMessage) error) (ParseStats, error) {
	var stats ParseStats
	mediaIndex := normalizeMediaIndex(availableFiles)
	reader := bufio.NewReaderSize(r, 64*1024)

	var pending *models.ParsedMessage
	for {
		rawLine, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return stats, err
		}
		if len(rawLine) == 0 && err == io.EOF {
			break
		}

		trimmed := strings.TrimRight(rawLine, "\r\n")
		clean := StripInvisibleMarkers(trimmed)

		if tsMs, dateKey, rest, ok := ParseHeader(clean); ok {
			if pending != nil {
				if emitErr := finalizeAndEmit(pending, mediaIndex, &stats, onMessage); emitErr != nil {
					return stats, emitErr
				}
			}
			sender, hasSender, body, isSystem := splitSenderAndBody(rest)
			pending = &models.ParsedMessage{
				TimestampMs: tsMs,
				DateKey:     dateKey,
				Sender:      sender,
				HasSender:   hasSender,
				Body:        body,
				IsSystem:    isSystem,
			}
		} else if pending != nil {
			if pending.Body != "" {
				pending.Body += "\n"
			}
			pending.Body += clean
		} else if strings.TrimSpace(clean) != "" {
			stats.SkippedLines++
		}

		if err == io.EOF {
			break
		}
	}

	if pending != nil {
		if emitErr := finalizeAndEmit(pending, mediaIndex, &stats, onMessage); emitErr != nil {
			return stats, emitErr
		}
	}
	return stats, nil
}

func finalizeAndEmit(
	msg *models.ParsedMessage,
	mediaIndex map[string]string,
	stats *ParseStats,
	onMessage func(models.ParsedMessage) error,
) error {
	if !msg.IsSystem {
		trimmedEnd := strings.TrimRight(msg.Body, " \t\r\n")
		for _, marker := range editedMarkers {
			if strings.HasSuffix(trimmedEnd, marker) {
				msg.IsEdited = true
				msg.Body = strings.TrimRight(strings.TrimSuffix(trimmedEnd, marker), " \t\r\n")
				break
			}
		}

		filename, mediaType, cleanedBody := BindMediaAndCleanBody(msg.Body, mediaIndex)
		if filename != "" {
			msg.MediaFilename = filename
			msg.MediaType = mediaType
			msg.HasMedia = true
			stats.MediaBoundCount++
		}
		msg.Body = cleanedBody

		cleanBody := strings.TrimRight(strings.TrimSpace(msg.Body), ".")
		if _, isDeleted := deletedPlaceholders[cleanBody]; isDeleted {
			msg.IsDeleted = true
		} else if !msg.HasMedia && strings.TrimSpace(msg.Body) == "" {
			msg.IsEmptyPlaceholder = true
			msg.Body = ""
		}
	}
	stats.MessageCount++
	return onMessage(*msg)
}

func splitSenderAndBody(remainder string) (sender string, hasSender bool, body string, isSystem bool) {
	if s, b, ok := strings.Cut(remainder, ": "); ok {
		trimmed := strings.TrimSpace(s)
		if trimmed != "" {
			return trimmed, true, b, false
		}
	}
	if strings.HasSuffix(remainder, ":") {
		trimmed := strings.TrimSpace(strings.TrimSuffix(remainder, ":"))
		if trimmed != "" {
			return trimmed, true, "", false
		}
	}
	return "", false, remainder, true
}
