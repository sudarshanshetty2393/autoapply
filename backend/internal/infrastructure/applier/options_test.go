package applier

import "testing"

func TestPickOption(t *testing.T) {
	cases := []struct {
		name    string
		options []string
		value   string
		want    string
		ok      bool
	}{
		{"exact", []string{"Yes", "No"}, "no", "No", true},
		{"yes phrase", []string{"Yes, I am authorized", "No, I am not"}, "Yes", "Yes, I am authorized", true},
		{"no phrase", []string{"Yes - currently", "No"}, "No", "No", true},
		{"decline", []string{"Male", "Female", "I don't wish to answer"}, DeclineValue, "I don't wish to answer", true},
		{"decline prefer", []string{"Man", "Woman", "Prefer not to say"}, "prefer not to disclose", "Prefer not to say", true},
		{"range", []string{"0-1 years", "1-3 years", "3-5 years", "5+ years"}, "2", "1-3 years", true},
		{"open range", []string{"0-2", "3-5", "5+"}, "8", "5+", true},
		{"less than", []string{"Less than 1 year", "1-2 years"}, "0.5", "Less than 1 year", true},
		{"days up", []string{"Immediate", "15 days", "30 days", "60 days"}, "45", "60 days", true},
		{"immediate", []string{"Immediate", "15 days"}, "0", "Immediate", true},
		{"contains", []string{"Linkedin", "Naukri", "Others"}, "LinkedIn", "Linkedin", true},
		{"word inside", []string{"India +91", "British Indian Ocean Territory +246"}, "India", "India +91", true},
		{"ambiguous", []string{"Bengaluru North", "Bengaluru South"}, "Bengaluru", "", false},
		{"no match", []string{"He/him", "She/her"}, "Yes", "", false},
		{"not previously", []string{"I have not previously been employed at X", "I have been employed at X"}, "No", "", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := PickOption(c.options, c.value)
			if got != c.want || ok != c.ok {
				t.Fatalf("PickOption(%v, %q) = %q, %t; want %q, %t", c.options, c.value, got, ok, c.want, c.ok)
			}
		})
	}
}
