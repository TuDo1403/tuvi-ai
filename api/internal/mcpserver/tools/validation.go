package tools

import "strings"

func (s *Server) callAnalysisValidate(args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	evidence := map[string]bool{}
	for _, ref := range parsed.EvidenceRefs {
		evidence[strings.TrimSpace(ref)] = true
	}
	missing := []string{}
	for _, check := range parsed.RequiredChecks {
		check = strings.TrimSpace(check)
		if check == "" {
			continue
		}
		if !evidence[check] {
			missing = append(missing, check)
		}
	}
	draft := strings.TrimSpace(parsed.Draft)
	lower := strings.ToLower(draft)
	normalizedDraft := normalizeSearch(draft)
	question := normalizeSearch(parsed.Question)
	topic := strings.ToLower(strings.TrimSpace(rawTopicString(parsed.Topic)))
	t, _ := timeCoordFromArgs(parsed, false)
	mode := strings.ToLower(strings.TrimSpace(parsed.Mode))
	if mode == "" {
		mode = classifyReadingRequest(topic, t, parsed.Question)
	}
	hasText := func(tokens ...string) bool {
		for _, token := range tokens {
			if strings.Contains(normalizedDraft, normalizeSearch(token)) {
				return true
			}
		}
		return false
	}
	hasEvidence := func(tokens ...string) bool {
		for _, token := range tokens {
			if evidence[strings.TrimSpace(token)] {
				return true
			}
		}
		return false
	}
	missingSections := []string{}
	addMissingSection := func(section string) {
		for _, got := range missingSections {
			if got == section {
				return
			}
		}
		missingSections = append(missingSections, section)
	}
	layerMixing := []ValidationIssueDTO{}
	if strings.Contains(lower, "natal") && (strings.Contains(lower, "lưu niên") || strings.Contains(lower, "luu nien") || strings.Contains(lower, "annual")) {
		layerMixing = append(layerMixing, ValidationIssueDTO{Text: draft, Problem: "Time-layer term described as natal."})
	}
	if hasText("nguyên cục lưu niên", "nguyen cuc luu nien", "nguyên cục lưu nguyệt", "nguyen cuc luu nguyet", "nguyên cục nhật hạn", "nguyen cuc nhat han") {
		layerMixing = append(layerMixing, ValidationIssueDTO{Text: draft, Problem: "Temporary timing layer is merged into the natal/core label."})
	}
	overclaims := []ValidationIssueDTO{}
	for _, token := range []string{"guarantee", "guarantees", "definitely", "certainly", "disaster", "fatal", "will happen", "chắc chắn", "chac chan", "nhất định", "nhat dinh", "đảm bảo", "dam bao", "100%", "tai họa", "tai hoa"} {
		if strings.Contains(lower, token) {
			overclaims = append(overclaims, ValidationIssueDTO{Text: draft, Problem: "Absolute or fatalistic wording."})
			break
		}
	}
	unsupported := []ValidationIssueDTO{}
	if len(parsed.EvidenceRefs) == 0 && draft != "" {
		unsupported = append(unsupported, ValidationIssueDTO{Claim: draft, Reason: "No evidence references were provided."})
	}
	for _, token := range []string{"tool", "mcp", "chart_id", "build_hash", "engine", "validation", "validate", "baseline", "bộ nhớ", "bo nho"} {
		if strings.Contains(lower, token) {
			unsupported = append(unsupported, ValidationIssueDTO{Claim: token, Reason: "Internal workflow or implementation detail leaked into draft."})
			break
		}
	}

	characterRequest := topic == "personality" || topic == "character" || topic == "health" || hasText("tính cách", "tinh cach", "nội tâm", "noi tam", "cảm xúc", "cam xuc")
	if mode == "full_chart_reading" || characterRequest {
		if !hasText("Mệnh", "Menh") {
			addMissingSection("root.menh")
		}
		if !hasText("Tật Ách", "Tat Ach") {
			addMissingSection("root.tat_ach")
		}
	}
	if mode == "full_chart_reading" {
		if !hasText("Thân", "Than") {
			addMissingSection("root.than")
		}
		if !hasText("Phúc Đức", "Phuc Duc") {
			addMissingSection("root.phuc")
		}
		if !hasText("Mệnh Tài Quan Di", "Menh Tai Quan Di", "Tài Quan Di", "Tai Quan Di") {
			addMissingSection("root.menh_tai_quan_di")
		}
		if !hasText("12 cung", "mười hai cung", "muoi hai cung") && !hasEvidence("palaces.12") {
			addMissingSection("palaces.12")
		}
		if !hasText("khuyến nghị", "khuyen nghi", "lời khuyên", "loi khuyen") {
			addMissingSection("recommendation")
		}
		if !hasText("Tràng Sinh", "Trang Sinh", "life_stage", "sinh-vượng-suy", "sinh vuong suy") && !hasEvidence("root.trang_sinh_circle") {
			addMissingSection("root.trang_sinh_circle")
		}
		if !hasText("vòng Thái Tuế", "vong Thai Tue", "Thái Tuế", "Thai Tue") && !hasEvidence("root.thai_tue_circle") {
			addMissingSection("root.thai_tue_circle")
		}
		if !hasText("palace-local pattern", "cách cục tại cung", "cach cuc tai cung", "pattern tại cung", "pattern tai cung") && !hasEvidence("palaces.each.pattern_effects") {
			addMissingSection("palaces.each.pattern_effects")
		}
		if !hasText("palace-local Phi Hóa", "palace-local Phi Hoa", "Phi Hóa tại cung", "Phi Hoa tai cung", "phi hóa tại cung", "phi hoa tai cung") && !hasEvidence("palaces.each.phi_hoa") {
			addMissingSection("palaces.each.phi_hoa")
		}
	}
	if mode == "palace_reading" || mode == "topic_reading" {
		if !hasText("Mệnh", "Menh") && !hasText("Tật Ách", "Tat Ach") && !hasText("Thân", "Than") && !hasText("Phúc Đức", "Phuc Duc") && !hasEvidence("root.person_model") {
			addMissingSection("root.person_model")
		}
		if !hasText("khuyến nghị", "khuyen nghi", "lời khuyên", "loi khuyen") {
			addMissingSection("recommendation")
		}
	}
	if mode == "palace_reading" {
		if !hasText("cung tọa thủ", "cung toa thu", "cung được hỏi", "cung duoc hoi") && !hasEvidence("topic.target_palace") {
			addMissingSection("topic.target_palace")
		}
		if !hasText("tam phương", "tam phuong") && !hasEvidence("topic.viewing_set") {
			addMissingSection("topic.viewing_set")
		}
		if !hasText("đối cung", "doi cung") && !hasEvidence("topic.opposition") {
			addMissingSection("topic.opposition")
		}
	}
	if mode == "topic_reading" {
		if !hasText("cung trọng tâm", "cung trong tam", "cung chính", "cung chinh", "primary", "phụ", "phu") && !hasEvidence("topic.mapping") {
			addMissingSection("topic.mapping")
		}
		if !hasText("tam phương", "tam phuong", "đối cung", "doi cung") && !hasEvidence("topic.relations") {
			addMissingSection("topic.relations")
		}
	}

	timeRequested := mode == "timed_reading" || t.Year > 0 || strings.Contains(question, "nam") || strings.Contains(question, "thang") || strings.Contains(question, "hom nay") || strings.Contains(question, "today") || strings.Contains(question, "now")
	if timeRequested {
		if !hasText("Đại vận", "Dai van") && !hasEvidence("time.major_cycle") {
			addMissingSection("time.major_cycle")
		}
		if !hasText("Lưu niên", "Luu nien") && !hasEvidence("time.annual") {
			addMissingSection("time.annual")
		}
		if !hasText("Tiểu hạn", "Tieu han") && !hasEvidence("time.minor") {
			addMissingSection("time.minor")
		}
	}
	monthRequested := t.Month > 0 || strings.Contains(question, "thang") || strings.Contains(question, "luu nguyet") || strings.Contains(question, "this month")
	if monthRequested && !hasText("Lưu Nguyệt", "Luu Nguyet") && !hasEvidence("time.monthly") {
		addMissingSection("time.monthly")
	}
	dayRequested := t.Day > 0 || strings.Contains(question, "ngay") || strings.Contains(question, "hom nay") || strings.Contains(question, "today")
	if dayRequested && !hasText("Nhật Hạn", "Nhat Han") && !hasEvidence("time.daily") {
		addMissingSection("time.daily")
	}
	hourRequested := t.Hour > 0 || strings.Contains(question, "gio") || strings.Contains(question, "hour") || strings.Contains(question, "now")
	if hourRequested && !hasText("lưu thời", "luu thoi", "thời hạn", "thoi han", "hourly", "không hỗ trợ", "khong ho tro", "unsupported") {
		addMissingSection("time.hourly")
	}
	if (strings.Contains(question, "hom nay") || strings.Contains(question, "today") || strings.Contains(question, "now") || strings.Contains(question, "current")) && !hasEvidence("calendar.resolve") && !hasText("âm lịch", "am lich", "dương lịch", "duong lich") {
		addMissingSection("time.calendar_resolution")
	}

	if mode == "pattern_reading" {
		if !hasText("định nghĩa", "dinh nghia", "nghĩa là", "nghia la") && !hasEvidence("pattern.definition") {
			addMissingSection("pattern.definition")
		}
		if !hasText("chứng cứ", "chung cu", "vì", "vi") && !hasEvidence("pattern.evidence") {
			addMissingSection("pattern.evidence")
		}
		if !hasText("tác động", "tac dong", "biểu hiện", "bieu hien") && !hasEvidence("pattern.effect") {
			addMissingSection("pattern.effect")
		}
		if !hasText("phá cách", "pha cach", "làm yếu", "lam yeu", "modifier", "điều chỉnh", "dieu chinh") && !hasEvidence("pattern.modifiers") {
			addMissingSection("pattern.modifiers")
		}
	}
	if mode == "phi_hoa_reading" {
		if !hasText("nguồn", "nguon", "hóa", "hoa", "nhập cung", "nhap cung", "cơ chế", "co che") {
			addMissingSection("phi_hoa.mechanism")
		}
	}
	suggestions := []string{}
	if len(missing) > 0 {
		suggestions = append(suggestions, "Add evidence for required checks before finalizing.")
	}
	if len(missingSections) > 0 {
		suggestions = append(suggestions, "Add the missing mode-required sections before finalizing.")
	}
	if len(layerMixing) > 0 {
		suggestions = append(suggestions, "Separate natal structure from time activation labels.")
	}
	if len(overclaims) > 0 {
		suggestions = append(suggestions, "Use probabilistic language and avoid deterministic claims.")
	}
	status := "pass"
	if len(missing) > 0 || len(missingSections) > 0 || len(layerMixing) > 0 || len(overclaims) > 0 || len(unsupported) > 0 {
		status = "fail"
	}
	return jsonResult(AnalysisValidatePayload{
		Status:               status,
		MissingChecks:        missing,
		UnsupportedClaims:    unsupported,
		LayerMixing:          layerMixing,
		Overclaims:           overclaims,
		MissingSections:      missingSections,
		SuggestedCorrections: suggestions,
	})
}
