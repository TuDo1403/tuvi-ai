package store

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	PatternKnowledgeStatusCandidate = "candidate"
	PatternKnowledgeStatusValidated = "validated"
	PatternKnowledgeStatusRejected  = "rejected"
	PatternKnowledgeStatusStale     = "stale"
)

// PatternKnowledgeCard is a reusable doctrine card for one deterministic
// pattern. It must not contain chart-specific fortune conclusions.
type PatternKnowledgeCard struct {
	PatternID              string          `json:"pattern_id"`
	Locale                 string          `json:"locale"`
	Status                 string          `json:"status"`
	Version                int             `json:"version"`
	Aliases                []string        `json:"aliases"`
	Summary                string          `json:"summary"`
	Claims                 []string        `json:"claims"`
	ApplicabilityRules     []string        `json:"applicability_rules"`
	FailureModes           []string        `json:"failure_modes"`
	SourceChunkIDs         []string        `json:"source_chunk_ids"`
	CreatedFromRunID       string          `json:"created_from_run_id"`
	Confidence             string          `json:"confidence"`
	PatternContractVersion string          `json:"pattern_contract_version"`
	KnowledgeCorpusHash    string          `json:"knowledge_corpus_hash"`
	PromptVersion          string          `json:"prompt_version"`
	Metadata               json.RawMessage `json:"metadata"`
	ValidatedAt            *time.Time      `json:"validated_at,omitempty"`
	LastUsedAt             *time.Time      `json:"last_used_at,omitempty"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

// PatternKnowledgeCardInput is the write shape for a reusable doctrine card.
type PatternKnowledgeCardInput struct {
	PatternID              string          `json:"pattern_id"`
	Locale                 string          `json:"locale"`
	Status                 string          `json:"status"`
	Version                int             `json:"version"`
	Aliases                []string        `json:"aliases"`
	Summary                string          `json:"summary"`
	Claims                 []string        `json:"claims"`
	ApplicabilityRules     []string        `json:"applicability_rules"`
	FailureModes           []string        `json:"failure_modes"`
	SourceChunkIDs         []string        `json:"source_chunk_ids"`
	CreatedFromRunID       string          `json:"created_from_run_id"`
	Confidence             string          `json:"confidence"`
	PatternContractVersion string          `json:"pattern_contract_version"`
	KnowledgeCorpusHash    string          `json:"knowledge_corpus_hash"`
	PromptVersion          string          `json:"prompt_version"`
	Metadata               json.RawMessage `json:"metadata"`
	ValidatedAt            *time.Time      `json:"validated_at,omitempty"`
	LastUsedAt             *time.Time      `json:"last_used_at,omitempty"`
}

// PatternKnowledgeCardQuery filters reusable doctrine cards.
type PatternKnowledgeCardQuery struct {
	PatternID  string
	PatternIDs []string
	Locale     string
	Status     string
	Statuses   []string
	Limit      int
}

// MemoryPatternKnowledgeRepository is a thread-safe card store for tests and
// local non-Postgres mode.
type MemoryPatternKnowledgeRepository struct {
	mu    sync.RWMutex
	cards map[string]PatternKnowledgeCard
}

func NewMemoryPatternKnowledgeRepository() *MemoryPatternKnowledgeRepository {
	return &MemoryPatternKnowledgeRepository{cards: map[string]PatternKnowledgeCard{}}
}

func (r *MemoryPatternKnowledgeRepository) UpsertPatternKnowledgeCard(_ context.Context, input PatternKnowledgeCardInput) (PatternKnowledgeCard, error) {
	card, err := normalizePatternKnowledgeCardInput(input)
	if err != nil {
		return PatternKnowledgeCard{}, err
	}
	now := time.Now().UTC()
	key := patternKnowledgeCardKey(card.PatternID, card.Locale, card.Version)

	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.cards[key]; ok {
		card.CreatedAt = existing.CreatedAt
	} else {
		card.CreatedAt = now
	}
	card.UpdatedAt = now
	r.cards[key] = clonePatternKnowledgeCard(card)
	return clonePatternKnowledgeCard(card), nil
}

func (r *MemoryPatternKnowledgeRepository) ListPatternKnowledgeCards(_ context.Context, query PatternKnowledgeCardQuery) ([]PatternKnowledgeCard, error) {
	limit := normalizePatternKnowledgeLimit(query.Limit)
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := []PatternKnowledgeCard{}
	patternIDs := stringSet(patternKnowledgePatternIDs(query))
	statuses := stringSet(patternKnowledgeStatuses(query))
	for _, card := range r.cards {
		if len(patternIDs) > 0 && !patternIDs[card.PatternID] {
			continue
		}
		if query.Locale != "" && card.Locale != query.Locale {
			continue
		}
		if len(statuses) > 0 && !statuses[card.Status] {
			continue
		}
		out = append(out, clonePatternKnowledgeCard(card))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
			if out[i].PatternID == out[j].PatternID {
				return out[i].Version > out[j].Version
			}
			return out[i].PatternID < out[j].PatternID
		}
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func normalizePatternKnowledgeCardInput(input PatternKnowledgeCardInput) (PatternKnowledgeCard, error) {
	patternID := strings.TrimSpace(input.PatternID)
	if patternID == "" {
		return PatternKnowledgeCard{}, fmt.Errorf("store: pattern_id is required")
	}
	locale := strings.TrimSpace(input.Locale)
	if locale == "" {
		locale = "vi"
	}
	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = PatternKnowledgeStatusCandidate
	}
	switch status {
	case PatternKnowledgeStatusCandidate, PatternKnowledgeStatusValidated, PatternKnowledgeStatusRejected, PatternKnowledgeStatusStale:
	default:
		return PatternKnowledgeCard{}, fmt.Errorf("store: unsupported pattern knowledge status %q", status)
	}
	version := input.Version
	if version <= 0 {
		version = 1
	}
	metadata := append(json.RawMessage(nil), input.Metadata...)
	if len(metadata) == 0 {
		metadata = json.RawMessage(`{}`)
	}
	return PatternKnowledgeCard{
		PatternID:              patternID,
		Locale:                 locale,
		Status:                 status,
		Version:                version,
		Aliases:                cleanStringList(input.Aliases),
		Summary:                strings.TrimSpace(input.Summary),
		Claims:                 cleanStringList(input.Claims),
		ApplicabilityRules:     cleanStringList(input.ApplicabilityRules),
		FailureModes:           cleanStringList(input.FailureModes),
		SourceChunkIDs:         cleanStringList(input.SourceChunkIDs),
		CreatedFromRunID:       strings.TrimSpace(input.CreatedFromRunID),
		Confidence:             strings.TrimSpace(input.Confidence),
		PatternContractVersion: strings.TrimSpace(input.PatternContractVersion),
		KnowledgeCorpusHash:    strings.TrimSpace(input.KnowledgeCorpusHash),
		PromptVersion:          strings.TrimSpace(input.PromptVersion),
		Metadata:               metadata,
		ValidatedAt:            cloneTimePtr(input.ValidatedAt),
		LastUsedAt:             cloneTimePtr(input.LastUsedAt),
	}, nil
}

func patternKnowledgePatternIDs(query PatternKnowledgeCardQuery) []string {
	values := append([]string(nil), query.PatternIDs...)
	if strings.TrimSpace(query.PatternID) != "" {
		values = append(values, query.PatternID)
	}
	return cleanStringList(values)
}

func patternKnowledgeStatuses(query PatternKnowledgeCardQuery) []string {
	values := append([]string(nil), query.Statuses...)
	if strings.TrimSpace(query.Status) != "" {
		values = append(values, query.Status)
	}
	return cleanStringList(values)
}

func stringSet(values []string) map[string]bool {
	if len(values) == 0 {
		return nil
	}
	out := make(map[string]bool, len(values))
	for _, value := range values {
		out[value] = true
	}
	return out
}

func normalizePatternKnowledgeLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func patternKnowledgeCardKey(patternID, locale string, version int) string {
	return patternID + "\x00" + locale + "\x00" + fmt.Sprint(version)
}

func cleanStringList(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func clonePatternKnowledgeCard(card PatternKnowledgeCard) PatternKnowledgeCard {
	card.Aliases = append([]string(nil), card.Aliases...)
	card.Claims = append([]string(nil), card.Claims...)
	card.ApplicabilityRules = append([]string(nil), card.ApplicabilityRules...)
	card.FailureModes = append([]string(nil), card.FailureModes...)
	card.SourceChunkIDs = append([]string(nil), card.SourceChunkIDs...)
	card.Metadata = append(json.RawMessage(nil), card.Metadata...)
	card.ValidatedAt = cloneTimePtr(card.ValidatedAt)
	card.LastUsedAt = cloneTimePtr(card.LastUsedAt)
	return card
}

func cloneTimePtr(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}
