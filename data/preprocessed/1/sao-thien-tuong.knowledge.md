---
title: "Sao Thiên Tướng trong Tử Vi"
source_file: "sao-thien-tuong.txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
chunk_prefix: "STT"
tags:
  - "tu_vi"
  - "chinh_tinh"
  - "sao_thien_tuong"
  - "thuy"
  - "an"
  - "quan_quyen"
  - "hoc_thuc"
  - "ca_ne"
---

# Sao Thiên Tướng trong Tử Vi

## Agent retrieval intent

- Luận Thiên Tướng về học thức, quân quyền, cả nể, tình cảm.
- Tra nghề nghiệp hợp Thiên Tướng.
- Luận các cách Vũ Tướng, Tướng đơn thủ, Lưỡng Tướng đồng hành, Phủ Tướng triều viên.
- Luận Thiên Tướng kỵ Triệt/Không Kiếp và nhập 12 cung.

## Summary

Thiên Tướng thuộc Thủy, hóa khí là Ấn, chủ quân quyền, quân lệnh, học thức, sự tử tế, cả nể và tình cảm. Bài giảng nêu nghề lực lượng vũ trang, luật, y, giáo dục, quản lý tổ chức; các cách đẹp như Vũ Tướng, Tướng đơn thủ, Lưỡng Tướng đồng hành; và kỵ Triệt/Không Kiếp.

## Normalized aliases

```json
{
  "Thiên Tướng": [
    "sao Thiên Tướng",
    "Tướng",
    "Ấn tinh"
  ],
  "Hóa khí Ấn": [
    "con dấu",
    "quân quyền",
    "quân lệnh"
  ],
  "Lưỡng tướng đồng hành": [
    "Thiên Tướng + Tướng Quân",
    "Tướng Quân đồng cung Thiên Tướng"
  ],
  "Đái ấn triều hồi": [
    "Thiên Tướng gặp Triệt",
    "tướng mất đầu",
    "mất đường công danh"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### STT-001 — Bản chất Thiên Tướng: Ấn, quân quyền, quân lệnh

**Source type:** `curated_summary`  
**Tags:** `thien_tuong`, `an`, `quan_quyen`, `quan_lenh`, `thuy`

**Semantic queries:**
- Sao Thiên Tướng chủ về gì?
- Thiên Tướng hóa khí Ấn nghĩa là gì?
- Thiên Tướng có chủ quân quyền không?

Thiên Tướng thuộc hành Thủy, thuộc Bắc Đẩu, hóa khí là Ấn: con dấu, ấn lệnh, quân quyền, quân lệnh. Vì vậy Thiên Tướng liên quan chức trách, tổ chức, kỷ luật, quản lý và quyền hành. Tuy có quyền, Thiên Tướng vẫn mang tính mềm của Thủy: uyển chuyển, nhẹ nhàng, dùng tình nhiều.

### STT-002 — Hình dáng và khí chất quân tử học thức

**Source type:** `curated_summary`  
**Tags:** `thien_tuong`, `hinh_dang`, `mat_vuong`, `mui_cao`, `hoc_thuc`

**Semantic queries:**
- Người Thiên Tướng dáng hình ra sao?
- Thiên Tướng có mũi cao không?
- Thiên Tướng có học thức không?

Người Thiên Tướng thường có nét mặt vuông/chữ điền, tướng quân tử, toát ra sự tử tế và học thức. Nam mệnh dễ có mũi cao, mũi sọc dừa. Thiên Tướng yêu sách vở, kiến thức, học hành, nghiên cứu; nói đến Thiên Tướng là nói đến chữ nghĩa, học thức và sự tử tế.

### STT-003 — Tính cả nể: tình chi phối lý

**Source type:** `curated_summary`  
**Tags:** `thien_tuong`, `ca_ne`, `tinh_cam`, `ngoai_tinh`, `tay_ba`

**Semantic queries:**
- Thiên Tướng có cả nể không?
- Vì sao Thiên Tướng dễ vướng tình tay ba?
- Thiên Tướng dùng tình hơn lý nghĩa là gì?

Thiên Tướng dùng tình cảm nhiều hơn lý trí, ít vội vàng, không thích từ chối và rất cả nể. Điểm yếu này khiến Thiên Tướng dễ vướng tình tay ba hoặc ngoại tình theo kiểu không dứt khoát, cả nam lẫn nữ. Tuy vậy, bản chất nền vẫn là tử tế, học thức, không nên quy kết chỉ vì một sao.

### STT-004 — Nghề nghiệp hợp Thiên Tướng

**Source type:** `curated_summary`  
**Tags:** `thien_tuong`, `luc_luong_vu_trang`, `luat`, `y`, `giao_duc`, `quan_ly`

**Semantic queries:**
- Thiên Tướng hợp nghề gì?
- Thiên Tướng có hợp công an luật y không?
- Thiên Tướng làm thầy giáo được không?

Thiên Tướng hợp lực lượng vũ trang, công an, cảnh sát, quân đội, ngành luật, y dược, giáo dục, giảng viên, thầy thuốc, thầy giáo, thầy tử vi/tướng số. Thiên Tướng cũng hợp quản trị doanh nghiệp, tổ chức, văn phòng luật, trưởng phòng hoặc vị trí cai quản vì có Ấn, quân quyền và học thức.

### STT-005 — Vận Thiên Tướng: thăng chức và ấn cáo

**Source type:** `curated_summary`  
**Tags:** `thien_tuong`, `van_han`, `thang_chuc`, `an_cao`

**Semantic queries:**
- Hạn đến Thiên Tướng có thăng chức không?
- Thiên Tướng trong vận hạn nghĩa là gì?
- Thiên Tướng chủ ấn cáo ra sao?

Thiên Tướng chủ Ấn Cáo. Khi vận/hạn đến Thiên Tướng, nếu cách cục tốt có thể ứng thăng chức, thăng quan tiến chức, nhận nhiệm vụ, chức danh, dấu ấn hoặc quyền quản lý. Kết quả vẫn phải phối Khoa Quyền Lộc, Ấn Cáo, Tướng Quân, vòng Thái Tuế và chính tinh nền.

### STT-006 — Các cách đẹp của Thiên Tướng

**Source type:** `curated_summary`  
**Tags:** `vu_tuong`, `tuong_don_thu`, `loc_ton`, `quoc_an`, `tuong_quan`, `thai_tue`

**Semantic queries:**
- Thiên Tướng đẹp nhất khi đi với sao nào?
- Vũ Tướng có tốt không?
- Lưỡng Tướng đồng hành là gì?

Bài giảng đánh giá cao Vũ Khúc Thiên Tướng và Thiên Tướng đơn thủ. Thiên Tướng cần vòng Lộc Tồn có Quốc Ấn, Tướng Quân; nếu đồng cung Tướng Quân tạo Lưỡng Tướng đồng hành, có thể làm tướng/lãnh đạo lớn trong quân đội/công an. Thiên Tướng cũng rất cần vòng Thái Tuế, Phủ Tướng triều viên, Long Hổ Phượng, Khôi Việt, Xương Khúc, Tả Hữu để thành công rực rỡ.

### STT-007 — Thiên Tướng kỵ Triệt và Không Kiếp

**Source type:** `curated_summary`  
**Tags:** `thien_tuong`, `triet`, `khong_kiep`, `mat_cong_danh`, `giam_tho`

**Semantic queries:**
- Thiên Tướng gặp Triệt có xấu không?
- Thiên Tướng ngộ Không Kiếp nghĩa là gì?
- Đái Ấn triều hồi là gì?

Thiên Tướng sợ nhất Triệt Lộ Không Vong: tướng bị mất đầu, cách Đái Ấn triều hồi, mất đường công danh hoặc công danh bị chặt. Thiên Tướng ngộ Không Kiếp làm giảm tuổi thọ, dễ đi sai đường, mất sự sáng suốt/tử tế vốn có. Cần xem mức độ sát tinh và cát tinh cứu giải.

### STT-008 — Thiên Tướng nhập cung

**Source type:** `curated_summary`  
**Tags:** `thien_tuong_nhap_cung`, `menh_quan`, `tai`, `phu_the`, `phuc`, `di`, `tat`

**Semantic queries:**
- Thiên Tướng nhập cung Phu Thê nghĩa là gì?
- Thiên Tướng nhập Tật bệnh gì?
- Thiên Tướng nhập Phúc Di ra sao?

Thiên Tướng ở Mệnh/Quan tạo tư duy lãnh đạo, làm chủ, quản lý. Ở Tài, tiền thường dùng làm việc thiện/giúp người. Ở Phu Thê, phối ngẫu đảm đang, lo gia đình. Ở Phúc là phát nghiệp binh gia hoặc học hành. Ở Di dễ gặp người lãnh đạo/quan chức giúp. Ở Tử/Huynh là con cái/anh em có học thức. Ở Nô có bạn giúp sự nghiệp. Ở Tật cần chú ý dạ dày, đường ruột, tiêu hóa.

## Normalized source chunks

Các chunk bên dưới giữ lại transcript đã làm sạch nhẹ để tăng recall cho semantic search. Chúng không thay thế phần curated ở trên.

### STT-SRC-001 — Thiên Tướng / Tướng Quân / Điền / học hành

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_tuong`, `thuy`, `an`, `quan_quyen`, `hoc_thuc`, `ca_ne`, `thien_tuong`, `tuong_quan`, `dien`, `hoc_hanh`, `nghien_cuu`

**Semantic queries:**
- Thiên Tướng / Tướng Quân / Điền / học hành trong Sao Thiên Tướng trong Tử Vi nghĩa là gì?
- Cách luận Thiên Tướng / Tướng Quân / Điền / học hành theo bài Sao Thiên Tướng trong Tử Vi
- Thiên Tướng / Tướng Quân / Điền / học hành nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien tuong thuy an quan quyen hoc thuc

**Transcript knowledge:**

Ok hôm nay chúng ta sẽ học tiếp theo bài là sao thiên tướng thì cái này á Sao Thiên Tướng á thì ngũ hành ngũ hành là thuộc thủy thuộc là vòng tròm Bắc đẩ tinh người sao hóa khí hóa khí sang tướng là ấn ấn là cái con con dấu con ấn thế mà hóa khí là ấn chủ về về quân quyền quyền quân lệnh là sao Thiên Tướng này à người mà có sao Thiên Tướng á cái nét mặt người ta thì là vuông vuông cái tướng quân sự quân tử là thể hiện người có sao thiên tướng người mà có sao Thiên Tướng á thì mặt người ta không có tròn đầy đâu nhá người ta sẽ là cái một cái mặt vuông một cái mặt kiểu chữ điền người có sao thiên tướng nhìn thoát lên cái sự mà tử tế thoát lên cái sự học thức của người có sao Thiên Tướng người mà có sao thiên tướng á thì á cái cách mà người ta học cái cách mà người ta nghiên cứu thì cực kỳ Đam mê là người có sao Thiên Tướng cái sự tử tế người sao Thiên Tướng đã đặt lên hàng đầu đó là người có sao Thiên Tướng đó là sự tử tế đấy là người có sao Thiên Tướng Thế mà người mà có sau Thiên Tướng này thường thường á thì rất là đam mê sách vở đam mê kiến thức đấy đam mê học thức là người có sao Thiên Tướng Thiên Tướng nhà người mà có SA Thiên Tướng này luôn luôn là là là Sách vở là luôn luôn rất là nhiều đấy đam mê kiến thức rất hay Đọc sách sau Thiên Tướng người có sao Thiên Tướng thì luôn luôn nhẹ nhàng không bao giờ vội vàng hấp tấp đấy Cái tính cả nẻ của sao Thiên Tướng là lớn này bản nẻ này là người cái sao Thiên Tướng này rất ít khi từ chối và cũng không ngại rất là ngại từ chối ai bao giờ là người có sao thiên tướng người mà có sao Thiên Tướng nhất là đàn ông thì sẽ rất là dễ có cái mũi cái mũi cao cái mũi cao và cái mũi sọc dừa cái mũi sọc dửa mũi rất là cao thế mà người mà cái sao Thiên Tướng thì những cái người mà mũi cao mũi sọc dửa á chính là cái sự quân tử chính là cái sự quân tử nói được làm được đ nói rất là giữ lời là người có sao Thiên Tướng người mà có sao Thiên Tướng thì cái sự đam mê và học hành học vấn văn chương là tốt người có chữ nghĩa là người có sao Thiên Tướng như vậy

### STT-SRC-002 — Thiên Tướng / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_tuong`, `thuy`, `an`, `quan_quyen`, `hoc_thuc`, `ca_ne`, `thien_tuong`, `quan`

**Semantic queries:**
- Thiên Tướng / Quan trong Sao Thiên Tướng trong Tử Vi nghĩa là gì?
- Cách luận Thiên Tướng / Quan theo bài Sao Thiên Tướng trong Tử Vi
- Thiên Tướng / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien tuong thuy an quan quyen hoc thuc

**Transcript knowledge:**

Nói đến sao Thiên Tướng nói phải nói đến sách vở nói đến sao Thiên Tướng là nói đế sự học thức đấy đó chính là sao Thiên Tướng chứ người nó sao thiên tướng thì người ta không bao giờ người ta luôn luôn dùng cái tình Nó lớn hơn là dùng cái lý người có sao Thiên Tướng Thì cái tình nhá cái tình này nó chi phối nó chi phối cái lý đấy Thường thường người ta dùng cái tình cảm nhiều hơn đấy trong tất cả các mối quan hệ thì người có SA Thiên Tướng là như vậy như vậy cái tính cái điểm mà cũng không hay của sa Thiên Tướng đó chính là khi mà người nó sa Thiên Tướng thì bị giống kiểu là các cái các cô mà các cái chị em mà có SA Thiên Tướng thì các anh là toàn là tán tán xong là rất là cả nể cũng cả nẻ cũng không biết là từ chối không dết hoát với ai cho nên là người có s th thướ rất dễ ngoại tình kể cả đàn ông hay là kể cả phụ nữ rất dễ ngoại tình rất dễ vướng vào những cái cuộc tình tay ba đó là người có sao Thiên Tướng bởi vì do cái chính tính chất của cả nể này này Đấy nó nó nó làm chi phối cái sao Thiên Tướng đi đấy chứ nhưng Vậy là nói về như đó là tình cảm thôi còn người th th tướng đa phần là người ta rất là tử tế người ta rất là học thức đấy người ta luôn luôn mang cái trí tuệ hàng đầu là người có sao thiên tướng sao Thiên Tướng nhá thì đặc biệt là rất thích về ngành lực lượng vũ trang lực lượng này vũ trang là công an cảnh sát đấy là hàng đầu đấy tiếp theo nữa là ngành ngành ngành luật đấy ngành y đấy là người có SA Thiên Tướng bởi vì cái học thức người ta giỏi mà người có SA Thiên Tướng cực kỳ I người ta rất là tốt cho nên người ta thể đậu được Y dược là điều hết sức bình thường thôi

### STT-SRC-003 — Thiên Tướng / Quan / hạn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_tuong`, `thuy`, `an`, `quan_quyen`, `hoc_thuc`, `ca_ne`, `thien_tuong`, `menh`, `quan`, `han`, `van_han`

**Semantic queries:**
- Thiên Tướng / Quan / hạn trong Sao Thiên Tướng trong Tử Vi nghĩa là gì?
- Cách luận Thiên Tướng / Quan / hạn theo bài Sao Thiên Tướng trong Tử Vi
- Thiên Tướng / Quan / hạn nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien tuong thuy an quan quyen hoc thuc

**Transcript knowledge:**

Thế thì người thước người ta có thể là nếu mà đúng cách á Khi mà ôm được cái vòng thay Tuế thì người ta thể viết luật cho cả quốc gia được người làm luật được người làm luật sư được đó là người qu sa Thiên Tướng Thế mà người qu sa Thiên Tướng mà khi mà sáng sủa thì khi mà đi cùng những đi vào những lượng đường vũ trang công an cảnh sát á thì người ta có thể là quyền hành được người ta có thể Cai quả được bởi vì hóa khí chủ về ấn chủ về quân quyền con lệnh mà là sao Thiên Tướng chứ nhưng mà đi cùng với cái quân quyền quân lệnh đó thì luôn luôn có một cái gì đó nhẹ nhàng uyển chuyển những cái tình cảm của cái cái tính chất của Vũ Hoành Nó thuộc thủy đó chính là sao Thiên Tướng Thiên Tướng thì chủ về ấn cáo cho nên là khi mà vận đến sao Thiên Tướng thì các anh có thể là thăng chức này Đấy Thăng qua tiến chức này vận hay là tiểu hạn đấy khi mà đến cái sao Thiên Tướng là như vậy khi mà Thiên Tướng mà đóng ở cái tổ hợp về mệnh về Quan đấy thì là người ta luôn luôn tư duy và cái cách mà tư duy một cái cách mà làm về doanh nghiệp làm doanh nghiệp làm về tổ chức cai quản doanh nghiệp Cai bả tổ thức rất là tốt có thể là lên trưởng phòng đấy trưởng phòng làm về những cái văn phòng luật sư rất là là tuyệt vời thế nếu Nếu mà y dược thì cũng là những người mà thầy giỏi người đang Thiên Tướng người chủ về cũng là cái cách mà làm thầy đấy làm thầy đấy làm thầy giảng dạy này thầy giáo này có thể là giảng viên đại học này giảng viên này thầy giáo này bởi vì trí tuệ người ta cao mà cái sự thực tế người ta lớn thế như vậy là khi mà người có sao

### STT-SRC-004 — Vũ Khúc / Thiên Tướng / Tử Vi / Không Kiếp

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_tuong`, `thuy`, `an`, `quan_quyen`, `hoc_thuc`, `ca_ne`, `vu_khuc`, `thien_tuong`, `tu_vi_sao`, `khong_kiep`, `thai_tue`, `bach_ho`, `quan_phu`, `quan`

**Semantic queries:**
- Vũ Khúc / Thiên Tướng / Tử Vi / Không Kiếp trong Sao Thiên Tướng trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thiên Tướng / Tử Vi / Không Kiếp theo bài Sao Thiên Tướng trong Tử Vi
- Vũ Khúc / Thiên Tướng / Tử Vi / Không Kiếp nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien tuong thuy an quan quyen hoc thuc

**Transcript knowledge:**

Thiên Tướng mà làm thầy á thì là nổi danh thiên hà đấy ai cũng thích ai cũng quý ai cũng mến bởi vì sao Bởi vì cái tình cảm người ta lớn người ta giạt rào người ta có thể chia sẻ những cái điiều tốt mà gần như là không lấy không không không lợi dụng không lợi dụng không không lợi dụng về của tiền đó chính là sao Thiên Tướng như vậy là mình phả hiểu rằng người có SA th tướng là người ta luôn luôn mang cái gì đó cả để luôn luôn mang cái sự tự tế và đôi khi Chính cái sự tự tế đó khiến cho người ta Hảo việc đó chính là cái cách mà Tử Vi Thiên Tướng cách Tử Vi thiên tướng nhá cách Tử Vi Thiên Tướng Nếu mà tuyệt vời nhất nếu mà tuyệt vời nhất để những cái con sao Thiên Tướng này khi mà đi cùng những cái bộ sao nào để người ta vừa vừa thực dụng được vừa ít cái tính cả nể mà người ta thành công trong cuộc sống thì đầu thiên mình phải nhắc đến là vũ tướng Vũ Khúc Thiên Tướng đấy Vũ khú Thiên Tướng thứ hai là phải đến cái tổ hợp và Thiên Tướng đơn thủ tướng đơn thủ đấy tướng đơn thủ thì mình đánh giá cao nhất là hai cách này thế tiếp theo nữa là khi mà cái tổ hợp mà Thiên Tướng mà đi cùng với lại những cái tổ hợp mà ví dụ là triệt lộ không V đấy sợ nhất là cái tổ hợp của Triệt lộ không vong như vậy là tướng bị mất đầu đấy tướng bị mất đầu đấy là cái cách mà Đái ấm chiều hồi m mất đường công danh là cái tổ hợp của sao Thiên Tướng gặp triệt hay là cái tổ hợp của sao Thiên Tướng Ngộ Không kiếp đấy thì làm cái tuổi thọ người ta giảm đi rất rất là nhiều người ta sẽ đi những cái con đường nó sai lầm đâ là cái tổ hợp của sao Thiên Tướng thế mà sao thiên tướng mà ôm được cái vòng Thái Tuế thì công danh công thành danh Toại là lớn lắm Ôm vòng Thái Tuế là Thái Tuế Bạch Hổ và Quan Phù đấy

### STT-SRC-005 — Thiên Phủ / Lộc Tồn / Thiên Tướng / Tử Vi

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_tuong`, `thuy`, `an`, `quan_quyen`, `hoc_thuc`, `ca_ne`, `thien_phu`, `thien_tuong`, `tu_vi_sao`, `xuong_khuc`, `khoi_viet`, `loc_ton`, `ta_huu`, `quoc_an`, `tuong_quan`, `phong_cao`, `quan`

**Semantic queries:**
- Thiên Phủ / Lộc Tồn / Thiên Tướng / Tử Vi trong Sao Thiên Tướng trong Tử Vi nghĩa là gì?
- Cách luận Thiên Phủ / Lộc Tồn / Thiên Tướng / Tử Vi theo bài Sao Thiên Tướng trong Tử Vi
- Thiên Phủ / Lộc Tồn / Thiên Tướng / Tử Vi nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien tuong thuy an quan quyen hoc thuc

**Transcript knowledge:**

nếu mà tuổi âm mà đắp được cái bộ tổ hợp của tứ linh cái long của Phượng nữa trong cái thế mà phủ tướng Triều viên tức ng là Vũ Thiên Phủ Thiên Tướng mà đi cùng nhau đấy là cái cách mà người ta thành công rực rỡ người ta thành công rực rỡ rất là tuyệt vời đấy rực rỡ Thiên Tướng đóng ở đâu thì tốt đó thôi người có sao Thiên Tướng tuổi thọ là rất là tốt đấy người thiên tướng tui Họ khá là tốt nếu như mà không có các cái bộ tổ hợp lục sát đánh vào Thế thì người khi mà sao Thiên Tướng này nó cần gì cần đầu thiên là cần vòng Lộc tồn vòng Lộc Tồn thì chắc chắn V trong vòng Lộc tồn nó sẽ đi có Quốc Ấn này và Tướng Quân Nếu như á mà Thiên Tướng sẽ đồng cung với Quốc ấn với Tướng Quân thì cách là lưỡng tướng đồng hành cái cách này là làm Tướng lãnh đạo quân đội hay là công an lớn lắm lớn vô cùng là cái tổ hợp của lưỡng tướng đồng hành thế mà tiếp theo nữa là cần nhất là cốc ấn với tướng quân đấy mà tiếp theo nữa là cần vòng thay Tuế như mình nói rồi vòng thay Tuế đấy Thiên Tướng thì đơn giản vậy thôi nó không cần quá là nhiều quan trọng đâu Nó chỉ cần hai cái này thôi nó cần Cúc Ấn này Phong cáo tướng quân này nó cần những cái bộ sao học như khôi Việt này Lư V tinh để nó làm bác sĩ được này Đấy xưng khúc Phả làm bác sĩ làm thầy giáo được đấy còn nếu mà nó làm lãnh đạo thì phải là cố Ân Tưng quân đó hay là bác sĩ thầy giáo thì phải là Xương Khúc này hay là khôi Việt này Đấy đấy là người những cái tổ hợp hay là du làm thầy thuốc hay cũng là làm thầy Tử Vi làm thầy cũng làm thầy tướng số được cái tổ y sư Cúc khôi Việt đấy hay là Tả Hữu cũng

### STT-SRC-006 — Lộc Tồn / Thiên Tướng / Vòng Thái Tuế / Tử Tức

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_tuong`, `thuy`, `an`, `quan_quyen`, `hoc_thuc`, `ca_ne`, `thien_tuong`, `loc_ton`, `thai_tue`, `ta_huu`, `tai`, `quan`, `phuc`, `tu_tuc`, `phu_mau`, `thien_di`, `huynh_de`, `hoc_hanh`

**Semantic queries:**
- Lộc Tồn / Thiên Tướng / Vòng Thái Tuế / Tử Tức trong Sao Thiên Tướng trong Tử Vi nghĩa là gì?
- Cách luận Lộc Tồn / Thiên Tướng / Vòng Thái Tuế / Tử Tức theo bài Sao Thiên Tướng trong Tử Vi
- Lộc Tồn / Thiên Tướng / Vòng Thái Tuế / Tử Tức nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien tuong thuy an quan quyen hoc thuc

**Transcript knowledge:**

được Tả Hữu Tả Hữu thì cũng là càng càng đẹp cho cái cách này thôi nhưng mà đôi khi mình cảm thấy là khi mà Thiên Tướng thì chỉ cần cái Lộc tồn cốc ấn và thướng quân thôi là đủ lắm rồi ôm thêm cái vòng Thái Tuế và cách phủ tướng Triều viên nữa thì gần như là phải tránh ngán toàn hay là chủ tọa đấy là không đơn giản đâu đấy những người này có thể viết vật cái quốc gia được thay đổi một cái thế hệ được thay đổi cái tư duy được là cái mẫu người mà sao Thiên Tướng th tiếp theo nữa là mình sẽ đi cụ thể về sao Thiên Tướng 12 cung thế khi mà mà sao Thiên Tướng mà đi cùng bệnh tài quan Lúc nãy mình đã nói rồi Nếu mà đi vào cung quan cung bệnh á thì người có cái tư duy tư duy Phả lãnh đạo tư duy làm chủ thế mà tiếp theo nữa là khi mà đi cung Tài á thì người này là dùng cái tiền bạc là làm việc thiện nhiều làm việc tốt nhiều giúp đỡ được người khác nhá chứ nếu mà khi mà đi cùng với lại cái tổ hợp ph thê này vợ là cái người mà đảm đang tháu bác đảm đang lắm lo nghĩ gia đình được lo nghĩ gia đình được đó cái tiếp theo nữa là khi mà đi Gùng vô cung Phúc nà này là phát nghiệp là binh gia phát nghiệp binh đấy phát nghiệp học hành cung di này thì là gặp nhiều nhiều cái đối trọng về môi trường tử tế người ta giúp đỡ mình đi ra nhiều đối trọng người làm lãnh đạo người làm quan chức đó là cung Thiên Di nhá tiếp theo nữa là khi mà đến cái tổ hợp về cung Tử Tức này cung tử này cung Huynh này thì sinh ra là dễ là những cái người mà người ta làm có cái chức vị người ta có học thức Con cái là có học thức đây là anh em con cái đ là có học thức này Văn Văn Phong này anh em hay con cái nó giúp đỡ được mình nó báo hiếu lại được được cho mình hay anh em thì người ta giúp đỡ lại mình đó là C công tử C Huynh chứ C Phụ Mẫu thì Phụ Mẫu thì là sẽ là bố mẹ là là là có đường ăn học có đường ăn học nhá

### STT-SRC-007 — Thiên Lương / Thiên Tướng / Tật / Phụ Mẫu

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_tuong`, `thuy`, `an`, `quan_quyen`, `hoc_thuc`, `ca_ne`, `thien_luong`, `thien_tuong`, `menh`, `phu_mau`, `tat`, `no_boc`

**Semantic queries:**
- Thiên Lương / Thiên Tướng / Tật / Phụ Mẫu trong Sao Thiên Tướng trong Tử Vi nghĩa là gì?
- Cách luận Thiên Lương / Thiên Tướng / Tật / Phụ Mẫu theo bài Sao Thiên Tướng trong Tử Vi
- Thiên Lương / Thiên Tướng / Tật / Phụ Mẫu nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien tuong thuy an quan quyen hoc thuc

**Transcript knowledge:**

có đường ăn học và tiếp theo là khi mà nhập về công cụ mẫu thì rõ ràng là cái bản chất v bố mẹ mình là người tử tế hiền lương thêm một cái nữa là Nếu mà khi mà đóng về tổ hợp cung nô thì bạn bè là sẽ là cái người mà giúp đỡ mình giúp đỡ mình trong con đường sự nghiệp rất là lớn rất là tốt đấy rất là tốt đ về cung tập thì mình chú ý một chút là về vấn đề dạ dày đường ruột dạ dày đường ruột đấy tốt lắm bởi vì là sao thiên tướng mà khi nhập về cung tật ấy thì là nó hành Nó thuộc hành thủy mà cho nên là nó sẽ bị ảnh hưởng bởi vì bởi V cái dại đường Đạ dày và đường tiêu hóa nếu tiếp theo nữa là mình thêm và cho các bạn nữa là là mệnh này mà có sao thiên tướng Phụ Mẫu nó sẽ ăn được cái cách là Phụ Mẫu sẽ có sao Thiên Lương Thọ ấm chều cương là sao Thiên Lương phụ bão mệnh con mình mà có sao Thiên Tướng như vậy là phù trì cho cha mẹ là có cái tuổi thọ tốt là sao Thiên Lương đắm và tụ mẫu Cho nên nếu như chọn lá số chọn vờ sinh hay chọn bất kỳ một cái gì chọn lá số xh cho con mổ đẻ thì là chọn mệnh chim tướng thì rõ ràng là cha mẹ nó Thọ trường này bởi vì cái tổ hợp Thiên Đương nhập vào kh khung Phú bão nhá mình phải lưu ý hết sức điều đó
