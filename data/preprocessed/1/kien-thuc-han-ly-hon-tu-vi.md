---
title: "Hạn ly hôn trong Tử Vi — Knowledge Base cho Agent"
source_files:
  - "han-ly-hon.txt"
  - "han-ly-hon.srt"
knowledge_type: "transcript_to_semantic_search_ready_markdown"
language: "vi"
domain: "tu_vi_dau_so"
topics:
  - "hạn ly hôn"
  - "hôn nhân"
  - "tình duyên"
  - "cung phu thê"
  - "cung phúc đức"
  - "mệnh thân"
  - "đại vận"
  - "tiểu hạn"
  - "lưu niên"
semantic_chunking: "Mỗi mục HLLH-* là một chunk độc lập, có tags và truy vấn gợi ý để nhúng vector/RAG."
created_from: "Transcript bài giảng về hạn ly hôn trong Tử Vi"
---

# Hạn ly hôn trong Tử Vi — Knowledge Base cho Agent

> Tài liệu này chuyển transcript thành dạng tri thức có cấu trúc để agent đọc, tra cứu ngữ nghĩa, và dùng làm rule base. Nội dung phản ánh quan điểm trong bài giảng Tử Vi; không nên dùng như kết luận tuyệt đối cho đời sống thật.

## Cách dùng cho agent / RAG

- Dùng các heading `HLLH-*` làm đơn vị chunk khi đưa vào semantic search.
- Mỗi chunk có `tags` và `semantic_queries` để tăng khả năng truy hồi theo câu hỏi tự nhiên.
- Khi trả lời người dùng, luôn nói theo hướng **khả năng, khuynh hướng, dấu hiệu**, không nói kiểu định mệnh chắc chắn.
- Nếu luận lá số cụ thể, phải xét tổng thể: **Mệnh/Thân → Phúc Đức → Phu Thê → Đại vận/Tiểu hạn/Lưu niên**.
- Không dùng một sao đơn lẻ để kết luận ly hôn.

---

# 0. Tóm tắt cực ngắn

**Luận hạn ly hôn trong Tử Vi không bắt đầu từ cung Phu Thê.** Trước hết phải xét nền tính cách và duyên nghiệp qua **Mệnh/Thân**, sau đó xét **Phúc Đức** như môi trường gieo duyên, rồi mới xét **Phu Thê** như hoàn cảnh hôn nhân và “ngòi nổ”. Sau khi thấy nền lá số có nguy cơ, mới tìm **đại vận** và **tiểu hạn/lưu niên** kích phát.

Nguyên tắc trọng tâm: **không có lá số nào mặc định bắt buộc ly hôn**. Luận hôn nhân phải hiểu thời đại, thời thế, văn hóa xã hội và mức chịu đựng của con người trong từng thời kỳ.

---

# 1. Từ điển thuật ngữ chuẩn hóa

## 1.1. Cung / vùng xét

| Thuật ngữ | Đồng nghĩa / alias | Ý nghĩa trong bài |
|---|---|---|
| **Mệnh** | Cung Mệnh | Nền tính cách, bản chất con người, xu hướng tình cảm |
| **Thân** | Mệnh Thân | Đời sống thực hành, hậu vận, cách con người vận hành trong đời |
| **Mệnh Tài Quan** | Tam hợp Mệnh-Tài-Quan | Cụm cung để đánh giá tổng lực bản thân, tài năng, tham vọng, khí chất |
| **Phúc Đức** | Cung Phúc, Phúc | Môi trường gieo duyên, nền phúc, dòng họ, nền nhân quả/hoàn cảnh hỗ trợ |
| **Phu Thê** | Hôn phối, cung hôn phối, cung vợ chồng | Hoàn cảnh hôn nhân, cách hai người đối đãi sau khi kết hôn |
| **Đại vận** | Vận 10 năm | Giai đoạn lớn dễ xảy ra biến cố |
| **Tiểu hạn** | Hạn năm | Điểm kích phát theo năm |
| **Lưu niên** | Năm lưu | Tín hiệu năm cụ thể, dùng cùng tiểu hạn |

## 1.2. Nhóm sao / cách gọi tắt

| Nhóm | Thành phần chính | Ý nghĩa nhanh |
|---|---|---|
| **Đào Hồng Hỷ** | Đào Hoa, Hồng Loan, Thiên Hỷ | Bộ sao ái tình, duyên, tình cảm mạnh nhất trong bài |
| **Không Kiếp** | Địa Không, Địa Kiếp | Phá, đốt, làm rỗng, làm đứt gãy, biến động mạnh |
| **Linh Hỏa** | Linh Tinh, Hỏa Tinh | Sát tinh nóng, gây bốc phát, thiêu đốt, bất ổn |
| **Kình Đà** | Kình Dương, Đà La | Sát tinh cắt, chém, kẹt, đau, va chạm |
| **Không Vong** | Thiên Không, Địa Không, Tuần, Triệt | Làm rỗng, triệt hạ, thiêu giảm duyên/tài |
| **Cô Quả** | Cô Thần, Quả Tú | Cô độc, chậm duyên, lẻ loi, cách trở tình cảm |
| **Hồng Không Cô Quả** | Hồng Loan + Thiên Không + Cô Thần/Quả Tú | Cách rất xấu cho tình duyên: ly hôn, ế, đổ vỡ, cô độc |
| **Tang Hổ Khốc Hư** | Tang Môn, Bạch Hổ, Thiên Khốc, Thiên Hư | Buồn đau, khóc lóc, tang thương, vất vả lương duyên |
| **Lục Quý / Quý tinh** | Ân Quang, Thiên Quý, Thiên Quan, Thiên Phúc, Thiên Khôi, Thiên Việt | Tình nghĩa, lý trí, giáo dục, quý nhân, khả năng hóa giải |
| **Pháp lý / kiện tụng** | Thái Tuế, Thiên Hình, Quan Phù, Quan Phủ, Phục Binh | Tòa án, tranh chấp, thủ tục, lộ chuyện, xử án |
| **Dâm tinh / đào hoa tinh** | Đào Hoa, Hồng Loan, Văn Xương, Văn Khúc, Thiên Diêu, Thiên Y, Điếu Khách | Tăng nhu cầu yêu, được yêu, phong lưu, dễ nhiều duyên |

---

# 2. Semantic chunks / Rule base

## HLLH-001 — Không có lá số nào mặc định bắt buộc ly hôn

**tags:** `nguyen_ly`, `thoi_the`, `ly_hon`, `khong_tuyet_doi_hoa`

**semantic_queries:**
- Có lá số nào chắc chắn ly hôn không?
- Luận ly hôn trong Tử Vi có tuyệt đối không?
- Vì sao phải xét thời đại khi luận hôn nhân?

**knowledge:**

Trong bài giảng, nguyên tắc đầu tiên là **không có lá số nào quy chuẩn tuyệt đối rằng người đó bắt buộc phải ly hôn**. Ly hôn là hiện tượng xã hội thay đổi theo thời đại. Ngày xưa, dù hôn nhân trục trặc, bạo lực, rượu chè, hoặc xung đột, nhiều cặp vẫn ở với nhau vì chuẩn mực xã hội khác. Thời hiện đại, mức chấp nhận thay đổi nên cùng một cấu trúc lá số có thể biểu hiện thành ly hôn, ly thân, đổ vỡ, hoặc trục trặc mạnh.

Khi luận Tử Vi về hôn nhân, agent phải đặt lá số vào **bối cảnh thời thế**. Không nên nói “lá số này chắc chắn ly hôn” như một định mệnh cứng. Nên diễn đạt: “lá số có dấu hiệu hôn nhân trục trặc, dễ đứt gãy nếu gặp vận kích phát”.

---

## HLLH-002 — Thứ tự xét hạn ly hôn: Mệnh/Thân → Phúc Đức → Phu Thê → Vận

**tags:** `quy_trinh_luan`, `menh_than`, `phuc_duc`, `phu_the`, `van_han`

**semantic_queries:**
- Luận ly hôn phải xét cung nào trước?
- Có nên xem thẳng cung Phu Thê khi hỏi hôn nhân không?
- Quy trình xét lá số ly hôn trong Tử Vi là gì?

**knowledge:**

Bài giảng nhấn mạnh không được nhảy thẳng vào cung Phu Thê để phán hôn nhân. Trật tự luận nên là:

1. **Mệnh/Thân**: xét bản chất con người, khí chất, mức đào hoa, độ cực đoan, khả năng giữ quan hệ.
2. **Phúc Đức**: xét nền phúc, môi trường gieo duyên, dòng họ, hoàn cảnh hỗ trợ hay phá tình duyên.
3. **Phu Thê**: xét hoàn cảnh hôn nhân sau khi thành đôi, cách hai người đối đãi, mức bền/chặt hay đứt gãy.
4. **Đại vận, Tiểu hạn, Lưu niên**: tìm thời điểm kích phát sự việc.

Cung Phu Thê là bước quan trọng nhưng không phải bước đầu tiên. Nếu chỉ thấy cung Phu Thê xấu mà Mệnh/Thân và Phúc Đức tốt, kết luận phải mềm hơn.

---

## HLLH-003 — Heuristic tỷ trọng: Mệnh xấu 50–60%, Phúc xấu thêm khoảng 20%, Phu Thê là ngòi nổ cuối

**tags:** `ty_trong`, `risk_score`, `menh`, `phuc`, `phu_the`

**semantic_queries:**
- Tỷ trọng Mệnh Phúc Phu khi luận ly hôn là gì?
- Mệnh xấu và Phúc xấu ảnh hưởng bao nhiêu đến hôn nhân?
- Cung Phu Thê đóng vai trò gì trong hạn ly hôn?

**knowledge:**

Theo cách diễn giải trong bài, nếu **Mệnh/Thân quá xấu về ái tình** thì có thể coi nền rủi ro trục trặc lương duyên đã khoảng **50–60%**. Nếu **Phúc Đức xấu**, nhất là gặp Hóa Kỵ, Cô Quả, sát tinh, thì cộng thêm khoảng **20%** nguy cơ. Phần còn lại nằm ở **Phu Thê**: nếu cung Phu Thê cũng bị sát tinh/Không Vong/Cô Quả đánh mạnh thì nó giống như thao tác **bóp cò**, kích hoạt đổ vỡ.

Đây không phải công thức toán học. Nó là heuristic để agent hiểu mức ưu tiên khi đọc lá số: **nền người trước, nền phúc sau, hôn phối là điểm chốt, vận là thời điểm nổ**.

---

## HLLH-004 — Đào Hoa, Hồng Loan, Thiên Hỷ là bộ ái tình mạnh nhất cần xét sớm

**tags:** `dao_hoa`, `hong_loan`, `thien_hy`, `ai_tinh`, `duyen`

**semantic_queries:**
- Sao nào quan trọng nhất khi xét tình duyên?
- Đào Hoa Hồng Loan Thiên Hỷ có vai trò gì trong ly hôn?
- Khi xem hôn nhân nên nhìn Đào Hồng ở đâu?

**knowledge:**

Bài giảng xem **Đào Hoa, Hồng Loan, Thiên Hỷ** là nhóm sao đương đại mạnh nhất về ái tình. Khi xét lương duyên, cần nhìn thế đứng của Đào Hoa và Hồng Loan ngay từ đầu, **không nhất thiết chúng nằm ở cung nào**. Dù ở Mệnh, Tài, Quan, Di, hay cung khác, nếu Đào Hồng bị sát tinh hoặc Không Vong xâm phạm thì duyên dễ bị trục trặc.

Nếu Đào Hoa/Hồng Loan sáng sủa, không bị Không Kiếp, Linh Hỏa, Kình Đà, Tuần/Triệt phá, thì đó là tín hiệu duyên tốt hơn. Nếu bị triệt hạ, phải đánh dấu nguy cơ trục trặc trước hoặc sau hôn nhân.

---

## HLLH-005 — Đào Hồng gặp Không Kiếp, Linh Hỏa, Kình Đà thì tình duyên dễ trục trặc

**tags:** `dao_hong_sat_tinh`, `khong_kiep`, `linh_hoa`, `kinh_da`, `truc_trac_tinh_duyen`

**semantic_queries:**
- Đào Hoa gặp Địa Không Địa Kiếp thì sao?
- Hồng Loan gặp Kình Dương Đà La có xấu không?
- Đào Hồng bị sát tinh đánh thì luận tình duyên thế nào?

**knowledge:**

Nếu **Đào Hoa** hoặc **Hồng Loan** gặp các sát tinh như **Địa Không, Địa Kiếp, Linh Tinh, Hỏa Tinh, Kình Dương, Đà La**, hoặc bị **Tuần/Triệt/Không Vong** triệt hạ, thì tình duyên thường có dấu hiệu trục trặc. Trục trặc có thể xảy ra trước hôn nhân như yêu nhiều mà không thành, hoặc sau hôn nhân như lạnh nhạt, ngoại tình, ly thân, ly hôn.

Cách nói nên dùng: “duyên bị phá”, “duyên bị đốt”, “duyên bị chém/cắt”, “ái tình có biến động”. Không nên chỉ từ một tổ hợp này mà kết luận ngay là ly hôn; cần xét tiếp Mệnh, Phúc và Phu Thê.

---

## HLLH-006 — Không Vong triệt hạ tình và tiền

**tags:** `khong_vong`, `tinh_tien`, `thien_khong`, `dia_khong`, `tuan_triet`, `the_tai`

**semantic_queries:**
- Không Vong ảnh hưởng tình duyên như thế nào?
- Vì sao cung Phu Thê kỵ Thiên Không Địa Không Tuần Triệt?
- Tình và tiền trong Tử Vi bị Không Vong phá ra sao?

**knowledge:**

Bài giảng liên hệ tình cảm với khái niệm **Thê Tài**: tình và tiền là hai thứ có thể bị đo, bị mất, bị triệt hạ. Vì vậy các bộ **Không Vong** như **Thiên Không, Địa Không, Tuần, Triệt** rất kỵ với chuyện tình duyên và cung Phu Thê.

Khi Không Vong đánh vào duyên, nó không nhất thiết làm “không có duyên”, mà thường làm duyên **sớm nở sớm tàn**, có rồi mất, yêu nhanh bỏ nhanh, cưới nhanh vỡ nhanh, hoặc tình cảm bị giảm chất lượng. Nếu duyên ban đầu là 100%, Không Vong có thể làm nó suy giảm mạnh.

---

## HLLH-007 — Đào Hoa gặp Thiên Không: tài hoa nhưng bạc mệnh tình duyên

**tags:** `dao_hoa_thien_khong`, `bac_menh`, `long_dong`, `khong_vong`

**semantic_queries:**
- Đào Hoa ngộ Thiên Không nghĩa là gì?
- Tại sao Đào Hoa Thiên Không lại long đong?
- Đào Hoa gặp Không Vong có phải xấu tình duyên không?

**knowledge:**

Bài giảng nhắc cách cổ: **“Đào Hoa lại ngộ Thiên Không”** thường chỉ người có tài, có duyên, có khả năng cầm kỳ thi họa, cơ mưu quyền biến, nhưng lại bạc mệnh hoặc long đong về tình cảm. Lý do là Đào Hoa chủ duyên tình, còn Thiên Không thuộc nhóm Không Vong, có tính thiêu đốt hoặc làm rỗng duyên.

Agent nên hiểu đây là một tín hiệu tình duyên bị hụt, bị đứt, không bền, không nên diễn giải thành “không có ai yêu”. Cách đúng hơn: **có duyên nhưng khó giữ duyên**.

---

## HLLH-008 — Mệnh nữ quá mạnh/quá giỏi có thể là dấu hiệu hôn nhân dễ lệch trục

**tags:** `menh_nu`, `qua_manh`, `am_duong`, `hon_nhan`, `can_bang`

**semantic_queries:**
- Mệnh nữ quá giỏi có ảnh hưởng hôn nhân không?
- Vì sao nữ mệnh quá mạnh dễ trục trặc lương duyên?
- Luận phụ nữ tài giỏi trong hôn nhân theo bài giảng này như thế nào?

**knowledge:**

Theo quan điểm trong bài giảng, nếu lá số nữ quá mạnh, quá giỏi, quá quyết đoán, có tham vọng lớn, làm lãnh đạo, kiếm nhiều tiền, bản lĩnh vượt trội, thì cần đánh dấu khả năng hôn nhân dễ có vấn đề. Lý do được giảng là trong cấu trúc gia đình truyền thống, khi người nữ vượt trội quá xa người nam về bản lĩnh/quyết đoán, quan hệ âm dương dễ mất cân bằng.

Khi dùng chunk này, agent phải diễn đạt cẩn trọng vì đây là quan điểm từ bài giảng, không phải quy tắc xã hội tuyệt đối. Nên nói: “trong hệ luận của bài này, nữ mệnh quá vượng có thể làm tăng nguy cơ lệch trục hôn nhân nếu không có yếu tố cân bằng”.

---

## HLLH-009 — Mệnh đào hoa chưa chắc lẳng lơ; cần phụ tinh kích hoạt

**tags:** `menh_dao_hoa`, `lang_lo`, `da_tinh`, `phu_tinh`, `dam_tinh`

**semantic_queries:**
- Mệnh có Tham Lang Liêm Trinh có phải lẳng lơ không?
- Làm sao biết một người đào hoa hay phong lưu?
- Chính tinh đa tình và phụ tinh đào hoa khác nhau thế nào?

**knowledge:**

Các chính tinh hoặc bộ cách như **Tham Lang, Liêm Trinh, Thiên Lương, Thiên Tướng, Cự Môn, Thiên Đồng** có thể mang thiên hướng đa tình, thích được yêu, thích được cưng chiều, thích sự nhẹ nhàng. Tuy nhiên, chỉ có chính tinh đa tình chưa đủ để kết luận người đó lẳng lơ hoặc không chung thủy.

Cần xét thêm phụ tinh đào hoa/dâm tinh như **Đào Hoa, Hồng Loan, Văn Xương, Văn Khúc, Thiên Diêu, Thiên Y, Điếu Khách**, đặc biệt khi các sao này nằm ở Mệnh hoặc tam hợp Mệnh-Tài-Quan. Khi phụ tinh ái tình quá mạnh, nhu cầu yêu và được yêu tăng lên, từ đó độ chung thủy phải được cân nhắc kỹ.

---

## HLLH-010 — Các sao đào hoa/dâm tinh làm tăng nhu cầu yêu và được yêu

**tags:** `dam_tinh`, `dao_hoa_tinh`, `van_xuong`, `van_khuc`, `thien_dieu`, `thien_y`, `dieu_khach`

**semantic_queries:**
- Văn Xương Văn Khúc có phải dâm tinh không?
- Thiên Diêu Thiên Y ảnh hưởng tình duyên ra sao?
- Bộ sao nào làm tăng tính đào hoa phong lưu?

**knowledge:**

Trong bài, nhóm phụ tinh làm tăng tính đào hoa gồm **Đào Hoa, Hồng Loan, Văn Xương, Văn Khúc, Thiên Diêu, Thiên Y, Điếu Khách**. Các sao này làm khởi tình yêu mạnh, tăng nhu cầu được yêu, muốn quen nhiều người, thích cảm giác tình cảm, dễ phong lưu hoặc đa tình.

Ví dụ, **Thiên Đồng đi cùng Xương Khúc** có thể tạo tính phiêu, đào hoa, phong lưu. **Thiên Diêu** được nhắc với sắc thái phóng đãng, khi tỏ khi mờ, phong dâm. Tuy nhiên, mức biểu hiện vẫn phải cân bằng bằng quý tinh, Thiên Hình, giáo dục và toàn cục lá số.

---

## HLLH-011 — Quý tinh và Thiên Hình có thể khắc chế đào hoa/dâm tinh

**tags:** `hoa_giai`, `quy_tinh`, `luc_quy`, `thien_hinh`, `giao_duc`, `ly_tri`

**semantic_queries:**
- Sao nào khắc chế tính đào hoa?
- Ân Quang Thiên Quý có giúp giữ tình duyên không?
- Thiên Hình ảnh hưởng sự chung thủy thế nào?

**knowledge:**

Các sao **Ân Quang, Thiên Quý, Thiên Quan, Thiên Phúc, Thiên Khôi, Thiên Việt** được gọi chung là nhóm quý tinh trong bài. Chúng có thể khắc chế bớt tính đào hoa, giúp người có nhu cầu yêu nhiều nhưng biết dùng lý trí, giáo dục, đạo đức hoặc sự tự trọng để kiềm chế.

**Thiên Hình** cũng là sao có tính quy tắc, kỷ luật, khuôn phép, có thể giúp kiểm soát dục tính hoặc đào hoa tinh. Khi Mệnh có đào hoa/dâm tinh mạnh nhưng đồng thời có nhiều quý tinh và Thiên Hình tốt, không nên kết luận người đó chắc chắn lăng nhăng.

---

## HLLH-012 — Tang Môn, Bạch Hổ, Khốc Hư, Tang Hổ là bộ rất vất vả lương duyên

**tags:** `tang_mon`, `bach_ho`, `khoc_hu`, `tang_ho`, `ly_hon`, `kho_chong`

**semantic_queries:**
- Tang Môn ở Mệnh có xấu tình duyên không?
- Tang Hổ Khốc Hư ảnh hưởng hôn nhân ra sao?
- Bộ sao nào dễ ly hôn hoặc khóc chồng?

**knowledge:**

Bài giảng đánh giá **Tang Môn, Bạch Hổ, Khốc Hư, Tang Hổ** là nhóm rất xấu cho lương duyên khi nhập Mệnh hoặc Phu Thê. Nếu Tang Môn nhập Mệnh hoặc cung Phu Thê, hoặc bộ Khốc Hư/Tang Hổ đánh mạnh, người đó thường vất vả tình duyên, dễ ly hôn, dễ khóc vì chồng/vợ, hoặc có hoàn cảnh hôn nhân buồn đau.

Cách diễn đạt mềm: “hôn nhân dễ có nước mắt, đau buồn, chia lìa hoặc gánh nặng tinh thần”. Không nên nói thẳng là “chôn chồng” nếu không có đủ dữ kiện và không phù hợp bối cảnh tư vấn.

---

## HLLH-013 — Hồng Không Cô Quả là cách rất độc cho tình duyên

**tags:** `hong_khong_co_qua`, `hong_loan`, `thien_khong`, `co_than`, `qua_tu`, `e`, `ly_hon`

**semantic_queries:**
- Hồng Không Cô Quả là gì?
- Hồng Loan Thiên Không Cô Quả có xấu hôn nhân không?
- Cách nào dễ ế nặng hoặc ly hôn?

**knowledge:**

**Hồng Không Cô Quả** được bài giảng xem là một cách rất độc trong tình duyên. Cách này thường được hiểu là sự phối hợp của **Hồng Loan**, **Thiên Không**, và **Cô Thần/Quả Tú**. Nó có thể biểu hiện thành ế nặng, tình duyên đổ vỡ, ly hôn, hoặc cô độc trong quan hệ.

Tuy nhiên, bài giảng cũng nhấn mạnh **không có số sát chồng**. Nếu lá số báo hiệu người phối ngẫu dễ mất sớm hoặc hôn nhân gãy, nên hiểu là hai lá số có duyên nghiệp hấp dẫn nhau, không nên đổ lỗi đạo đức cho một người.

---

## HLLH-014 — Mệnh có Cô Thần/Quả Tú làm tăng độ chậm muộn và cô độc tình duyên

**tags:** `co_than`, `qua_tu`, `menh_than`, `cham_duyen`, `co_doc`

**semantic_queries:**
- Cô Thần Quả Tú ở Mệnh ảnh hưởng tình duyên thế nào?
- Mệnh Thân có Cô Quả có dễ muộn hôn nhân không?
- Cô Quả có phải dấu hiệu ly hôn không?

**knowledge:**

Khi **Cô Thần** hoặc **Quả Tú** nằm ở Mệnh/Thân, người đó dễ có sắc thái cô độc, chậm duyên, khó mở lòng, khó đồng hành lâu dài, hoặc duyên tình vất vả. Cô Quả không tự nó khẳng định ly hôn, nhưng khi đi cùng Đào Hồng bị phá, Phúc xấu, Phu Thê sát tinh, thì nó làm tăng nguy cơ đứt gãy.

Nếu chỉ có Cô Quả nhưng nhiều quý tinh, Phu Thê đẹp, vận không kích phá, nên luận thành chậm duyên hoặc ít duyên hơn là ly hôn.

---

## HLLH-015 — Phúc Đức là môi trường gieo duyên, rất quan trọng khi luận hôn nhân

**tags:** `phuc_duc`, `moi_truong_gieo_duyen`, `hon_nhan`, `nhan_qua`

**semantic_queries:**
- Cung Phúc Đức ảnh hưởng hôn nhân như thế nào?
- Vì sao xem ly hôn phải xét cung Phúc?
- Phúc Đức xấu có làm lương duyên vất vả không?

**knowledge:**

Cung **Phúc Đức** không chỉ nói về dòng họ hay phúc báu, mà trong bài này còn được xem như **môi trường gieo duyên**. Nếu Phúc Đức tốt, hôn nhân có nền nâng đỡ, dễ gặp người tử tế, dễ có sự cứu giải khi trục trặc. Nếu Phúc Đức xấu, môi trường duyên nợ dễ đen, thị phi, khó khăn, không thuận lợi.

Vì vậy, sau khi xét Mệnh/Thân, agent phải xét Phúc Đức trước khi kết luận Phu Thê. Phúc xấu làm nền quan hệ dễ trục trặc, dù cung Phu Thê chưa quá xấu.

---

## HLLH-016 — Phúc Đức kỵ Hóa Kỵ, Cô Quả và sát tinh

**tags:** `phuc_hoa_ky`, `phuc_co_qua`, `phuc_sat_tinh`, `thi_phi`, `xau_hon_nhan`

**semantic_queries:**
- Phúc Đức có Hóa Kỵ thì sao?
- Phúc có Cô Thần Quả Tú ảnh hưởng hôn nhân thế nào?
- Phúc Đức gặp sát tinh có xấu tình duyên không?

**knowledge:**

Theo nghiệm lý trong bài, **Phúc Đức có Hóa Kỵ** là rất xấu. Nó chỉ môi trường gieo duyên nhiều thị phi, đen, làm gì cũng khó, tình duyên dễ vướng mắc. Ngoài Hóa Kỵ, Phúc Đức cũng kỵ **Cô Thần, Quả Tú** và các sát tinh như **Địa Không, Địa Kiếp, Kình Đà, Linh Hỏa**.

Nếu Phúc có Hóa Kỵ/Cô Quả/Sát tinh mà Mệnh cũng đào hoa hoặc Phu Thê bị Không Vong, nguy cơ hôn nhân đổ vỡ tăng mạnh.

---

## HLLH-017 — Cung Phu Thê là hoàn cảnh hôn nhân, không chỉ là hình dáng/nghề nghiệp người phối ngẫu

**tags:** `phu_the`, `hoan_canh_hon_nhan`, `vo_chong`, `khong_chi_hinh_dang`

**semantic_queries:**
- Cung Phu Thê biểu diễn điều gì?
- Có nên dùng cung Phu Thê để đoán hình dáng chồng vợ không?
- Phu Thê là hoàn cảnh hôn nhân nghĩa là gì?

**knowledge:**

Bài giảng nhấn mạnh: cung **Phu Thê** chủ yếu biểu diễn **quá trình và hoàn cảnh hôn nhân sau khi kết hôn**: hai người đối đãi với nhau ra sao, tình nghĩa thế nào, có keo sơn hay lạnh nhạt, có thật lòng hay giả tạo, có bền hay dễ đứt.

Không nên sa vào việc chỉ dùng Phu Thê để đoán hình dáng, nghề nghiệp, giàu nghèo của vợ/chồng. Một người ngoài xã hội có thể dữ dằn nhưng về nhà vẫn thương vợ con; vì vậy Phu Thê cần đọc như **tương quan hôn nhân**, không chỉ như hồ sơ cá nhân của phối ngẫu.

---

## HLLH-018 — Cung Phu Thê xấu là “ngòi nổ” khi Mệnh và Phúc đã xấu

**tags:** `phu_the_xau`, `ngoi_no`, `kich_phat`, `ly_hon`, `bo_co`

**semantic_queries:**
- Cung Phu Thê đóng vai trò ngòi nổ ly hôn như thế nào?
- Khi nào cung Phu Thê xấu dẫn đến ly hôn?
- Mệnh Phúc xấu nhưng Phu Thê tốt thì có ly hôn không?

**knowledge:**

Nếu Mệnh/Thân và Phúc Đức đã xấu, cung Phu Thê đóng vai trò như **cò súng**. Mệnh và Phúc giống như súng và viên đạn; Phu Thê xấu là thao tác bóp cò. Khi Phu Thê có sát tinh/Không Vong/Cô Quả đánh mạnh, khả năng đổ vỡ tăng mạnh.

Ngược lại, nếu Mệnh và Phúc xấu nhưng Phu Thê có nhiều quý tinh, tình nghĩa lớn, thì có thể chỉ là lận đận ban đầu, muộn duyên, xa cách, hoặc trục trặc nhưng không hẳn bỏ nhau.

---

## HLLH-019 — Phu Thê kỵ Không Vong, Cô Quả và sát tinh

**tags:** `phu_the_khong_vong`, `phu_the_co_qua`, `phu_the_sat_tinh`, `dia_khong`, `thien_khong`, `tuan_triet`, `kinh_da`

**semantic_queries:**
- Cung Phu Thê gặp Thiên Không Địa Không thì sao?
- Phu Thê có Kình Đà Linh Hỏa có dễ ly hôn không?
- Sao nào xấu nhất khi vào cung Phu Thê?

**knowledge:**

Cung Phu Thê rất kỵ các sao/cách: **Thiên Không, Địa Không, Địa Kiếp, Tuần, Triệt, Cô Thần, Quả Tú, Kình Dương, Đà La, Linh Tinh, Hỏa Tinh**, và các bộ Tang Hổ/Khốc Hư. Chỉ cần sát tinh đánh mạnh một phát vào Phu Thê trong khi nền Mệnh/Phúc đã xấu, khả năng hôn nhân đổ vỡ rất cao.

Không Vong trong Phu Thê làm tình cảm bị rỗng, mất chất, không thật lòng, hoặc không đi đến cuối đường. Kình Đà có tính cắt/chém/kẹt. Linh Hỏa/Không Kiếp có tính đốt/phá. Cô Quả tạo cô độc, cách trở.

---

## HLLH-020 — Phu Thê có nhiều quý tinh thì tình nghĩa lớn, có khả năng giữ hôn nhân

**tags:** `phu_the_quy_tinh`, `an_quang`, `thien_quy`, `khoi_viet`, `quan_phuc`, `tinh_nghia`

**semantic_queries:**
- Cung Phu Thê có Ân Quang Thiên Quý thì sao?
- Quý tinh trong Phu Thê có cứu hôn nhân không?
- Khôi Việt Quan Phúc ở Phu Thê có tốt không?

**knowledge:**

Nếu cung Phu Thê có nhiều quý tinh như **Ân Quang, Thiên Quý, Thiên Khôi, Thiên Việt, Thiên Quan, Thiên Phúc**, thì tình nghĩa trong hôn nhân lớn. Dù các yếu tố khác có trục trặc, người ta vẫn có khả năng nhường nhịn, biết điều, có ân nghĩa, hoặc được hoàn cảnh nâng đỡ.

Bài giảng cho rằng khi xem Phu Thê, đừng vội mừng vì nhiều Lộc hay quyền lực. Quan trọng hơn là có **quý tinh tình nghĩa**. Lấy người giàu nhưng không yêu thương, không chăm, không chia sẻ thì chưa chắc bằng người vừa phải nhưng có tình nghĩa.

---

## HLLH-021 — Quý tinh đi cùng sát tinh mạnh: bỏ thì thương, vương thì tội

**tags:** `quy_tinh_sat_tinh`, `bo_thi_thuong_vuong_thi_toi`, `nghiep_tinh`, `hon_nhan_kho_bo`

**semantic_queries:**
- Phu Thê vừa có quý tinh vừa có sát tinh thì luận thế nào?
- Vì sao có người khổ mà không ly hôn được?
- Ân Quang Thiên Quý đi cùng Địa Không Địa Kiếp nghĩa là gì?

**knowledge:**

Nếu cung Phu Thê đồng thời có nhiều quý tinh và nhiều sát tinh, tình huống không đơn giản là tốt hay xấu. Bài giảng gọi đây là thế **“bỏ thì thương, vương thì tội”**: ở thì khổ, bỏ thì không đành; có thể đánh nhau, ngoại tình, đau khổ, nhưng vẫn khó dứt.

Đặc biệt, **Ân Quang, Thiên Quý** đi với **Địa Không, Địa Kiếp** trong Phu Thê có thể thành dạng nghiệp tình: gắn kết vì ân nghĩa nhưng cũng làm khổ nhau. Đây là kiểu hôn nhân có dây ràng buộc mạnh, không nên luận đơn giản là được cứu hoàn toàn.

---

## HLLH-022 — Lộc ở Phu Thê không đồng nghĩa hôn nhân hạnh phúc

**tags:** `loc_phu_the`, `giau_ngheo`, `hanh_phuc`, `tinh_nghia`

**semantic_queries:**
- Phu Thê có Lộc Tồn có chắc hạnh phúc không?
- Cung Phu Thê nhiều Lộc có tốt hôn nhân không?
- Giàu có trong cung Phu Thê có bằng tình nghĩa không?

**knowledge:**

Bài giảng cảnh báo không nên thấy cung Phu Thê có nhiều Lộc, Tả Hữu, Ấn Tướng, Lộc Tồn hoặc cách quyền quý mà vội kết luận hôn nhân hạnh phúc. Hôn nhân cần tình nghĩa và sự đối đãi thật lòng. Một người phối ngẫu giàu nhưng không yêu, không cho tiền, không chăm sóc, thì giá trị hôn nhân vẫn thấp.

Khi agent đánh giá hôn nhân, nên ưu tiên **quý tinh và tình nghĩa** hơn là chỉ đọc Lộc/quyền/danh trong cung Phu Thê.

---

## HLLH-023 — Đà La Thiên Không ở Phu Thê: dễ có sự không thật lòng, lừa dối, đổ vỡ

**tags:** `da_la`, `thien_khong`, `phu_the`, `lua_doi`, `gia_tao`, `ly_hon`

**semantic_queries:**
- Đà La Thiên Không ở cung Phu Thê là gì?
- Phu Thê có Đà La Thiên Không có dễ ly hôn không?
- Cách nào chỉ sự lừa dối trong hôn nhân?

**knowledge:**

Trong ví dụ lá số của bài, cung Phu Thê có **Đà La + Thiên Không** được xem là một cấu trúc xấu, liên quan đến sự không thật lòng, lừa lọc, giả tạo, không thấu hiểu nhau. Người giảng nói trong tư vấn thực tế không nên nói thẳng “chồng/vợ chắc chắn ngoại tình, lừa dối”, mà nên diễn đạt mềm: “vợ chồng khó thấu hiểu, dễ có chuyện chưa thật lòng, tình cảm bị triệt hạ”.

Khi có phản hồi thực tế, ví dụ này được liên hệ với việc chồng lừa dối/giả tạo và hôn nhân đổ vỡ.

---

## HLLH-024 — Không có “số sát chồng”; nên hiểu là duyên nghiệp tương ứng giữa hai lá số

**tags:** `khong_sat_chong`, `duyen_nghiep`, `dao_duc_luan`, `trach_do_loi`

**semantic_queries:**
- Có số sát chồng không?
- Hồng Không Cô Quả có phải sát chồng không?
- Khi lá số báo chồng mất sớm nên nói thế nào?

**knowledge:**

Bài giảng nói rõ: **không có số sát chồng** theo nghĩa đổ lỗi cho người phụ nữ làm chồng chết. Nếu lá số cho thấy người phối ngẫu dễ yểu, dễ chia lìa, hoặc hôn nhân có tang thương, nên hiểu theo nguyên lý duyên nghiệp: người có cấu trúc số như vậy sẽ gặp/thu hút người phối ngẫu có cấu trúc tương ứng.

Agent khi tư vấn phải tránh ngôn ngữ gây hại như “chị sát chồng”. Cách nói an toàn hơn: “duyên phối ngẫu trong lá số có dấu hiệu nặng, cần xem thêm lá số người kia và vận hạn cụ thể”.

---

## HLLH-025 — Đại vận ly hôn thường liên quan Cô Quả, pháp lý, Hóa Kỵ, Đào Hồng bị phá

**tags:** `dai_van`, `co_qua`, `phap_ly`, `hoa_ky`, `dao_hong_khong_kiep`, `han_ly_hon`

**semantic_queries:**
- Đại vận nào dễ ly hôn?
- Hạn đến Cô Quả có ly hôn không?
- Vận pháp lý có liên quan ly hôn không?

**knowledge:**

Sau khi xác định lá số có nền hôn nhân dễ trục trặc, cần tìm đại vận kích phát. Các đại vận dễ báo trục trặc/lý hôn gồm:

- Đại vận vào tam hợp có **Cô Thần/Quả Tú**.
- Đại vận có bộ **kiện tụng/pháp lý** như Thái Tuế, Thiên Hình, Quan Phù, Quan Phủ, Phục Binh.
- Đại vận có **Hóa Kỵ** hoặc nhiều thị phi.
- Đại vận có **Đào Hồng** nhưng gặp **Không Kiếp/Không Vong**, tức phát lộ đào hoa đồng thời đứt duyên.

Không nên chỉ thấy đại vận Cô Quả mà kết luận ly hôn nếu người đó chưa kết hôn hoặc tuổi vận không hợp bối cảnh. Phải đặt vào đời sống thật.

---

## HLLH-026 — Thái Tuế trong vận làm sự việc phơi bày, chính danh, có tính xử án

**tags:** `thai_tue`, `thien_hinh`, `quan_phu`, `quan_phu_2`, `phuc_binh`, `toa_an`, `phap_ly`

**semantic_queries:**
- Thái Tuế trong đại vận ly hôn nghĩa là gì?
- Vận Thái Tuế Thiên Hình có dễ ra tòa không?
- Sao nào chỉ thủ tục ly hôn pháp lý?

**knowledge:**

Trong bài, **Thái Tuế** được ví như quan tòa hoặc ánh sáng chính danh: khi vào vận Thái Tuế, những chuyện sai, chuyện bị giấu trong quá khứ dễ bị đưa ra ánh sáng. Nếu vận Thái Tuế đi cùng **Thiên Hình, Quan Phù, Quan Phủ, Phục Binh**, thì dễ có yếu tố tranh chấp, kiện tụng, pháp lý, xử án.

Trong hạn hôn nhân, đây là nhóm sao quan trọng để đoán giai đoạn làm thủ tục ly hôn, tranh chấp, ra tòa, hoặc phân xử rõ ràng.

---

## HLLH-027 — Tiểu hạn/lưu niên là điểm kích phát trong đại vận

**tags:** `tieu_han`, `luu_nien`, `kich_phat`, `dai_van`, `tim_nam_ly_hon`

**semantic_queries:**
- Làm sao tìm năm ly hôn trong đại vận?
- Tiểu hạn nào kích hoạt ly hôn?
- Lưu niên có vai trò gì khi xét hạn hôn nhân?

**knowledge:**

Quy trình thời điểm: trước hết tìm đại vận có nền dễ xảy ra ly hôn, sau đó dò **tiểu hạn** và **lưu niên** trong đại vận đó để tìm năm kích phát mạnh nhất. Các năm kích phát thường gặp Cô Quả, Khốc Hư/Tang Hổ, Thái Tuế, Thiên Hình, Quan Phù/Quan Phủ, hoặc Đào Hồng bị Không Kiếp phá.

Không nên chỉ nhìn tiểu hạn xấu mà kết luận nếu đại vận không ủng hộ. Cũng không nên chỉ nhìn đại vận xấu mà bỏ qua năm cụ thể.

---

## HLLH-028 — Sát tinh càng mạnh thì biến cố càng nhanh, bất ngờ, dữ dội

**tags:** `sat_tinh_manh`, `bien_dong_nhanh`, `bat_ngo`, `ly_hon_nhanh`, `muc_do`

**semantic_queries:**
- Vì sao có người cưới xong bỏ ngay?
- Sát tinh mạnh làm biến cố hôn nhân nhanh như thế nào?
- Khi nào ly hôn xảy ra bất ngờ?

**knowledge:**

Bài giảng nói nếu sát tinh đánh càng mạnh vào cấu trúc tình duyên, sự việc càng dễ xảy ra nhanh, mạnh, bất ngờ. Ví dụ cung Phu Thê có Đào Hoa + Không Kiếp + Tang Môn + nhiều sát tinh có thể tạo biến cố rất nhanh, thậm chí ăn hỏi/cưới rồi bỏ sớm.

Nếu sát tinh chưa quá nặng, vẫn còn quý tinh hoặc tính cách không quá bốc cháy, quá trình đổ vỡ có thể kéo dài 1–2 năm: bắt đầu trục trặc, phát hiện vấn đề, rồi mới đến thủ tục ly hôn.

---

## HLLH-029 — Ví dụ lá số trong bài: nền Mệnh/Phúc/Phu đều xấu nên kết luận hôn nhân đổ vỡ mạnh

**tags:** `vi_du_la_so`, `hong_loan_kinh_duong`, `phuc_khong_kiep`, `phu_the_da_la_thien_khong`, `ly_hon`

**semantic_queries:**
- Ví dụ lá số ly hôn trong bài có những sao nào?
- Lá số có Hồng Loan Kình Dương và Đà La Thiên Không luận thế nào?
- Vì sao ví dụ trong bài được kết luận ly hôn?

**knowledge:**

Ví dụ trong bài có các điểm chính:

- **Mệnh** có Hồng Loan và Kình Dương, cho thấy duyên/tình bị sát tinh chém phá.
- Đào Hoa/Thiên Hỷ nằm ở cung Di, nhưng gặp Triệt và tam hợp có Không Kiếp/Thiên Không, làm duyên ra ngoài bị triệt hạ.
- **Phúc Đức** có Không Kiếp và Song Hao, nền phúc/môi trường duyên không ổn.
- **Phu Thê** có Đà La + Thiên Không, biểu hiện không thật lòng, lừa dối, giả tạo, tình cảm bị rỗng/cắt.

Khi cả Mệnh, Phúc và Phu đều có dấu hiệu xấu, cung Phu Thê trở thành chốt hạ cho đổ vỡ hôn nhân.

---

## HLLH-030 — Ví dụ thời điểm: trục trặc từ 2020, thủ tục ly hôn mạnh vào 2022

**tags:** `vi_du_thoi_diem`, `2020`, `2022`, `canh_ty`, `nham_dan`, `thai_tue`, `thien_hinh`, `co_qua`, `khoc_hu_tang_ho`

**semantic_queries:**
- Ví dụ trong bài ly hôn năm nào?
- Vì sao 2020 bắt đầu trục trặc và 2022 ly hôn?
- Cô Quả Khốc Hư Tang Hổ kích hoạt ly hôn ra sao?

**knowledge:**

Trong ví dụ, người giảng cho rằng sự trục trặc bắt đầu từ **năm 2020 Canh Tý** khi tiểu hạn đi vào thế **Cô Quả** trong đại vận liên quan. Đến **năm 2022 Nhâm Dần**, hạn gặp **Thiên Hình, Thái Tuế** và lưu niên/tiểu hạn lại rơi vào thế **Khốc Hư, Tang Hổ, Cô Quả**, nên sự việc được kích phát thành thủ tục ly hôn.

Cách đọc thời điểm: năm đầu có thể là nguyên nhân/trục trặc nảy sinh; năm sau khi gặp bộ pháp lý và tang/cô mạnh thì sự việc phơi bày, xử lý, ra tòa hoặc chia tay chính thức.

---

## HLLH-031 — Khi luận dịch vụ, không nên nói quá thẳng các kết luận nhạy cảm

**tags:** `tu_van`, `ngon_ngu`, `dao_duc`, `ngoai_tinh`, `lua_doi`, `ly_hon`

**semantic_queries:**
- Khi xem Tử Vi có nên nói thẳng chồng ngoại tình không?
- Cách diễn đạt an toàn khi cung Phu Thê xấu là gì?
- Luận dịch vụ về ly hôn nên nói thế nào?

**knowledge:**

Bài giảng nói trong luận dịch vụ, dù nhìn thấy dấu hiệu Đà La Thiên Không hoặc Phu Thê xấu, không nên nói thẳng kiểu “chồng chị chắc chắn ngoại tình”, “vợ anh chắc chắn lừa dối”. Cách nói đúng hơn là: “hôn nhân có sự không thấu hiểu”, “hai người dễ chưa thật lòng”, “tình cảm có nguy cơ bị triệt hạ”, “cần cẩn thận giai đoạn vận này”.

Ngôn ngữ tư vấn nên vừa đúng chuyên môn vừa tránh gây tổn thương hoặc kích động quyết định cực đoan.

---

## HLLH-032 — Học Tử Vi phải nghiệm lý, không nghe một lần là đủ

**tags:** `hoc_tu_vi`, `nghiem_ly`, `thuc_hanh`, `khung_suon`, `kinh_nghiem`

**semantic_queries:**
- Bài hạn ly hôn có phải công thức cố định không?
- Học luận hạn ly hôn cần thực hành thế nào?
- Vì sao phải nghiệm lý nhiều lá số tình duyên thất bại?

**knowledge:**

Người giảng nhấn mạnh bài này chỉ là **khung sườn**. Muốn luận giỏi phải nghe lại, nghiệm lý nhiều lá số thất bại tình duyên, tự đúc kết kinh nghiệm, rồi quay lại bài học để hiểu sâu hơn. Không thể học một lần rồi thành thạo ngay.

Agent nên xem tài liệu này là rule base nền, không phải một máy phán đoán hoàn chỉnh. Khi gặp lá số thực, cần kết hợp kinh nghiệm, bối cảnh, vận hạn, và dữ kiện đời sống.

---

## HLLH-033 — Tử Vi là môn lý học Đông Phương, không đồng nhất với tôn giáo

**tags:** `tu_vi`, `ly_hoc_dong_phuong`, `ton_giao`, `hoc_thuat`

**semantic_queries:**
- Tử Vi có phải tôn giáo không?
- Bài giảng nói gì về Tử Vi và đạo Phật Công giáo?
- Học Tử Vi có liên quan tôn giáo không?

**knowledge:**

Ở phần cuối, bài giảng nhấn mạnh Tử Vi là môn nghiên cứu và dự đoán mệnh lý con người thuộc hệ lý học Đông Phương. Nó không đồng nhất với Phật giáo, Công giáo hay tôn giáo nào. Tôn giáo có thể được lồng ghép vào cách nhìn, nhưng bản thân Tử Vi trong bài được trình bày như một bộ môn lý học.

---

## HLLH-034 — Học Tử Vi để khuyên người, tạo phúc; làm dịch vụ cần kiến thức và văn phong

**tags:** `dao_duc_nghe`, `tu_van`, `tao_phuc`, `van_phong`, `dich_vu_tu_vi`

**semantic_queries:**
- Học Tử Vi để làm gì?
- Làm thầy Tử Vi cần gì ngoài kiến thức?
- Văn phong quan trọng thế nào trong luận giải Tử Vi?

**knowledge:**

Bài giảng khuyên học Tử Vi trước hết để xem cho chính mình, gia đình, con cái, và giúp người khác bằng lời khuyên tốt. Nếu làm dịch vụ, kiến thức chiếm khoảng 60–70%, còn **văn phong, cách nói, cách trình bày, sự lưu loát** chiếm phần lớn còn lại trong khả năng thành công.

Điều này đặc biệt quan trọng với chủ đề nhạy cảm như ly hôn: nói đúng chưa đủ, phải nói có trách nhiệm.

---

# 3. Quy trình luận nhanh cho agent

## 3.1. Checklist nền lá số

1. **Đừng kết luận ngay từ Phu Thê.**
2. Xét **Đào Hoa, Hồng Loan, Thiên Hỷ**: có bị Không Kiếp, Linh Hỏa, Kình Đà, Tuần/Triệt, Thiên Không phá không?
3. Xét **Mệnh/Thân**:
   - Có Cô Thần/Quả Tú không?
   - Có Tang Môn/Bạch Hổ/Khốc Hư/Tang Hổ không?
   - Có quá nhiều đào hoa/dâm tinh không?
   - Có quý tinh/Thiên Hình để kiềm chế không?
   - Với nữ mệnh, Mệnh có quá vượng/quá quyết đoán/quá mạnh so với cấu trúc hôn nhân không?
4. Xét **Phúc Đức**:
   - Có Hóa Kỵ không?
   - Có Cô Quả không?
   - Có sát tinh/Không Kiếp/Kình Đà/Linh Hỏa không?
5. Xét **Phu Thê**:
   - Có Không Vong không?
   - Có Kình Đà/Linh Hỏa/Không Kiếp không?
   - Có Cô Quả/Hồng Không Cô Quả/Tang Hổ không?
   - Có nhiều quý tinh không?
   - Quý tinh nhiều hơn sát tinh hay sát tinh áp đảo?
6. Sau khi nền có nguy cơ, mới xét **đại vận**, rồi **tiểu hạn/lưu niên**.

## 3.2. Checklist đại vận và năm kích phát

Một đại vận dễ kích hoạt ly hôn nếu có một hoặc nhiều nhóm sau:

- **Cô Thần/Quả Tú** trong tam hợp vận.
- **Thái Tuế, Thiên Hình, Quan Phù, Quan Phủ, Phục Binh**: kiện tụng, pháp lý, phơi bày.
- **Hóa Kỵ**: thị phi, rắc rối, bất mãn, đen đủi.
- **Đào Hồng + Không Kiếp/Không Vong**: duyên phát lộ nhưng bị phá.
- **Khốc Hư/Tang Hổ** trong tiểu hạn hoặc lưu niên: buồn đau, ly tán, khóc lóc.

Một năm dễ là năm chính thức ly hôn nếu đại vận đã xấu và năm đó gặp lại bộ **Cô Quả + Khốc Hư/Tang Hổ + Thiên Hình/Thái Tuế**.

---

# 4. Decision tree dạng text

```text
START
|
|-- Bước 0: Đặt bối cảnh thời đại.
|   |-- Không nói "lá số bắt buộc ly hôn".
|
|-- Bước 1: Xét Đào Hoa / Hồng Loan / Thiên Hỷ.
|   |-- Nếu sáng, không bị phá: duyên nền tốt hơn.
|   |-- Nếu gặp Không Kiếp, Linh Hỏa, Kình Đà, Tuần/Triệt, Thiên Không: đánh dấu duyên trục trặc.
|
|-- Bước 2: Xét Mệnh/Thân.
|   |-- Nếu có Cô Quả, Tang Hổ, Khốc Hư, đào hoa/dâm tinh quá mạnh: tăng risk.
|   |-- Nếu có nhiều quý tinh/Thiên Hình: giảm risk hoặc chuyển thành tự kiềm chế.
|
|-- Bước 3: Xét Phúc Đức.
|   |-- Hóa Kỵ/Cô Quả/Sát tinh: môi trường duyên xấu, tăng risk.
|   |-- Quý tinh/phúc tốt: có nền cứu giải.
|
|-- Bước 4: Xét Phu Thê.
|   |-- Không Vong/Sát tinh/Cô Quả/Tang Hổ: ngòi nổ đổ vỡ.
|   |-- Nhiều quý tinh: tình nghĩa lớn, có thể chưa bỏ hoặc bỏ khó.
|   |-- Quý tinh + Sát tinh cùng mạnh: bỏ thì thương, vương thì tội.
|
|-- Bước 5: Tìm đại vận.
|   |-- Đại vận có Cô Quả, Thái Tuế/Thiên Hình/Quan Phù, Hóa Kỵ, Đào Hồng Không Kiếp: giai đoạn dễ nổ.
|
|-- Bước 6: Tìm tiểu hạn/lưu niên.
|   |-- Năm gặp Cô Quả + Khốc Hư/Tang Hổ + pháp lý: năm kích phát/chính thức hóa.
|
END: Trả lời theo xác suất/khuynh hướng, không phán tuyệt đối.
```

---

# 5. Bảng luật nhanh

| Dấu hiệu | Cách hiểu | Mức độ |
|---|---|---|
| Đào/Hồng/Hỷ sáng, không sát tinh | Duyên nền tốt | Tốt |
| Đào/Hồng gặp Không Kiếp/Linh Hỏa/Kình Đà | Duyên bị phá, tình cảm trục trặc | Xấu |
| Đào Hoa gặp Thiên Không/Tuần/Triệt | Có duyên nhưng khó giữ, sớm nở sớm tàn | Xấu |
| Mệnh có nhiều đào hoa/dâm tinh | Nhu cầu yêu/được yêu mạnh, dễ phong lưu | Tăng rủi ro nếu thiếu quý tinh |
| Quý tinh + Thiên Hình | Lý trí, giáo dục, quy tắc, khả năng kiềm chế | Hóa giải |
| Tang Môn/Bạch Hổ/Khốc Hư/Tang Hổ ở Mệnh/Phu | Buồn đau, nước mắt, lương duyên vất vả | Rất xấu |
| Hồng Không Cô Quả | Ế, đổ vỡ, ly hôn, cô độc | Rất xấu |
| Phúc Đức Hóa Kỵ | Môi trường gieo duyên xấu, thị phi | Rất xấu |
| Phu Thê Không Vong/Sát tinh | Hoàn cảnh hôn nhân bị triệt, dễ đứt | Rất xấu nếu nền đã xấu |
| Phu Thê nhiều quý tinh | Tình nghĩa lớn, có khả năng giữ | Tốt/hóa giải |
| Quý tinh + sát tinh cùng mạnh ở Phu | Nghiệp tình, khổ nhưng khó bỏ | Phức tạp |
| Đại vận Thái Tuế/Thiên Hình/Quan Phù | Pháp lý, tranh chấp, ra tòa | Kích hoạt |
| Tiểu hạn Cô Quả + Khốc Hư/Tang Hổ | Năm buồn đau, chia lìa, kích nổ | Kích hoạt |

---

# 6. Các câu hỏi truy vấn mẫu cho semantic search

- “Luận ly hôn nên xét cung nào trước?”
- “Đào Hoa Hồng Loan gặp Không Kiếp thì sao?”
- “Cung Phu Thê có Thiên Không Đà La nghĩa là gì?”
- “Phúc Đức có Hóa Kỵ ảnh hưởng hôn nhân thế nào?”
- “Hồng Không Cô Quả là cách gì?”
- “Ân Quang Thiên Quý ở cung Phu Thê có cứu hôn nhân không?”
- “Vì sao có người khổ mà không bỏ được vợ chồng?”
- “Đại vận nào dễ ly hôn?”
- “Thái Tuế Thiên Hình Quan Phù có liên quan thủ tục ly hôn không?”
- “Làm sao tìm năm ly hôn bằng tiểu hạn và lưu niên?”
- “Có số sát chồng không?”
- “Cung Phu Thê có Lộc Tồn có chắc hạnh phúc không?”

---

# 7. Ghi chú chuẩn hóa transcript

Một số cụm trong transcript là lời nói tự động nhận dạng, có thể bị méo. Tài liệu này đã chuẩn hóa theo ngữ cảnh:

- “không kiếp” → **Địa Không, Địa Kiếp**.
- “linh hỏa” → **Linh Tinh, Hỏa Tinh**.
- “kình đà” → **Kình Dương, Đà La**.
- “tuần triệt / triệt lộ / tuần Trung không vong” → **Tuần, Triệt, Không Vong**.
- “đào hồng” → **Đào Hoa, Hồng Loan**; trong nhiều chỗ đi cùng **Thiên Hỷ**.
- “quý tinh / lục quý” → **Ân Quang, Thiên Quý, Thiên Quan, Thiên Phúc, Thiên Khôi, Thiên Việt**.
- “khốc hư tang hổ” → **Thiên Khốc, Thiên Hư, Tang Môn, Bạch Hổ**.
- “hồng không cô quả” → **Hồng Loan, Thiên Không, Cô Thần/Quả Tú**.
- “pháp lý/kiện tụng” trong vận → thường quy về **Thái Tuế, Thiên Hình, Quan Phù, Quan Phủ, Phục Binh**.

---

# 8. One-line memory hooks

- **Đừng xem Phu Thê trước; xem Mệnh/Thân rồi Phúc rồi mới đến Phu Thê.**
- **Đào Hồng là duyên; Không Vong là rỗng; Sát tinh là phá/cắt/đốt.**
- **Phúc Đức là môi trường gieo duyên; Phu Thê là hoàn cảnh hôn nhân.**
- **Quý tinh là tình nghĩa; sát tinh là đau khổ; cả hai cùng mạnh là nghiệp tình.**
- **Đại vận là sân khấu; tiểu hạn/lưu niên là thời điểm bấm nút.**
- **Không có số sát chồng; không đổ lỗi đạo đức cho người có lá số nặng tình duyên.**

---

# 9. Agent response templates

## 9.1. Khi thấy nhiều dấu hiệu xấu nhưng chưa đủ kết luận

“Lá số này có nền tình duyên dễ trục trặc vì Đào/Hồng bị sát tinh hoặc Không Vong phá, nhưng chưa nên kết luận ly hôn ngay. Cần xét tiếp Phúc Đức, Phu Thê và vận hạn kích phát.”

## 9.2. Khi Mệnh/Phúc/Phu đều xấu

“Ba tầng Mệnh/Thân, Phúc Đức và Phu Thê đều có dấu hiệu bất lợi cho hôn nhân. Nếu gặp đại vận pháp lý hoặc Cô Quả, rồi tiểu hạn/lưu niên kích hoạt bằng Khốc Hư/Tang Hổ/Thái Tuế/Thiên Hình, khả năng đổ vỡ hoặc ly hôn tăng mạnh.”

## 9.3. Khi Phu Thê có quý tinh và sát tinh cùng mạnh

“Hôn nhân không đơn giản là bỏ hay không bỏ. Có tình nghĩa và ràng buộc mạnh, nhưng cũng có sát khí gây đau khổ. Đây là dạng ‘bỏ thì thương, vương thì tội’, cần xét vận để biết lúc nào căng nhất.”

## 9.4. Khi cần nói về ngoại tình/lừa dối một cách an toàn

“Cung Phu Thê có dấu hiệu không thật lòng hoặc khó thấu hiểu nhau. Trong vận xấu, chuyện giấu kín, lừa dối hoặc mâu thuẫn có thể bị phơi bày; cần kiểm chứng bằng thực tế và không nên kết luận chỉ từ một sao.”

---

# 10. Kết luận

Bài giảng đưa ra một khung luận hôn nhân có tính hệ thống: **không tuyệt đối hóa ly hôn**, phải hiểu **thời thế**, phải đi từ **Mệnh/Thân → Phúc Đức → Phu Thê**, rồi mới tìm **đại vận và năm kích phát**. Trọng tâm của luận đoán không phải là một sao riêng lẻ, mà là sự cộng hưởng giữa nền tính cách, nền phúc, hoàn cảnh hôn nhân, và thời điểm vận hạn.
