package store

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// MemoryChartRepository is a thread-safe repository for tests and local API use.
type MemoryChartRepository struct {
	mu      sync.RWMutex
	records map[string]ChartRecord
}

// NewMemoryChartRepository creates an empty in-memory chart-input repository.
func NewMemoryChartRepository() *MemoryChartRepository {
	return &MemoryChartRepository{records: map[string]ChartRecord{}}
}

// UpsertChart stores chart inputs and returns false when the same user/hash
// already exists.
func (r *MemoryChartRepository) UpsertChart(_ context.Context, input ChartInput) (ChartRecord, bool, error) {
	if strings.TrimSpace(input.BuildHash) == "" {
		return ChartRecord{}, false, fmt.Errorf("store: build_hash is required")
	}
	key := repositoryKey(input.UserID, input.BuildHash)

	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.records[key]; ok {
		return existing, false, nil
	}

	now := time.Now().UTC()
	record := ChartRecord{
		ID:            input.BuildHash,
		RepositoryKey: key,
		UserID:        input.UserID,
		Label:         input.Label,
		Subject:       input.Subject,
		Convention:    input.Convention,
		BuildHash:     input.BuildHash,
		CreatedAt:     now,
	}
	r.records[key] = record
	return record, true, nil
}

// GetChart returns a stored record for a content-addressed id in a user scope.
func (r *MemoryChartRepository) GetChart(_ context.Context, id, userID string) (ChartRecord, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	records := r.sortedRecordsLocked()
	for _, record := range records {
		if record.ID == id && (userID == "" || record.UserID == userID) {
			return record, true, nil
		}
	}
	return ChartRecord{}, false, nil
}

// ListCharts returns a page of stored chart inputs sorted by creation time, then repository key.
func (r *MemoryChartRepository) ListCharts(_ context.Context, query ChartListQuery) (ChartListPage, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	limit := normalizeChartListLimit(query.Limit)
	records := r.sortedRecordsLocked()
	if query.UserID != "" {
		filtered := records[:0]
		for _, record := range records {
			if record.UserID == query.UserID {
				filtered = append(filtered, record)
			}
		}
		records = filtered
	}
	start := 0
	if !query.AfterCreatedAt.IsZero() || query.AfterRepositoryKey != "" {
		for start < len(records) && !chartAfter(records[start], query) {
			start++
		}
	}
	end := start + limit
	if end > len(records) {
		end = len(records)
	}
	page := ChartListPage{Records: append([]ChartRecord(nil), records[start:end]...)}
	if end < len(records) {
		next := records[end-1]
		page.NextCursor = &ChartListCursor{CreatedAt: next.CreatedAt, RepositoryKey: next.RepositoryKey}
	}
	return page, nil
}

// DeleteChart removes every stored record for a public content-addressed id.
func (r *MemoryChartRepository) DeleteChart(_ context.Context, id string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	deleted := false
	for key, record := range r.records {
		if record.ID == id {
			delete(r.records, key)
			deleted = true
		}
	}
	return deleted, nil
}

func (r *MemoryChartRepository) sortedRecordsLocked() []ChartRecord {
	out := make([]ChartRecord, 0, len(r.records))
	for _, record := range r.records {
		out = append(out, record)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].RepositoryKey < out[j].RepositoryKey
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

func repositoryKey(userID, buildHash string) string {
	return userID + "\x00" + buildHash
}

func chartAfter(record ChartRecord, query ChartListQuery) bool {
	if query.AfterCreatedAt.IsZero() {
		return true
	}
	if record.CreatedAt.After(query.AfterCreatedAt) {
		return true
	}
	return record.CreatedAt.Equal(query.AfterCreatedAt) && record.RepositoryKey > query.AfterRepositoryKey
}
