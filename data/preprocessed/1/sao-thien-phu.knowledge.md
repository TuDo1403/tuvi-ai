---
title: "Sao Thiên Phủ trong Tử Vi"
source_file: "sao-thien-phuc.txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
chunk_prefix: "STP"
source_note: "Tên file nguồn là sao-thien-phuc.txt nhưng nội dung transcript nói về sao Thiên Phủ."
tags:
  - "tu_vi"
  - "chinh_tinh"
  - "sao_thien_phu"
  - "tho"
  - "thien_kho_quoc_kho"
  - "tai_chinh"
  - "tien_bac"
  - "kinh_doanh"
---

# Sao Thiên Phủ trong Tử Vi

> Source note: Tên file nguồn là sao-thien-phuc.txt nhưng nội dung transcript nói về sao Thiên Phủ.

## Agent retrieval intent

- Luận bản chất Thiên Phủ: kho tiền, tài chính, quản lý dòng tiền.
- Tra sao Thiên Phủ ưa/kỵ: Lộc, Thiên Mã, Vũ Khúc, Khôi Việt, Quang Quý, Không Vong.
- Luận Thiên Phủ nhập Mệnh/Tài/Quan/Điền/Phu Thê/Tật.
- Phân biệt Thiên Phủ đúng cách và Thiên Phủ bị phá cách.

## Summary

Thiên Phủ thuộc Thổ, cầm chòm Nam Đẩu, tượng Thiên kho/Quốc khố, chủ tài chính, tiền sản, tích lũy, quản lý dòng tiền, hưởng thụ cao cấp và tư duy lãnh đạo. Bài giảng nêu các sao ưa/kỵ, nhất là sợ không vong làm kho rỗng, cùng cách luận khi Thiên Phủ nhập 12 cung.

## Normalized aliases

```json
{
  "Thiên Phủ": [
    "sao Thiên Phủ",
    "Phủ",
    "Thiên kho Quốc khố",
    "kho nhà trời"
  ],
  "Thiên kho Quốc khố": [
    "kho tiền",
    "ngân sách",
    "ngân hàng nhà nước",
    "bộ trưởng tài chính"
  ],
  "Kho rỗng": [
    "Thiên Phủ gặp Tuần/Địa Không/Thiên Không",
    "Phủ gặp không vong"
  ],
  "Phủ Tướng triều viên": [
    "Thiên Phủ Thiên Tướng hội chiếu",
    "phủ tướng triều viên"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### STP-001 — Bản chất Thiên Phủ: Thiên kho Quốc khố

**Source type:** `curated_summary`  
**Tags:** `thien_phu`, `thien_kho_quoc_kho`, `tai_chinh`, `tien_bac`, `tho`

**Semantic queries:**
- Sao Thiên Phủ chủ về gì?
- Thiên Phủ là Thiên kho Quốc khố nghĩa là gì?
- Thiên Phủ có phải sao tài chính không?

Thiên Phủ thuộc hành Thổ, cầm chòm Nam Đẩu, tượng Thiên kho/Quốc khố. Nó chủ tiền sản, tài chính, ngân sách, tích lũy và khả năng cai quản dòng tiền. Bài giảng ví Thiên Phủ như ngân hàng nhà nước hoặc bộ trưởng tài chính: Tử Vi có quyền, Thiên Phủ có tiền; muốn vận hành đại nghiệp cần cả quyền lẫn kho.

### STP-002 — Hình dáng và khí chất Thiên Phủ

**Source type:** `curated_summary`  
**Tags:** `thien_phu`, `hinh_dang`, `to_beo`, `huong_thu`, `lanh_dao`

**Semantic queries:**
- Người Thiên Phủ dáng hình ra sao?
- Thiên Phủ có biết hưởng thụ không?
- Thiên Phủ có khí lãnh đạo không?

Người Thiên Phủ đẹp cách thường to lớn, đầy đặn, mặt tròn, da trắng, dáng có vẻ vương phi/phúc hậu. Thiên Phủ biết hưởng thụ theo cách cao cấp: ăn được, chơi được, nói được, làm được; chi mạnh khi cần để tạo dòng tiền lớn hơn. Vì là đế tinh Nam Đẩu, Thiên Phủ có tư duy lãnh đạo, đứng đầu, phát triển và quản lý nguồn lực.

### STP-003 — Tư duy dòng tiền và nghề nghiệp

**Source type:** `curated_summary`  
**Tags:** `thien_phu`, `dong_tien`, `ngan_hang`, `ke_toan`, `tai_chinh`, `bat_dong_san`

**Semantic queries:**
- Thiên Phủ hợp nghề gì?
- Thiên Phủ có hợp ngân hàng tài chính không?
- Thiên Phủ tư duy dòng tiền ra sao?

Thiên Phủ hợp ngân hàng, kế toán, tài chính, bất động sản, đầu tư, quản trị tài sản. Người Thiên Phủ không muốn để tiền chết một chỗ; họ có xu hướng dùng tiền tạo ra tiền, đầu tư đất, chứng khoán, tài sản hoặc hệ thống kinh doanh. Kinh doanh của Thiên Phủ thường ở tầm chính quy, có quy mô, khác kiểu lom dom của tiểu thương.

### STP-004 — Thiên Phủ ưa các bộ sao tài và trí

**Source type:** `curated_summary`  
**Tags:** `thien_phu`, `hoa_loc`, `loc_ton`, `thien_ma`, `thai_tue`, `khoi_viet`, `quang_quy`, `vu_khuc`

**Semantic queries:**
- Thiên Phủ ưa sao nào?
- Thiên Phủ gặp Lộc Tồn Hóa Lộc có tốt không?
- Thiên Phủ có ưa Vũ Khúc Khôi Việt không?

Thiên Phủ ưa Hóa Lộc, Lộc Tồn, Song Lộc, Thiên Mã vì đều là tài tinh/động lực dòng tiền. Thiên Mã Lộc Tồn tạo đại tài khí, buôn một bán ba. Thiên Phủ cũng ưa Vũ Khúc vì Vũ Khúc chủ thương mại, ưa vận Thái Âm/Thái Dương/Vũ Khúc để kinh doanh, và ưa Khôi Việt, Quang Quý, Xương Khúc, Khoa Quyền Lộc vì giúp tư duy sáng, có trí tuệ quyết định đúng. Vòng Thái Tuế và cách Phủ Tướng triều viên có thể tạo công danh lớn.

### STP-005 — Thiên Phủ sợ Không Vong và hung bại tinh

**Source type:** `curated_summary`  
**Tags:** `thien_phu`, `khong_vong`, `tuan`, `dia_khong`, `thien_khong`, `triet`, `kinh_da`

**Semantic queries:**
- Thiên Phủ sợ sao nào?
- Thiên Phủ gặp Không Vong ra sao?
- Thiên Phủ gặp Kình Đà có xấu không?

Thiên Phủ sợ nhất Tuần Trung Không Vong, Địa Không, Thiên Không vì kho đầy tiền thành kho rỗng, khó tích lũy, tư duy kinh doanh sai lệch hoặc thua lỗ. Triệt Lộ làm mất đường công danh/chính ngạch, phải bươn chải hơn. Địa Kiếp làm rơi rớt, lên xuống. Kình Đà làm bên ngoài có vẻ nhiều nhưng bên trong ít, dễ ăn điêu nói dối. Khốc Hư, Song Hao, lục bại cũng làm hao hụt Thiên Phủ.

### STP-006 — Thiên Phủ nhập các cung chính

**Source type:** `curated_summary`  
**Tags:** `thien_phu_nhap_cung`, `menh_tai_quan`, `tu_tuc`, `huynh_de`, `phu_mau`, `phuc`, `di`

**Semantic queries:**
- Thiên Phủ nhập Mệnh Tài Quan nghĩa là gì?
- Thiên Phủ nhập Phúc Di Phụ Mẫu ra sao?
- Thiên Phủ nhập Tử Huynh có tốt không?

Thiên Phủ nhập Mệnh/Tài/Quan đều biểu thị tư duy tiền bạc, kinh doanh, thương mại. Nhập Tử thì con cái sang giàu. Nhập Huynh thì anh em có tư duy làm ăn. Nhập Phụ Mẫu thì cha mẹ cơ bản có tiền/của ăn của để. Nhập Thiên Di dễ ra ngoài gặp môi trường kinh doanh thuận lợi. Nhập Phúc thì gia đình/dòng họ có nhiều người làm ăn buôn bán, có công danh hoặc truyền thống kinh doanh.

### STP-007 — Thiên Phủ ở Phu Thê, Tật, Nô

**Source type:** `curated_summary`  
**Tags:** `thien_phu`, `phu_the`, `tat`, `no_boc`, `gan`, `nghien`

**Semantic queries:**
- Thiên Phủ nhập cung Phu Thê nghĩa là gì?
- Thiên Phủ nhập Tật bệnh gì?
- Thiên Phủ cung Nô ra sao?

Thiên Phủ nhập Phu Thê cho phối ngẫu có tư duy, có thể làm thương mại, tính thường ôn hòa hơn. Nhưng Thiên Phủ có độ hưởng thụ cao: nếu đi cùng Điếu Khách/Không Kiếp dễ nghiện cờ bạc, đam mê phù phiếm, xa hoa. Nhập Tật cần chú ý gan, tuyến gan/tụy/bài tiết; khi mất có thể nhiều phong bì/quan chức đến dự theo cách nói của bài giảng. Nhập Nô là bạn bè nhiều người kinh doanh buôn bán.

## Normalized source chunks

Các chunk bên dưới giữ lại transcript đã làm sạch nhẹ để tăng recall cho semantic search. Chúng không thay thế phần curated ở trên.

### STP-SRC-001 — Thiên Phủ / Tử Vi / Khôi Việt / Tài

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_phu`, `tho`, `thien_kho_quoc_kho`, `tai_chinh`, `tien_bac`, `kinh_doanh`, `thien_phu`, `tu_vi_sao`, `khoi_viet`, `tai`, `quan`, `han`, `van_han`

**Semantic queries:**
- Thiên Phủ / Tử Vi / Khôi Việt / Tài trong Sao Thiên Phủ trong Tử Vi nghĩa là gì?
- Cách luận Thiên Phủ / Tử Vi / Khôi Việt / Tài theo bài Sao Thiên Phủ trong Tử Vi
- Thiên Phủ / Tử Vi / Khôi Việt / Tài nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien phu tho thien kho quoc kho tai chinh tien bac

**Transcript knowledge:**

Ok hôm nay thì chúng ta tiế thc bài tiếp theo thì hôm nay chúng ta sẽ học về sao Thiên Phủ sao Thiên Phủ mọi người chú ý cho cho tôi là cái bài về này rất là quan trọng nhá Sao Thiên Phủ này sao thiên Phủ á cổ nhân thì có mấy câu Thiên Phủ thì biếu V C mặt tròn da trắng thì ô dung thuần Hòa thông minh lại vả lắm tài ba mà Lộc quyền khôi Việt lại ra sang Dầu đó chính là sao Thiên Phủ sao Thiên Phủ thì ngũ hành là thuộc thổ là sao Thiên Phủ này sao Thiên Phủ thì cầm chòm Nam Đẩu tinh tựa là thiên kho quốc khố là sao Thiên Phủ Thiên kho quốc khố như bài trước về sao Tử Vi tôi đã giảng Rồi những cái ngôi sao nào mà thuộc thổ thì cái tính dung dưỡng cái tính bao bọc cái tính thu hút Phi tính đùm lại thì nó rất là lớn đó chính là những cái con sao thộc thổ thế như vậy là con sao Thiên Phủ này ngũ hành thộc thổ tựa là thiên khoa cũ khố như vậy là nó sự tựa cho là sự vùi đắt tựa cho là cái sự tích lũy về tiền sản đấy cai quản về tiền sản cai quản về tài chính là sao Thiên Phủ nó giống thể là một cái ngân hàng Á giống ngân hàng nhà nước á nó chính là sao Thiên Phủ là ông Tử Vi thì có thể là chủ tịch nước nhưng mà riêng về ông Thiên Phủ phải là bộ trưởng tài chính Đấy thống đốc ngân hàng nhà nước giống sao Thiên Phủ như vậy là một ông mà B có quân một ông có tiền thì m làm bên đại nghiệp được chứ còn nếu mà quân quân mà không có tiền n thì mua vũ khí kiểu gì đúng không mua đồ ăn thúc uống kiểu gì rất là khó thế như vậy là sao phủ rất quan trọng sao thủ nó tựa như là cái sự tiền bạc tự là thiên kho quốc khố đây chính là sao thiên Phủ trong một cái đất nước muốn vận hành được chúng ta phải thu thuế thu thuế thì để về về về về nhà nước thì bắt đầu mới làm đường xá được giao thông được thế thì những cái cho nên là sao Thiên Phủ rất quan trọng ở một cái điểm đó nó chính là tựa như là thiên kho cốc khố n là ngân sách nhà nước thời hiện đại gọi là ngân sách nhà nước chẳng hạn đấy

### STP-SRC-002 — Thiên Phủ / Tài / Quan / hạn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_phu`, `tho`, `thien_kho_quoc_kho`, `tai_chinh`, `tien_bac`, `kinh_doanh`, `thien_phu`, `menh`, `tai`, `quan`, `bat_dong_san`, `han`

**Semantic queries:**
- Thiên Phủ / Tài / Quan / hạn trong Sao Thiên Phủ trong Tử Vi nghĩa là gì?
- Cách luận Thiên Phủ / Tài / Quan / hạn theo bài Sao Thiên Phủ trong Tử Vi
- Thiên Phủ / Tài / Quan / hạn nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien phu tho thien kho quoc kho tai chinh tien bac

**Transcript knowledge:**

đó chính là sao Thiên Phủ này người mà có sao thiên phủ á đầu thiên dáng hình thì phải là to lớn giáng hình này là co lớn co béo đấy người có sao Thiên Phủ nhá Nếu như mà ngũ hành bản mệnh mà Thuận sinh cho thuộc thổ nữa Thuận sinh Thuận sinh cho sao thh phủ nữa thì chúng ta phải hiểu rằng á cái bản chất của cái anh Thiên Phủ này thì anh nó Vượng lắm anh Nó rất là to người Đồ lộ lộ ra là sao Thiên Phủ lắng thịt là sao Thiên Phủ người có sau Thiên Phủ á thì người ta có thể là cao 188,9 17 M8 M9 và nặng đến nặng Đế đến 6 70 cân chẳng hạn 7 80 cân chẳng hạn tức là người có sao thiên thủ người có sao thiên thủ cực kỳ to béo cực kỳ vương phi vạn vỡ kể cả đàn bà luôn đàn bà nhìn người sao Thiên Phủ mặt tròn trịa Đấy người ta gọi khuôn chăn đầy đặn và nét ngài nở nang đ chính là cái sao Thiên Phủ này có lẽ là là là Thúy Kiều hay là Thúy Nga đấy thì là là mệnh là sao Thiên Phủ đấy là nói vui là như vậy thế thì người có sao Thiên Phủ thì da là phải trắng mặt phải đầy đạn Tức là sao Thiên Phủ sao Thiên Phủ thì dáng phải to người phải lớn là sao Thiên Phủ chứ người mà qu sao Thiên Phủ á là cái người biết hưởng thụ là cái người biết hưởng thụ và hưởng thụ á theo một cái cách là cao cấp đấy theo một cách cao cấp người mà có sao thiên Phủ á thì ăn được Chơi được Nói được và làm được là người có sao Thiên Phủ kiếm tiền và cũng chi tiêu tiền rất là mạnh đó là cái sao Thiên Phủ này người có sao thiên Phủ có thể là hôm nay có thể đầu tư có thể mời đối tác đi ăn rất là nhiều tiền nhưng mà ngày sau nó có thể kiếm được có một hợp đồng cả nghìn tỷ chẳng hạn đây là người có sao thiên thủ người có sao thiên thủ thì cực kỳ khéo léo trong cái việc mà giao tiếp giao tế với người khác quan hệ đối tác rất là tốt cho nên là người có s k phủ hợp với những cái ngành C thể là ngân hàng hợp với ngành ngân hàng này kế toán này tài chính này bất động sản này đấy

### STP-SRC-003 — Vũ Khúc / Thiên Phủ / Thiên Đồng / Tài

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_phu`, `tho`, `thien_kho_quoc_kho`, `tai_chinh`, `tien_bac`, `kinh_doanh`, `vu_khuc`, `thien_phu`, `thien_dong`, `tai`, `buon_ban`, `han`

**Semantic queries:**
- Vũ Khúc / Thiên Phủ / Thiên Đồng / Tài trong Sao Thiên Phủ trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thiên Phủ / Thiên Đồng / Tài theo bài Sao Thiên Phủ trong Tử Vi
- Vũ Khúc / Thiên Phủ / Thiên Đồng / Tài nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien phu tho thien kho quoc kho tai chinh tien bac

**Transcript knowledge:**

Đây là người có sao Chinh phủ đây là người có sao chh phủ là như vậy người có sao Chinh phủ để cái tư duy của người ta là tư duy về dòng tiền tư duy về dòng tiền luôn biết cách đầu tư luôn biết cách đầu tư về tiền bạc luôn biết cách đầu tư về về vật chất để tạo ra C tiền là người có sao Thiên Phủ ví dụ anh Thiên Phủ này trong tài khoản có 100 tỷ thì anh ấy không dạy gì mà bỏ ngân hàng cả Anh sẽ đi đầu tư mua đất đầu tư về chứng khoán đấy người g th phủ như vậy Đấy tức là luôn luôn người ta có cái sự bật lên luôn luôn người ta sự tư duy để người ta phát triển của tiền Chứ người ta không bao giờ để tiền chết một chỗ và không bao giờ dừng được đó chính là cái tư duy của người pha sao Thiên Phủ thế như vậy để suy ra được kết hợp ở dưới đây thì mình nói rằng á người đến sao người có sao Thiên Phủ thì người ta luôn luôn có một cái tứ trí tuệ vươn tầm luôn luôn một cái thể hiện là mình sẽ là cái người đứng đầu đấy bởi vì sao Bởi vì nó cầm tròm nam đẩ tinh nó đ là một cái một cái đế tinh đế tòa cũng là một cái dạng đế tinh đế tòa để cai quản tròn nam đầu tinh rồi cho nên là người có s n phủ luôn luôn có cái trí tuệ cái tư duy luôn cái tư duy phát triển cái tư duy của những cái người lãnh đạo tư duy của người mà đứng đầu đấy là người V sao Thiên Phủ là như vậy thế như vậy là người V sao Thiên Phủ thì người ta biết kinh doanh biết đầu tư và đam mê kinh doanh đam mê buôn bán là người có sao Thiên Phủ nhưng mà kinh doanh buôn bán ở cái Ngành Chính này ấy nó khác nó không có khái niệm Lom zom như Ví dụ như anh Vũ Khúc Như anh Thiên Đồng chẳng hạn đó là cái người có SA thủ là như vậy

### STP-SRC-004 — Vũ Khúc / Thiên Phủ / Thiên Mã / Lộc Tồn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_phu`, `tho`, `thien_kho_quoc_kho`, `tai_chinh`, `tien_bac`, `kinh_doanh`, `vu_khuc`, `thien_phu`, `thien_tuong`, `loc_ton`, `hoa_loc`, `thien_ma`, `thai_tue`, `quan_phu`, `menh`, `tai`, `quan`, `phuc`

**Semantic queries:**
- Vũ Khúc / Thiên Phủ / Thiên Mã / Lộc Tồn trong Sao Thiên Phủ trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thiên Phủ / Thiên Mã / Lộc Tồn theo bài Sao Thiên Phủ trong Tử Vi
- Vũ Khúc / Thiên Phủ / Thiên Mã / Lộc Tồn nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien phu tho thien kho quoc kho tai chinh tien bac

**Transcript knowledge:**

về vấn đề tiếp theo thì sao Thiên Phủ nó cần những cái bộ sao gì sao Thiên Phủ thì ưa nhất là cái tổ hợp của Hóa Lộc và sao Lộc tồn tiếp theo nữa là sao thiên mã bởi vì sao Bởi vì cái tổ hợp này Thiên Mã Lộc Tồ nó chính là đại Tải tí nó chính là những sao tài tinh thì Thiên Phủ ưa những cái bộ tài tinh Lộc tồn mà Thiên Mã đồng G mà có người muôn một mà bán ba lên giầu đó là cái tổ hợp của Lộc tồn thết mã có người mà Thiên Phủ s hóa Lộc người ta cực kỳ khéo léo đấy cực kỳ khéo léo chi tiêu cũng được mà làm ăn thì cũng rất là là nhanh là cái tổ hợp của Hóa Lộc Lộc tồn là cái tổ hợp của Song Lộc Triều viên cái tổ hợp của sao thiên mã hay là cái tổ hợp của vòng thái tuế vòng Thái Tuế rất ưa vòng Thái Tuế ví dụ là cái tổ hợp người mà phủ thủ tướng Triều viên mà ôm vòng Thái Tuế là công thành danh Toại ngay đấy theo thiên tướng sao Thiên Phủ ấy thì trong cái tổ hợp về Mệnh Tài Quan đấy nếu như mà ôm được cái vòng Thái Tuế là Đắc được cái tổ hợp của Thái Tuế là Thái Tuế bạch khổ Quan phù Nếu mà dành cho người tuổi âm là bộ tứ linh cái long hổ phượng thì có thể người ta làm Chánh Tòa án được người ta làm có thể viết luật quốc gia được cai quản kinh tế của cả một tỉnh được cả một huyện được cả một tỉnh được tiếp theo là cả Trung ương được đó tùy theo Phúc báu của mỗi người Tùy theo sức mật của mỗi người và tùy theo cái môi trường người ta làm được thì người ta sẽ làm nhữ cái tầm như vậy đó chính là cái vòng Thái Tuế đấy tiếp theo nữa là Thiên Phủ thì ưa đi cùng với những cái bộ sao như Vũ Khúc đấy Vũ Khúc là rất là ưa nó rất là ưa bởi

### STP-SRC-005 — Vũ Khúc / Thái Âm / Thiên Phủ / Thiên Khôi

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_phu`, `tho`, `thien_kho_quoc_kho`, `tai_chinh`, `tien_bac`, `kinh_doanh`, `vu_khuc`, `thai_am`, `thien_phu`, `thien_khoi`, `thien_viet`, `khoi_viet`, `thien_khong`, `dia_khong`, `quang_quy`, `quan`, `van_han`

**Semantic queries:**
- Vũ Khúc / Thái Âm / Thiên Phủ / Thiên Khôi trong Sao Thiên Phủ trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thái Âm / Thiên Phủ / Thiên Khôi theo bài Sao Thiên Phủ trong Tử Vi
- Vũ Khúc / Thái Âm / Thiên Phủ / Thiên Khôi nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien phu tho thien kho quoc kho tai chinh tien bac

**Transcript knowledge:**

vì là Vũ Khúc nó chính là là chủ về kinh doanh thương mại mà cái tiếp theo nữa là sa nếu mà nó đi đến cái Vận nó ưa những cái vận sao Thái Âm sái Dương Đó là những cái vận người ta kinh doanh tốt đấy vận có sao Vũ Khúc vận có sao Hay là những cái bộ sao về khôi Việt đấy Thiên Khôi Thiên Việt Khôi Việt này Đấy Quang Quý cũng ưa này Quang Quý này ưa khôi Việt này ưa Quang Quý này đúng không đấy các bạn phải hiểu rõ ràng là chúng ta đang học những cái bộ sao mà ưa nó nhá chứ còn Thiên Phủng thì sợ nhất là cái gì sợ nhất Á đầu thiên mình phải nói đế tuần Trung không vong tuần Trung không vong sợ nhất thứ hai Phả là địa không sợ Đất thứ ba là Thiên Không Vâng Tại sao tôi lại nói về ba cái bộ sao này tuần tuần không Địa Không và Thiên Không Người ta bảo á Thiên Phủ mà khi mà cùng với cái bộ sao không vong hay là Địa Không ba cái con sao khô vong này thì giống như một cái kho đang chứa đầy tiền trở thành ngay cái kho rỗng trở thành ngay cái kho rỗng thế như vậy là khi mà Thiên Phủ sợ nhất những bọn này người có sao Thiên Phủ mà gặp những cái bọn này á gần như là không tích lũy được tiền bạc như T tư duy người ta bị sai lệch tư duy người ta bị sai lệch người ta kinh doanh thua lỗ người ta kinh doanh thất bại vận đến sao kên phủ mà cùng với cái bộ sao này cũng là cái vận mà thất bả đấy Mọi người phải hiểu rõ như vậy đấy thế người mà có sao cái tổ hợp mà sao Thiên Phủ mà đi vào vận thì rất là sợ những cái ba con không này tiếp theo nữa là nó sợ hơn nó sợ đỡ hơn thôi là cái tổ hợp của Triệt lộ này triệt lộ này của điện kiếp này và tiếp

### STP-SRC-006 — Thiên Phủ / Không Kiếp / Kình Đà / Tài

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_phu`, `tho`, `thien_kho_quoc_kho`, `tai_chinh`, `tien_bac`, `kinh_doanh`, `thien_phu`, `thien_khong`, `dia_khong`, `dia_kiep`, `khong_kiep`, `kinh_da`, `menh`, `tai`, `quan`, `van_han`

**Semantic queries:**
- Thiên Phủ / Không Kiếp / Kình Đà / Tài trong Sao Thiên Phủ trong Tử Vi nghĩa là gì?
- Cách luận Thiên Phủ / Không Kiếp / Kình Đà / Tài theo bài Sao Thiên Phủ trong Tử Vi
- Thiên Phủ / Không Kiếp / Kình Đà / Tài nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien phu tho thien kho quoc kho tai chinh tien bac

**Transcript knowledge:**

theo nữa là bổ hầu kình đà đi cùng với triệt lộ á thì mất đường công doanh đấy không không không không trong chính ngạch được phải bươn chải làm ăn thôi Nó vất vả hơn cùng với sau Địa Kiếp thì làm đôi khi là bị rơi rớt đấy rơi rớt nó không có không có sức ổn định nó lên lên xuống xuống còn đi cùng với Kình Đà thì trở thành cái người ăn Điêu nó rối nhiều ăn điêu nói rối đấy Kình Đà mà khi mà đi vào cái mệnh và cái sao Thiên Phủ á thường thường là người ta chỉ có cái cái vẻ bề ngoài như cái bên trong là rất là ít cái bên trong là rất là ít đó chính là cái người mà có sao thiên vủ ngộ Kình Đà đấy Hay tiếp theo nữa là cái tổ hợp về à các cái lục bại về tổ hợp lục bại khốc hư song hao đấy rất là là là kém rất là kém đi nó nó nó làm cho hao hụt đi Đấy mình phải hiểu rõ như vậy để mình hiểu rằng á là sao Thiên Phủ nó cần những cái bộ sao gì Thiên Phủ thì nhớ cái ky cái ky Ở đây có nghĩa là những cái khi Quốc là sao thiên thủ thì là thiên kho Quốc phố tựa là kho rồi mình không cần phải nhớ nhiều à Như vậy là sao Thiên Phủ chủ về thương mại tài chính thì ưa những cái bộ sao về về Lộc bộ sao về kinh doanh bộ sao về thương mại và nó ưa những cái vận về năng động về sáng tạo đó và tiếp theo nữa là Thiên Phủ là cây kho như vậy là cây kho thì sợ nhất cái bọn trộn cướp bọn trộn cướp thì là gì tuần Trung không vong triệt lộ không vong Không Kiếp đấy Thiên không và tình Đà mình phải chú ý như vậy và đặc biệt Thiên Phủ sợ nhất là t không tần Trung không vong Địa Không và thiên không tiếp theo là chúng ta sẽ đến Thiên Phủ đóng ở 12 cung sau Thiên Phủ á Khi mà Đóng vô cung bệnh Cung tài cung quan nó đều biểu thị cho sự kinh doanh về thương mại cả về cái tư duy về tiền của cả cái tiếp theo nhá

### STP-SRC-007 — Thiên Phủ / Không Kiếp / Phu Thê / Phúc

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_phu`, `tho`, `thien_kho_quoc_kho`, `tai_chinh`, `tien_bac`, `kinh_doanh`, `thien_phu`, `khong_kiep`, `phuc`, `phu_the`, `phu_mau`, `thien_di`, `huynh_de`, `buon_ban`

**Semantic queries:**
- Thiên Phủ / Không Kiếp / Phu Thê / Phúc trong Sao Thiên Phủ trong Tử Vi nghĩa là gì?
- Cách luận Thiên Phủ / Không Kiếp / Phu Thê / Phúc theo bài Sao Thiên Phủ trong Tử Vi
- Thiên Phủ / Không Kiếp / Phu Thê / Phúc nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien phu tho thien kho quoc kho tai chinh tien bac

**Transcript knowledge:**

siêu Thiên Phủ đi cùng cái tổ hợp của cung tử này thì con cái là sang dàu được chưa huynh đệ này anh em là có tư anh em là có tư duy về làm ăn kinh doanh tiếp theo nữa là đến cụ phụ mẫu cha mẹ cơ bản là có tiền cha mẹ cơ bản là có tiền cha mẹ nó gải là của ăn của để đấy tiếp theo nữa nhá là đi vào những cái tổ hợp như cung Thiên Di này cung phúc này thì đặc biệt cái tổ hợp này là thường thường nó là sao thiên thủ thì là nhà này nó có công danh đi ra ngoài thì mình dễ nhập công Thiên Di lý ra ngoài mình dễ là gặp những cái môi trường thuận lợi về kinh doanh buôn bán gặp những cái người mà người ta Thiên hướng là về kinh doanh đấy đấy cung phúc thì gia đình gia đình thường thường là sẽ rất là nhiều người làm ăn kinh doanh buôn bán các bụ ngày xưa là dân buôn thế mà nhập về cái thp cung Phu Thê cung thê thì người có sao Thiên Phủ thì khi mà nhập về cung Phu Thê thì vợ người đối đối phối ngẫu á Thường thường thì người ta sẽ có một cái chất gì đó cái chất của sự tư duy đấy người ta có thể làm những nghề về về thương mại đấy người có sao thiên cung Phu Thê có sao Thiên Phủ thì thường thường á Cái tính người ta ôn ôn ôn hòa hơn tính người ta cung cung phu thê thì cái đối đối ngẫu thì nó ôn hòa hơn nó không có quá gắt gỏng đâu đ là sao thiên Phủ đấy nhưng mà cái độ ăn chơ của Thiên Phủ là cái độ mà ghê gớm nhá ví dụ phủ mà đi cùng với Sao điếu khách á là nghiện ngay là nghiện ngay cờ bạc liền ví dụ là phủ mà đi cùng V không kiếp này điếu khách này rất là dễ nghiện rất là nghễ cờ bạc đam mê những thứ phù phiếm xa hoa là người có sao Thiên Phủ đấy

### STP-SRC-008 — Thiên Phủ / Khôi Việt / Quan / Tật

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_phu`, `tho`, `thien_kho_quoc_kho`, `tai_chinh`, `tien_bac`, `kinh_doanh`, `thien_phu`, `xuong_khuc`, `khoi_viet`, `ta_huu`, `menh`, `quan`, `tat`, `no_boc`, `buon_ban`

**Semantic queries:**
- Thiên Phủ / Khôi Việt / Quan / Tật trong Sao Thiên Phủ trong Tử Vi nghĩa là gì?
- Cách luận Thiên Phủ / Khôi Việt / Quan / Tật theo bài Sao Thiên Phủ trong Tử Vi
- Thiên Phủ / Khôi Việt / Quan / Tật nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien phu tho thien kho quoc kho tai chinh tien bac

**Transcript knowledge:**

tiếp theo nữa là về cái tổ hợp về cung tật thì mình chú ý là sao Thiên Phủ chủ về gan bệnh gan này Cái Tuyến gan tuyến tụy Cái Tuyến bài tiết đấy là Sao bên phủ nhá người mà có sao mệnh tật mà có sao trên phủ thì ngày ngày mất á là phong bì là là nhiều phong bì là nhiều sẽ có quan chức về dự TH là người có gia viên phủ nhập về cung Tật Đấy thế mà về cái cung nô thì bạn bè lắm với kẻ kinh doanh buôn bán nhá đó Thế thì như vậy là mình sẽ đi qua được 12 cung rồi sơ sơ như vậy thôi chứ còn để mà Thiên Phủ mà đi vào bộ thì nó vẫn cần cái tổ hợp của tả Hữu Khôi Việt nhất là khôi Việt Khoa Quyền Lộc thì nó rất là cần bởi vì nó ưa những cái bộ như vậy để làm cho Thiên Phủ nó tư duy nó sáng hơn nó sáng hơn nó có học thức nó có trí tuệ để nó tư duy kinh doanh Khôi việc xương khúc nó đều là sự bản năng trí tuệ và người người có Thiên Phủ thì cần những cái trí tuệ như vậy để kinh doanh để buôn bán để làm ăn nó đúng để quyết định nó đúng nó đúng đắn chứ không phải là những cái bộ ám tinh hay là cái bộ hung tinh để nó quyết định những cái bộ sai lầm và hàm hại sức khỏe hay là những người thường thường những sao Thiên Phủ thì mình cũng đánh giá là tuổi thọ người sang phủ khi mà miếu Vượng á thì nó khá là cao nó khá là cao nó không có quá là là là là là yểu yểu mệnh đâu Nó không có quá Là hiểu mệnh đâ trừ là những cái bộ sát tinh nó đi vào thôi nó đánh phá nó làm phá cách đi còn nếu mà đúng cách thì người th phủ thực sự là giàu có đấy thực sự là giàu có nhá
