package store

import (
	"context"
	"sort"
	"sync"
	"time"
)

// MemoryAnalysisConversationRepository is a thread-safe conversation store for
// tests and local non-Postgres mode.
type MemoryAnalysisConversationRepository struct {
	mu             sync.RWMutex
	conversations  map[string]AnalysisConversation
	messages       map[string]AnalysisMessage
	byConversation map[string][]string
	nextSeq        map[string]int64
}

// NewMemoryAnalysisConversationRepository creates an empty conversation store.
func NewMemoryAnalysisConversationRepository() *MemoryAnalysisConversationRepository {
	return &MemoryAnalysisConversationRepository{
		conversations:  map[string]AnalysisConversation{},
		messages:       map[string]AnalysisMessage{},
		byConversation: map[string][]string{},
		nextSeq:        map[string]int64{},
	}
}

func (r *MemoryAnalysisConversationRepository) CreateConversation(_ context.Context, input AnalysisConversationInput) (AnalysisConversation, error) {
	normalized, err := normalizeAnalysisConversationInput(input)
	if err != nil {
		return AnalysisConversation{}, err
	}
	now := time.Now().UTC()
	conversation := AnalysisConversation{
		ID:         normalized.ID,
		UserID:     normalized.UserID,
		ChartID:    normalized.ChartID,
		EntityAddr: normalized.EntityAddr,
		Target:     normalized.Target,
		Title:      normalized.Title,
		Subtitle:   normalized.Subtitle,
		Status:     normalized.Status,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.conversations[conversation.ID] = conversation
	if r.nextSeq[conversation.ID] == 0 {
		r.nextSeq[conversation.ID] = 1
	}
	return cloneAnalysisConversation(conversation), nil
}

func (r *MemoryAnalysisConversationRepository) GetConversation(_ context.Context, id string) (AnalysisConversation, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	conversation, ok := r.conversations[id]
	if !ok {
		return AnalysisConversation{}, false, nil
	}
	return cloneAnalysisConversation(conversation), true, nil
}

func (r *MemoryAnalysisConversationRepository) ListConversations(_ context.Context, query AnalysisConversationsQuery) ([]AnalysisConversation, error) {
	limit := query.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []AnalysisConversation{}
	for _, conversation := range r.conversations {
		if query.UserID != "" && conversation.UserID != query.UserID {
			continue
		}
		if query.ChartID != "" && conversation.ChartID != query.ChartID {
			continue
		}
		if query.Status != "" && conversation.Status != query.Status {
			continue
		}
		out = append(out, cloneAnalysisConversation(conversation))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryAnalysisConversationRepository) CreateMessage(_ context.Context, input AnalysisMessageInput) (AnalysisMessage, error) {
	normalized, err := normalizeAnalysisMessageInput(input)
	if err != nil {
		return AnalysisMessage{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	seq := r.nextSeq[normalized.ConversationID]
	if seq == 0 {
		seq = 1
	}
	r.nextSeq[normalized.ConversationID] = seq + 1
	now := time.Now().UTC()
	message := AnalysisMessage{
		ID:             normalized.ID,
		ConversationID: normalized.ConversationID,
		RunID:          normalized.RunID,
		Role:           normalized.Role,
		Title:          normalized.Title,
		Markdown:       normalized.Markdown,
		Status:         normalized.Status,
		Seq:            seq,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	r.messages[message.ID] = message
	r.byConversation[message.ConversationID] = append(r.byConversation[message.ConversationID], message.ID)
	if conversation, ok := r.conversations[message.ConversationID]; ok {
		conversation.UpdatedAt = now
		r.conversations[message.ConversationID] = conversation
	}
	return cloneAnalysisMessage(message), nil
}

func (r *MemoryAnalysisConversationRepository) UpdateMessage(_ context.Context, input AnalysisMessageUpdateInput) (AnalysisMessage, error) {
	normalized, err := normalizeAnalysisMessageUpdateInput(input)
	if err != nil {
		return AnalysisMessage{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	message := r.messages[normalized.ID]
	if normalized.RunID != "" {
		message.RunID = normalized.RunID
	}
	if normalized.Title != "" {
		message.Title = normalized.Title
	}
	message.Markdown = normalized.Markdown
	message.Status = normalized.Status
	message.UpdatedAt = time.Now().UTC()
	r.messages[message.ID] = message
	if conversation, ok := r.conversations[message.ConversationID]; ok {
		conversation.UpdatedAt = message.UpdatedAt
		r.conversations[message.ConversationID] = conversation
	}
	return cloneAnalysisMessage(message), nil
}

func (r *MemoryAnalysisConversationRepository) ListMessages(_ context.Context, query AnalysisMessagesQuery) ([]AnalysisMessage, error) {
	limit := query.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []AnalysisMessage{}
	for _, id := range r.byConversation[query.ConversationID] {
		message, ok := r.messages[id]
		if !ok {
			continue
		}
		out = append(out, cloneAnalysisMessage(message))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func cloneAnalysisConversation(conversation AnalysisConversation) AnalysisConversation {
	return conversation
}

func cloneAnalysisMessage(message AnalysisMessage) AnalysisMessage {
	return message
}
