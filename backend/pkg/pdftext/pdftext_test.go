package pdftext_test

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
)

func extractor(t *testing.T) pdftext.Extractor {
	t.Helper()

	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed (brew install poppler)")
	}

	return pdftext.Extractor{BinPath: "pdftotext", Timeout: 10 * time.Second}
}

func TestExtractText(t *testing.T) {
	text, err := extractor(t).Extract(context.Background(), testutil.MakePDF("Sudarshan Shetty", "Backend engineer: Java, Kafka (2 yrs)"))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(text, "Sudarshan Shetty") || !strings.Contains(text, "Java, Kafka (2 yrs)") {
		t.Errorf("text = %q", text)
	}
}

func TestExtractNoText(t *testing.T) {
	_, err := extractor(t).Extract(context.Background(), testutil.MakePDF())
	if !errors.Is(err, pdftext.ErrNoText) {
		t.Errorf("err = %v, want ErrNoText", err)
	}
}

func TestExtractBrokenFile(t *testing.T) {
	_, err := extractor(t).Extract(context.Background(), []byte("%PDF-1.4 not really a pdf"))
	if err == nil {
		t.Error("expected an error for a broken PDF")
	}
}
