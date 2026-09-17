package telemetry

import (
	"context"
	"time"
	"tuvi/internal/store"
)

func WrapChartRepository(repo store.ChartRepository) store.ChartRepository {
	if repo == nil {
		return nil
	}
	return chartRepository{inner: repo}
}

func WrapAnalysisRepository(repo store.AnalysisRepository) store.AnalysisRepository {
	if repo == nil {
		return nil
	}
	return analysisRepository{inner: repo}
}

func WrapAnalysisRunRepository(repo store.AnalysisRunRepository) store.AnalysisRunRepository {
	if repo == nil {
		return nil
	}
	return analysisRunRepository{inner: repo}
}

func WrapAnalysisConversationRepository(repo store.AnalysisConversationRepository) store.AnalysisConversationRepository {
	if repo == nil {
		return nil
	}
	return analysisConversationRepository{inner: repo}
}

type chartRepository struct {
	inner store.ChartRepository
}

func (r chartRepository) UpsertChart(ctx context.Context, input store.ChartInput) (record store.ChartRecord, created bool, err error) {
	started := time.Now()
	defer func() { ObservePostgres("chart.upsert", Status(err), Since(started)) }()
	return r.inner.UpsertChart(ctx, input)
}

func (r chartRepository) GetChart(ctx context.Context, id, userID string) (record store.ChartRecord, ok bool, err error) {
	started := time.Now()
	defer func() { ObservePostgres("chart.get", Status(err), Since(started)) }()
	return r.inner.GetChart(ctx, id, userID)
}

func (r chartRepository) ListCharts(ctx context.Context, query store.ChartListQuery) (page store.ChartListPage, err error) {
	started := time.Now()
	defer func() { ObservePostgres("chart.list", Status(err), Since(started)) }()
	return r.inner.ListCharts(ctx, query)
}

func (r chartRepository) DeleteChart(ctx context.Context, id string) (deleted bool, err error) {
	started := time.Now()
	defer func() { ObservePostgres("chart.delete", Status(err), Since(started)) }()
	return r.inner.DeleteChart(ctx, id)
}

type analysisRepository struct {
	inner store.AnalysisRepository
}

func (r analysisRepository) UpsertAnalysis(ctx context.Context, input store.AnalysisInput) (section store.AnalysisSection, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis.upsert", Status(err), Since(started)) }()
	return r.inner.UpsertAnalysis(ctx, input)
}

func (r analysisRepository) GetAnalysis(ctx context.Context, query store.AnalysisQuery) (sections []store.AnalysisSection, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis.get", Status(err), Since(started)) }()
	return r.inner.GetAnalysis(ctx, query)
}

func (r analysisRepository) GetAnalysisBySignature(ctx context.Context, signature string) (section store.AnalysisSection, ok bool, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis.get_by_signature", Status(err), Since(started)) }()
	return r.inner.GetAnalysisBySignature(ctx, signature)
}

type analysisRunRepository struct {
	inner store.AnalysisRunRepository
}

func (r analysisRunRepository) CreateAnalysisRun(ctx context.Context, input store.AnalysisRunInput) (run store.AnalysisRun, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run.create", Status(err), Since(started)) }()
	return r.inner.CreateAnalysisRun(ctx, input)
}

func (r analysisRunRepository) GetAnalysisRun(ctx context.Context, id string) (run store.AnalysisRun, ok bool, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run.get", Status(err), Since(started)) }()
	return r.inner.GetAnalysisRun(ctx, id)
}

func (r analysisRunRepository) GetActiveAnalysisRun(ctx context.Context, chartID, requestKey string) (run store.AnalysisRun, ok bool, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run.get_active", Status(err), Since(started)) }()
	return r.inner.GetActiveAnalysisRun(ctx, chartID, requestKey)
}

func (r analysisRunRepository) UpdateAnalysisRunStatus(ctx context.Context, input store.AnalysisRunStatusInput) (run store.AnalysisRun, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run.update_status", Status(err), Since(started)) }()
	return r.inner.UpdateAnalysisRunStatus(ctx, input)
}

func (r analysisRunRepository) AppendAnalysisRunEvent(ctx context.Context, input store.AnalysisRunEventInput) (event store.AnalysisRunEvent, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run.append_event", Status(err), Since(started)) }()
	return r.inner.AppendAnalysisRunEvent(ctx, input)
}

func (r analysisRunRepository) ListAnalysisRunEvents(ctx context.Context, query store.AnalysisRunEventsQuery) (events []store.AnalysisRunEvent, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run.list_events", Status(err), Since(started)) }()
	return r.inner.ListAnalysisRunEvents(ctx, query)
}

func (r analysisRunRepository) ListAnalysisRuns(ctx context.Context, query store.AnalysisRunsQuery) (runs []store.AnalysisRun, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run.list", Status(err), Since(started)) }()
	return r.inner.ListAnalysisRuns(ctx, query)
}

func (r analysisRunRepository) ClaimQueuedAnalysisRun(ctx context.Context, input store.AnalysisRunClaimInput) (run store.AnalysisRun, ok bool, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run.claim_queued", Status(err), Since(started)) }()
	return r.inner.ClaimQueuedAnalysisRun(ctx, input)
}

func (r analysisRunRepository) AnalysisRunQueueDepth(ctx context.Context) (depth store.AnalysisRunQueueDepth, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run.queue_depth", Status(err), Since(started)) }()
	return r.inner.AnalysisRunQueueDepth(ctx)
}

func (r analysisRunRepository) UpsertAnalysisRunStep(ctx context.Context, input store.AnalysisRunStepInput) (step store.AnalysisRunStep, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run_step.upsert", Status(err), Since(started)) }()
	return r.inner.UpsertAnalysisRunStep(ctx, input)
}

func (r analysisRunRepository) ListAnalysisRunSteps(ctx context.Context, query store.AnalysisRunStepsQuery) (steps []store.AnalysisRunStep, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_run_step.list", Status(err), Since(started)) }()
	return r.inner.ListAnalysisRunSteps(ctx, query)
}

func (r analysisRunRepository) AppendLLMUsageEvent(ctx context.Context, input store.LLMUsageEventInput) (event store.LLMUsageEvent, err error) {
	started := time.Now()
	defer func() { ObservePostgres("llm_usage.append", Status(err), Since(started)) }()
	return r.inner.AppendLLMUsageEvent(ctx, input)
}

func (r analysisRunRepository) ListLLMUsageEvents(ctx context.Context, query store.LLMUsageEventsQuery) (events []store.LLMUsageEvent, err error) {
	started := time.Now()
	defer func() { ObservePostgres("llm_usage.list", Status(err), Since(started)) }()
	return r.inner.ListLLMUsageEvents(ctx, query)
}

type analysisConversationRepository struct {
	inner store.AnalysisConversationRepository
}

func (r analysisConversationRepository) CreateConversation(ctx context.Context, input store.AnalysisConversationInput) (conversation store.AnalysisConversation, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_conversation.create", Status(err), Since(started)) }()
	return r.inner.CreateConversation(ctx, input)
}

func (r analysisConversationRepository) GetConversation(ctx context.Context, id string) (conversation store.AnalysisConversation, ok bool, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_conversation.get", Status(err), Since(started)) }()
	return r.inner.GetConversation(ctx, id)
}

func (r analysisConversationRepository) ListConversations(ctx context.Context, query store.AnalysisConversationsQuery) (conversations []store.AnalysisConversation, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_conversation.list", Status(err), Since(started)) }()
	return r.inner.ListConversations(ctx, query)
}

func (r analysisConversationRepository) CreateMessage(ctx context.Context, input store.AnalysisMessageInput) (message store.AnalysisMessage, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_message.create", Status(err), Since(started)) }()
	return r.inner.CreateMessage(ctx, input)
}

func (r analysisConversationRepository) UpdateMessage(ctx context.Context, input store.AnalysisMessageUpdateInput) (message store.AnalysisMessage, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_message.update", Status(err), Since(started)) }()
	return r.inner.UpdateMessage(ctx, input)
}

func (r analysisConversationRepository) ListMessages(ctx context.Context, query store.AnalysisMessagesQuery) (messages []store.AnalysisMessage, err error) {
	started := time.Now()
	defer func() { ObservePostgres("analysis_message.list", Status(err), Since(started)) }()
	return r.inner.ListMessages(ctx, query)
}
