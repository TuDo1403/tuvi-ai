package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/project"
)

func TestMemoryAnalysisRepositoryUpsertGetAndSignature(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryAnalysisRepository()
	input := AnalysisInput{
		ChartID:    "chart-a",
		EntityAddr: "palace:self",
		Scope:      "palace",
		Time:       project.TimeCoord{Year: 2026, Month: 4},
		Locale:     "vi",
		Model:      "openai/gpt-5",
		Title:      "Cung Mệnh",
		Markdown:   "Mệnh có Sát Phá Tham.",
		Refs:       []AnalysisRef{{Kind: "palace", ID: "self"}, {Kind: "pattern", ID: "sat_pha_tham"}},
		Trace:      json.RawMessage(`{"session_id":"sess_1"}`),
		Status:     AnalysisStatusFinal,
	}

	signature := AnalysisSignature(AnalysisSignatureInput{
		ChartID:       input.ChartID,
		EntityAddr:    input.EntityAddr,
		Scope:         input.Scope,
		Time:          input.Time,
		Locale:        input.Locale,
		ConventionRev: "cohoc_vn_reference",
		EngineVersion: "m4-test",
		PromptVersion: "m4-test",
		Model:         input.Model,
		GraphHash:     "graph-a",
	})
	require.NotEmpty(t, signature)
	input.Signature = signature

	created, err := repo.UpsertAnalysis(ctx, input)
	require.NoError(t, err)
	require.Equal(t, signature, created.Signature)
	require.Equal(t, input.Markdown, created.Markdown)
	require.Equal(t, input.Refs, created.Refs)
	require.JSONEq(t, string(input.Trace), string(created.Trace))
	require.Equal(t, AnalysisStatusFinal, created.Status)
	require.False(t, created.CreatedAt.IsZero())
	require.False(t, created.UpdatedAt.IsZero())

	input.Markdown = "Updated analysis."
	input.Status = AnalysisStatusDraft
	updated, err := repo.UpsertAnalysis(ctx, input)
	require.NoError(t, err)
	require.Equal(t, created.Signature, updated.Signature)
	require.Equal(t, created.CreatedAt, updated.CreatedAt)
	require.Equal(t, "Updated analysis.", updated.Markdown)
	require.Equal(t, AnalysisStatusDraft, updated.Status)

	bySignature, ok, err := repo.GetAnalysisBySignature(ctx, signature)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, updated.Markdown, bySignature.Markdown)

	sections, err := repo.GetAnalysis(ctx, AnalysisQuery{
		ChartID:    "chart-a",
		EntityAddr: "palace:self",
		Scope:      "palace",
		Time:       project.TimeCoord{Year: 2026, Month: 4},
	})
	require.NoError(t, err)
	require.Len(t, sections, 1)
	require.Equal(t, updated.Signature, sections[0].Signature)
}

func TestAnalysisSignatureIsStableAndScopeSensitive(t *testing.T) {
	base := AnalysisSignatureInput{
		ChartID:       "chart-a",
		EntityAddr:    "palace:self",
		Scope:         "palace",
		Time:          project.TimeCoord{Year: 2026},
		Locale:        "vi",
		ConventionRev: "cohoc_vn_reference",
		EngineVersion: "engine-a",
		PromptVersion: "prompt-a",
		Model:         "model-a",
		GraphHash:     "graph-a",
	}

	require.Equal(t, AnalysisSignature(base), AnalysisSignature(base))
	changed := base
	changed.EntityAddr = "palace:wealth"
	require.NotEqual(t, AnalysisSignature(base), AnalysisSignature(changed))
}

func TestNormalizeAnalysisInputRemovesNULBytes(t *testing.T) {
	input := AnalysisInput{
		Signature:  " sig\x00 ",
		ChartID:    " chart\x00-a ",
		EntityAddr: " palace\x00:self ",
		Scope:      " palace\x00 ",
		Locale:     " vi\x00 ",
		Model:      " model\x00-a ",
		Title:      "Cung\x00 Mệnh",
		Markdown:   "Mệnh có\x00 Sát Phá Tham.",
		Refs:       []AnalysisRef{{Kind: "pa\x00lace", ID: "sel\x00f"}},
		Trace:      json.RawMessage(`{"source":"a\u0000b","items":["x\u0000y"]}`),
		Status:     " final\x00 ",
	}

	normalized, err := normalizeAnalysisInput(input)
	require.NoError(t, err)
	require.Equal(t, "sig", normalized.Signature)
	require.Equal(t, "chart-a", normalized.ChartID)
	require.Equal(t, "palace:self", normalized.EntityAddr)
	require.Equal(t, "palace", normalized.Scope)
	require.Equal(t, "vi", normalized.Locale)
	require.Equal(t, "model-a", normalized.Model)
	require.Equal(t, "Cung Mệnh", normalized.Title)
	require.Equal(t, "Mệnh có Sát Phá Tham.", normalized.Markdown)
	require.Equal(t, []AnalysisRef{{Kind: "palace", ID: "self"}}, normalized.Refs)
	require.Equal(t, AnalysisStatusFinal, normalized.Status)
	require.NotContains(t, string(normalized.Trace), "\x00")
	require.JSONEq(t, `{"items":["xy"],"source":"ab"}`, string(normalized.Trace))
}

func TestMemoryAnalysisRunRepositoryAppendsReplayableEvents(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryAnalysisRunRepository()
	run, err := repo.CreateAnalysisRun(ctx, AnalysisRunInput{
		ID:         "run-a",
		ChartID:    "chart-a",
		EntityAddr: "chart",
		Scope:      "reading",
		Question:   "Luận giải",
		Topic:      "general",
		RequestKey: "request-a",
	})
	require.NoError(t, err)
	require.Equal(t, AnalysisRunQueued, run.Status)

	first, err := repo.AppendAnalysisRunEvent(ctx, AnalysisRunEventInput{RunID: run.ID, EventType: "state", Payload: json.RawMessage(`{"state":"anchor"}`)})
	require.NoError(t, err)
	second, err := repo.AppendAnalysisRunEvent(ctx, AnalysisRunEventInput{RunID: run.ID, EventType: "delta", Payload: json.RawMessage(`{"text":"abc\u0000def"}`), Text: "abc\x00def"})
	require.NoError(t, err)
	require.Equal(t, int64(1), first.Seq)
	require.Equal(t, int64(2), second.Seq)
	require.NotContains(t, string(second.Payload), "\x00")
	require.Equal(t, "abcdef", second.Text)

	events, err := repo.ListAnalysisRunEvents(ctx, AnalysisRunEventsQuery{RunID: run.ID, AfterSeq: 1, Limit: 10})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, int64(2), events[0].Seq)

	active, ok, err := repo.GetActiveAnalysisRun(ctx, "chart-a", "request-a")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, run.ID, active.ID)

	done, err := repo.UpdateAnalysisRunStatus(ctx, AnalysisRunStatusInput{ID: run.ID, Status: AnalysisRunDone, FinalSignature: "sig-a"})
	require.NoError(t, err)
	require.Equal(t, AnalysisRunDone, done.Status)
	require.Equal(t, "sig-a", done.FinalSignature)
	require.NotNil(t, done.CompletedAt)

	_, ok, err = repo.GetActiveAnalysisRun(ctx, "chart-a", "request-a")
	require.NoError(t, err)
	require.False(t, ok)
}

func TestMemoryAnalysisConversationRepositoryOrdersMessages(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryAnalysisConversationRepository()
	conversation, err := repo.CreateConversation(ctx, AnalysisConversationInput{
		ID:         "conv-a",
		ChartID:    "chart-a",
		EntityAddr: "palace:self",
		Target:     "palace",
		Title:      "Luận cung Mệnh",
	})
	require.NoError(t, err)
	require.Equal(t, AnalysisConversationActive, conversation.Status)

	user, err := repo.CreateMessage(ctx, AnalysisMessageInput{
		ID:             "msg-user",
		ConversationID: conversation.ID,
		Role:           AnalysisMessageRoleUser,
		Markdown:       "Nói kỹ hơn",
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), user.Seq)
	require.Equal(t, AnalysisMessageFinal, user.Status)

	assistant, err := repo.CreateMessage(ctx, AnalysisMessageInput{
		ID:             "msg-assistant",
		ConversationID: conversation.ID,
		Role:           AnalysisMessageRoleAssistant,
		Title:          "Nói kỹ hơn",
		Status:         AnalysisMessagePending,
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), assistant.Seq)

	updated, err := repo.UpdateMessage(ctx, AnalysisMessageUpdateInput{
		ID:       assistant.ID,
		RunID:    "run-a",
		Markdown: "Phần trả lời đã xong.",
		Status:   AnalysisMessageFinal,
	})
	require.NoError(t, err)
	require.Equal(t, "run-a", updated.RunID)
	require.Equal(t, "Phần trả lời đã xong.", updated.Markdown)

	messages, err := repo.ListMessages(ctx, AnalysisMessagesQuery{ConversationID: conversation.ID})
	require.NoError(t, err)
	require.Len(t, messages, 2)
	require.Equal(t, "msg-user", messages[0].ID)
	require.Equal(t, "msg-assistant", messages[1].ID)
}

func TestPostgresAnalysisRepositorySatisfiesContract(t *testing.T) {
	var _ AnalysisRepository = (*PostgresAnalysisRepository)(nil)
}

func TestPostgresAnalysisRunRepositorySatisfiesContract(t *testing.T) {
	var _ AnalysisRunRepository = (*PostgresAnalysisRunRepository)(nil)
}

func TestMemoryAnalysisConversationRepositorySatisfiesContract(t *testing.T) {
	var _ AnalysisConversationRepository = (*MemoryAnalysisConversationRepository)(nil)
}
