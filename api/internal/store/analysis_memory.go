package store

import (
	"context"
	"sort"
	"sync"
	"time"
)

// MemoryAnalysisRepository is a thread-safe analysis repository for tests and local use.
type MemoryAnalysisRepository struct {
	mu       sync.RWMutex
	sections map[string]AnalysisSection
}

// NewMemoryAnalysisRepository creates an empty in-memory analysis repository.
func NewMemoryAnalysisRepository() *MemoryAnalysisRepository {
	return &MemoryAnalysisRepository{sections: map[string]AnalysisSection{}}
}

// UpsertAnalysis creates or replaces a content-addressed analysis section.
func (r *MemoryAnalysisRepository) UpsertAnalysis(_ context.Context, input AnalysisInput) (AnalysisSection, error) {
	normalized, err := normalizeAnalysisInput(input)
	if err != nil {
		return AnalysisSection{}, err
	}
	now := time.Now().UTC()

	r.mu.Lock()
	defer r.mu.Unlock()
	createdAt := now
	if existing, ok := r.sections[normalized.Signature]; ok {
		createdAt = existing.CreatedAt
	}
	section := analysisSectionFromInput(normalized, createdAt, now)
	r.sections[section.Signature] = section
	return section, nil
}

// GetAnalysis returns matching sections sorted by entity, scope, and signature.
func (r *MemoryAnalysisRepository) GetAnalysis(_ context.Context, query AnalysisQuery) ([]AnalysisSection, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []AnalysisSection{}
	for _, section := range r.sections {
		if !analysisMatches(section, query) {
			continue
		}
		out = append(out, cloneAnalysisSection(section))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].EntityAddr != out[j].EntityAddr {
			return out[i].EntityAddr < out[j].EntityAddr
		}
		if out[i].Scope != out[j].Scope {
			return out[i].Scope < out[j].Scope
		}
		return out[i].Signature < out[j].Signature
	})
	return out, nil
}

// GetAnalysisBySignature returns one content-addressed section.
func (r *MemoryAnalysisRepository) GetAnalysisBySignature(_ context.Context, signature string) (AnalysisSection, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	section, ok := r.sections[signature]
	if !ok {
		return AnalysisSection{}, false, nil
	}
	return cloneAnalysisSection(section), true, nil
}

func analysisMatches(section AnalysisSection, query AnalysisQuery) bool {
	if query.ChartID != "" && section.ChartID != query.ChartID {
		return false
	}
	if query.EntityAddr != "" && section.EntityAddr != query.EntityAddr {
		return false
	}
	if query.Scope != "" && section.Scope != query.Scope {
		return false
	}
	if query.Status != "" && section.Status != query.Status {
		return false
	}
	if query.Time.Year != 0 && section.Time.Year != query.Time.Year {
		return false
	}
	if query.Time.Month != 0 && section.Time.Month != query.Time.Month {
		return false
	}
	if query.Time.Day != 0 && section.Time.Day != query.Time.Day {
		return false
	}
	if query.Time.Hour != 0 && section.Time.Hour != query.Time.Hour {
		return false
	}
	return true
}

func cloneAnalysisSection(section AnalysisSection) AnalysisSection {
	section.Refs = append([]AnalysisRef(nil), section.Refs...)
	section.Trace = append([]byte(nil), section.Trace...)
	return section
}
