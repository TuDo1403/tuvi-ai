package tools

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"tuvi/internal/board"
	"tuvi/internal/core/ansao"
	"tuvi/internal/core/calendar"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/project"
)

func (s *Server) callTransformsGet(args map[string]any) (CallResult, error) {
	nc, dto, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	t, err := timeCoordFromArgs(parsed, false)
	if err != nil {
		return errorResult(err), nil
	}
	var view project.ChartView
	if t.Year > 0 {
		view, err = project.Project(nc, t, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
		dto, err = board.BuildView(nc, t, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
	}
	topicBranch, hasTopic, err := selectedBranch(nc, parsed)
	if err != nil {
		return errorResult(err), nil
	}
	if !hasTopic {
		topicBranch = nc.RoleAt[canon.RoleSelf]
	}
	topic := palaceRefFromCell(dto.Cells[topicBranch], topicBranch)
	source := strings.TrimSpace(parsed.Source)
	if source == "" {
		source = "all"
	}
	allow := func(layer string) bool {
		switch source {
		case "all":
			return true
		case "natal", "major_cycle", "annual", "palace_stem":
			return source == layer
		default:
			return false
		}
	}
	if source != "all" && source != "natal" && source != "major_cycle" && source != "annual" && source != "palace_stem" {
		return errorResult(fmt.Errorf("unknown transform source %q", parsed.Source)), nil
	}

	lines := make([]TransformLineDTO, 0, 12)
	if allow("natal") {
		lines = append(lines, s.transformLinesForGroup(dto, canon.LayerNatal, nc.Subject.YearStem, nc.Subject.YearBranch, ansao.NatalTuHoa(nc.Subject.YearStem), topicBranch)...)
	}
	if allow("palace_stem") {
		lines = append(lines, s.palaceStemTransformLinesForSource(nc, dto, topicBranch, topicBranch)...)
	}
	if t.Year > 0 && allow("major_cycle") {
		lines = append(lines, s.transformLinesForGroup(dto, canon.LayerMajorCycle, view.Cycles.Major.Stem, view.Cycles.Major.Palace, ansao.MajorCycleTuHoa(view.Cycles.Major.Stem), topicBranch)...)
	}
	if t.Year > 0 && allow("annual") {
		yearStem, yearBranch := calendar.YearStemBranch(t.Year)
		lines = append(lines, s.transformLinesForGroup(dto, canon.LayerAnnual, yearStem, yearBranch, ansao.AnnualTuHoa(t.Year), topicBranch)...)
	}

	summary := TransformSummaryDTO{
		IncomingToTopic:     []TransformLineDTO{},
		OutgoingFromTopic:   []TransformLineDTO{},
		HitsTopicViewingSet: []TransformLineDTO{},
		MajorBlockers:       []TransformLineDTO{},
		MajorSupporters:     []TransformLineDTO{},
	}
	for _, line := range lines {
		if line.RelationToTopic == "focus" {
			summary.IncomingToTopic = append(summary.IncomingToTopic, line)
		}
		if line.From.BranchID == topic.BranchID {
			summary.OutgoingFromTopic = append(summary.OutgoingFromTopic, line)
		}
		if line.RelationToTopic == "focus" || line.RelationToTopic == "triad" || line.RelationToTopic == "opposition" {
			summary.HitsTopicViewingSet = append(summary.HitsTopicViewingSet, line)
		}
		if line.TransformID == "ky" {
			summary.MajorBlockers = append(summary.MajorBlockers, line)
		} else {
			summary.MajorSupporters = append(summary.MajorSupporters, line)
		}
	}
	payload := TransformsPayload{
		ID:      dto.Center.BuildHash,
		Topic:   topic,
		Lines:   lines,
		Summary: summary,
	}
	if t.Year > 0 {
		payload.Time = map[string]any{"year": t.Year}
	}
	return jsonResult(payload)
}

func transformBundle(lines []TransformLineDTO, source string) TransformBundleDTO {
	status := "incomplete"
	if len(lines) == canon.TransformCount {
		status = "complete"
	}
	return TransformBundleDTO{
		Status:   status,
		Source:   source,
		Expected: canon.TransformCount,
		Returned: len(lines),
		Lines:    lines,
	}
}

func (s *Server) palaceStemTransformLinesForSource(nc *chart.NatalChart, dto board.DTO, sourceBranch canon.Branch, topicBranch canon.Branch) []TransformLineDTO {
	lines := make([]TransformLineDTO, 0, canon.TransformCount)
	for _, flight := range dto.PhiHoa {
		if canon.Branch(flight.FromBranchID) != sourceBranch {
			continue
		}
		line, ok := s.palaceStemTransformLine(nc, dto, flight, topicBranch)
		if ok {
			lines = append(lines, line)
		}
	}
	sort.SliceStable(lines, func(i, j int) bool {
		return transformOrder(lines[i].TransformID) < transformOrder(lines[j].TransformID)
	})
	return lines
}

func (s *Server) palaceStemTransformLinesIncoming(nc *chart.NatalChart, dto board.DTO, targetBranch canon.Branch) []TransformLineDTO {
	lines := make([]TransformLineDTO, 0, canon.BranchCount)
	for _, flight := range dto.PhiHoa {
		if canon.Branch(flight.ToBranchID) != targetBranch {
			continue
		}
		line, ok := s.palaceStemTransformLine(nc, dto, flight, targetBranch)
		if ok {
			lines = append(lines, line)
		}
	}
	sort.SliceStable(lines, func(i, j int) bool {
		if lines[i].From.BranchID == lines[j].From.BranchID {
			return transformOrder(lines[i].TransformID) < transformOrder(lines[j].TransformID)
		}
		return lines[i].From.BranchID < lines[j].From.BranchID
	})
	return lines
}

func (s *Server) palaceStemTransformLine(nc *chart.NatalChart, dto board.DTO, flight board.PhiHoaDTO, topicBranch canon.Branch) (TransformLineDTO, bool) {
	fromBranch := canon.Branch(flight.FromBranchID)
	toBranch := canon.Branch(flight.ToBranchID)
	if int(fromBranch) < 0 || int(fromBranch) >= len(dto.Cells) || int(toBranch) < 0 || int(toBranch) >= len(dto.Cells) {
		return TransformLineDTO{}, false
	}
	transform := canon.Transform(flight.TransformID)
	relation := relationToTopic(toBranch, topicBranch)
	strength := "weak"
	if relation == "focus" || relation == "triad" || relation == "opposition" {
		strength = "strong"
	} else if relation == "flanking" || relation == "harmony" {
		strength = "medium"
	}
	starRef := strconv.Itoa(int(flight.StarID))
	nodes := []string{}
	if star, _, ok := starDTOForID(dto, canon.StarID(flight.StarID)); ok {
		if star.ID != "" {
			starRef = star.ID
			nodes = append(nodes, star.ID)
		}
	}
	sourceStem := nc.Seats[fromBranch].Stem
	transformKey := transformID(transform)
	return TransformLineDTO{
		EvidenceID:      "transform.palace_stem." + branchID(fromBranch) + "." + stemID(sourceStem) + "." + starRef + "." + transformKey,
		SourceLayer:     "palace_stem",
		SourceStemID:    stemID(sourceStem),
		SourceStem:      lexicon.Vietnamese.Stem(sourceStem),
		TransformID:     transformKey,
		Transform:       flight.Transform,
		StarID:          starRef,
		Star:            flight.Star,
		From:            palaceRefFromCell(dto.Cells[fromBranch], fromBranch),
		To:              palaceRefFromCell(dto.Cells[toBranch], toBranch),
		RelationToTopic: relation,
		EffectClass:     transformEffectClass(transform),
		StrengthHint:    strength,
		Nodes:           nodes,
	}, true
}

func (s *Server) transformLinesForGroup(dto board.DTO, layer canon.SourceLayer, sourceStem canon.Stem, sourceBranch canon.Branch, transforms []chart.StarTransform, topicBranch canon.Branch) []TransformLineDTO {
	layerID := sourceLayerID(layer)
	from := palaceRefFromCell(dto.Cells[sourceBranch], sourceBranch)
	lines := make([]TransformLineDTO, 0, len(transforms))
	for _, starTransform := range transforms {
		star, targetBranch, ok := starDTOForID(dto, starTransform.Star)
		if !ok {
			continue
		}
		for transform := canon.TransformLoc; transform < canon.TransformCount; transform++ {
			if !starTransform.Bits.Has(layer, transform) {
				continue
			}
			relation := relationToTopic(targetBranch, topicBranch)
			strength := "weak"
			if relation == "focus" || relation == "triad" || relation == "opposition" {
				strength = "strong"
			} else if relation == "flanking" || relation == "harmony" {
				strength = "medium"
			}
			starID := star.ID
			if starID == "" {
				starID = strconv.Itoa(int(starTransform.Star))
			}
			starName := star.Name
			if starName == "" {
				starName = lexicon.Vietnamese.Star(s.conv.Registry, starTransform.Star)
			}
			line := TransformLineDTO{
				EvidenceID:      "transform." + layerID + "." + stemID(sourceStem) + "." + starID + "." + transformID(transform),
				SourceLayer:     layerID,
				SourceStemID:    stemID(sourceStem),
				SourceStem:      lexicon.Vietnamese.Stem(sourceStem),
				TransformID:     transformID(transform),
				Transform:       lexicon.Vietnamese.Transform(transform),
				StarID:          starID,
				Star:            starName,
				From:            from,
				To:              palaceRefFromCell(dto.Cells[targetBranch], targetBranch),
				RelationToTopic: relation,
				EffectClass:     transformEffectClass(transform),
				StrengthHint:    strength,
				Nodes:           []string{star.ID},
			}
			lines = append(lines, line)
		}
	}
	return lines
}
