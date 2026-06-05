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

func TestSqlcConfigTargetsPGXV5(t *testing.T) {
	cfg := readRootFile(t, "sqlc.yaml")
	require.Contains(t, cfg, "version: \"2\"")
	require.Contains(t, cfg, "engine: \"postgresql\"")
	require.Contains(t, cfg, "sql_package: \"pgx/v5\"")
}

func TestPostgresChartRepositorySatisfiesContract(t *testing.T) {
	var _ ChartRepository = (*PostgresChartRepository)(nil)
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
