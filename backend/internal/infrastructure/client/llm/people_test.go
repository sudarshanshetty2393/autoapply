package llm

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestPersonFromTitle(t *testing.T) {
	for _, c := range []struct {
		title, company, name, role string
		ok                         bool
	}{
		{"Asha Rao - Acme", "Acme", "Asha Rao", "", true},
		{"Asha Rao - Senior Software Engineer - Acme | LinkedIn", "Acme Technologies", "Asha Rao", "Senior Software Engineer", true},
		{"Asha R. - Talent Acquisition Lead at Acme", "Acme India Pvt Ltd", "Asha R.", "Talent Acquisition Lead", true},
		{"Asha Rao - Acme®", "Acme", "Asha Rao", "", true},
		{"Asha Rao - Pune, Maharashtra, India", "Acme", "", "", false},
		{"Asha Rao - Acmebank", "Acme", "", "", false},
		{"Asha Rao - Other Co", "Acme", "", "", false},
		{"Acme hiring Engineer in Pune", "Acme", "", "", false},
		{"", "Acme", "", "", false},
	} {
		p, ok := personFromTitle(c.title, c.company)
		if ok != c.ok || ok && (p.Name != c.name || p.Role != c.role) {
			t.Errorf("%q: %+v %v", c.title, p, ok)
		}
	}
}

func TestProfileLink(t *testing.T) {
	for in, want := range map[string]string{
		"https://in.linkedin.com/in/Asha-Rao?trk=x": "https://www.linkedin.com/in/asha-rao",
		"https://www.linkedin.com/in/asha-rao/":     "https://www.linkedin.com/in/asha-rao",
		"https://www.linkedin.com/jobs/view/1":      "",
		"https://evil.test/linkedin.com/in/a":       "",
		"javascript:alert(1)":                       "",
	} {
		if got := profileLink(in); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
}

// The AI chooses, but a link it made up, somebody who left and somebody elsewhere never get through.
func TestFindPeople(t *testing.T) {
	var sent map[string]any
	srv := server(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &sent)
		w.Header().Set("Content-Type", "application/json")
		result := func(title, url string) string {
			return `{"type":"web_search_result","title":"` + title + `","url":"` + url + `","encrypted_content":"x","page_age":""}`
		}
		answer, _ := json.Marshal(`Here: {"people":[
			{"url":"https://www.linkedin.com/in/invented","role":"CEO","kind":"MANAGER","now":true},
			{"url":"https://www.linkedin.com/in/ravi","role":"Recruiter","kind":"RECRUITER","now":true},
			{"url":"https://www.linkedin.com/in/left","role":"","kind":"TEAM","now":false},
			{"url":"https://www.linkedin.com/in/else","role":"","kind":"TEAM","now":true}]}`)
		_, _ = io.WriteString(w, `{"id":"m","type":"message","role":"assistant","model":"x","stop_reason":"end_turn","stop_sequence":null,
			"usage":{"input_tokens":1,"output_tokens":1},"content":[
			{"type":"server_tool_use","id":"s","name":"web_search","input":{"query":"q"}},
			{"type":"web_search_tool_result","tool_use_id":"s","content":[`+strings.Join([]string{
			result("Asha Rao - Senior Engineer - Acme", "https://in.linkedin.com/in/asha"),
			result("Ravi K - Acme", "https://www.linkedin.com/in/ravi/"),
			result("Lena M - Acme", "https://www.linkedin.com/in/left"),
			result("Omar S - Other", "https://www.linkedin.com/in/else"),
		}, ",")+`]},{"type":"text","text":`+string(answer)+`}]}`)
	})
	c := NewClaude(ClaudeConfig{APIKey: "secret", Model: "m", BaseURL: srv.URL, Timeout: 5 * time.Second})
	people, err := c.FindPeople(t.Context(), PeopleRequest{Company: "Acme", JobTitle: "Backend Engineer", Place: "India", Searches: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(people) != 2 || people[0].Name != "Ravi K" || people[0].Kind != PersonRecruiter || people[0].Role != "Recruiter" ||
		people[1].Name != "Asha Rao" || people[1].Role != "Senior Engineer" {
		t.Errorf("people %+v", people)
	}
	tool, _ := json.Marshal(sent["tools"])
	if !strings.Contains(string(tool), `"allowed_domains":["linkedin.com"]`) || !strings.Contains(string(tool), `"max_uses":2`) {
		t.Errorf("tool %s", tool)
	}
}

func TestFindPeopleSaysWhenTheSearchFailed(t *testing.T) {
	srv := server(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"m","type":"message","role":"assistant","model":"x","stop_reason":"end_turn","stop_sequence":null,
			"usage":{"input_tokens":1,"output_tokens":1},"content":[{"type":"web_search_tool_result","tool_use_id":"s",
			"content":{"type":"web_search_tool_result_error","error_code":"unavailable"}}]}`)
	})
	c := NewClaude(ClaudeConfig{APIKey: "secret", Model: "m", BaseURL: srv.URL, Timeout: 5 * time.Second})
	if _, err := c.FindPeople(t.Context(), PeopleRequest{Company: "Acme"}); err == nil || !strings.Contains(err.Error(), "unavailable") {
		t.Errorf("err %v", err)
	}
}
