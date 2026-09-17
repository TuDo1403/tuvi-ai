// Package store owns persisted chart inputs and deterministic chart caches.
package store

import (
	"context"
	"time"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

// ChartInput is the persisted source of truth for a chart. Derived DTOs and
// NatalChart values are intentionally excluded.
type ChartInput struct {
	UserID     string
	Label      string
	Subject    chart.Subject
	Convention canon.ConventionID
	BuildHash  string
}

// ChartRecord is a stored chart input plus persistence metadata.
type ChartRecord struct {
	ID            string
	RepositoryKey string
	UserID        string
	Label         string
	Subject       chart.Subject
	Convention    canon.ConventionID
	BuildHash     string
	CreatedAt     time.Time
}

type ChartListQuery struct {
	UserID             string
	Limit              int
	AfterCreatedAt     time.Time
	AfterRepositoryKey string
}

type ChartListCursor struct {
	CreatedAt     time.Time
	RepositoryKey string
}

type ChartListPage struct {
	Records    []ChartRecord
	NextCursor *ChartListCursor
}

// ChartRepository stores chart inputs and deduplicates on user_id + build_hash.
type ChartRepository interface {
	UpsertChart(ctx context.Context, input ChartInput) (ChartRecord, bool, error)
	GetChart(ctx context.Context, id, userID string) (ChartRecord, bool, error)
	ListCharts(ctx context.Context, query ChartListQuery) (ChartListPage, error)
	DeleteChart(ctx context.Context, id string) (bool, error)
}
