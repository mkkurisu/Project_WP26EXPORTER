package importer

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/mkkurisu/NekoParse/core/db"
	"github.com/mkkurisu/NekoParse/core/models"
	"github.com/mkkurisu/NekoParse/core/parser"
)

// ImportZip opens zipPath and streams its contents into managedChatsDir/<chatID>/.
func ImportZip(
	ctx context.Context,
	database *db.Database,
	managedChatsDir string,
	zipPath string,
	onProgress ProgressFunc,
) (models.ImportSummary, error) {
	f, err := os.Open(zipPath)
	if err != nil {
		return models.ImportSummary{}, err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return models.ImportSummary{}, err
	}
	return ImportZipReader(ctx, database, managedChatsDir, f, st.Size(), filepath.Base(zipPath), onProgress)
}

// ImportZipReader streams a ZIP archive directly from an io.ReaderAt (e.g. an Android FD) without double-copying.
func ImportZipReader(
	ctx context.Context,
	database *db.Database,
	managedChatsDir string,
	r io.ReaderAt,
	size int64,
	sourceName string,
	onProgress ProgressFunc,
) (models.ImportSummary, error) {
	totalStart := time.Now()
	emitter := newProgressEmitter(onProgress)
	emitter.Emit("preparing", 0, 0, "Opening ZIP archive", true)

	zr, err := zip.NewReader(r, size)
	if err != nil {
		return models.ImportSummary{}, fmt.Errorf("open zip: %w", err)
	}

	chatID, err := newChatID()
	if err != nil {
		return models.ImportSummary{}, err
	}

	mediaRoot := filepath.Join(managedChatsDir, chatID)
	if err := os.MkdirAll(mediaRoot, 0o755); err != nil {
		return models.ImportSummary{}, err
	}

	extractStart := time.Now()
	totalFiles := int64(len(zr.File))
	buf := make([]byte, copyBufferSize)
	filenames := make([]string, 0, len(zr.File))
	var txtCandidates []txtCandidate

	for i, zf := range zr.File {
		if err := ctx.Err(); err != nil {
			_ = os.RemoveAll(mediaRoot)
			return models.ImportSummary{}, err
		}
		if zf.FileInfo().IsDir() {
			continue
		}
		cleanRel, ok := validateZipEntryPath(zf.Name)
		if !ok {
			_ = os.RemoveAll(mediaRoot)
			return models.ImportSummary{}, fmt.Errorf("unsafe zip entry path: %q", zf.Name)
		}
		if shouldIgnoreZipEntry(cleanRel) {
			continue
		}

		baseName := path.Base(cleanRel)
		dstPath := filepath.Join(mediaRoot, baseName)
		emitter.Emit("extracting", int64(i), totalFiles, "Extracting "+baseName, false)

		if err := extractZipEntry(ctx, zf, dstPath, buf); err != nil {
			_ = os.RemoveAll(mediaRoot)
			return models.ImportSummary{}, err
		}

		filenames = append(filenames, baseName)
		if strings.EqualFold(filepath.Ext(baseName), ".txt") {
			txtCandidates = append(txtCandidates, txtCandidate{
				path: dstPath,
				size: int64(zf.UncompressedSize64),
			})
		}
	}
	copyDur := time.Since(extractStart)

	txtPath, ok := pickChatTxt(txtCandidates)
	if !ok {
		_ = os.RemoveAll(mediaRoot)
		return models.ImportSummary{}, fmt.Errorf("no WhatsApp .txt transcript found in archive %s", sourceName)
	}

	mediaIndex := parser.BuildMediaIndex(filenames)
	title := deriveTitle(sourceName, filepath.Base(txtPath))
	summary, err := runParseAndInsert(
		ctx, database, chatID, title, mediaRoot, txtPath,
		mediaIndex, copyDur, totalStart, emitter,
	)
	if err != nil {
		_ = os.RemoveAll(mediaRoot)
		return models.ImportSummary{}, err
	}
	return summary, nil
}

func validateZipEntryPath(raw string) (string, bool) {
	if raw == "" || strings.ContainsRune(raw, '\\') || strings.ContainsRune(raw, '\x00') {
		return "", false
	}
	if strings.HasPrefix(raw, "/") || (len(raw) >= 2 && raw[1] == ':') {
		return "", false
	}
	for _, seg := range strings.Split(raw, "/") {
		if seg == ".." {
			return "", false
		}
	}
	cleaned := path.Clean(raw)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", false
	}
	return cleaned, true
}

func shouldIgnoreZipEntry(cleaned string) bool {
	if strings.HasPrefix(cleaned, "__MACOSX/") || cleaned == "__MACOSX" {
		return true
	}
	base := path.Base(cleaned)
	return strings.HasPrefix(base, "._")
}

func extractZipEntry(ctx context.Context, zf *zip.File, dstPath string, buf []byte) error {
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	_, copyErr := copyWithContext(ctx, out, rc, buf)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(dstPath)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(dstPath)
		return closeErr
	}
	return nil
}
