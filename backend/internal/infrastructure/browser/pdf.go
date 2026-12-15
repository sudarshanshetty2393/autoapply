package browser

import (
	"context"
	"fmt"
	"io"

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

	stream, err := page.PDF(&proto.PagePrintToPDF{PreferCSSPageSize: true, PrintBackground: true})
	if err != nil {
		return nil, fmt.Errorf("printing the resume: %w", err)
	}

	return io.ReadAll(stream)
}
