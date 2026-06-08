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

	down := readDBFile(t, "migrations/0003_analysis_runs.down.sql")
	require.Contains(t, down, "DROP TABLE IF EXISTS analysis_run_events")
	require.Contains(t, down, "DROP TABLE IF EXISTS analysis_runs")

	queries := readDBFile(t, "queries/analysis_runs.sql")
	require.Contains(t, queries, "-- name: CreateAnalysisRun :one")
	require.Contains(t, queries, "-- name: GetAnalysisRun :one")
	require.Contains(t, queries, "-- name: GetActiveAnalysisRun :one")
	require.Contains(t, queries, "-- name: UpdateAnalysisRunStatus :one")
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
