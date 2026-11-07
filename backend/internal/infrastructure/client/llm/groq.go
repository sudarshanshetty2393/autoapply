package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

type GroqConfig struct {
	// Name is the provider's name in logs and provider lists ("groq" when empty)
	Name        string
	APIKey      string
	BaseURL     string
	Model       string
	RPM         int
	Timeout     time.Duration
	MaxJdChars  int
	Temperature float64
}

// Groq uses an OpenAI-compatible chat API in JSON mode; the reply is validated by the router. The same client
// serves a second Groq model and DeepSeek, which speak the same API.
type Groq struct {
	cfg     GroqConfig
	client  *http.Client
	limiter *rate.Limiter
}

func NewGroq(cfg GroqConfig) *Groq {
	return &Groq{cfg: cfg, client: &http.Client{Timeout: cfg.Timeout}, limiter: perMinute(cfg.RPM)}
}

func (g *Groq) Name() string {
	if g.cfg.Name != "" {
		return g.cfg.Name
	}
	return "groq"
}

func (g *Groq) Configured() bool { return g.cfg.APIKey != "" }

func (g *Groq) AnalyzeJD(ctx context.Context, jd string) (JDAnalysis, error) {
	schema, _ := json.Marshal(analyzeSchema())
	system := analyzeSystemPrompt + "\n\nReply with one JSON object matching this JSON schema:\n" + string(schema)

	var analysis JDAnalysis
	if err := g.chat(ctx, system, truncate(jd, g.cfg.MaxJdChars), &analysis); err != nil {
		return JDAnalysis{}, err
	}

	analysis.Provider, analysis.Model = g.Name(), g.cfg.Model

	return analysis, nil
}

func (g *Groq) MapField(ctx context.Context, label string, keys []string) (string, error) {
	system := mapFieldSystemPrompt + "\n\nReply with a JSON object like {\"key\": \"<one key or NONE>\"}."

	var out struct {
		Key string `json:"key"`
	}
	if err := g.chat(ctx, system, mapFieldPrompt(label, keys), &out); err != nil {
		return "", err
	}

	return out.Key, nil
}

func (g *Groq) Structured(ctx context.Context, system string, user string, schema map[string]any, out any) error {
	raw, _ := json.Marshal(schema)
	return g.chat(ctx, system+"\n\nReply with one JSON object matching this JSON schema:\n"+string(raw), user, out)
}

func (g *Groq) chat(ctx context.Context, system string, user string, out any) error {
	if !g.Configured() {
		return ErrNotConfigured
	}

	if err := g.limiter.Wait(ctx); err != nil {
		return err
	}

	body := map[string]any{
		"model":           g.cfg.Model,
		"temperature":     g.cfg.Temperature,
		"response_format": map[string]string{"type": "json_object"},
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	}

	var resp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := postJSON(ctx, g.client, g.Name(), g.cfg.BaseURL+"/chat/completions",
		map[string]string{"Authorization": "Bearer " + g.cfg.APIKey}, body, &resp); err != nil {
		return err
	}

	if len(resp.Choices) == 0 {
		return fmt.Errorf("%w: %s returned no choices", ErrInvalidOutput, g.Name())
	}

	if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), out); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrInvalidOutput, g.Name(), err)
	}

	return nil
}
