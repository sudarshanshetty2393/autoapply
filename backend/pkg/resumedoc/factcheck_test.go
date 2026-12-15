package resumedoc

import (
	"strings"
	"testing"
)

func original() Doc {
	return Doc{
		Summary: "Backend developer working with Java.",
		Skills:  []string{"Java", "Spring Boot", "PostgreSQL", "Kafka"},
		Experience: []Role{{Title: "Backend Developer", Company: "Acme Payments", Start: "06/2024", End: "current", Bullets: []string{
			"Worked on payment APIs using Java and Spring Boot, about 20,000 requests a day",
			"Helped move batch jobs to Kafka",
		}}},
		Projects: []Project{{Name: "Expense tracker", Tech: []string{"React"}, Bullets: []string{"Made an expense tracker app"}}},
	}
}

func TestApplyKeepsOnlySupportedChanges(t *testing.T) {
	out, removed := Apply(original(), "", Rewrite{
		Summary: "Backend developer building payment APIs in Java and Spring Boot. Experience with Kafka.",
		Skills:  []string{"Kafka", "Java", "Kubernetes", "Spring Boot"},
		Bullets: map[string]string{
			"E1.1": "Built payment APIs in Java and Spring Boot handling 20,000 requests a day",
			"E1.2": "Moved batch jobs to Kafka, cutting run time by 40%", // 40% is invented
			"P1.1": "Built an expense tracker in React for Flipkart",     // Flipkart is invented
		},
	})

	if out.Experience[0].Bullets[0] != "Built payment APIs in Java and Spring Boot handling 20,000 requests a day" {
		t.Errorf("a supported rewrite was refused: %q", out.Experience[0].Bullets[0])
	}
	if out.Experience[0].Bullets[1] != "Helped move batch jobs to Kafka" || out.Projects[0].Bullets[0] != "Made an expense tracker app" {
		t.Errorf("an invention got through: %q / %q", out.Experience[0].Bullets[1], out.Projects[0].Bullets[0])
	}
	if !strings.HasPrefix(out.Summary, "Backend developer building") {
		t.Errorf("summary = %q", out.Summary)
	}
	if strings.Join(out.Skills, ",") != "Kafka,Java,Spring Boot,PostgreSQL" {
		t.Errorf("skills = %v (Kubernetes dropped, PostgreSQL kept)", out.Skills)
	}
	reasons := []string{}
	for _, r := range removed {
		reasons = append(reasons, r.Reason)
	}
	for _, want := range []string{"40", "Flipkart", "Kubernetes"} {
		if !strings.Contains(strings.Join(reasons, " | "), want) {
			t.Errorf("no removal for %s in %v", want, reasons)
		}
	}
	if out.Experience[0].Start != "Jun 2024" || out.Experience[0].End != "Present" {
		t.Errorf("dates = %s – %s", out.Experience[0].Start, out.Experience[0].End)
	}
}

func TestApplyNeverLosesABullet(t *testing.T) {
	out, _ := Apply(original(), "", Rewrite{}) // the AI answered nothing
	orig := original()
	if len(out.Experience[0].Bullets) != 2 || out.Experience[0].Bullets[1] != orig.Experience[0].Bullets[1] || len(out.Skills) != 4 {
		t.Errorf("content lost: %+v", out)
	}
	// the original is untouched
	if orig.Experience[0].Start != "06/2024" {
		t.Error("Apply changed its input")
	}
}

func TestNormalizeDate(t *testing.T) {
	for in, want := range map[string]string{
		"06/2024": "Jun 2024", "June 2023": "Jun 2023", "Sept. 2021": "Sep 2021", "Jan '22": "Jan 2022",
		"2020": "2020", "Till date": "Present", "currently": "Present", "Summer 2022": "Summer 2022", "13/2024": "13/2024",
	} {
		if got := NormalizeDate(in); got != want {
			t.Errorf("NormalizeDate(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOrderPutsFreshersEducationFirst(t *testing.T) {
	if got := (Doc{}).Order(nil)[1]; got != SectionEducation {
		t.Errorf("a fresher's second section is %s", got)
	}
	if got := original().Order(nil)[1]; got != SectionExperience {
		t.Errorf("an experienced candidate's second section is %s", got)
	}
	custom := Doc{Sections: []string{SectionSkills, "nonsense", SectionSummary}}.Order(nil)
	if custom[0] != SectionSkills || custom[1] != SectionSummary || len(custom) != len(AllSections) {
		t.Errorf("custom order = %v", custom)
	}
}

func TestPrintedHeadingsSkipEmptySections(t *testing.T) {
	d := original()
	if got := strings.Join(d.PrintedHeadings(d.Order(nil)), ","); got != "Summary,Experience,Projects,Skills" {
		t.Errorf("headings = %s", got)
	}
}

func TestFactCheckHoles(t *testing.T) {
	orig := original()
	orig.Experience[0].Bullets = append(orig.Experience[0].Bullets, "Managed 12 engineers")
	orig.Experience[0].Location = "Bengaluru"
	for id, invented := range map[string]string{
		"E1.1": "Microsoft-certified engineer. Google trained on payment APIs using Java", // names after a sentence break
		"E1.2": "Moved batch jobs to Kafka for 12 banks",                                  // 12 is from another bullet
		"E1.3": "Managed engineers to ship ten times faster for millions of users",        // numbers in words
	} {
		out, removed := Apply(orig, "", Rewrite{Bullets: map[string]string{id: invented}})
		if len(removed) != 1 || strings.Contains(strings.Join(out.Bullets(), "|"), invented) {
			t.Errorf("%s: invention accepted: %q", id, invented)
		}
	}

	// grammar and hyphenated skills from the resume pass
	out, removed := Apply(orig, "", Rewrite{
		Summary: "Experienced backend developer. Built Kafka-based Java services.",
		Skills:  []string{"Acme", "Bengaluru", "Java"},
	})
	if out.Summary != "Experienced backend developer. Built Kafka-based Java services." {
		t.Errorf("a supported summary was refused: %+v", removed)
	}
	if strings.Contains(strings.Join(out.Skills, ","), "Acme") || strings.Contains(strings.Join(out.Skills, ","), "Bengaluru") {
		t.Errorf("non-skills kept as skills: %v", out.Skills)
	}
}

func TestChanges(t *testing.T) {
	before := original()
	after := before.Clone()
	after.Summary = "Backend developer building payment APIs."
	after.Experience[0].Bullets[0] = "Built payment APIs handling 20,000 requests a day"
	after.Skills = []string{"Kafka", "Java", "Spring Boot", "PostgreSQL"}
	got := strings.Join(Changes(before, after), " | ")
	if got != "Summary reworded | 1 of 3 bullets reworded | Skills reordered: Kafka, Java, Spring Boot, PostgreSQL first" {
		t.Errorf("changes = %s", got)
	}
	if got := Changes(before, before); len(got) != 1 || !strings.HasPrefix(got[0], "No changes") {
		t.Errorf("no-change list = %v", got)
	}
}

// Real false refusals seen on a real resume: an ordinary word opening a sentence, a part of a hyphenated word, and
// skills the user confirmed.
func TestNoFalseRefusals(t *testing.T) {
	orig := original()
	orig.Experience[0].Bullets[1] = "Built activity log services on an event-driven architecture, about 100k events daily"
	_, removed := Apply(orig, "Worked on an Event-Driven Architecture", Rewrite{
		Summary: "Backend developer building payment APIs in Java. Has production experience with Kafka.",
		Skills:  []string{"Go (Golang)", "Schema Design", "Java"},
		Bullets: map[string]string{"E1.2": "Implemented activity log services on an Event-Driven Architecture, 100k events daily"},
	}, "Go", "Schema Design")
	if len(removed) != 0 {
		t.Errorf("supported changes refused: %+v", removed)
	}
}

// Holes found by review: notes in brackets, skills inside other words, names with verb-like endings.
func TestFactCheckHolesFromReview(t *testing.T) {
	orig := original()
	text := "overwhelmed reactive archive. Managed payment services and designed APIs."
	for id, invented := range map[string]string{
		"E1.1": "Deployed payment APIs in Java with Helm charts",            // "helm" only inside "overwhelmed"
		"E1.2": "Moved batch jobs to Kafka. Hughes used them in production", // a name ending in -es
		"P1.1": "Made an expense tracker app; Boeing teams used it",         // a name ending in -ing after ;
	} {
		if _, removed := Apply(orig, text, Rewrite{Bullets: map[string]string{id: invented}}); len(removed) != 1 {
			t.Errorf("%s: invention accepted: %q", id, invented)
		}
	}
	out, _ := Apply(orig, text, Rewrite{Skills: []string{"Java (Spring, Hibernate, 10 years)", "Kafka (expert)", "Java"}})
	if strings.Join(out.Skills, ",") != "Java,Kafka,Spring Boot,PostgreSQL" {
		t.Errorf("skills = %v: notes in brackets kept, or a skill listed twice", out.Skills)
	}
	// verb forms of words the resume uses still pass
	if _, removed := Apply(orig, text, Rewrite{Summary: "Backend developer. Manages payment services. Designs APIs in Java."}); len(removed) != 0 {
		t.Errorf("verb forms refused: %+v", removed)
	}
	// numbers in words inside hyphenated words
	if _, removed := Apply(orig, "", Rewrite{Bullets: map[string]string{"E1.2": "Moved batch jobs to Kafka for multi-million users"}}); len(removed) != 1 {
		t.Error("a number in a hyphenated word was accepted")
	}
}

func TestIsActionVerb(t *testing.T) {
	for w, want := range map[string]bool{
		"Built": true, "Builds": true, "Building": true, "Manages": true, "Designing": true, "Implemented": true,
		"Leads": true, "Hughes": false, "Boeing": false, "Flipkart": false, "Mars": false,
	} {
		if got := IsActionVerb(w); got != want {
			t.Errorf("IsActionVerb(%q) = %v", w, got)
		}
	}
}
