package source

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestStripFillerKeepsTheJobAndDropsTheRest(t *testing.T) {
	jd := strings.Join([]string{
		"About Acme",
		"Acme is a leading platform that has been democratising commerce for millions of sellers across the country since 2015 and we are proud of it.",
		"",
		"About the role",
		"You will build payment services in Go and Java.",
		"",
		"Requirements",
		"• 1-3 years of backend experience",
		"• PostgreSQL and Kafka",
		strings.Repeat("• Ship code in Go every week and own it in production.\n", 6),
		"Benefits",
		"• Medical insurance for you and your family",
		"• Flexible leave",
		"",
		"Acme is an equal opportunity employer and considers applicants without regard to race, colour or religion.",
		"",
		"Nice to have",
		"• Kubernetes",
		"",
		"To all recruitment agencies",
		"We do not accept unsolicited resumes.",
	}, "\n")

	got := StripFiller(jd)
	for _, want := range []string{"About the role", "payment services in Go", "1-3 years", "PostgreSQL and Kafka", "Nice to have", "Kubernetes"} {
		if !strings.Contains(got, want) {
			t.Errorf("lost %q:\n%s", want, got)
		}
	}
	for _, gone := range []string{"democratising commerce", "Medical insurance", "Flexible leave", "equal opportunity", "unsolicited"} {
		if strings.Contains(got, gone) {
			t.Errorf("kept filler %q:\n%s", gone, got)
		}
	}
}

func TestStripFillerLeavesOddLayoutsAlone(t *testing.T) {
	short := "Backend engineer. Go and Kafka. Bengaluru."
	if got := StripFiller(short); got != short {
		t.Errorf("a short description must stay as it is: %q", got)
	}

	// a description that is almost all "About us" stays whole rather than losing the little that's left
	mostlyAbout := "About us\n" + strings.Repeat("We are a great company with a great culture and a great mission.\n", 30) + "Requirements\nGo"
	if got := StripFiller(mostlyAbout); got != mostlyAbout {
		t.Error("stripping more than 70% means the layout wasn't understood; keep the original")
	}
}

func TestStripFillerOnARealPosting(t *testing.T) {
	data, err := os.ReadFile("testdata/lever_postings.json")
	if err != nil {
		t.Fatal(err)
	}
	var postings []struct {
		DescriptionPlain string `json:"descriptionPlain"`
		AdditionalPlain  string `json:"additionalPlain"`
		Lists            []struct {
			Text    string `json:"text"`
			Content string `json:"content"`
		} `json:"lists"`
	}
	if err := json.Unmarshal(data, &postings); err != nil {
		t.Fatal(err)
	}

	p := postings[0]
	var b strings.Builder
	b.WriteString(p.DescriptionPlain + "\n")
	for _, l := range p.Lists {
		b.WriteString(l.Text + "\n" + HTMLToText(l.Content) + "\n")
	}
	b.WriteString(p.AdditionalPlain)
	full := CleanText(b.String())

	got := StripFiller(full)
	if len(got) >= len(full) {
		t.Fatalf("nothing was stripped (%d chars)", len(full))
	}
	if strings.Contains(got, "MeeCare") || strings.Contains(got, "Rights of Persons with Disabilities") {
		t.Errorf("benefits and accessibility statements should go:\n%s", got)
	}
	t.Logf("real posting: %d -> %d chars", len(full), len(got))
}
