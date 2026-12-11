package db

import (
	"fmt"
	"strings"
	"unicode"
)

// BuildFTSQuery turns whitespace-separated terms into FTS5 prefix tokens.
func BuildFTSQuery(raw string) string {
	fields := strings.Fields(raw)
	terms := make([]string, 0, len(fields))
	for _, tok := range fields {
		trimmed := strings.Trim(tok, `"`)
		if !hasAlphaNum(trimmed) {
			continue
		}
		escaped := strings.ReplaceAll(trimmed, `"`, `""`)
		runes := []rune(trimmed)
		if len(runes) > 0 && isAlphaNum(runes[len(runes)-1]) {
			terms = append(terms, fmt.Sprintf(`"%s"*`, escaped))
		} else {
			terms = append(terms, fmt.Sprintf(`"%s"`, escaped))
		}
	}
	return strings.Join(terms, " ")
}

func isAlphaNum(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}

func hasAlphaNum(s string) bool {
	for _, r := range s {
		if isAlphaNum(r) {
			return true
		}
	}
	return false
}

func foldTurkishRune(r rune) rune {
	switch r {
	case 'İ', 'I', 'ı', 'i':
		return 'i'
	case 'Ş', 'ş':
		return 's'
	case 'Ğ', 'ğ':
		return 'g'
	case 'Ç', 'ç':
		return 'c'
	case 'Ö', 'ö':
		return 'o'
	case 'Ü', 'ü':
		return 'u'
	default:
		return unicode.ToLower(r)
	}
}

func foldTurkishStr(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		b.WriteRune(foldTurkishRune(r))
	}
	return b.String()
}

func buildCharSnippet(body string, foldedTerms []string) string {
	orig := []rune(body)
	if len(orig) == 0 {
		return ""
	}
	folded := make([]rune, len(orig))
	for i, r := range orig {
		folded[i] = foldTurkishRune(r)
	}

	mStart, mEnd := -1, -1
	for _, term := range foldedTerms {
		tr := []rune(term)
		if len(tr) == 0 || len(tr) > len(folded) {
			continue
		}
		if pos := indexRunes(folded, tr); pos >= 0 {
			mStart, mEnd = pos, pos+len(tr)
			break
		}
	}

	if mStart < 0 {
		end := min(len(orig), 90)
		out := string(orig[:end])
		if end < len(orig) {
			out += "..."
		}
		return out
	}

	ctxStart := max(mStart-28, 0)
	ctxEnd := min(mEnd+36, len(orig))
	var b strings.Builder
	if ctxStart > 0 {
		b.WriteString("...")
	}
	b.WriteString(string(orig[ctxStart:mStart]))
	b.WriteByte('[')
	b.WriteString(string(orig[mStart:mEnd]))
	b.WriteByte(']')
	b.WriteString(string(orig[mEnd:ctxEnd]))
	if ctxEnd < len(orig) {
		b.WriteString("...")
	}
	return b.String()
}

func indexRunes(haystack, needle []rune) int {
	limit := len(haystack) - len(needle)
	for i := 0; i <= limit; i++ {
		match := true
		for j := 0; j < len(needle); j++ {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
