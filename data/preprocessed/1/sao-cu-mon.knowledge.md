---
title: "Sao Cự Môn trong Tử Vi"
source_file: "sao-cu-mon(2).txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
batch_id: "tu_vi_batch_4"
chunk_prefix: "CMO"
tags:
  - "tu_vi"
  - "chinh_tinh"
  - "cu_mon"
  - "thuy"
  - "thi_phi"
  - "chuyen_sau"
  - "dao_hoa"
---

# Sao Cự Môn trong Tử Vi

## Agent retrieval intent

- Luận Cự Môn như sao Thủy chủ thị phi, cãi vã, cửa miệng và chuyên sâu.
- Tra Cự Môn về hình dáng, trí tuệ, nghề nghiệp, đào hoa.
- Luận các cách Cự Môn ưa Tuần/Triệt, Cự Môn Hóa Lộc, Cự Môn gặp Hóa Kỵ.
- Nhận diện điểm yếu Cự Môn: bất mãn, khó trị khó dùng, cần tu khẩu.

## Summary

Cự Môn thuộc Thủy, hóa khí chủ thị phi, cãi vã và cửa miệng. Người Cự Môn thường sâu xa, chuyên sâu, học giỏi, tinh tường, hợp y dược, đào tạo, sư phạm, công nghệ, nghiên cứu. Điểm yếu là nói năng dễ gây thị phi, bất mãn, khó trị khó dùng; muốn thành công phải tu khẩu và dùng chuyên môn thay vì sân si.

## Normalized aliases

```json
{
  "Cự Môn": [
    "sao Cự Môn",
    "Cự",
    "cửa miệng",
    "ám tinh",
    "thị phi"
  ],
  "Cự Môn Hóa Lộc": [
    "mở miệng ra tiền",
    "Cự Lộc"
  ],
  "Thạch Trung Ẩn Ngọc": [
    "Cự Môn Tý Ngọ gặp Tuần Triệt",
    "ngọc ẩn trong đá"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### CMO-001 — Bản chất Cự Môn: Thủy, thị phi và cửa miệng

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `cai_va`, `cua_mieng`

**Semantic queries:**

- Cự Môn chủ về gì?
- Cự Môn vì sao là sao thị phi?
- Cự Môn thuộc hành gì?

Cự Môn thuộc Thủy, tượng cái cửa/cổng/cửa miệng. Hóa khí của Cự Môn chủ thị phi, cãi vã, ám khí và lời nói gây rắc rối. Khi Cự Môn tác động mạnh, vấn đề thường không chỉ nằm ở việc biết nhiều mà ở cách truyền đạt, tranh luận và phản ứng bằng lời.

### CMO-002 — Hình dáng người Cự Môn

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `hinh_dang`, `day_da`, `tron_tria`, `dau_tron_than_map`

**Semantic queries:**

- Người có Cự Môn dáng hình ra sao?
- Cự Môn đầu tròn thân mập nghĩa là gì?
- Cự Môn hợp ngũ hành thì béo tốt không?

Bài giảng mô tả người Cự Môn thường đẫy đà, tròn trịa, to lớn, dày lưng vai, đầu tròn thân mập nếu ngũ hành bản mệnh hợp với sao. Đây là hình tướng của sao Thủy có độ đầy và nặng, nhưng phải phối thêm mệnh, chính tinh đi kèm và cát/hung tinh để xác nhận.

### CMO-003 — Trí tuệ Cự Môn: sâu xa và chuyên sâu

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `tri_tue`, `hoc_gioi`, `nghien_cuu`, `chuyen_gia`

**Semantic queries:**

- Cự Môn có học giỏi không?
- Cự Môn chuyên sâu về gì?
- Người Cự Môn có hợp nghiên cứu không?

Cự Môn có trí tuệ sâu xa, chuyên sâu, học giỏi và tinh tường. Người này thường học một biết nhiều, am hiểu rộng và để ý rất kỹ. Bài giảng liên hệ Cự Môn với các lĩnh vực cần đào sâu như y dược, đào tạo, sư phạm, công nghệ thông tin, kỹ sư, chuyên gia và nghiên cứu.

### CMO-004 — Nghề nghiệp hợp Cự Môn

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `nghe_nghiep`, `y_duoc`, `dao_tao`, `su_pham`, `cong_nghe_thong_tin`, `nghien_cuu`

**Semantic queries:**

- Cự Môn hợp nghề gì?
- Cự Môn có hợp y dược sư phạm không?
- Cự Môn có hợp công nghệ thông tin nghiên cứu không?

Các nghề hợp Cự Môn gồm y dược, đào tạo, sư phạm, công nghệ thông tin, kỹ sư, chuyên gia nghiên cứu và những lĩnh vực đầu ngành cần đào sâu. Cự Môn mạnh ở tri thức chuyên môn và khả năng nhìn ra chi tiết người khác bỏ qua. Khi biết tu khẩu, đây là sao rất tốt cho nghề tư vấn, giảng dạy và phân tích.

### CMO-005 — Điểm yếu Cự Môn: truyền đạt kém thành thị phi

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `diem_yeu`, `truyen_dat`, `bat_man`, `ganh_dua`

**Semantic queries:**

- Cự Môn vì sao dễ thị phi?
- Người Cự Môn biết nhiều nhưng nói khó nghe là sao?
- Cự Môn có hay bất mãn không?

Cự Môn biết nhiều, tinh tường, nhưng cách truyền đạt đôi khi không khéo. Chính sự lệch giữa tri thức và lời nói làm họ dễ gặp thị phi. Khi khó thành công lớn hoặc không được dùng đúng, Cự Môn dễ bất mãn, ganh đua với người cùng nghề, bất mãn với xã hội hoặc phản kháng môi trường.

### CMO-006 — Cự Môn khó trị, khó dùng và cần tu khẩu

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `kho_tri_kho_dung`, `tu_khau`, `quan_tri`, `thanh_cong`

**Semantic queries:**

- Cự Môn khó trị khó dùng nghĩa là gì?
- Cự Môn muốn thành công cần tu khẩu không?
- Cách trị Cự Môn là gì?

Bài giảng gọi Cự Môn là người khó trị, khó dùng vì giỏi, biết nhiều, hay để ý và dễ bất mãn. Muốn dùng được Cự Môn phải đặt họ đúng chuyên môn và cho họ không gian chứng minh. Muốn người Cự Môn thành công, nguyên tắc lớn nhất là tu khẩu: nói đúng lúc, đúng cách, giảm ám khí và giảm sân si trong lời nói.

### CMO-007 — Cự Môn ưa Tuần Triệt và cách Thạch Trung Ẩn Ngọc

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `tuan_triet`, `thach_trung_an_ngoc`, `ty_ngo`, `giam_thi_phi`

**Semantic queries:**

- Cự Môn có ưa Tuần Triệt không?
- Thạch Trung Ẩn Ngọc là cách gì?
- Cự Môn Tý Ngọ gặp Tuần Triệt luận thế nào?

Cự Môn đặc biệt ưa Tuần/Triệt vì Tuần/Triệt làm giảm ám tinh, giảm sân si và giúp lời nói chu toàn hơn. Khi Cự Môn cư Tý hoặc Ngọ gặp Tuần/Triệt, bài giảng gọi là cách Thạch Trung Ẩn Ngọc: viên ngọc ẩn trong đá được khai mở, hợp người nghiên cứu, chuyên gia và người vươn tầm bằng trí tuệ.

### CMO-008 — Cự Môn và đào hoa

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `ai_tinh`, `nhay_ben`, `duyen`

**Semantic queries:**

- Cự Môn có đào hoa không?
- Cự Môn là chính tinh đào hoa thứ mấy?
- Cự Môn ái tình nhiều vì sao?

Vì thuộc Thủy và chủ lời nói, Cự Môn có tính đào hoa khá mạnh. Bài giảng xếp Cự Môn trong nhóm chính tinh đào hoa sau Tham Lang, rồi đến Liêm Trinh. Người Cự Môn thường có độ phiêu, nhạy bén, tiếp cận nhanh và có ái tình nhiều, nhưng dễ vướng thị phi tình cảm nếu lời nói và cảm xúc không được kiểm soát.

### CMO-009 — Cự Môn Hóa Lộc và Cự Môn gặp Hóa Kỵ

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `hoa_loc`, `hoa_ky`, `mo_mieng_ra_tien`, `song_hao`

**Semantic queries:**

- Cự Môn Hóa Lộc có mở miệng ra tiền không?
- Cự Môn gặp Hóa Kỵ thì sao?
- Cự Môn Song Hao đắc địa có tốt không?

Cự Môn Hóa Lộc là cách “mở miệng ra tiền”, hợp nghề nói, giảng, tư vấn, môi giới, đào tạo. Nếu thêm Song Hao đắc địa thì khả năng lưu thông, giao tiếp và kiếm tiền qua lời nói càng tốt. Ngược lại, Cự Môn gặp Hóa Kỵ rất mệt vì thị phi chồng thị phi, dễ hỏng việc hoặc bị lời nói làm hại.

### CMO-010 — Cự Môn hãm địa Thìn Tuất

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `ham_dia`, `thin_tuat`, `kho_tinh`, `tranh_dau`

**Semantic queries:**

- Cự Môn hãm địa ở Thìn Tuất thì sao?
- Cự Môn Thìn Tuất có khó chơi không?
- Cự Môn hãm địa có hỏng việc không?

Bài giảng xem Cự Môn hãm ở Thìn/Tuất là cách khó tính, thị phi mạnh, dễ tranh đấu và hỏng việc. Người Cự Môn Thìn/Tuất có thể nhìn tinh, nói sắc, bề ngoài sang hoặc khó tính, nhưng độ mệt mỏi trong quan hệ và môi trường thường cao. Phải phối cát tinh, Tuần/Triệt hoặc Hóa Lộc để giảm xấu.

## Normalized transcript chunks

### CMO-SRC-001 — Cự Môn / Mệnh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `menh`, `tat_ach`, `hoa_ky`

**Semantic queries:**

- Cự Môn / Mệnh trong Sao Cự Môn trong Tử Vi nghĩa là gì?
- Cách luận Cự Môn / Mệnh theo bài Sao Cự Môn trong Tử Vi
- Cự Môn / Mệnh nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh cu mon thuy thi phi chuyen sau

**Transcript knowledge:**

Hôm nay chúng ta sẽ học bộ sao tiếp theo là bộ sao cự Môn Tinh cự Môn đấy cự cự môn tượng là cái cổ môn mô cổng môn ch cổng thế mà tiếp theo nữa là hề ngũ hành là ngũ hành về cái con sao này ngũ Hà ngũ hành là thuộc thủy t Thủy này là hoa khí là về hoa khí của sao tụ môn nó chính là á án chủ là ch chủ về thị phi thị phi thị phi đấy sự cãi vã đó là cái tổ hợp của sao cựu môn này à đầu tiên là mệnh mà có sao cự môn bệnh là có sao cục Môn đấy đầu tiên là hình về hình dáng người sao cự môn là người đẫy đà đẫy đà đấy tròn chịa đấy nó sẽ là nếu mà ngũ hành của bản bệnh nó mà hợp V cái tổ hợp sao tượng Môn này thì người ta sẽ Dạ TH là béo tốt béo tốt người có sao tượng môn thì to lớn to lớn dày dày lưng tối vải người có sau đ môn đầu tròn thân mập là cái tổ của sao cượng môn các bạn nhớ nhá tiếp theo về trí tuệ của người sao cượng môn về trí tuệ đây là về hình giá về trí tuệ trí tuệ người có sao C môn thì người ta rất là sâu xa sâu xa chuyên chuyên sâu cho nên là bả bản chất của người mà có song thụng môn này này học rất là giỏi học rất giỏi đấy học rất giỏi và người ta có thể làm những cái chuyên gia về Nhữ những cái lĩnh vực đầu ngày về cái lĩnh vực đầu ngày Ví dụ như Y Dược Y Dược này người trong m hợp với y dược này hợp với l lĩnh vực về đào tạo đào tạo này sư phạm này sư phạm tiếp theo nữa là người sau cực môn thì người ta hợp nhất á với những cái ngành nề mới nh bây giờ có thể là công vệ thông tin các kỹ sư chuyên gia các chuyên gia nghiên cứu nếu các bạn không biết á thì giáo sư mô Bảo Châu mệnh có sao cựu môn cư tại cung hợ thì cái bản chất của huyệt có sao cựu môn thì người ta tinh lắm người ta tin tất là tinh rồi đượcc bay qua là biết rồi đc rồi bay qua là biết rồi đc hay cái ngay tứ là cái tổ hợp của sa môn này Cho nên là người có s v môn rất là tinh người ta tinh tường và người ta hay để ý hay để ý cho nên là bản thất mọi người S độ môn thì cái gì cũng biết cái gì cũng hay nhưng mà để truyền tải để truyền tải từ cái biết cái hay đó thành cái lời An tiế nói để truyền đạp người khác thì đôi khi nó sẽ có đôi cái phần là là không được kéo Không được kéo thế cho nên là người V sao tự môn á Nó ảnh hưởng bởi cái án này nó chủ về cái sự kị Phi này Cho nên là cái người có sau vộ môn là hay bị cái này Đấy và cái này cũng tương tác ngược lại và hai cái này khi mà cách

### CMO-SRC-002 — Cự Môn / Tuần Triệt / Quan / vận hạn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `van_han`, `hoa_ky`, `tuan_triet`

**Semantic queries:**

- Cự Môn / Tuần Triệt / Quan / vận hạn trong Sao Cự Môn trong Tử Vi nghĩa là gì?
- Cách luận Cự Môn / Tuần Triệt / Quan / vận hạn theo bài Sao Cự Môn trong Tử Vi
- Cự Môn / Tuần Triệt / Quan / vận hạn nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh cu mon thuy thi phi chuyen sau

**Transcript knowledge:**

truyền đạt của người ta người ta rất giỏi người ta rất rất tinh tường thế nhưng mà cái cách tryền đạt của ta không tốt đấy cho nên là bản nhất người song thị phi là người có Song Tự môn là dễ gặp thị phi dễ gặp những cái điều mệt mỏi là cái tổ hợp của sa cự môn này cự môn thì người của sa cự môn người ta học học một biết người người ta am hiểu rộng cái gì cũng tường cái gì cũng tốt thế cho nên là bản chất người sau cực môn ấ người ta mang một cái viên hướng này là khó cái sự điều lĩnh khó có cái sự điều lĩnh khó có cái sự điều lĩnh thế cho nên là để thành công lớn để thành công lớn nhá thì sẽ rất ít mà các bạn biết rồi một thằng rất là giỏi rất chuyên sâu rất chuyên sâu rất giỏi ra rất thành công trong các trí tuệ thế nhưng mà cái thành công của người ta lại lại rất ít thành công lớn lại rất ít thế cho nên là bản chất là người ta sẽ gây ra những điều gì ạ bất mãn mà thể hiện sự bất mãn ở đâu ganh đua với người cùng làm trong nghề lớn hơn là ganh đua với xã hội và rộng hơn nữa thì người ta bảo là phản chế độ phản chế độ đổ rộ cho chế độ đấy thế Thế đây là người có sao cựu môn thì bất mãn nhiều thứ làm ở trong một cái lĩnh vực cơ quan đàn thể thì hay bất mãn với mọi người thế cho nên là cái bản rất của người có sau cự môn này để trị được người ta để trị này để dùng này đấy thì người có sao cữ môn là những cái người mà khó trị khó dùng nhất khó trị khó dùng á là cái tổ hầu ở sau cự môn này à cự môn chỉ hay cự môn mà chỉ hay á khi nó gặp được cái tổ hầu của tuần triển tuần triển nó làm hạn chế cái sân si nó làm hạn chế cái kị Phi và nó khiến cho người ta ăn nói á Nó chu toàn hơn nó chu toàn hơn là cái tổ H của sao cụ môn à nó không là nó làm giảm cái sự ám cái ám tinh cái hóa khí của nó Cho nên là gặp phần triển và chính cái thế mà cự môn cư tại hai cung Tý và cung ọ mà cộng với cái Tần triện này và cộng với cái Tần triện này thì nó trở thành cách là cổ nhân nói rồi cách này là cách Thạch Trung Ẩn Ngọc hay Chung ận Ngọc rất là đẹp những cái người mà người ta làm chuyên gia nghiên cứu và đặc biệt người ta vươn tầm của bản thân mình lên bởi vì Vì sao người ta trầm hơn nặng hơn tĩnh hơn thì cái chủ là cái sao cụ môn thì người có sao cụ môn là muốn thành công á thì chỉ đơn giản là tu khẩu Chỉ đơn giản là là tu khẩu thôi khẩu nó chính là cái miệng chính là cái miệng đ

### CMO-SRC-003 — Đào Hoa / Hóa Lộc / Cự Môn / Mệnh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `menh`, `phu_mau`, `van_han`, `hoa_ky`, `hoa_loc`, `dao_hong`, `tham_lang`

**Semantic queries:**

- Đào Hoa / Hóa Lộc / Cự Môn / Mệnh trong Sao Cự Môn trong Tử Vi nghĩa là gì?
- Cách luận Đào Hoa / Hóa Lộc / Cự Môn / Mệnh theo bài Sao Cự Môn trong Tử Vi
- Đào Hoa / Hóa Lộc / Cự Môn / Mệnh nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh cu mon thuy thi phi chuyen sau

**Transcript knowledge:**

là người cái S C môn do cái mẫu hành này nó thuộc thủy này Cho nên là bản chất nó cũng rất là kéc léo dễ cái sự thay đổi thế ch nên là bản tính bản tính của người V sau C môn á thì nó chủ về về về cái sự ăn nói mà thế cho nên là về sao cự môn nó rất là là đào hoa nó đào hoa sau chính sao đầu hoa sau sau tham Lang đến sau cự Môn đấy và tiếp nữa là sao Liên Trinh đó là bốn cái con sao đào hoa lớn nhất trong khoa Tử vi à về cái sự đào hoa cho nên là người có sao cự môn thì ái tình rất là nhiều ái tình rất là nhiều duyên mà bản chất một người ph sau ph môn thì người ta cũng phiêu cũng rất là có cái độ thươ nhất định của tổ hợp của sô này bởi vì nó thuộc hành thủy cho nên là lúc nào nó cũng có cái độ nhy nhạy bén nhất định cho nên là nó nó nếu mà nó sẽ tiếp cận được rất là nhều cái thứ Nhữ nhiều thứ nhanh cho các cái lĩnh vực đào tạo cho cái xã hội mới bây giờ nó phát triển cho nên là mình đánh giá ở cái thời đại mới á thì mình l đánh dáng rất là cao Nhữ cái cái bộ sao thộc bằng Thủy Vũ annh thuộc thủy đấy thì cái cái mọn này nó những cái tổ hợp mà cái bọn ngôi sao này này thì nó rất là là là tiếp cận rất là nhanh đứa nào tiếp cận nhanh cả thế cho nên là trẻ em mà sinh ra mà mà mệnh ví dụ c môn chẳng hạn thì nó học rất là giỏi cho nên là cha mẹ đào tạo cho nó những cái ngành nghề có thể liên quan đến ngoại ng đi cực tốt đấy mở miệng Kế B tiền nó chính là Cự môn Hóa Lộc cự môn Hóa lộc phóa lộc này cực môn về Song hao nhưng mà song hao này phải đác địa phải đắc địa nhá sau nào mà phải đ phải đắc địa thì mới tốt Thế thì Cự môn xấu nhất là khi nào khi nó cảm phắc kỵ phắc kỵ thì nó rất mệt mỏi nhưng mà cái thằng cự môn này khi mà nó hãm địa nhá cự môn nó hãm địa tại hai cung km Tuất Tìm cung Tuất này tại hai cái cung Tìm Tuất này á thì nó rất là hay hỏng việc nó có lanh ca lanh quanh cự mô nhìn bớp thì cực kỳ tính rất là khó tính nhưng mà mặt ngũ rất là Nếu mà đống với người đàn bà mặt mũ rất sang trọng nhưng mà cái độ thị phi cái độ mệt mỏi cái độ mà khiến cho người ta tranh đấu thì cái loại thìm thất này là cái loại mà đỉnh cao nhất thế cho nên là người thứ tự môn thìm Thất thì rất là khó chơi thật sự là khó chơi cùng và mình cũng gặp rất nhiều trường hợp nó là rất là dở hơi nhưng mà cựu môn ở hai cung ký Ngọ cự môn ở hai cung tị hợ thì nó đỡ hơn rất là nhiều à về cái

### CMO-SRC-004 — Hóa Lộc / Cự Môn / Mệnh / Phu Thê

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `menh`, `tai`, `quan`, `phu_the`, `dien`, `thien_di`, `van_han`, `hoa_loc`, `hoa_khoa`

**Semantic queries:**

- Hóa Lộc / Cự Môn / Mệnh / Phu Thê trong Sao Cự Môn trong Tử Vi nghĩa là gì?
- Cách luận Hóa Lộc / Cự Môn / Mệnh / Phu Thê theo bài Sao Cự Môn trong Tử Vi
- Hóa Lộc / Cự Môn / Mệnh / Phu Thê nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh cu mon thuy thi phi chuyen sau

**Transcript knowledge:**

tổ hợp về đẹp nhất á mình theo mình nghĩ đẹp nhất ở cái tổ hợp sao ch môn nó chính là đi cùng với Thái Dương ở cái thế là Cự nhật cự nhật Dần thân thì Tam Phong Quang Đạ mệnh mệnh của mệnh của của của Bộ trưởng Bộ Giao thông Vận tải Đinh La Thăng cự môn cự môn thái dương cung đại cung cung thân thế cho nên là Cự môn nó chủ về mồm miệng ông nói được và cung thái dương nó chủ về cung quă độ cho nên nói được làm được thực hành đi với nhau hay ví dụ thể là đợt mà nhà nhà thầu mà đến mà làm cái đường sắc trên cao mà rơi xuống dân chửi ngay chửi rất là kinh khủng ở trên báo chí đúng không nào Thế nhưng mà cự môn nó là là cái sự án án tinh thế cho nên là đời ông thì vẫn dính vào vào lao lý chủ tổ đó là đây nó sẽ là gây ra cái sự hỏng việc à cựu cô đẹp nhất giàu có nhất khi mà hợp với hóa lộp hợp rất hợp với hóa lộp hợp với những cái bộ sao về về về chủ về chí tuệ như hóa khoa hóa lầu tiếp theo nữa là về Song hao bởi vì song hao nó chủ về cái hiểu biết ngườ ta rất là rộng cái gì cũng hay Cái gì cũng biết cho nên là cựu cơ Cái Thế mà cựu cơ ở hai cung Mão rộng mà đắt cái tổ hợp của Song hao trúng Thủy Triều Đông cái cách đó được coi là cái cách mà người ta làm mưu chỉ mưu trí hàng đầu mưu chĩ mưu trí hàng đầu khi mà cự môn nó kết hợp với thiên cơ thên cơ chủ về suy nghĩ đấy cự môn nó còn hiểu nhiều biết rộng nữa nó nói ra được nó làm được đấy nó cộng thêm Hóa Lộc nó chính là cái sự ăn nói khéo léo hóa Lộc nó chính là cái sự ăn nói khéo léo thế cho nên là Cự Cơ hóa Lộc song hao thì gần như là rất là giàu có nhưng mà người có cự môn mà đi trong thế cơ cự đồng thì người làm nghề rất tốt nhá người làm nghề rất tốt cho nên đó là những cái cách thì Cự môn mà đi cùng vào cái t cung quan lội thì người ta có thể làm cái nghề về ăn nói sêu môi giới đấy về cung tài thì Cự môn nó lại là cái con sao giữ tiền rất tốt giữ tiề tốt bởi vì nó là là cái sự này Tinh Anh rất là tinh thế cho nên là cự môn thì giữ tiền cực kỳ tốt và quản lý đồng tiền rất tốt quản lý cái gì cũng tốt hết cho nên là Cự môn như vậy cự môn mà nhập về C Phu Thê thì người hối phối ngậu mình nói khá là nhiều và làm làm cho mình mệt mỏi cứ mốn mà đi cùng V khung thên di ra ngoài thì dễ gặp điều thị phi điều tiếng cự Môn đi cùng với cung Điền thì nhà dễ nơi ồn à cự môn kình thất hai nơi đầu đường xóa trợ ấy người bụ thư

### CMO-SRC-005 — Không Kiếp / Cự Môn / Tật

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `cu_mon`, `thuy`, `thi_phi`, `chuyen_sau`, `dao_hoa`, `tu_tuc`, `huynh_de`, `phu_mau`, `khong_kiep`

**Semantic queries:**

- Không Kiếp / Cự Môn / Tật trong Sao Cự Môn trong Tử Vi nghĩa là gì?
- Cách luận Không Kiếp / Cự Môn / Tật theo bài Sao Cự Môn trong Tử Vi
- Không Kiếp / Cự Môn / Tật nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh cu mon thuy thi phi chuyen sau

**Transcript knowledge:**

thế cho nên là Cự môn mà mà nhập và C đền nă nhà dễ lơn ồn ào h karaoke đầu đình xó trợ đấy là là là các cụ cổ nhân nói như vậy cái tiếp theo nữ là Cự môn mà nhập về đổ hợ cung tử thì con cái với mình cũng không hoàa thận n là ă tiếng nói lắm cư môn nhập về cung tật thì chủ về vòng cái vòng cúng họng vòng cúng họng Nếu mà đi cùng V cái tổ của Không kiếp Thiên hình bạch phổ chúng ta sẽ thả trở thành ung thư ung thư vòng h họng đấy về phế phổi các bạn lưu ý cái tiếp theo nữa là Cự môn mà đi cùng huynh đệ hay là nhập về của phụ mẫu thì nếu ở các vị trí tốt thì thì là vẫn đẹp như thường thôi còn Nếu mà lạc Hãn thì cha mẹ an mình hoặc anh em mình cũng không có sự hòa thượng nó quyền còn tùy vào các cái vị trí của sao phụ môn đóng nữa nhưng mà đẹp cự nhật cự nhật đó chính là tổ hộ cự Môn đi cùng với Thái Dương mà TNG tạ hai cung dần thân đi cùng các bộ khoa Quyền Lộc ấn cáo thì người ta làm đến tầm Thứ trưởng Bộ trưởng là hết sức bình thường đấy đó chính là hôm nay là kết thúc sao cự môn tại đây
