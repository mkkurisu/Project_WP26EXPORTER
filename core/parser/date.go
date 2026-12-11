package parser

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// IsInvisibleMarker reports Unicode BOM, LRM/RLM, zero-width, and bidi isolate marks.
func IsInvisibleMarker(r rune) bool {
	return r == '\ufeff' ||
		r == '\u061c' ||
		(r >= '\u200b' && r <= '\u200f') ||
		(r >= '\u202a' && r <= '\u202e') ||
		(r >= '\u2066' && r <= '\u2069')
}

// StripInvisibleMarkers removes invisible directional/BOM characters with a zero-alloc fast path.
func StripInvisibleMarkers(s string) string {
	has := false
	for _, r := range s {
		if IsInvisibleMarker(r) {
			has = true
			break
		}
	}
	if !has {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if !IsInvisibleMarker(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// NormalizeFilenameKey normalizes a filename for O(1) case-insensitive map lookup.
func NormalizeFilenameKey(name string) string {
	s := strings.ReplaceAll(name, `\`, `/`)
	if idx := strings.LastIndexByte(s, '/'); idx >= 0 {
		s = s[idx+1:]
	}
	return strings.ToLower(strings.TrimSpace(StripInvisibleMarkers(s)))
}

// ParseHeader parses iOS `[...]` or Android `... - ` WhatsApp timestamp prefixes.
func ParseHeader(line string) (tsMs int64, dateKey string, remainder string, ok bool) {
	trimmed := strings.TrimLeft(line, " \t")
	if strings.HasPrefix(trimmed, "[") {
		closeIdx := strings.IndexByte(trimmed[1:], ']')
		if closeIdx < 0 || closeIdx > 40 {
			return 0, "", "", false
		}
		dtPart := trimmed[1 : 1+closeIdx]
		rest := trimmed[2+closeIdx:]
		rest = strings.TrimPrefix(rest, " ")
		ts, dk, valid := parseDatetimePair(dtPart)
		if !valid {
			return 0, "", "", false
		}
		return ts, dk, rest, true
	}

	prefix := sliceRunesPrefix(trimmed, 44)
	dashIdx := strings.Index(prefix, " - ")
	if dashIdx < 0 {
		return 0, "", "", false
	}
	dtPart := trimmed[:dashIdx]
	rest := trimmed[dashIdx+3:]
	ts, dk, valid := parseDatetimePair(dtPart)
	if !valid {
		return 0, "", "", false
	}
	return ts, dk, rest, true
}

func sliceRunesPrefix(s string, maxRunes int) string {
	count := 0
	for idx := range s {
		if count == maxRunes {
			return s[:idx]
		}
		count++
	}
	return s
}

func parseDatetimePair(dtPart string) (int64, string, bool) {
	norm := strings.ReplaceAll(dtPart, "\u202f", " ")
	norm = strings.ReplaceAll(norm, "\u00a0", " ")
	s := strings.TrimSpace(norm)

	var dateStr, timeStr string
	if d, t, found := strings.Cut(s, ","); found {
		dateStr, timeStr = strings.TrimSpace(d), strings.TrimSpace(t)
	} else if d, t, found := strings.Cut(s, " "); found {
		dateStr, timeStr = strings.TrimSpace(d), strings.TrimSpace(t)
	} else {
		return 0, "", false
	}

	year, month, day, ok := parseDateToken(dateStr)
	if !ok {
		return 0, "", false
	}
	hour, minute, sec, ok := parseTimeToken(timeStr)
	if !ok {
		return 0, "", false
	}
	t := time.Date(year, time.Month(month), day, hour, minute, sec, 0, time.UTC)
	if t.Year() != year || int(t.Month()) != month || t.Day() != day ||
		t.Hour() != hour || t.Minute() != minute || t.Second() != sec {
		return 0, "", false
	}
	dateKey := fmt.Sprintf("%04d-%02d-%02d", year, month, day)
	return t.UnixMilli(), dateKey, true
}

func parseDateToken(token string) (year, month, day int, ok bool) {
	var sep byte
	switch {
	case strings.ContainsRune(token, '.'):
		sep = '.'
	case strings.ContainsRune(token, '/'):
		sep = '/'
	case strings.ContainsRune(token, '-'):
		sep = '-'
	default:
		return 0, 0, 0, false
	}

	parts := strings.Split(token, string(sep))
	if len(parts) != 3 {
		return 0, 0, 0, false
	}
	p0 := strings.TrimSpace(parts[0])
	a, errA := strconv.Atoi(p0)
	b, errB := strconv.Atoi(strings.TrimSpace(parts[1]))
	c, errC := strconv.Atoi(strings.TrimSpace(parts[2]))
	if errA != nil || errB != nil || errC != nil {
		return 0, 0, 0, false
	}

	if sep == '-' && utf8.RuneCountInString(p0) == 4 {
		return a, b, c, true
	}

	year, ok = normalizeYear(c)
	if !ok {
		return 0, 0, 0, false
	}
	switch sep {
	case '.', '-':
		day, month = a, b
	case '/':
		if a > 12 {
			day, month = a, b
		} else if b > 12 {
			day, month = b, a
		} else {
			day, month = a, b
		}
	default:
		return 0, 0, 0, false
	}
	return year, month, day, true
}

func normalizeYear(raw int) (int, bool) {
	if raw >= 0 && raw < 100 {
		if raw >= 70 {
			return 1900 + raw, true
		}
		return 2000 + raw, true
	}
	if raw >= 1990 && raw <= 2100 {
		return raw, true
	}
	return 0, false
}

func parseTimeToken(token string) (hour, min, sec int, ok bool) {
	lower := strings.ToLower(strings.TrimSpace(token))
	hasMeridiem := false
	isPM := false

	for _, suffix := range []struct {
		s  string
		pm bool
	}{
		{"a.m.", false},
		{"p.m.", true},
		{"am", false},
		{"pm", true},
	} {
		if strings.HasSuffix(lower, suffix.s) {
			lower = strings.TrimSpace(strings.TrimSuffix(lower, suffix.s))
			hasMeridiem = true
			isPM = suffix.pm
			break
		}
	}

	parts := strings.Split(lower, ":")
	if len(parts) != 2 && len(parts) != 3 {
		return 0, 0, 0, false
	}
	h, errH := strconv.Atoi(strings.TrimSpace(parts[0]))
	m, errM := strconv.Atoi(strings.TrimSpace(parts[1]))
	if errH != nil || errM != nil {
		return 0, 0, 0, false
	}
	s := 0
	if len(parts) == 3 {
		var errS error
		s, errS = strconv.Atoi(strings.TrimSpace(parts[2]))
		if errS != nil {
			return 0, 0, 0, false
		}
	}

	if hasMeridiem {
		if h < 1 || h > 12 {
			return 0, 0, 0, false
		}
		switch {
		case h == 12 && !isPM:
			h = 0
		case h == 12 && isPM:
			h = 12
		case isPM:
			h += 12
		}
	}
	return h, m, s, true
}
