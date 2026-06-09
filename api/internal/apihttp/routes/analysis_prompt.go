package routes

import (
	"fmt"
	"net/http"
	"strconv"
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
		topic = inferTopic(question, entity)
	}
	if question != "" && topic != "timing" && !questionRequestsTime(question) {
		t = project.TimeCoord{}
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
	mode := analysisMode(req)
	headings := analysisOutputHeadings(req.Entity, req.Time, mode)
	timeRequest := "core_chart_only"
	if req.Time.Year > 0 || questionRequestsTime(question) {
		timeRequest = "timed"
	}
	return fmt.Sprintf(`User question:
%s

Chart/session:
- chart_id: %s
- entity_addr: %s
- scope: %s
- topic: %s
- time: year=%d month=%d day=%d hour=%d
- time_request: %s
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

Client intent boundary:
- The frontend may send selected entity/topic/time and the user's words only; treat these as navigation intent, not chart evidence.
- Ignore any chart facts, star lists, marker labels, pattern descriptions, or Phi Hóa lines that appear in user/client text unless they are confirmed by core engine tools in this run.
- Rebuild deterministic facts from chart_id plus the birth arguments above using reading_context.get, palace_context.get, pattern.match, transforms.get, time_layers.get, timeline.search, or calendar.resolve as appropriate.
- If client text conflicts with tool/core output, tool/core output wins. Clearly separate natal/core evidence from Đại vận/Lưu niên/Tiểu hạn/Lưu Nguyệt/Nhật Hạn evidence.
- Let the agent classify the reading mode from the user question and entity/topic intent. The API does not force a mode.

Full-chart default requirements:
%s

User-facing output contract:
- Trả lời hoàn toàn bằng tiếng Việt, trừ tên sao/cung/cách cục vốn là thuật ngữ Hán Việt.
- Không trộn tiêu đề hoặc câu nối bằng tiếng Anh.
- Không lộ quy trình nội bộ: không nhắc tool, MCP, memory, validation, chart_id, build_hash, engine, baseline, refs, hay “tôi sẽ lấy thêm”.
- Kết luận trước, rồi chứng cứ, suy luận, biểu hiện thực tế, khuyến nghị.
- Không luận sao rời rạc. Mỗi nhận định quan trọng cần ít nhất hai nhóm bằng chứng hội tụ, hoặc phải ghi rõ là tín hiệu yếu.
- Dùng đúng các heading markdown sau cho mode này:
%s
- Nếu entity_addr là palace:, pattern:, phi_hoa:, hoặc câu hỏi chỉ nhằm học/giải thích một cụm nhỏ, dùng đúng bộ heading ngắn được cấp; không kéo bài về đủ 7 mục toàn lá số.
- Trong từng phần chính, ưu tiên cấu trúc: Chứng cứ: / Suy luận: / Đánh giá thực tế: / Khuyến nghị:.
- Phần Tứ Hóa Phi Tinh phải giải thích từng tuyến theo nguồn phi hóa → hóa → sao → nhập cung → cơ chế → tác động; dùng bảng khi dữ liệu đủ.
- Nếu đang luận một cung, phải đánh giá các cách cục/phá cách liên quan đến cung đó, tam phương tứ chính và đối cung; không chỉ liệt kê sao tọa thủ trong cung.
- Cách cục phải được luận theo cung mà nó đóng vai trò bằng chứng; dùng classification do tool trả về: support, blockage/phá cách, hoặc modifier.
- Với full_chart_reading, mục "Cấu trúc gốc và cách cục" bắt buộc phải phân tích vòng Tràng Sinh/life_stage của đủ 12 cung, dùng knowledge.search để hiểu doctrine vòng Tràng Sinh, rồi rút ra khí chất, sức bền, nhịp sinh-vượng-suy và kiểu phát triển của đương số. Cũng bắt buộc phân tích vòng Thái Tuế từ sao/cách cục đã được core xác nhận, dùng knowledge.search để hiểu doctrine vòng Thái Tuế, rồi rút ra core nature, character style, social reaction pattern và typical character.
- Với full_chart_reading, trong từng cung của phần "Luận 12 cung nguyên cục", phải có palace-local pattern và palace-local Phi Hóa: giải thích cách cục/phá cách nào tác động trực tiếp hoặc gián tiếp vào cung đó, tác động thực tế của từng pattern, và tuyến Phi Hóa vào/ra cung theo nguồn → hóa → sao → nhập cung → cơ chế → tác động. Nếu cung không có pattern hoặc Phi Hóa đáng kể, ghi rõ tín hiệu yếu/không đáng kể thay vì bỏ trống.
- Với mọi pattern/cách cục được phát hiện, phải nghiên cứu doctrine trước khi diễn giải: gọi knowledge.card.batch_get một lần với toàn bộ pattern_id để lấy card đã validated/candidate/stale khi có, kiểm tra freshness qua pattern_contract_version, knowledge_corpus_hash, prompt_version, validated_at, last_used_at, rồi dùng research subagent hoặc một lượt research nội bộ có giới hạn để chạy knowledge.search theo tên pattern, aliases, knowledge_queries, biến thể có dấu/không dấu, và reverse terms cho các card thiếu/cũ/chỉ candidate hoặc pattern rủi ro. Các pattern VCD/vô chính diệu, phản vi kỳ cách, requires_knowledge_search=true, strength weak/medium, uncommon, hoặc classification=blockage/phá cách với confidence low/medium phải research sâu hơn. Không được kết luận nó là xấu/tốt, đặc biệt không được gọi là “bad”, trước khi đối chiếu kiến thức và core evidence.
- Chỉ persist generalized doctrine vào knowledge.card.update khi tool có sẵn; điền freshness metadata gồm pattern_contract_version, knowledge_corpus_hash, prompt_version, validated_at khi đã adversarial review, last_used_at khi reuse; không lưu kết luận riêng của lá số vào pattern knowledge card.
- Nếu time_request là core_chart_only, không luận Đại vận, Tiểu hạn, Lưu niên, Lưu nguyệt, L. sao, lưu cách, hoặc kết quả theo năm; không dùng năm đang xem trên UI làm bối cảnh ẩn.
- Chỉ khi time_request là timed hoặc câu hỏi nêu rõ thời gian, mục vận hạn mới được xuất hiện và phải tách rõ Đại vận, Lưu niên/L. Thái Tuế, Tiểu hạn, lưu tinh/lưu cách khi áp dụng.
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
2. Call reading_context.get with chart_id, birth arguments, question, topic, method_profile=tam_hop_80_phi_tinh_20, reuse_memory=true. Include the time argument only when time_request is timed. Do not pass a server-forced mode unless the user's question explicitly asks for that mode.
3. For full_chart_reading, synthesize from reading_context.full_chart_context.palaces. Do not manually run a 12-palace tool loop when that bundle is present.
4. For full_chart_reading, section 2 must use full_chart_context.palaces[*].focus.cell.life_stage / Tràng Sinh values and confirmed Thái Tuế-ring star or pattern placements. Run knowledge.search for vòng Tràng Sinh doctrine and vòng Thái Tuế doctrine before synthesizing character/core nature. This section must satisfy root.trang_sinh_circle and root.thai_tue_circle.
5. For palace_reading or important topic claims, call palace_context.get with include_phi_hoa=true for the selected role/branch. Read palace_stem_transforms.status and lines; do not implement Phi Hóa fallback logic yourself.
6. For reverse_timing_search, call timeline.search and return ranked windows. Do not manually check one year at a time.
7. For relative/current timing such as hôm nay, tháng này, now, or current, call calendar.resolve first; pass calendar.resolve.projection_time to time_layers.get/view.get. Never guess lunar date conversion.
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

Return the user-facing answer only after the mode-specific coverage is satisfied.`, question, record.ID, req.Entity, req.Scope, req.Topic, req.Time.Year, req.Time.Month, req.Time.Day, req.Time.Hour, timeRequest, int(subject.LunarDay), int(subject.LunarMonth), subject.Year, birthHour, subject.Male, subject.LeapMonth, analysis.FullChartModePrompt, headings, analysis.PatternExplanationContractPrompt, analysis.ValidatorPrompt)
}

func analysisPrompt(record store.ChartRecord, req analyzeQuery) string {
	return AnalysisPrompt(record, req)
}

func AnalysisMode(req analyzeQuery) string {
	fullQuestion := strings.ToLower(strings.TrimSpace(req.Question))
	question := strings.ToLower(strings.TrimSpace(analysisRoutingQuestion(req.Question)))
	entity := strings.ToLower(strings.TrimSpace(req.Entity))
	if containsAny(question, []string{"sai", "wrong", "correct", "chỉnh", "chinh", "sửa lại", "sua lai", "kiểm tra lại", "kiem tra lai"}) {
		return "challenge_or_correction"
	}
	if questionRequestsReverseTiming(question) {
		return "reverse_timing_search"
	}
	if questionRequestsKnowledge(question) {
		return "knowledge_question"
	}
	if strings.HasPrefix(entity, "phi_hoa:") || containsAny(question, []string{"phi hóa", "phi hoa", "tứ hóa phi tinh", "tu hoa phi tinh", "hóa kỵ bay", "hoa ky bay"}) {
		return "phi_hoa_reading"
	}
	if strings.HasPrefix(entity, "pattern:") || containsAny(question, []string{"cách cục", "cach cuc", "phá cách", "pha cach", "pattern"}) {
		return "pattern_reading"
	}
	if req.Time.Year > 0 && questionRequestsTime(question) {
		return "timed_reading"
	}
	if req.Time.Year > 0 {
		return "timed_reading"
	}
	if questionRequestsTime(question) {
		return "timed_reading"
	}
	if questionRequestsFollowUp(fullQuestion) {
		return "follow_up"
	}
	if strings.HasPrefix(entity, "palace:") {
		return "palace_reading"
	}
	if questionMentionsPalace(question) {
		return "palace_reading"
	}
	if questionRequestsFullChart(question) {
		return "full_chart_reading"
	}
	if strings.TrimSpace(req.Topic) != "" && req.Topic != "general" {
		return "topic_reading"
	}
	return "full_chart_reading"
}

func analysisMode(req analyzeQuery) string {
	return AnalysisMode(req)
}

func questionRequestsFollowUp(question string) bool {
	return containsAny(question, []string{"[follow_up]", "mode=follow_up", "follow-up", "follow up", "tiếp nối", "tiep noi"})
}

func questionRequestsReverseTiming(question string) bool {
	return containsAny(question, []string{
		"khi nào", "khi nao", "bao giờ", "bao gio", "năm nào", "nam nao", "đại vận nào", "dai van nao",
		"giai đoạn nào", "giai doan nao", "thời điểm", "thoi diem", "when", "which year", "which period", "which month", "which day",
	})
}

func questionRequestsKnowledge(question string) bool {
	return containsAny(question, []string{
		"là gì", "la gi", "ý nghĩa", "y nghia", "giải thích", "giai thich", "meaning", "what is", "how to interpret", "ảnh hưởng sao", "anh huong sao",
	})
}

func questionMentionsPalace(question string) bool {
	return containsAny(question, []string{
		"cung mệnh", "cung menh", "cung phụ mẫu", "cung phu mau", "cung phúc đức", "cung phuc duc", "cung điền trạch", "cung dien trach", "cung quan lộc", "cung quan loc", "cung nô bộc", "cung no boc", "cung thiên di", "cung thien di", "cung tật ách", "cung tat ach", "cung tài bạch", "cung tai bach", "cung tử tức", "cung tu tuc", "cung phu thê", "cung phu the", "cung huynh đệ", "cung huynh de",
		"self palace", "career palace", "wealth palace", "spouse palace", "health palace", "parents palace", "property palace", "friends palace", "travel palace", "children palace", "siblings palace", "fortune palace",
	})
}

func questionRequestsFullChart(question string) bool {
	return containsAny(question, []string{
		"luận toàn bộ", "luan toan bo", "toàn bộ lá số", "toan bo la so", "tổng quan đầy đủ", "tong quan day du",
		"luận 12 cung", "luan 12 cung", "luận giải toàn lá số", "luan giai toan la so", "toàn lá số tổng quát", "toan la so tong quat",
		"toàn lá số", "toan la so", "full chart", "full lá số", "full la so", "tổng luận", "tong luan",
	})
}

func containsAny(haystack string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(haystack, needle) {
			return true
		}
	}
	return false
}

func analysisOutputHeadings(entity string, t project.TimeCoord, mode string) string {
	year := t.Year
	yearLabel := strconv.Itoa(year)
	if year <= 0 {
		yearLabel = "nguyên cục"
	}
	timeHeadingLabel := "năm " + yearLabel
	if year <= 0 {
		timeHeadingLabel = "thời điểm được hỏi"
	}
	timedLayerLabel := "Đại vận, Lưu niên và Tiểu hạn"
	if t.Month != 0 {
		timedLayerLabel = "Đại vận, Lưu niên, Tiểu hạn và Lưu Nguyệt"
	}
	if t.Day != 0 {
		timedLayerLabel = "Đại vận, Lưu niên, Tiểu hạn, Lưu Nguyệt và Nhật Hạn"
	}
	if t.Hour != 0 {
		timedLayerLabel += " (kèm kiểm tra lớp giờ nếu được hỗ trợ)"
	}
	if mode == "reverse_timing_search" {
		return strings.Join([]string{
			"## 1. Kết luận nhanh về thời điểm",
			"## 2. Nền nguyên cục của chủ đề",
			"## 3. Tiêu chí tìm vận",
			"## 4. Các giai đoạn ứng viên",
			"## 5. Điểm làm mạnh và điểm làm yếu",
			"## 6. Khuyến nghị thực tế",
		}, "\n")
	}
	if strings.HasPrefix(entity, "palace:") {
		if year <= 0 {
			return strings.Join([]string{
				"## 1. Kết luận nhanh về cung đang chọn",
				"## 2. Cung, tam phương và đối cung",
				"## 3. Cách cục/phá cách nguyên cục liên quan",
				"## 4. Tứ Hóa Phi Tinh nguyên cục tác động vào cung",
				"## 5. Khuyến nghị thực tế",
			}, "\n")
		}
		return strings.Join([]string{
			"## 1. Kết luận nhanh về cung đang chọn",
			"## 2. Cung, tam phương và đối cung",
			"## 3. Cách cục/phá cách liên quan",
			"## 4. Tứ Hóa Phi Tinh tác động vào cung",
			"## 5. Lưu niên, L. Thái Tuế và lưu tinh năm " + yearLabel,
			"## 6. Khuyến nghị thực tế",
		}, "\n")
	}
	if strings.HasPrefix(entity, "pattern:") {
		if year <= 0 {
			return strings.Join([]string{
				"## 1. Kết luận về cách cục",
				"## 2. Chứng cứ lập cách và phá cách",
				"## 3. Tứ Hóa nguyên cục và cung liên quan",
				"## 4. Cách dùng và điều cần tránh",
			}, "\n")
		}
		return strings.Join([]string{
			"## 1. Kết luận về cách cục",
			"## 2. Chứng cứ lập cách và phá cách",
			"## 3. Tứ Hóa, lưu tinh và lưu cách kích hoạt",
			"## 4. Ứng vào năm " + yearLabel,
			"## 5. Cách dùng và điều cần tránh",
		}, "\n")
	}
	if strings.HasPrefix(entity, "phi_hoa:") {
		if year <= 0 {
			return strings.Join([]string{
				"## 1. Kết luận nhanh về nhóm Phi Hóa",
				"## 2. Bảng tuyến Phi Hóa nguyên cục",
				"## 3. Cơ chế nhập cung và sao nhận hóa",
				"## 4. Liên hệ cách cục và tam phương tứ chính",
				"## 5. Khuyến nghị thực tế",
			}, "\n")
		}
		return strings.Join([]string{
			"## 1. Kết luận nhanh về nhóm Phi Hóa",
			"## 2. Bảng tuyến Phi Hóa",
			"## 3. Cơ chế nhập cung và sao nhận hóa",
			"## 4. Liên hệ cách cục, lưu tinh và L. Thái Tuế",
			"## 5. Khuyến nghị thực tế",
		}, "\n")
	}
	if mode == "topic_reading" {
		return strings.Join([]string{
			"## 1. Kết luận thẳng về chủ đề",
			"## 2. Nền nguyên cục liên quan",
			"## 3. Cung trọng tâm, tam phương và đối cung",
			"## 4. Cách cục và Tứ Hóa liên quan",
			"## 5. Khuyến nghị thực tế",
		}, "\n")
	}
	if mode == "timed_reading" {
		return strings.Join([]string{
			"## 1. Nhận định thẳng cho " + timeHeadingLabel,
			"## 2. Nền nguyên cục của chủ đề",
			"## 3. Đại vận hiện tại",
			"## 4. Lưu niên và L. Thái Tuế " + timeHeadingLabel,
			"## 5. " + timedLayerLabel + ", lưu tinh và cơ chế Phi Hóa",
			"## 6. Khuyến nghị thực tế",
			"## 7. Kết luận cuối",
		}, "\n")
	}
	if year <= 0 {
		return strings.Join([]string{
			"## 1. Nhận định thẳng",
			"## 2. Cấu trúc gốc và cách cục",
			"## 3. Luận 12 cung nguyên cục: Tam phương, cách cục và Tứ Hóa",
			"## 4. Luận từng Đại vận",
			"## 5. Hạn Tử, sức khỏe và cửa vận nổi bật",
			"## 6. Chấm điểm từng mảng",
			"## 7. Lời khuyên thực tế",
			"## 8. Kết luận cuối",
		}, "\n")
	}
	return strings.Join([]string{
		"## 1. Nhận định thẳng",
		"## 2. Cấu trúc gốc và cách cục",
		"## 3. Luận 12 cung nguyên cục: Tam phương, cách cục và Tứ Hóa",
		"## 4. Vận hạn: " + timedLayerLabel + " " + yearLabel,
		"### 4.1 Đại vận hiện tại",
		"### 4.2 Tiểu hạn: trọng tâm sự kiện",
		"### 4.3 Lưu niên: kết quả và chủ đề năm " + yearLabel,
		"## 5. Chấm điểm từng mảng",
		"## 6. Lời khuyên thực tế",
		"## 7. Kết luận cuối",
	}, "\n")
}

func representativeHour(branch canon.Branch) int {
	if branch == canon.BranchTy {
		return 0
	}
	return int(branch)*2 - 1
}
