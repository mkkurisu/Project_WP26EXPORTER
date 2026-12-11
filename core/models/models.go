package models

import (
	"path/filepath"
	"strings"
)

// GalleryCategory / MediaType classifies WhatsApp media attachments.
type GalleryCategory string

const (
	MediaImage    GalleryCategory = "image"
	MediaGif      GalleryCategory = "gif"
	MediaVideo    GalleryCategory = "video"
	MediaAudio    GalleryCategory = "audio"
	MediaSticker  GalleryCategory = "sticker"
	MediaDocument GalleryCategory = "document"
)

// MediaType aliases GalleryCategory for message and gallery consistency.
type MediaType = GalleryCategory

// ParseMediaType validates and normalizes a media type string.
func ParseMediaType(raw string) (MediaType, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(MediaImage):
		return MediaImage, true
	case string(MediaGif):
		return MediaGif, true
	case string(MediaVideo):
		return MediaVideo, true
	case string(MediaAudio):
		return MediaAudio, true
	case string(MediaSticker):
		return MediaSticker, true
	case string(MediaDocument):
		return MediaDocument, true
	default:
		return "", false
	}
}

// DetectMediaType infers WhatsApp media category from filename prefixes and extensions.
func DetectMediaType(filename string) (MediaType, bool) {
	base := strings.ToLower(filepath.Base(strings.ReplaceAll(filename, `\`, `/`)))
	if base == "" || base == "." || base == "/" {
		return "", false
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(base)), ".")

	if strings.HasPrefix(base, "stk-") || ext == "webp" {
		return MediaSticker, true
	}
	if ext == "gif" {
		return MediaGif, true
	}
	if strings.HasPrefix(base, "ptt-") ||
		strings.HasPrefix(base, "aud-") ||
		strings.HasPrefix(base, "audio-") ||
		isExtIn(ext, "opus", "ogg", "oga", "m4a", "mp3", "aac", "wav", "amr", "flac") {
		return MediaAudio, true
	}
	if strings.HasPrefix(base, "img-") ||
		strings.HasPrefix(base, "photo-") ||
		isExtIn(ext, "jpg", "jpeg", "png", "heic", "heif", "bmp", "avif") {
		return MediaImage, true
	}
	if strings.HasPrefix(base, "vid-") ||
		strings.HasPrefix(base, "video-") ||
		isExtIn(ext, "mp4", "mov", "mkv", "webm", "3gp", "avi", "m4v") {
		return MediaVideo, true
	}
	if ext != "" && ext != base {
		return MediaDocument, true
	}
	return "", false
}

func isExtIn(ext string, choices ...string) bool {
	for _, c := range choices {
		if ext == c {
			return true
		}
	}
	return false
}

// ValidPageSizes lists supported message pagination sizes.
var ValidPageSizes = []int{50, 100, 150, 200, 300, 500}

// DefaultPageSize is used when no valid page_size is requested.
const DefaultPageSize = 100

// NormalizePageSize clamps an arbitrary size to ValidPageSizes.
func NormalizePageSize(size int) int {
	for _, v := range ValidPageSizes {
		if size == v {
			return v
		}
	}
	return DefaultPageSize
}

type ChatRecord struct {
	ID                string `json:"id"`
	Title             string `json:"title"`
	MediaRootPath     string `json:"media_root_path"`
	SelfParticipantID *int64 `json:"self_participant_id"`
	LastReadSeqID     *int64 `json:"last_read_seq_id"`
	MessageCount      int64  `json:"message_count"`
	CreatedAtMs       int64  `json:"created_at_ms"`
}

type Participant struct {
	ID           int64  `json:"id"`
	ChatID       string `json:"chat_id"`
	Name         string `json:"name"`
	MessageCount int64  `json:"message_count"`
}

type MessageRecord struct {
	ID                 int64      `json:"id"`
	ChatID             string     `json:"chat_id"`
	SeqID              int64      `json:"seq_id"`
	TimestampMs        int64      `json:"timestamp_ms"`
	DateKey            string     `json:"date_key"`
	SenderID           *int64     `json:"sender_id"`
	SenderName         *string    `json:"sender_name"`
	Body               string     `json:"body"`
	MediaFilename      *string    `json:"media_filename"`
	MediaType          *MediaType `json:"media_type"`
	IsStarred          bool       `json:"is_starred"`
	IsSystem           bool       `json:"is_system"`
	IsEdited           bool       `json:"is_edited"`
	IsDeleted          bool       `json:"is_deleted"`
	IsEmptyPlaceholder bool       `json:"is_empty_placeholder"`
}

type ParsedMessage struct {
	TimestampMs        int64
	DateKey            string
	Sender             string
	HasSender          bool
	Body               string
	MediaFilename      string
	MediaType          MediaType
	HasMedia           bool
	IsSystem           bool
	IsEdited           bool
	IsDeleted          bool
	IsEmptyPlaceholder bool
}

type PageMode string

const (
	PageLatest PageMode = "latest"
	PageOldest PageMode = "oldest"
	PageBefore PageMode = "before"
	PageAfter  PageMode = "after"
	PageAround PageMode = "around"
)

type PageQuery struct {
	Mode      PageMode `json:"mode"`
	AnchorSeq int64    `json:"anchor_seq"`
	PageSize  int      `json:"page_size"`
}

type PageResult struct {
	Messages      []MessageRecord `json:"messages"`
	HasMoreBefore bool            `json:"has_more_before"`
	HasMoreAfter  bool            `json:"has_more_after"`
	TotalCount    int64           `json:"total_count"`
}

type SearchHit struct {
	Message MessageRecord `json:"message"`
	Snippet string        `json:"snippet"`
}

type SearchResult struct {
	Items   []SearchHit `json:"items"`
	Total   int64       `json:"total"`
	HasMore bool        `json:"has_more"`
}

type DateCount struct {
	DateKey    string `json:"date_key"`
	FirstSeqID int64  `json:"first_seq_id"`
	Count      int64  `json:"count"`
}

type GalleryPage struct {
	Items   []MessageRecord `json:"items"`
	Total   int64           `json:"total"`
	HasMore bool            `json:"has_more"`
}

type ImportProgress struct {
	Stage   string `json:"stage"`
	Current int64  `json:"current"`
	Total   int64  `json:"total"`
	Message string `json:"message"`
}

type ImportTimings struct {
	CopyMs     int64 `json:"copy_ms"`
	ParseMs    int64 `json:"parse_ms"`
	DBInsertMs int64 `json:"db_insert_ms"`
	FTSMs      int64 `json:"fts_ms"`
	TotalMs    int64 `json:"total_ms"`
}

type ImportSummary struct {
	Chat             ChatRecord    `json:"chat"`
	ParticipantCount int           `json:"participant_count"`
	MediaBoundCount  int64         `json:"media_bound_count"`
	SkippedLines     int64         `json:"skipped_lines"`
	Timings          ImportTimings `json:"timings"`
}
