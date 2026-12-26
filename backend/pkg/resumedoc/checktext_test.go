package resumedoc

import (
	"slices"
	"strings"
	"testing"
)

func TestCheckText(t *testing.T) {
	doc := Doc{
		Skills:     []string{"Java", "Kafka"},
		Experience: []Role{{Title: "Backend Developer", Company: "Acme", Bullets: []string{"Built Kafka consumers handling 20,000 events a day"}}},
	}
	about := About{Title: "Kubernetes Engineer 2", Company: "Hevo Data"}
	for _, c := range []struct {
		line string
		keep bool
	}{
		{"I'm applying for the Kubernetes Engineer 2 role at Hevo Data.", true},
		{"At Acme I built Kafka consumers in Java.", true},
		{"My consumers handle 20,000 events a day.", true},
		{"Would you be open to referring me?", true},
		{"I have run Kubernetes in production.", false},
		{"My consumers handle 90,000 events a day.", false},
		{"I worked at Google before that.", false},
	} {
		left, removed := CheckText(doc, "", c.line, nil, about)
		if (left == c.line) != c.keep || slices.Contains(removed, c.line) == c.keep {
			t.Errorf("%q: kept %q, removed %q", c.line, left, removed)
		}
	}
	if left, _ := CheckText(doc, "", "My consumers handle 20\u202f000 events.", nil, about); left != "My consumers handle 20,000 events." {
		t.Errorf("spaced number: %q", left)
	}
	left, _ := CheckText(doc, "", "I use Java. I use Rust.\n\nI use Kafka.", nil, about)
	if left != "I use Java.\n\nI use Kafka." || strings.Contains(left, "Rust") {
		t.Errorf("paragraphs: %q", left)
	}
}

func TestCheckTextTurnsDownInventedExperience(t *testing.T) {
	doc := Doc{
		Skills: []string{"Go", "Java 8", "Kafka"},
		Experience: []Role{{Title: "Backend Developer", Company: "Acme", Start: "Jan 2023", Bullets: []string{
			"Cut API latency by 40% for 6 teams", "Processed 20,000 events a day",
		}}},
	}
	mongo, stripe := About{Title: "Backend Engineer", Company: "MongoDB", Years: 2.6}, About{Title: "Staff Kubernetes Engineer", Company: "Stripe", Years: 2.6}
	for _, c := range []struct {
		about About
		line  string
		keep  bool
	}{
		{mongo, "I have run MongoDB in production and tuned MongoDB clusters.", false},
		{mongo, "I'm applying for the Backend Engineer role at MongoDB.", true},
		{mongo, "I'm excited that I have run MongoDB clusters.", false},
		{mongo, "MongoDB's work on storage interests me.", true},
		{mongo, "I'm a Backend Engineer who builds Go services.", true},
		{stripe, "I worked at Stripe as a Staff Kubernetes Engineer.", false},
		{stripe, "I am a Staff Kubernetes Engineer.", false},
		{stripe, "I worked on Kafka and would like to join Stripe.", true},
		{stripe, "Could you refer me for the Staff Kubernetes Engineer opening at Stripe?", true},
		{stripe, "I have 8 years of experience.", false},
		{stripe, "I have 3 years of experience.", true},
		{stripe, "I led 40 engineers.", false},
		{stripe, "I led 6 engineers.", false},
		{stripe, "I grew revenue by 40%.", false},
		{stripe, "I cut latency 40% across the API.", true},
		{stripe, "My services at Acme handle 20,000 events daily.", true},
		{stripe, "I have built Go services at Acme since 2023.", true},
	} {
		if left, _ := CheckText(doc, "", c.line, nil, c.about); (left == c.line) != c.keep {
			t.Errorf("%q: kept %v, want %v", c.line, left == c.line, c.keep)
		}
	}
}
