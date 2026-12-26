package source

import "testing"

func TestYearsAskedForWithoutTheWordExperience(t *testing.T) {
	for text, want := range map[string]string{
		"Basic qualifications\n- 3+ years of non-internship professional software development": "3+ years",
		"• 2–5 years in data science, applied machine learning":                                "2–5 years",
		"At least 12 years of combined finance and ERP":                                        "At least 12 years",
		"supported over a period of at least 3 years. You will":                                "",
		"You must be at least 18 years of age":                                                 "",
		"With our 20+ years of heritage we lead":                                               "",
		"Java.\nPreferred qualifications\n- 5+ years of Kafka":                                 "",
		"5 years of experience in Go; 8+ years of anything":                                    "5 years",
	} {
		if got := findExperience(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}
