package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/time/rate"
)

type GeminiConfig struct {
	APIKey         string
	BaseURL        string
	Model          string
	EmbeddingModel string
	Dimensions     int
	RPM            int
	Timeout        time.Duration
	MaxJdChars     int
	Temperature    float64
}

// Gemini uses the Generative Language API: generateContent with a JSON response
// schema for analysis, and embedContent for similarity vectors.
type Gemini struct {
	cfg     GeminiConfig
	client  *http.Client
	limiter *rate.Limiter
}

func NewGemini(cfg GeminiConfig) *Gemini {
	return &Gemini{cfg: cfg, client: &http.Client{Timeout: cfg.Timeout}, limiter: perMinute(cfg.RPM)}
}

func (g *Gemini) Name() string     { return "gemini" }
func (g *Gemini) Configured() bool { return g.cfg.APIKey != "" }

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
}

func (g *Gemini) AnalyzeJD(ctx context.Context, jd string) (JDAnalysis, error) {
	var analysis JDAnalysis

	if err := g.generate(ctx, analyzeSystemPrompt, truncate(jd, g.cfg.MaxJdChars), toOpenAPISchema(analyzeSchema()), &analysis); err != nil {
		return JDAnalysis{}, err
	}

	analysis.Provider, analysis.Model = g.Name(), g.cfg.Model

	return analysis, nil
}

func (g *Gemini) MapField(ctx context.Context, label string, keys []string) (string, error) {
	var out struct {
		Key string `json:"key"`
	}

	if err := g.generate(ctx, mapFieldSystemPrompt, mapFieldPrompt(label, keys), toOpenAPISchema(mapFieldSchema(keys)), &out); err != nil {
		return "", err
	}

	return out.Key, nil
}

func (g *Gemini) Structured(ctx context.Context, system string, user string, schema map[string]any, out any) error {
	return g.generate(ctx, system, user, toOpenAPISchema(schema), out)
}

func (g *Gemini) generate(ctx context.Context, system string, user string, schema map[string]any, out any) error {
	if !g.Configured() {
		return ErrNotConfigured
	}

	if err := g.limiter.Wait(ctx); err != nil {
		return err
	}

	body := map[string]any{
		"systemInstruction": map[string]any{"parts": []map[string]string{{"text": system}}},
		"contents":          []map[string]any{{"role": "user", "parts": []map[string]string{{"text": user}}}},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"responseSchema":   schema,
			"temperature":      g.cfg.Temperature,
		},
	}

	var resp geminiResponse
	endpoint := fmt.Sprintf("%s/models/%s:generateContent", g.cfg.BaseURL, url.PathEscape(g.cfg.Model))

	if err := postJSON(ctx, g.client, g.Name(), endpoint, map[string]string{"x-goog-api-key": g.cfg.APIKey}, body, &resp); err != nil {
		return err
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return fmt.Errorf("%w: gemini returned no candidates", ErrInvalidOutput)
	}

	if err := json.Unmarshal([]byte(resp.Candidates[0].Content.Parts[0].Text), out); err != nil {
		return fmt.Errorf("%w: gemini: %v", ErrInvalidOutput, err)
	}

	return nil
}

// Embed returns a vector of the configured dimensions for text.
func (g *Gemini) Embed(ctx context.Context, text string) ([]float32, error) {
	if !g.Configured() {
		return nil, ErrNotConfigured
	}

	if err := g.limiter.Wait(ctx); err != nil {
		return nil, err
	}

	body := map[string]any{
		"content":              map[string]any{"parts": []map[string]string{{"text": truncate(text, g.cfg.MaxJdChars)}}},
		"taskType":             "SEMANTIC_SIMILARITY",
		"outputDimensionality": g.cfg.Dimensions,
	}

	var resp struct {
		Embedding struct {
			Values []float32 `json:"values"`
		} `json:"embedding"`
	}

	endpoint := fmt.Sprintf("%s/models/%s:embedContent", g.cfg.BaseURL, url.PathEscape(g.cfg.EmbeddingModel))
	if err := postJSON(ctx, g.client, g.Name(), endpoint, map[string]string{"x-goog-api-key": g.cfg.APIKey}, body, &resp); err != nil {
		return nil, err
	}

	if len(resp.Embedding.Values) == 0 {
		return nil, fmt.Errorf("%w: empty embedding", ErrInvalidOutput)
	}

	return resp.Embedding.Values, nil
}

// toOpenAPISchema converts our JSON schema to the OpenAPI subset Gemini accepts:
// ["integer","null"] becomes nullable integer and additionalProperties is dropped.
func toOpenAPISchema(schema map[string]any) map[string]any {
	out := map[string]any{}

	for k, v := range schema {
		switch k {
		case "additionalProperties":
			continue
		case "type":
			if types, ok := v.([]string); ok {
				out["type"], out["nullable"] = types[0], true
				continue
			}
			out[k] = v
		case "properties":
			props := map[string]any{}
			for name, p := range v.(map[string]any) {
				props[name] = toOpenAPISchema(p.(map[string]any))
			}
			out[k] = props
		case "items":
			out[k] = toOpenAPISchema(v.(map[string]any))
		default:
			out[k] = v
		}
	}

	return out
}

func perMinute(rpm int) *rate.Limiter {
	if rpm <= 0 {
		return rate.NewLimiter(rate.Inf, 1)
	}

	return rate.NewLimiter(rate.Every(time.Minute/time.Duration(rpm)), 1)
}
