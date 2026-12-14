package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

const sampleAnalysis = `{"roleCategory":"backend","mustHaveSkills":["golang","k8s","PostgreSQL","Go"],"niceToHaveSkills":["Kafka","PostgreSQL"],"seniority":"mid","domain":"payments","experienceMinYears":5,"experienceMaxYears":2}`

func server(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

func TestGeminiAnalyzeAndEmbed(t *testing.T) {
	var gotPath, gotKey string
	var gotBody map[string]any

	srv := server(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotKey = r.URL.Path, r.Header.Get("x-goog-api-key")
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)

		if strings.HasSuffix(r.URL.Path, ":embedContent") {
			_, _ = w.Write([]byte(`{"embedding":{"values":[0.1,0.2,0.3]}}`))
			return
		}
		resp := map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"parts": []any{map[string]any{"text": sampleAnalysis}}}}}}
		_ = json.NewEncoder(w).Encode(resp)
	})

	g := NewGemini(GeminiConfig{APIKey: "k", BaseURL: srv.URL, Model: "gemini-test", EmbeddingModel: "emb", Dimensions: 3, Timeout: 5 * time.Second})

	a, err := g.AnalyzeJD(context.Background(), "jd")
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/models/gemini-test:generateContent" || gotKey != "k" || a.Provider != "gemini" {
		t.Errorf("path=%s key=%s provider=%s", gotPath, gotKey, a.Provider)
	}

	cfg := gotBody["generationConfig"].(map[string]any)
	schema := cfg["responseSchema"].(map[string]any)
	if _, has := schema["additionalProperties"]; has || cfg["responseMimeType"] != "application/json" {
		t.Errorf("gemini schema must be the OpenAPI subset: %v", cfg)
	}
	minProp := schema["properties"].(map[string]any)["experienceMinYears"].(map[string]any)
	if minProp["type"] != "integer" || minProp["nullable"] != true {
		t.Errorf("nullable conversion = %v", minProp)
	}

	vec, err := g.Embed(context.Background(), "text")
	if err != nil || len(vec) != 3 {
		t.Errorf("embed = %v %v", vec, err)
	}
}

func TestRouterFallbackAndNormalize(t *testing.T) {
	limited := server(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})
	groqOK := server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer g" {
			t.Errorf("groq auth header = %q", r.Header.Get("Authorization"))
		}
		resp := map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": sampleAnalysis}}}}
		_ = json.NewEncoder(w).Encode(resp)
	})

	gemini := NewGemini(GeminiConfig{APIKey: "k", BaseURL: limited.URL, Model: "m", Timeout: 5 * time.Second})
	groq := NewGroq(GroqConfig{APIKey: "g", BaseURL: groqOK.URL, Model: "llama", Timeout: 5 * time.Second})
	unset := NewClaude(ClaudeConfig{})

	r := NewRouter([]LLM{unset, gemini, groq}, nil, nil, 25, time.Minute)

	a, err := r.AnalyzeJD(context.Background(), "Backend Engineer", "jd")
	if err != nil {
		t.Fatal(err)
	}

	if a.Provider != "groq" || a.RoleCategory != RoleBackend || a.Seniority != SeniorityMid {
		t.Errorf("analysis = %+v", a)
	}
	if strings.Join(a.MustHaveSkills, ",") != "Go,Kubernetes,PostgreSQL" || strings.Join(a.NiceToHaveSkills, ",") != "Kafka" {
		t.Errorf("skills not normalized: must=%v nice=%v", a.MustHaveSkills, a.NiceToHaveSkills)
	}
	if *a.ExperienceMinYears != 2 || *a.ExperienceMaxYears != 5 {
		t.Errorf("min/max should be swapped: %d-%d", *a.ExperienceMinYears, *a.ExperienceMaxYears)
	}

	onlyLimited := NewRouter([]LLM{gemini}, nil, nil, 25, 90*time.Second)
	_, err = onlyLimited.AnalyzeJD(context.Background(), "x", "jd")
	if wait, ok := IsRateLimited(err); !ok || wait < 89*time.Second || wait > 90*time.Second {
		t.Errorf("rate limited err = %v (%v %v)", err, wait, ok)
	}
}

func TestClaudeStructuredOutput(t *testing.T) {
	var gotBody map[string]any

	srv := server(t, func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &gotBody)
		if r.Header.Get("X-Api-Key") != "secret" || r.URL.Path != "/v1/messages" {
			t.Errorf("headers/path = %v %s", r.Header, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-4-5",
			"content":[{"type":"text","text":"{\"key\":\"current_ctc_lpa\"}"}],"stop_reason":"end_turn",
			"usage":{"input_tokens":10,"output_tokens":5}}`))
	})

	c := NewClaude(ClaudeConfig{APIKey: "secret", Model: "claude-haiku-4-5", BaseURL: srv.URL, Timeout: 5 * time.Second})

	key, err := c.MapField(context.Background(), "Present salary (LPA)", []string{"current_ctc_lpa", "expected_ctc_lpa"})
	if err != nil || key != "current_ctc_lpa" {
		t.Fatalf("MapField = %q %v", key, err)
	}

	format := gotBody["output_config"].(map[string]any)["format"].(map[string]any)
	if format["type"] != "json_schema" || gotBody["model"] != "claude-haiku-4-5" {
		t.Errorf("request = %v", gotBody)
	}
	if _, has := gotBody["output_config"].(map[string]any)["effort"]; has {
		t.Error("effort must not be sent to Haiku 4.5")
	}

	r := NewRouter(nil, []LLM{c}, nil, 25, time.Minute)
	if k, _ := r.MapField(context.Background(), "x", []string{"expected_ctc_lpa"}); k != "" {
		t.Errorf("a key outside the list must be ignored, got %q", k)
	}
}

func TestClaudeSchemaDropsKeywordsClaudeRefuses(t *testing.T) {
	got := claudeSchema(analyzeSchema())
	data, _ := json.Marshal(got)
	for _, k := range claudeUnsupported {
		if strings.Contains(string(data), `"`+k+`"`) {
			t.Errorf("schema sent to Claude still has %q: %s", k, data)
		}
	}
	if !strings.Contains(string(data), `"experienceMinYears"`) {
		t.Errorf("properties must stay: %s", data)
	}
	if _, ok := analyzeSchema()["properties"].(map[string]any)["experienceMinYears"].(map[string]any)["maximum"]; !ok {
		t.Error("the shared schema itself must keep its limits for the other providers")
	}
}

func TestKeywordAnalyzeRealJD(t *testing.T) {
	var postings []struct {
		Text             string `json:"text"`
		DescriptionPlain string `json:"descriptionPlain"`
		Lists            []struct {
			Text    string `json:"text"`
			Content string `json:"content"`
		} `json:"lists"`
	}
	data, err := os.ReadFile("../../source/testdata/lever_postings.json")
	if err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal(data, &postings)

	r := NewRouter(nil, nil, nil, 25, time.Minute)
	if r.HasLLM() {
		t.Fatal("no provider configured")
	}

	for _, p := range postings {
		var jd strings.Builder
		jd.WriteString(p.DescriptionPlain)
		for _, l := range p.Lists {
			jd.WriteString("\n" + l.Text + "\n" + l.Content)
		}

		a, err := r.AnalyzeJD(context.Background(), p.Text, jd.String())
		if err != nil || a.Provider != ProviderKeyword {
			t.Fatalf("keyword analysis = %+v %v", a, err)
		}
		if a.RoleCategory == "" || a.Seniority == "" {
			t.Errorf("%s: %+v", p.Text, a)
		}
	}

	a := KeywordAnalyze("Senior Backend Engineer", "Requirements\n• 4-6 years of experience\n• Go, PostgreSQL, Kafka\nNice to have\n• Kubernetes, Terraform", 25)
	if a.RoleCategory != RoleBackend || a.Seniority != SenioritySenior || *a.ExperienceMinYears != 4 || *a.ExperienceMaxYears != 6 {
		t.Errorf("keyword = %+v", a)
	}
	if strings.Join(a.MustHaveSkills, ",") != "Go,Kafka,PostgreSQL" || strings.Join(a.NiceToHaveSkills, ",") != "Kubernetes,Terraform" {
		t.Errorf("must=%v nice=%v", a.MustHaveSkills, a.NiceToHaveSkills)
	}

	if KeywordAnalyze("Software Engineer", "React, TypeScript, CSS and Node.js, Go, PostgreSQL", 25).RoleCategory != RoleFullStack {
		t.Error("mixed frontend/backend skills should read as full stack")
	}
}

func TestKeywordAnalyzePlacesEveryCategory(t *testing.T) {
	samples := map[string]string{
		"Backend Engineer":                RoleBackend,
		"Frontend Developer":              RoleFrontend,
		"MERN Stack Developer":            RoleFullStack,
		"Flutter Developer":               RoleMobile,
		"DevOps Engineer":                 RoleDevOps,
		"SDET II":                         RoleQA,
		"SOC Analyst":                     RoleSecurity,
		"Firmware Engineer":               RoleEmbedded,
		"Unity Developer":                 RoleGameDev,
		"Linux System Administrator":      RoleITSupport,
		"Network Engineer":                RoleNetworking,
		"SAP FICO Consultant":             RoleERPCRM,
		"ETL Developer":                   RoleData,
		"Machine Learning Engineer":       RoleML,
		"Power BI Developer":              RoleAnalytics,
		"Design Verification Engineer":    RoleHardware,
		"Electrical Design Engineer":      RoleElectrical,
		"Mechanical Design Engineer":      RoleMechanical,
		"Site Engineer - Civil":           RoleCivil,
		"Process Engineer, Chemical":      RoleChemical,
		"Production Supervisor":           RoleMfg,
		"Field Service Engineer 2":        RoleField,
		"Associate Product Manager":       RoleProduct,
		"Inside Sales Representative":     RoleSales,
		"Sales Engineer":                  RoleSolutions,
		"SEO Specialist":                  RoleMarketing,
		"Customer Service Representative": RoleSupport,
		"Procurement Executive":           RoleOperations,
		"Chartered Accountant":            RoleFinance,
		"Credit Analyst":                  RoleBanking,
		"HR Generalist":                   RoleHR,
		"Company Secretary":               RoleLegal,
		"Management Consultant":           RoleConsulting,
		"Executive Assistant to CEO":      RoleAdmin,
		"Graphic Designer":                RoleDesign,
		"Technical Writer":                RoleContent,
		"Video Editor":                    RoleMedia,
		"Staff Nurse":                     RoleHealthcare,
		"Pharmacovigilance Associate":     RolePharma,
		"Research Scientist":              RoleScience,
		"Assistant Professor":             RoleEducation,
		"Front Office Executive - Hotel":  RoleHospitality,
		"Visual Merchandiser":             RoleRetail,
	}

	placed := map[string]bool{}
	for title, want := range samples {
		if got := KeywordAnalyze(title, "", 10).RoleCategory; got != want {
			t.Errorf("%q = %s, want %s", title, got, want)
		}
		placed[want] = true
	}

	for _, c := range RoleCategories {
		if c != RoleOther && !placed[c] {
			t.Errorf("no sample title for category %s", c)
		}
	}
}

func TestKeywordAnalyzeOverlappingTitles(t *testing.T) {
	for title, want := range map[string]string{
		// a domain word in a software title doesn't make it a business job: judged by its skills (Go, Postgres)
		"Software Engineer, Insurance Platform":   RoleBackend,
		"Python Developer - Travel":               RoleBackend,
		"Software Engineer, Video Infrastructure": RoleDevOps,
		// specific before broad
		"Salesforce Developer":                 RoleERPCRM,
		"Solutions Architect, Cloud":           RoleSolutions,
		"Instructional Designer":               RoleEducation,
		"Motion Graphics Designer":             RoleMedia,
		"Content Editor":                       RoleContent,
		"Content Marketing Manager":            RoleMarketing,
		"Physical Design Engineer":             RoleHardware,
		"Silicon Firmware & Embedded Engineer": RoleEmbedded,
		"Network Security Engineer":            RoleSecurity,
		"Database Administrator":               RoleITSupport,
		"Technical Support Engineer":           RoleSupport,
		"Lab Technician":                       RoleHealthcare,
		"Pharmacist":                           RoleHealthcare,
		"Data Scientist":                       RoleML,
		"Strategy Analyst":                     RoleConsulting,
		"Graduate Engineer Trainee":            RoleBackend,
	} {
		if got := KeywordAnalyze(title, "We use Go and PostgreSQL.", 10).RoleCategory; got != want {
			t.Errorf("%q = %s, want %s", title, got, want)
		}
	}
}

func TestParseExperience(t *testing.T) {
	cases := map[string][2]int{
		"1-3 years of experience":        {1, 3},
		"2 to 4 yrs":                     {2, 4},
		"3+ years in backend":            {3, -1},
		"Minimum of 5 years":             {5, -1},
		"at least 2 years experience":    {2, -1},
		"7 years of relevant experience": {7, -1},
		"we ship every 2 weeks":          {-1, -1},
	}

	for text, want := range cases {
		lo, hi := ParseExperience(text)
		got := [2]int{-1, -1}
		if lo != nil {
			got[0] = *lo
		}
		if hi != nil {
			got[1] = *hi
		}
		if got != want {
			t.Errorf("ParseExperience(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestKeywordAnalyzeReadsEveryKindOfTitle(t *testing.T) {
	for title, want := range map[string]string{
		"Senior Product Manager - Payments": RoleProduct,
		"Data Analyst":                      RoleAnalytics,
		"Business Analyst II":               RoleAnalytics,
		"Analytics Engineer":                RoleData,
		"Product Designer (UX)":             RoleDesign,
		"Enterprise Account Executive":      RoleSales,
		"Performance Marketing Manager":     RoleMarketing,
		"Customer Success Manager":          RoleSupport,
		"Accountant - Accounts Payable":     RoleFinance,
		"Talent Acquisition Partner":        RoleHR,
		"Legal Counsel":                     RoleLegal,
		"Supply Chain Operations Lead":      RoleOperations,
		"Application Security Engineer":     RoleSecurity,
		"Site Reliability Engineer":         RoleDevOps,
		"Android Developer":                 RoleMobile,
		"Backend Engineer, Payments":        RoleBackend,
	} {
		if got := KeywordAnalyze(title, "", 10).RoleCategory; got != want {
			t.Errorf("%q = %s, want %s", title, got, want)
		}
	}
}

func TestCleanFitKeepsVerdictInLineWithScore(t *testing.T) {
	f, err := cleanFit(FitReview{Score: 72, Verdict: FitWeak, Reasons: []string{" Go services ", "", "a", "b", "c"}, Gaps: nil}, "claude")
	if err != nil || f.Verdict != FitGood || len(f.Reasons) != 3 || f.Reasons[0] != "Go services" || f.Gaps == nil || f.Provider != "claude" {
		t.Errorf("cleanFit = %+v, %v", f, err)
	}
	if _, err := cleanFit(FitReview{Score: 140}, "x"); err == nil {
		t.Error("a score above 100 must be refused")
	}
	for score, want := range map[int]string{100: FitStrong, 85: FitStrong, 84: FitGood, 70: FitGood, 69: FitStretch, 50: FitStretch, 49: FitWeak, 0: FitWeak} {
		if got := VerdictFor(score); got != want {
			t.Errorf("VerdictFor(%d) = %s, want %s", score, got, want)
		}
	}
}
