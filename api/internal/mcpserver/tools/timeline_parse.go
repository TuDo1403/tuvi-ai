package tools

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/timeline"
)

func decodeTimelineSearchArgs(args map[string]any) (timelineSearchArgs, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return timelineSearchArgs{}, err
	}
	var parsed timelineSearchArgs
	if err := json.Unmarshal(data, &parsed); err != nil {
		return timelineSearchArgs{}, err
	}
	return parsed, nil
}

func timelineSearchRequest(nc *chart.NatalChart, args timelineSearchArgs, conv convention.Convention) (timeline.SearchRequest, error) {
	topicRole, err := timelineTopicRole(nc, args.Topic)
	if err != nil {
		return timeline.SearchRequest{}, err
	}
	query, err := timelineQuery(args.Query)
	if err != nil {
		return timeline.SearchRequest{}, err
	}
	return timeline.SearchRequest{
		Chart:      nc,
		Convention: conv,
		Range: timeline.Range{
			Mode:       timeline.RangeMode(args.Range.Mode),
			FromAge:    args.Range.FromAge,
			ToAge:      args.Range.ToAge,
			FromYear:   args.Range.FromYear,
			ToYear:     args.Range.ToYear,
			FromMonth:  args.Range.FromMonth,
			ToMonth:    args.Range.ToMonth,
			FromDay:    args.Range.FromDay,
			ToDay:      args.Range.ToDay,
			FromHour:   args.Range.FromHour,
			ToHour:     args.Range.ToHour,
			AnchorYear: args.Range.AnchorYear,
			Direction:  args.Range.Direction,
			Years:      args.Range.Years,
		},
		Grain: timeline.Grain(args.Grain),
		Topic: timeline.Topic{Role: topicRole},
		Query: query,
		Return: timeline.ReturnOptions{
			Limit:           args.Return.Limit,
			IncludeEvidence: args.Return.IncludeEvidence,
			IncludeScores:   args.Return.IncludeScores,
			GroupBy:         args.Return.GroupBy,
		},
	}, nil
}

func timelineTopicRole(nc *chart.NatalChart, raw json.RawMessage) (canon.PalaceRole, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return canon.RoleSelf, nil
	}
	if value := strings.TrimSpace(rawTopicString(raw)); value != "" {
		return parseRole(value)
	}
	var topic struct {
		Role   string `json:"role"`
		Branch string `json:"branch"`
	}
	if err := json.Unmarshal(raw, &topic); err != nil {
		return 0, err
	}
	if strings.TrimSpace(topic.Role) != "" {
		return parseRole(topic.Role)
	}
	if strings.TrimSpace(topic.Branch) != "" {
		branch, err := parseBranch(topic.Branch)
		if err != nil {
			return 0, err
		}
		return nc.Seats[branch].Role, nil
	}
	return canon.RoleSelf, nil
}

func rawTopicString(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		return value
	}
	var topic struct {
		Role string `json:"role"`
	}
	if err := json.Unmarshal(raw, &topic); err == nil {
		return topic.Role
	}
	return ""
}

func rawQueryString(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		return value
	}
	return ""
}

func timelineQuery(args timelineQueryArgs) (timeline.Query, error) {
	must, err := timelineCriteria(args.Must)
	if err != nil {
		return timeline.Query{}, err
	}
	should, err := timelineCriteria(args.Should)
	if err != nil {
		return timeline.Query{}, err
	}
	mustNot, err := timelineCriteria(args.MustNot)
	if err != nil {
		return timeline.Query{}, err
	}
	return timeline.Query{
		Must:               must,
		Should:             should,
		MustNot:            mustNot,
		MinimumShouldMatch: args.MinimumShouldMatch,
	}, nil
}

func timelineCriteria(args []timelineCriterionArgs) ([]timeline.Criterion, error) {
	out := make([]timeline.Criterion, 0, len(args))
	for _, arg := range args {
		criterion, err := timelineCriterion(arg)
		if err != nil {
			return nil, err
		}
		out = append(out, criterion)
	}
	return out, nil
}

func timelineCriterion(arg timelineCriterionArgs) (timeline.Criterion, error) {
	criterion := timeline.Criterion{
		ID:          strings.TrimSpace(arg.ID),
		Kind:        timeline.CriterionKind(strings.TrimSpace(arg.Kind)),
		Weight:      arg.Weight,
		Cycle:       timeline.Cycle(strings.TrimSpace(arg.Cycle)),
		Mode:        timeline.ComboMode(strings.TrimSpace(arg.Mode)),
		By:          arg.By,
		MinStrength: strings.TrimSpace(arg.MinStrength),
		MinCount:    arg.MinCount,
	}
	if criterion.Kind == "" {
		return timeline.Criterion{}, fmt.Errorf("timeline: criterion kind is required")
	}
	if arg.Layer != "" {
		layer, err := parseTimelineLayer(arg.Layer)
		if err != nil {
			return timeline.Criterion{}, err
		}
		criterion.Layer = layer
		criterion.LayerSet = true
	}
	if arg.SourceLayer != "" {
		layer, err := parseTimelineLayer(arg.SourceLayer)
		if err != nil {
			return timeline.Criterion{}, err
		}
		criterion.SourceLayer = layer
		criterion.SourceLayerSet = true
	}
	if arg.TransformID != "" {
		transform, err := parseTimelineTransform(arg.TransformID)
		if err != nil {
			return timeline.Criterion{}, err
		}
		criterion.Transform = transform
		criterion.TransformSet = true
	}
	if arg.StarID != "" {
		star, err := parseTimelineStar(arg.StarID)
		if err != nil {
			return timeline.Criterion{}, err
		}
		criterion.Star = star
		criterion.StarSet = true
	}
	if len(arg.Stars) > 0 {
		criterion.Stars = make([]canon.StarID, 0, len(arg.Stars))
		for _, value := range arg.Stars {
			star, err := parseTimelineStar(value)
			if err != nil {
				return timeline.Criterion{}, err
			}
			criterion.Stars = append(criterion.Stars, star)
		}
	}
	if arg.Class != "" {
		class, err := parseTimelineStarClass(arg.Class)
		if err != nil {
			return timeline.Criterion{}, err
		}
		criterion.StarClass = class
		criterion.StarClassSet = true
	}
	var err error
	if criterion.Where, err = timelineSelector(arg.Where); err != nil {
		return timeline.Criterion{}, err
	}
	if criterion.From, err = timelineSelector(arg.From); err != nil {
		return timeline.Criterion{}, err
	}
	if criterion.To, err = timelineSelector(arg.To); err != nil {
		return timeline.Criterion{}, err
	}
	if criterion.Target, err = timelineSelector(arg.Target); err != nil {
		return timeline.Criterion{}, err
	}
	return criterion, nil
}

func timelineSelector(arg timelineSelectorArgs) (timeline.Selector, error) {
	roleValue := strings.TrimSpace(arg.Scope.Role)
	if roleValue == "" {
		roleValue = strings.TrimSpace(arg.Role)
	}
	branchValue := strings.TrimSpace(arg.Scope.Branch)
	if branchValue == "" {
		branchValue = strings.TrimSpace(arg.Branch)
	}
	selector := timeline.Selector{Relations: make([]timeline.Relation, 0, len(arg.Relations))}
	if roleValue != "" {
		role, err := parseRole(roleValue)
		if err != nil {
			return timeline.Selector{}, err
		}
		selector.Role = role
		selector.RoleSet = true
	}
	if branchValue != "" {
		branch, err := parseBranch(branchValue)
		if err != nil {
			return timeline.Selector{}, err
		}
		selector.Branch = branch
		selector.BranchSet = true
	}
	for _, value := range arg.Relations {
		relation, err := parseTimelineRelation(value)
		if err != nil {
			return timeline.Selector{}, err
		}
		selector.Relations = append(selector.Relations, relation)
	}
	return selector, nil
}

func parseTimelineLayer(value string) (canon.SourceLayer, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "natal":
		return canon.LayerNatal, nil
	case "major_cycle":
		return canon.LayerMajorCycle, nil
	case "annual":
		return canon.LayerAnnual, nil
	case "monthly":
		return canon.LayerMonthly, nil
	case "daily":
		return canon.LayerDaily, nil
	case "hourly":
		return canon.LayerHourly, nil
	case "minor_cycle":
		return canon.LayerMinorCycle, nil
	default:
		return 0, fmt.Errorf("timeline: unsupported source layer %q", value)
	}
}

func parseTimelineTransform(value string) (canon.Transform, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "loc", "hoa_loc", "hóa lộc":
		return canon.TransformLoc, nil
	case "quyen", "hoa_quyen", "hóa quyền":
		return canon.TransformQuyen, nil
	case "khoa", "hoa_khoa", "hóa khoa":
		return canon.TransformKhoa, nil
	case "ky", "hoa_ky", "hóa kỵ":
		return canon.TransformKy, nil
	default:
		return 0, fmt.Errorf("timeline: unknown transform_id %q", value)
	}
}

func parseTimelineRelation(value string) (timeline.Relation, error) {
	switch relation := timeline.Relation(strings.ToLower(strings.TrimSpace(value))); relation {
	case timeline.RelationFocus,
		timeline.RelationTriadForward,
		timeline.RelationTriadBackward,
		timeline.RelationTriad,
		timeline.RelationOpposition,
		timeline.RelationViewingSet,
		timeline.RelationLeftFlank,
		timeline.RelationRightFlank,
		timeline.RelationFlanking,
		timeline.RelationHarmony,
		timeline.RelationSameBranch,
		timeline.RelationSameRole,
		timeline.RelationAny:
		return relation, nil
	default:
		return "", fmt.Errorf("timeline: unknown relation %q", value)
	}
}

func parseTimelineStarClass(value string) (canon.StarKind, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "major":
		return canon.StarMajor, nil
	case "assist", "support":
		return canon.StarAssist, nil
	case "benefic":
		return canon.StarBenefic, nil
	case "malefic":
		return canon.StarMalefic, nil
	case "misc":
		return canon.StarMisc, nil
	default:
		return 0, fmt.Errorf("timeline: unknown star class %q", value)
	}
}

func parseTimelineStar(value string) (canon.StarID, error) {
	key := strings.ToLower(strings.TrimSpace(value))
	key = strings.TrimPrefix(key, "star:")
	if id, err := strconv.Atoi(key); err == nil {
		return canon.StarID(id), nil
	}
	if star, ok := timelineStarIDs()[key]; ok {
		return star, nil
	}
	return 0, fmt.Errorf("timeline: unknown star_id %q", value)
}

func timelineStarIDs() map[string]canon.StarID {
	return map[string]canon.StarID{
		"tu_vi":       canon.StarTuVi,
		"tuvi":        canon.StarTuVi,
		"thien_co":    canon.StarThienCo,
		"thai_duong":  canon.StarThaiDuong,
		"vu_khuc":     canon.StarVuKhuc,
		"thien_dong":  canon.StarThienDong,
		"liem_trinh":  canon.StarLiemTrinh,
		"thien_phu":   canon.StarThienPhu,
		"thai_am":     canon.StarThaiAm,
		"tham_lang":   canon.StarThamLang,
		"cu_mon":      canon.StarCuMon,
		"thien_tuong": canon.StarThienTuong,
		"thien_luong": canon.StarThienLuong,
		"that_sat":    canon.StarThatSat,
		"pha_quan":    canon.StarPhaQuan,
		"loc_ton":     canon.StarLocTon,
		"thai_tue":    canon.StarThaiTue,
		"tang_mon":    canon.StarTangMon,
		"bach_ho":     canon.StarBachHo,
		"kinh_duong":  canon.StarKinhDuong,
		"da_la":       canon.StarDaLa,
		"dia_khong":   canon.StarDiaKhong,
		"dia_kiep":    canon.StarDiaKiep,
		"hoa_tinh":    canon.StarHoaTinh,
		"linh_tinh":   canon.StarLinhTinh,
	}
}

func starIDString(star canon.StarID) string {
	switch star {
	case canon.StarTuVi:
		return "tu_vi"
	case canon.StarThienCo:
		return "thien_co"
	case canon.StarThaiDuong:
		return "thai_duong"
	case canon.StarVuKhuc:
		return "vu_khuc"
	case canon.StarThienDong:
		return "thien_dong"
	case canon.StarLiemTrinh:
		return "liem_trinh"
	case canon.StarThienPhu:
		return "thien_phu"
	case canon.StarThaiAm:
		return "thai_am"
	case canon.StarThamLang:
		return "tham_lang"
	case canon.StarCuMon:
		return "cu_mon"
	case canon.StarThienTuong:
		return "thien_tuong"
	case canon.StarThienLuong:
		return "thien_luong"
	case canon.StarThatSat:
		return "that_sat"
	case canon.StarPhaQuan:
		return "pha_quan"
	case canon.StarLocTon:
		return "loc_ton"
	case canon.StarThaiTue:
		return "thai_tue"
	case canon.StarTangMon:
		return "tang_mon"
	case canon.StarBachHo:
		return "bach_ho"
	case canon.StarKinhDuong:
		return "kinh_duong"
	case canon.StarDaLa:
		return "da_la"
	case canon.StarDiaKhong:
		return "dia_khong"
	case canon.StarDiaKiep:
		return "dia_kiep"
	case canon.StarHoaTinh:
		return "hoa_tinh"
	case canon.StarLinhTinh:
		return "linh_tinh"
	default:
		return fmt.Sprintf("star:%d", star)
	}
}

func starClassID(kind canon.StarKind) string {
	switch kind {
	case canon.StarMajor:
		return "major"
	case canon.StarAssist:
		return "assist"
	case canon.StarBenefic:
		return "benefic"
	case canon.StarMalefic:
		return "malefic"
	case canon.StarMisc:
		return "misc"
	default:
		return "unknown"
	}
}
