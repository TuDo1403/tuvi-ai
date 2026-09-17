package routes

import (
	"fmt"
	"net/http"
	"strings"
	"tuvi/internal/analysis"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/project"
	"tuvi/internal/store"
)

func parseAnalysisQuery(r *http.Request, requireEntity bool) (string, string, project.TimeCoord, error) {
	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	if scope == "" {
		scope = "overview"
	}
	entity := strings.TrimSpace(r.URL.Query().Get("entity"))
	if requireEntity && entity == "" {
		return "", "", project.TimeCoord{}, fmt.Errorf("entity is required")
	}
	t, _, err := parseTimeCoord(r, false)
	if err != nil {
		return "", "", project.TimeCoord{}, err
	}
	return scope, entity, t, nil
}

func ParseAnalyzeQuery(r *http.Request) (analyzeQuery, error) {
	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	question := strings.TrimSpace(r.URL.Query().Get("question"))
	if question == "" {
		question = strings.TrimSpace(r.URL.Query().Get("q"))
	}
	if scope == "" {
		if question != "" {
			scope = "reading"
		} else {
			scope = "overview"
		}
	}
	entity := strings.TrimSpace(r.URL.Query().Get("entity"))
	if entity == "" {
		if question == "" {
			return analyzeQuery{}, fmt.Errorf("entity is required")
		}
		entity = "chart"
	}
	t, _, err := parseTimeCoord(r, false)
	if err != nil {
		return analyzeQuery{}, err
	}
	topic := strings.TrimSpace(r.URL.Query().Get("topic"))
	if topic == "" {
		topic = "general"
	}
	return analyzeQuery{Scope: scope, Entity: entity, Question: question, Topic: topic, Time: t, HasQuestion: question != ""}, nil
}

func parseAnalyzeQuery(r *http.Request) (analyzeQuery, error) {
	return ParseAnalyzeQuery(r)
}

func AnalysisPrompt(record store.ChartRecord, req analyzeQuery) string {
	question := req.Question
	if strings.TrimSpace(question) == "" {
		question = fmt.Sprintf("Analyze %s for chart %s in scope %s.", req.Entity, record.ID, req.Scope)
	}
	subject := record.Subject
	birthHour := representativeHour(subject.HourBranch)
	return fmt.Sprintf(`User question:
%s

Chart/session:
- chart_id: %s
- entity_addr: %s
- scope: %s
- topic: %s
- method_profile: tam_hop_80_phi_tinh_20

MCP chart birth arguments for chart-context tools:
- calendar: lunar
- day: %d
- month: %d
- year: %d
- hour: %d
- minute: 0
- male: %t
- leap_month: %t
- birth_date_solar: false

Evidence boundary:
- Treat selected entity and topic metadata as request context, not chart evidence.
- Confirm chart facts, star lists, marker labels, patterns, and Phi Hóa lines through core tools in this run.
- If client text conflicts with tool/core output, tool/core output wins.
- Separate natal/core evidence from Đại vận/Lưu niên/Tiểu hạn/Lưu Nguyệt/Nhật Hạn evidence.

User-facing output contract:
- Trả lời hoàn toàn bằng tiếng Việt, trừ tên sao/cung/cách cục vốn là thuật ngữ Hán Việt.
- Không trộn tiêu đề hoặc câu nối bằng tiếng Anh.
- Không lộ quy trình nội bộ: không nhắc tool, MCP, memory, validation, chart_id, build_hash, engine, baseline, refs, hay “tôi sẽ lấy thêm”.
- Kết luận trước, rồi chứng cứ, suy luận, biểu hiện thực tế, khuyến nghị.
- Không luận sao rời rạc. Mỗi nhận định quan trọng cần ít nhất hai nhóm bằng chứng hội tụ, hoặc phải ghi rõ là tín hiệu yếu.
- Chọn heading và độ dài theo đúng câu hỏi. Nếu câu hỏi chỉ nhằm học/giải thích một cụm nhỏ, không kéo bài về toàn lá số. Nếu người dùng hỏi toàn lá số, dùng cấu trúc đầy đủ.
- Trong từng phần chính, ưu tiên cấu trúc: Chứng cứ: / Suy luận: / Đánh giá thực tế: / Khuyến nghị:.
- Phần Tứ Hóa Phi Tinh phải giải thích từng tuyến theo nguồn phi hóa → hóa → sao → nhập cung → cơ chế → tác động; dùng bảng khi dữ liệu đủ.
- Nếu đang luận một cung, phải đánh giá các cách cục/phá cách liên quan đến cung đó, tam phương tứ chính và đối cung; không chỉ liệt kê sao tọa thủ trong cung.
- Cách cục phải được luận theo cung mà nó đóng vai trò bằng chứng; dùng classification do tool trả về: support, blockage/phá cách, hoặc modifier.
- Nếu người dùng yêu cầu full chart, hãy theo yêu cầu full_chart_reading trong system prompt, gồm đủ 12 cung, vòng Tràng Sinh, vòng Thái Tuế, palace-local pattern, palace-local Phi Hóa, các Đại vận thực tế, và checkpoint khi bài dài.
- Với mọi pattern/cách cục được phát hiện, phải nghiên cứu doctrine trước khi diễn giải: gọi knowledge.card.batch_get một lần với toàn bộ pattern_id để lấy card đã validated/candidate/stale khi có, kiểm tra freshness qua pattern_contract_version, knowledge_corpus_hash, prompt_version, validated_at, last_used_at, rồi dùng research subagent hoặc một lượt research nội bộ có giới hạn để chạy knowledge.search theo tên pattern, aliases, knowledge_queries, biến thể có dấu/không dấu, và reverse terms cho các card thiếu/cũ/chỉ candidate hoặc pattern rủi ro. Các pattern VCD/vô chính diệu, phản vi kỳ cách, requires_knowledge_search=true, strength weak/medium, uncommon, hoặc classification=blockage/phá cách với confidence low/medium phải research sâu hơn. Không được kết luận nó là xấu/tốt, đặc biệt không được gọi là “bad”, trước khi đối chiếu kiến thức và core evidence.
- Chỉ persist generalized doctrine vào knowledge.card.update khi tool có sẵn; điền freshness metadata gồm pattern_contract_version, knowledge_corpus_hash, prompt_version, validated_at khi đã adversarial review, last_used_at khi reuse; không lưu kết luận riêng của lá số vào pattern knowledge card.
- Dùng knowledge.search để củng cố chiến lược luận giải, chọn trọng tâm diễn giải, và tăng/giảm confidence khi kiến thức nền hội tụ hoặc xung đột với bằng chứng core.
- Knowledge is interpretive consolidation, not chart evidence: không dùng snippet kiến thức để chứng minh một sao/cung/cách cục có tồn tại nếu core tools không xác nhận.
- Mỗi kết luận quan trọng phải tự kiểm mức tin cậy theo confidence: high / medium / low. High cần core evidence hội tụ với kiến thức nền; medium cần core evidence đủ nhưng kiến thức nền chỉ hỗ trợ một phần; low dùng cho tín hiệu yếu, thiếu hội tụ, hoặc kiến thức nền xung đột.
- Khi lập luận, giữ một analytic_strategy rõ ràng: luận cái gì trước, bằng chứng nào là neo chính, kiến thức nền nào dùng để diễn dịch, và điểm nào cần hạ confidence.
- Nếu một mục chưa đủ bằng chứng, nói rõ mức độ tin cậy thay vì bỏ mục.

%s

MCP usage note:
- The API and MCP may run as separate processes with separate in-memory chart repositories. For chart-context tools such as tuvi_chart_overview_get, tuvi_chart_reading_context_get, tuvi_chart_palace_context_get, tuvi_chart_time_layers_get, tuvi_chart_transforms_get, tuvi_chart_timeline_search, and tuvi_chart_pattern_match, pass the birth arguments above rather than relying on chart_id alone.
- For analysis memory tools such as tuvi_chart_analysis_get and tuvi_chart_analysis_update, use chart_id.

Mandatory tool plan before answering:
OpenCode tool names: use tuvi_chart_analysis_get for analysis.get, tuvi_chart_reading_context_get for reading_context.get, tuvi_chart_overview_get for overview.get, tuvi_chart_palace_context_get for palace_context.get, tuvi_chart_calendar_resolve for calendar.resolve, tuvi_chart_time_layers_get for time_layers.get, tuvi_chart_timeline_search for timeline.search, tuvi_chart_transforms_get for transforms.get, tuvi_chart_pattern_match for pattern.match, tuvi_chart_knowledge_search for knowledge.search, tuvi_chart_knowledge_card_get for knowledge.card.get, tuvi_chart_knowledge_card_batch_get for knowledge.card.batch_get, tuvi_chart_knowledge_card_update for knowledge.card.update, tuvi_chart_analysis_validate for analysis.validate, and tuvi_chart_analysis_update for analysis.update.

1. Re-anchor to chart_id and use analysis.get to inspect existing baseline/topic/time memory.
2. Call reading_context.get with chart_id, birth arguments, question, topic, method_profile=tam_hop_80_phi_tinh_20, reuse_memory=true.
3. For full_chart_reading, synthesize from reading_context.full_chart_context.palaces. Do not manually run a 12-palace tool loop when that bundle is present.
4. For full_chart_reading, section 2 must use full_chart_context.palaces[*].focus.cell.life_stage / Tràng Sinh values and confirmed Thái Tuế-ring star or pattern placements. Run knowledge.search for vòng Tràng Sinh doctrine and vòng Thái Tuế doctrine before synthesizing character/core nature. This section must satisfy root.trang_sinh_circle and root.thai_tue_circle.
5. For palace_reading or important topic claims, call palace_context.get with include_phi_hoa=true for the selected role/branch. Read palace_stem_transforms.status and lines; do not implement Phi Hóa fallback logic yourself.
6. For reverse_timing_search, call timeline.search and return ranked windows. Do not manually check one year at a time.
7. For relative/current timing such as hôm nay, tháng này, now, or current, call calendar.resolve first using the user's local timezone when known, including Asia/Ho_Chi_Minh for Vietnam; pass calendar.resolve.projection_time to time_layers.get/view.get. Never guess lunar date conversion. Do not silently substitute UTC or another timezone after a calendar.resolve error; retry with the correct IANA timezone or report the tool issue.
8. For timed_reading, call time_layers.get with the smallest requested granularity: year includes Đại vận/Lưu niên/Tiểu hạn; month also requires Lưu Nguyệt; day/today also requires Nhật Hạn; hour requires hourly layer if supported or a clear unsupported-hourly statement.
9. For Phi Hóa/Phi Tinh, call transforms.get or use palace_context.palace_stem_transforms, then explain mechanism line by line.
10. For pattern/cách-cục, call pattern.match or use pattern bundles from reading_context/palace_context; use classification, relation_lens, special_tags, requires_knowledge_search, interpretation_risk, and knowledge_queries returned by the tool.
11. Research all detected patterns before final synthesis. First call knowledge.card.batch_get once with all detected pattern_ids, locale=vi, statuses=[validated,candidate,stale], and enough limit for every card. For every returned card, check freshness: pattern_contract_version compatibility, knowledge_corpus_hash presence/currentness, prompt_version presence, validated_at for validated cards, and last_used_at/updated_at recency. Reuse fresh validated cards as doctrine hypotheses only after chart-fit review; treat candidate/stale/missing cards as requiring research.
12. For every detected pattern, dispatch a research subagent when subagents are available; otherwise do a bounded internal pass. The research pass must call knowledge.search using the pattern name, aliases, knowledge_queries, knowledge_profile.positive_terms, knowledge_profile.breaker_terms, knowledge_profile.reverse_terms, accented/unaccented variants, and reverse terms for missing/stale/candidate-only cards and for VCD/vô chính diệu, phản vi kỳ cách, health-risk, requires_knowledge_search, low/medium confidence, weak/medium strength, uncommon, severe-negative, or blockage/phá cách patterns. The research output must summarize all found patterns into PatternEvidencePacket rows with good_side, breaker_side, chart_fit_verdict, and confidence when knowledge_profile.required_answers asks for reconciliation. Nếu doctrine tốt tồn tại nhưng lá số chỉ hợp một phần, preserve the good doctrine but mark the chart fit as partial and explain the exact qualifying/breaking evidence. The main agent must adversarially re-check each packet and any card against core chart evidence before using it.
13. Persist reusable generalized pattern doctrine with knowledge.card.update when available. Use status=candidate for research summaries and status=validated only after adversarial review. Include pattern_contract_version, knowledge_corpus_hash, prompt_version, validated_at for validated cards, last_used_at for reused cards, and metadata.freshness_decision. Do not store chart-specific predictions, personal conclusions, or this native's outcome in the card.
14. For long full_chart_reading, persist incremental context with analysis.update status=draft after each completed major section before continuing. Use scopes section_checkpoint.root_cycles after section 2, section_checkpoint.palaces and/or palace.<role>.natal after the 12-cung section or palace batches, section_checkpoint.patterns_phi_hoa after pattern/Phi Hóa synthesis, and section_checkpoint.major_cycles after Đại vận/Hạn sức khỏe kém. Continue from those draft checkpoints; only final polished sections should be stored status=final.
15. Call knowledge.search for 2-4 additional semantic queries derived from the user's topic, selected palace, important stars/cách cục, and timing layer when timed. Use the top snippets to consolidate the analytic_strategy and confidence labels; discard snippets that do not fit the core evidence.
16. Draft using evidence only. Label natal vs Đại vận/Lưu niên/Tiểu hạn/Lưu Nguyệt/Nhật Hạn/Phi Hóa clearly, and keep knowledge-derived interpretation separate from core chart facts.
17. Validate the draft with analysis.validate when the tool is available. For full_chart_reading, required_checks must include root.trang_sinh_circle, root.thai_tue_circle, palaces.each.pattern_effects, and palaces.each.phi_hoa in addition to the standard full-chart checks. Validator prompt:
%s
18. Persist useful final sections with analysis.update when available. Use baseline.*, palace.<role>.natal, pattern.<pattern_id>.natal, topic.<topic>.natal, time.<year>.<topic>, phi_tinh.<year>.<topic>, and section_checkpoint.* scopes as applicable.

Return the user-facing answer only after the request-specific coverage is satisfied.`, question, record.ID, req.Entity, req.Scope, req.Topic, int(subject.LunarDay), int(subject.LunarMonth), subject.Year, birthHour, subject.Male, subject.LeapMonth, analysis.PatternExplanationContractPrompt, analysis.ValidatorPrompt)
}

func analysisPrompt(record store.ChartRecord, req analyzeQuery) string {
	return AnalysisPrompt(record, req)
}

func representativeHour(branch canon.Branch) int {
	if branch == canon.BranchTy {
		return 0
	}
	return int(branch)*2 - 1
}
