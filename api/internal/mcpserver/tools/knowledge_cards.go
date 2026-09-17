package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"tuvi/internal/store"
)

func (s *Server) callKnowledgeCardGet(ctx context.Context, args map[string]any) (CallResult, error) {
	parsed, err := decodePatternKnowledgeArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	cards, err := s.patternKnowledgeRepo.ListPatternKnowledgeCards(ctx, store.PatternKnowledgeCardQuery{
		PatternID:  parsed.PatternID,
		PatternIDs: parsed.PatternIDs,
		Locale:     parsed.Locale,
		Status:     parsed.Status,
		Statuses:   parsed.Statuses,
		Limit:      parsed.Limit,
	})
	if err != nil {
		return errorResult(err), nil
	}
	return jsonResult(PatternKnowledgePayload{Cards: cards})
}

func (s *Server) callKnowledgeCardBatchGet(ctx context.Context, args map[string]any) (CallResult, error) {
	return s.callKnowledgeCardGet(ctx, args)
}

func (s *Server) callKnowledgeCardUpdate(ctx context.Context, args map[string]any) (CallResult, error) {
	if !s.analysisWritesEnabled {
		return errorResult(fmt.Errorf("knowledge.card.update is disabled")), nil
	}
	parsed, err := decodePatternKnowledgeArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	card, err := s.patternKnowledgeRepo.UpsertPatternKnowledgeCard(ctx, parsed.PatternKnowledgeCardInput)
	if err != nil {
		return errorResult(err), nil
	}
	return jsonResult(PatternKnowledgePayload{Cards: []store.PatternKnowledgeCard{card}})
}

func decodePatternKnowledgeArgs(args map[string]any) (patternKnowledgeArgs, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return patternKnowledgeArgs{}, err
	}
	var parsed patternKnowledgeArgs
	if err := json.Unmarshal(data, &parsed); err != nil {
		return patternKnowledgeArgs{}, err
	}
	return parsed, nil
}
