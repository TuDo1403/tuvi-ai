package tools

import (
	"fmt"
	"strings"
	"tuvi/internal/board"
	"tuvi/internal/core/calendar"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/project"
)

func (s *Server) callOverviewGet(args map[string]any) (CallResult, error) {
	nc, dto, _, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	roleIndex := make(map[string]PalaceRefDTO, canon.RoleCount)
	evidence := make([]EvidenceDTO, 0, canon.RoleCount)
	for i := 0; i < canon.RoleCount; i++ {
		role := canon.PalaceRole(i)
		ref := palaceRefForRole(nc, dto, role)
		roleIndex[ref.RoleID] = ref
		evidence = append(evidence, EvidenceDTO{
			EvidenceID: "overview." + ref.RoleID,
			Layer:      "natal",
			RoleID:     ref.RoleID,
			BranchID:   ref.BranchID,
			Kind:       "palace",
		})
	}

	var bodySeat PalaceRefDTO
	for i, cell := range dto.Cells {
		if cell.IsBodySeat {
			bodySeat = palaceRefFromCell(cell, canon.Branch(i))
			break
		}
	}

	globalFlags := OverviewGlobalFlagsDTO{
		TuanTriet:             make([]PalaceRefDTO, 0),
		MajorStarDistribution: make([]PalaceCountDTO, 0),
		BeneficConcentration:  make([]PalaceCountDTO, 0),
		MaleficConcentration:  make([]PalaceCountDTO, 0),
		TransformDistribution: make([]PalaceCountDTO, 0),
		EmptyMajorStarPalaces: make([]PalaceRefDTO, 0),
		NotableMarkers:        make([]string, 0),
	}
	for i, cell := range dto.Cells {
		branch := canon.Branch(i)
		ref := palaceRefFromCell(cell, branch)
		majorCount := 0
		beneficCount := 0
		maleficCount := 0
		transformCount := 0
		for _, star := range cell.Stars {
			switch star.Class {
			case "major":
				majorCount++
			case "benefic":
				beneficCount++
			case "malefic":
				maleficCount++
			}
			if len(star.Transforms) > 0 {
				transformCount += len(star.Transforms)
			}
		}
		globalFlags.MajorStarDistribution = append(globalFlags.MajorStarDistribution, PalaceCountDTO{PalaceRefDTO: ref, Count: majorCount})
		if majorCount == 0 {
			globalFlags.EmptyMajorStarPalaces = append(globalFlags.EmptyMajorStarPalaces, ref)
		}
		if beneficCount > 0 {
			globalFlags.BeneficConcentration = append(globalFlags.BeneficConcentration, PalaceCountDTO{PalaceRefDTO: ref, Count: beneficCount})
		}
		if maleficCount > 0 {
			globalFlags.MaleficConcentration = append(globalFlags.MaleficConcentration, PalaceCountDTO{PalaceRefDTO: ref, Count: maleficCount})
		}
		if transformCount > 0 {
			globalFlags.TransformDistribution = append(globalFlags.TransformDistribution, PalaceCountDTO{PalaceRefDTO: ref, Count: transformCount})
		}
		for _, marker := range cell.Markers {
			if marker.Kind == "tuan" || marker.Kind == "triet" || marker.Kind == "Tuần" || marker.Kind == "Triệt" {
				globalFlags.TuanTriet = append(globalFlags.TuanTriet, ref)
			}
			globalFlags.NotableMarkers = append(globalFlags.NotableMarkers, ref.RoleID+":"+marker.Kind)
		}
	}

	center := dto.Center
	payload := OverviewPayload{
		ID:            center.BuildHash,
		Convention:    center.Convention,
		EngineVersion: "m4",
		Center: OverviewCenterDTO{
			BuildHash:      center.BuildHash,
			SubjectSummary: fmt.Sprintf("%s lunar %02d/%02d/%04d hour %s", center.Gender, center.LunarDay, center.LunarMonth, nc.Subject.Year, center.HourBranch),
			AmDuong:        center.Polarity,
			Cuc:            center.Bureau,
			YearCanChi:     strings.TrimSpace(center.YearStem + " " + center.YearBranch),
		},
		BodySeat:  bodySeat,
		RoleIndex: roleIndex,
		CoreSets: OverviewCoreSetsDTO{
			MenhTaiQuanDi: map[string]PalaceRefDTO{
				"self":   roleIndex["self"],
				"wealth": roleIndex["wealth"],
				"career": roleIndex["career"],
				"travel": roleIndex["travel"],
			},
			Than:    bodySeat,
			Fortune: roleIndex["fortune"],
		},
		GlobalFlags: globalFlags,
		Evidence:    evidence,
	}
	return jsonResult(payload)
}

func (s *Server) callPalaceContextGet(args map[string]any) (CallResult, error) {
	nc, dto, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	var view project.ChartView
	hasTime := false
	if t, err := timeCoordFromArgs(parsed, false); err != nil {
		return errorResult(err), nil
	} else if t.Year > 0 {
		hasTime = true
		view, err = project.Project(nc, t, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
		dto, err = board.BuildChartView(view, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
	} else {
		view, err = project.NatalView(nc, s.conv)
		if err != nil {
			return errorResult(err), nil
		}
	}
	branch, err := branchFromArgs(nc, parsed)
	if err != nil {
		return errorResult(err), nil
	}
	focusCell := dto.Cells[branch]
	selector := palaceRefFromCell(focusCell, branch)
	set := chart.ViewingSet(branch)
	members := viewingSetMembers(dto, set)
	left, right := chart.Flanking(branch)
	harmony := chart.Harmony(branch)
	evidence := []EvidenceDTO{
		{EvidenceID: "palace_context.focus", Layer: "natal", RoleID: selector.RoleID, BranchID: selector.BranchID, Kind: "palace"},
	}
	for _, member := range members {
		evidence = append(evidence, EvidenceDTO{
			EvidenceID: "palace_context.viewing_set." + member.Relation,
			Layer:      "natal",
			RoleID:     member.RoleID,
			BranchID:   member.BranchID,
			Kind:       "palace",
		})
	}
	outgoing := s.palaceStemTransformLinesForSource(nc, dto, branch, branch)
	incoming := s.palaceStemTransformLinesIncoming(nc, dto, branch)
	patternLayer := "natal"
	if hasTime {
		patternLayer = "natal_and_time"
	}
	patterns := s.patternMatchesForBranch(dto, view, branch, selector.RoleID, patternLayer, 20)
	payload := PalaceContextPayload{
		ID:       dto.Center.BuildHash,
		Selector: selector,
		Focus: PalaceFocusDTO{
			Cell:       focusCell,
			Placements: focusCell.Stars,
			Markers:    focusCell.Markers,
		},
		ViewingSet: ViewingSetContextDTO{Members: members},
		Flanking: []ViewingMemberDTO{
			viewingMemberFromCell("left_flank", dto.Cells[left], left),
			viewingMemberFromCell("right_flank", dto.Cells[right], right),
		},
		Harmony: viewingMemberFromCell("harmony", dto.Cells[harmony], harmony),
		Transforms: map[string][]TransformLineDTO{
			"incoming": incoming,
			"outgoing": outgoing,
		},
		PalaceStemTransforms: transformBundle(outgoing, "board.phi_hoa"),
		Patterns:             patternMatchesToAny(patterns),
		Evidence:             evidence,
	}
	return jsonResult(payload)
}

func (s *Server) callTimeLayersGet(args map[string]any) (CallResult, error) {
	nc, _, parsed, err := s.buildBoardWithArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	t, err := timeCoordFromArgs(parsed, true)
	if err != nil {
		return errorResult(err), nil
	}
	view, err := project.Project(nc, t, s.conv)
	if err != nil {
		return errorResult(err), nil
	}
	dto, err := board.BuildView(nc, t, s.conv)
	if err != nil {
		return errorResult(err), nil
	}
	yearStem, yearBranch := calendar.YearStemBranch(t.Year)
	age := t.Year - nc.Subject.Year + 1
	annual := cyclePalaceDTO("luu_nien", dto, view.Cycles.Annual)
	thaiTue := cyclePalaceDTO("thai_tue", dto, project.CycleOverlay{Layer: canon.LayerAnnual, Palace: yearBranch, Stem: nc.Seats[yearBranch].Stem, Branch: yearBranch})
	flowing := make([]map[string]any, 0)
	for _, cell := range dto.Cells {
		for _, star := range cell.Stars {
			if star.Prefix == "" {
				continue
			}
			flowing = append(flowing, map[string]any{
				"star_id":   star.ID,
				"star":      star.Name,
				"prefix":    star.Prefix,
				"role_id":   roleID(canon.PalaceRole(cell.RoleID)),
				"branch_id": branchID(canon.Branch(cell.BranchID)),
			})
		}
	}
	var monthly *CyclePalaceDTO
	var daily *CyclePalaceDTO
	var hourly *CyclePalaceDTO
	hourlyStatus := "unsupported"
	evidence := []EvidenceDTO{
		{EvidenceID: "time.major_cycle", Layer: "major_cycle", RoleID: roleID(canon.PalaceRole(dto.Cells[view.Cycles.Major.Palace].RoleID)), BranchID: branchID(view.Cycles.Major.Palace), Kind: "cycle"},
		{EvidenceID: "time.annual", Layer: "annual", RoleID: annual.RoleID, BranchID: annual.BranchID, Kind: "cycle"},
		{EvidenceID: "time.minor", Layer: "minor", RoleID: roleID(canon.PalaceRole(dto.Cells[view.Cycles.Minor.Palace].RoleID)), BranchID: branchID(view.Cycles.Minor.Palace), Kind: "cycle"},
	}
	if t.Month != 0 {
		monthlyValue := cyclePalaceDTO("nguyet_han", dto, view.Cycles.Monthly)
		monthly = &monthlyValue
		evidence = append(evidence, EvidenceDTO{EvidenceID: "time.monthly", Layer: "monthly", RoleID: monthlyValue.RoleID, BranchID: monthlyValue.BranchID, Kind: "cycle"})
	}
	if t.Day != 0 {
		dailyValue := cyclePalaceDTO("nhat_han", dto, view.Cycles.Daily)
		daily = &dailyValue
		evidence = append(evidence, EvidenceDTO{EvidenceID: "time.daily", Layer: "daily", RoleID: dailyValue.RoleID, BranchID: dailyValue.BranchID, Kind: "cycle"})
	}
	if t.Hour != 0 {
		hourlyStatus = "unsupported: hourly projection layer is not implemented by the chart engine"
	}
	payload := TimeLayersPayload{
		ID: dto.Center.BuildHash,
		Time: TimeInfoDTO{
			Year:         t.Year,
			Month:        int(t.Month),
			Day:          int(t.Day),
			Hour:         int(t.Hour),
			Age:          age,
			Calendar:     "engine_coord",
			HourlyStatus: hourlyStatus,
			LunarYear: LunarYearDTO{
				Stem:     lexicon.Vietnamese.Stem(yearStem),
				Branch:   lexicon.Vietnamese.Branch(yearBranch),
				StemID:   stemID(yearStem),
				BranchID: branchID(yearBranch),
			},
		},
		MajorCycle: cyclePalaceDTO("dai_van", dto, view.Cycles.Major),
		Annual: AnnualLayerDTO{
			Kind:                "luu_nien",
			YearMenh:            annual,
			ThaiTue:             thaiTue,
			FlowingStarsSummary: flowing,
		},
		Minor:    cyclePalaceDTO("tieu_han", dto, view.Cycles.Minor),
		Monthly:  monthly,
		Daily:    daily,
		Hourly:   hourly,
		Evidence: evidence,
	}
	return jsonResult(payload)
}
