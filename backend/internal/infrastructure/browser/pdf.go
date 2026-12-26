package browser

import (
	"context"
	"fmt"
	"io"
	"regexp"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// PDFPrinter prints HTML pages to PDF with the pool's Chrome (A4 and margins come from the page's @page rule).
type PDFPrinter struct {
	Pool Pool
}

// PDF renders the HTML document and returns the PDF. The page has no network: everything it needs is inline.
func (p PDFPrinter) PDF(ctx context.Context, html []byte) ([]byte, error) {
	page, release, err := p.Pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer release()

	page = page.Context(ctx)
	if err := page.SetDocumentContent(string(html)); err != nil {
		return nil, fmt.Errorf("loading the resume page: %w", err)
	}
	if err := page.WaitLoad(); err != nil {
		return nil, fmt.Errorf("waiting for the resume page: %w", err)
	}

	var whole []byte
	for _, scale := range printScales {
		out, err := printAt(page, scale)
		if err != nil {
			return nil, err
		}
		if len(pageMark.FindAllIndex(out, 2)) < 2 { //nolint:mnd // two pages or more
			return out, nil
		}
		if whole == nil {
			whole = out
		}
	}

	return whole, nil // it really takes more pages: full size reads best
}

// printScales: a page that runs over by a few lines is printed a little smaller so it stays one page. The web preview
// (page-preview.tsx) does the same.
var printScales = []float64{1, 0.95, 0.9}

// pageMark is written once for each page of Chrome's PDFs.
var pageMark = regexp.MustCompile(`/Type\s*/Page\b[^s]`)

func printAt(page *rod.Page, scale float64) ([]byte, error) {
	stream, err := page.PDF(&proto.PagePrintToPDF{PreferCSSPageSize: true, PrintBackground: true, Scale: &scale})
	if err != nil {
		return nil, fmt.Errorf("printing the resume: %w", err)
	}

	return io.ReadAll(stream)
}
