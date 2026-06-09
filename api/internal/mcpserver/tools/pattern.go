package tools

import (
	"fmt"
	"strconv"
	"strings"
	"tuvi/internal/board"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
)

func (s *Server) callPatternMatch(args map[string]any) (CallResult, error) {
	nc, dto, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	t, err := timeCoordFromArgs(parsed, false)
	if err != nil {
		return errorResult(err), nil
	}
	scope := strings.TrimSpace(parsed.Scope)
	if scope == "" {
		scope = "natal"
	}
	if scope != "natal" && scope != "time" && scope != "natal_and_time" {
		return errorResult(fmt.Errorf("unknown pattern scope %q", parsed.Scope)), nil
	}
	var view project.ChartView
	layer := "natal"
	if t.Year > 0 && scope != "natal" {
		view, err = project.Project(nc, t, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
		dto, err = board.BuildView(nc, t, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
		layer = scope
	} else {
		view, err = project.NatalView(nc, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
	}
	limit := parsed.Limit
	if limit <= 0 {
		limit = 20
	}
	topic := strings.TrimSpace(rawTopicString(parsed.Topic))
	if topic == "" {
		topic = "general"
	}
	matches := pattern.Detect(view)
	out := make([]PatternMatchDTO, 0, len(matches))
	for _, match := range matches {
		if len(out) >= limit {
			break
		}
		dtoMatch := s.patternMatchDTO(dto, view, match, topic, layer)
		if len(dtoMatch.Evidence) == 0 {
			continue
		}
		out = append(out, dtoMatch)
	}
	id := strings.TrimSpace(parsed.ChartID)
	if id == "" {
		id = dto.Center.BuildHash
	}
	return jsonResult(PatternMatchPayload{ID: id, Matches: out})
}

func (s *Server) patternMatchesForBranch(dto board.DTO, view project.ChartView, focus canon.Branch, topic string, layer string, limit int) []PatternMatchDTO {
	if limit <= 0 {
		limit = 20
	}
	matches := pattern.Detect(view)
	out := make([]PatternMatchDTO, 0, limit)
	seen := map[string]bool{}
	for _, match := range matches {
		if len(out) >= limit {
			break
		}
		if !PatternTouchesBranch(match, focus) {
			continue
		}
		dtoMatch := s.patternMatchDTO(dto, view, match, topic, layer)
		if len(dtoMatch.Evidence) == 0 {
			continue
		}
		key := dtoMatch.PatternID + "|" + dtoMatch.FocusBranch + "|" + dtoMatch.RelationLens
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, dtoMatch)
	}
	return out
}

func PatternTouchesBranch(match pattern.Match, focus canon.Branch) bool {
	if match.Focus == focus {
		return true
	}
	branches := match.Branches
	if len(match.Anchors) > 0 {
		branches = match.Anchors
	}
	for _, branch := range branches {
		if branch == focus {
			return true
		}
	}
	return false
}

func (s *Server) PatternMatchDTO(dto board.DTO, view project.ChartView, match pattern.Match, topic string, layer string) PatternMatchDTO {
	relation := pattern.RelationKey(match.Relation)
	branchEvidence := match.Branches
	if len(match.Anchors) > 0 {
		branchEvidence = match.Anchors
	}
	support := make([]PatternEvidenceDTO, 0, len(branchEvidence)+len(match.Placements))
	for _, branch := range branchEvidence {
		cell := dto.Cells[branch]
		support = append(support, PatternEvidenceDTO{
			EvidenceID: "pattern." + string(match.ID) + ".branch." + branchID(branch),
			RoleID:     roleID(canon.PalaceRole(cell.RoleID)),
			BranchID:   branchID(branch),
			Relation:   relation,
			Kind:       "palace",
		})
	}
	for _, placementIndex := range match.Placements {
		if placementIndex < 0 || placementIndex >= len(view.Effective) {
			continue
		}
		placement := view.Effective[placementIndex]
		cell := dto.Cells[placement.At]
		starID := starIDString(placement.ID)
		support = append(support, PatternEvidenceDTO{
			EvidenceID: "pattern." + string(match.ID) + ".placement." + strconv.Itoa(placementIndex),
			RoleID:     roleID(canon.PalaceRole(cell.RoleID)),
			BranchID:   branchID(placement.At),
			StarID:     starID,
			Layer:      sourceLayerID(placement.Source.Layer),
			Relation:   relation,
			Kind:       "star",
		})
	}
	focusBranch := match.Focus
	if int(focusBranch) < 0 || int(focusBranch) >= len(dto.Cells) {
		focusBranch = firstPatternBranch(match)
	}
	focusCell := dto.Cells[focusBranch]
	strength := "medium"
	if len(support) >= 4 {
		strength = "strong"
	} else if len(support) <= 1 {
		strength = "weak"
	}
	specialTags, requiresKnowledgeSearch, knowledgeQueries, knowledgeProfile, interpretationRisk := pattern.DefinitionMetadata(match.ID)
	cautions := []string{"Check Mệnh, tam phương, Tuần/Triệt, and Phi Hóa before applying this pattern as a major claim."}
	if requiresKnowledgeSearch {
		cautions = append(cautions, "Run knowledge.search before interpreting this pattern as good or bad.")
	}
	return PatternMatchDTO{
		PatternID:               string(match.ID),
		Name:                    match.Name,
		Method:                  "tam_hop",
		Layer:                   layer,
		Topic:                   topic,
		Classification:          patternClassification(match),
		FocusRole:               roleID(canon.PalaceRole(focusCell.RoleID)),
		FocusBranch:             branchID(focusBranch),
		RelationLens:            relation,
		Strength:                strength,
		SpecialTags:             specialTags,
		RequiresKnowledgeSearch: requiresKnowledgeSearch,
		KnowledgeQueries:        knowledgeQueries,
		KnowledgeProfile:        knowledgeProfileDTO(knowledgeProfile),
		InterpretationRisk:      interpretationRisk,
		Evidence:                support,
		SupportingEvidence:      support,
		BreakingEvidence:        []PatternEvidenceDTO{},
		Cautions:                cautions,
	}
}

func knowledgeProfileDTO(profile pattern.KnowledgeProfile) KnowledgeProfileDTO {
	return KnowledgeProfileDTO{
		PositiveTerms:       append([]string(nil), profile.PositiveTerms...),
		BreakerTerms:        append([]string(nil), profile.BreakerTerms...),
		ReverseTerms:        append([]string(nil), profile.ReverseTerms...),
		RequiredAnswers:     append([]string(nil), profile.RequiredAnswers...),
		ReconciliationStyle: profile.ReconciliationStyle,
	}
}

func patternTouchesBranch(match pattern.Match, focus canon.Branch) bool {
	return PatternTouchesBranch(match, focus)
}

func (s *Server) patternMatchDTO(dto board.DTO, view project.ChartView, match pattern.Match, topic string, layer string) PatternMatchDTO {
	return s.PatternMatchDTO(dto, view, match, topic, layer)
}

func firstPatternBranch(match pattern.Match) canon.Branch {
	if len(match.Branches) > 0 {
		return match.Branches[0]
	}
	return canon.BranchTy
}

func patternClassification(match pattern.Match) string {
	key := normalizeSearch(string(match.ID) + " " + match.Name)
	for _, token := range []string{"pha", "khong", "kiep", "ky", "triet", "tuan", "co than", "qua tu", "hao", "tang mon", "bach ho", "da la", "kinh duong"} {
		if strings.Contains(key, token) {
			return "blockage"
		}
	}
	for _, token := range []string{"thai tue", "loc ton circle", "sinh vuong mo", "moc suy tuyet", "thai doi benh", "lam duong tu"} {
		if strings.Contains(key, token) {
			return "modifier"
		}
	}
	return "support"
}

func patternMatchesToAny(matches []PatternMatchDTO) []any {
	out := make([]any, 0, len(matches))
	for _, match := range matches {
		out = append(out, match)
	}
	return out
}
