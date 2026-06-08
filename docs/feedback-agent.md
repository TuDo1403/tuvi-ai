Your diagnosis is right. The current agent has tool discipline, but it does not yet have a strong analysis contract.

Right now the prompt tells the agent:

use tools, validate, separate layers, use Tam Hợp 80%, Phi Tinh 20%

But it does not force the agent to:

first understand the person, then map the question to the right palace/layer, then descend from whole chart → topic palace → relations → patterns → Phi Hóa → timing → advice.

That is the missing structure.

I inspected the uploaded prompt.go and server.go. There are also a few tool/API issues behind the behavior you observed.

1. Main problems in the current setup

Problem 1: No mandatory “person model”

Your current baseline requires:

overview
Mệnh
Mệnh-Tài-Quan-Di
Cung Thân
Phúc Đức
major supporters/blockers

That is good, but it misses Tật Ách as a required personality layer.

For Tử Vi reading, especially human-style reading:

* Mệnh = visible personality, destiny shell, basic disposition.
* Thân = mature behavior, where life concretizes.
* Tật Ách = inner emotional nature, stress pattern, hidden impulses, fear/attachment style, body-mind weakness.
* Phúc Đức = inner root, inherited emotional pattern, resilience, spiritual/mental base.
* Tài/Quan/Di = how the person acts in money, work, and outside-world opportunity.

Your reading_context.get currently builds root_context with:

"menh_tai_quan_di"
"than"
"phuc_duc"

but not a full Tật Ách context. So the model is not reliably given the material to analyze inner nature.

Prompt alone can help, but the best fix is: add Tật Ách to the root context bundle or force an extra palace_context.get role=health whenever the reading involves personality, emotions, psychology, health, relationship, career stress, or full chart reading.

⸻

Problem 2: Time granularity is not explicit enough

Your current TimedModePrompt says:

Đại vận → Lưu niên → L. Thái Tuế → Tiểu hạn → flowing stars → Phi Hóa

But it does not say:

* when the user asks for a month, include Lưu Nguyệt;
* when the user asks for a day, include Nhật Hạn;
* when the user asks for an hour, include Thời Hạn / hourly layer if supported;
* when the user says “today”, “this month”, “now”, resolve current timestamp first.

In server.go, time_layers.get does return monthly and daily layers, but only when these fields are passed:

if t.Month != 0 {
    monthly = ...
}
if t.Day != 0 {
    daily = ...
}

So the agent must be explicitly instructed:

Do not stop at annual analysis when the user asks for month/day. Pass time.year + time.month + time.day accordingly.

⸻

Problem 3: Current timestamp → lunar date is not safely solved by prompt

Your timeArgs currently has:

type timeArgs struct {
    Year  int `json:"year"`
    Month int `json:"month"`
    Day   int `json:"day"`
    Hour  int `json:"hour"`
}

There is no:

calendar: solar | lunar
timezone
minute
leap_month

So the agent cannot reliably know whether time.month/day should be solar or lunar, and it cannot safely convert “today” into the correct Tử Vi projection coordinate unless another deterministic calendar tool exists.

Prompt should say:

Never guess lunar date conversion. Use a calendar conversion tool. If unavailable, ask for exact lunar date/time or state that exact monthly/daily timing requires conversion.

But the better engineering fix is to expose a tool like:

calendar.resolve

or extend time_layers.get so it accepts solar/current time and returns the correct projection coordinate.

⸻

Problem 4: Pattern reading lacks “what the pattern means”

Your PatternModePrompt says:

For each pattern, explain focus palace, relation lens, required stars/conditions, phá cách/modifiers, classification...

That is close, but not strong enough. The agent still may say:

There is pattern X, it supports career.

Instead, every pattern needs this structure:

1. What the pattern is.
2. Why it exists in this chart.
3. Which palace/topic it affects.
4. Whether it supports, blocks, or modifies.
5. What it looks like in real life.
6. What weakens or breaks it.
7. Whether timing layers activate it.

No pattern name should appear without explanation.

⸻

Problem 5: Mode prompts are too separate

This is the biggest design issue.

Your current modes are:

full_chart_reading
palace_reading
topic_reading
timed_reading
pattern_reading
phi_hoa_reading
...

But each mode is too independent. For example, a palace_reading can jump directly into that palace without rebuilding the person model. A timed_reading can jump into the year without first understanding whether the natal chart supports the topic.

You need a universal analysis pipeline that all modes inherit.

The mode should change the depth and output, not skip the foundation.

⸻

2. Better scalable prompt architecture

Do not make one giant prompt. Structure it as layers:

1. Identity / doctrine
2. Request planner
3. Universal analysis pipeline
4. Person model requirement
5. Tool-use policy
6. Mode-specific workflows
7. Pattern explanation contract
8. Time granularity contract
9. Renderer contract
10. Validator contract

The important part is that every answer follows this internal path:

Question
→ classify request
→ identify topic/palace/time granularity
→ build or reuse person model
→ inspect root structure
→ inspect topic palace
→ inspect relations
→ inspect patterns
→ inspect Phi Hóa
→ inspect time layers if requested
→ synthesize
→ render answer

The final answer should not expose all internal steps, but the visible structure should show the reader that the analysis moved from big picture to detail.

⸻

3. Add this request planner prompt

Add this after your AnalyzerModeRouterPrompt.

const AnalyzerRequestPlannerPrompt = `Request planner:
Before using tools or drafting the answer, create an internal RequestPlan. Do not print it.
RequestPlan fields:
- mode: general_overview | full_chart_reading | palace_reading | topic_reading | timed_reading | reverse_timing_search | pattern_reading | phi_hoa_reading | knowledge_question | follow_up | challenge_or_correction
- user_question_summary
- requested_output_depth: brief | normal | detailed
- target_topic: career | wealth | relationship | health | family | property | travel | children | friends | study | character | general | unknown
- primary_palace_roles
- secondary_palace_roles
- requires_person_model: true/false
- requires_topic_palace: true/false
- requires_patterns: true/false
- requires_phi_hoa: true/false
- requires_time: true/false
- time_granularity: none | major_cycle | year | month | day | hour | range | reverse
- time_reference_type: explicit | relative_current | missing | none
- missing_user_inputs
- required_tool_contexts
- required_output_sections
Routing rules:
- Full chart questions require person model, Mệnh-Tài-Quan-Di, Thân, Phúc, Tật, 12 palaces, patterns, and recommendations.
- Personality/character/emotion questions require Mệnh, Tật Ách, Thân, Phúc Đức, and Mệnh-Tài-Quan-Di.
- Specific palace questions require person model first, then target palace, tam phương tứ chính, opposition, nhị hợp/flanking if relevant, patterns, and Phi Hóa.
- Topic questions require person model first, then topic palace mapping, then topic palace analysis, then relationships, patterns, Phi Hóa, and recommendation.
- Time questions require natal promise first, then Đại vận, Lưu niên, Tiểu hạn, and smaller layers according to requested granularity.
- Month questions require Lưu Nguyệt.
- Day questions require Nhật Hạn.
- Hour questions require hourly layer if the tool supports it.
- Reverse timing questions require timeline.search, not manual year-by-year guessing.
- Knowledge questions may use knowledge.search without full chart context unless the user asks to apply it to a chart.
Never answer a topic directly from one palace or one star alone.`

⸻

4. Add a mandatory person model

This is the most important fix for the behavior you observed.

const AnalyzerPersonModelPrompt = `Person model requirement:
For any chart-based reading, build an internal PersonModel before topic interpretation. Do not always print the full PersonModel, but use it to guide every conclusion.
Required PersonModel components:
1. Mệnh:
   - visible personality
   - baseline temperament
   - life posture
   - strengths and weaknesses
   - how the native reacts to opportunity and pressure
2. Tật Ách:
   - inner emotional nature
   - hidden stress pattern
   - instinctive reactions
   - body-mind vulnerabilities
   - compulsions, fears, attachments, or private habits
   - do not treat Tật Ách as literal illness unless the question is health-related
3. Cung Thân:
   - mature life direction
   - where the person acts most strongly after growth
   - what life area becomes central
4. Phúc Đức:
   - emotional root
   - inherited/family mental pattern
   - resilience
   - inner support or inner blockage
5. Mệnh-Tài-Quan-Di:
   - how the person turns character into work, money, and outside-world opportunity
PersonModel synthesis must answer:
- What kind of person is this?
- What do they naturally seek?
- What pressures distort their decisions?
- What environment makes them perform better?
- What kind of advice fits their nature?
For full chart readings, print a dedicated section:
"Chân dung tính cách và nội tâm".
For specific questions, print only a short anchor paragraph:
"Vì nền Mệnh/Tật/Thân của lá số này là..., nên khi xét vấn đề này cần chú ý..."
`

This forces the agent to analyze character, emotion, and inner nature instead of only career/money structures.

⸻

5. Update baseline requirement

Change your current baseline block from this:

Baseline requirement for a new chart:
- overview
- Mệnh
- Mệnh-Tài-Quan-Di through tam phương tứ chính of Mệnh
- Cung Thân
- Phúc Đức
- major chart-wide supporters/blockers

to this:

Baseline requirement for a new chart:
- overview
- Mệnh palace context
- Tật Ách palace context
- Mệnh-Tài-Quan-Di through tam phương tứ chính of Mệnh
- Cung Thân
- Phúc Đức
- major chart-wide supporters/blockers
- major deterministic patterns
- natal Tứ Hóa / Phi Hóa map when available
The baseline must produce a PersonModel before any topic reading.

Also update reading_context.get if possible so root_context includes actual context for Tật Ách, not only references.

Recommended server-side addition:

rootContext := map[string]any{
    "menh_tai_quan_di": overview.CoreSets.MenhTaiQuanDi,
    "than":             overview.CoreSets.Than,
    "phuc_duc":         overview.CoreSets.Fortune,
    "tat_ach":          healthPalaceContext,
    "self":             selfPalaceContext,
}

⸻

6. Add a universal big-picture-to-detail pipeline

This should be inherited by every mode.

const AnalyzerUniversalPipelinePrompt = `Universal analysis pipeline:
Every chart-based answer must descend from whole to detail.
Internal order:
1. Re-anchor chart and request mode.
2. Build or reuse PersonModel:
   Mệnh → Tật Ách → Thân → Phúc Đức → Mệnh-Tài-Quan-Di.
3. Identify the question's target palace or palaces.
4. Inspect the target palace itself.
5. Inspect tam phương tứ chính and opposition.
6. Inspect nhị hợp, flanking, and adjacency only when relevant.
7. Inspect deterministic patterns affecting the topic.
8. Inspect Phi Hóa/Phi Tinh:
   source palace/stem → hóa → transformed star → target palace → effect.
9. If timing is requested:
   natal promise → Đại vận → Lưu niên → Tiểu hạn → Lưu Nguyệt → Nhật Hạn → hourly layer, according to granularity.
10. Resolve contradictions:
   natal > Đại vận > Lưu niên > Tiểu hạn > smaller layers.
11. Synthesize into:
   conclusion → evidence → reasoning → real-life manifestation → recommendation.
Final answer must visibly show the descent:
- first the person/chart nature,
- then the specific palace/topic,
- then mechanisms and timing,
- then advice.
Do not produce isolated star commentary.`

This is the core scalable structure.

⸻

7. Add a better tool-use matrix

Your current tool rules are okay, but they do not map cleanly to request types. Add this.

const AnalyzerToolUseMatrixPrompt = `Tool-use matrix:
General overview:
- Use reading_context.get mode=general_overview.
- Ensure PersonModel is available.
- If Tật Ách context is missing, call palace_context.get role=health.
- Use pattern.match scope=natal when major patterns matter.
- Do not use time_layers unless time is explicitly requested.
Full chart reading:
- Use reading_context.get mode=full_chart_reading.
- Ensure all 12 palaces are available.
- Ensure Mệnh and Tật Ách are analyzed as character/inner-nature anchors.
- Use pattern.match scope=natal.
- Use transforms.get source=natal or all when Phi Hóa is requested.
- Do not include Đại vận/Lưu niên unless the user asks for timing.
Specific palace reading:
- Use or build PersonModel first.
- Use palace_context.get for the selected palace with include_phi_hoa=true.
- Use viewing_set.get or palace_context viewing_set before Tam Hợp claims.
- Use pattern.match with topic or palace role.
- Use transforms.get source=palace_stem or all when Phi Hóa matters.
- Compare the target palace with Mệnh, Tật Ách, Thân, and Phúc Đức where relevant.
Topic reading:
- Map topic to primary and secondary palaces.
- Use PersonModel first.
- Use palace_context.get for primary topic palace.
- Use secondary palace context only when the topic requires it.
- Use patterns and Phi Hóa only when they explain the mechanism.
- Do not expand into all 12 palaces unless requested.
Knowledge question:
- Use knowledge.search first.
- If the user asks to apply the concept to a chart, locate the relevant palaces/stars/patterns with entity.search, pattern.match, or palace_context.get.
- Explain definition, conditions, effect, modifiers, and application.
- Do not force a full chart reading.
Timed reading:
- Use PersonModel and natal promise first.
- Use time_layers.get with the exact requested granularity.
- Use transforms.get source=all or relevant time source.
- Use pattern.match scope=time or natal_and_time when timing activates patterns.
- For month/day/hour requests, do not stop at annual layer.
Reverse timing:
- Use timeline.search.
- Search major cycles first for broad questions.
- Search years inside relevant cycles.
- If month/day reverse search is needed but timeline.search does not support that grain, state the limitation or use a small bounded search only when deterministic.
`

⸻

8. Add time granularity rules

This directly addresses your monthly/daily issue.

const AnalyzerTimeGranularityPrompt = `Time granularity rules:
When a user asks about timing, determine the smallest requested time unit.
Examples:
- "Năm 2026 thế nào?" => year granularity.
- "Tháng 6/2026 thế nào?" => month granularity.
- "Ngày 12/6/2026 thế nào?" => day granularity.
- "Hôm nay thế nào?" => day granularity with relative current date resolution.
- "Giờ này có tốt không?" => hour granularity.
- "Khi nào cưới?" => reverse timing search.
Required layers by granularity:
- year: natal promise → Đại vận → Lưu niên → Tiểu hạn → annual flowing stars → annual Phi Hóa.
- month: all year layers + Lưu Nguyệt.
- day: all month layers + Nhật Hạn.
- hour: all day layers + hourly layer if supported.
Do not answer a month question with only Đại vận/Lưu niên.
Do not answer a day question with only Đại vận/Lưu niên/Tiểu hạn.
Do not answer "today", "this month", "now", or "current" by guessing the lunar date.
Relative/current date handling:
- Resolve current Gregorian timestamp, timezone, and calendar convention before calling time tools.
- Convert to the time coordinate expected by the chart engine using a deterministic calendar conversion tool.
- If no conversion tool is available, ask for the exact lunar date/time or clearly state that exact Lưu Nguyệt/Nhật Hạn cannot be computed reliably.
Layer discipline:
- Smaller layers refine timing only.
- They do not override natal structure or Đại vận.
`

⸻

9. Add a calendar tool or extend time schema

Prompt alone will not reliably solve current timestamp → lunar conversion.

I would add this MCP tool.

calendar.resolve

Suggested input:

{
  "mode": "current | solar | lunar | relative",
  "timezone": "Asia/Ho_Chi_Minh",
  "calendar": "solar",
  "year": 2026,
  "month": 6,
  "day": 8,
  "hour": 15,
  "minute": 30,
  "leap_month": false,
  "relative": "today"
}

Suggested output:

{
  "solar": {
    "year": 2026,
    "month": 6,
    "day": 8,
    "hour": 15,
    "minute": 30,
    "timezone": "Asia/Ho_Chi_Minh"
  },
  "lunar": {
    "year": 2026,
    "month": 4,
    "day": 23,
    "leap_month": false
  },
  "can_chi": {
    "year": "Bính Ngọ",
    "month": "...",
    "day": "...",
    "hour": "..."
  },
  "projection_time": {
    "year": 2026,
    "month": 4,
    "day": 23,
    "hour": 15
  },
  "granularity": "day"
}

Then the prompt can say:

For relative/current time questions, call calendar.resolve first, then pass projection_time into time_layers.get/view.get.

Also consider extending timeArgs:

type timeArgs struct {
    Calendar  string `json:"calendar"`  // solar | lunar | engine_coord
    Timezone  string `json:"timezone"`
    Year      int    `json:"year"`
    Month     int    `json:"month"`
    Day       int    `json:"day"`
    Hour      int    `json:"hour"`
    Minute    int    `json:"minute"`
    LeapMonth bool   `json:"leap_month"`
}

Right now timeArgs cannot tell the model whether the projected month/day is solar or lunar. That ambiguity will keep causing mistakes.

⸻

10. Add monthly/day support to reverse search

Your timeline.search schema currently exposes:

"grain": enum ["major_cycle", "year"]

But your parser can understand layers like:

monthly
daily
hourly

So the system has partial lower-layer concepts, but reverse search cannot use them as search grains.

Add:

"grain": enum ["major_cycle", "year", "month", "day", "hour"]

Then add range fields such as:

from_month
to_month
from_day
to_day

or allow nested time ranges:

{
  "range": {
    "mode": "date",
    "from": {"year": 2026, "month": 1, "day": 1},
    "to": {"year": 2026, "month": 12, "day": 30}
  }
}

Without this, a question like:

“Which month in 2026 is best for changing job?”

cannot be answered systematically by timeline.search. The agent will either skip monthly analysis or manually loop, which your prompt currently discourages.

⸻

11. Add a pattern explanation contract

Replace your current PatternModePrompt with this stronger version.

const PatternModePrompt = `Mode: pattern_reading.
Use pattern.match and knowledge.search when available.
A pattern must never be mentioned by name only.
For every pattern, explain:
1. Định nghĩa:
   - What the pattern means in plain language.
   - What kind of star/palace relationship creates it.
2. Chứng cứ trong lá số:
   - Which palace is the focus.
   - Which stars/markers/relations satisfy the pattern.
   - Whether it is natal, time-based, or natal_and_time.
3. Phân loại:
   - support | blockage | modifier.
   - Explain why it is classified that way.
4. Tác động thực tế:
   - What it does to character, career, wealth, relationship, health, or the asked topic.
   - Translate the pattern into human behavior and life situations.
5. Phá cách / yếu tố làm lệch:
   - Tuần/Triệt.
   - sát tinh/cát tinh concentration.
   - weak brightness.
   - conflicting Phi Hóa.
   - bad timing activation.
6. Kích hoạt theo vận:
   - Whether Đại vận/Lưu niên/Lưu Nguyệt/Nhật Hạn activates it, only if time is requested.
7. Kết luận:
   - How much weight the pattern deserves.
   - What the native should do with it.
Do not treat a pattern as destiny by itself.
A pattern modifies the full chart; it does not replace Mệnh, Thân, Phúc, Mệnh-Tài-Quan-Di, or the topic palace.`

⸻

12. Add mode workflows that inherit the universal pipeline

Full chart reading

const FullChartModePrompt = `Mode: full_chart_reading.
Use natal/core evidence unless the user explicitly asks for timing.
Required output structure:
1. Nhận định thẳng
- Dominant chart structure.
- Strongest advantage.
- Biggest blocker.
- Life strategy.
2. Chân dung tính cách và nội tâm
Analyze:
- Mệnh: visible personality and life posture.
- Tật Ách: inner emotion, stress pattern, hidden nature, body-mind tendencies.
- Thân: mature direction and where life becomes concrete.
- Phúc Đức: emotional/root support.
- Synthesize into a human portrait.
3. Tam hợp Mệnh-Tài-Quan-Di
Explain:
- how the person acts,
- how they work,
- how they earn,
- where outside opportunity comes from,
- what environment suits them.
4. Luận 12 cung nguyên cục
For each palace:
- Kết luận ngắn.
- Chứng cứ.
- Suy luận human-style.
- Strength/weakness.
- Practical advice.
Do not mechanically list stars.
5. Cách cục và phá cách trọng điểm
For each major pattern:
- definition,
- evidence,
- effect,
- modifier,
- real-life meaning.
6. Tứ Hóa / Phi Tinh nguyên cục
Use table:
| Nguồn | Hóa | Sao | Nhập cung | Cơ chế thực tế |
Explain mechanism, not raw lines.
7. Tổng kết điểm mạnh/yếu
Use a scoring or ranking table.
8. Lời khuyên thực tế
Give concrete recommendations mapped to chart evidence.
9. Kết luận cuối
One direct synthesis paragraph.
Do not include Đại vận/Lưu niên unless explicitly requested.`

⸻

Specific palace reading

const PalaceModePrompt = `Mode: palace_reading.
Required analysis order:
1. Nền người trước khi xét cung
Briefly summarize relevant PersonModel:
- Mệnh
- Tật Ách
- Thân
- Phúc Đức
Only include what matters to the selected palace.
2. Kết luận thẳng về cung được hỏi
Give the direct answer first.
3. Cung tọa thủ
Analyze:
- chính tinh,
- phụ tinh,
- cát/sát tinh,
- Tuần/Triệt,
- markers,
- brightness.
4. Tam phương tứ chính và đối cung
Explain how supporting/opposing palaces modify the palace.
5. Quan hệ phụ
Use nhị hợp/flanking only when it changes the reading.
6. Cách cục liên quan
Explain pattern definition, evidence, and effect.
7. Phi Hóa/Phi Tinh
Explain outgoing and incoming mechanisms:
source palace/stem → hóa → star → target palace → practical effect.
8. Đánh giá thực tế
Explain how this palace manifests in life.
9. Khuyến nghị
Concrete advice.
Do not read the palace from its star list alone.
Do not include timing unless requested.`

⸻

Topic reading

const TopicModePrompt = `Mode: topic_reading.
Required analysis order:
1. Map the topic
Identify primary and secondary palaces.
Examples:
- career: Quan Lộc primary; Mệnh, Thân, Tài, Di, Nô as modifiers.
- wealth: Tài Bạch primary; Quan, Điền, Phúc, Nô as modifiers.
- relationship: Phu Thê primary; Mệnh, Phúc, Tật, Nô, Tử as modifiers.
- health/emotion: Tật Ách primary; Mệnh, Phúc, Thân as modifiers.
- family/parents: Phụ Mẫu primary; Phúc, Điền, Mệnh as modifiers.
2. Understand the person
Summarize relevant PersonModel before judging the topic.
3. Analyze natal promise
Use target palace, tam phương tứ chính, opposition, Mệnh, Thân, Phúc.
4. Analyze patterns
Only patterns relevant to the topic.
5. Analyze Phi Hóa mechanism
Explain how Lộc/Quyền/Khoa/Kỵ flows into or out of the topic.
6. Synthesize
State:
- what is strong,
- what is weak,
- where opportunity comes from,
- where risk comes from,
- what the person should do.
Do not expand into all 12 palaces unless explicitly requested.
Do not use time layers unless explicitly requested.`

⸻

Knowledge question

Add a new mode. Your current router does not have this explicitly.

const KnowledgeModePrompt = `Mode: knowledge_question.
Use this when the user asks:
- "sao X là gì?"
- "cách cục X nghĩa là gì?"
- "bộ sao X ảnh hưởng sao?"
- "how to interpret..."
- "what does this pattern mean?"
Required answer structure:
1. Định nghĩa ngắn
Explain the concept in plain language.
2. Điều kiện hình thành
Explain what placements, stars, palaces, relations, or transforms create it.
3. Tác dụng
Explain what it usually affects:
- character,
- career,
- money,
- relationship,
- health,
- family,
- timing.
4. Yếu tố làm mạnh/yếu
Explain:
- miếu/vượng/đắc/hãm,
- Tam Hợp support,
- Tuần/Triệt,
- sát/cát tinh,
- Phi Hóa,
- Đại vận/Lưu niên activation.
5. Khi áp vào lá số cụ thể
If a chart is present, locate the palace/pattern using tools and explain the actual effect.
If no chart is present, keep it as general doctrine.
6. Lưu ý
Do not make deterministic claims from the concept alone.`

Router update:

If the question asks "là gì", "ý nghĩa", "giải thích", "meaning", "what is", "how to interpret", route to knowledge_question unless the user clearly asks for full chart or timing.

⸻

Timed reading

const TimedModePrompt = `Mode: timed_reading.
Required order:
1. Xác định câu hỏi và tiêu chí
- What topic is being timed?
- What should be searched for?
- What should be avoided?
- What time granularity is requested?
2. Nền nguyên cục
Before timing, establish natal promise:
- PersonModel.
- Topic palace.
- Topic tam phương tứ chính.
- Topic patterns.
- Natal Phi Hóa relevant to topic.
3. Đại vận
Explain the 10-year environment.
State whether it supports or blocks the topic.
4. Lưu niên
Explain the annual activation.
Include Lưu Thái Tuế and annual flowing stars.
5. Tiểu hạn
Explain yearly event focus.
Do not let Tiểu hạn override natal/Đại vận.
6. Lưu Nguyệt
Required if the question asks about a month.
7. Nhật Hạn
Required if the question asks about a day/today/specific date.
8. Hourly layer
Required if the question asks about a specific hour and the tool supports it.
9. Tứ Hóa Phi Tinh timing mechanism
Explain:
source layer → source stem → hóa → star → target palace → practical mechanism.
10. Kết luận thực tế
Give:
- opportunity,
- risk,
- what to do,
- what to avoid,
- confidence.
Do not answer a month/day/hour question with year-level evidence only.
Do not predict a major event from small layers if natal and Đại vận do not support it.`

⸻

13. Add “timing criteria planner”

This helps the agent “determine what to search for and avoid”.

const AnalyzerTimingCriteriaPrompt = `Timing criteria planner:
For any timed or reverse-timing question, create internal criteria before using timing tools.
For each topic, define:
1. Support indicators:
- Lộc/Quyền/Khoa entering the topic palace or its tam phương.
- Topic palace supported by Đại vận.
- Benefics or strong chính tinh activating topic.
- Patterns classified as support.
- Phi Hóa convergence toward the topic.
2. Pressure indicators:
- Kỵ entering the topic palace or its tam phương.
- Không/Kiếp/Kình/Đà/Hỏa/Linh/Bạch Hổ/Tang/Hao heavily activating topic.
- Tuần/Triệt blocking the active palace.
- Patterns classified as blockage.
- Contradiction between natal promise and time activation.
3. Disqualifiers:
- Small-layer signal without natal/Đại vận support.
- Isolated star activation.
- Conflicting Phi Hóa without convergence.
- User asks exact timing but required time coordinate is missing.
When using timeline.search:
- Search broad cycles first for broad questions.
- Then search years.
- Search month/day only if the tool supports that grain or the range is small and explicit.
- Return ranked windows, not guaranteed outcomes.`

⸻

14. Renderer: show structure without exposing internal chain-of-thought

You want the reader to see systematic reasoning, but you should not force the model to reveal hidden chain-of-thought. Force it to show evidence trail instead.

Use this renderer.

const AnalyzerRendererV2Prompt = `Final answer renderer:
The final answer must be a polished Vietnamese Tử Vi reading.
Never expose:
- tool calls,
- memory actions,
- validation status,
- chart_id,
- build_hash,
- engine version,
- baseline labels,
- internal RequestPlan,
- hidden reasoning.
But the final answer must show the analytical path through structured sections.
For every important claim, use:
1. Kết luận
2. Chứng cứ
3. Suy luận
4. Biểu hiện thực tế
5. Khuyến nghị
Do not mechanically list stars.
Translate star/cung/cách-cục/Phi Hóa combinations into human language.
Required style:
- Direct.
- Practical.
- Specific.
- No vague filler.
- No fatalistic certainty.
- Use "dễ", "có xu hướng", "khả năng cao", "nên", "không nên".
For full readings:
- Include "Chân dung tính cách và nội tâm".
- Include Mệnh and Tật Ách.
- Include concrete recommendations.
For palace/topic readings:
- Start with a short person/chart anchor.
- Then go into the specific palace/topic.
- Do not repeat the whole chart.
For timed readings:
- Label layers clearly:
  Nguyên cục → Đại vận → Lưu niên → Tiểu hạn → Lưu Nguyệt → Nhật Hạn.
- Only include smaller layers if requested.
- End with opportunities, risks, and practical action.
For pattern readings:
- Never mention a pattern without explaining what it is and how it affects the chart.
Final answer should make the reader feel:
- the agent understood the native first,
- then understood the question,
- then used the correct palace/layer/tools,
- then gave a grounded conclusion.`

⸻

15. Improve validator coverage

Your current analysis.validate is too shallow. It mostly checks:

* missing required refs,
* layer mixing words,
* fatalistic wording,
* no evidence refs.

It will not reliably catch:

* missing Tật Ách in personality reading,
* month question answered without Lưu Nguyệt,
* day question answered without Nhật Hạn,
* pattern mentioned without definition,
* topic question answered without PersonModel,
* palace question answered from star list only.

Add validator rules like this.

const ValidatorPrompt = `You are the validator for a Tử Vi analysis.
Fail or warn if:
General evidence:
1. It invents stars, palaces, brightness, markers, transforms, cycles, patterns, or relationships.
2. It makes a major claim from one isolated star.
3. It mixes natal, Đại vận, Lưu niên, Tiểu hạn, Lưu Nguyệt, Nhật Hạn, or hourly layers without labels.
4. It mentions tool calls, memory, chart_id, build_hash, validation, engine, or internal workflow.
5. It uses fatalistic or absolute wording.
6. It gives medical/legal/financial certainty.
Person model:
7. Full chart or character reading lacks Mệnh analysis.
8. Full chart or character/emotion reading lacks Tật Ách analysis.
9. Topic/palace reading lacks a short root/person anchor when chart context is available.
Palace/topic:
10. Palace reading lacks target palace context.
11. Palace reading lacks tam phương tứ chính or opposition.
12. Topic reading does not map the topic to primary/secondary palaces.
13. Topic reading ignores Mệnh/Thân/Phúc when they materially affect the topic.
Timing:
14. Year timing lacks Đại vận.
15. Year timing lacks Lưu niên.
16. Year timing lacks Tiểu hạn when yearly events are discussed.
17. Month timing lacks Lưu Nguyệt.
18. Day/today timing lacks Nhật Hạn.
19. Hour timing lacks hourly layer or states that hourly layer is unsupported.
20. Relative/current time question lacks deterministic date/calendar resolution.
Pattern:
21. Pattern reading mentions a pattern without definition.
22. Pattern reading lacks evidence for why the pattern exists.
23. Pattern reading lacks practical effect.
24. Pattern reading does not mention modifiers/breakers.
Phi Hóa:
25. Phi Hóa reading lists raw lines without mechanism.
26. Phi Hóa is treated as overriding Tam Hợp without convergence.
Return:
- status
- missing_checks
- unsupported_claims
- layer_mixing
- overclaims
- missing_sections
- suggested_corrections.`

Also add required coverage keys by mode:

full_chart_reading:
- root.menh
- root.tat_ach
- root.than
- root.phuc
- root.menh_tai_quan_di
- palaces.12
- patterns.natal
- recommendation
palace_reading:
- root.person_model
- topic.target_palace
- topic.viewing_set
- topic.opposition
- topic.patterns
- topic.phi_hoa
- recommendation
topic_reading:
- root.person_model
- topic.mapping
- topic.primary_palace
- topic.relations
- topic.patterns
- topic.phi_hoa
- recommendation
timed_reading.year:
- root.person_model
- topic.natal_promise
- time.major_cycle
- time.annual
- time.minor
- time.phi_hoa
timed_reading.month:
- all timed_reading.year checks
- time.monthly
timed_reading.day:
- all timed_reading.month checks
- time.daily
pattern_reading:
- pattern.definition
- pattern.evidence
- pattern.effect
- pattern.modifiers
- pattern.weight

⸻

16. Recommended Go assembly

Your current final system prompt is:

const AnalyzerSystemPrompt = AnalyzerBaseSystemPrompt + "\n\n" + AnalyzerModeRouterPrompt + "\n\n" + AnalyzerRendererPrompt

I would change it to:

const AnalyzerSystemPrompt =
    AnalyzerBaseSystemPrompt + "\n\n" +
    AnalyzerModeRouterPrompt + "\n\n" +
    AnalyzerRequestPlannerPrompt + "\n\n" +
    AnalyzerUniversalPipelinePrompt + "\n\n" +
    AnalyzerPersonModelPrompt + "\n\n" +
    AnalyzerToolUseMatrixPrompt + "\n\n" +
    AnalyzerTimeGranularityPrompt + "\n\n" +
    AnalyzerTimingCriteriaPrompt + "\n\n" +
    AnalyzerRendererV2Prompt

Then update ModeInstruction to include:

case "knowledge_question", "knowledge":
    return KnowledgeModePrompt

Also update classification for palace and knowledge questions. Your current classifier does not strongly detect palace questions. Add detection for:

cung mệnh
cung phụ mẫu
cung phúc đức
cung điền trạch
cung quan lộc
cung nô bộc
cung thiên di
cung tật ách
cung tài bạch
cung tử tức
cung phu thê
cung huynh đệ

and English equivalents:

self palace
career palace
wealth palace
spouse palace
health palace
parents palace
property palace
friends palace
travel palace
children palace
siblings palace
fortune palace

Route those to palace_reading.

⸻

17. Server-side changes I strongly recommend

Prompt fixes will help, but some observed behavior needs MCP/tool support.

Add Tật Ách to root reading context

Current root_context should become something like:

rootContext := map[string]any{
    "menh_tai_quan_di": overview.CoreSets.MenhTaiQuanDi,
    "than":             overview.CoreSets.Than,
    "phuc_duc":         overview.CoreSets.Fortune,
    "self_context":     selfContext,
    "health_context":   healthContext,
}

This directly fixes the missing personality/inner-nature issue.

Add calendar.resolve

This fixes current timestamp → lunar/time-coordinate conversion.

Without it, the model may hallucinate lunar date conversion.

Extend time_layers.get

Add:

Hourly *CyclePalaceDTO `json:"hourly,omitempty"`

and expose whether the provided time is solar/lunar/engine coordinate.

Extend timeline.search

Current grain:

major_cycle | year

Add:

month | day | hour

Otherwise reverse timing for “which month/day” will never be systematic.

Make validator deterministic for coverage

Right now the validator is mostly text/string-level. Add mode-aware required section validation so the draft fails when:

* personality reading lacks Tật Ách,
* month reading lacks monthly evidence,
* day reading lacks daily evidence,
* pattern reading lacks definition/effect,
* topic reading lacks topic-palace mapping.

⸻

18. The key concept: every answer needs a “root → topic → mechanism → timing → advice” contract

Use this as the mental model for the agent.

ROOT:
Who is this person?
Mệnh, Tật, Thân, Phúc, Mệnh-Tài-Quan-Di.
TOPIC:
What is being asked?
Which palace or palaces represent it?
STRUCTURE:
What does Tam Hợp say?
Target palace, tam phương, opposition, support/blockage.
MECHANISM:
What does Phi Hóa explain?
Where do Lộc/Quyền/Khoa/Kỵ come from and where do they land?
PATTERN:
Are there deterministic cách cục/phá cách?
What are they, what do they mean, what modifies them?
TIME:
Is timing requested?
Natal promise → Đại vận → Lưu niên → Tiểu hạn → Lưu Nguyệt → Nhật Hạn → hourly.
ADVICE:
What should the person do practically?
What should they push?
What should they avoid?

That structure scales to:

* full chart,
* palace-specific reading,
* topic-specific reading,
* knowledge question,
* pattern question,
* yearly/monthly/daily timing,
* reverse timing search.

The strong recommendation: do not only patch the renderer. Add the RequestPlan + PersonModel + TimeGranularity + PatternExplanation contracts. That is what will make the agent behave systematically instead of only producing a nicer-looking answer.