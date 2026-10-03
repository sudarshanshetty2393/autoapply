package source

import (
	"crypto/sha256"
	"encoding/hex"
	"html"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var (
	multiSpace   = regexp.MustCompile(`[ \t\x{00a0}]+`)
	multiNewline = regexp.MustCompile(`\n{3,}`)
	blockTags    = "p, div, br, li, ul, ol, h1, h2, h3, h4, h5, h6, tr, section, article"
)

// HTMLToText turns job-description HTML into readable plain text, keeping
// paragraph and list breaks. Input may be HTML-escaped (Greenhouse).
func HTMLToText(raw string) string {
	if raw == "" {
		return ""
	}

	unescaped := html.UnescapeString(raw)

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(unescaped))
	if err != nil {
		return CleanText(unescaped)
	}

	doc.Find("script, style").Remove()
	doc.Find("li").Each(func(_ int, s *goquery.Selection) { s.PrependHtml("• ") })
	doc.Find(blockTags).Each(func(_ int, s *goquery.Selection) { s.AppendHtml("\n") })

	return CleanText(doc.Text())
}

// CleanText collapses runs of spaces and blank lines.
func CleanText(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r", ""), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(multiSpace.ReplaceAllString(line, " "))
	}

	return strings.TrimSpace(multiNewline.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
}

// Hash is the sha256 hex of s (JD hash, dedup hash).
func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// DedupKey identifies "the same job" across reposts: company + title + first location.
func DedupKey(companyId string, title string, locations []string) string {
	location := ""
	if len(locations) > 0 {
		location = locations[0]
	}

	normalize := func(v string) string { return strings.Join(strings.Fields(strings.ToLower(v)), " ") }

	return Hash(companyId + "|" + normalize(title) + "|" + normalize(location))
}
