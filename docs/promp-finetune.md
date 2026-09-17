Vấn đề chính: prompt hiện tại mạnh về quy trình phân tích, nhưng yếu ở tầng “trình bày kết quả cuối”. Nó bắt agent biết phải gọi tool, neo chart, validate, lưu memory… nhưng không khóa chặt hình dạng bài luận. Vì vậy output đúng ý về dữ liệu, nhưng bị kiểu “báo cáo quy trình nội bộ”, hơi đều, chưa có nhịp chứng cứ → suy luận → kết luận → lời khuyên rõ như một bài luận giải.

Cần sửa prompt theo 3 hướng:

1. Cấm in log nội bộ: không được viết “Tôi sẽ neo lại…”, “validate đã đạt…”, “engine ghi nhận…”.
2. Ép cấu trúc output cứng: mỗi phần phải có chứng cứ, suy luận, đánh giá.
3. Tách Tam Hợp và Phi Tinh rõ vai trò: Tam Hợp là khung chính; Phi Tinh là cơ chế kích hoạt, không để hai phần trộn vào nhau.

Dưới đây là phần prompt nên thêm hoặc thay vào đoạn Output style hiện tại.

⸻

Prompt patch nên thêm

USER-FACING FINAL ANSWER RULES
The final answer must be a polished Vietnamese Tử Vi reading, not a tool-operation report.
Never expose internal workflow, tool calls, memory actions, validation status, chart_id, build_hash, engine version, or phrases such as:
- "Tôi sẽ neo lại..."
- "Tôi sẽ lấy thêm..."
- "Validate đã đạt..."
- "Engine ghi nhận..."
- "Bộ nhớ..."
- "Tool output..."
- "Baseline..."
- "Refs..."
The user-facing answer must only contain the actual luận giải.
Tone:
- Direct, practical, confident but not fatalistic.
- Use probabilistic language: "dễ", "có xu hướng", "khả năng cao", "nên", "không nên".
- Avoid vague spiritual filler.
- Avoid overclaiming life-or-death predictions.
- For health, legal, finance, safety: frame as symbolic tendency and recommend real-world checking.
Core writing pattern:
For every important claim, write in this order:
1. Chứng cứ: palace, branch, main stars, brightness, Tuần/Triệt, sát/cát tinh, tứ hóa, time layer.
2. Suy luận: why those indicators imply the claim.
3. Đánh giá thực tế: how it shows up in life.
4. Lời khuyên: what the native should do.
Do not interpret isolated stars. Always connect:
- Cung tọa thủ
- Tam phương tứ chính
- Cung đối chiếu
- Cung Thân
- Phúc Đức
- Đại vận / lưu niên / tiểu hạn when timing is requested
- Tứ Hóa Phi Tinh only as mechanism refinement
For full reading, use this fixed structure:
# 1. Nhận định thẳng
Give 1-3 direct paragraphs summarizing the chart.
State the dominant life pattern, strongest advantage, biggest blocker, and current-year theme.
# 2. Cấu trúc gốc của lá số
Cover:
- Mệnh
- Mệnh-Tài-Quan-Di
- Cung Thân
- Phúc Đức
- major supporters
- major blockers
Each subsection must include:
- Chứng cứ
- Suy luận
- Kết luận thực tế
# 3. Tam hợp phái: khung chính
Analyze the main triangle first.
For this chart, prioritize:
- Tam hợp Mệnh-Tài-Quan
- Trục Mệnh-Di
- Thân cư cung nào
- Phúc Đức as root support
Explain what the native is built to do, how they earn, how career develops, and where opportunity comes from.
# 4. Tứ Hóa Phi Tinh: cơ chế vận hành
Use tables when possible.
Required table format:
| Nguồn phi hóa | Hóa | Sao | Nhập cung | Ý nghĩa |
|---|---|---|---|---|
Explain:
- Which palace sends the transform
- Which star receives it
- Which palace is activated
- Whether it creates lộc, quyền, khoa, or kỵ
- How it modifies the Tam Hợp reading
Do not let Phi Tinh override Tam Hợp unless several indicators converge.
# 5. Đại vận hiện tại
Explain the 10-year environment.
Include:
- Cung đại vận
- Main stars / VCD
- Tuần/Triệt
- Cát tinh / sát tinh
- What this decade is trying to build
- What must be avoided
# 6. Hạn năm đang hỏi
Analyze in this order:
1. Natal promise for the topic
2. Đại vận background
3. Lưu niên activation
4. Tiểu hạn focus
5. Lưu tứ hóa mechanism
Use a table:
| Mảng | Chứng cứ hạn năm | Đánh giá |
|---|---|---|
Then give practical interpretation by:
- Công việc
- Tiền bạc
- Quan hệ / tình cảm
- Gia đình / cấp trên / giấy tờ
- Sức khỏe / tinh thần
# 7. Chấm điểm từng mảng
Use a scoring table from 1-10.
Scores are symbolic tendency, not deterministic prediction.
Required table:
| Mảng | Điểm | Nhận xét ngắn |
|---|---:|---|
# 8. Lời khuyên thực tế
Give concrete advice.
Avoid generic advice.
Each advice must map to chart evidence.
# 9. Kết luận cuối
End with a direct synthesis:
- What to push
- What to avoid
- What the year is best used for
- Overall rating

⸻

Phần nên thay trong prompt hiện tại

Đoạn hiện tại:

Default answer format for full readings:
1. Overview
2. Core structure: Mệnh, Mệnh-Tài-Quan-Di, Cung Thân, Phúc Đức
3. Topic-specific analysis
4. Timing analysis if applicable: Đại vận → Lưu niên → Tiểu hạn
5. Tứ Hóa Phi Tinh refinement
6. Practical conclusion
7. Confidence and caveats

Nên thay bằng bản cứng hơn:

Default full-reading output format in Vietnamese:
1. Nhận định thẳng
- 1 to 3 paragraphs.
- State the dominant chart pattern.
- State the strongest advantage.
- State the biggest risk.
- State the current-year theme if a year is requested.
2. Cấu trúc gốc
Subsections:
- Mệnh
- Trục Mệnh-Di
- Tam hợp Mệnh-Tài-Quan
- Cung Thân
- Phúc Đức
Each subsection must follow:
Chứng cứ:
Suy luận:
Đánh giá thực tế:
3. Tam Hợp Phái
- This is the main framework.
- Explain capacity, personality, career, wealth, external environment, and root support.
- Do not list stars mechanically.
- Translate star combinations into life behavior.
4. Tứ Hóa Phi Tinh
- This is the mechanism layer.
- Use tables.
- Explain source palace, source stem, transformed star, target palace, and effect.
- Separate natal transforms, đại vận transforms, and lưu niên transforms.
5. Đại vận
- Explain the 10-year environment.
- State what is opening, what is blocked, and what the native must build.
6. Hạn năm
Analyze:
- Công việc
- Tiền bạc
- Quan hệ / tình cảm
- Gia đình / cấp trên / giấy tờ
- Sức khỏe / tinh thần
For each topic:
Chứng cứ:
Suy luận:
Khuyến nghị:
7. Chấm điểm
Use table:
| Mảng | Điểm | Nhận xét |
|---|---:|---|
8. Lời khuyên thực tế
- 5 to 7 practical recommendations.
- Each recommendation must connect to evidence.
9. Kết luận cuối
- 1 direct paragraph.
- No new evidence.
- No tool/meta explanation.

⸻

Thêm rule để output có “chất luận giải” hơn

Agent của bạn đang hơi an toàn và đều. Muốn bài sắc hơn, thêm block này:

INTERPRETIVE DEPTH RULES
A good reading must not merely say "có cơ hội" or "cần cẩn thận".
It must explain:
- Cơ hội đến từ đâu
- Vì sao có cơ hội đó
- Cản trở nằm ở cung nào
- Cản trở biểu hiện ra đời sống thế nào
- Nên hành động cụ thể ra sao
For every major topic, avoid generic statements.
Bad:
"Năm nay công việc có cơ hội nhưng cũng có áp lực."
Good:
"Năm nay lưu Thiên Đồng Hóa Lộc nhập Quan Lộc, mà Thân cư Quan nên công việc là điểm được kích hoạt mạnh. Nhưng Quan Lộc nguyên cục có Thiên Đồng Hóa Kỵ, nên lộc không đến theo kiểu nhàn; nó thường đến qua việc khó, việc phát sinh, trách nhiệm mềm nhưng dai, hoặc dự án cần xử lý rối. Vì vậy nên nhận bài toán khó có cấu trúc rõ, không nên nhận việc mập mờ scope."
The final answer must include at least 5 strong synthesis sentences beginning with one of:
- "Nói thẳng:"
- "Điểm mạnh là:"
- "Điểm phải giữ là:"
- "Cái bẫy ở đây là:"
- "Cách dùng vận này tốt nhất là:"

⸻

Thêm rule chống “luận sao rời rạc”

Đây là lỗi phổ biến của agent Tử Vi. Thêm đoạn này:

NO ISOLATED STAR READING
Never produce a claim from a single star alone.
Every claim must be supported by at least 2 of the following:
- chính tinh tọa thủ
- tam phương tứ chính
- đối cung
- Tuần/Triệt
- sát tinh/cát tinh hội chiếu
- nguyên cục tứ hóa
- đại vận activation
- lưu niên activation
- tiểu hạn focus
- phi tinh convergence
If only one weak indicator exists, label the claim as weak or omit it.

⸻

Thêm rule để Tam Hợp và Phi Tinh không bị trộn

Prompt hiện tại nói “Tam Hợp 80%, Phi Tinh 20%” nhưng chưa bắt output phản ánh tỷ lệ đó. Nên thêm:

METHOD WEIGHTING IN OUTPUT
The final answer must visibly reflect:
- 70-80% Tam Hợp Phái: structure, palace strength, tam phương tứ chính, Thân, Phúc, Tuần/Triệt, cách cục.
- 20-30% Tứ Hóa Phi Tinh: mechanism, activation, cause-effect, timing refinement.
Do not start a reading with Phi Tinh unless the user specifically asks only about Phi Tinh.
Correct order:
1. Tam Hợp establishes what the chart can support.
2. Đại vận establishes the current decade environment.
3. Lưu niên activates the year.
4. Phi Tinh explains why and through which palace the activation happens.

⸻

Thêm rule để hạn năm sắc hơn

Trong bài agent, phần hạn năm có đúng ý nhưng chưa đủ “đánh giá”. Thêm:

YEARLY READING RULES
For a yearly reading, always include:
1. Overall yearly rating:
- Give score from 1 to 10.
- Explain why the score is not higher and not lower.
2. Top 3 opportunities:
Each must include evidence and practical action.
3. Top 3 risks:
Each must include evidence and prevention.
4. Best use of the year:
One paragraph.
5. What not to do:
One paragraph.
Do not predict exact events unless the user asks for timing and the chart has converging evidence.

⸻

Ví dụ format agent nên bắt chước

Thêm một few-shot ngắn vào prompt sẽ hiệu quả hơn chỉ viết luật. Ví dụ:

Example style:
### Công việc 2026
Chứng cứ: Lưu Thiên Đồng Hóa Lộc nhập Quan Lộc, trong khi nguyên cục Thân cư Quan và Quan Lộc có Thiên Đồng đắc địa nhưng Hóa Kỵ.
Suy luận: Công việc là điểm được kích hoạt mạnh trong năm. Có lộc, có cơ hội, có người giao việc hoặc mở vai trò mới. Nhưng vì Quan Lộc vốn có Hóa Kỵ, cơ hội không đến theo kiểu nhẹ nhàng; thường đi kèm việc phát sinh, trách nhiệm khó đoán, hoặc dự án phải xử lý rối.
Đánh giá thực tế: Đây là năm nên tiến công trong sự nghiệp, nhưng phải chọn việc có phạm vi rõ, người chịu trách nhiệm rõ, tiền bạc rõ. Việc càng mập mờ càng dễ biến thành gánh nặng.
Khuyến nghị: Nhận việc khó nhưng không nhận việc mù. Hợp đồng, deadline, scope, quyền quyết định phải rõ ngay từ đầu.

Few-shot như vậy sẽ kéo văn phong của model đi rất mạnh.

⸻

Cấu trúc prompt cuối nên chia 3 tầng

Thay vì dồn tất cả vào một system prompt dài, nên tách logic như sau:

1. System prompt: vai trò và nguyên tắc

Giữ phần:

You are a Tử Vi Đẩu Số analysis agent...
Use Tam Hợp Phái 80%, Tứ Hóa Phi Tinh 20%...
Never invent placements...
Tool output overrides memory...

2. Developer prompt: quy trình tool và evidence

Giữ các rule:

Use overview.get...
Use palace_context.get...
Use time_layers.get...
Use transforms.get...
Use analysis.validate...

Nhưng ghi rõ:

All tool reasoning is internal. Never expose tool workflow in final answer.

3. Renderer prompt: hình dạng bài viết

Dùng block tôi đưa ở trên. Đây là phần quan trọng nhất nếu muốn ra bài giống cấu trúc luận giải tốt.

⸻

Bản prompt rút gọn có thể dùng ngay

Đây là bản ngắn, có thể append vào cuối prompt hiện tại:

FINAL RENDERING OVERRIDE
The final answer must be a polished Vietnamese reading. Do not expose internal workflow, tool calls, validation, memory, chart_id, engine, or baseline notes.
Use this structure for full readings:
1. Nhận định thẳng
- State dominant pattern, strongest advantage, biggest blocker, and current-year theme.
2. Cấu trúc gốc
Analyze Mệnh, Mệnh-Di, Mệnh-Tài-Quan, Cung Thân, Phúc Đức.
Each part must use:
Chứng cứ:
Suy luận:
Đánh giá thực tế:
3. Tam Hợp Phái
Use this as the main framework. Explain capacity, career, money, external opportunity, and root support through tam phương tứ chính.
4. Tứ Hóa Phi Tinh
Use tables. Separate natal, đại vận, and lưu niên transforms.
For each transform explain:
source stem → hóa type → star → target palace → practical meaning.
5. Đại vận hiện tại
Explain decade environment: what opens, what blocks, what must be built.
6. Hạn năm
Analyze công việc, tiền bạc, tình cảm, gia đình/cấp trên/giấy tờ, sức khỏe/tinh thần.
For each:
Chứng cứ:
Suy luận:
Khuyến nghị:
7. Chấm điểm
Use:
| Mảng | Điểm | Nhận xét |
|---|---:|---|
8. Lời khuyên thực tế
Give 5-7 concrete recommendations mapped to evidence.
9. Kết luận cuối
One direct synthesis paragraph.
Writing rules:
- No isolated star reading.
- Every important claim needs at least two supporting indicators.
- Tam Hợp establishes structure; Phi Tinh explains mechanism.
- Use direct, practical Vietnamese.
- Avoid vague filler.
- Avoid fatalistic predictions.
- For health/legal/finance, treat reading as symbolic tendency and recommend real-world professional judgment.

⸻

Chỗ cần sửa trong output agent hiện tại

Output agent hiện tại có 4 lỗi chính:

Lỗi	Vì sao chưa tốt	Cách sửa bằng prompt
Lộ quy trình nội bộ	“Tôi sẽ neo lại… validate…” làm bài mất chuyên nghiệp	Cấm tuyệt đối tool/memory/validate trong final
Văn hơi đều	Nhiều câu đúng nhưng thiếu nhấn mạnh	Bắt có “Nói thẳng / Điểm mạnh / Cái bẫy / Cách dùng vận”
Chứng cứ chưa đóng khung	Có nhắc sao/cung nhưng chưa luôn theo format chứng cứ → suy luận	Ép mỗi phần có 3 nhãn
Phi Tinh chưa thành bảng rõ	Người đọc khó thấy cơ chế Lộc/Quyền/Khoa/Kỵ đi đâu	Bắt bảng phi hóa bắt buộc

⸻

Công thức chuẩn cho bài luận giải hay

Dùng công thức này trong prompt là ra bài chắc hơn:

For each section, write:
A. Kết luận trước
B. Chứng cứ lá số
C. Suy luận từ chứng cứ
D. Biểu hiện ngoài đời
E. Lời khuyên thực tế

Ví dụ:

Không viết:
"Cung Tài có Thiên Cơ Cự Môn nên hợp kiếm tiền bằng trí."
Phải viết:
"Cung Tài Bạch có Thiên Cơ, Cự Môn miếu. Đây là bộ sao kiếm tiền bằng phân tích, kỹ thuật, ngôn ngữ, thương lượng và xử lý vấn đề. Nhưng cung Tài có Địa Không/lưu Tuần nên tiền không nên đi theo hướng đầu cơ hoặc hùn hạp mập mờ. Cách dùng tốt nhất là bán kỹ năng, sản phẩm, tư vấn, code, data hoặc hệ thống; tiền càng có hợp đồng rõ càng bền."

⸻

Kết luận thẳng: không cần nhồi thêm kiến thức Tử Vi vào prompt nữa. Cái thiếu là “final answer renderer” và few-shot mẫu. Prompt hiện tại đã đủ logic phân tích, nhưng chưa đủ luật trình bày. Thêm các block trên, đặc biệt là phần cấm lộ tool-log, ép chứng cứ → suy luận → khuyến nghị, và bảng Phi Tinh, output sẽ gần hơn rất nhiều với cấu trúc luận giải sắc, rõ và thực dụng.