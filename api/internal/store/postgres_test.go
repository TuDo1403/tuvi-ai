package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChartMigrationAndQueriesDefineInputOnlyStore(t *testing.T) {
	up := readDBFile(t, "migrations/0001_charts.up.sql")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS charts")
	require.Contains(t, up, "subject JSONB NOT NULL")
	require.Contains(t, up, "convention JSONB NOT NULL")
	require.Contains(t, up, "build_hash BYTEA NOT NULL")
	require.Contains(t, up, "UNIQUE (user_id, build_hash)")
	require.Contains(t, up, "charts_build_hash_created_idx")
	require.NotContains(t, up, "board")
	require.NotContains(t, up, "placements")

	down := readDBFile(t, "migrations/0001_charts.down.sql")
	require.Contains(t, down, "DROP TABLE IF EXISTS charts")

	queries := readDBFile(t, "queries/charts.sql")
	require.Contains(t, queries, "-- name: UpsertChart :one")
	require.Contains(t, queries, "-- name: GetChart :one")
	require.Contains(t, queries, "-- name: ListCharts :many")
	require.Contains(t, queries, "-- name: DeleteChart :execrows")
}

func TestAnalysisMigrationAndQueriesDefineEntitySectionStore(t *testing.T) {
	up := readDBFile(t, "migrations/0002_analysis.up.sql")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS analysis_content")
	require.Contains(t, up, "signature TEXT PRIMARY KEY")
	require.Contains(t, up, "entity_addr TEXT NOT NULL")
	require.Contains(t, up, "markdown TEXT NOT NULL")
	require.Contains(t, up, "refs JSONB NOT NULL")
	require.Contains(t, up, "trace JSONB NOT NULL")
	require.Contains(t, up, "status TEXT NOT NULL")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS chart_analysis")
	require.Contains(t, up, "PRIMARY KEY (chart_id, entity_addr, scope, year, month, day, hour)")

	down := readDBFile(t, "migrations/0002_analysis.down.sql")
	require.Contains(t, down, "DROP TABLE IF EXISTS chart_analysis")
	require.Contains(t, down, "DROP TABLE IF EXISTS analysis_content")

	queries := readDBFile(t, "queries/analysis.sql")
	require.Contains(t, queries, "-- name: UpsertAnalysisContent :one")
	require.Contains(t, queries, "-- name: UpsertChartAnalysis :exec")
	require.Contains(t, queries, "-- name: GetAnalysisBySignature :one")
	require.Contains(t, queries, "-- name: GetAnalysisForChart :many")
}

func TestAnalysisRunMigrationAndQueriesDefineDurableStreamStore(t *testing.T) {
	up := readDBFile(t, "migrations/0003_analysis_runs.up.sql")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS analysis_runs")
	require.Contains(t, up, "request_key TEXT NOT NULL")
	require.Contains(t, up, "next_seq BIGINT NOT NULL DEFAULT 1")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS analysis_run_events")
	require.Contains(t, up, "PRIMARY KEY (run_id, seq)")
	require.Contains(t, up, "analysis_runs_chart_status_created_idx")
	require.Contains(t, up, "WHERE status IN ('queued', 'running')")

	down := readDBFile(t, "migrations/0003_analysis_runs.down.sql")
	require.Contains(t, down, "DROP TABLE IF EXISTS analysis_run_events")
	require.Contains(t, down, "DROP TABLE IF EXISTS analysis_runs")

	queries := readDBFile(t, "queries/analysis_runs.sql")
	require.Contains(t, queries, "-- name: CreateAnalysisRun :one")
	require.Contains(t, queries, "-- name: GetAnalysisRun :one")
	require.Contains(t, queries, "-- name: GetActiveAnalysisRun :one")
	require.Contains(t, queries, "-- name: UpdateAnalysisRunStatus :one")
	require.Contains(t, queries, "-- name: ClaimQueuedAnalysisRun :one")
	require.Contains(t, queries, "lease_until <= $3::timestamptz")
	require.Contains(t, queries, "-- name: AppendAnalysisRunEvent :one")
	require.Contains(t, queries, "-- name: ListAnalysisRunEvents :many")
	require.Contains(t, queries, "-- name: ListAnalysisRunsForChart :many")
}

func TestAnalysisConversationMigrationAndQueriesDefineChatStore(t *testing.T) {
	up := readDBFile(t, "migrations/0004_analysis_conversations.up.sql")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS analysis_conversations")
	require.Contains(t, up, "next_message_seq BIGINT NOT NULL DEFAULT 1")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS analysis_messages")
	require.Contains(t, up, "UNIQUE (conversation_id, seq)")
	require.Contains(t, up, "ALTER TABLE analysis_runs ADD COLUMN IF NOT EXISTS conversation_id")
	require.Contains(t, up, "ALTER TABLE analysis_runs ADD COLUMN IF NOT EXISTS assistant_message_id")
	require.Contains(t, up, "analysis_conversations_chart_status_updated_idx")

	down := readDBFile(t, "migrations/0004_analysis_conversations.down.sql")
	require.Contains(t, down, "DROP TABLE IF EXISTS analysis_messages")
	require.Contains(t, down, "DROP TABLE IF EXISTS analysis_conversations")

	queries := readDBFile(t, "queries/analysis_conversations.sql")
	require.Contains(t, queries, "-- name: CreateAnalysisConversation :one")
	require.Contains(t, queries, "-- name: ListAnalysisConversationsForChart :many")
	require.Contains(t, queries, "-- name: CreateAnalysisMessage :one")
	require.Contains(t, queries, "-- name: UpdateAnalysisMessage :one")
	require.Contains(t, queries, "-- name: ListAnalysisMessages :many")
}

func TestAnalysisConversationUserIDRepairMigrationBackfillsAppliedSchemas(t *testing.T) {
	up := readDBFile(t, "migrations/0006_analysis_conversation_user_id.up.sql")
	require.Contains(t, up, "ALTER TABLE analysis_conversations ADD COLUMN IF NOT EXISTS user_id")
	require.Contains(t, up, "analysis_conversations_user_updated_idx")
	require.Contains(t, up, "analysis_conversations_user_chart_updated_idx")

	down := readDBFile(t, "migrations/0006_analysis_conversation_user_id.down.sql")
	require.Contains(t, down, "ALTER TABLE analysis_conversations DROP COLUMN IF EXISTS user_id")
}

func TestAnalysisScalabilityMigrationAddsRunLeasing(t *testing.T) {
	up := readDBFile(t, "migrations/0009_analysis_scalability.up.sql")
	require.Contains(t, up, "ADD COLUMN IF NOT EXISTS worker_id")
	require.Contains(t, up, "ADD COLUMN IF NOT EXISTS lease_until")
	require.Contains(t, up, "ADD COLUMN IF NOT EXISTS started_at")
	require.Contains(t, up, "ADD COLUMN IF NOT EXISTS attempts")
	require.Contains(t, up, "analysis_runs_queue_claim_idx")
	require.Contains(t, up, "WHERE status = 'queued'")
	require.Contains(t, up, "analysis_runs_running_lease_idx")
	require.Contains(t, up, "WHERE status = 'running'")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS analysis_run_steps")
	require.Contains(t, up, "PRIMARY KEY (run_id, step_key)")
	require.Contains(t, up, "analysis_run_steps_status_idx")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS llm_usage_events")
	require.Contains(t, up, "raw_usage JSONB NOT NULL DEFAULT '{}'::jsonb")
	require.Contains(t, up, "llm_usage_events_run_idx")
	require.Contains(t, up, "llm_usage_events_provider_model_idx")

	down := readDBFile(t, "migrations/0009_analysis_scalability.down.sql")
	require.Contains(t, down, "DROP TABLE IF EXISTS llm_usage_events")
	require.Contains(t, down, "DROP TABLE IF EXISTS analysis_run_steps")
	require.Contains(t, down, "DROP INDEX IF EXISTS analysis_runs_running_lease_idx")
	require.Contains(t, down, "DROP COLUMN IF EXISTS worker_id")
}

func TestKnowledgeMigrationDefinesVectorSearchStore(t *testing.T) {
	up := readDBFile(t, "migrations/0005_knowledge_vectors.up.sql")
	require.Contains(t, up, "CREATE EXTENSION IF NOT EXISTS vector")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS knowledge_documents")
	require.Contains(t, up, "source_path TEXT NOT NULL UNIQUE")
	require.Contains(t, up, "CREATE TABLE IF NOT EXISTS knowledge_chunks")
	require.Contains(t, up, "embedding vector(384) NOT NULL")
	require.Contains(t, up, "knowledge_chunks_embedding_model_idx")
	require.Contains(t, up, "knowledge_chunks_embedding_hnsw_idx")
	require.NotContains(t, up, "knowledge_documents_source_path_idx")

	down := readDBFile(t, "migrations/0005_knowledge_vectors.down.sql")
	require.Contains(t, down, "DROP TABLE IF EXISTS knowledge_chunks")
	require.Contains(t, down, "DROP TABLE IF EXISTS knowledge_documents")
}

func TestSqlcConfigTargetsPGXV5(t *testing.T) {
	cfg := readRootFile(t, "sqlc.yaml")
	require.Contains(t, cfg, "version: \"2\"")
	require.Contains(t, cfg, "engine: \"postgresql\"")
	require.Contains(t, cfg, "sql_package: \"pgx/v5\"")
}

func TestPostgresChartRepositorySatisfiesContract(t *testing.T) {
	var _ ChartRepository = (*PostgresChartRepository)(nil)
}

func TestPostgresAnalysisConversationRepositorySatisfiesContract(t *testing.T) {
	var _ AnalysisConversationRepository = (*PostgresAnalysisConversationRepository)(nil)
}

func readDBFile(t *testing.T, path string) string {
	t.Helper()
	return readRootFile(t, filepath.Join("db", path))
}

func readRootFile(t *testing.T, path string) string {
	t.Helper()
	root := apiRoot(t)
	data, err := os.ReadFile(filepath.Join(root, path))
	require.NoError(t, err)
	return string(data)
}

func apiRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "sqlc.yaml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		require.NotEqual(t, dir, parent, "api root not found")
		dir = parent
	}
}
