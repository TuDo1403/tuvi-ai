package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/project"
)

func BenchmarkPostgresChartRepositoryUpsertGet(b *testing.B) {
	ctx := context.Background()
	pool := benchmarkPostgresPool(b)
	repo := NewPostgresChartRepository(pool)
	subject := ansao.SubjectFromLunar(15, 6, 1990, false, 12, true)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		input := ChartInput{
			UserID:     "bench-user",
			Label:      "bench chart",
			Subject:    subject,
			Convention: canon.ConventionID("cohoc_vn_reference"),
			BuildHash:  fmt.Sprintf("%064x", i+1),
		}
		record, _, err := repo.UpsertChart(ctx, input)
		if err != nil {
			b.Fatal(err)
		}
		if _, ok, err := repo.GetChart(ctx, record.ID, "bench-user"); err != nil || !ok {
			b.Fatalf("GetChart ok=%v err=%v", ok, err)
		}
	}
}

func BenchmarkPostgresChartRepositoryList(b *testing.B) {
	ctx := context.Background()
	pool := benchmarkPostgresPool(b)
	repo := NewPostgresChartRepository(pool)
	subject := ansao.SubjectFromLunar(15, 6, 1990, false, 12, true)
	for i := 0; i < 500; i++ {
		_, _, err := repo.UpsertChart(ctx, ChartInput{
			UserID:     "bench-user",
			Label:      "bench chart",
			Subject:    subject,
			Convention: canon.ConventionID("cohoc_vn_reference"),
			BuildHash:  fmt.Sprintf("%064x", i+1),
		})
		if err != nil {
			b.Fatal(err)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		page, err := repo.ListCharts(ctx, ChartListQuery{UserID: "bench-user", Limit: 500})
		if err != nil {
			b.Fatal(err)
		}
		if len(page.Records) != 500 {
			b.Fatalf("ListCharts returned %d records", len(page.Records))
		}
	}
}

func BenchmarkPostgresAnalysisRepositoryUpsertGet(b *testing.B) {
	ctx := context.Background()
	pool := benchmarkPostgresPool(b)
	repo := NewPostgresAnalysisRepository(pool)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		signature := fmt.Sprintf("bench-analysis-%08d", i)
		input := AnalysisInput{
			Signature:  signature,
			ChartID:    "chart-bench",
			EntityAddr: "palace:self",
			Scope:      "palace",
			Time:       project.TimeCoord{Year: 2026, Month: 6},
			Locale:     "vi",
			Model:      "bench-model",
			Title:      "Benchmark Analysis",
			Markdown:   "Mệnh có dữ liệu benchmark để đo tốc độ lưu và đọc SQL.",
			Refs:       []AnalysisRef{{Kind: "palace", ID: "self"}},
			Trace:      json.RawMessage(`{"bench":true}`),
			Status:     AnalysisStatusFinal,
		}
		if _, err := repo.UpsertAnalysis(ctx, input); err != nil {
			b.Fatal(err)
		}
		if _, ok, err := repo.GetAnalysisBySignature(ctx, signature); err != nil || !ok {
			b.Fatalf("GetAnalysisBySignature ok=%v err=%v", ok, err)
		}
	}
}

func BenchmarkPostgresAnalysisRunRepositoryAppendListEvents(b *testing.B) {
	ctx := context.Background()
	pool := benchmarkPostgresPool(b)
	repo := NewPostgresAnalysisRunRepository(pool)
	run, err := repo.CreateAnalysisRun(ctx, AnalysisRunInput{
		ID:         "bench-run",
		ChartID:    "chart-bench",
		EntityAddr: "chart",
		Scope:      "reading",
		Time:       project.TimeCoord{Year: 2026},
		Question:   "Benchmark run",
		Topic:      "general",
		RequestKey: "bench-request",
		Status:     AnalysisRunRunning,
	})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		event, err := repo.AppendAnalysisRunEvent(ctx, AnalysisRunEventInput{
			RunID:     run.ID,
			EventType: "delta",
			Payload:   json.RawMessage(`{"delta":"benchmark"}`),
			Text:      "benchmark delta",
		})
		if err != nil {
			b.Fatal(err)
		}
		events, err := repo.ListAnalysisRunEvents(ctx, AnalysisRunEventsQuery{RunID: run.ID, AfterSeq: event.Seq - 1, Limit: 1})
		if err != nil {
			b.Fatal(err)
		}
		if len(events) != 1 || events[0].Seq != event.Seq {
			b.Fatalf("ListAnalysisRunEvents returned %d events for seq %d", len(events), event.Seq)
		}
	}
}

func BenchmarkPostgresAnalysisConversationRepositoryCreateUpdateMessage(b *testing.B) {
	ctx := context.Background()
	pool := benchmarkPostgresPool(b)
	repo := NewPostgresAnalysisConversationRepository(pool)
	conversation, err := repo.CreateConversation(ctx, AnalysisConversationInput{
		ID:         "bench-conversation",
		ChartID:    "chart-bench",
		EntityAddr: "chart",
		Target:     "chart",
		Title:      "Benchmark conversation",
		Status:     AnalysisConversationActive,
	})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		message, err := repo.CreateMessage(ctx, AnalysisMessageInput{
			ID:             fmt.Sprintf("bench-message-%08d", i),
			ConversationID: conversation.ID,
			Role:           AnalysisMessageRoleAssistant,
			Title:          "Benchmark",
			Status:         AnalysisMessagePending,
		})
		if err != nil {
			b.Fatal(err)
		}
		updated, err := repo.UpdateMessage(ctx, AnalysisMessageUpdateInput{
			ID:       message.ID,
			RunID:    fmt.Sprintf("bench-run-%08d", i),
			Markdown: "Benchmark analysis content.",
			Status:   AnalysisMessageFinal,
		})
		if err != nil {
			b.Fatal(err)
		}
		if updated.Status != AnalysisMessageFinal {
			b.Fatalf("UpdateMessage status=%s", updated.Status)
		}
	}
}

func BenchmarkPostgresAnalysisConversationRepositoryListMessages(b *testing.B) {
	ctx := context.Background()
	pool := benchmarkPostgresPool(b)
	repo := NewPostgresAnalysisConversationRepository(pool)
	conversation, err := repo.CreateConversation(ctx, AnalysisConversationInput{
		ID:         "bench-conversation",
		ChartID:    "chart-bench",
		EntityAddr: "chart",
		Target:     "chart",
		Title:      "Benchmark conversation",
		Status:     AnalysisConversationActive,
	})
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		if _, err := repo.CreateMessage(ctx, AnalysisMessageInput{
			ID:             fmt.Sprintf("bench-seeded-message-%03d", i),
			ConversationID: conversation.ID,
			Role:           AnalysisMessageRoleAssistant,
			Markdown:       "Seeded benchmark message.",
			Status:         AnalysisMessageFinal,
		}); err != nil {
			b.Fatal(err)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		messages, err := repo.ListMessages(ctx, AnalysisMessagesQuery{ConversationID: conversation.ID, Limit: 200})
		if err != nil {
			b.Fatal(err)
		}
		if len(messages) != 200 {
			b.Fatalf("ListMessages returned %d records", len(messages))
		}
	}
}

func benchmarkPostgresPool(b *testing.B) *pgxpool.Pool {
	b.Helper()
	dsn := os.Getenv("TUVI_BENCH_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		b.Skip("set TUVI_BENCH_DATABASE_URL or DATABASE_URL to run Postgres benchmarks")
	}

	ctx := context.Background()
	schema := fmt.Sprintf("tuvi_bench_%d_%d", os.Getpid(), time.Now().UnixNano())
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		b.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", schema))
		pool.Close()
	})
	if _, err := pool.Exec(ctx, fmt.Sprintf("CREATE SCHEMA %s", schema)); err != nil {
		b.Fatal(err)
	}
	if err := MigratePostgres(ctx, pool, filepath.Join(benchmarkAPIRoot(b), "db", "migrations")); err != nil {
		b.Fatal(err)
	}
	return pool
}

func benchmarkAPIRoot(b *testing.B) string {
	b.Helper()
	dir, err := os.Getwd()
	if err != nil {
		b.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "sqlc.yaml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			b.Fatal("api root not found")
		}
		dir = parent
	}
}
