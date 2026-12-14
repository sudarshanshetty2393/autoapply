package pdftext

import "testing"

func TestHasPhone(t *testing.T) {
	for s, want := range map[string]bool{
		"+91 98765 43210":                true,
		"(+91) 98765-43210":              true,
		"9876543210":                     true,
		"B.Tech, 2019 - 2023":            false,
		"(2019 - 2021)":                  false,
		"Jun 2021 - Mar 2023":            false,
		"Grew users 1,200 to 45,000":     false,
		"CGPA 8.7 · 2019-2023 · Rank 12": false,
	} {
		if got := HasPhone(s); got != want {
			t.Errorf("HasPhone(%q) = %v", s, got)
		}
	}
	if !HasContact("arjun@example.test") || HasContact("Bengaluru, Karnataka") {
		t.Error("HasContact")
	}
}
