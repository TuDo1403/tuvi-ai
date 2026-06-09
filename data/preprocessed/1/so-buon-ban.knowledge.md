---
title: "Lộc buôn bán và lá số kinh doanh trong Tử Vi"
source_file: "so-buon-ban.txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
chunk_prefix: "SBB"
tags:
  - "tu_vi"
  - "kinh_doanh"
  - "buon_ban"
  - "loc_buon_loc_ban"
  - "thai_am"
  - "vu_khuc"
  - "thien_phu"
  - "sat_pha_tham"
---

# Lộc buôn bán và lá số kinh doanh trong Tử Vi

## Agent retrieval intent

- Nhận diện lá số có lộc buôn bán/kinh doanh.
- Phân biệt con buôn thực chiến với người thương mại hóa chuyên môn.
- Tra các bộ sao kinh doanh: Thái Âm, Vũ Khúc, Thiên Phủ, Sát Phá Tham, Mã Khốc Khách, Lộc Tồn, Hóa Lộc.
- Ứng dụng để định hướng nghề nghiệp kinh doanh, đầu tư, thương mại.

## Summary

Bài giảng hệ thống các dấu hiệu lá số có lộc buôn bán: chính tinh phù hợp, bộ Mã Khốc Khách/Lộc Mã, Lộc Tồn/Hóa Lộc/Song Lộc, Hoa Cái, Đào Hồng/Đào Không Sát, Tả Hữu và yêu cầu mệnh phải có độ xông pha, ham tiền, dám rủi ro.

## Normalized aliases

```json
{
  "Lộc buôn bán": [
    "lộc buôn lộc bán",
    "số buôn bán",
    "lá số kinh doanh"
  ],
  "Mã Khốc Khách": [
    "Thiên Mã - Thiên Khốc - Điếu Khách",
    "mã khốc khách"
  ],
  "Lộc Mã giao trì": [
    "Lộc Tồn Thiên Mã đồng cung/xung chiếu",
    "buôn một bán ba nên giàu"
  ],
  "Thương mại hóa ngành nghề": [
    "làm chuyên môn rồi kinh doanh trên chuyên môn",
    "business hóa chuyên môn"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### SBB-001 — Chính tinh mạnh về buôn bán

**Source type:** `curated_summary`  
**Tags:** `chinh_tinh`, `thai_am`, `vu_khuc`, `thien_phu`, `sat_pha_tham`

**Semantic queries:**
- Chính tinh nào mạnh về kinh doanh buôn bán?
- Thái Âm Vũ Khúc có hợp buôn bán không?
- Thiên Phủ Sát Phá Tham có kinh doanh được không?

Bài giảng xếp Vũ Khúc và Thái Âm là hai chính tinh mạnh nhất về kinh doanh, thương mại, buôn bán, kiếm tiền; Thái Âm bóng bẩy hơn, Vũ Khúc thô và thực dụng hơn. Sau đó là Thiên Phủ, rồi đến bộ Sát Phá Tham. Thái Dương và Thiên Lương vẫn có thể làm kinh doanh, nhưng không phải nhóm chuyên/mạnh nhất về buôn bán.

### SBB-002 — Mã Khốc Khách và Lộc Mã giao trì

**Source type:** `curated_summary`  
**Tags:** `ma_khoc_khach`, `thien_ma`, `loc_ton`, `loc_ma_giao_tri`

**Semantic queries:**
- Mã Khốc Khách trong lá số buôn bán nghĩa là gì?
- Lộc Tồn Thiên Mã đồng cung có giàu không?
- Lộc Mã giao trì dùng thế nào?

Bộ Thiên Mã, Thiên Khốc, Điếu Khách gọi là Mã Khốc Khách, rất quan trọng cho buôn bán vì tượng ngựa xe, vận tải, giao thương. Khi Mã Khốc Khách đồng cung hoặc xung chiếu Lộc Tồn tạo Lộc Mã giao trì: “buôn một bán ba nên giàu”. Mã Khốc Khách không có Lộc có thể chỉ là tiểu thương; có Lộc Tồn thì nâng lên đại thương.

### SBB-003 — Các bộ sao tài và thương mại hỗ trợ buôn bán

**Source type:** `curated_summary`  
**Tags:** `hoa_loc`, `loc_ton`, `song_loc`, `hoa_cai`, `ta_huu`, `trang_sinh`, `lam_quan`

**Semantic queries:**
- Bộ sao nào tạo lộc buôn bán?
- Hóa Lộc Hoa Cái Tả Hữu có giúp kinh doanh không?
- Thiên Mã Tràng Sinh Lâm Quan trong buôn bán ra sao?

Các bộ hỗ trợ kinh doanh gồm Hóa Lộc/Song Lộc, Lộc Tồn, Hoa Cái, Thiên Mã, Mã Khốc Khách, Tả Hữu, đất Tràng Sinh/Lâm Quan. Hóa Lộc được giảng là mở miệng kiếm ra tiền, hợp sale/môi giới. Tả Hữu tạo thế “buôn có hội, bán có thuyền”, làm quy mô như doanh nghiệp. Thiên Mã có Tràng Sinh/Lâm Quan làm độ phát triển mạnh hơn.

### SBB-004 — Sát Phá Tham và sát tinh trong kinh doanh thực chiến

**Source type:** `curated_summary`  
**Tags:** `sat_pha_tham`, `tham_linh_hoa`, `khong_kiep`, `kinh_da`, `rui_ro`

**Semantic queries:**
- Sát Phá Tham có hợp kinh doanh không?
- Tham Linh Hỏa phát phú thương nghĩa là gì?
- Không Kiếp Kình Đà có giúp buôn bán không?

Bài giảng cho rằng Tham Linh Hỏa, Phá Không Kiếp, Thất Sát Kình Đà hoặc Sát Phá Tham gặp Kình Đà Không Kiếp Linh Hỏa đều có thể kinh doanh rất chiến. Đây là mẫu có lòng tham, liều, xông pha, dám rủi ro. Nhưng nếu quá hung, thiếu văn tinh/quý tinh, dễ thành buôn gian bán lận, đầu tư ác tay hoặc phạm rủi ro lớn.

### SBB-005 — Đào Hồng, Đào Không Sát và marketing/truyền thông

**Source type:** `curated_summary`  
**Tags:** `dao_hong`, `dao_khong_sat`, `marketing`, `truyen_thong`, `y_tuong`

**Semantic queries:**
- Đào Hồng có giúp bán hàng không?
- Đào Không Sát liên quan marketing thế nào?
- Bộ sao nào hợp truyền thông kinh doanh?

Đào Hồng chủ duyên, sức hút, mối quan hệ và khả năng thu hút khách hàng. Đào Không Sát trong thời hiện đại được diễn giải như truyền thông, marketing, ý tưởng, khả năng tạo chú ý và lan tỏa. Với kinh doanh thời nay, bộ này có thể giúp bán hàng, xây thương hiệu, làm nội dung, truyền thông hoặc khai thác xu hướng.

### SBB-006 — Buôn bán cần lòng tham và độ xông pha

**Source type:** `curated_summary`  
**Tags:** `long_tham`, `xong_pha`, `con_buon`, `thuc_chien`

**Semantic queries:**
- Lá số buôn bán cần tính cách gì?
- Mệnh hiền quá có nên buôn bán không?
- Vì sao kinh doanh cần lòng tham?

Muốn buôn bán thực chiến thì mệnh phải có chút lòng tham, sự xông pha, chiến đấu, liều và chịu rủi ro. Nếu mệnh quá hiền, quá nhiều văn tinh/quý tinh như Thai Phụ, Phong Cáo, Xương Khúc, Khôi Việt, Ân Quang, Thiên Quý, người đó nên theo chuyên môn, quản trị, đầu tư hoặc mô hình business chuyên nghiệp hơn, không nên áp là con buôn ngoài chợ.

### SBB-007 — Thương mại hóa chuyên môn

**Source type:** `curated_summary`  
**Tags:** `thuong_mai_hoa_chuyen_mon`, `chuyen_mon`, `dau_tu`, `business`

**Semantic queries:**
- Mệnh văn tinh có kinh doanh được không?
- Thương mại hóa ngành nghề nghĩa là gì?
- Thiên Lương Xương Khúc Mã Khốc Khách nên làm gì?

Nếu mệnh có khí chuyên môn/văn tinh mạnh nhưng vẫn có bộ kinh doanh như Mã Khốc Khách, Hóa Lộc, Thiên Mã, người đó có thể thương mại hóa ngành nghề: bác sĩ mở phòng khám, giáo viên mở lớp, lập trình viên làm sản phẩm/dịch vụ, chuyên gia tài chính đầu tư, giảng viên mở khóa. Đây vẫn là kinh doanh, nhưng dựa trên nền tảng tri thức và chuyên nghiệp hơn là buôn bán thô.

### SBB-008 — Không phán máy móc chỉ vì có sao kinh doanh

**Source type:** `curated_summary`  
**Tags:** `nguyen_tac_luan`, `linh_hoat`, `khong_may_moc`

**Semantic queries:**
- Có Vũ Khúc Thái Âm là chắc buôn bán không?
- Luận số buôn bán cần tránh gì?
- Tại sao phải linh hoạt khi luận kinh doanh?

Không nên phán máy móc rằng cứ Thái Âm, Vũ Khúc, Mã Khốc Khách, Lộc Tồn là sẽ buôn bán. Phải xét toàn mệnh khí: có xông pha không, có sát tinh/động lực không, có quá hiền hay quá văn tinh không, có lộc/tả hữu/đất sinh vượng không, và nghề cụ thể phù hợp thời đại. Cùng một bộ sao có thể ra con buôn, doanh nhân, nhà đầu tư hoặc chuyên gia thương mại hóa chuyên môn.

## Normalized source chunks

Các chunk bên dưới giữ lại transcript đã làm sạch nhẹ để tăng recall cho semantic search. Chúng không thay thế phần curated ở trên.

### SBB-SRC-001 — Tử Vi / Quan / kinh doanh / buôn bán

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `kinh_doanh`, `buon_ban`, `loc_buon_loc_ban`, `thai_am`, `vu_khuc`, `thien_phu`, `sat_pha_tham`, `tu_vi_sao`, `quan`

**Semantic queries:**
- Tử Vi / Quan / kinh doanh / buôn bán trong Lộc buôn bán và lá số kinh doanh trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / Quan / kinh doanh / buôn bán theo bài Lộc buôn bán và lá số kinh doanh trong Tử Vi
- Tử Vi / Quan / kinh doanh / buôn bán nhập mệnh cung hạn thì luận thế nào?
- tu vi kinh doanh buon ban loc buon loc ban thai am vu khuc thien phu

**Transcript knowledge:**

Ok xin chào mọi người thì hôm nay mình sẽ đến với một cái bài tiếp theo của trong cái khóa học Tử Vi của mình bài này thì có một cái bài mình đặt một cái tên đó là Lộc buôn Lộc bán Lộc buôn Lộc bán trong cái Quá trình mình xem á thì mình xem cho rất nhiều người kinh doanh buôn bán thực ra là tiếp xúc với nhiều dạng người cơ nhưng mà Tất nhiên với một cái người mà theo cái chủ nghĩa duy vật như bản thân mình thì mình cho rằng là cái việc kinh doanh buôn bán kiếm tiền á là cái việc mà cái việc mà mình cảm thấy khá là có hứng thú Thế thì nếu như mà để nói là buôn bán và dân buôn bán kinh doanh ấy nhá Anh chị em đừng đừng đừng đừng đừng hiểu hiểu rất rõ thế này này đã là buôn bán kinh doanh nghĩa là anh chị em nhập cái quần cái áo về anh chị em bán anh chị em nhập con lợn về anh chị em buôn anh chị em bán con lợn đúng không nào anh chị em cao cấp hơn thì anh chị em buôn ô tô đấy buô xe hơi hay là buôn vàng đ đấy nhỏ hơn thì là buôn những cái đồ nó nhỏ nhỏ hơn đúng không nào buôn rau buôn cá đấy chính là buôn Đã là dân buôn bán rồi á thì người ta không quan trọng đến danh nữa công danh hay là danh danh này danh kia nữa quyền chức nữa người ta không phải là công dananh Đấy mà là người ta là buôn bán để kiếm tiền thế thì bài này thì mình sẽ giải quyết vấn đề là anh chị có lộc buôn Lộc bán hay không nhá chứ không phải là vừa anh chị vừa đòi là có công danh có quyền chức chủ tịch này giám đốc kia mà anh chị lại còn muốn buôn bán kinh doanh buôn bán kinh doanh nó cũng là một nghề đấy con buôn con bán đấy đấy chính là những vậy đấy Thế

### SBB-SRC-002 — Vũ Khúc / Thái Âm / Thiên Phủ / Thiên Lương

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `kinh_doanh`, `buon_ban`, `loc_buon_loc_ban`, `thai_am`, `vu_khuc`, `thien_phu`, `sat_pha_tham`, `thien_luong`, `tu_vi_sao`, `menh`, `quan`

**Semantic queries:**
- Vũ Khúc / Thái Âm / Thiên Phủ / Thiên Lương trong Lộc buôn bán và lá số kinh doanh trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thái Âm / Thiên Phủ / Thiên Lương theo bài Lộc buôn bán và lá số kinh doanh trong Tử Vi
- Vũ Khúc / Thái Âm / Thiên Phủ / Thiên Lương nhập mệnh cung hạn thì luận thế nào?
- tu vi kinh doanh buon ban loc buon loc ban thai am vu khuc thien phu

**Transcript knowledge:**

thì về cái cái cái vấn đề mà đây là một cái lá số mà mình đã xem được chưa thì người này là một cái người mà À cô này là một cái người mà dân buôn bán đánh hàng từ bên Trung Quốc về kinh doanh ở Bắc Ninh khá là nổi tiếng thế thì à anh chị em đây là một cái lá số mẫu thôi một cái lá số mẫu mà mình đưa lên thực ra là để lấy ấy có một cái một cái ví dụ minh họa đấy Thế thì đầu thiên là muốn buôn bán kinh doanh á thì phải có những cái con sao liên quan đến buôn bán thì trong khoa Tử Vi thì tất nhiên là sao nào cũng buôn bán được nhưng mà hai con sao chính tinh xin nhắc lại đầu thiên là nói chính tinh mà buôn bán tốt nhất thì mình cho rằng Đấy là đầu thiên là thái âm thứ hai thứ hai đầu thiên là thái âm và thứ hai đấy chính là Vũ Khúc Vũ Khúc và Thái âm là hai con sao chủ về kinh doanh thương mại buôn bán kiếm tiền đấy là như vậy nhưng mà thái âm thì nó bóng bảy hơn Vũ Khúc Thì nó bớt bóng bảy hơn được chưa Đấy là như thế thôi Hai con sao tiếp theo mà mình cho rằng là có thể kinh doanh buôn bán rất là bộ sao tiếp theo mà kinh doanh buôn bán rất tốt thì phải kể đến cái thế Thiên Phủ Thế Thế Thiên Phủ và tất nhiên rồi không thể bỏ qua được cái thế sát phát Tham được chưa đấy chứ không phải là Thái Dương Thái Dương lại không mạnh về kinh doanh buôn bán Thiên Lương không mạnh nhất tất nhiên là Thiên Lương Người có mệnh có Thiên Lương cũng làm được mệnh có thái dương cũng làm được nhưng mà người ta không phải là chuyên và mạnh nhất cái mạnh nhất để kinh nhanh buôn ván phải là Vũ Khúc Thái Âm đứng đầu Thiên Phủ thứ thứ thứ thứ thứ hai và sát phát tham thứ ba thì đấy

### SBB-SRC-003 — Thiên Mã / Mã Khốc Khách / Lộc Tồn / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `kinh_doanh`, `buon_ban`, `loc_buon_loc_ban`, `thai_am`, `vu_khuc`, `thien_phu`, `sat_pha_tham`, `loc_ton`, `thien_ma`, `ma_khoc_khach`, `menh`, `quan`, `thien_di`, `van_han`

**Semantic queries:**
- Thiên Mã / Mã Khốc Khách / Lộc Tồn / Quan trong Lộc buôn bán và lá số kinh doanh trong Tử Vi nghĩa là gì?
- Cách luận Thiên Mã / Mã Khốc Khách / Lộc Tồn / Quan theo bài Lộc buôn bán và lá số kinh doanh trong Tử Vi
- Thiên Mã / Mã Khốc Khách / Lộc Tồn / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi kinh doanh buon ban loc buon loc ban thai am vu khuc thien phu

**Transcript knowledge:**

là cái chính là kinh doanh buôn bán về tiếp theo nữa là trong trong trong cái vấn đề buôn bán anh chị em để ý nhá Cái bộ mà buôn bán mà có thể chúng ta nhìn bằng mắt thường mà chúng ta dễ để ý nhất á Đây chính là bộ mã khốc khách ấy bộ mã khốc khách mã khốc khách là đi cùng với nhau Thiên Mã điếu khách và thiên thiên khốc là Tạo thành cái bộ mã khốc khách ấy người ta có câu thế này này Lộc tồn thiên mã đồng ra có người buôn một lại bán ba nên giàu cho nên là mã khốc khách á cần có gì cần có lộc Tồn có thể là đồng mã khốc bộ mã khốc khách này đồng cung với Lục Lộc tồn hoặc là xung chiếu với Lộc tồn ấy Ví dụ như thể là mệnh có mã khốc khách Thiên Di có Lộc Tồn đấy Hiểu không ạ Mệnh Phải có mã khốc khách nhá mã khóc khách làm gốc nha chứ không phải là Lộc tồn làm gốc mệnh có mã gốc ách làm gốc và nếu như Lộc Tồn tại mệnh hoặc là Lộc tồn Thiên Chi thì tạo thành Lộc Tồn thiên mã đồng G có người buôn một lại bán ba nên dầu cho nên là cái thế Lộc mã giao Trì chính là cái cho nên là cổ nhân nói thẳng rồi cho nên là bộ mã khu khách rất quan trọng đấy Nhưng mà quan trọng là muốn giàu sang phú quý thì phải có lộc tộn bởi vì mã khốc khách nó giống như con ngựa nhưng mà ngựa lại cần ăn cỏ thì mới chạy mới nhanh được mới phất được mới phát ầm mầm ầm mầm lên được cho nên là nếu như mà mã khốc khách không thôi thì có khi là tiểu thương nhưng mà đã là mã khốc khách mà Lộc Tồn thì lại là đại thương đấy chứ không phải đơn giản nữa vì ti Bộ tiếp theo nữa là mình cho rằng là đầu thiên là thiên mã rồi mà Thiên Mã thì chủ về ngựa xe vận tải giao thương

### SBB-SRC-004 — Thiên Mã / Mã Khốc Khách / Lộc Tồn / Hóa Lộc

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `kinh_doanh`, `buon_ban`, `loc_buon_loc_ban`, `thai_am`, `vu_khuc`, `thien_phu`, `sat_pha_tham`, `loc_ton`, `hoa_loc`, `thien_ma`, `ma_khoc_khach`, `dao_hoa`, `dao_hong`, `thien_khong`, `khong_kiep`, `kinh_da`, `linh_hoa`, `ta_huu`, `menh`, `tai`, `quan`

**Semantic queries:**
- Thiên Mã / Mã Khốc Khách / Lộc Tồn / Hóa Lộc trong Lộc buôn bán và lá số kinh doanh trong Tử Vi nghĩa là gì?
- Cách luận Thiên Mã / Mã Khốc Khách / Lộc Tồn / Hóa Lộc theo bài Lộc buôn bán và lá số kinh doanh trong Tử Vi
- Thiên Mã / Mã Khốc Khách / Lộc Tồn / Hóa Lộc nhập mệnh cung hạn thì luận thế nào?
- tu vi kinh doanh buon ban loc buon loc ban thai am vu khuc thien phu

**Transcript knowledge:**

đúng không Thế cho nên là mã khốc khách rất quan trọng hay là thiên mã cũng được lộc Lộc Tồn thiên mã cũng được đấy là như vậy mã khốc khách càng đẹp đấy là đấy là mình đánh giá như thế về tiếp theo nữa là chúng ta có thể để ý nh những cái bộ như tham Linh hỏa phá không kiếp đấy hay là thất sát kình Đà hay là sát phát tham Kình Đà Không kiếp linnh hỏa Cái bộ đó người ta cũng có thể buôn bán kinh doanh doanh đấy hay là người ta nói là tham Linh hỏa phát Phú thương là như thế Cái bộ tiếp theo là mình cho rằng là cái bộ mà chúng ta có thể kinh nhan buôn bán đy chính là hoa cái hoa cái cũng là một trong những cái tài tinh mà hoa cái đấy hoa cái cũng rất là tốt thực ra là đặc biệt thêm nữa là cái tổ hộc của Song Lộc và đặc biệt là hóa Lộc hóa Lộc chính là mở miệng kiếm ra tiền sêu môi giới ăn nói mở miệng kiếm m tiền hóa Lộc về tiếp theo nữa là anh chị em để ý cho mình một cái bộ một cái bộ sao đây chính là cái bộ Đào Hồng Cái bộ đào hồng nó chính là cái bộ về duyên đấy Về về về Đào không Sát Đào Hoa Thiên Không kiếp sát cái thời bây giờ chính là truyền thông marketing đấy đấy ý tưởng Đấy đấy chính là cái bộ Đào Hồng nữa đúng không nào đấy và đặc biệt nữa là anh chị em phải hội tụ nhiều yếu tố đấy ví dụ như thể là thiên mã l phải có đất tràng sinh có đất lâm quan lại càng giàu Ví dụ như thế có Lộc Tồn càng giàu có tả hữu lại buôn có hội bán có thuyền càng giàu đấy đúng không Thế thì cái vấn đề năm ra đây là anh chị em phải nhớ rõ những cái điều mà mình nói trên khi mà mệnh Ví dụ như bây giờ nhá giống như cái lá số này đi cái lá số

### SBB-SRC-005 — Vũ Khúc / Thái Âm / Thiên Mã / Mã Khốc Khách

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `kinh_doanh`, `buon_ban`, `loc_buon_loc_ban`, `thai_am`, `vu_khuc`, `thien_phu`, `sat_pha_tham`, `van_xuong`, `van_khuc`, `thien_viet`, `loc_ton`, `thien_ma`, `ma_khoc_khach`, `khong_kiep`, `da_la`, `linh_hoa`, `ta_huu`, `an_quang`, `thien_quy`, `quoc_an`, `tuong_quan`

**Semantic queries:**
- Vũ Khúc / Thái Âm / Thiên Mã / Mã Khốc Khách trong Lộc buôn bán và lá số kinh doanh trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thái Âm / Thiên Mã / Mã Khốc Khách theo bài Lộc buôn bán và lá số kinh doanh trong Tử Vi
- Vũ Khúc / Thái Âm / Thiên Mã / Mã Khốc Khách nhập mệnh cung hạn thì luận thế nào?
- tu vi kinh doanh buon ban loc buon loc ban thai am vu khuc thien phu

**Transcript knowledge:**

mà anh chị em nhìn thấy mệnh của người ta là mệnh có thái âm rồi mà lại có cái Thiên Mã tràng sinh nữa Thanh Vân Đắc Lộ cách mã khóc khách lại đồng cung mà lại đi cùng với Lộc tồn Miễu Vượng nữa Tạo thách tạo thành cái cách là Lộc mã khốc khách để còn Lộc tồn thiên mã đồng g buôn bán này giàu có Thiên Mã tràng sinh thì kinh khủng thế mà mệnh đ có tuần chung thế cho nên là con người này buôn B kinh doanh ngầm kiểu là buôn buôn buôn lậu buôn gọi là buôn trốn thuế đấy Kiểu kiểu Chứ buôn buôn buôn kiểu tiểu tiểu ngạch đấy đấy và đặc biệt là người ta có tả hữu nữa có Tả Hữu đồng lai nữa Quốc ấn Tướng Quân có Tả Hữu nữa cho nên là người ta buôn có hội bán có thuyền làm quy mô như doanh nghiệp ấy đấy chính là cái lá số này đấy hay là mệnh của Vũ Khúc cũng kịch đấy mệnh của Vũ Khúc mà có tí Linh Hỏa Đà La thì buôn gian bán lận cũng chơi Không Kiếp Ví dụ như sát phát tham Không kiếp bu gian Bá lận cũng chơi hoặc là đầu tư kinh doanh rất rất là chiến rất là ác tay đấy hay là cái mệnh mà có cái Nhưng mà quan trọng là cái lòng tham á anh chị em phải để ý này muốn buôn bán được á thì mệnh phải có tí lòng tham chứ còn nếu như mà mệnh mà không có lòng tham hay không có cái sự điên cuồng á Hay không có sự chiến đấu á thì người ta lại không Buôn bán ví dụ bây giờ anh chị phải hiểu nhá Cái mệnh mà có thai phụ Phong cáo Văn Xương Văn Khúc Thiên khô Thiên Việt Ân Quang Thiên quý quá nhiều văn tinh và quý tinh hội tụ về mệnh thì anh chị không thể định hướng cho người ta đi kinh doanh buôn bán được mà anh chị phải định hướng cho người ta đi làm chuyên môn đi làm tay nghề đúng không

### SBB-SRC-006 — Thái Âm / Mã Khốc Khách / Lộc Tồn / Thiên Lương

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `kinh_doanh`, `buon_ban`, `loc_buon_loc_ban`, `thai_am`, `vu_khuc`, `thien_phu`, `sat_pha_tham`, `thien_luong`, `thien_tuong`, `tu_vi_sao`, `van_xuong`, `van_khuc`, `thien_khoi`, `thien_viet`, `khoi_viet`, `loc_ton`, `ma_khoc_khach`, `dao_hong`, `an_quang`, `thien_quy`, `phong_cao`

**Semantic queries:**
- Thái Âm / Mã Khốc Khách / Lộc Tồn / Thiên Lương trong Lộc buôn bán và lá số kinh doanh trong Tử Vi nghĩa là gì?
- Cách luận Thái Âm / Mã Khốc Khách / Lộc Tồn / Thiên Lương theo bài Lộc buôn bán và lá số kinh doanh trong Tử Vi
- Thái Âm / Mã Khốc Khách / Lộc Tồn / Thiên Lương nhập mệnh cung hạn thì luận thế nào?
- tu vi kinh doanh buon ban loc buon loc ban thai am vu khuc thien phu

**Transcript knowledge:**

Hay hay là làm quản trị thì đúng hơn nếu như mệnh người ta có công danh thì làm quản trị học phải business một chút phải doanh nghiệp phải chuyên nghiệp một tí buôn bán là gì những cái sự nó phá cách ví dụ mệnh ôm tang tế đíu mệnh Ôm Đào không sát thông minh chiến đấu sông pha đấy chứ còn bây giờ bảo là mệnh có Tử Vi Mệnh đế Thái Dương Thiên Lương Thiên Tướng mệnh có Thiên Lương Thiên Tướng toàn khúc xương khôi Việt Đào Hồng ấy rồi Thiên Khôi Thiên Việt Văn Xương Văn Khúc Ân Quang Thiên Quý toàn những quý tinh văn tinh vào mệnh thay phụ Phong cáo mà lại ba bảo người ta là đi buôn bán thì đúng là sai lầm chả có thằng nào người ta hiền lành tử tế mà trí tuệ lại dám ra chợ buôn bán thịt lợn hay là ngồi ở chợ để để để buôn bán hoa quả rồi buôn bán quần áo đấy buôn xe bán bán này bán Kia chẳng hạn ví dụ như thế Con người người ta buôn bán người ta phải tính chất phải xông pha một chút Liều liều một chút mới hay buôn bán mà cứ thật thà như đếm thì cũng không được thế cho nên là anh chị em phải hiểu là là như vậy thế thì cái sự tư duy cái sự tư duy của anh chị em là phải áp dụng cánh chất linh hoạt áp dụng cánh chất linh hoạt không thể áp Đạt à thầy dạy tôi là thái âm mã khốc khách Lộc tồn là kinh doanh được thì tôi phán Bạn kinh doanh Nhưng nếu như mệnh của bạn quá Lành quá Lành quá hiền Ân Quang Thiên Quý Thiên khô Thiên Việt Văn Xương Văn Khúc đ đấy mệnh của bạn thì lại quá hiền lành tử tế và mệnh của bạn lại không có cái sự xông pha không có sự chiến đấu thì cũng không được đúng không nào Nếu như văn Tinh nhập quá nhiều về mệnh

### SBB-SRC-007 — Vũ Khúc / Thái Âm / Mã Khốc Khách / Thiên Lương

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `kinh_doanh`, `buon_ban`, `loc_buon_loc_ban`, `thai_am`, `vu_khuc`, `thien_phu`, `sat_pha_tham`, `thien_luong`, `thien_tuong`, `van_xuong`, `van_khuc`, `thien_viet`, `ma_khoc_khach`, `menh`, `tai`, `tai_chinh`

**Semantic queries:**
- Vũ Khúc / Thái Âm / Mã Khốc Khách / Thiên Lương trong Lộc buôn bán và lá số kinh doanh trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thái Âm / Mã Khốc Khách / Thiên Lương theo bài Lộc buôn bán và lá số kinh doanh trong Tử Vi
- Vũ Khúc / Thái Âm / Mã Khốc Khách / Thiên Lương nhập mệnh cung hạn thì luận thế nào?
- tu vi kinh doanh buon ban loc buon loc ban thai am vu khuc thien phu

**Transcript knowledge:**

thì có khi là theo cái kiểu dạng thì là người ta chỉ nên đầu tư thôi ví dụ người ta học về tài chính học về kinh tế học về thương mại người ta làm kiểu doanh nghiệp chuyên nghiệp và người ta có thể đầu tư ấy đầu tư thôi chứ không phải là làm con buôn người ta sẽ bín hơn người ta có thể đầu tư kinh doanh nhưng mà người ta sẽ kinh doanh trên một cái nền tảng nó chuyên nghiệp hơn hơn nó doanh nghiệp hơn thì hiểu là phải linh hoạt đến như thế anh chị em hiểu nhá chứ không phải là cứ Vũ Khúc với lại Thái Âm sinh ra là buôn B nhưng Vũ Khúc Thì chắc chắn là trong đầu người ta sẽ thèm sẽ thèm một cái gì đó của kiếm tiền của kinh doanh nhưng mà chưa chắc người ta đã phải là kinh doanh Bun bán mà đôi khi người ta làm một cái nghề đó người ta biết thương mại hóa ngành nghề Thí dụ như thể là ví dụ như bây giờ lại nói quay trở về Ví dụ như anh chị em thấy Thiên Tướng mệnh có Thiên Lương đi thiên lương cho nó lành hẳn đi mệnh có thiên lương mà ôm nơi ôm cái tổ của Văn Xương Văn Khúc Thiên khô Thiên Việt mà mệnh lại có tím mã khốc khách thì anh chị em phán thế nào anh chị em xem thế nào anh chị em kết K quả ra sao thì mình phải có định hướng là gì à con người này có thể làm bác sĩ con người này có thể làm giáo viên con người này có thể làm ví dụ con trai có thể làm lập trình và sau đó là người ta gọi là thương mại hóa ngành nghề nghĩa là một là bạn có thể đi đầu tư đất đai hoặc là chứng khoán hoặc là bạn có thể mở Ví dụ như thể là mở phòng khám riêng và bác sĩ mở khỏng phá riêng để gọi là kinh doanh thương mại hóa ngành nghề để kiếm thêm khách hàng cho mình để mình làm ăn thêm hoặc là làm giảng viên Thì mình có thể mở lớp dạy đấy

### SBB-SRC-008 — Linh Hỏa / kinh doanh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `kinh_doanh`, `buon_ban`, `loc_buon_loc_ban`, `thai_am`, `vu_khuc`, `thien_phu`, `sat_pha_tham`, `xuong_khuc`, `linh_hoa`, `menh`

**Semantic queries:**
- Linh Hỏa / kinh doanh trong Lộc buôn bán và lá số kinh doanh trong Tử Vi nghĩa là gì?
- Cách luận Linh Hỏa / kinh doanh theo bài Lộc buôn bán và lá số kinh doanh trong Tử Vi
- Linh Hỏa / kinh doanh nhập mệnh cung hạn thì luận thế nào?
- tu vi kinh doanh buon ban loc buon loc ban thai am vu khuc thien phu

**Transcript knowledge:**

ví dụ như thế thì đấy chính là kính kinh doanh nhưng mà lại dựa trên nền thảng tr tức thì anh chị em phải linh hoạt cái điều này nhớ nhá chứ còn nếu như mà s phá tham mà không kiế Linh Hỏa mà không có Xương Khúc thì nó là thuần võ cách sông pha chiến đấu thôi đấy mệnh mà càng có tuần không vong mệnh mà có tí không vong thì buôn gian bắn lận cũng chơi sá tin vào nhiều thì cũng liều lắm cũng thú tính lắm cái ch tức nghĩ là người ta chấp nhận rủi ro cao á Đấy là như vậy người ta liều thì đấy mới là cái vấn đề mà mình cần phải đưa ra nhá đy cái bài này là như vậy đấy
