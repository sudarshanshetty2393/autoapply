package pdftext

import (
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Layout is what the page geometry of a resume shows: the things that trip up applicant tracking systems.
type Layout struct {
	Pages int `json:"pages"`
	// TwoColumns: text sits in side-by-side columns somewhere (an ATS often reads across both and mixes sections)
	TwoColumns bool `json:"twoColumns"`
	// HeaderText and FooterText: text in the page's top or bottom margin, which many ATS skip
	HeaderText string `json:"headerText,omitempty"`
	FooterText string `json:"footerText,omitempty"`
	// Images: pictures on the pages (a photo, icons drawn as images, or a scanned page)
	Images int `json:"images"`
	// LargeImage: an image covering most of a page (a scanned resume or a designed background)
	LargeImage bool `json:"largeImage"`
}

const (
	marginShare     = 0.045 // the top and bottom 4.5% of a page count as header and footer
	leftColumnEnd   = 0.5   // a left-column line ends before the middle of the page
	rightColumnFrom = 0.33  // a right-column line starts past a third of the page
	minColumnLines  = 4     // both columns need at least this many lines side by side
	minColumnChars  = 18    // shorter lines (a right-aligned date, a page number) don't make a column
	largeImageShare = 0.5   // an image wider than half the page
	minImagePixels  = 40    // smaller images are bullets or dividers
	pointsPerInch   = 72
	ownerOnly       = 0o600 // the temp copy of the resume is readable by this process only
	maxMarginText   = 200   // keep header and footer text short in the report
	columnSnap      = 4     // lines starting within 4pt of each other start "at the same x"
	minImagePoints  = 30    // narrower images on the page (bullets, small logos at high resolution) are not counted
)

// dateLike: a line that starts with a date ("Jun 2023", "2021", "Present"), as dates often sit on the right
var dateLike = regexp.MustCompile(`(?i)^[\s(]*(((jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?\s*)?\d{4}` +
	`|present|current|now)\b`)

// Layout reads the page geometry with pdftotext -bbox-layout and the images with pdfimages -list. Errors from the
// image listing are ignored (images are a detail); a geometry error is returned.
func (e Extractor) Layout(ctx context.Context, pdf []byte) (Layout, error) {
	dir, err := os.MkdirTemp("", "autoapply-layout-*")
	if err != nil {
		return Layout{}, fmt.Errorf("pdftext: temp dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()

	path := filepath.Join(dir, "resume.pdf")
	// the path is our own temp dir and a fixed name
	if err := os.WriteFile(path, pdf, ownerOnly); err != nil { //nolint:gosec // see above
		return Layout{}, fmt.Errorf("pdftext: write temp file: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, e.Timeout)
	defer cancel()

	geometry, err := e.run(ctx, e.BinPath, "-bbox-layout", "-enc", "UTF-8", path, "-")
	if err != nil {
		return Layout{}, err
	}
	layout, err := readGeometry(geometry)
	if err != nil {
		return Layout{}, err
	}

	// pdfimages sits next to pdftotext in every poppler install
	images, imgErr := e.run(ctx, filepath.Join(filepath.Dir(e.BinPath), "pdfimages"), "-list", path)
	if imgErr == nil {
		layout.Images, layout.LargeImage = readImages(images, layout.pageWidthPx)
	}

	return layout.Layout, nil
}

func (e Extractor) run(ctx context.Context, bin string, args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	// the binary comes from config, the arguments are our own temp file and fixed flags
	cmd := exec.CommandContext(ctx, bin, args...) //nolint:gosec // see above
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("pdftext: timed out after %s", e.Timeout)
		}
		return nil, fmt.Errorf("pdftext: %s: %w: %s", filepath.Base(bin), err, strings.TrimSpace(stderr.String()))
	}

	return stdout.Bytes(), nil
}

type line struct {
	xMin, xMax, yMin, yMax float64
	text                   string
}

type geometry struct {
	Layout
	pageWidthPx float64 // the first page's width, in points (pdfimages reports pixels at 72 dpi = points)
}

// geometryReader walks pdftotext's XHTML: <page width height> … <line xMin…> <word yMin yMax>text</word> …
type geometryReader struct {
	g            geometry
	pageW, pageH float64
	lines        []line
	cur          *line
	inWord       bool
	header       [][]string // margin words, per page
	footer       [][]string
	zone         *[]string // the margin list the current word belongs to, if any
}

func readGeometry(doc []byte) (geometry, error) {
	r := &geometryReader{}
	dec := xml.NewDecoder(bytes.NewReader(doc))
	dec.Strict = false

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			r.start(t)
		case xml.CharData:
			r.text(string(t))
		case xml.EndElement:
			r.end(t.Name.Local)
		}
	}
	r.finishPage()

	if r.g.Pages == 0 {
		return geometry{}, ErrNoText
	}
	r.g.HeaderText = clip(marginText(r.header), maxMarginText)
	r.g.FooterText = clip(marginText(r.footer), maxMarginText)

	return r.g, nil
}

func (r *geometryReader) start(t xml.StartElement) {
	switch t.Name.Local {
	case "page":
		r.finishPage()
		r.g.Pages++
		r.header, r.footer = append(r.header, nil), append(r.footer, nil)
		r.pageW, r.pageH = attr(t, "width"), attr(t, "height")
		if r.g.pageWidthPx == 0 {
			r.g.pageWidthPx = r.pageW
		}
	case "line":
		r.lines = append(r.lines, line{xMin: attr(t, "xMin"), xMax: attr(t, "xMax"), yMin: attr(t, "yMin"), yMax: attr(t, "yMax")})
		r.cur = &r.lines[len(r.lines)-1]
	case "word":
		r.inWord, r.zone = true, nil
		if r.cur == nil || r.pageH <= 0 || len(r.header) == 0 {
			return
		}
		switch {
		case attr(t, "yMax") < r.pageH*marginShare:
			r.zone = &r.header[len(r.header)-1]
		case attr(t, "yMin") > r.pageH*(1-marginShare):
			r.zone = &r.footer[len(r.footer)-1]
		}
	}
}

func (r *geometryReader) text(data string) {
	if !r.inWord || r.cur == nil {
		return
	}
	word := strings.TrimSpace(data)
	r.cur.text = strings.TrimSpace(r.cur.text + " " + word)
	if r.zone != nil {
		*r.zone = append(*r.zone, word)
	}
}

func (r *geometryReader) end(name string) {
	switch name {
	case "word":
		r.inWord, r.zone = false, nil
	case "line":
		r.cur = nil
	}
}

func (r *geometryReader) finishPage() {
	if r.pageW > 0 && twoColumns(r.lines, r.pageW) {
		r.g.TwoColumns = true
	}
	r.lines, r.cur = r.lines[:0], nil
}

// marginText is the header (or footer) text worth reporting: a real running header repeats on every page, and
// contact details in the margin matter even on one page. Body text that just sits close to the edge is neither.
func marginText(pages [][]string) string {
	seen := map[string]int{}
	for _, words := range pages {
		if t := strings.Join(words, " "); t != "" {
			seen[t]++
		}
	}
	for _, words := range pages {
		t := strings.Join(words, " ")
		if t != "" && (HasContact(t) || (len(pages) > 1 && seen[t] == len(pages))) {
			return t
		}
	}

	return ""
}

// twoColumns: a column of text starts at one x past a third of the page, beside lines of a left column (their
// vertical ranges overlap), at least minColumnLines times. Right-aligned text beside a one-column resume (a city, a
// date) starts at a different x on every line, and short right lines and dates don't count, so it stays one column.
func twoColumns(lines []line, pageW float64) bool {
	// the left column may be short words (a skills sidebar); the right one must be real lines of text
	var left, right []line
	for _, l := range lines {
		switch {
		case l.xMax < pageW*leftColumnEnd && l.text != "":
			left = append(left, l)
		case l.xMin > pageW*rightColumnFrom && len([]rune(l.text)) >= minColumnChars && !dateLike.MatchString(l.text):
			right = append(right, l)
		}
	}
	if len(left) < minColumnLines || len(right) < minColumnLines {
		return false
	}

	// right lines beside a left line, grouped by where they start
	starts := map[int]int{}
	for _, r := range right {
		for _, l := range left {
			if r.yMin < l.yMax && l.yMin < r.yMax {
				starts[int(math.Round(r.xMin/columnSnap))]++
				break
			}
		}
	}
	for _, n := range starts {
		if n >= minColumnLines {
			return true
		}
	}

	return false
}

// readImages counts the images pdfimages lists, ignoring tiny ones, and notes one that covers most of a page.
func readImages(list []byte, pageWidth float64) (int, bool) {
	count, large := 0, false
	sc := bufio.NewScanner(bytes.NewReader(list))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		// page num type width height ... x-ppi y-ppi ...
		if len(f) < 13 || f[2] != "image" {
			continue
		}
		w, _ := strconv.ParseFloat(f[3], 64)
		ppi, err := strconv.ParseFloat(f[12], 64)
		// the image's width on the page in points (pixels / ppi * 72); without a ppi, its pixels
		onPage := w
		if err == nil && ppi > 0 {
			onPage = w / ppi * pointsPerInch
		}
		if onPage < minImagePoints || w < minImagePixels {
			continue
		}
		count++
		if pageWidth > 0 && onPage > pageWidth*largeImageShare {
			large = true
		}
	}

	return count, large
}

func attr(t xml.StartElement, name string) float64 {
	for _, a := range t.Attr {
		if a.Name.Local == name {
			v, _ := strconv.ParseFloat(a.Value, 64)
			return v
		}
	}

	return 0
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}

	return s
}
