package skills

import "testing"

func TestMentions(t *testing.T) {
	for _, c := range []struct {
		text, skill string
		want        bool
	}{
		{"Built services in Go using gRPC", "Go", true},
		{"We go live every week", "Go", false},
		{"JavaScript and more", "Java", false},
		{"JavaScript, java", "Java", true},
		{"Owned payment systems end to end", "Payment Systems", true},
		{"Series C start-up", "C", false},
		{"", "Kafka", false},
	} {
		if got := Mentions(c.text, c.skill); got != c.want {
			t.Errorf("Mentions(%q, %q) = %v", c.text, c.skill, got)
		}
	}
}
