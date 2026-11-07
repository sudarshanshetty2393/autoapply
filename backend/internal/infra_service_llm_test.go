package internal

import (
	"strings"
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
)

func TestLLMProvidersAreTriedInOrderWithEachGroqModel(t *testing.T) {
	c := &config.Config{}
	c.LLM.AnalyzeProviders = "deepseek,gemini,groq,groqfallback,claude"
	c.LLM.GroqAPIKey, c.LLM.DeepSeekAPIKey = "groq-key", "deepseek-key"
	c.LLM.GroqFallbackModels = "llama-3.3-70b-versatile,llama-3.1-8b-instant"

	got := strings.Join(newLLMRouter(c).AnalyzerNames(), ",")
	want := "deepseek,groq,groq:llama-3.3-70b-versatile,groq:llama-3.1-8b-instant"
	if got != want {
		t.Errorf("providers = %s, want %s (no Gemini or Claude key: skipped)", got, want)
	}
}
