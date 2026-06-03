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

// GetChart returns the first stored record for a public content-addressed id.
func (r *MemoryChartRepository) GetChart(_ context.Context, id string) (ChartRecord, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	records := r.sortedRecordsLocked()
	for _, record := range records {
		if record.ID == id {
			return record, true, nil
		}
	}
	return ChartRecord{}, false, nil
}

// ListCharts returns stored chart inputs sorted by creation time, then id.
func (r *MemoryChartRepository) ListCharts(_ context.Context) ([]ChartRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.sortedRecordsLocked(), nil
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
			if out[i].ID == out[j].ID {
				return out[i].RepositoryKey < out[j].RepositoryKey
			}
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

func repositoryKey(userID, buildHash string) string {
	return userID + "\x00" + buildHash
}
