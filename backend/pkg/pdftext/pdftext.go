// Package pdftext extracts plain text from PDF bytes with poppler's pdftotext.
package pdftext

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// ErrNoText means the PDF has no text layer (for example a scanned image).
var ErrNoText = errors.New("pdftext: no text found")

type Extractor struct {
	BinPath string
	Timeout time.Duration
}

// Extract writes the PDF to an owner-only temp file, runs pdftotext -layout and
// returns the text. The temp file is always removed.
func (e Extractor) Extract(ctx context.Context, pdf []byte) (string, error) {
	tmp, err := os.CreateTemp("", "autoapply-resume-*.pdf")
	if err != nil {
		return "", fmt.Errorf("pdftext: temp file: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()

	if _, err := tmp.Write(pdf); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("pdftext: write temp file: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("pdftext: close temp file: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, e.Timeout)
	defer cancel()

	var stdout, stderr bytes.Buffer

	// binary path comes from config, the file is our own temp file
	cmd := exec.CommandContext(ctx, e.BinPath, "-layout", "-enc", "UTF-8", tmp.Name(), "-") //nolint:gosec // see above
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("pdftext: timed out after %s", e.Timeout)
		}
		return "", fmt.Errorf("pdftext: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	text := strings.TrimSpace(stdout.String())
	if text == "" {
		return "", ErrNoText
	}

	return text, nil
}
