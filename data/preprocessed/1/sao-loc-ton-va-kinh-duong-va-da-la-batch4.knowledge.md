---
title: "Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi"
source_file: "sao-loc-ton-va-kinh-duong-va-da-la(1).txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
batch_id: "tu_vi_batch_4"
chunk_prefix: "LKD"
tags:
  - "tu_vi"
  - "loc_ton"
  - "kinh_duong"
  - "da_la"
  - "luc_sat"
  - "thien_loc"
  - "kinh_da"
---

# Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi

## Agent retrieval intent

- Luận Lộc Tồn như thiên lộc, tiền bạc, tích lũy nhưng kèm cô độc/đánh đổi.
- Tra cách an Lộc Tồn theo thiên can và tiền Kình hậu Đà.
- Luận Kình Dương, Đà La như lục sát Kim: mổ xẻ, xung đột, thị phi, mưu mẹo.
- Luận Lộc Tồn/Kình/Đà nhập các cung Mệnh, Tài, Phu Thê, Tử Tức, Điền, Tật.

## Summary

Lộc Tồn thuộc Thổ, là thiên lộc, chủ tiền bạc, tích lũy và thụ hưởng nhưng cũng chủ cô độc, hiếm muộn và đánh đổi. Kình Dương và Đà La thuộc Kim, luôn kẹp Lộc Tồn theo thế tiền Kình hậu Đà. Kình Dương thiên về sức, xung đột, mổ xẻ, hình thương; Đà La thiên về âm kim, thị phi, điều tiếng, mưu mẹo và tầng kỵ sau Hóa Kỵ.

## Normalized aliases

```json
{
  "Lộc Tồn": [
    "sao Lộc Tồn",
    "Thiên Lộc",
    "Lộc Tồn tinh"
  ],
  "Kình Dương": [
    "sao Kình Dương",
    "Kình",
    "Dương Kim",
    "tiền Kình"
  ],
  "Đà La": [
    "sao Đà La",
    "Đà",
    "Âm Kim",
    "hậu Đà"
  ],
  "Kình Đà": [
    "Kình Dương Đà La",
    "bộ Kình Đà",
    "tiền Kình hậu Đà"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### LKD-001 — Cách an Lộc Tồn và nguyên tắc tiền Kình hậu Đà

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `an_sao`, `thien_can`, `tien_kinh_hau_da`

**Semantic queries:**

- Cách an Lộc Tồn theo thiên can là gì?
- Tiền Kình hậu Đà nghĩa là gì?
- Kình Dương Đà La kẹp Lộc Tồn như thế nào?

Lộc Tồn được an theo thiên can năm sinh, khởi từ cung Dần và bỏ qua bốn cung tứ mộ. Bài giảng nhấn mạnh Lộc Tồn không đóng tại Thìn, Tuất, Sửu, Mùi vì thiên lộc nếu vào tứ mộ sẽ như bị chôn. Khi Lộc Tồn đã an, Kình Dương luôn đi trước và Đà La đi sau theo chiều thuận kim đồng hồ: gọi là tiền Kình hậu Đà, tạo thế Kình Đà kẹp Lộc Tồn.

### LKD-002 — Bản chất Lộc Tồn: thiên lộc nhưng cô độc và đánh đổi

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `co_doc`, `hiem_muon`, `danh_doi`

**Semantic queries:**

- Lộc Tồn chủ về gì?
- Lộc Tồn nhập đâu đánh đổi đó nghĩa là gì?
- Lộc Tồn vì sao cô độc hiếm muộn?

Lộc Tồn là thiên lộc, chủ sự thụ hưởng, tích lũy và tiền bạc. Nhưng vì thuộc Thổ, nó cũng có tính bó buộc, bao bọc, co lại, cô đơn, hiếm muộn và đánh đổi. Bài giảng nhấn mạnh “Lộc Tồn đóng đâu đánh đổi ở đó”: được lộc nhưng phải trả bằng sự ít ỏi, muộn màng hoặc bị Kình Đà kẹp hai bên cung liên quan.

### LKD-003 — Lộc Tồn trong tam hợp Mệnh Tài Quan

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh_tai_quan`, `tien_bac`, `song_loc`, `hoa_loc`, `tai_bach`

**Semantic queries:**

- Lộc Tồn ở Mệnh Tài Quan có thiếu tiền không?
- Lộc Tồn nhập Tài Bạch có tốt không?
- Song Lộc Triều Viên là gì?

Lộc Tồn hội về tam hợp Mệnh Tài Quan thường báo đời không quá thiếu thốn tiền bạc, đặc biệt nhập Tài Bạch là tốt về giữ tiền, tích lũy và lộc tiền. Khi Lộc Tồn đi với Hóa Lộc hoặc tạo thế Song Lộc Triều Viên, năng lực tài chính tăng mạnh. Tuy vậy cần xét vị trí Kình Đà vì lộc luôn đi kèm cái giá phải đổi.

### LKD-004 — Lộc Tồn nhập Mệnh, Phu Thê, Tử Tức, Huynh Đệ

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `phu_the`, `tu_tuc`, `huynh_de`, `hiem_muon`, `cham_muon`

**Semantic queries:**

- Lộc Tồn nhập Mệnh luận thế nào?
- Lộc Tồn nhập Phu Thê có muộn hôn nhân không?
- Lộc Tồn nhập Tử Tức có ít con không?

Lộc Tồn nhập Mệnh chưa hẳn là cách hay vì Kình Đà thường giáp hai bên là Phụ Mẫu và Huynh Đệ, dễ làm cha mẹ/anh em không trọn vẹn hoặc có giảm tổn. Nhập Phu Thê thường làm chậm duyên nhưng phối ngẫu có xu hướng ổn và có tiền. Nhập Tử Tức chủ ít con, muộn con hoặc hiếm nếu bị sao xấu đánh; nhập Huynh Đệ chủ ít anh em dù anh em có thể khá giả.

### LKD-005 — Lộc Tồn nhập Tật, Điền và Thiên Di

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `tat_ach`, `dien_trach`, `thien_di`, `gan_tuy`, `giu_dat`, `quan_he_tien_bac`

**Semantic queries:**

- Lộc Tồn nhập Tật Ách có bệnh gì?
- Lộc Tồn nhập Điền có giữ đất không?
- Lộc Tồn nhập Thiên Di luận thế nào?

Lộc Tồn nhập Tật Ách có thể gợi các vấn đề về gan, tụy, hệ bài tiết hoặc yếu tố gen/truyền thừa từ cha mẹ, vì Tật cũng như một mệnh ẩn. Nhập Điền là cách giữ đất, giữ tài sản và được truyền thừa bất động sản khá tốt. Nhập Thiên Di thì ra ngoài dễ mở mối quan hệ tiền bạc, nhưng vẫn phải phối thêm chính tinh và tài tinh.

### LKD-006 — Kình Dương: Dương Kim, mổ xẻ và xung đột

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `duong_kim`, `mo_xe`, `xung_dot`, `hinh_thuong`

**Semantic queries:**

- Kình Dương chủ về gì?
- Kình Dương đắc địa ở đâu?
- Hạn Kình Dương có phẫu thuật tai nạn không?

Kình Dương thuộc Dương Kim, chủ mổ xẻ, hình phạt, bắt bớ, giam cầm, đánh giết và xung đột. Kình Dương đắc địa ở bốn cung Thìn, Tuất, Sửu, Mùi thì giảm hung và có thể thành sức mạnh/anh hùng một phương; hãm địa thì nguy hại hơn. Hạn gặp Kình Dương dễ liên quan phẫu thuật, xây xước, ngã xe, đánh nhau; nếu thêm Thiên Hình, Hóa Kỵ, Bạch Hổ, Kiếp Sát thì cần thận trọng pháp lý/hình thương.

### LKD-007 — Kình Dương nhập Mệnh, Tật, Di và lục thân

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `tat_ach`, `thien_di`, `luc_than`, `giam_tho`

**Semantic queries:**

- Kình Dương nhập Mệnh có giảm thọ không?
- Kình Dương nhập Tật Ách luận thế nào?
- Kình Dương đóng đâu tranh cãi đó nghĩa là gì?

Kình Dương đóng đâu dễ có tranh cãi, xung đột hoặc va chạm ở đó. Nhập Huynh Đệ dễ xung đột anh em, nhập Tử Tức dễ con cái cứng/khó dạy, nhập Phụ Mẫu dễ bị cha mẹ thúc ép. Bài giảng đặc biệt sợ Kình Dương nhập Thiên Di, Tử Tức, Tật Ách hoặc Mệnh vì có thể giảm thọ hoặc tăng hình thương, nhất là khi hãm địa.

### LKD-008 — Đà La: âm kim, thị phi và tầng kỵ thứ hai

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `am_kim`, `thi_phi`, `dieu_tieng`, `hoa_ky`, `cu_mon`

**Semantic queries:**

- Đà La chủ về gì?
- Đà La là tầng kỵ thứ hai nghĩa là gì?
- Đà La khác Kình Dương như thế nào?

Đà La thuộc Âm Kim nên khác Kình Dương. Kình bộc phát, cứng và nổi lên; Đà La ẩn bên dưới, thiên về thị phi, điều tiếng, mưu mẹo, lươn lẹo và dùng trí. Bài giảng xếp Hóa Kỵ là tầng kỵ mạnh nhất, Đà La là tầng kỵ thứ hai, Cự Môn là tầng kỵ thứ ba. Vì vậy Đà La rất đáng chú ý khi luận thị phi, gian trá hoặc những chuyện âm thầm.

### LKD-009 — Dấu hiệu hình tướng và tính làm việc của Đà La

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `hinh_tuong`, `not_ruoi`, `tri_tue`, `muu_meo`

**Semantic queries:**

- Người có Đà La hình tướng ra sao?
- Đà La có nhiều nốt ruồi không?
- Đà La dùng trí để làm việc nghĩa là gì?

Bài giảng mô tả Đà La lúc nhỏ có thể là người cổ cò, người mỏng; trên người có ẩn tướng, nhiều nốt ruồi, nếu thêm Đào Hồng thì có thể nhiều nốt ruồi son. Tính của Đà La không thiên về sức như Kình Dương mà thiên về trí, mưu, sự lắt léo và khả năng vận dụng thủ đoạn nếu đi xấu.

### LKD-010 — Nguyên tắc cân bằng khi luận Lộc Tồn Kình Đà

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `nguyen_tac_luan`, `can_bang`, `khong_tuyet_doi`

**Semantic queries:**

- Luận Lộc Tồn Kình Đà cần tránh điều gì?
- Có nên chỉ thấy Lộc Tồn là tốt không?
- Kình Đà luôn xấu tuyệt đối không?

Không nên thấy Lộc Tồn là mừng ngay hoặc thấy Kình Đà là kết luận xấu tuyệt đối. Lộc Tồn có lộc nhưng phải xem Kình Đà kẹp đâu và cái gì bị đánh đổi. Kình Dương/Đà La đắc địa, gặp đúng cách, đúng chính tinh, đúng cung vẫn có thể tạo sức mạnh, quyết đoán hoặc trí mưu. Luận phải phối mệnh, cung, tam hợp, đắc/hãm và vận hạn.

## Normalized transcript chunks

### LKD-SRC-001 — Lộc Tồn / Hóa Lộc / Quan / vận hạn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `van_han`, `hoa_loc`

**Semantic queries:**

- Lộc Tồn / Hóa Lộc / Quan / vận hạn trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Lộc Tồn / Hóa Lộc / Quan / vận hạn theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Lộc Tồn / Hóa Lộc / Quan / vận hạn nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

hôm nay nhá là mình sẽ đến với cái là sao Lộc tồn này được chưa sao Lộc Lộc tồn Á được là một trong hai cái con Lộc của Khoa tử vi gồm Lộc tồn hóa Lộc thì Lộc tồn này ngũ hành Á thuộc thổ ngũ hành thuộc thổ là sao Lộc tồn ghi ngũ hành vào để ngũ Hoành của Lộc tồn cực kỳ quan trọng Tại sao lại phải nh nhấn mạnh như vậy bởi vì á Lộc tồn thuộc thổ như vậy cái cách mà An Lộc Tồn thì Lộc tồn không bao giờ đóng ở bốn cái sao tướng bộ th Tuất xỉu Mùi được chưa Bởi vì sao Bởi vì khi mà hắn là Lộc Thiên Lộc trời cho mà khi đóng tại bốn cái có bốn cái cung Tứ mộ thì nuất chuển Mùi này thì nó sẽ bị giống thể là bị chôn mùi cho nên là không bao giờ đóng ở bốn bx ô bốn cái cung thì Tuất xỉu Mùi là không thể đóng vào đây được chưa Thế như vậy cách an lồc tồn nó phải như thế nào Đầu tiên á An lồc tồn là An theo thiên Can của năm sinh ví dụ là bạn này sinh anh N7 quý Ok tức là căn người mà có căn quý chẳng hạn được chưa căn quý đấy ví dụ ví dụ là căn quý đi Ví dụ căn quý đi thì Lộc tồn á h sả sẽ nhập về cái cung tí này thì một cái mẹo này là khởi từ cái cung dần Lộc tồn An Khởi từ cung dần Khởi giáp giáp ấ bỏ qua bỏ qua cái cung tướ bộ này đến Bính Ninh được chưa đến Bính Ninh sau đó lại quay ngược lại mộ kỷ bỏ qua cung Tứ mộ canh tân Bỏ cung Tứ mộ cung Tuất là nhâm quý ăn lần lượt như vậy Giáp Ất Bính Đinh mộu Kỷ Canh cân nhâm quý Tại sao lại cần phải ăn lồc tồn bởi vì sau này khi mà đi xem tử vi thì các bạn sẽ thấy một cái điều là khi mà mình lấy một cái lá số trên tay á thì mình chỉ bấm trên bàn tay Thôi bấm trên bàn tay thì mình sẽ an nhanh được lưu lục tồn khi ă được lưu lục tồn á thì mình sẽ an lưu kình Lưu Đà thì sẽ không cần phải lấy la số một cách lâu la nữa đó là phương pháp cái này cho dễ nhớ này cái này cho dễ nhớ này Giáp Ất nó là m cái này chạ đứng theo cái ngũ hành thôi đây này bọc bọc này thì đây là dần đây là Mão Đúng chưa Còn đây là thằng Thìn thổ rồi đúng không Thằng Bính cái này nó sẽ liên quan một chút đến về cái bên gọi là tứ trụ được chưa nó chên một chút thôi thì thằng đính này là hỏa Thằng Đinh cũng hỏ thì đây là tị thì đây là Ngọ ở đối với bên tứ trụ ấ thì thằng thổ Thằng mộu này là thằng thổ thằng kỷ cũng là thằng thổ thì nó sẽ đi liền với lại thằng hỏa tại vì đối với trường phái của bên tứ trụ ấy thì là thổ khở Trường Sinh tại thằng này luôn được chưa

### LKD-SRC-002 — Lộc Tồn / Kình Dương / Đà La / Hóa Kỵ

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `huynh_de`, `van_han`, `hoa_ky`

**Semantic queries:**

- Lộc Tồn / Kình Dương / Đà La / Hóa Kỵ trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Lộc Tồn / Kình Dương / Đà La / Hóa Kỵ theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Lộc Tồn / Kình Dương / Đà La / Hóa Kỵ nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

kì này đây Thằng đây là canh cũng là kin đây là Kim Đây đây là thằng Tuất thổ nhá Được chưa Còn đây là thằng thủy và đây cũng là thằng Thủy đây là anh em ch dễ nhớ em C thấy nhìn chụp luôn cái bạn này là dễ nhớ chứ lại còn không phải đâu bạn đến nói anh Hoàng thì là hăn chuẩn chuẩn thế nhưng mà khi mà mình mình nhớ như vậy á Mình mình sẽ bị loạn á nhiều khi kến thức nàm đầu vn mệt á thì mình đến bàn tay này Giáp Ất này Giáp Ất này Bính Đinh này Mậu Kỷ này canh này Tân này nhâm quý đếm bàn tay mới là nhanh nhất cứ Khởi giáp sát vô đầu thì đọc quen mồm đúng không Giáp Ất này Bính Đinh này Mậu nỉ này tọc bàn tay ên bàn tay thôi nó chính là nó chính là cái h 12 có giác thì đây thì là khi á Mà hôm nay học lồc Tồn thì mình phải học là kình Dương V Đà La kình đi trước không đà đi sau đúng không À đâu còn phụ thuộc vào âm Nam hay dương nữ đúng không không không phụ thuộc luôn luôn nhớ cái câu khẩu quyết là tiền kình hậu Đà theo chiều kim đồng hồ theo chều Thuận kim đồng hồ tiền kình kình luôn đi trước đà la luôn đi sau theo Thuận kim đồng hồ Chắc chưa theo chiều kim đồng hồ Chắc chắn 100 đều K đồng hồ là như vậy đúng không đúng không Ví dụ bây giờ lòng tồn ă đây đi không lò tồn không thể ở đây được t thì tiền kình tiền kình mà tiền là trước mà theo chề đồng hồ kình Dương ăn đây chiều kim đồng hồ đà l đây đ Được chưa Ok kình Dương và Đà La ngũ Hoành thuộc kim cái này là Dương Kim Cái này là âm Kim Mình có thể chia ra nhanh như vậy thì á học Lộc tồn phải học kình Dương và Đà La bởi vì sao nó luôn luôn ở cái thế kẹp giữa Lộc tồn kình đà luôn luôn kẹp giữa Lộc tồn nhớ biết vào nhá kiế thức thì sau này đi chém gió thiên hạ kinh lắm sợ luôn hôm nay học nhanh nhanh lồc tồn này chuyển sang m sinh nhanh lắm mấy giờ nhờ 9 gi làm đượ cái mẹ đến 9 rồi thì là khi mà nhanh Xong rồi cực nhanh rồi hôm nay học cố gắng học thêm một con sao cuối cùng là sao hóa kỵ để mọi người xem hạ năm Xem hạn thì cũng nhay hôm nay nức đ gặp khó kỹ lần trước sang biết chang biết thằng này thằng nào mới nói lúc chiều nay là lúc sáng n nó nói với anh là nó hôm nay là thiên đầu hóa ki xong đến lúc chiều nó lại bảo với anh nó bảo là có một nhóm người vào cà kiaa với nó xong bị con nó chửi cho một trận Thế giờ nó lại hỏi với anh là sao biết sao biết nhưng mà lần trước hóa kỵ xong Hôm nay lại cũng hóa kị Ừ

### LKD-SRC-003 — Lộc Tồn / Kình Dương / Đà La / Hóa Kỵ

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `tai`, `quan`, `hoa_ky`

**Semantic queries:**

- Lộc Tồn / Kình Dương / Đà La / Hóa Kỵ trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Lộc Tồn / Kình Dương / Đà La / Hóa Kỵ theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Lộc Tồn / Kình Dương / Đà La / Hóa Kỵ nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

nhục nữa Lần Lần này là hóa kỵ phi phi tầng một năm Còn lần trước là chính hóa kỵ tức là bản thân em tự làm ra tí nữ học V tí nữa anh chỉ cho anh chỉ cho cái nào nó sẽ tác động nào nh anh Hoàn Nghe quái nhiều rồi Hơi hơi mất công để C đợi mọi người kẻ một cái bảng như này vào sách nhá Để mình học ch dễ chia ra một cái cổ Như này x chư tiền kinh và hậu Đài Lộc tồn kẹp ở giữa tựa cho ý nghĩa là khi mà vào được cái cổng quan quyền công danh sự nghiệp tiền bạc chức vị thì luôn luôn có hai bên là voi trầu và hổ phụ đứng hai bên để canh giữ giống như kiểu là mọi người đi vào cái cổng chùa cổng đình cổng ấy bây giờ hay là các cổng công môn Công Quyền xưa Xem phim cổ trang thì thường hai bên là hai sư tử đá đúng không Thì đây cũng là như vậy khi Lộc tồn ở giữa tự là Thiên Lộc trời cho tựa là chức vị Công Khanh thì luôn luôn trực chờ hai bên đó chính là kình Dương và Đà La kình Dương tựa là voi con voi Quỳ Đà La tựa như là con chó đá chó đá Ừ nó là voi trầu hổ phục nhưng mà mình nói luôn đây là con ch đã Tại sao bởi vì mình không thích chó với bưu hèn kế bẩn chứ còn hổ thì ít hổ phải là Bạch Hổ đây là lục Sát Tinh mình đánh được một cái bọn kình đà đó chính là một trong hai lục sát tinh được chưa một trong hai trong Sáu l thá tinh nó nói như vậy đúng không Đây cái Lộc tồn nhá Lộc Tồn thì ngũ hoạnh là thuộc Mộc à thuộc thổ Đà La th Kim như đây là âm Kim Còn đây là Dương Kim Dương Lộc tồn á Lộc tồn ở đâu thì đánh đổi ở đó đóng ở đâu đánh đổi ở đó sao dồn này tựa là sự cô đ tựa sự cô độc chưa hiếm hiếm muội mình nói cái tính Sáu của nó trước hiếm muội cô đơn nội tâm nội tâm sao đánh là sao lập tồn Lộc tồn thuộc thổ Cho nên á những cái con sao nào khi mà thuộc hành Thổ thì luôn luôn có cái tính là bó buộc bao bòng được chưa Đây là sao lồc tồn Tất nhiên á cái điểm tốt của sao lồng tồn á nó chính là sự thụ hưởng sự tụ hưởng về tiền bàn người mà có lộc tồn nhập vô tam hợp mệnh tài quan cuộc đời không bao giờ lo thiếu thống về tiền bàn Đây là cái điều chắc chắn nhất là khi Lộc cồm nóng về cung cung cung tài cực kỳ tốt lộng tồn đóng người mệnh chưa phải là cách hay chưa phải là cách hay không thích những người lộng tồn đóng về mệnh bởi vì sao Lộc cầu nó chính là sự cô đơn cô độc là sự tánh đổi là sự đánh đổi đánh đổi thế cho nên á Khi mà nhập về mệnh đúng không Thì kin đàn nó giáp

### LKD-SRC-004 — Lộc Tồn / Mệnh / Phu Thê / Tài

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `tai`, `phu_the`, `tu_tuc`, `tat_ach`, `huynh_de`, `phu_mau`, `van_han`

**Semantic queries:**

- Lộc Tồn / Mệnh / Phu Thê / Tài trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Lộc Tồn / Mệnh / Phu Thê / Tài theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Lộc Tồn / Mệnh / Phu Thê / Tài nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

hai bên mà hai bên mệnh là gì phụ mẫu và huynh đệ Cha Mẹ bị giảm tỏ anh em thì có người bị mất không trọn vẹn ok chưa Đây chính là cái điểm chết chết người và lộc tồn Thế Lộc tồn mà khi mà nhập về C mệnh á cũng khiến cho tình duyên người ta Muộn Màng đi Đ cũng đó là chỉ là một vài phần trăm thôi Tất nhiên là còn phải nhều nhiều cái bộ sao hát n ch mình không để ấy hết được hay là khi mà Lộc tồn nh V cung phu thê cái đương số lấy chồng muộn nhưng mà có tính là đương số sẽ lấy chồng râu Chắc chắn là lấy chồng ổn à Thế l Được có tiền và người chồng Người ta chiều về cái sự gọi là phiền Bản có thể là cho vợ cầm tiền cho vợ giữ tiền cái tổ Hầu Lộc tồn Lộc tồn nhập cung t lấy vợ muộn Lộc thồn nhập ở đâu ít ỏi ở đó sự hiếm muộn này nhập cung tử tức nhớ phải ghi vào đó nhá nhập cung tử tức nhá thì là ít về con cái được Chưa muộn có các bộ gi đánh thì hiếm muộn con luôn không đẻ được lộc Tồn nhp về C huynh đệ anh em Tất nhiên là giàu g con g như vậy cũng có tiền có bạc giàu có thế nhưng mà nhập về cung Huynh Đệ cũng là ít anh em nhập về cung phu thê chậm bộa tình duyên được chưa nhập vô cung phụ mẫu thì cha mẹ có tiền nhưng mà chắc chắn ảnh hưởng đến mình bởi vì luôn luôn nhá ví dụ thể là Lộc tồn nhập về cung tài chẳng hạn thì kình đà Bây giờ ở hai vị trí nào tử tức với lại là cung tận ách thứ như vậy là con cái sẽ bị hình khắc có tiền của nhưng con g hay ốm đau và qu kẹo rất nhiều nhà như vậy Mệt mỏi về đường con cái l cồng mà nhập cung phu cung phu thê thì như vậy là kình đà là ở cung huynh đệ và cung con tử tức đấy thế nên là anh em không cần đúng không đôi khi là bo bo nấy chồng mình quá Mình nói ví dụ như vậy anh em không cần đấy thì là luôi chự nh là anh chưa đánh đổi cực kỳ quan trọng Lộc tồn nhập đâu đánh đổi đó rất là Lộc tồn Thế nếu như là nhập lại công tật lộp vại tật nhá thì có thể là khi mà Lộc cồn nhập tại tật á thì là nó mang nhiều chứng bệnh về gan này hệ bài tiết đấy gan này gan tiếng tụy Tần gan tụy được chưa có thận không không Khi mà nhập về gan tụy á thì là đầu tiên là cái cái bệnh như vậy tất nhiên á Khi mà Lộc tồn nhập về tại tật á thì mình sẽ được cái sự gọi là Truyền thừa cũng có đôi khi là cha mẹ là có thể là là là là tập giống như là một cái mệnh cái bản mệnh thứ hai mình cũng đánh giá được như vậy có thể từ cái gen cái gen các cái gen tốt của

### LKD-SRC-005 — Lộc Tồn / Kình Dương / Đà La / Hóa Lộc

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `quan`, `dien`, `thien_di`, `phu_mau`, `van_han`, `hoa_loc`

**Semantic queries:**

- Lộc Tồn / Kình Dương / Đà La / Hóa Lộc trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Lộc Tồn / Kình Dương / Đà La / Hóa Lộc theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Lộc Tồn / Kình Dương / Đà La / Hóa Lộc nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

cha mẹ được nhập về và cái cái cái cung tật nó cũng là cái một cái cung mà nó nói về cái cái cái tiền kiếp tập chính là tiền kiếp này mệnh chính là hiện kiếp đấy thì là nhập tại cung Điền thì cũng được tính là có đất D Đó cung Điền thì rất là cần những cái Sao cô đơn cô cô đc và Khi L cồ nhập tại Điền thì giữ đất giữ đất giữ tài sản rất tốt và được Truyền thừa về về đất a tài sản Lộc tồn nhập về điền thì như vậy là kình nhập về Quan Ừ thế như vậy là công dananh sự nghiệp là là không không cao được làm ngoài thôi và phúc có đà la đúng nhưng mà để đ cha mẹ giúp đỡ nhiều có thể chuyên thưa với của cải rấ là Lộc tồn nhá tiếp theo là đến con Lộc tồn thên di thì sao Lộc Tồn về thiên di á thì đi ra ngoài dẽ được mở các mối quan hệ ra mở mối hệ về tiền bà của tiền thì tất nhiên là mình cũng phải là nhanh nhẹn trong việc luận đoán chứ không phải nói cứ Lộc tồn nhập tại cụ nào nó chỉ ý nghĩa như vậy là mình cũng mình kết hợp với nhiều mẫu sao nữa thì nó ra ra nhiều kết quả ví dụ Lộc tồn tại Yên á mà mệnh TH có hóa Lộc Á được cái cách xong Lộc chiều Viên chẳng hạn Thì tại Thượng ngách người cuộc đời mà khi mà người mà có song Lộc á hội về cung bản mệnh á hoặc là Lộc tồn hoặc hộc Lộc tồn hóa lộc tại cái tam hợp mệnh đài quan á hoặc là song Lộc chiếu về củng chiếu á thì gần như là cuộc đời không bao giờ nghĩ đến về tiền bảc lúc khó khăn gần như là cực kỳ đẹp và gần như là nó đỉnh cao và các bạn phải luôn luôn linh linh động nh cái việc là xem cái tiểu hạn năm xem hạ năm hay là đại vận 10 n thì Linh hoạt luôn nhá dậy đế đâu th LH hoạt nó dụ Lộc tồn hóa Lộc trong cái đại vận này mình ăn được xong Lộc Triều viên đại vận này cũng khá tốt rồi Hoặc là cái tiểu hoạt hôm nay Lộc tồn hóa lầ cái song đầu Triều viên không nhất nhất cứ phải đóng của mệnh mình phải mở rộng ra mình phải linh hoạt lên Mình phải xem trong đại vận từng 10 năm hay là tiểu hạn Một đă Thế đấy là đồc tồn tiếp theo mình nói đến cái cái sao đầu tiên sao dụng một trong lục sát bại lục sát tinh là sao kình Dương sao kình Dương á ngũ Hoành là thuộc kim thế như vậy là tựa này này tựa về mổ sẻ hình bụ bắt bớ dang cầm đam cầm đánh giết nhau đánh giết nhau đánh giết nhau và cái cái tính xấu này Đó nó nó nổi trội lên rất mạnh khi nó lạc hãm lạc hãm thì rất nguy hại ok không đấy là Khảm n này đắt địa thì đỡ hơn rất nhiều

### LKD-SRC-006 — Kình Dương / Đà La / Hóa Kỵ / Cự Môn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `tu_tuc`, `tat_ach`, `thien_di`, `huynh_de`, `phu_mau`, `van_han`, `hoa_ky`, `cu_mon`

**Semantic queries:**

- Kình Dương / Đà La / Hóa Kỵ / Cự Môn trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Kình Dương / Đà La / Hóa Kỵ / Cự Môn theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Kình Dương / Đà La / Hóa Kỵ / Cự Môn nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

thì á kình Dương và Đà La đắc địa ở đâu đắc địa ở bốn cung Thìn thất xỉu mù nhớ vị chí kình Dương kình Dương và Đà La đắc địa ở bốn cung thìn tuất xỉu Mùi kình Dương á h tựa ch là cái sự đánh nhau chém giết mổ sẻ được chưa hạ đến kình Dương nó chính là hạn phẫu thuật đánh nhau mà xây sớt ngã xe Ngã cộ là hạn n kình Dương hạn là thêm thiên hình hóa kỵ bạch khổ kiếp sát có thể là hạn đi tù Tất nhiên là phải xét tường mệnh và tật đó chính là hạng tu tội cho nên là kh K Dương rất là sợ đấy kình Dương đóng đâu á thì tranh ci đó kình Dương đóng đâu là cái sự xung đột đó ngay đóng C huynh đệ anh em rất dễ xung đột lẫn nhau đóng cung tử tức thì con dạy con cái là dễ đánh độc hoặc là con cái mà nhập cung phụ mẫu thì dễ là bị mẹ cha quả thúc kình Dương sợ nhất khi nhập vào cung thiên di cung tử tức cung tật ách nhập cung tật giảm thọ của đương số nhập cung mạnh giảm Thọ ngay mệnh mà có kình Dương hãm địa gần như là coi như là Thọ Trường Chắc chắn là không là cao lưng hơi gù là kình Dương nhập bệnh người có kình Dương á thì tính xấu nhiều lưng gù người đoản là sao kìm Dương hãm địa á thì lừa dối cũng là cái loại là cái phường chợ búa còn đắc địa thì cũng là cái cách là anh hùng một phương bởi vì sao Bởi vì cái sao Gình Dương đây này khi mà nó đắc địa bốn cung thì thì nó chỉu mùi á rất hợp với những cái mẫu người mẫu cung mà Nếu mà vô chính triệu thì được cái kh là sát tinh độc thủ đắc Cung Vô chính Diệu được Đắc sát tinh độc thủ được chưa đắc địa độc thủ thì rất là hay cái sự quyết đoán của sao kình Dương kình Dương nó chủ về sức chủ về sức lực không chủ về trí như vậy người sa Bình Dương hù ngụ hục như con trâu thôi tức nghĩa là cần bù bù khả năng kin loại Hứ V ờ đó cho nên là đó là dĩ là sao kình Dương nhá Còn Sao Đà La này thì kình Dương á Nó hung hung lên á Nó là Dương Kim cho nên là khi nó hung hung bạo á nó nổi ng ra ngay nó phát ra liền Được chưa Nhưng mà Đà La chính là âm kim âm luôn luôn h bên dưới được chưa Kình luôn luôn sân hận nổi lên chất Đà La á thì là tựa cho là Thị Phi Điều Tiến Nếu nói một cách chính xác nó là cái tầng Kỵ thứ hai tầng Kỵ thứ hai thứ hai sau há kỵ và tầng kỵ thứ ba tầng kỵ thứ ba chính là Cự mô đây là Cự môn số 1 kỵ số m Đà La số hai cự môn số 3 cái độ mạnh thi như mà xếp hạ xếp hạng đấy hóa kỵ đầu tiên hóa kỵ thì xong đến tà la đến cự môn

### LKD-SRC-007 — Đà La / Cự Môn / Mệnh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `hoa_ky`, `dao_hong`, `cu_mon`

**Semantic queries:**

- Đà La / Cự Môn / Mệnh trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Đà La / Cự Môn / Mệnh theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Đà La / Cự Môn / Mệnh nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

cự môn nếu nếu ngượng thì vẫn đăng còn ngon người có Sao Đà La á lúc bé là người Cổ Cò người mỏng Là Sao Đà La này được chưa người mà có Sao Đà La trên trên người ẩn tàng ẩn tướng là lắm nốt ruồi thêm sao đào hồng nhp con người thì lắm nốt Rồi son là cái tổ hợp của Đà La người có sa đà la thì chủ về dùng cái trí tuệ để làm việc ch nhanh như vậy Lợi dụng có thể lợi dụng người khác được lợi dụng người khác được người khác để làm lợi cho mình ăn gian Nói Dối Như Cuội là cái cách Đà La nhập bông m đi cùng với các bộ sao sấu hoa kỵ Là Số Một này đúng không người mà có sao Đà l đẻ ra là dễ là có việc bà mụng đánh dấu trên người là có vết bớt người mà có Sao Đà La á thì nhiều khi á là dùng tất cả những cái thủ đoạn ngấm ngập để đạt được cái mục đích chính là sao Đà La Hồi bé em béo nhì lóm thấy chưa Anh không có Đà La mà anh lắm l anh nhiều thướ tui lắm Ừ có thể nó là sao khác chứ không Bi th Phả nói cứ sao mà cái này á thì là các ông bà không phải phản bác mô Tôi đang quay video cấy không cần phải khạ bác nhá chước mẹ cắt được mà Thì biết là cắt rồi 80 ph vẫn là như dữa rồi thế thế Tại sao các cụ để ý là thằng Đà La có nhiều nốt ruồi Thế mà hôm trước tôi để ý là cái gì mà đầy lưỡi thì ông lại phản ông lại Phả phản đối Ông lại bảo tôi Tôi để ý các cụ còn để ý cái nốt ruồi kìa Vũ khúc Á Đà La thì lắ mất ruồi Ừ lúc mà thời thời trẻ đó Ừ là người kiểu rỏng rỏng người người giỏng rỏng người tức nghĩa là cổ h dài Đà La Ừ đà la gi vộ cỏ chị phá cướng ngày xưa đây như con lợn xong người giảm g Ừ thật Ngày xưa Hà B béo ngày xưa là lớp mấy tôi nhỏ đ nói với tôi là cứ tính đến từ năm 12 tuổi đổ lên cho đến khi hồi anh 12 tuổi trở lên là tướng nó mới chẩn tướng của mình và đến tầm 18 tuổi là chuẩn tướng không Cái đật đấy h n vẫn B Đật trước Hà còn nặng hơ Anh Đúng rồi không biết thế đó không nó nhiều ch phải tùy V bản mệnh tùy V ấy nhiều thứ Liêm Trinh Liêm chẩn bây giờ một con sao n Làm răng mà ấy được đúng không Ừ chắc con sao này nó bé quá so với TH kiể là hắn chưa thể là ấy được như có cái thằng Liêm Trinh nó nữa còn nó đẹp người ta bảo liêm Trinh hỏa Vượng thân trường Thô mà thế thế thế sa giờ nó coi đi Chắc giờ nó bị ảnh hưởng con đà lan nào không là cuộc sống nó vất vả quá đi đi về về đấy rồi lại bài học nhá Thì như vậy nhá là đà lan nó là như vậy được chưa đế là cái sự

### LKD-SRC-008 — Kình Dương / Đà La / Quan / Điền

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `dien`, `van_han`

**Semantic queries:**

- Kình Dương / Đà La / Quan / Điền trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Kình Dương / Đà La / Quan / Điền theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Kình Dương / Đà La / Quan / Điền nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

thị phi này điều tiếng này cái sự gọi là tinh danh này đ luôn luôn lợi dụng người khác này tư mô xảo quyệt là đà la là cái tính xấu của nó còn cái tính tốt thì đôi khi nó cũng là cái sự thông tuệ của nó để lợi dụng các mối quan hệ để làm ăn tô vậ cá cách là tham đà tham đà đà la nh phải cho Tham làà chính là cái phát cái cách phát giã như đôi giầu phũ ra đ h Quốc n tổ hợp của tham đà bởi vì sao sa pha tham nó thực dụng gặp Đà La Như vậy là mẹ nó kiểu là cái thằng chủ chủ cướp lại gặp cái thằng cướp giỏi á không khá ch Cá gặp nước đà la á Khi mà gặp hạn á chính là vết bớt các vết trẻo được chưa Ví dụ mình bị giống kiểu là bị ngứa bụ nhọt mình gãi nhiều ra V sẹo dễ để lại sẹo Ừ dễ là để lại sẹo đắ hạng đến Đà la hoặc là người mố Đà La nhiều nó sẹo ẩn đó Anh này anh có đà L không mà anh cứ vơ Anh ơ không nhưng mà Thì thế anh mới đang bảo ấy Đà La của anh là Nhật tại cung điển Chả liên quan nhưng mà thề em cực dễ luôn à đ đây tiếp theo này khi á mà Đà La kình Dương mà nhập tại Điền nhá thì là cái nhà dưới nhà này này rất dễ là có xương người có xương người có xương người cả hai sao á cả hai ờ cả hai kình đà dễ dễ là có xương người đó có âm binh nặng thì là có xương Nếu mà ở chung cư các thứ thì thôi đó là ngày xưa thôi Ngày Xưa chết thì chôi đung dung Thế bây giờ là dễ có ma Vong theo vong nhà đó chọn nhiều ở nhiều cái ngôi nhà nó có vong nó có gọi là linh hồn nó theo vô là cái tổ hợp kình đà khi nhập vô nhất là con đà la này hôm mai không học nhà TH nh con đà la Còn mạnh hơn cả con kình Vương tại vì của Tại vì của t của nó là Tần âm âm kim âm âm Kim Còn cái loạn này này Trộm Cướp trộm cướp này kẻ thủ đến giết mình luôn trộm nó dễ vào nhà hiểu không trộm nó dễ vào nhà hoặc là nó để ý đế nhà mình đúng nó chỉ đấy vậy thôi Đây là người dương kia người âm Ờ tức là nếu mà mà điền Trạch mà Có Hai con sao này sẽ đế đúng không Nếu mà kình Dương mà nhập C Điền thì là nhà nó sẽ dễ bị đi trộn là có người nhò ngó Ví dụ như Đà La anh như này có cung đà la tại điền được chưa Thì Thế anh mới bảo là không phải là nhà mình hoặc xung quanh nhà mình đi sát nhà mình mà rất có rất thể có mà thích nhà mình luôn thích mà mà là cái vong đấy toàn là cái vong mạnh được chưa Đấy ngệ Thanh Hoàng một người có Đà La ở điền tự nhiên đ luôn chẩn đé ông không kể chuyện cho Đức không trức nghe ôi

### LKD-SRC-009 — Kình Dương / Đà La / Hóa Kỵ / Mệnh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `quan`, `huynh_de`, `hoa_ky`

**Semantic queries:**

- Kình Dương / Đà La / Hóa Kỵ / Mệnh trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Kình Dương / Đà La / Hóa Kỵ / Mệnh theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Kình Dương / Đà La / Hóa Kỵ / Mệnh nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

sợ ông không lắm vẫn lạnh ông không nhỉ sao thế kin lắ à Chị biết đâu không không không biết rằng được cả l anh sạ cả là nhắc cái ông không nhất là người lớn ấy những cái người mà biết cái vụ đấy sợ vãi tè luôn kình Dương ví dụ kình dươngc Thì hả nhà là nhiều người ngày xưa thì là hi sinh chiến Bùi Chiến Trận liệt sĩ hoặc là chết vì các chết đường chết chợ chết tai nạn chết ngoài đường chết trên đường chứ không được chết ở nhà mồ mả là thường bị mất anh em trong nhà là dễ xích mí Đánh nhau không có đồng thuận đồng lòng anh em họ hàng ấ kình Dương mà đóng cung tật thì sao kình Dương đóng cung tật thì nhiều vết trẹo nhiều phải mổ xẻ tiểu phẩu đó là cái tình Dương nghệp không tật đẻ ra nó là thường ví dụ là chân tay là thường bị tật này tật bẩm sinh á đó hay là kình Dương nhập tật thì tuổi thọ chết giảm kình Dương nó là hành kim cho nên là chủ yếu về phổi cái đường hô hấp nhá về phổi này phế quản này rất dễ ung thư nó tổ hợp kình Dương kình Dương là cri thôi nữ thì đúng rồi kình Dương nhá mà nhập vô cung tận thì rất dễ bê đ bởi vì kình Dương chính là là cái cái bộ phận sinh dụng của đàn ông cái sinh dượng của đàn ông nhưng mà tại nhưng mà tại sao nhập tặt thì này là BD nhỉ Khi mà kình Dương đi cùng với hóa kỵ á thì rất dễ Tại vì vấn đề sinh lý Á hn bị biến đổi nó bị rối loạn rối loạn chính xác học xong kình đả đó tập trung bản thân nhá chứ bây giờ có c câu hỏi gì nữa không thì để là thầy giải đáp cho các học sinh nào hả Nói chung là hai con kình đà thì đó là sát tin rồi nó nhập vào cung nào thì mình sẽ mình cũng nghĩ xấu thôi linh động nên linh động Nói chung là Cứ nắm chắc cái lý thuyết của nó trong nhập có bản mệnh thì bắt đầu các cung kia mình xoay theo xoay theo nhưng bây giờ đây anh cải cho nghe thôi Được chưa Đây là anh như cái này anh hình như cái này anh cải với Hà rồi Đà La mà nhập về cung quan đ kình là mà nhập về đường đường cung quan đây nhá như vậy này kình Dương nó chính là con gì con vo con voi Quỳ mà cái cái cung Quan Lộ á nó chính là cái cửa quan chứ bây giờ kình như nhập một cô quan Hắn giống như cái con voi á chặn mẽ cửa quan lại công danh C bắt thê đếa ch con đ con la cũng vậy ha là cái sự ngăn cản Nhưng mà con chó thì nó đỡ hơn con mii Ừ mà l có cái con chó đá như vậy là nhưng mà nó gặp nhiều cái chuyện thị phi điều tiếng hay là cái chuyện mà

### LKD-SRC-010 — Kình Dương / Đà La / Mệnh / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `quan`, `tat_ach`

**Semantic queries:**

- Kình Dương / Đà La / Mệnh / Quan trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Kình Dương / Đà La / Mệnh / Quan theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Kình Dương / Đà La / Mệnh / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

bị người ta hãm hại Nếu nhiều bộ sao xấu khi nhập và cái tổ hợ v c quan bị người ta gọi là sân chi chèn ép người ta không ủng hộ mình nhiều trong cái công việc mình phải đấu tranh Nhưng mà nếu mà nói mà cô ch triệu thì lại qu ấn Đúng rồi Khi mà Đà La kình Dương và nhập v cô ch triệu mà đắc địa nhá đắc địa mới hai mệnh phải là mệnh Thổ mệnh Kim thì mới ăn được thì như vậy nhá người như vậy là tay trắng dựng cơ đồ được chưa lá số của ông Trung kình Dương ông Trung là mệnh thiên lương không như mệnh ở đây là cái Mệnh kia cơ mệnh như kiểu là kiếm Phong Kim ấy thì đấy là cái kim đấy mệnh thằng Đức nói là cái kim Đấy được chưa Mệnh kim Ngũ hành Thái Tuế bản bệnh kiểu Ngũ hành Thái Tuế là nghĩa là sao không Thái Tuế là năm á Ừ ừ ngũ hành tháy thế theo năm của tuổi sinh nhá ông Trung mới là không quan có đà na la nhập vô ch triệu tay cắng thựng cơ đồ bạch thủ thành ra nhưng mà cung mùi đúng không Ờ lại cung mùi như vậy là cũng được đúng không Không Ừ thì được th ta hả Mệnh kim Mệnh kim thì với là Đắc cách ông ý là cái cung Quang ông kình Đà Đắc địa tại bốn cung thì tất Chử Bùi mà Ừ Thì anh đang bả Ý anh là nó Nhật tại chỗ đấy thì vẫn được là tốt đúng không đà la tại mùi vô chin Diệu tại mùi đ Quan Chi cứ miện ra bốn cung thổ là được thì nó là Đắc rồi đúng không aut đắ Nhưng Đà La mà không không hay khi nhập t th Tuất bởi vì sao Bởi vì là th Tuất nó chính là cung hai cung Thiên La Địa Võng Đà La nhập vào cung thì nó h tạo th cách là đúng là Đà La đấy mới chính là cái cái bị cách Thiên La Địa bóng luôn Thế à Ờ tức là kình đà kình mình Đà La thôi mình Đà La khi nhập vào hai cung kì Tuất thì tạo thành cái cách Thiên Lai Địa Võng hạ đến nó cực kỳ nguy hại về sức khỏe đi tù bắt bớ giă cầm là dễ bị được chưa Tại sao con kình thì l không bị mình đà nó đà là việc lưới tự hiểu là cái lưới Ừ ừ nó là cạn Bẫy á Ừ Thế sao chỉ thế sao chỉ bắt được chó không bắt được vo kin dưng không vậy đó Thì là phải nói ra thì biết mở ra là kiến thức nói thêm cho Ừ cho nên là mình đánh giá cao mình không đánh mình nếu mà mình đi học tử vi á nếu mà mình nhìn ra số mà có Đà La với thình Dương à Đà La thình Dương thì đỡ hơn đ la đ kình Dương thì Hữu kiểu kình Dương thì Hữu Dũng vô mưu thế nhưng mà người mà có Đà La thì phải hết sức cẩn thận nếu như bệnh mà sa phá tham mệnh mà trong cái tổ hợp của thiên

### LKD-SRC-011 — Kình Dương / Đà La / Mệnh / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `tai`, `tat_ach`, `co_qua`

**Semantic queries:**

- Kình Dương / Đà La / Mệnh / Quan trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Kình Dương / Đà La / Mệnh / Quan theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Kình Dương / Đà La / Mệnh / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

đồng bệnh theo cái tổ hợp của các cái bọn như th thên cơ thì mình phải trước h lưu ý cẩn thận bọn ấy chỉ muốn ăn người thôi mà không bao giờ mình ăn lại được thiên cơ là cái sự tính toán rồi thiên đồng thiên đồng nó chính là là là là thiên đồng á nó chính là cái sự không không bao giờ nhất quán Ờ nó luôn luôn linh hoạt người có sao thên đồng đ linh hoạt đ chủ động lắ thế nên là khi mà gặp con đà la nó sẽ giữ linh động hướng xấu và và nó dùng ngại cái thủ đoạn để nó đoạt được cái vấn đề đó phá than thì không phải nói nhưng mà con đấy nó đoạt được chỉ để Bích hưởng thụ thôi thưởng thụ cho bản thân Ừ nó là cái nó là cái hưởng thụ ích kỷ cho cái bản thân nó ích th ích kỷ còn Sa phá Tham thì nó luôn luôn dùng mọi thủ đoạn để nó vươt lên cho cái cuộc sống này từ từ việc tình cảm việc tiền bạc cho đến mọi thứ C thì nó chủ về mưu sẵn rồi cho nên là người có SA thiên cơ Đà La chính là là tốt nếu mà người ta [ __ ] cho mình thế nhưng mà chơi với người thiên cơ Đà La thì tính toán với hàng hàng từ ví để chung chung gì đấy ch hả cứ đấy thế nên là người nhưng mà nói chung là người mà đã có s thì gần như là mình đánh đắ là không cao rồi nhất là đàn bà mà đi với cái bộ các cái bộ hồng không cô quả mà có đà la nữa là cực kỳ vô nguy hại bởi vì V á người ta vì cái tình cảm người ta phải là dâng cả cái thân thể người ta để người ta lợi dụng người ta lưu lên đàn bà mà có tham đà nhá c y tham đà nhá ví dụ là ở tí ở ở tí này hoặc là ở dần này ở dần thân này thì gần như là có thể là dùng cái chuyện mà mà trai gái để đạt được cái mục đích luôn Cái gì Tại đâu tham đà mà có thêm ngội được cái tổ hợp nhưng mà tại mệ tại mệ thế nế Tại tại gì tại tầ không không tính không tính Ừ thì là có thể là bỏ cả thân thể để đạt được mụ đích và đàn bà nó Gọi là dâm đỉnh cao của dâm nhưng mà giàu có thì không ai định nổi người chỉ cần có tham Đà La tham tham l Đà La ở mệnh Thôi thì gọi là kinh khủng khiếp không ai có thể gọi là kh người ta gọi là dã man quan chức mà có có tham đà thì có mà ăn hối lộ gì làm nhỏ ăn hỗ độ nhỏ làm to ăn hỗ lộ to làm chất chất gọi là gọi là câu gọi là trưởng trưởng khu phố của ăn hỗ lộ nấu nồi cháo gà phải bê về hả Có sao biết B không GN cái này thì nói thôi tiếp nào có câu hỏi gì nữa không về vẫn tổ hợp về đà lai kình Dương lồng tồn Mình chỉ cần nhớ hời kyw Keyword này này

### LKD-SRC-012 — Lộc Tồn / Kình Dương / Đà La / Mệnh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `loc_ton`, `kinh_duong`, `da_la`, `luc_sat`, `thien_loc`, `kinh_da`, `menh`, `phuc`, `tat_ach`, `hoa_ky`

**Semantic queries:**

- Lộc Tồn / Kình Dương / Đà La / Mệnh trong Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi nghĩa là gì?
- Cách luận Lộc Tồn / Kình Dương / Đà La / Mệnh theo bài Sao Lộc Tồn, Kình Dương và Đà La trong Tử Vi
- Lộc Tồn / Kình Dương / Đà La / Mệnh nhập mệnh cung hạn thì luận thế nào?
- tu vi loc ton kinh duong da la luc sat thien loc

**Transcript knowledge:**

Lộc tồn chính là sự đánh đổi thì hiểu được cả ba V sao luôn Đà La mà nhập tại tật ấ lúc gi em mới nói có Kình Thương nhập tại tật thì bị cái kia rồi nếu như Đà la đà la tại vì người dễ nhiều kị không không không Cuộc đời gặp nhiều cái họa thị phi Hiểu không Mình có thể là Đà La khi nhập tật thì người đến nhiều cái vết Tràm vết bớt á vết sẹo á sẹo ngầm á sẹo ẩn á Ừ mệnh hay tật mệnh hay tật thì như vậy kình Dương nhập tật cũng nhập mệnh cũng như vậy mà dễ có vấn đề sinh lý nhất là kình Dương Đồng dục thì bây giờ chuẩn bị tiếp theo mình sẽ học về cái vòng tràng sinh thì mọi người sẽ hiểu hơn thế cái vòng Lộc Tồn thì là nó chỉ là con sao Lộc tồm này thôi đúng không em không nhớ 10 h em không nhớ cách ăn tức là em biết em biết nhưng mà em không thuộc thuộc đủ 12 cái ngôi sao vào Lộc tồn N không dạy không hèn đâ hiểu không bởi vì là Lộc tồn nóng đây An 12 sao theo như vòng thi Quế là Lộc em nhớ vài sao Thôi Lộc tồn này quan phủ này huyệt Đức này tại hao này bệnh phù này em nhớ hết đ gần như là hết đ bệnh phù này khí khí hỉ thần này vòng Việ sinh để phúc phúc đức này à không phải phúc đức mà là Phi liê này phi Liêm này rồi đến con sao chết mẹ gì nữa rồi đến con tướng quân Tướng Quân rồi sao đến con tiểu hao tiểu Hao sao đến con thanh long thanh long sao đến con con Thanh Long đến con gì nhở con lực sĩ lực sĩ sao đến bác sĩ hết anh ủng hộ biết đó là gọi là vòng bác sĩ chứ không phải gọi không phải là vòng Lộc tồn hắn gọi là vòng bác sĩ thế này Ừ em có thể đọc được đủ người ha Nhưng mà nó không Chơn Chu Ừ không thì bây giờ biết là do
