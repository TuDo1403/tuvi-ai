package vocab

import "tuvi/internal/core/canon"

var Roles = NewRegistry([]Term[canon.PalaceRole]{
	{Value: canon.RoleSelf, ID: "self", Labels: map[string]string{"vi": "Mệnh"}, Aliases: []string{"menh"}},
	{Value: canon.RoleSiblings, ID: "siblings", Labels: map[string]string{"vi": "Huynh Đệ"}, Aliases: []string{"huynhde"}},
	{Value: canon.RoleSpouse, ID: "spouse", Labels: map[string]string{"vi": "Phu Thê"}, Aliases: []string{"phuthe"}},
	{Value: canon.RoleChildren, ID: "children", Labels: map[string]string{"vi": "Tử Tức"}, Aliases: []string{"tutuc"}},
	{Value: canon.RoleWealth, ID: "wealth", Labels: map[string]string{"vi": "Tài Bạch"}, Aliases: []string{"taibach"}},
	{Value: canon.RoleHealth, ID: "health", Labels: map[string]string{"vi": "Tật Ách"}, Aliases: []string{"tatach"}},
	{Value: canon.RoleTravel, ID: "travel", Labels: map[string]string{"vi": "Thiên Di"}, Aliases: []string{"thiendi"}},
	{Value: canon.RoleFriends, ID: "friends", Labels: map[string]string{"vi": "Nô Bộc"}, Aliases: []string{"noboc"}},
	{Value: canon.RoleCareer, ID: "career", Labels: map[string]string{"vi": "Quan Lộc"}, Aliases: []string{"quanloc"}},
	{Value: canon.RoleProperty, ID: "property", Labels: map[string]string{"vi": "Điền Trạch"}, Aliases: []string{"dientrach"}},
	{Value: canon.RoleFortune, ID: "fortune", Labels: map[string]string{"vi": "Phúc Đức"}, Aliases: []string{"phucduc"}},
	{Value: canon.RoleParents, ID: "parents", Labels: map[string]string{"vi": "Phụ Mẫu"}, Aliases: []string{"phumau"}},
})

var Branches = NewRegistry([]Term[canon.Branch]{
	{Value: canon.BranchTy, ID: "ty", Labels: map[string]string{"vi": "Tý"}},
	{Value: canon.BranchSuu, ID: "suu", Labels: map[string]string{"vi": "Sửu"}},
	{Value: canon.BranchDan, ID: "dan", Labels: map[string]string{"vi": "Dần"}},
	{Value: canon.BranchMao, ID: "mao", Labels: map[string]string{"vi": "Mão"}},
	{Value: canon.BranchThin, ID: "thin", Labels: map[string]string{"vi": "Thìn"}},
	{Value: canon.BranchTi, ID: "ti", Labels: map[string]string{"vi": "Tỵ"}},
	{Value: canon.BranchNgo, ID: "ngo", Labels: map[string]string{"vi": "Ngọ"}},
	{Value: canon.BranchMui, ID: "mui", Labels: map[string]string{"vi": "Mùi"}},
	{Value: canon.BranchThan, ID: "than", Labels: map[string]string{"vi": "Thân"}},
	{Value: canon.BranchDau, ID: "dau", Labels: map[string]string{"vi": "Dậu"}},
	{Value: canon.BranchTuat, ID: "tuat", Labels: map[string]string{"vi": "Tuất"}},
	{Value: canon.BranchHoi, ID: "hoi", Labels: map[string]string{"vi": "Hợi"}},
})

var Stems = NewRegistry([]Term[canon.Stem]{
	{Value: canon.StemGiap, ID: "giap", Labels: map[string]string{"vi": "Giáp"}},
	{Value: canon.StemAt, ID: "at", Labels: map[string]string{"vi": "Ất"}},
	{Value: canon.StemBinh, ID: "binh", Labels: map[string]string{"vi": "Bính"}},
	{Value: canon.StemDinh, ID: "dinh", Labels: map[string]string{"vi": "Đinh"}},
	{Value: canon.StemMau, ID: "mau", Labels: map[string]string{"vi": "Mậu"}},
	{Value: canon.StemKy, ID: "ky", Labels: map[string]string{"vi": "Kỷ"}},
	{Value: canon.StemCanh, ID: "canh", Labels: map[string]string{"vi": "Canh"}},
	{Value: canon.StemTan, ID: "tan", Labels: map[string]string{"vi": "Tân"}},
	{Value: canon.StemNham, ID: "nham", Labels: map[string]string{"vi": "Nhâm"}},
	{Value: canon.StemQuy, ID: "quy", Labels: map[string]string{"vi": "Quý"}},
})

var SourceLayers = NewRegistry([]Term[canon.SourceLayer]{
	{Value: canon.LayerNatal, ID: "natal"},
	{Value: canon.LayerMajorCycle, ID: "major_cycle"},
	{Value: canon.LayerAnnual, ID: "annual"},
	{Value: canon.LayerMonthly, ID: "monthly"},
	{Value: canon.LayerDaily, ID: "daily"},
	{Value: canon.LayerHourly, ID: "hourly"},
	{Value: canon.LayerMinorCycle, ID: "minor_cycle"},
})

var Transforms = NewRegistry([]Term[canon.Transform]{
	{Value: canon.TransformLoc, ID: "loc", Labels: map[string]string{"vi": "Hóa Lộc"}, Aliases: []string{"hoa loc"}},
	{Value: canon.TransformQuyen, ID: "quyen", Labels: map[string]string{"vi": "Hóa Quyền"}, Aliases: []string{"hoa quyen"}},
	{Value: canon.TransformKhoa, ID: "khoa", Labels: map[string]string{"vi": "Hóa Khoa"}, Aliases: []string{"hoa khoa"}},
	{Value: canon.TransformKy, ID: "ky", Labels: map[string]string{"vi": "Hóa Kỵ"}, Aliases: []string{"hoa ky"}},
})

var Calendars = NewStringRegistry("solar", "lunar")
var TimeModes = NewStringRegistry("current", "solar", "lunar", "engine_coord", "relative")
var CalendarInputModes = NewStringRegistry("solar", "lunar", "engine_coord")
var TimelineModes = NewStringRegistry("age", "year", "relative", "lifetime")
var TimelineDirections = NewStringRegistry("future", "past")
var TimelineGrains = NewStringRegistry("major_cycle", "year", "month", "day", "hour")
var PatternScopes = NewStringRegistry("natal", "time", "natal_and_time")
var TransformSources = NewStringRegistry("all", "natal", "major_cycle", "annual", "palace_stem")
var ReadingTopics = NewRegistry([]Term[string]{
	{Value: "general", ID: "general", Aliases: []string{"self"}},
	{Value: "personality", ID: "personality"},
	{Value: "career", ID: "career"},
	{Value: "wealth", ID: "wealth"},
	{Value: "relationship", ID: "relationship"},
	{Value: "family", ID: "family"},
	{Value: "health", ID: "health"},
	{Value: "children", ID: "children"},
	{Value: "property", ID: "property"},
	{Value: "friends", ID: "friends"},
	{Value: "travel", ID: "travel"},
	{Value: "education", ID: "education"},
	{Value: "timing", ID: "timing"},
	{Value: "custom", ID: "custom"},
})
var ReadingModes = NewStringRegistry("full_chart_reading", "palace_reading", "topic_reading", "timed_reading", "reverse_timing_search", "pattern_reading", "phi_hoa_reading", "knowledge_question", "follow_up", "challenge_or_correction")
var MethodProfiles = NewStringRegistry("tam_hop_80_phi_tinh_20")
var AnalysisStatuses = NewStringRegistry("draft", "final")

func NewStringRegistry(ids ...string) Registry[string] {
	terms := make([]Term[string], 0, len(ids))
	for _, id := range ids {
		terms = append(terms, Term[string]{Value: id, ID: id})
	}
	return NewRegistry(terms)
}

func RoleForTopic(topic string) (canon.PalaceRole, bool) {
	topicID, ok := ReadingTopics.Parse(topic)
	if !ok {
		return 0, false
	}
	switch topicID {
	case "personality", "general":
		return canon.RoleSelf, true
	case "career", "education":
		return canon.RoleCareer, true
	case "wealth":
		return canon.RoleWealth, true
	case "relationship":
		return canon.RoleSpouse, true
	case "family":
		return canon.RoleParents, true
	case "health":
		return canon.RoleHealth, true
	case "children":
		return canon.RoleChildren, true
	case "property":
		return canon.RoleProperty, true
	case "friends":
		return canon.RoleFriends, true
	case "travel":
		return canon.RoleTravel, true
	case "timing":
		return canon.RoleSelf, true
	default:
		return 0, false
	}
}
