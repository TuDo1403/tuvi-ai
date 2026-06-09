package tools

import (
	"tuvi/internal/board"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/timeline"
)

func (s *Server) callTimelineSearch(args map[string]any) (CallResult, error) {
	nc, dto, _, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	parsed, err := decodeTimelineSearchArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	req, err := timelineSearchRequest(nc, parsed, s.conv)
	if err != nil {
		return errorResult(err), nil
	}
	result, err := timeline.Search(req)
	if err != nil {
		return errorResult(err), nil
	}
	return jsonResult(timelineSearchPayload(dto, result, s.conv))
}

func timelineSearchPayload(dto board.DTO, result timeline.SearchResult, conv convention.Convention) TimelineSearchPayload {
	matches := make([]TimelineMatchDTO, 0, len(result.Matches))
	for _, match := range result.Matches {
		criteria := make([]TimelineCriterionDTO, 0, len(match.Criteria))
		for _, criterion := range match.Criteria {
			criteria = append(criteria, TimelineCriterionDTO{
				CriterionID: criterion.CriterionID,
				Status:      string(criterion.Status),
				Score:       criterion.Score,
				EvidenceIDs: criterion.EvidenceIDs,
			})
		}
		evidence := make([]TimelineEvidenceDTO, 0, len(match.Evidence))
		for _, item := range match.Evidence {
			evidence = append(evidence, timelineEvidenceDTO(dto, item, conv))
		}
		matches = append(matches, TimelineMatchDTO{
			MatchID:    match.MatchID,
			Period:     timelinePeriodDTO(dto, match.Period),
			Score:      match.Score,
			Confidence: match.Confidence,
			Polarity:   match.Polarity,
			Criteria:   criteria,
			Evidence:   evidence,
			Warnings:   match.Warnings,
		})
	}
	facets := make([]TimelineMajorCycleFacetDTO, 0, len(result.Facets.ByMajorCycle))
	for _, facet := range result.Facets.ByMajorCycle {
		facets = append(facets, TimelineMajorCycleFacetDTO{
			FromAge:    facet.FromAge,
			ToAge:      facet.ToAge,
			RoleID:     roleID(facet.Role),
			Role:       lexicon.Vietnamese.Role(facet.Role),
			BranchID:   branchID(facet.Branch),
			Branch:     lexicon.Vietnamese.Branch(facet.Branch),
			MatchCount: facet.MatchCount,
			MaxScore:   facet.MaxScore,
		})
	}
	return TimelineSearchPayload{
		ID:       result.ID,
		SearchID: result.SearchID,
		Grain:    string(result.Grain),
		Range: TimelineRangeDTO{
			Mode:      string(result.Range.Mode),
			FromAge:   result.Range.FromAge,
			ToAge:     result.Range.ToAge,
			FromYear:  result.Range.FromYear,
			ToYear:    result.Range.ToYear,
			FromMonth: result.Range.FromMonth,
			ToMonth:   result.Range.ToMonth,
			FromDay:   result.Range.FromDay,
			ToDay:     result.Range.ToDay,
			FromHour:  result.Range.FromHour,
			ToHour:    result.Range.ToHour,
		},
		Topic:   timelinePalaceRef(dto, result.TopicRole, result.TopicBranch),
		Matches: matches,
		Facets:  TimelineFacetDTO{ByMajorCycle: facets},
	}
}

func timelinePeriodDTO(dto board.DTO, period timeline.PeriodKey) TimelinePeriodDTO {
	return TimelinePeriodDTO{
		Kind:  string(period.Kind),
		Year:  period.Year,
		Month: period.Month,
		Day:   period.Day,
		Hour:  period.Hour,
		Age:   period.Age,
		MajorCycle: TimelineMajorCycleDTO{
			FromAge:  period.MajorFromAge,
			ToAge:    period.MajorToAge,
			RoleID:   roleID(period.MajorRole),
			Role:     lexicon.Vietnamese.Role(period.MajorRole),
			BranchID: branchID(period.MajorBranch),
			Branch:   lexicon.Vietnamese.Branch(period.MajorBranch),
		},
	}
}

func timelineEvidenceDTO(dto board.DTO, item timeline.Evidence, conv convention.Convention) TimelineEvidenceDTO {
	out := TimelineEvidenceDTO{
		EvidenceID:      item.EvidenceID,
		Kind:            string(item.Kind),
		Layer:           sourceLayerID(item.Layer),
		Cycle:           string(item.Cycle),
		RoleID:          roleID(item.Role),
		Role:            lexicon.Vietnamese.Role(item.Role),
		BranchID:        branchID(item.Branch),
		Branch:          lexicon.Vietnamese.Branch(item.Branch),
		RelationToTopic: string(item.RelationToTopic),
		EffectClass:     item.Effect,
		Weight:          item.Weight,
	}
	if item.Star != canon.StarNone {
		out.StarID = starIDString(item.Star)
		out.Star = lexicon.Vietnamese.Star(conv.Registry, item.Star)
		out.StarClass = starClassID(item.StarClass)
	}
	if item.Kind == timeline.FactTransform {
		out.TransformID = transformID(item.Transform)
		out.Transform = lexicon.Vietnamese.Transform(item.Transform)
		out.EffectClass = transformEffectClass(item.Transform)
		out.From = timelinePalaceRef(dto, item.FromRole, item.FromBranch)
		out.To = timelinePalaceRef(dto, item.ToRole, item.ToBranch)
	}
	return out
}

func timelinePalaceRef(dto board.DTO, role canon.PalaceRole, branch canon.Branch) PalaceRefDTO {
	if int(branch) >= 0 && int(branch) < len(dto.Cells) {
		return palaceRefFromCell(dto.Cells[branch], branch)
	}
	return PalaceRefDTO{
		RoleID:   roleID(role),
		Role:     lexicon.Vietnamese.Role(role),
		BranchID: branchID(branch),
		Branch:   lexicon.Vietnamese.Branch(branch),
	}
}
