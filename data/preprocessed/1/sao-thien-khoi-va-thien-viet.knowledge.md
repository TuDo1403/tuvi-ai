---
title: "Thiên Khôi và Thiên Việt trong Tử Vi"
source_file: "sao-thien-khoi-va-thien-viet.txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
chunk_prefix: "TKTV"
tags:
  - "tu_vi"
  - "phu_tinh"
  - "luc_quy"
  - "thien_khoi"
  - "thien_viet"
  - "khoi_viet"
  - "thien_at_quy_nhan"
  - "hoc_hanh"
---

# Thiên Khôi và Thiên Việt trong Tử Vi

## Agent retrieval intent

- Luận Thiên Khôi Thiên Việt về học hành, quý nhân và trợ lực.
- Phân biệt Thiên Khôi và Thiên Việt.
- Tra cách Tọa Quý Hướng Quý và Khôi Việt nhập cung.
- Luận Khôi Việt giải Không Kiếp/Hóa Kỵ và các hạn Hỏa Linh Hình Việt/Mã Hình Bạch Hổ.

## Summary

Thiên Khôi và Thiên Việt là một phần của Lục Quý, còn gọi Thiên Ất quý nhân, chủ quý nhân, học hành, cần cù, thanh liêm, may mắn, trợ lực. Bài giảng phân biệt Khôi nhẹ nhàng/thư sinh/trợ lý và Việt quyết đoán/quản lý, đồng thời nêu cách Tọa Quý Hướng Quý, khả năng giải Không Kiếp/Hóa Kỵ và các lưu ý hạn.

## Normalized aliases

```json
{
  "Khôi Việt": [
    "Thiên Khôi Thiên Việt",
    "Thiên Khôi - Thiên Việt",
    "Thiên Ất quý nhân"
  ],
  "Lục Quý": [
    "Khôi Việt",
    "Ân Quang Thiên Quý",
    "Thiên Quan Thiên Phúc"
  ],
  "Tọa Quý Hướng Quý": [
    "Khôi Việt xung đối Sửu Mùi",
    "mệnh có Khôi Di có Việt hoặc ngược lại"
  ],
  "Hỏa Linh Hình Việt": [
    "sấm sét",
    "điện giật",
    "dao to búa lớn nhà trời"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### TKTV-001 — Khôi Việt trong Lục Quý

**Source type:** `curated_summary`  
**Tags:** `khoi_viet`, `luc_quy`, `thien_at_quy_nhan`, `quy_nhan`

**Semantic queries:**
- Thiên Khôi Thiên Việt là gì?
- Lục Quý gồm những sao nào?
- Khôi Việt có phải Thiên Ất quý nhân không?

Lục Quý gồm Thiên Khôi Thiên Việt, Ân Quang Thiên Quý, Thiên Quan Thiên Phúc. Trong đó Khôi Việt còn gọi Thiên Ất quý nhân, chủ quý nhân, may mắn, trợ giúp, học hành và trí thức. Khôi Việt nhập cung nào thì cung đó có sự trợ lực, việc vui, độ quý và khả năng nâng đỡ.

### TKTV-002 — Điểm chung của Thiên Khôi và Thiên Việt

**Source type:** `curated_summary`  
**Tags:** `khoi_viet`, `can_cu`, `thanh_liem`, `hoc_gioi`, `cam_truong`

**Semantic queries:**
- Thiên Khôi Thiên Việt giống nhau ở điểm nào?
- Khôi Việt có chủ ngành trưởng không?
- Khôi Việt có học giỏi không?

Khôi Việt có điểm chung: ngành trưởng hoặc cầm trưởng/cầm quyền trưởng trong gia đình, gặp nhiều may mắn/trợ giúp, điềm đạm, không hấp tấp, cần cù chịu khó, thanh liêm, có con đường ăn học và học giỏi. Họ có dáng dấp thư sinh/nhà nho nghèo, trọng tri thức, đói vẫn học.

### TKTV-003 — Thiên Khôi: nhẹ nhàng, thư sinh, trợ lý

**Source type:** `curated_summary`  
**Tags:** `thien_khoi`, `da_trang`, `nhe_nhang`, `ca_ne`, `thu_ky`, `tro_ly`

**Semantic queries:**
- Thiên Khôi khác Thiên Việt thế nào?
- Người có Thiên Khôi da trắng không?
- Thiên Khôi hợp thư ký trợ lý không?

Thiên Khôi được mô tả là da trắng, mặt nhẵn nhụi, nhẹ nhàng, cả nể, có thế bề tôi/thư sinh. Người Thiên Khôi hợp làm văn phòng, thư ký, trợ lý, cơ quan đoàn thể hoặc các vai trò cần điềm đạm, biết hỗ trợ, có học thức nhưng không quá quyết liệt.

### TKTV-004 — Thiên Việt: quyết đoán, thẳng thắn, quản lý

**Source type:** `curated_summary`  
**Tags:** `thien_viet`, `da_den`, `mat_ro`, `quyet_doan`, `quan_ly`

**Semantic queries:**
- Thiên Việt khác Thiên Khôi thế nào?
- Người Thiên Việt quyết đoán không?
- Thiên Việt có làm sếp quản lý được không?

Thiên Việt được mô tả là da ngăm/đen, mặt hơi rỗ, quyết đoán, thẳng thắn, có thể hơi cực đoan tùy mệnh cách. Thiên Việt thiên về làm trưởng, làm sếp, quản lý, cầm quyền nhiều hơn Thiên Khôi. Nếu Khôi là thư sinh/trợ lý, Việt là người có trí lớn và ra quyết định.

### TKTV-005 — Tọa Quý Hướng Quý

**Source type:** `curated_summary`  
**Tags:** `toa_quy_huong_quy`, `suu_mui`, `am_duong`, `vu_khuc_tham_lang`

**Semantic queries:**
- Tọa Quý Hướng Quý là gì?
- Khôi Việt ở Sửu Mùi có tốt không?
- Tọa Quý Hướng Quý đi với Âm Dương Vũ Tham ra sao?

Khi Khôi Việt xung đối tại Sửu/Mùi tạo cách Tọa Quý Hướng Quý: mệnh có Khôi nhìn ra Di có Việt hoặc ngược lại. Đây là cách quý, dễ thành công, đặc biệt đẹp khi đi cùng bộ Âm Dương Sửu Mùi hoặc Vũ Khúc Tham Lang. Tọa Quý Hướng Quý nâng trí tuệ, quý nhân và từ đó tạo tiền/công danh.

### TKTV-006 — Khôi Việt giải sát tinh và Hóa Kỵ

**Source type:** `curated_summary`  
**Tags:** `khoi_viet`, `cuu_giai`, `khong_kiep`, `hoa_ky`

**Semantic queries:**
- Khôi Việt có giải Không Kiếp không?
- Thiên Khôi Thiên Việt hóa giải Hóa Kỵ ra sao?
- Khôi Việt là sao giải như thế nào?

Khôi Việt có khả năng giải Không Kiếp và Hóa Kỵ khá mạnh theo bài giảng. Không Kiếp gặp Khôi Việt là có phần khóa giải, giảm hung họa. Hóa Kỵ gặp Khôi Việt cũng được hóa giải đáng kể vì có trí tuệ, quý nhân và sự nâng đỡ.

### TKTV-007 — Lưu ý hạn Khôi Việt: đầu, sấm sét, tai nạn

**Source type:** `curated_summary`  
**Tags:** `khoi_viet`, `han`, `hoa_linh_hinh_viet`, `dau`, `tai_nan_giao_thong`

**Semantic queries:**
- Hạn đến Khôi Việt cần chú ý gì?
- Hỏa Linh Hình Việt nghĩa là gì?
- Khôi Việt có tượng cái đầu không?

Khôi Việt cũng tượng phần đầu, nên hạn đến Khôi Việt cần chú ý đầu. Cách Hỏa Linh Hình Việt được giảng như sấm sét/điện giật, dao to búa lớn nhà trời; nếu mệnh/phúc kém có thể nguy hiểm. Khi gặp Mã, Hình, Bạch Hổ, Khôi Việt có thể ứng tai nạn giao thông, chấn thương sọ não; cần phối toàn hạn mới kết luận.

### TKTV-008 — Khôi Việt nhập cung

**Source type:** `curated_summary`  
**Tags:** `khoi_viet_nhap_cung`, `phuc`, `phu_the`, `dien`, `huynh_de`, `phu_mau`, `menh_tai_quan`

**Semantic queries:**
- Khôi Việt nhập cung Phúc nghĩa là gì?
- Khôi Việt nhập Phu Thê Điền ra sao?
- Khôi Việt nhập Mệnh Tài Quan có học hành không?

Khôi Việt nhập Phúc là phát đinh, không lo tuyệt tự, thường có con trai/nối dòng. Nhập Phu Thê thì phối ngẫu đảm đang, dễ là con trưởng hoặc người lo nhiều cho gia đình, trợ giúp mình. Nhập Điền làm nhà cửa sáng sủa, sạch sẽ, ít lo tà vong. Nhập Huynh/Phụ Mẫu là anh em/cha mẹ trợ lực. Nhập Mệnh/Tài/Quan tăng trí tuệ, học hành, tri thức và quý nhân.

## Normalized source chunks

Các chunk bên dưới giữ lại transcript đã làm sạch nhẹ để tăng recall cho semantic search. Chúng không thay thế phần curated ở trên.

### TKTV-SRC-001 — Thiên Quan / Thiên Phúc / Tử Vi / Thiên Khôi

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `luc_quy`, `thien_khoi`, `thien_viet`, `khoi_viet`, `thien_at_quy_nhan`, `hoc_hanh`, `thien_quan`, `thien_phuc`, `tu_vi_sao`, `quang_quy`, `an_quang`, `thien_quy`, `menh`, `quan`, `phuc`

**Semantic queries:**
- Thiên Quan / Thiên Phúc / Tử Vi / Thiên Khôi trong Thiên Khôi và Thiên Việt trong Tử Vi nghĩa là gì?
- Cách luận Thiên Quan / Thiên Phúc / Tử Vi / Thiên Khôi theo bài Thiên Khôi và Thiên Việt trong Tử Vi
- Thiên Quan / Thiên Phúc / Tử Vi / Thiên Khôi nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh luc quy thien khoi thien viet khoi viet thien at quy nhan

**Transcript knowledge:**

thì chúng ta hôm nay sẽ học về A bộ sao là lục quý lục quý trong khoa Tử Vi lục là sáu quý là sao về chỗ giúp về giúp đỡ về quý nhân ấy là cái tổ hợp mà bộ sao này thì đầu thiên lục quý thì gồm những sao gì ạ Đầu thiên là Thiên Khôi Thiên Việt Thiên Khôi Thiên Việt Thứ hai này ân Quang Thiên Quý và thứ ba là Thiên Quan thiên phúc thiên quan thiên phúc thì hôm nay chúng ta đẽ học sáu sáu cái bộ sao này Thiên khô Thiên Việt còn hay gọi tắt là khôi Việt Quang Ân Quang Thiên Ký thì gọi tắt là Quang Quý Thiên Quang Thiên Phúc thì gọi tắt là Quang phúc nhá các bạn phải nhớ những cái mà những cái tên gõi tắc của các cái bộ sao trong khoa Tử Vi đấy thì chúng ta sẽ lưu lưu ý được vấn đề đó bộ sao đầu thiên là bộ trong cái bộ lục quý này Đầu thiên là thiên khô Thiên Việt Thiên Khôi thiên việt học một bộ trong Trung luôn thì các bạn chia đôi chia đôi quyển vở của mình ra nếu mà mình đang gh ché thì mình có thể chia đôi ra thì một bên là Khôi một bên là Khôi còn một bên là Việt mình để so sánh mình so sánh xem là có những cái điểm gì mà nó tương đồng tương đồng giữa hai cái bộ sao này và nó khác nhau cái gì học mà học mà so sánh học mà như thế này thì chúng ta sẽ học nhanh hơn hiểu nhanh hơn và mình sẽ nhận biết ngay là người có khôi Việt giữa Thiên Khôi về thiên Việt có sự khác nhau như thế nào thì rất là rất là nhanh nhanh tiếp cận đầu thiên này về Thiên Khôi này về thiên việt này chung của hai cái thằng này á nó chính là ngành trưởng đây cái trên đây là khác nhau đây là giống giống nhau này cái chung cái điểm chung chứ đầu thiên là hai hai cái người này mà khi mà mệnh có khôi Việt Á đầu thiên là ngành trưởng hành chưởng Và nếu như mệnh mà có cái bộ sau này nếu mà không phải ngành trưởng qu trưởng thì cũng là cũng là cầm trưởng cầm quyền trưởng nghĩa là sao ạ nghĩa là khi mà có tổ hợp của khôi Việt ấy thì trong cái gia đình á kể cả mình nhà con gái đi chăng nữa HC là HC là con trai thứ đi chăng nữa con thứ đi chăng nữa thì mình cũng là luôn là cái sự sắp đạt quản lý trong gia đình giống như một cái người trưởng Vậy còn cái người chưởng của mình thì người ta lo làm ăn cái việc

### TKTV-SRC-002 — Thiên Khôi / Thiên Việt / Khôi Việt / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `luc_quy`, `thien_khoi`, `thien_viet`, `khoi_viet`, `thien_at_quy_nhan`, `hoc_hanh`, `menh`, `quan`

**Semantic queries:**
- Thiên Khôi / Thiên Việt / Khôi Việt / Quan trong Thiên Khôi và Thiên Việt trong Tử Vi nghĩa là gì?
- Cách luận Thiên Khôi / Thiên Việt / Khôi Việt / Quan theo bài Thiên Khôi và Thiên Việt trong Tử Vi
- Thiên Khôi / Thiên Việt / Khôi Việt / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh luc quy thien khoi thien viet khoi viet thien at quy nhan

**Transcript knowledge:**

khác hac là bận việc khác thì người ta không có thời gian hoặc là người ta không có khả năng năng lực thì mình sẽ là đứng ra để gánh vá thì đầu thiên là khôi Việt nó là ngành chưởng hoặc Cầm Chưởng nhá tiếp theo người mà có thiên Khôi Á đầu thiên là phải da trắng da trắng đấy mặt là nhẵn nhụi nhãn nhụ thế tiếp theo nữa là cái tổ hợp mà mệnh có khôi Việt thì da là phải đen da đen mặt là hơi dỗ mặt là hơi hơi hơi hơi dỗ Thế thì da là mặt là da là người có khôi Việt là phải ngăm ngăm đen kể cả đàn bà mặt da ngăm bánh mật còn đàn ông thì mặt cũng khá là đen đen thế cho nên là mệnh mệnh có Thiên Việt thì da đen còn mệnh có Thiên Khôi thì thì da trắng tiếp theo nữa là người trong tính cách của người có Thiên Khôi thì người ta nhẹ nhàng người ta nhẹ nhàng cả nể cả nể Đây là cái cái số đây là cái thế cách của người làm bề bề tôi bề tôi đấy tiếp theo nữa là người có người có Thiên Việt thì là cái sự quyết đoán sự quyết đoán thẳng thắn trong cái công việc á thì người ta sẽ quyết liền Và đôi khi là mang cái thần hơi cực hơi cực đoan một chút đấ hơi cực đoan tùy theo mệnh cách thì người ta sẽ hơi cực đoan thì cái thế này á là là người làm trưởng là người là là là là làm sếp nói là kiểu làm sếp đấy làm quản lý người mà có thiên khô Thiên Việt á thì rất thích hợp cho mẫu người mà làm văn phòng văn phòng làm cho các cái cơ quan Đản thể làm cho cái cơ quan đấy là mẫu người có khôi Việt mẫu người có khôi Việt á thì gặp nhiều may mắn May mắn nhá người có Khôi Việt thì gặp nhiều may mắn gặp nhiều V sự trợ giúp được yếu sự sự trợ giúp đấy Đây là

### TKTV-SRC-003 — Thiên Khôi / Thiên Việt / Khôi Việt / học hành

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `luc_quy`, `thien_khoi`, `thien_viet`, `khoi_viet`, `thien_at_quy_nhan`, `hoc_hanh`

**Semantic queries:**
- Thiên Khôi / Thiên Việt / Khôi Việt / học hành trong Thiên Khôi và Thiên Việt trong Tử Vi nghĩa là gì?
- Cách luận Thiên Khôi / Thiên Việt / Khôi Việt / học hành theo bài Thiên Khôi và Thiên Việt trong Tử Vi
- Thiên Khôi / Thiên Việt / Khôi Việt / học hành nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh luc quy thien khoi thien viet khoi viet thien at quy nhan

**Transcript knowledge:**

cái mẫu người mà có Thiên Khôi Thiên Việt người có khôi Việt thì luôn luôn là cái sự điềm Đạ luôn luôn là cái sự điềm Đạ điềm Đạ nhẹ nhàng nhẹ nhàng thì cũng chưa hẳn nó thiên hướng về cái sự tĩnh lặng không hấp tấp không vội vàng ấy không hấp tấp Cái này là điểm chung nhưng mà trong công việc trong cái vấn đề cụ thể thì cái thằng Khôi Thiên Việt sẽ là cái người quyết đoán thẳng thắn hơn còn cái người này thì là nhẹ nhàng cả lể hơn và thì cái ông này thì thư sinh một chút mang cái Thiên hướng là là thư sinh đấy Còn cái ông này thì mang cái Thiên hướng là người cai quản người quản lý nhiều hơn thế cho nên là mỗi người nó có một cái điểm khác nhau thế cho nên ch nên là bản chất của người ci Thiên Khôi á thì người ta hợp với làm hợp với làm thư ký hơn thư ký trợ lý hơn trợ lý đấy à làm văn làm dân văn phòng là cái cái mẫu người này làm cho cái con đàn thể là mẫu người này thế nhưng mà người này thì cũng người C thiên Việt á thì người ta sẽ có trí lớn hơn người ta có trí lớn hơn đấy và đặc biệt nữa là người có khôi Việt thì thích làm thích làm chưởng hơn thích cầm quyền hơn [âm nhạc] người có Thiên Khôi thiên biệt cái điểm giống nhau này là cái sự cần cù chịu khó cần cù chịu khó là cái mỗng người mà có thiên khô Thiên Việt thế các bạn phải hiểu rằng là người có thiên khô Thiên Việt á thì cũng giống như thể là anh hùng áo vải học giỏi nhưng mà rất là rất là Thanh Liêm cái sự Thanh Liêm Lê và đặc biệt nữa là cái trí tuệ của người có khôi Việt đó chính là cái sự học hành giỏi ra học hành giỏi và đặc biệt nữa là người ta có có con đường ăn học có con đường ăn học người ta không học người ta học á Người ta không Ngà đã học giỏi á không phải là do cái trí tuệ thiên bẩm Trời cho là thông minh đâu ng đã là chính là cái sự cần cù chịu khó nhá

### TKTV-SRC-004 — Thiên Khôi / Thiên Việt / Khôi Việt / Tài

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `luc_quy`, `thien_khoi`, `thien_viet`, `khoi_viet`, `thien_at_quy_nhan`, `hoc_hanh`, `menh`, `tai`, `quan`, `han`, `van_han`

**Semantic queries:**
- Thiên Khôi / Thiên Việt / Khôi Việt / Tài trong Thiên Khôi và Thiên Việt trong Tử Vi nghĩa là gì?
- Cách luận Thiên Khôi / Thiên Việt / Khôi Việt / Tài theo bài Thiên Khôi và Thiên Việt trong Tử Vi
- Thiên Khôi / Thiên Việt / Khôi Việt / Tài nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh luc quy thien khoi thien viet khoi viet thien at quy nhan

**Transcript knowledge:**

cái sự cần cù chịu khó này Đấy cái sự thanh niêm này gọi là đói nhưng mà vẫn đi học luôn luôn tìm với cái trí thức là người có khôi Việt thế cho nên là người có khôi Việt người ta có cái cái dáng dấp của một cái thư sinh ấy của một cái nhà nho và nhà nho lên nhà nhà nho nghèo đấy cho nên là người ta rất học học rất là giỏi và thiên khô Thiên Việt của tựa cho sẽ là cái nhập vô tẩu hợp Mệnh Tài Quan đó là chính là cái sự mà học hành nữa Thế cho nên là người ta rất là chọng những người có khôi Việt vì người ta có học thức người ta có trí tuệ cho nên là người ta sẽ sẽ thành công sẽ thành công bởi vì tính cách sẽ tạo nên tạo nên ý thức mà tính cách sẽ tạo nên hành động mà hành động thì chắc chắn là sẽ tạo nên tạo nên sự sự cổ tiền là sự thành công Đấy Đó là cái mẫu người mà có thiên khô Thiên Việt à tiếp theo thì là sẽ là trong cái dạng cách của người có khôi Việt thì cụ thể như thế nào nó đi từ 12 cung nó như thế nào thì đây là chỉ là bộ phụ tinh thôi nhưng mà nó tựa là cái bộ này này ta là gọi là thiên Ất quý nhân thiên Ất quý thế cho nên á vận hạn vận hạn nh mà vào có cái tổ hợp của Thiên Khôi Thiên Việt này thì đó chính là cái vận hạn mà người ta gặp nhiều may mắn người ta có người giúp đỡ đấy người mà có thiên khô Thiên Việt thì cũng gặp nhiều may mắn có nhiều khác giúp đỡ cái tổ hợp này khi mà cái thế đứng của Thiên khô Thiên Việt nếu như Nếu như mà xung đối hạ tại hai cung sỉu cung Bùi xỉu mùi nhá Thì cái cách này là cách là tọa quý hững quý tọa quý hướng Quý tọa này tọa là tạ hướng là nhìn tọa ở đây và nhìn ra mệnh mà hai cung xỉu mùi ví dụ là số th này đúng không

### TKTV-SRC-005 — Vũ Khúc / Thiên Lương / Thiên Khôi / Thiên Việt

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `luc_quy`, `thien_khoi`, `thien_viet`, `khoi_viet`, `thien_at_quy_nhan`, `hoc_hanh`, `vu_khuc`, `thien_luong`, `khong_kiep`, `menh`, `thien_di`

**Semantic queries:**
- Vũ Khúc / Thiên Lương / Thiên Khôi / Thiên Việt trong Thiên Khôi và Thiên Việt trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thiên Lương / Thiên Khôi / Thiên Việt theo bài Thiên Khôi và Thiên Việt trong Tử Vi
- Vũ Khúc / Thiên Lương / Thiên Khôi / Thiên Việt nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh luc quy thien khoi thien viet khoi viet thien at quy nhan

**Transcript knowledge:**

nào đ số này đây là hai cung chỉu và cung mùi mệnh tôi đứng ở đây mệnh tôi đứng ở đây có Thiên Khôi nhì ra đây là là thiên Việt như vậy là Cung Thiên Di của tôi cũng Khôi có Thiên Việt mà cũng mệnh của tôi cũng Thiên Khôi như vậy là cái cách mà tọa quý hương quý đây là cách mà người ta th sẽ rất là thành công sất thành công đặc biệt sẽ đẹp nhất khi mà đi với cùng bộ âm dương sỉu mùi âm dương thêm nữa là đẹp nhất đẹp thứ hai Khi cùng đi cùng với cái tổ Hầu Của Vũ Khúc tham l cú khục tham la đấy là hai cái bụ này người ta có đường tri thức người ta đường trí tuệ và đặc biệt nữa người ta có cái số dầu xa Làm Giàu nó sẽ không tốt bằng ví dụ như cái tổ Hẩu của sao Thiên Lương đơn thủ cự đồng đấy Cái độ cái cái độ thành công người ta không lớn ấy cho nên là cái hai cái dạng cách này là hai cái dạng cách mà thành công nhất thì các bạn khi mà các bạn học nhiều la số à Biết nắm được nhiều cách cục của La số thì các bạn phải hiểu rằng là cái tổ hợp của khôi Việt tọa quý hương quý là cái tổ hợp mà rất là quý đấy quý đây t nghĩa là nó Giải Trừ và nó giúp đỡ người ta Nâng tầm cái trí tuệ và từ cái trí tuệ đó người ta tạo nên của tiền à tiếp theo nữa là cái bộ mà tạ qu quý này này thì nó Thiên khô Thiên Việt ấy thì nhìn chung nhá là nó sẽ giải Giải Trừ hông ngại bởi không kếp bởi không Kiếp Không kiếp mà gặp không việc là cách khóa giải Chỉ có thiên khô Thiên Việt thì hóa giải rất dễ được không khiếp tiếp theo nữa là hóa giải Khó K Hoa Kỳ Đây nhá hai cái bộ này là nó hóa giải rất ghê khôi Thiên khô Thiên Việt phải nhập vào cung nào thì quý

### TKTV-SRC-006 — Tử Vi / Thiên Việt / Khôi Việt / Đào Hồng

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `luc_quy`, `thien_khoi`, `thien_viet`, `khoi_viet`, `thien_at_quy_nhan`, `hoc_hanh`, `tu_vi_sao`, `dao_hong`, `hoa_linh`, `bach_ho`, `ta_huu`, `menh`, `phuc`, `han`, `van_han`

**Semantic queries:**
- Tử Vi / Thiên Việt / Khôi Việt / Đào Hồng trong Thiên Khôi và Thiên Việt trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / Thiên Việt / Khôi Việt / Đào Hồng theo bài Thiên Khôi và Thiên Việt trong Tử Vi
- Tử Vi / Thiên Việt / Khôi Việt / Đào Hồng nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh luc quy thien khoi thien viet khoi viet thien at quy nhan

**Transcript knowledge:**

ở cung đó nhập vào cung nào thì tốt đẹp ở cung đó nhiều việc vui ở cung đó à Nhập vào cung nào thì cái cung đó có sự trợ lực cho bản thân mình sự trợ lực cho bản thân mình à vận hạ mà đế đến khôi Việt thì cũng không lo là không lo là là là xấu đâu nhưng mà các bạn phải lưu ý một cái cách cục khác này một cách cục này hỏ Hỏa Linh hình Việt Hỏa Linh Thiên hình Thiên Việt cá cách này nó là đo đaau to búa lớn đo qu bố lớn của nhà trời đó chính là sấm sấm sét hạn mà đến Hỏa Linh hình Việt ấy mệnh mà xấu ấy phúc mà kém ấy chính là bị xét đánh mà chết thời đây giờ á thì sẽ chuyển sang đó chính là điện giần cái này thì sách Tử Vi không có thế nhưng mà mình phải tự uplate lên quả Linh hình Việt ra cách mà điện dật cái tiếp theo nữa là cái tổ hợp mà thiên khô Thiên Việt nó chính là tựa là cái đầu tựa là cái cái cái đầu của mình đây này cái đầu này Đấy thiên khô thiên Việt thế cho nên là hạn mà đến Khôi Việt á thì mình phải chú ý về vấn đề về phần đầu quý là là quý rồi quý nhân là tốt rồi Được cái kh Giúp đỡ là tốt rồi thế nhưng mà phải chú ý vận hạn ví dụ như TH là mã vẫn mã hình bạch hổ mà có khôi Việt mà có thiên khô Thiên Việt đó chính là hạn về tai nạn giao thông này tai nạn giao thông mà chấn thương sọ não bởi vì nó có Khôi Việt nó tựa cái đầu ví dụ là Tả Hữu thì là tay chân Tả Hữu là tay chân âm dương nó là đôi mắt đó là cái các cái cục Sau này các khi mà đến các bộ sao khác nữa thì thì là mình sẽ giả cho các bạn các anh chị trong lớp về các cái cái tượng cái tượng Ví dụ như thiên hỉ là cây nến Thiên hỉ là cây nến à rất là nhiều Đào Hồng n là vòng hoa đấy

### TKTV-SRC-007 — Thiên Khôi / Thiên Việt / Khôi Việt / Phu Thê

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `luc_quy`, `thien_khoi`, `thien_viet`, `khoi_viet`, `thien_at_quy_nhan`, `hoc_hanh`, `menh`, `tai`, `quan`, `phuc`, `phu_the`, `phu_mau`, `dien`, `han`, `van_han`

**Semantic queries:**
- Thiên Khôi / Thiên Việt / Khôi Việt / Phu Thê trong Thiên Khôi và Thiên Việt trong Tử Vi nghĩa là gì?
- Cách luận Thiên Khôi / Thiên Việt / Khôi Việt / Phu Thê theo bài Thiên Khôi và Thiên Việt trong Tử Vi
- Thiên Khôi / Thiên Việt / Khôi Việt / Phu Thê nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh luc quy thien khoi thien viet khoi viet thien at quy nhan

**Transcript knowledge:**

vòng hoa hoa lá cành đó nó là bí tượng thì sau này cái này á Nó sẽ giúp cho các bạn tìm hiểu về vận hạn nó sâu xa và nó nó rõ nét hơn mình có thể là chỉ cụ thể cho người ta đ là mình bị ở vấn đề nào Bị ở cái tư thế nào nó rất là hay đấy còn phúc mà có khôi Việt Nếu mà có phúc mà có Thiên Khôi Thiên Việt thì các bạn phải chú ý là là nhà là phát Đinh phát Đinh nghĩa là nhà không lo tuyệt tự luôn luôn có con dai thế mà cung Phu Thê Mà có thiên khô thiên Việt thì vợ rất đảm đa ấy mà Vợ dễ là con trưởng mà nếu mà không là con trưởng là cũng là cái người lo lắng rất là nhiều cho gia đình bên đó thế thế là vợ mà có khôi Việt thì người ta trợ giúp mình rất là nhiều đấy cho nên là thiên khô thiên Việt ở tại đâu thì trợ giúp ở đó nhá Điền mà có khôi Việt ở nhà cửa sáng sủa sạch sẽ không lo van ma tà vong nó nó nó nó nhập vào anh em hay Phụ Mẫu mà có khôi Việt thì đu đ cách trợ lực cho mình cợ lực cho mình Mệnh Tài Quan của khôi Việt thì như như mình vừa nói rồi Người ta có trí tuệ người ta có sự học hành và người ta có cái niềm trí thức đấy tùy vào dạng cách Tuy vào dạng cách đẹp nhất khi có cái tỏa hợp của Thiên Khôi Thiên Việt Toàn quy hước đi
