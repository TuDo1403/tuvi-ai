package tools

import (
	"context"
	"fmt"
	"strings"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

func (s *Server) callReadingContextGet(ctx context.Context, args map[string]any) (CallResult, error) {
	parsed, err := decodeChartArgs(args)
	if err != nil {
		return errorResult(err), nil
	}
	t, err := timeCoordFromArgs(parsed, false)
	if err != nil {
		return errorResult(err), nil
	}
	methodProfile := strings.TrimSpace(parsed.MethodProfile)
	if methodProfile == "" {
		methodProfile = "tam_hop_80_phi_tinh_20"
	}
	topic := strings.TrimSpace(rawTopicString(parsed.Topic))
	if topic == "" {
		topic = "general"
	}
	mode := strings.TrimSpace(parsed.Mode)
	if mode == "" {
		mode = classifyReadingRequest(topic, t, parsed.Question)
	}

	overviewResult, err := s.callOverviewGet(args)
	if err != nil {
		return CallResult{}, err
	}
	var overview OverviewPayload
	if err := decodeResultPayload(overviewResult, &overview); err != nil {
		return errorResult(err), nil
	}
	overviewMap := map[string]any{}
	if err := decodeResultPayload(overviewResult, &overviewMap); err != nil {
		return errorResult(err), nil
	}
	chartID := strings.TrimSpace(parsed.ChartID)
	if chartID == "" {
		chartID = overview.ID
	}

	reusedScopes := []string{}
	if parsed.ReuseMemory && s.analysisRepo != nil && chartID != "" {
		sections, err := s.analysisRepo.GetAnalysis(ctx, store.AnalysisQuery{ChartID: chartID})
		if err != nil {
			return errorResult(err), nil
		}
		for _, section := range sections {
			reusedScopes = append(reusedScopes, section.Scope)
		}
	}
	hasScope := func(scope string) bool {
		for _, got := range reusedScopes {
			if got == scope {
				return true
			}
		}
		return false
	}
	memory := ReadingMemoryDTO{
		BaselineFound:  hasScope("baseline.overview"),
		TopicFound:     topic != "general" && hasScope("topic."+topic+".natal"),
		TimeFound:      t.Year > 0 && (hasScope(fmt.Sprintf("time.%d.stack", t.Year)) || hasScope(fmt.Sprintf("time.%d", t.Year))),
		MissingContext: []string{},
		ReusedScopes:   reusedScopes,
	}
	if !memory.BaselineFound {
		memory.MissingContext = append(memory.MissingContext, "baseline.overview")
	}
	if topic != "general" && !memory.TopicFound {
		memory.MissingContext = append(memory.MissingContext, "topic."+topic+".natal")
	}
	if t.Year > 0 && !memory.TimeFound {
		memory.MissingContext = append(memory.MissingContext, fmt.Sprintf("time.%d.stack", t.Year))
		memory.MissingContext = append(memory.MissingContext, fmt.Sprintf("phi_tinh.%d.%s", t.Year, topic))
	}

	rootContext := map[string]any{
		"menh_tai_quan_di": overview.CoreSets.MenhTaiQuanDi,
		"than":             overview.CoreSets.Than,
		"phuc_duc":         overview.CoreSets.Fortune,
	}
	rootPalaceContext := func(role string) (map[string]any, error) {
		palaceArgs := cloneArgs(args)
		palaceArgs["role"] = role
		palaceArgs["include_phi_hoa"] = true
		delete(palaceArgs, "branch")
		delete(palaceArgs, "time")
		result, err := s.callPalaceContextGet(palaceArgs)
		if err != nil {
			return nil, err
		}
		context := map[string]any{}
		if err := decodeResultPayload(result, &context); err != nil {
			return nil, err
		}
		return context, nil
	}
	selfContext, err := rootPalaceContext("self")
	if err != nil {
		return errorResult(err), nil
	}
	healthContext, err := rootPalaceContext("health")
	if err != nil {
		return errorResult(err), nil
	}
	rootContext["self_context"] = selfContext
	rootContext["health_context"] = healthContext
	rootContext["tat_ach"] = healthContext
	rootContext["self"] = selfContext
	natalPatterns := []PatternMatchDTO{}
	if nc, dto, _, err := s.buildBoardWithArgs(args); err == nil {
		if natalView, err := project.NatalView(nc, s.conv); err == nil {
			for _, match := range pattern.Detect(natalView) {
				if len(natalPatterns) >= 20 {
					break
				}
				dtoMatch := s.patternMatchDTO(dto, natalView, match, topic, "natal")
				if len(dtoMatch.Evidence) == 0 {
					continue
				}
				natalPatterns = append(natalPatterns, dtoMatch)
			}
		}
	}
	topicContext := map[string]any{}
	contextArgs := cloneArgs(args)
	if role, ok := roleForTopic(topic); ok {
		contextArgs["role"] = roleID(role)
	}
	if topic != "general" {
		palaceResult, err := s.callPalaceContextGet(contextArgs)
		if err != nil {
			return CallResult{}, err
		}
		if err := decodeResultPayload(palaceResult, &topicContext); err != nil {
			return errorResult(err), nil
		}
	}
	var fullChartContext *FullChartContextDTO
	if mode == "full_chart_reading" {
		fullChartContext, err = s.fullChartContext(args)
		if err != nil {
			return errorResult(err), nil
		}
	}
	timeContext := map[string]any{}
	if t.Year > 0 {
		timeResult, err := s.callTimeLayersGet(contextArgs)
		if err != nil {
			return CallResult{}, err
		}
		if err := decodeResultPayload(timeResult, &timeContext); err != nil {
			return errorResult(err), nil
		}
	}
	phiTinh := map[string]any{"natal": []any{}, "major_cycle": []any{}, "annual": []any{}}
	transformResult, err := s.callTransformsGet(contextArgs)
	if err != nil {
		return CallResult{}, err
	}
	var transforms TransformsPayload
	if err := decodeResultPayload(transformResult, &transforms); err != nil {
		return errorResult(err), nil
	}
	for _, line := range transforms.Lines {
		switch line.SourceLayer {
		case "natal":
			phiTinh["natal"] = append(phiTinh["natal"].([]any), line)
		case "major_cycle":
			phiTinh["major_cycle"] = append(phiTinh["major_cycle"].([]any), line)
		case "annual":
			phiTinh["annual"] = append(phiTinh["annual"].([]any), line)
		}
	}
	knowledgeSuggestions := []string{"Tam Hợp Mệnh Tài Quan"}
	if topic != "general" {
		knowledgeSuggestions = append(knowledgeSuggestions, topic+" palace context")
	}
	if t.Year > 0 {
		knowledgeSuggestions = append(knowledgeSuggestions, fmt.Sprintf("annual %d Tứ Hóa", t.Year))
	}
	payload := ReadingContextPayload{
		ID: chartID,
		Request: ReadingRequestDTO{
			Question:      parsed.Question,
			Topic:         topic,
			RequestType:   mode,
			Mode:          mode,
			MethodProfile: methodProfile,
		},
		Memory:               memory,
		Overview:             overviewMap,
		RootContext:          rootContext,
		TopicContext:         topicContext,
		FullChartContext:     fullChartContext,
		TimeContext:          timeContext,
		PhiTinh:              phiTinh,
		Patterns:             patternMatchesToAny(natalPatterns),
		KnowledgeSuggestions: knowledgeSuggestions,
		Evidence:             append([]EvidenceDTO{{EvidenceID: "reading_context", Layer: "natal", Kind: "bundle"}}, overview.Evidence...),
	}
	return jsonResult(payload)
}

func (s *Server) fullChartContext(args map[string]any) (*FullChartContextDTO, error) {
	palaces := make([]PalaceContextPayload, 0, canon.RoleCount)
	for i := 0; i < canon.RoleCount; i++ {
		role := canon.PalaceRole(i)
		palaceArgs := cloneArgs(args)
		palaceArgs["role"] = roleID(role)
		palaceArgs["include_phi_hoa"] = true
		delete(palaceArgs, "branch")
		// Full-chart core context is natal. Time layers are returned separately.
		delete(palaceArgs, "time")
		result, err := s.callPalaceContextGet(palaceArgs)
		if err != nil {
			return nil, err
		}
		var palace PalaceContextPayload
		if err := decodeResultPayload(result, &palace); err != nil {
			return nil, err
		}
		palaces = append(palaces, palace)
	}
	return &FullChartContextDTO{Palaces: palaces}, nil
}

func classifyReadingRequest(topic string, t project.TimeCoord, question string) string {
	topic = strings.ToLower(strings.TrimSpace(topic))
	normalized := normalizeSearch(question)
	for _, token := range []string{"correct", "wrong", "sai", "chinh sua", "sua lai", "phan bien", "kiem tra lai"} {
		if strings.Contains(normalized, token) {
			return "challenge_or_correction"
		}
	}
	for _, token := range []string{"khi nao", "bao gio", "nam nao", "dai van nao", "giai doan nao", "thoi diem", "tuong lai khi nao", "qua khu nam nao", "when"} {
		if strings.Contains(normalized, token) {
			return "reverse_timing_search"
		}
	}
	if questionRequestsKnowledgeMode(normalized) {
		return "knowledge_question"
	}
	for _, token := range []string{"phi hoa", "tu hoa phi tinh", "hoa ky bay", "hoa loc bay", "cung nao phi"} {
		if strings.Contains(normalized, token) {
			return "phi_hoa_reading"
		}
	}
	for _, token := range []string{"cach cuc", "pha cach", "pattern", "bo sao"} {
		if strings.Contains(normalized, token) {
			return "pattern_reading"
		}
	}
	for _, token := range []string{"luan toan bo", "toan bo la so", "toan la so tong quat", "luan giai toan la so", "tong quan day du", "luan 12 cung", "doc full chart", "full chart", "full la so", "tong luan"} {
		if strings.Contains(normalized, token) {
			return "full_chart_reading"
		}
	}
	if topic != "" && topic != "general" && t.Year > 0 {
		return "timed_reading"
	}
	if t.Year > 0 {
		return "timed_reading"
	}
	if questionMentionsPalace(normalized) {
		return "palace_reading"
	}
	if topic != "" && topic != "general" {
		return "topic_reading"
	}
	return "full_chart_reading"
}

func questionRequestsKnowledgeMode(normalized string) bool {
	for _, token := range []string{"la gi", "y nghia", "giai thich", "meaning", "what is", "how to interpret", "anh huong sao"} {
		if strings.Contains(normalized, token) {
			return true
		}
	}
	return false
}

func questionMentionsPalace(normalized string) bool {
	for _, token := range []string{
		"cung menh", "cung phu mau", "cung phuc duc", "cung dien trach", "cung quan loc", "cung no boc", "cung thien di", "cung tat ach", "cung tai bach", "cung tu tuc", "cung phu the", "cung huynh de",
		"self palace", "career palace", "wealth palace", "spouse palace", "health palace", "parents palace", "property palace", "friends palace", "travel palace", "children palace", "siblings palace", "fortune palace",
	} {
		if strings.Contains(normalized, token) {
			return true
		}
	}
	return false
}
