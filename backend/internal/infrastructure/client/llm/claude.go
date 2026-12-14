package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"golang.org/x/time/rate"
)

// claudeMaxTokens is the longest answer allowed: a whole resume in sections or a tailored rewrite fits; only the tokens
// actually written are paid for
const claudeMaxTokens = 8192

type ClaudeConfig struct {
	APIKey     string
	Model      string
	RPM        int
	Timeout    time.Duration
	MaxRetries int
	MaxJdChars int
	BaseURL    string // optional; tests point this at a local server
}

// Claude calls the Messages API through the official Go SDK with structured output
// (output_config.format = JSON schema), so the reply always matches the schema.
type Claude struct {
	cfg     ClaudeConfig
	client  anthropic.Client
	limiter *rate.Limiter
}

func NewClaude(cfg ClaudeConfig) *Claude {
	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
		option.WithRequestTimeout(cfg.Timeout),
		option.WithMaxRetries(cfg.MaxRetries),
	}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}

	return &Claude{cfg: cfg, client: anthropic.NewClient(opts...), limiter: perMinute(cfg.RPM)}
}

func (c *Claude) Name() string     { return "claude" }
func (c *Claude) Configured() bool { return c.cfg.APIKey != "" }

func (c *Claude) AnalyzeJD(ctx context.Context, jd string) (JDAnalysis, error) {
	var analysis JDAnalysis

	if err := c.structured(ctx, analyzeSystemPrompt, truncate(jd, c.cfg.MaxJdChars), analyzeSchema(), &analysis); err != nil {
		return JDAnalysis{}, err
	}

	analysis.Provider, analysis.Model = c.Name(), c.cfg.Model

	return analysis, nil
}

func (c *Claude) MapField(ctx context.Context, label string, keys []string) (string, error) {
	var out struct {
		Key string `json:"key"`
	}

	if err := c.structured(ctx, mapFieldSystemPrompt, mapFieldPrompt(label, keys), mapFieldSchema(keys), &out); err != nil {
		return "", err
	}

	return out.Key, nil
}

func (c *Claude) Structured(ctx context.Context, system string, user string, schema map[string]any, out any) error {
	return c.structured(ctx, system, user, schema, out)
}

func (c *Claude) structured(ctx context.Context, system string, user string, schema map[string]any, out any) error {
	if !c.Configured() {
		return ErrNotConfigured
	}

	if err := c.limiter.Wait(ctx); err != nil {
		return err
	}

	msg, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:        c.cfg.Model,
		MaxTokens:    claudeMaxTokens,
		System:       []anthropic.TextBlockParam{{Text: system}},
		Messages:     []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(user))},
		OutputConfig: anthropic.OutputConfigParam{Format: anthropic.JSONOutputFormatParam{Schema: claudeSchema(schema)}},
	})
	if err != nil {
		var apiErr *anthropic.Error
		if errors.As(err, &apiErr) {
			return &statusError{provider: c.Name(), status: apiErr.StatusCode, body: apiErr.Error()}
		}
		return fmt.Errorf("claude: %w", err)
	}

	if msg.StopReason == anthropic.StopReasonRefusal || msg.StopReason == anthropic.StopReasonMaxTokens {
		return fmt.Errorf("%w: claude stopped with %s", ErrInvalidOutput, msg.StopReason)
	}

	for _, block := range msg.Content {
		if text, ok := block.AsAny().(anthropic.TextBlock); ok {
			if err := json.Unmarshal([]byte(text.Text), out); err != nil {
				return fmt.Errorf("%w: claude: %v", ErrInvalidOutput, err)
			}
			return nil
		}
	}

	return fmt.Errorf("%w: claude returned no text", ErrInvalidOutput)
}

// claudeUnsupported are JSON-schema keywords Claude's structured output refuses (a 400); Normalize checks the
// same limits on the answer, so dropping them loses nothing.
var claudeUnsupported = []string{
	"minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "multipleOf", "minLength", "maxLength", "maxItems",
}

// claudeSchema is a copy of schema without the keywords Claude refuses.
func claudeSchema(schema map[string]any) map[string]any {
	out := make(map[string]any, len(schema))
	for k, v := range schema {
		if slices.Contains(claudeUnsupported, k) {
			continue
		}
		out[k] = claudeSchemaValue(v)
	}

	return out
}

func claudeSchemaValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return claudeSchema(t)
	case []any:
		list := make([]any, len(t))
		for i, item := range t {
			list[i] = claudeSchemaValue(item)
		}
		return list
	default:
		return v
	}
}
