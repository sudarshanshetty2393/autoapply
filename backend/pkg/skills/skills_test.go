package skills

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	d := Default()

	cases := map[string]string{
		"golang":        "Go",
		"  K8S ":        "Kubernetes",
		"react.js":      "React",
		"postgres":      "PostgreSQL",
		"springboot":    "Spring Boot",
		"Some New Tool": "Some New Tool",
		"spring   boot": "Spring Boot",
	}

	for in, want := range cases {
		if got := d.Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSuggestWholeWords(t *testing.T) {
	d := Default()

	text := `Backend engineer. Java, Spring Boot, Kafka. Built REST APIs in Java.
Some JavaScript and TypeScript on the side. Languages: Go (Gin), Python.
Please go to the link. Deployed on k8s with Docker. Used C++ and C# earlier.`

	got := d.Suggest(text, 0)
	want := map[string]bool{
		"Java": true, "Spring Boot": true, "Kafka": true, "REST APIs": true, "JavaScript": true,
		"TypeScript": true, "Go": true, "Gin": true, "Python": true, "Kubernetes": true,
		"Docker": true, "C++": true, "C#": true,
	}

	gotSet := map[string]bool{}
	for _, s := range got {
		gotSet[s] = true
	}

	for name := range want {
		if !gotSet[name] {
			t.Errorf("missing %q in %v", name, got)
		}
	}

	if got[0] != "Java" {
		t.Errorf("most frequent should be Java, got %v", got)
	}

	if gotSet["Spring"] {
		t.Errorf("Spring must not be counted inside Spring Boot: %v", got)
	}

	if gotSet["C"] {
		t.Errorf("plain C must not match inside C++ or C#: %v", got)
	}
}

func TestSuggestIgnoresEnglishGo(t *testing.T) {
	got := Default().Suggest("We go to great lengths. Let's go ahead.", 0)
	if len(got) != 0 {
		t.Errorf("expected no skills, got %v", got)
	}
}

func TestSuggestLimit(t *testing.T) {
	got := Default().Suggest("Java Java Python Docker", 2)
	if !reflect.DeepEqual(got, []string{"Java", "Docker"}) {
		t.Errorf("got %v", got)
	}
}

func TestSearch(t *testing.T) {
	got := Default().Search("spr", 5)
	if len(got) == 0 || got[0].Name != "Spring Boot" {
		t.Errorf("Search(spr) = %+v", got)
	}
}

func TestSuggestIgnoresLettersAndWordsThatAreNotSkills(t *testing.T) {
	d := Default()
	for text, want := range map[string]string{
		"You will make sure our R&D team at a Series C startup reports to the C-level.": "",
		"C, C++ and R":                          "C,C++,R",
		"C":                                     "C",
		"Built with Make, golang; Node.JS too.": "Go,Make,Node.js",
	} {
		got := d.Suggest(text, 0)
		slices.Sort(got)
		if strings.Join(got, ",") != want {
			t.Errorf("%q: %v, want %s", text, got, want)
		}
	}
}
