package parser

import (
	"strings"

	"github.com/mkkurisu/NekoParse/core/models"
)

var attachedPrefixes = []string{
	"<attached:",
	"<eklendi:",
	"<angehängt:",
	"<adjunto:",
}

var fileAttachedSuffixes = []string{
	"(dosya ekli)",
	"(dosya eklendi)",
	"(file attached)",
	"(datei angehängt)",
	"(archivo adjunto)",
}

var mediaPrefixes = []string{
	"img-",
	"vid-",
	"ptt-",
	"aud-",
	"stk-",
	"doc-",
	"photo-",
	"video-",
	"audio-",
}

// BuildMediaIndex builds an O(1) lookup map from normalized key to actual filename on disk.
func BuildMediaIndex(filenames []string) map[string]string {
	idx := make(map[string]string, len(filenames))
	for _, name := range filenames {
		key := NormalizeFilenameKey(name)
		if key != "" {
			idx[key] = name
		}
	}
	return idx
}

func normalizeMediaIndex(available map[string]string) map[string]string {
	if len(available) == 0 {
		return nil
	}
	out := make(map[string]string, len(available))
	for k, v := range available {
		nk := NormalizeFilenameKey(k)
		if nk != "" {
			out[nk] = v
		}
		nv := NormalizeFilenameKey(v)
		if nv != "" {
			out[nv] = v
		}
	}
	return out
}

// BindMediaAndCleanBody matches a media file in body and strips only that attachment line.
func BindMediaAndCleanBody(body string, mediaIndex map[string]string) (filename string, mediaType models.MediaType, cleanedBody string) {
	if len(mediaIndex) == 0 || body == "" {
		return "", "", body
	}

	lines := strings.Split(body, "\n")
	matchedIdx := -1
	var matchedFile string
	var matchedType models.MediaType

	for idx, line := range lines {
		trimmed := strings.TrimSpace(StripInvisibleMarkers(line))
		if trimmed == "" {
			continue
		}
		if cand, ok := extractMediaCandidate(trimmed); ok {
			if diskName, found := mediaIndex[NormalizeFilenameKey(cand)]; found {
				matchedIdx = idx
				matchedFile = diskName
				matchedType = detectOrDoc(diskName)
				break
			}
		}
		if diskName, found := mediaIndex[NormalizeFilenameKey(trimmed)]; found {
			matchedIdx = idx
			matchedFile = diskName
			matchedType = detectOrDoc(diskName)
			break
		}
	}

	if matchedIdx < 0 {
		return "", "", body
	}

	remaining := make([]string, 0, len(lines)-1)
	for idx, line := range lines {
		if idx != matchedIdx {
			remaining = append(remaining, line)
		}
	}
	cleaned := strings.TrimSpace(strings.Join(remaining, "\n"))
	return matchedFile, matchedType, cleaned
}

func detectOrDoc(name string) models.MediaType {
	if mt, ok := models.DetectMediaType(name); ok {
		return mt
	}
	return models.MediaDocument
}

func extractMediaCandidate(line string) (string, bool) {
	lower := strings.ToLower(line)

	for _, prefix := range attachedPrefixes {
		if strings.HasPrefix(lower, prefix) && strings.HasSuffix(line, ">") {
			inner := line[:len(line)-1]
			if _, after, ok := strings.Cut(inner, ":"); ok {
				return strings.TrimSpace(after), true
			}
		}
	}

	for _, suffix := range fileAttachedSuffixes {
		if strings.HasSuffix(lower, suffix) {
			if parenIdx := strings.LastIndexByte(line, '('); parenIdx >= 0 {
				return strings.TrimSpace(line[:parenIdx]), true
			}
		}
	}

	for _, prefix := range mediaPrefixes {
		if strings.HasPrefix(lower, prefix) {
			fields := strings.Fields(line)
			if len(fields) > 0 && strings.ContainsRune(fields[0], '.') {
				return fields[0], true
			}
		}
	}

	return "", false
}
