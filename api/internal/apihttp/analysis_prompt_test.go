package apihttp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/analysis"
	"tuvi/internal/board"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/pattern"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

func TestAfterSeqPrefersLastEventIDHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/analysis-runs/run/stream?after=5", nil)
	req.Header.Set("Last-Event-ID", "9")
	require.Equal(t, int64(9), afterSeqFromRequest(req))
}

func TestPalaceButtonPromptDoesNotForceTimedMode(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:    "reading",
		Entity:   "palace:spouse",
		Question: "Luận giải cung Phu Thê tổng quát theo nguyên cục. Không luận Đại vận, Tiểu hạn, Lưu niên hoặc lưu tinh nếu câu hỏi không nêu thời gian.",
		Topic:    "relationship",
		Time: struct {
			Year  int `json:"year"`
			Month int `json:"month"`
			Day   int `json:"day"`
			Hour  int `json:"hour"`
		}{Year: 2026, Month: 4},
	})

	require.Equal(t, project.TimeCoord{}, req.Time)
	require.Equal(t, "palace_reading", analysisMode(req))
	require.False(t, questionRequestsTime(req.Question))
}

func TestExplicitPalaceTimingStillUsesTimedMode(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:    "reading",
		Entity:   "palace:spouse",
		Question: "Luận cung Phu Thê trong năm 2026 và tháng 4 âm lịch.",
		Topic:    "relationship",
		Time: struct {
			Year  int `json:"year"`
			Month int `json:"month"`
			Day   int `json:"day"`
			Hour  int `json:"hour"`
		}{Year: 2026, Month: 4},
	})

	require.Equal(t, project.TimeCoord{Year: 2026, Month: 4}, req.Time)
	require.Equal(t, "timed_reading", analysisMode(req))
	require.True(t, questionRequestsTime(req.Question))
}

func TestFollowUpTranscriptDoesNotForceTimedMode(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:  "reading",
		Entity: "palace:health",
		Question: "[follow_up]\n\nHội thoại gần nhất:\nAssistant: Trong năm 2026, Lưu niên kích hoạt cung Tật Ách.\n\n" +
			"Câu hỏi mới của người dùng: nói kỹ hơn ý này",
		Topic: "health",
		Time: struct {
			Year  int `json:"year"`
			Month int `json:"month"`
			Day   int `json:"day"`
			Hour  int `json:"hour"`
		}{Year: 2026, Month: 4},
	})

	require.Equal(t, project.TimeCoord{}, req.Time)
	require.Equal(t, "nói kỹ hơn ý này", analysisRoutingQuestion(req.Question))
	require.Equal(t, "follow_up", analysisMode(req))
}

func TestRunRequestStripsLegacyClientEvidenceContext(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:  "reading",
		Entity: "pattern:test",
		Question: "Luận giải cách cục này theo nguyên cục.\n\n" +
			"Bối cảnh deterministic từ giao diện:\n" +
			"- Cung Tử Tức tại Thìn có Tử vi, L. Đà la và marker Triệt.\n\n" +
			"Bằng chứng rút gọn: Tử vi · Thìn; Triệt · Thìn.",
		Topic: "custom",
	})

	require.Equal(t, "Luận giải cách cục này theo nguyên cục.", req.Question)
	require.NotContains(t, req.Question, "Tử Tức")
	require.NotContains(t, req.Question, "Bối cảnh deterministic")
}

func TestRunRequestStripsLegacyClientEvidenceWithoutLosingFollowUpQuestion(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:  "reading",
		Entity: "palace:children",
		Question: "[follow_up]\n\nHội thoại gần nhất:\nUser: Luận cung Tử Tức.\n\n" +
			"Bối cảnh deterministic từ giao diện:\n" +
			"- FE nói Tử Tức Thìn bị Triệt.\n\n" +
			"Câu hỏi mới của người dùng: vậy core engine xác nhận điều gì?",
		Topic: "children",
	})

	require.NotContains(t, req.Question, "FE nói")
	require.Equal(t, "vậy core engine xác nhận điều gì?", analysisRoutingQuestion(req.Question))
	require.Equal(t, "follow_up", analysisMode(req))
}

func TestChartButtonPromptRoutesToFullChartReading(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:    "reading",
		Entity:   "chart",
		Question: "Luận giải toàn lá số tổng quát theo nguyên cục, chỉ dùng cấu trúc gốc của lá số và không gắn vào cung đang chọn.",
		Topic:    "general",
	})

	require.Equal(t, "full_chart_reading", analysisMode(req))
}

func TestChartDefaultRoutesToFullChartReading(t *testing.T) {
	req := analyzeQueryFromRunRequest(analysisRunRequest{
		Scope:  "reading",
		Entity: "chart",
		Topic:  "general",
	})

	require.Equal(t, "full_chart_reading", analysisMode(req))
}

func TestAnalysisPromptLetsAgentInferModeFromQuestion(t *testing.T) {
	prompt := analysisPrompt(store.ChartRecord{
		ID: "chart-a",
		Subject: chart.Subject{
			LunarDay:   15,
			LunarMonth: 6,
			Year:       1990,
			HourBranch: canon.BranchNgo,
			Male:       true,
		},
	}, analyzeQuery{
		Scope:       "reading",
		Entity:      "chart",
		Question:    "Luận giải toàn lá số.",
		Topic:       "general",
		HasQuestion: true,
	})

	require.NotContains(t, prompt, "suggested_mode:")
	require.NotContains(t, prompt, "mode=full_chart_reading")
	require.Contains(t, prompt, "Let the agent classify the reading mode from the user question")
}

func TestFullChartPromptRequiresAllMajorCyclesAndHanTuHealthReverseSearch(t *testing.T) {
	prompt := analysisPrompt(store.ChartRecord{
		ID: "chart-a",
		Subject: chart.Subject{
			LunarDay:   15,
			LunarMonth: 6,
			Year:       1990,
			HourBranch: canon.BranchNgo,
			Male:       true,
		},
	}, analyzeQuery{
		Scope:       "reading",
		Entity:      "chart",
		Question:    "Luận giải toàn lá số.",
		Topic:       "general",
		HasQuestion: true,
	})

	require.Contains(t, prompt, "Luận từng Đại vận")
	require.Contains(t, prompt, "final cycle")
	require.Contains(t, prompt, "Hạn Tử")
	require.Contains(t, prompt, "hạn sức khỏe kém")
	require.Contains(t, prompt, "sức khỏe")
	require.Contains(t, prompt, "timeline.search")
	require.Contains(t, prompt, "knowledge.search")
	require.Contains(t, prompt, "semantic knowledge search")
	require.Contains(t, prompt, "validate")
	require.Contains(t, prompt, "before finalizing any Hạn Tử conclusion")
	require.NotContains(t, prompt, "Hạn Tứ Hóa")
	require.NotContains(t, prompt, "hạn chết")
}

func TestFullChartPromptCapsHealthCycleReviewAtPracticalHumanLifespan(t *testing.T) {
	prompt := analysisPrompt(store.ChartRecord{
		ID: "chart-a",
		Subject: chart.Subject{
			LunarDay:   15,
			LunarMonth: 6,
			Year:       1990,
			HourBranch: canon.BranchNgo,
			Male:       true,
		},
	}, analyzeQuery{
		Scope:       "reading",
		Entity:      "chart",
		Question:    "Luận giải toàn lá số.",
		Topic:       "general",
		HasQuestion: true,
	})

	require.Contains(t, prompt, "practical_lifespan_max_age=90")
	require.Contains(t, prompt, "last cycle whose age range intersects age 90")
	require.Contains(t, prompt, "Do not analyze or rank cycles entirely after age 90")
	require.Contains(t, prompt, "continue into 93-102, 103-112, or 113-122")
}

func TestAnalysisPromptRequiresKnowledgeConsolidationAndConfidenceStrategy(t *testing.T) {
	prompt := analysisPrompt(store.ChartRecord{
		ID: "chart-a",
		Subject: chart.Subject{
			LunarDay:   15,
			LunarMonth: 6,
			Year:       1990,
			HourBranch: canon.BranchNgo,
			Male:       true,
		},
	}, analyzeQuery{
		Scope:       "reading",
		Entity:      "palace:self",
		Question:    "Luận cung Mệnh theo nguyên cục.",
		Topic:       "self",
		HasQuestion: true,
	})

	require.Contains(t, prompt, "tuvi_chart_knowledge_search")
	require.Contains(t, prompt, "Call knowledge.search for 2-4 additional semantic queries")
	require.Contains(t, prompt, "Research all detected patterns before final synthesis")
	require.Contains(t, prompt, "Knowledge is interpretive consolidation, not chart evidence")
	require.Contains(t, prompt, "analytic_strategy")
	require.Contains(t, prompt, "confidence: high / medium / low")
}

func TestAnalysisPromptRequiresKnowledgeSearchForLowMediumOrBadPatterns(t *testing.T) {
	prompt := analysisPrompt(store.ChartRecord{
		ID: "chart-a",
		Subject: chart.Subject{
			LunarDay:   15,
			LunarMonth: 6,
			Year:       1990,
			HourBranch: canon.BranchNgo,
			Male:       true,
		},
	}, analyzeQuery{
		Scope:       "reading",
		Entity:      "chart",
		Question:    "Luận giải toàn lá số.",
		Topic:       "general",
		HasQuestion: true,
	})

	require.Contains(t, prompt, "requires_knowledge_search")
	require.Contains(t, prompt, "phan_vi_ky_cach")
	require.Contains(t, prompt, "low/medium")
	require.Contains(t, prompt, "blockage")
	require.Contains(t, prompt, "Research all detected patterns before final synthesis")
	require.Contains(t, prompt, "tuvi_chart_knowledge_card_get")
	require.Contains(t, prompt, "tuvi_chart_knowledge_card_batch_get")
	require.Contains(t, prompt, "tuvi_chart_knowledge_card_update")
	require.Contains(t, prompt, "knowledge.card.batch_get once with all detected pattern_ids")
	require.Contains(t, prompt, "pattern_contract_version")
	require.Contains(t, prompt, "knowledge_corpus_hash")
	require.Contains(t, prompt, "prompt_version")
	require.Contains(t, prompt, "validated_at")
	require.Contains(t, prompt, "last_used_at")
	require.Contains(t, prompt, "freshness")
	require.Contains(t, prompt, "status=candidate")
	require.Contains(t, prompt, "status=validated")
}

func TestAnalysisPromptRequiresPatternKnowledgeProfileReconciliation(t *testing.T) {
	prompt := analysisPrompt(store.ChartRecord{
		ID: "chart-a",
		Subject: chart.Subject{
			LunarDay:   15,
			LunarMonth: 6,
			Year:       1990,
			HourBranch: canon.BranchNgo,
			Male:       true,
		},
	}, analyzeQuery{
		Scope:       "reading",
		Entity:      "chart",
		Question:    "Luận giải toàn lá số.",
		Topic:       "general",
		HasQuestion: true,
	})

	require.Contains(t, prompt, "knowledge_profile")
	require.Contains(t, prompt, "positive_terms")
	require.Contains(t, prompt, "breaker_terms")
	require.Contains(t, prompt, "reverse_terms")
	require.Contains(t, prompt, "required_answers")
	require.Contains(t, prompt, "PatternEvidencePacket")
	require.Contains(t, prompt, "good_side")
	require.Contains(t, prompt, "breaker_side")
	require.Contains(t, prompt, "chart_fit_verdict")
	require.Contains(t, prompt, "Nếu doctrine tốt tồn tại nhưng lá số chỉ hợp một phần")
}

func TestAnalysisPromptRequiresPerPatternMeaningAndKnowledgeDoctrine(t *testing.T) {
	prompt := analysisPrompt(store.ChartRecord{
		ID: "chart-a",
		Subject: chart.Subject{
			LunarDay:   15,
			LunarMonth: 6,
			Year:       1990,
			HourBranch: canon.BranchNgo,
			Male:       true,
		},
	}, analyzeQuery{
		Scope:       "reading",
		Entity:      "chart",
		Question:    "Luận giải toàn lá số.",
		Topic:       "general",
		HasQuestion: true,
	})

	require.Contains(t, prompt, "Pattern explanation contract")
	require.Contains(t, prompt, "Whenever you name a cách cục/phá cách")
	require.Contains(t, prompt, "Nghĩa đời thường")
	require.Contains(t, prompt, "Điều kiện lập cách trong lá số này")
	require.Contains(t, prompt, "Vì sao mạnh/yếu")
	require.Contains(t, prompt, "doctrine_definition")
	require.Contains(t, prompt, "chart_fit")
	require.Contains(t, prompt, "confidence_adjustment")
}

func TestFullChartPromptRequiresRootCyclesPalaceLocalMechanicsAndIncrementalMemory(t *testing.T) {
	prompt := analysisPrompt(store.ChartRecord{
		ID: "chart-a",
		Subject: chart.Subject{
			LunarDay:   15,
			LunarMonth: 6,
			Year:       1990,
			HourBranch: canon.BranchNgo,
			Male:       true,
		},
	}, analyzeQuery{
		Scope:       "reading",
		Entity:      "chart",
		Question:    "Luận giải toàn lá số.",
		Topic:       "general",
		HasQuestion: true,
	})

	require.Contains(t, prompt, "Tràng Sinh")
	require.Contains(t, prompt, "vòng Thái Tuế")
	require.Contains(t, prompt, "knowledge.search")
	require.Contains(t, prompt, "palace-local pattern")
	require.Contains(t, prompt, "palace-local Phi Hóa")
	require.Contains(t, prompt, "palaces.each.pattern_effects")
	require.Contains(t, prompt, "palaces.each.phi_hoa")
	require.Contains(t, prompt, "root.trang_sinh_circle")
	require.Contains(t, prompt, "root.thai_tue_circle")
	require.Contains(t, prompt, "analysis.update")
	require.Contains(t, prompt, "status=draft")
	require.Contains(t, prompt, "section_checkpoint")
}

func TestValidatorFailsShallowPatternSummaries(t *testing.T) {
	prompt := analysis.ValidatorPrompt

	require.Contains(t, prompt, "Fail if any named pattern lacks a plain-language meaning")
	require.Contains(t, prompt, "Fail if any named pattern lacks formation conditions in this chart")
	require.Contains(t, prompt, "Fail if a pattern is labeled strong/weak/support/blockage without explaining why")
	require.Contains(t, prompt, "patterns.each.definition")
	require.Contains(t, prompt, "patterns.each.formation")
	require.Contains(t, prompt, "patterns.each.effect")
	require.Contains(t, prompt, "patterns.each.modifiers")
	require.Contains(t, prompt, "patterns.each.weight")
	require.Contains(t, prompt, "patterns.each.doctrine_research")
	require.Contains(t, prompt, "patterns.each.chart_fit")
	require.Contains(t, prompt, "Fail if any named pattern lacks a doctrine research summary")
}

func TestPatternMarkdownUsesPrintableRelationKey(t *testing.T) {
	var dto board.DTO
	dto.Cells[canon.BranchTy] = board.CellDTO{Role: "Mệnh", Branch: "Tý"}
	text := patternMarkdown(pattern.Match{
		ID:       pattern.ID("test_pattern"),
		Name:     "Test Pattern",
		Relation: pattern.RelationConjunction,
		Branches: []canon.Branch{canon.BranchTy},
	}, dto, convention.CohocVNReference())

	require.NotContains(t, text, "\x00")
	require.Contains(t, text, "Relation: same_palace")
}

func TestParseAnalyzeQueryIgnoresIncidentalYearForCoreQuestion(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/charts/id/analyze?scope=reading&entity=chart&year=2026&question=Analyze%20full%20chart", nil)
	query, err := parseAnalyzeQuery(req)
	require.NoError(t, err)
	require.Equal(t, "general", query.Topic)
	require.Zero(t, query.Time.Year)
}

func TestParseAnalyzeQueryKeepsYearForTimedQuestion(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/charts/id/analyze?scope=reading&entity=chart&year=2026&question=career%20in%202026", nil)
	query, err := parseAnalyzeQuery(req)
	require.NoError(t, err)
	require.Equal(t, "career", query.Topic)
	require.Equal(t, 2026, query.Time.Year)
}
