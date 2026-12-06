package llm

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

// fakeLLM answers Structured with a fixed JSON reply and records what it was sent.
type fakeLLM struct {
	reply string
	err   error
	sent  string
}

func (f *fakeLLM) Name() string     { return "fake" }
func (f *fakeLLM) Configured() bool { return true }
func (f *fakeLLM) AnalyzeJD(context.Context, string) (JDAnalysis, error) {
	return JDAnalysis{}, errors.New("not used")
}
func (f *fakeLLM) MapField(context.Context, string, []string) (string, error) { return "", nil }
func (f *fakeLLM) Structured(_ context.Context, _ string, user string, _ map[string]any, out any) error {
	f.sent = user
	if f.err != nil {
		return f.err
	}
	return json.Unmarshal([]byte(f.reply), out)
}

func TestRedactContacts(t *testing.T) {
	text := "Asha Rao\nasha.rao@example.test | +91 98765 43210 | linkedin.com/in/asharao | https://github.com/ar\n" +
		"B.E. 2026, CGPA 9.23. Built a Java service handling 12,000 requests per second at Acme (2024-2026)."

	got := RedactContacts(text, "Asha Rao")
	for _, leak := range []string{"Asha", "Rao", "example.test", "98765", "linkedin.com/in", "github.com/ar"} {
		if strings.Contains(got, leak) {
			t.Errorf("%q survived redaction: %s", leak, got)
		}
	}
	for _, keep := range []string{"Java service", "12,000", "9.23", "2024-2026", "Acme"} {
		if !strings.Contains(got, keep) {
			t.Errorf("%q should stay: %s", keep, got)
		}
	}
}

func TestDescribeResumeCleansTheReading(t *testing.T) {
	f := &fakeLLM{reply: `{"role": " Java backend developer ", "mainStack": ["java", "Spring Boot", "java", "kafka"],
		"skills": ["golang", "Docker", "k8s", "Kafka", "Hibernate"],
		"domains": ["fintech", " "], "summary": "Backend services in Java."}`}
	r := NewRouter([]LLM{f}, nil, nil, 25, time.Minute).WithResumeChars(50).WithResumeSkills(6)

	focus, err := r.DescribeResume(context.Background(), strings.Repeat("x", 200))
	if err != nil {
		t.Fatal(err)
	}

	if focus.Role != "Java backend developer" || strings.Join(focus.MainStack, ",") != "Java,Spring Boot,Kafka" ||
		strings.Join(focus.Domains, ",") != "fintech" || focus.Provider != "fake" {
		t.Errorf("focus = %+v", focus)
	}
	// every skill: the main stack first, names cleaned like the job reader's, no repeats, capped at 6
	if got := strings.Join(focus.Skills, ","); got != "Java,Spring Boot,Kafka,Go,Docker,Kubernetes" {
		t.Errorf("skills = %s", got)
	}
	if len(f.sent) != 50 {
		t.Errorf("sent %d characters, want the 50-character cap", len(f.sent))
	}

	if _, err := NewRouter([]LLM{&fakeLLM{reply: `{"role": "", "mainStack": [], "skills": [], "domains": [], "summary": ""}`}}, nil, nil, 25, time.Minute).
		DescribeResume(context.Background(), "text"); !errors.Is(err, ErrInvalidOutput) {
		t.Errorf("an empty reading should be invalid, got %v", err)
	}
}

func TestPickResume(t *testing.T) {
	options := []ResumeOption{
		{Name: "ResumeBD", Role: "Go backend developer", MainStack: []string{"Go", "PostgreSQL"}},
		{Name: "resumeJava", Role: "Java backend developer", MainStack: []string{"Java", "Spring Boot"}},
	}

	f := &fakeLLM{reply: `{"resume": 2, "reason": "Java and Spring Boot, the job's main stack"}`}
	idx, reason, err := NewRouter([]LLM{f}, nil, nil, 25, time.Minute).PickResume(context.Background(), "Job title: Java Developer", options)
	if err != nil || idx != 1 || reason != "Java and Spring Boot, the job's main stack" {
		t.Fatalf("pick = %d, %q, %v", idx, reason, err)
	}
	if !strings.Contains(f.sent, "2. resumeJava") || !strings.Contains(f.sent, "Main stack: Java, Spring Boot") {
		t.Errorf("the AI should see each resume's focus: %s", f.sent)
	}

	bad := &fakeLLM{reply: `{"resume": 3, "reason": "x"}`}
	if _, _, err := NewRouter([]LLM{bad}, nil, nil, 25, time.Minute).PickResume(context.Background(), "job", options); !errors.Is(err, ErrInvalidOutput) {
		t.Errorf("an out-of-range pick should be invalid, got %v", err)
	}

	if _, _, err := NewRouter(nil, nil, nil, 25, time.Minute).PickResume(context.Background(), "job", options); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("no provider: err = %v", err)
	}
}

func TestJobAndResumeReadersShareSkillNaming(t *testing.T) {
	for name, prompt := range map[string]string{"job": analyzeSystemPrompt, "resume": describeResumeSystemPrompt} {
		if !strings.Contains(prompt, skillNamingRules) {
			t.Errorf("the %s reader should use the shared skill naming rules", name)
		}
	}
	if !strings.Contains(describeResumeSystemPrompt, "experience bullets, projects") {
		t.Error("the resume reader should look for skills beyond the skills section")
	}
}
