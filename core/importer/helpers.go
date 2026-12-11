package importer

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mkkurisu/NekoParse/core/models"
)

// ProgressFunc receives throttled import stage updates.
type ProgressFunc func(models.ImportProgress)

const copyBufferSize = 64 * 1024

type progressEmitter struct {
	cb        ProgressFunc
	lastStage string
	lastEmit  time.Time
}

func newProgressEmitter(cb ProgressFunc) *progressEmitter {
	return &progressEmitter{cb: cb}
}

func (p *progressEmitter) Emit(stage string, current, total int64, msg string, force bool) {
	if p == nil || p.cb == nil {
		return
	}
	now := time.Now()
	if !force && stage == p.lastStage && now.Sub(p.lastEmit) < 100*time.Millisecond {
		return
	}
	p.lastStage = stage
	p.lastEmit = now
	p.cb(models.ImportProgress{
		Stage:   stage,
		Current: current,
		Total:   total,
		Message: msg,
	})
}

func newChatID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	), nil
}

func deriveTitle(sourceName, txtName string) string {
	base := strings.TrimSuffix(filepath.Base(sourceName), filepath.Ext(sourceName))
	txtBase := strings.TrimSuffix(filepath.Base(txtName), filepath.Ext(txtName))
	candidate := base
	if candidate == "" || candidate == "." {
		candidate = txtBase
	}
	for _, prefix := range []string{"WhatsApp Chat - ", "WhatsApp Sohbet - ", "WhatsApp-Chat mit "} {
		if strings.HasPrefix(candidate, prefix) {
			candidate = strings.TrimPrefix(candidate, prefix)
			break
		}
	}
	candidate = strings.TrimSpace(candidate)
	if candidate == "" || strings.EqualFold(candidate, "_chat") {
		return "WhatsApp Chat"
	}
	return candidate
}

type txtCandidate struct {
	path string
	size int64
}

func pickChatTxt(candidates []txtCandidate) (string, bool) {
	if len(candidates) == 0 {
		return "", false
	}
	var best string
	var bestSize int64 = -1
	for _, c := range candidates {
		lower := strings.ToLower(filepath.Base(c.path))
		if lower == "_chat.txt" {
			return c.path, true
		}
		if strings.HasPrefix(lower, "whatsapp") && best == "" {
			best = c.path
			bestSize = c.size
			continue
		}
		if c.size > bestSize && !strings.HasPrefix(strings.ToLower(filepath.Base(best)), "whatsapp") {
			best = c.path
			bestSize = c.size
		}
	}
	if best == "" {
		return candidates[0].path, true
	}
	return best, true
}

func copyFileStream(ctx context.Context, srcPath, dstPath string, buf []byte) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	in, err := os.Open(srcPath)
	if err != nil {
		return 0, err
	}
	defer in.Close()

	out, err := os.Create(dstPath)
	if err != nil {
		return 0, err
	}
	written, err := copyWithContext(ctx, out, in, buf)
	closeErr := out.Close()
	if err != nil {
		_ = os.Remove(dstPath)
		return 0, err
	}
	if closeErr != nil {
		_ = os.Remove(dstPath)
		return 0, closeErr
	}
	return written, nil
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader, buf []byte) (int64, error) {
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		n, rErr := src.Read(buf)
		if n > 0 {
			w, wErr := dst.Write(buf[:n])
			total += int64(w)
			if wErr != nil {
				return total, wErr
			}
			if w != n {
				return total, io.ErrShortWrite
			}
		}
		if errors.Is(rErr, io.EOF) {
			return total, nil
		}
		if rErr != nil {
			return total, rErr
		}
	}
}
