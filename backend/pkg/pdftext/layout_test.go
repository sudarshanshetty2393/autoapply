package pdftext

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// The test PDFs are synthetic resumes (made-up people), each with one typical ATS problem.
func layoutOf(t *testing.T, name string) Layout {
	t.Helper()
	bin, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("poppler is not installed")
	}
	pdf, err := os.ReadFile("testdata/" + name + ".pdf")
	if err != nil {
		t.Fatal(err)
	}
	l, err := Extractor{BinPath: bin, Timeout: 20 * time.Second}.Layout(context.Background(), pdf)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return l
}

func TestLayoutFindsTheProblems(t *testing.T) {
	good := layoutOf(t, "good")
	if good.Pages != 1 || good.TwoColumns || good.HeaderText != "" || good.FooterText != "" || good.LargeImage {
		t.Errorf("a clean one-column resume read as %+v", good)
	}
	if two := layoutOf(t, "two-column"); !two.TwoColumns {
		t.Errorf("two columns not found: %+v", two)
	}
	if head := layoutOf(t, "header-contact"); head.HeaderText == "" || head.TwoColumns {
		t.Errorf("contact details in the header not found: %+v", head)
	}
	if long := layoutOf(t, "long"); long.Pages < 2 {
		t.Errorf("pages = %d", long.Pages)
	}
	if scan := layoutOf(t, "scanned"); !scan.LargeImage || scan.Images == 0 {
		t.Errorf("a scanned page not seen as one big image: %+v", scan)
	}
}

func TestTwoColumnsIgnoresRightAlignedDetails(t *testing.T) {
	const w = 600.0
	var oneCol, twoCol []line
	cities := []string{"Bengaluru, Karnataka, India", "Pune, Maharashtra, India", "Remote, India (full time)", "Hyderabad, Telangana, India"}
	for i, city := range cities {
		y := float64(100 + i*60)
		role := line{xMin: 40, xMax: 260, yMin: y, yMax: y + 12, text: "Senior Software Engineer – Acme"}
		// right-aligned: every line ends at 560, so each starts somewhere else
		oneCol = append(oneCol, role, line{xMin: 560 - float64(len(city))*6, xMax: 560, yMin: y, yMax: y + 12, text: city})
		twoCol = append(twoCol, role, line{xMin: 320, xMax: 560, yMin: y, yMax: y + 12, text: "Built payment APIs handling traffic"})
	}
	if twoColumns(oneCol, w) {
		t.Error("right-aligned cities read as a second column")
	}
	if !twoColumns(twoCol, w) {
		t.Error("a real second column not found")
	}
}
