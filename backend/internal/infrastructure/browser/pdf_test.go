package browser

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// TEST_BROWSER=1 (BROWSER_BINPATH for a Chrome that isn't installed) prints both templates with a real Chrome and
// reads them back the way the ATS check does: one page, one column, every heading as plain words.
func TestPrintedResumesReadCleanly(t *testing.T) {
	if os.Getenv("TEST_BROWSER") != "1" {
		t.Skip("set TEST_BROWSER=1 to print with a real browser")
	}
	bin, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("poppler is not installed")
	}

	pool := NewPool(config.BrowserConfig{MaxPages: 1, Headless: true, BinPath: os.Getenv("BROWSER_BINPATH")})
	defer pool.Close()
	printer := PDFPrinter{Pool: pool}
	ex := pdftext.Extractor{BinPath: bin, Timeout: 20 * time.Second}

	doc := resumedoc.Doc{
		Summary: "Backend developer building payment APIs in Java and Spring Boot.",
		Skills:  []string{"Java", "Spring Boot", "PostgreSQL", "Kafka"},
		Experience: []resumedoc.Role{{
			Title: "Backend Developer", Company: "Acme Payments", Location: "Bengaluru, Karnataka, India",
			Start: "Jun 2024", End: "Present", Bullets: []string{"Built payment APIs handling 20,000 requests a day"},
		}},
		Education: []resumedoc.School{{Degree: "B.Tech, Computer Science", Institution: "Pune Institute of Technology", Start: "2020", End: "2024"}},
	}
	contact := resumedoc.Contact{Name: "Arjun Mehta", Email: "arjun@example.test", Phone: "+91 98765 43210", Links: []string{"linkedin.com/in/arjun"}}

	for _, tmpl := range resumedoc.Templates {
		html, err := resumedoc.HTML(doc, contact, tmpl, doc.Order(nil))
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		pdf, err := printer.PDF(ctx, html)
		cancel()
		if err != nil || !bytes.HasPrefix(pdf, []byte("%PDF")) {
			t.Fatalf("%s: %v", tmpl, err)
		}
		layout, err := ex.Layout(context.Background(), pdf)
		if err != nil || layout.Pages != 1 || layout.TwoColumns || layout.HeaderText != "" || layout.Images != 0 {
			t.Errorf("%s reads as %+v, %v", tmpl, layout, err)
		}
		text, _ := ex.Extract(context.Background(), pdf)
		for _, want := range []string{"EXPERIENCE", "EDUCATION", "SKILLS", "arjun@example.test", "20,000 requests"} {
			if !bytes.Contains([]byte(text), []byte(want)) {
				t.Errorf("%s: %q not read back from the PDF", tmpl, want)
			}
		}
	}
}

func TestAPageAFewLinesTooLongStaysOnePage(t *testing.T) {
	if os.Getenv("TEST_BROWSER") != "1" {
		t.Skip("set TEST_BROWSER=1 to print with a real browser")
	}
	pool := NewPool(config.BrowserConfig{MaxPages: 1, Headless: true, BinPath: os.Getenv("BROWSER_BINPATH")})
	defer pool.Close()
	printer := PDFPrinter{Pool: pool}
	for lines, want := range map[int]int{40: 1, 56: 1, 90: 2} { // 52 lines fill a page
		html := `<style>@page{size:A4;margin:14mm 15mm} p{margin:0;font:10.2pt/1.42 Arial}</style>` +
			strings.Repeat("<p>Built a service</p>", lines)
		out, err := printer.PDF(context.Background(), []byte(html))
		if err != nil {
			t.Fatal(err)
		}
		if got := len(pageMark.FindAllIndex(out, -1)); got != want {
			t.Errorf("%d lines: %d pages, want %d", lines, got, want)
		}
	}
}
