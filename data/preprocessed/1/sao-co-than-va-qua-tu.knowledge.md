---
title: "Sao Cô Thần và Quả Tú trong Tử Vi"
source_file: "sao-co-than-va-qua-tu(2).txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
batch_id: "tu_vi_batch_4"
chunk_prefix: "CQT"
tags:
  - "tu_vi"
  - "phu_tinh"
  - "co_than"
  - "qua_tu"
  - "co_qua"
  - "co_doc"
  - "noi_tam"
---

# Sao Cô Thần và Quả Tú trong Tử Vi

## Agent retrieval intent

- Luận Cô Thần Quả Tú như bộ sao cô đơn, nội tâm, ít chia sẻ, chậm muộn.
- Tra Cô Quả nhập Mệnh, Mệnh Tài Quan, cung tình duyên, hợp tác.
- Nhận diện mặt yếu: không thích làm chung, ít mối quan hệ, khó mở rộng.
- Gợi cách sửa số: mở giao tiếp, tiếp xúc môi trường đông người, học chia sẻ.

## Summary

Cô Thần và Quả Tú thuộc Thổ, chủ cô đơn, cô độc, nội tâm, giữ tâm sự, ít chia sẻ và xu hướng tự làm một mình. Bộ này không tự động làm xấu hôn nhân, nhưng vì người có Cô Quả ít mở lòng, ít giao tiếp, thích an toàn và không thích hợp tác nên tình duyên, quan hệ và khả năng mở rộng công việc dễ chậm hoặc hẹp.

## Normalized aliases

```json
{
  "Cô Thần": [
    "sao Cô Thần",
    "Cô",
    "cô độc nam"
  ],
  "Quả Tú": [
    "sao Quả Tú",
    "Quả",
    "cô độc nữ"
  ],
  "Cô Quả": [
    "Cô Thần Quả Tú",
    "bộ Cô Quả",
    "cô đơn cô độc",
    "nội tâm"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### CQT-001 — Bản chất Cô Quả: Thổ, cô đơn và nội tâm

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `tho`, `cham_muon`

**Semantic queries:**

- Cô Thần Quả Tú chủ về gì?
- Cô Quả thuộc hành gì?
- Cô Quả vì sao chủ cô độc nội tâm?

Cô Thần và Quả Tú thuộc Thổ. Theo bài giảng, sao thuộc Thổ có tính bao bọc, thu hút về mình, bó lại và chậm muộn. Vì vậy Cô Quả chủ cô đơn, cô độc, nội tâm, ít chia sẻ và thích giữ chuyện trong đầu. Đây là bộ sao làm con người co vào trong thế giới riêng.

### CQT-002 — Cô Thần sát nam, Quả Tú sát nữ

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `nam_nu`, `luu_y_luan`

**Semantic queries:**

- Cô Thần sát nam Quả Tú sát nữ nghĩa là gì?
- Con trai sợ Cô Thần con gái sợ Quả Tú là sao?
- Cô Quả có làm không lấy được chồng không?

Bài giảng nhắc câu dân gian “Cô Thần sát nam, Quả Tú sát nữ”, tức nam mệnh nên chú ý Cô Thần, nữ mệnh nên chú ý Quả Tú. Tuy vậy không được hiểu máy móc là cứ có Cô Quả thì không lấy được chồng/vợ. Ý chính là bộ này làm chậm mở lòng, giảm giao tiếp, tăng cô độc và khiến chuyện duyên tình khó đến nhanh.

### CQT-003 — Cô Quả nhập Mệnh: ít chia sẻ, ít bạn, ít quan hệ

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `menh`, `it_chia_se`, `it_ban`, `it_moi_quan_he`

**Semantic queries:**

- Cô Quả nhập Mệnh tính cách thế nào?
- Người có Cô Thần Quả Tú có ít bạn không?
- Cô Quả có hay giữ tâm sự không?

Người có Cô Quả ở Mệnh hoặc tam hợp Mệnh thường nội tâm lớn, giữ chuyện trong đầu, ít chia sẻ, ít bạn và ít mối quan hệ. Họ thích ngồi một mình, ở nhà một mình, tự suy nghĩ nhiều. Muốn chơi thân với người Cô Quả phải biết lắng nghe và tạo cảm giác an toàn để họ mở lòng.

### CQT-004 — Cô Quả không nhất thiết làm xấu lương duyên

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `luong_duyen`, `khong_tuyet_doi`, `cham_duyen`, `tam_trang`

**Semantic queries:**

- Cô Quả có làm xấu lương duyên không?
- Cô Thần Quả Tú nhập Mệnh có chắc ly hôn không?
- Vì sao Cô Quả làm chậm tình duyên?

Bài giảng nói rõ Cô Quả nhập Mệnh không phải cứ là khổ đường lương duyên. Vấn đề nằm ở tâm trạng, nhiều suy nghĩ, ít chia sẻ và ít xã giao nên khó gặp người thấu hiểu. Do đó duyên dễ chậm, khó mở, khó thân, chứ không phải tự động thành đổ vỡ hôn nhân.

### CQT-005 — Cô Quả và xu hướng không thích hợp tác

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `hop_tac`, `lam_chung`, `menh_tai_quan`, `don_thu_mot_minh`

**Semantic queries:**

- Cô Quả có thích làm chung không?
- Mệnh Tài Quan có Cô Quả nên làm gì?
- Cô Thần Quả Tú có hợp kinh doanh nhóm không?

Một bản chất lớn của Cô Quả là không thích hợp tác, không thích làm chung, thích đơn thủ một mình. Khi Cô Quả nằm ở Mệnh, Tài, Quan, người này vẫn làm được việc nhưng thường thích tự làm, tự quyết, tự chịu. Nếu bắt làm nhóm quá nhiều, họ dễ khó chịu hoặc không phát huy hết.

### CQT-006 — Cô Quả và thói quen đóng kín

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `dong_kin`, `o_nha`, `dien_thoai`, `tu_ky`, `tre_em`

**Semantic queries:**

- Người có Cô Quả có thích ở nhà không?
- Cô Quả có dễ làm trẻ tự kỷ không?
- Cô Quả đóng kín biểu hiện thế nào?

Bài giảng mô tả người Cô Quả dễ thích ở trong nhà, ôm điện thoại, tivi, iPad, lướt mạng và ít ra ngoài. Với trẻ nhỏ, nếu thêm Tuần/Triệt hoặc môi trường thiếu giao tiếp, bộ này có thể làm xu hướng khép kín mạnh hơn. Vì vậy nên chủ động cho trẻ tiếp xúc môi trường đông người và học cách giao tiếp.

### CQT-007 — Cách sửa số với Cô Quả

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `sua_so`, `giao_tiep`, `mo_long`, `moi_truong_dong_nguoi`, `thuc_te`

**Semantic queries:**

- Cách sửa Cô Thần Quả Tú là gì?
- Người Cô Quả nên làm gì để bớt cô độc?
- Dạy trẻ có Cô Quả thế nào?

Học số là để sửa số. Với Cô Quả, cách sửa thực tế là tập giao tiếp, tập nói chuyện, ra ngoài nhiều hơn, tiếp xúc môi trường đông người, học chia sẻ và mở tư duy. Với trẻ có Cô Quả, nên tạo thói quen xã hội sớm thay vì để trẻ ở một mình quá lâu. Không cần ép quá mức, nhưng phải giảm chữ “quá” trong an toàn và đóng kín.

### CQT-008 — Cô Quả ảnh hưởng khả năng mở rộng sự nghiệp

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `su_nghiep`, `mo_rong`, `kinh_doanh`, `chuoi_cua_hang`, `chia_se`

**Semantic queries:**

- Cô Quả ảnh hưởng sự nghiệp thế nào?
- Người Cô Quả khó mở rộng kinh doanh vì sao?
- Cô Quả có nên học hợp tác để thành công không?

Cô Quả có thể làm thành công bị giới hạn vì người này ngại thuê người, ngại làm chung, ngại chia sẻ cơ sở hoặc mở rộng quan hệ. Bài giảng ví dụ một người kinh doanh quán ăn giỏi nhưng vì Cô Quả mà chỉ giữ một cửa tiệm; nếu biết hợp tác, nhượng quyền, thuê người và mở chuỗi thì thành công có thể nhân rộng hơn nhiều.

### CQT-009 — Điểm mạnh của Cô Quả: nghe và nghĩ sâu

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `diem_manh`, `nghe_sau`, `nghi_sau`, `kin_dao`

**Semantic queries:**

- Cô Quả có điểm mạnh gì?
- Người Cô Quả có suy nghĩ sâu không?
- Cô Thần Quả Tú có hợp việc cần kín đáo không?

Mặt mạnh của Cô Quả là khả năng nghe, nghĩ sâu, kín đáo, tự xử lý và nội tâm bền. Nếu biết mở miệng đúng lúc, người này có thể dùng chiều sâu suy nghĩ để làm việc tốt, nghiên cứu tốt hoặc giữ bí mật tốt. Vấn đề không phải xóa Cô Quả mà là thêm kỹ năng giao tiếp để cân bằng.

## Normalized transcript chunks

### CQT-SRC-001 — Lộc Tồn / Cô Thần / Quả Tú / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `dien`, `loc_ton`

**Semantic queries:**

- Lộc Tồn / Cô Thần / Quả Tú / Quan trong Sao Cô Thần và Quả Tú trong Tử Vi nghĩa là gì?
- Cách luận Lộc Tồn / Cô Thần / Quả Tú / Quan theo bài Sao Cô Thần và Quả Tú trong Tử Vi
- Lộc Tồn / Cô Thần / Quả Tú / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh co than qua tu co qua co doc

**Transcript knowledge:**

tiếp theo thì chúng ta sẽ đến với cái bài là cô thần quả tú Chắc hẳn là nghe đấy cái tổ hợp cô thần quả tú thì chúng ta không còn xa lạ gì nữa không còn xa lạ gì nữa à các thầy trong dân gian thì hay là thầy đồng thầy bà thầy cốt thì à đẻ vào mày đẻ vào năm năm này này mà mày đẻ vào tháng này là B hạm C thầ Bảo Tú rồi mày phải làm lễ đi chứ không là sau này là mày không lấy được chồng đúng cô thần bảo Tú nó chính là đây và nó là một trong hai nó là 2 114 phính phục tinh ch khoa tử vi thì chúng ta hôm nay học cô thần quản Tú đầu tiên ngũ Hoành là Thục khổ ngũ hành thủ khổ mình đã dạy các bạn rồi trong khoa tử vi Như những cái con sao nào á mà ngũ Hoành thực thổ ngũ Hoành thực thổ á nó chính là cái sự mà sự sự bao bỏc đấy ba bỏc là cái sự chậm chậm muộn và nó cũng bấ sự thu hú sự thu hút thu hút ở đây tức nĩ là nó hút hết mào nó muốn cho mọi thứ mọi thứ xung quanh của nó phải về chính cái bản thân của nó chứ nó không muốn bỏ ra nếu như các con sao thuộc Mộc thì nó muốn chia sẻ ra con sao thuộc kim thì nó bản thân nó là cô đơn cô động còn thộc thổ nó là dung hòa nó hút hết được bản thân mình nó giống trái đất nó h hết Như vậy là bản chất của cô thần quả tố thuộc thổ cho nên nó cũng sẽ khôngo thờ thoát được không h thoát được cái ý nghĩa này kể cả sau tử vi kể cả sa Thiên Phủ Lộc Tồn thì đặc biệt của cái những cái con Sa huộc Hành phổ đó là cái ý nghĩa chung nó là như vậy tất nhiên nó sẽ nng bộ sau nó sẽ khác nhau nhưng nó là cái sự hợ nó muốn nó muốn hút người mình nó phải là trung tâm nó muốn hút hết thì cô thần của Ả Tú thì có câu này cô thần là sát trang cô thần sát trang quả tú sác nữ à quả cú sát lững thế như vậy là con trai sợ là cô thần con gái sợ quả cú đúng hơn đấy Đây là cái bộ sao cơ Đôn cô độc chủ về cái sự n là chủ chủ lớn nhất của nó là cô đơn cô đầu cô đơn cô đầu cô đơn cô độc đấy là cái tổ hẩm về sau sau cô thần quả tú này À cái thứ hai nữa là nó là cái nội tâm nó là cái nộ tâm của con người nộ tâm của con người cho nên là những người mà cô thần quả tú á những người mà mà mà khi mà nó thuộc về trong cái tam hợp mà có cô thần quả tú thì thường thường á Thường thường người ta sẽ có nội tâm rất là lớn người ta giữ cái nội giữ cái nộ tâm của người ta trong đầu Giữ lại cái độ tâm người ta trong đầu giữ nộ tâm đấy ít chia sẻ ít chia sẻ là cái thờ Câ quả

### CQT-SRC-002 — Cô Thần / Quả Tú / Mệnh / Tài

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `menh`, `tai`, `quan`

**Semantic queries:**

- Cô Thần / Quả Tú / Mệnh / Tài trong Sao Cô Thần và Quả Tú trong Tử Vi nghĩa là gì?
- Cách luận Cô Thần / Quả Tú / Mệnh / Tài theo bài Sao Cô Thần và Quả Tú trong Tử Vi
- Cô Thần / Quả Tú / Mệnh / Tài nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh co than qua tu co qua co doc

**Transcript knowledge:**

thế cho nên là bả sắ là người cô quả người ta cũng cũng ít bạn ít bạn ít mối quan hệ ít mối quan hệ à Ít mối quan hệ cho nên là là ai mà thân với ông ai mà thân được với cô thần người cô thần quả tú mệnh có thần cô thần quả tú á thì là là cũng cũng cũng phải là là biết lắng nghe Phải biết lắng nghe là người phải biết lắng nghe biết sẻ chia thì mới chơi được với cái tổ hợp người C thần quả tú Này Nhá mới chơi được đấy chứ không phải là đơn giản đâu cho nên là các bạn rất 10 cô thần quả tú thì khi mà người ta thích đơn thủ một mình thì người ta l rất thích đơn đơn thủ một mình người ta không thích hợp tác không thích kinh doanh cái bản rất lớn nhất của người có cô thần quả cú là người ta không thích hợp tác không thích hợp tác đấy không thích là m chung không thích chung đấy Không thích chung à bản chất của người ta thì người ta luôn luôn muốn đơn đơn thủ mình người ta muốn đơn đơn đơn đơn thủ mình đây là người ta thích như vậy đấy cung mệnh cung tài cung quan mà có cô Tần quả tú thì làm cho mô trường công việc người ta muốn làm mình người ta không muốn làm nhóm đấy người ta muốn làm thì người ta làm cái gì người ta cũng làm được mình mình người ta nếu mà để người ta làm nhóm thì người ta có làm làm điều đấy nhưng mà đơn giản là người ta cũng không thích không thích cái điều lắm thế cho nên là cô thần quả tú là như vậy chứ cô thần quả tú nhầp cung mệnh không phải là người ta nặng khổ về đường Lương Duyên người ta không có khổ không phải là đường Lương Duyên người ta xấu Cái này thì không phải là không phải khổ nhưng mà không phải không phải lương duyên người ta xấu không phải xấu về về về về lương duyên mà Bởi vì người ta quá tâm trạng người ta quá tâm trạng người ta lắm suy nghĩ người ta lắm lỗi lo người ta cứ giữ trong đầu người ta ít cái sự chẻ sẻ sẻ chia thế cho nên á là rất ít người thấu hiểu được cái người có cô thần quả thú này cô thần quả thú này thế cho nên là người ta có lúc m Lúc nào người ta cũng ít Bởi vì người ta ít xã sao mà người ta ít cho nên là gặp để gặp một cái người mà người ta khối ngỗ người ta cũng cũng hơi hơi lâu hơi chậm muộn thế cho nên là bản chất nó là đơn giản nó chỉnh là như vậy người có cô quả nhập mệnh á thì cứ thích ngồi một mình thích ngồ một mình thích ngồi một mình lắm ngồi một mình cả ngày cả ngày ngồi trong nhà mình cũng được

### CQT-SRC-003 — Cô Thần / Quả Tú / Tuần Triệt / Mệnh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `menh`, `tu_tuc`, `thien_di`, `huynh_de`, `phu_mau`, `tuan_triet`

**Semantic queries:**

- Cô Thần / Quả Tú / Tuần Triệt / Mệnh trong Sao Cô Thần và Quả Tú trong Tử Vi nghĩa là gì?
- Cách luận Cô Thần / Quả Tú / Tuần Triệt / Mệnh theo bài Sao Cô Thần và Quả Tú trong Tử Vi
- Cô Thần / Quả Tú / Tuần Triệt / Mệnh nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh co than qua tu co qua co doc

**Transcript knowledge:**

đó là cái tổ hợp của cô thần quả tú này Đấy đặc biệt là là là người C cô quả thì đàn bà mà có cô mà mà có quả tú mà con trai mà có cô thần á mà con đàn bà mà dính quả tú với với mệt là nó cả ngày nó chỉ ở trong nhà thôi nó không chịu đi ra ngoài nó không chịu sao tiếp với xã hội mà nó chỉ ôm cái điện thoại nó ôm cái tivi ôm cái iPad để nó lướt đấy lướt tiktok và lướt Facebook đấy tôi khi là còn cười còn mình bây giờ cái tổ H của cô giần bả Tú thế cho nên là cái bản chất của cô quả đ nó nó là đơn giản là người ta ít đi cái sự sẻ chia cái cái tư duy người ta bị bó lại tư duy của người ta bị bó bị bó buộc thế cho nên là học số để sửa số học số để sửa số tính cách tạo số phận thế như vậy là mình biết là à người có cô quả thì biết là mình mình ngại tiếp xúc với môi trường lại mình ngại tiếp xúc môi trường lại mình ngại cái sao tiếp thì mình bắt đầu tập sau Tiếp tập nói chuyện trước đám đông đó thế chứ là khi mà mình học ở cái khóa tử VII này này không phải để mình đi la ra để mình so đ với thiên hại mà mình về đôi khi là mình sửa chính cái số mệnh của mình Thứ hai là mình sửa từ con cái tập cho con cái những cái thói quen ví dụ thấy mệnh nó có vô thần quả tú thì mình nó phải dạy nó là à Cho nó đi ra ngoài nhiều cho cho tiếp xúc nhiều cho tiếp xúc nhiều chứ Là bây giờ trẻ con nó rất là dễ bị tự kỷ thì cái bộ này cái bộ cô quả này nó chính là cái bộ mà khiến cho người ta bị đấy nó là cộng Ví dụ cộng với thêm tuần chệt tuần trệt rất dở hôi đấy cho nên là nó ít cái sự xẻ che xẻ xẻ xẻ chia với người khác cho nên là biết sấu V xử số nên là phải cho nó tiếp xúc nhiều này mang nó ra cái môi trường đông người mang ra môi trường đông người năng động đấy để cho nó nó nó nó nó nó mở tư duy quan của nó lên dạy cho nó cách nói năng dạy cho nó cách giao tiếp đấy nó chính là là cái cách mà sửa số trong khoa tử vi mà cái cái bản thân á có thể là mình không thể sửa được bố mẹ mình mình không thể sửa được anh em mình mình không thể sửa được người vợ của mình nhưng mà bản thân mình mình phải sử được phải sử được phải sửa được Tại sao mình mình lại không sửa được cho nên là học về cô thần quả tú rồi hiểu được về cô thần quả tú rồi không thấy sợ cô thần quả thú nữa thì chúng ta lại biết biết được biết được thì chúng ta sửa được rất là đơn đơn giản R là đ Ví dụ như thể là người không hác

### CQT-SRC-004 — Mệnh / vận hạn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `menh`, `phu_mau`, `van_han`, `hoa_ky`

**Semantic queries:**

- Mệnh / vận hạn trong Sao Cô Thần và Quả Tú trong Tử Vi nghĩa là gì?
- Cách luận Mệnh / vận hạn theo bài Sao Cô Thần và Quả Tú trong Tử Vi
- Mệnh / vận hạn nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh co than qua tu co qua co doc

**Transcript knowledge:**

kỵ thì người ta mới bon chen đúng bon chen một vài mặt nào đó nó sẽ tốt Nhưng mà vài mặt nào đó nó sẽ xấu mà xấu ở đây có khi lại nhiều hơn tốt thì người ta phải biết biết là kiềm chế nó lại kiềm chế nó lại đi cô quản đ cũng vậy cứ cố gắng mở mình ra thì mình cũng đỡ đi Đỡ đi thôi chứ không phải hết được nó ăn sâu vào máu của mình rồi Cha mẹ sinh con trời sinh tính đây trời sinh tính đây Thế nhưng mà khi mà mình biết thay đổi mình khắc phục nó đi thì mình sẽ nó sẽ đỡ hơn và cuộc sống nó sẽ sẽ được hài hòa hơn hài hòa hơn hai cái chữ hài hòa nó luôn luôn phải là có trong cuộc sống này mình là người phàm mình là người phàm mình không phải Đức Phật mình không phải chú giêu đấy thì mình là người phàm mình cần cái chữ hài hòa mình cần những sự hài hòa này chứ đừng có cái gì Là cái chữ quá đừng bao giờ phạm vào phạm vào chữ quá và người có cô quả đó chính là ôm đ quá an toàn quá ít cái sự sẻ chia quá nó làm cho cái tính cách của người ta nó bị bó lại cho nên là cái độ thành công của người ta nó thấp đi độ thành công nó thấp đi Ví dụ như mình nói như thế này một ông một ông mà kinh doanh về nhà hàng kinh doanh về về về quán ăn ông ấ làm rất thành công rất đôngc Hách thế nhưng mà ông ấ lại ngại bởi vì có cô quả là mệnh ông nó ngại sự quản lý ông nó ngại mà phải thuê người ông nó ngại làm chung ông nó ngại chia sẻ cơ sở của ông ra thì cái độ thành công nó chỉ là đến ở một cái cửa tiệm của ông thôi Nhưng nếu ông biết lấy cái sức của người làm thành tiền cổ của mình ông n giao lưu giao tiếp với nhiều người hơn biết lối làm ăn không hơn ông có thể là chuyển nhượng cửa hàng này chuyển nhượng thương hiệu này cho người khác thuê người khác thuê này thì nó sở thành một chỗi nhà hàng nó giống như thể là là là là KFC chẳng hạn hay là hai hai l cofe thế cho nên là cái bản chất của cái sự thành công nó phải là là nhân giận nh là nhân Dận nó là trong con người chúng ta người ta cho mình có một cái miệng để mình nói cái miệng mình nói hai mắt để mình nhìn hai tai để mình nghe thì bản thân là mình nghe bằng hai tai nhìn bằng hai mắt rồi thì cái miệng này không thể không nói được phải nói ra nhưng mà nói phải thông minh nhưng mà bản chất cái ngược lại Nhữ người này thì người ta lại có thể nghe người ta nghĩ rất là sâu người ta nghĩ rất là sâu thế nhưng mà nói ra thì người ta Lại lại

### CQT-SRC-005 — Cô Thần / Quả Tú / Phu Thê

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `phu_the`, `tu_tuc`, `huynh_de`, `van_han`

**Semantic queries:**

- Cô Thần / Quả Tú / Phu Thê trong Sao Cô Thần và Quả Tú trong Tử Vi nghĩa là gì?
- Cách luận Cô Thần / Quả Tú / Phu Thê theo bài Sao Cô Thần và Quả Tú trong Tử Vi
- Cô Thần / Quả Tú / Phu Thê nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh co than qua tu co qua co doc

**Transcript knowledge:**

chưa Giỏi chưa Giỏi thế chên là bản chất cái cần là phải khắc phục mà các bạn luôn luôn nhớ này cái người mà nói hay thì luôn luôn đỡ vất vả hơn cái người không biết nói cho nên là nói được là một lợi thế nói được là một lợi thế thì cô quả người có cô thần quả thú thì cần phải khắc phục cái điểm đó à tiếp theo nữa là người có cần cô thần quả tú thì cần phải năng động hơn năng động hơn bằng những hành động bằng giao tiếp ấy bằng những hành động Bằng những sự giao tiếp của mình thì để cho cái tính cách này kể cái số vật này nó đỡ vất vả hơn nó đã đỡ vất vả hơn nhá tiếp theo thì khi khi mà cô thần quả tú thì các bạn hiểu được đúng không nào đóng và cung nào thì nó là trọng muộn cung đó ví dụ như th đóng và cung tử tức á C cung tử tức thì là chậm muộn về đường con cái chậm muộn về con cái chứ bản chất thì là khi mà cung tử mà có cô quả tú á quả tú sát nữ thì có phải là khi mà quả tú đóng vào cung cung cung tử tức thì bạn sẽ có nhiều con trai hơn bởi vì cô quả quả tú nó sát nữ còn cô thần nó sắt trai thì nó sẽ nhiều con gái hơn đấy đôi khi nó sẽ là lệch lạc nhiều hơn thôi chứ không phải là là toàn bộ là con gái toàn bộ là con trai cái tiếp theo nữa là cô quả nhập cô huynh đệ vậy ít anh em hơn ít anh em hơn bởi vì nó là là là cái sự chận muộn mà nó là ít đỏi mà thế cho nên là bản chất của anh em mình nó cũng Neo người nhà cũng Neo người và anh em thì cũng trai gái nó cũng như vậy anh em trai khái cũng như vậy à cô quả là chính lớn điểm tiếp theo nữa là cô quả chĩnh là sự xa cách cô quả là là sự xa cách xa cách xa cách cho không không ở gần không không cần không gần thế cho nên á là khu Phu Thê khu thê Mà có cô thần quả tú thì đây cũng là cái cách mà người ta cách cách chở nhau V lương duyên cách chở nhau V lưu Duyên cách này á Khi mà người ta yêu nhau người ta chưa l lấy nhau á thì là yêu yêu xa yêu xa đấy Yêu Xa à cưới nhau rồi thì vợ đi làm một nơi chồng đi làm một nơi kiểu đấy ví dụ như này là vợ thì ở nhà nhưng chồng phải đi làm công ă bộ độ thì cái cách này người ta kiểm sang cách nhau cô thần quả tú khi mà đến vận đến Hạ Ví dụ như tại vận 10 năm mà nhập đến có bạn Các bạn nhìn thấy Thố cô phần quả tú thì các bạn phải biết là đến cái đại vận đó vợ chồng rất là dễ xa nhau rất là dễ xa nhau có thể người ta không đổ vỡ Nhìn cái cung phũ thế gốc mà xấu á thì rất là

### CQT-SRC-006 — Cô Thần / Quả Tú / Tài / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `tai`, `quan`, `tu_tuc`, `dien`, `phu_mau`, `van_han`

**Semantic queries:**

- Cô Thần / Quả Tú / Tài / Quan trong Sao Cô Thần và Quả Tú trong Tử Vi nghĩa là gì?
- Cách luận Cô Thần / Quả Tú / Tài / Quan theo bài Sao Cô Thần và Quả Tú trong Tử Vi
- Cô Thần / Quả Tú / Tài / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh co than qua tu co qua co doc

**Transcript knowledge:**

dễ đổ đổ vỡ vào vận đó Nhưng nếu như mà không xấu á thì người ta phải phải xa nhau ví dụ anh chồng phải có việc đi công tác người vợ phải có việc về quê chẳng hạn bố mẹ ốm là thường thường xuyên phải về quê chăm sóc thế cho nên là đó là cái vận hạn về cái lượ vấn đề mà lương duyên Cô thần quả tú đi đến đâu thì Neo cái sự ít ỏi đó Thế cho nên là đóng và không nô là C ít bạn đấy ké m đóng ở cung vụ mẫu thì cha mẹ nó cũng không gần mình không gần ngũ được mình và đặc biệt cô quả khi nhập vào cô phụ mẫu thì bản chất là là cha tuổi thọ của cha mẹ cũng là bị chết chết giả chết giả thế mà là sợ nhất là cái quả quả hồng hồng không Ô quả hồng không cô quả cái cách này đấy làm cho người ta là ế người ta là muộn chồng muộn chồng muộn vợ có khi là ế luôn Có khi là còn ế luôn cách này này tiếp theo là tuổi thọ tuổi thọ của người cối ngẫu là không được tốt tuổi thọ là không không ca tuổi thọ của những người đương đương khối mẫu với mình á là không được tốt nói một chút là có thể sát vợ cũng được sát sát chồng sát vợ nếu như nó cộng với các cái bộ sao dụ khốc khốc hư t t ngổ đấy Cái bộ này thì là rất là sợ à cô cần quả tú nó tốt nhất Nó tốt nhất Nó C có điểm tốt chứ nếu như nó là cái sự mà mà ba bọc ru hút giữ gì thì nó là cái sự tốt khi mà nhập mà cung Tài nó nhập vào cung tài và cung Điền tài và điền nó cần cái sự giữ giữ lại thì tài và điền khi mà có cô quả thì giữ đất la tiền sản tốt này đấy bảo trì đất lai bảo trì được của cải của bố mẹ ông bà để lại này không phải phá ra chi tử này đó là cái tổ hợp mà khi mà nhập về cô quả nhập v Điền tài cô quả cô thần quả tú nhập về cung tài thì người ta chi tiêu người ta khá là tiết kiệm tiết kiệm đấy còn nhập về cung quan người ta thích đơn thủ mình làm việc người ta không thích làm việc nhó chung chạ với ai à hạn đới cô thần quả tú thì cái hạn này là dễ v vất vả đường Lương Duyên là nhiều nhất nó đánh giá về cái đường Lương Duyên hoặc là với lục lục thân Ví dụ như con cái mình là phải xa mình con cái mình phải đi học xa mình phải ở nhà một mình thế cho nên là nếu như mà cô thần quả tú m nhập v cung tật cô quả nhập với cung tật ấ lúc mà mình mất á là mất mất là dễ mất một mình bắt một mình đấy bắt một mình mà không có ít ai ít người sẻ chia không có ai ở bên khi mà bị mất cả à cô quả khi mà mình nhập v cung tật hay là cung thân cô

### CQT-SRC-007 — Cô Thần / Quả Tú / vận hạn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `co_than`, `qua_tu`, `co_qua`, `co_doc`, `noi_tam`, `tu_tuc`, `van_han`

**Semantic queries:**

- Cô Thần / Quả Tú / vận hạn trong Sao Cô Thần và Quả Tú trong Tử Vi nghĩa là gì?
- Cách luận Cô Thần / Quả Tú / vận hạn theo bài Sao Cô Thần và Quả Tú trong Tử Vi
- Cô Thần / Quả Tú / vận hạn nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh co than qua tu co qua co doc

**Transcript knowledge:**

quả nhập v cung thân thì về già về già là mình cũng vẫn phải là Neo Neo đơn một mình neo đơn Ví dụ như thể là vợ hay là vợ hay chồng mình là cái người mà mà mất sớm con cái thì đi xa mình phải neo đơn một mình chẳng hạn đó chính là cái cách mà người ta cô độc lúc tuổi Gi là là cái tổ hợp của cô thần quả tú à qua cái bài này thì các bạn thấy là cô thần quả tú thì cũng không có cái gì là là là là là quá là nguy hiểm như các thầy bà trong trong người ta hay nói người ta hay hay hay ấy cả không có thể cúng bái di cung hoán số không bất kỳ một thủ thật nào có thể di được bởi vì khoa tử vi nó đã như vậy rồi nhưng mà nó không phải là cứ sinh năm này đẻo tháng kia không phải cô thần quả tú nó có cách an sao đàng hoàng an sao đàng hoàng và cô quả luôn luôn luôn luôn là là trong cái tam hợp với nhau trong cái tam hợp với nhau thế cho nên là các bạn hiểu là người có cô quả các bạn chỉ có thể thay đổi tạo nên số phận khác thôi chứ còn không có cách nào khác nữa đâu và qua cái bài học này thì chúng ta biết rằng là nó không đáng sợ nó không đáng sợ nó không hề quá đáng sợ đâu nó không quá đáng sợ đâu và chúng ta có thể thay đổi nó rất là đơn giản thôi đấy thì bà học đ kết thúc
