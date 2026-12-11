package importer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mkkurisu/NekoParse/core/db"
	"github.com/mkkurisu/NekoParse/core/models"
	"github.com/mkkurisu/NekoParse/core/parser"
)

// ImportFolder imports an extracted WhatsApp export directory.
// When copyMedia is false (PC default), ZERO files are copied and media_root_path links directly to folderPath.
func ImportFolder(
	ctx context.Context,
	database *db.Database,
	managedChatsDir string,
	folderPath string,
	copyMedia bool,
	onProgress ProgressFunc,
) (models.ImportSummary, error) {
	totalStart := time.Now()
	emitter := newProgressEmitter(onProgress)
	emitter.Emit("preparing", 0, 0, "Scanning export folder", true)

	absFolder, err := filepath.Abs(folderPath)
	if err != nil {
		return models.ImportSummary{}, err
	}
	info, err := os.Stat(absFolder)
	if err != nil {
		return models.ImportSummary{}, err
	}
	if !info.IsDir() {
		return models.ImportSummary{}, fmt.Errorf("folderPath is not a directory: %s", folderPath)
	}

	entries, err := os.ReadDir(absFolder)
	if err != nil {
		return models.ImportSummary{}, err
	}

	chatID, err := newChatID()
	if err != nil {
		return models.ImportSummary{}, err
	}

	var txtCandidates []txtCandidate
	filenames := make([]string, 0, len(entries))
	sourcePaths := make([]string, 0, len(entries))

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return models.ImportSummary{}, err
		}
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, "._") {
			continue
		}
		fullPath := filepath.Join(absFolder, name)
		sourcePaths = append(sourcePaths, fullPath)
		filenames = append(filenames, name)
		if strings.EqualFold(filepath.Ext(name), ".txt") {
			fi, err := entry.Info()
			var sz int64
			if err == nil {
				sz = fi.Size()
			}
			txtCandidates = append(txtCandidates, txtCandidate{path: fullPath, size: sz})
		}
	}

	txtSrcPath, ok := pickChatTxt(txtCandidates)
	if !ok {
		return models.ImportSummary{}, fmt.Errorf("no WhatsApp .txt transcript found in %s", folderPath)
	}

	mediaRoot := absFolder
	txtParsePath := txtSrcPath
	var copyDur time.Duration

	if copyMedia {
		copyStart := time.Now()
		mediaRoot = filepath.Join(managedChatsDir, chatID)
		if err := os.MkdirAll(mediaRoot, 0o755); err != nil {
			return models.ImportSummary{}, err
		}
		buf := make([]byte, copyBufferSize)
		totalFiles := int64(len(sourcePaths))
		for i, src := range sourcePaths {
			name := filepath.Base(src)
			dst := filepath.Join(mediaRoot, name)
			emitter.Emit("copying", int64(i), totalFiles, "Copying "+name, false)
			if _, err := copyFileStream(ctx, src, dst, buf); err != nil {
				_ = os.RemoveAll(mediaRoot)
				return models.ImportSummary{}, err
			}
			if src == txtSrcPath {
				txtParsePath = dst
			}
		}
		copyDur = time.Since(copyStart)
	}

	mediaIndex := parser.BuildMediaIndex(filenames)
	title := deriveTitle(filepath.Base(absFolder), filepath.Base(txtSrcPath))
	summary, err := runParseAndInsert(
		ctx, database, chatID, title, mediaRoot, txtParsePath,
		mediaIndex, copyDur, totalStart, emitter,
	)
	if err != nil {
		if copyMedia {
			_ = os.RemoveAll(mediaRoot)
		}
		return models.ImportSummary{}, err
	}
	return summary, nil
}
