package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"tuvi/internal/analysis"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/project"
	"tuvi/internal/core/textnorm"
	"tuvi/internal/store"
)

func (s *Server) callAnalysisGet(ctx context.Context, args map[string]any) (CallResult, error) {
	parsed, err := decodeAnalysisArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	sections, err := s.analysisRepo.GetAnalysis(ctx, store.AnalysisQuery{
		ChartID:    parsed.ChartID,
		EntityAddr: parsed.EntityAddr,
		Scope:      parsed.Scope,
		Time:       timeCoordFromAnalysisArgs(parsed),
	})
	if err != nil {
		return errorResult(err), nil
	}
	return jsonResult(AnalysisPayload{Sections: sections})
}

func (s *Server) callAnalysisUpdate(ctx context.Context, args map[string]any) (CallResult, error) {
	if !s.analysisWritesEnabled {
		return errorResult(fmt.Errorf("analysis.update is disabled")), nil
	}
	parsed, err := decodeAnalysisArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	input := store.AnalysisInput{
		ChartID:    parsed.ChartID,
		EntityAddr: parsed.EntityAddr,
		Scope:      parsed.Scope,
		Time:       timeCoordFromAnalysisArgs(parsed),
		Locale:     parsed.Locale,
		Model:      parsed.Model,
		Title:      parsed.Title,
		Markdown:   parsed.Markdown,
		Refs:       parsed.Refs,
		Trace:      parsed.Trace,
		Status:     parsed.Status,
	}
	input.Signature = analysisSignature(input, s.conv.ID)
	section, err := s.analysisRepo.UpsertAnalysis(ctx, input)
	if err != nil {
		return errorResult(err), nil
	}
	return jsonResult(AnalysisPayload{Sections: []store.AnalysisSection{section}})
}

func decodeAnalysisArgs(args map[string]any) (analysisArgs, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return analysisArgs{}, err
	}
	var parsed analysisArgs
	if err := json.Unmarshal(data, &parsed); err != nil {
		return analysisArgs{}, err
	}
	return parsed, nil
}

func timeCoordFromAnalysisArgs(args analysisArgs) project.TimeCoord {
	if args.Time == nil {
		return project.TimeCoord{}
	}
	return project.TimeCoord{
		Year:  args.Time.Year,
		Month: uint8(args.Time.Month),
		Day:   uint8(args.Time.Day),
		Hour:  uint8(args.Time.Hour),
	}
}

func analysisSignature(input store.AnalysisInput, convention canon.ConventionID) string {
	return store.AnalysisSignature(store.AnalysisSignatureInput{
		ChartID:       input.ChartID,
		EntityAddr:    input.EntityAddr,
		Scope:         input.Scope,
		Time:          input.Time,
		Locale:        input.Locale,
		ConventionRev: string(convention),
		EngineVersion: "m4",
		PromptVersion: analysis.SystemPromptVersion,
		Model:         input.Model,
	})
}

func normalizeSearch(value string) string {
	return textnorm.NormalizeSearch(value)
}

func snippet(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) <= 220 {
		return text
	}
	return text[:220]
}
