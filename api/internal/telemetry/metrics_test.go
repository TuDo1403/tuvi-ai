package telemetry_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/telemetry"
)

func TestLLMUsageMetricsExposeTokenAndRequestCounters(t *testing.T) {
	telemetry.ObserveLLMUsage(telemetry.LLMUsageObservation{
		ProviderID:       "openai",
		ModelID:          "gpt-5.5",
		Status:           "ok",
		PromptTokens:     100,
		CompletionTokens: 40,
		ReasoningTokens:  10,
		TotalTokens:      150,
	})

	var out strings.Builder
	telemetry.WritePrometheus(&out)
	require.Contains(t, out.String(), "tuvi_llm_requests_total")
	require.Contains(t, out.String(), "tuvi_llm_tokens_total")
	require.NotContains(t, out.String(), "run_id")
}
