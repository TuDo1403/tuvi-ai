---
title: "Sao Tử Vi trong Tử Vi"
source_file: "sao-tu-vi.txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
chunk_prefix: "STV"
tags:
  - "tu_vi"
  - "chinh_tinh"
  - "sao_tu_vi"
  - "de_tinh"
  - "de_toa"
  - "tho"
  - "lanh_dao"
  - "cuu_giai"
---

# Sao Tử Vi trong Tử Vi

## Agent retrieval intent

- Luận bản chất Tử Vi: Đế tinh, lãnh đạo, cứu giải.
- Tra sao ưa/kỵ của Tử Vi và cách Quân Thần Khánh Hội.
- Phân biệt các thế đứng Tử Vi: đơn thủ, Tử Phủ, Tử Tham, Tử Tướng, Tử Sát, Tử Phá.
- Luận Tử Vi nhập 12 cung.

## Summary

Tử Vi thuộc Thổ, cầm cả Nam Bắc Đẩu, là Đế tinh/Đế tọa, tượng vua, quyền hành, sự tôn quý và cứu giải. Bài giảng nêu hình dáng, tính cách, sao ưa/kỵ, điểm yếu tình cảm, các thế đứng Tử Vi đơn thủ, Tử Phủ, Tử Tham, Tử Tướng, Tử Sát, Tử Phá và cách luận Tử Vi nhập 12 cung.

## Normalized aliases

```json
{
  "Tử Vi": [
    "sao Tử Vi",
    "Đế tinh",
    "Đế tọa",
    "vua"
  ],
  "Quân Thần Khánh Hội": [
    "Tử Vi gặp Tả Hữu, Quang Quý, Ấn Cáo, Khôi Việt, Xương Khúc"
  ],
  "Cực hướng Ly Minh": [
    "Tử Vi cư Ngọ",
    "Tử Vi đơn thủ cung Ngọ"
  ],
  "Tử Phủ": [
    "Tử Vi Thiên Phủ"
  ],
  "Tử Tham": [
    "Tử Vi Tham Lang"
  ],
  "Tử Tướng": [
    "Tử Vi Thiên Tướng"
  ],
  "Tử Sát": [
    "Tử Vi Thất Sát"
  ],
  "Tử Phá": [
    "Tử Vi Phá Quân"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### STV-001 — Bản chất Tử Vi: Đế tinh, Đế tọa

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `de_tinh`, `de_toa`, `lanh_dao`, `cuu_giai`

**Semantic queries:**
- Sao Tử Vi chủ về gì?
- Tử Vi là Đế tinh Đế tọa nghĩa là gì?
- Tử Vi đứng đâu tốt đó có đúng không?

Tử Vi thuộc hành Thổ, cầm cả Nam Bắc Đẩu, là Đế tinh/Đế tọa, tượng vua, người đứng đầu, quyền hành và sự tôn quý. Bài giảng nhấn mạnh Tử Vi đứng đâu tốt đó, đứng đâu cứu giải đó vì tượng cao nhất/quý nhất. Nhưng mức độ thành công vẫn phụ thuộc phụ tinh và cách cục đi kèm.

### STV-002 — Hình dáng và tính cách người Tử Vi

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `hinh_dang`, `be_tren`, `khoang_cach`, `quan_ly`

**Semantic queries:**
- Người có sao Tử Vi dáng hình ra sao?
- Tính cách Tử Vi thế nào?
- Tử Vi có thích làm lãnh đạo không?

Người Tử Vi thường được mô tả là lùn/tròn trịa, đầy đặn, mặt vuông, trán rộng, phúc hậu. Tính cách có thế bề trên, tạo khoảng cách với người lạ, ít chủ động sấn sổ, không thảo mai. Họ có thiên hướng làm chủ, quản lý, doanh nghiệp, quan chức, lãnh đạo và thường có số mệnh an nhàn/may mắn hơn mặt bằng chung nếu không phá cách.

### STV-003 — Tử Vi cần Quân Thần Khánh Hội

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `quan_than_khanh_hoi`, `ta_huu`, `quang_quy`, `an_cao`, `khoi_viet`, `xuong_khuc`

**Semantic queries:**
- Tử Vi ưa những sao nào?
- Quân Thần Khánh Hội là gì?
- Tử Vi cần Tả Hữu Khôi Việt không?

Tử Vi như vua nên cần Tả Phù, Hữu Bật như văn võ triều thần; cần Ân Quang, Thiên Quý; cần Quốc Ấn, Phong Cáo, Tướng Quân; cần Thiên Khôi, Thiên Việt, Văn Xương, Văn Khúc. Khi đủ bộ tạo Quân Thần Khánh Hội, người học rộng, tài cao, có thể làm quan cao hoặc cai quản tổ chức lớn. Tử Vi rất ưa vòng Thái Tuế, sau đó là Âm Long Trực, rồi mới đến Đào Không Sát tùy cách.

### STV-004 — Tử Vi kỵ Không Kiếp, Kình Đà, Triệt

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `khong_kiep`, `kinh_da`, `triet`, `de_ngo_hung_do`

**Semantic queries:**
- Tử Vi kỵ sao nào?
- Tử Vi gặp Triệt có xấu không?
- Đế ngộ hung đồ là gì?

Tử Vi sợ Không Kiếp, Kình Đà và đặc biệt Triệt Lộ. Triệt làm vua mất đầu, dễ mất quyền, ngã ngựa, tù tội hoặc công danh đứt đoạn. Không Kiếp như bọn cướp đi cùng vua, tạo cách Đế ngộ hung đồ, làm mất chính nghĩa và phá cách. Cần xem cát tinh cứu giải và toàn cục trước khi kết luận.

### STV-005 — Điểm yếu tình cảm của Tử Vi

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `tinh_cam`, `bi_lua`, `chieu_tinh_nhan`

**Semantic queries:**
- Tử Vi có điểm yếu gì trong tình cảm?
- Người Tử Vi có dễ bị tình nhân lừa không?
- Tử Vi có ăn chơi không?

Tử Vi ít ăn chơi, ít rượu chè/cờ bạc/gái gú theo kiểu phóng túng nếu không bị sát tinh biến đổi. Điểm yếu lại nằm ở tình cảm: dễ chiều người tình, bị tình cảm làm mờ lý trí, có thể bị người tình lừa, cắm sừng hoặc đánh mất quyền hành vì quá yêu chiều. Cần phối các sao đào hoa/sát tinh để luận cụ thể.

### STV-006 — Tử Vi đơn thủ Tý Ngọ

**Source type:** `curated_summary`  
**Tags:** `tu_vi_don_thu`, `ty_ngo`, `cuc_huong_ly_minh`, `am_duong`

**Semantic queries:**
- Tử Vi đơn thủ ở Tý Ngọ khác nhau thế nào?
- Cực hướng Ly Minh cách là gì?
- Tử Vi cư Ngọ có đẹp không?

Tử Vi đơn thủ ở Ngọ là cách Cực hướng Ly Minh, vị trí đẹp bậc nhất vì vua đứng trên đỉnh nhìn thiên hạ, âm dương miếu vượng hỗ trợ thời thế. Tử Vi cư Tý là bình địa, âm dương tối hơn, đời vất vả hơn và kém thời thế hơn Ngọ, dù vẫn có thể tốt nếu phụ tinh đẹp.

### STV-007 — Tử Phủ Dần Thân

**Source type:** `curated_summary`  
**Tags:** `tu_phu`, `thien_phu`, `dan_than`, `tien_quyen`

**Semantic queries:**
- Tử Vi Thiên Phủ đồng cung có tốt không?
- Tử Phủ ở Dần hay Thân đẹp hơn?
- Tử Phủ tượng tiền quyền ra sao?

Tử Vi đồng cung Thiên Phủ tại Dần/Thân là cách đẹp: Tử Vi tượng quyền, Thiên Phủ tượng kho tiền, tiền và quyền đi cùng nhau. Tử Phủ ở Thân được bài giảng đánh giá trọn hơn Dần vì âm dương miếu vượng hơn, nhưng cả hai đều đẹp nếu đủ phụ tinh.

### STV-008 — Tử Tham, Tử Tướng, Tử Sát, Tử Phá

**Source type:** `curated_summary`  
**Tags:** `tu_tham`, `tu_tuong`, `tu_sat`, `tu_pha`, `the_dung`

**Semantic queries:**
- Tử Tham Tử Tướng Tử Sát Tử Phá khác nhau thế nào?
- Tử Vi Thất Sát có quyết đoán không?
- Tử Vi Phá Quân quân tử tại dã nghĩa là gì?

Tử Tham Mão/Dậu kém cách vì vua đi với Tham Lang ăn chơi, tình cảm điên cuồng, đồng bóng, mê cúng bái. Tử Tướng Thìn/Tuất khó hiển công danh vì cả nể, thiếu quyết đoán, âm dương đồng tranh. Tử Sát Tị/Hợi rất quyết đoán, vua có tướng cầm kiếm, công danh tốt nhưng lý nhiều tình ít. Tử Phá Sửu/Mùi là quân tử tại dã: môi trường tốt thì quân tử, bất lợi có thể dùng mưu, phá cũ thay mới để vươn lên; tác giả không đánh giá cao về tính cách.

### STV-009 — Tử Vi nhập 12 cung

**Source type:** `curated_summary`  
**Tags:** `tu_vi_nhap_cung`, `quan`, `tai`, `dien`, `tat`, `di`, `no`, `phu_the`

**Semantic queries:**
- Tử Vi nhập cung Quan nghĩa là gì?
- Tử Vi nhập Tài Điền Tật Di ra sao?
- Tử Vi nhập Phu Thê có muộn không?

Tử Vi nhập Quan biểu thị tư tưởng làm sếp/lãnh đạo. Nhập Tài giữ tiền tốt. Nhập Điền giữ đất tốt, bàn thờ/tín ngưỡng tại gia lớn. Nhập Huynh/Tử có cách công khanh cho anh em/con cái nhưng cần xem cung Phụ Mẫu để xét khả năng anh em khác dòng. Nhập Tật cứu giải, tăng thọ. Nhập Thiên Di ra ngoài gặp quý nhân. Nhập Nô có bạn bè công khanh. Nhập Phu Thê phối ngẫu đảm đang, lo gia đình, thường lấy hơi muộn.

## Normalized source chunks

Các chunk bên dưới giữ lại transcript đã làm sạch nhẹ để tăng recall cho semantic search. Chúng không thay thế phần curated ở trên.

### STV-SRC-001 — Tử Vi / hạn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `tu_vi_sao`, `han`, `van_han`

**Semantic queries:**
- Tử Vi / hạn trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / hạn theo bài Sao Tử Vi trong Tử Vi
- Tử Vi / hạn nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

rồi à Đến vế bài này thì là mình sẽ bắt đầu đi vào chính tinh của sao Tử Vi của Khoa Tử Vi thì chính ính đầu thiên thì tôi muốn giới thiệu với các bạn đó chính là về sao Tử Vi đấy Sao Tử Vi thì đơn giản là khi mà chúng ta an trong khoa tử vi có gồm có 1149 vụ tinh ấy thì chúng ta sẽ an sao Tử Vi đầu thiên chúng ta sẽ an sao Tử Vi đầu thiên thì sao tử cách An thì các bạn có thể đọc sách nhá rất đơn giản thôi Đấy mình không có dạy đây bởi vì là nó làm cho các bạn mệt mỏi thêm đại chúng ta có thể lên compu nhập các cái thông tin gi ná sinh là chúng ta thể lấy được lá số bây giờ chúng ta sẽ tôi sẽ nói về sao Tử Vi đúng không Hôm nay bài học đầu thiên sẽ là sao tử vi sao tử vi OK cổ nhân á Có câu rằng là Xem Tử Vi thì tường hình tính cách ngẫm Vì sao mà thủ bệnh làm đầu Tử Vi thì tầm thước ra nâu mà con người Chính trực chẳng bầu ăn sai như vậy á người có sao Tử Vi á thì cổ nhân đánh giá rất cao đó Bởi vì Tử Vi thể hiện là đế tinh đế tòa như vậy Đầu thiên là sao Tử Vi này ngũ hành là thuộc thổ Vũ Hành này là thuộc thổ này đấy sao tủ Vi Vũ Hành thộc thổ được chưa cầm tròm Nam Bắc Đẩu tinh là sao tử vi trong 14 chính tinh á thì người ta luôn luôn chia thành hai tròm là tròm Nam Đẩu và tròm Bắc Đẩu thì cái cái Tại sao chúng ta phải nhớ về Nam Đẩu hay Bắc Đẩu thì sau này tôi s tôi sẽ nói nhé trong cách luận vận hạn thì tôi sẽ nói là tại sao chúng ta phải lưu ý về vấn đề đó nhưng mà riêng về sao Tử Vi á nó cầm tròm cả hai tròm Nam Bắc Đẩu tinh luôn cầm tròm cả hai tròm Nam Bắc Đẩu tinh luôn và sao Tử Vi thể hiện là sao đế tinh đế tòa đế tinh này đế tòa thế như vậy

### STV-SRC-002 — Tử Vi / Phúc / cứu giải

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `tu_vi_sao`, `menh`, `phuc`

**Semantic queries:**
- Tử Vi / Phúc / cứu giải trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / Phúc / cứu giải theo bài Sao Tử Vi trong Tử Vi
- Tử Vi / Phúc / cứu giải nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

v là người có cái sao Tử Vi á thể hiện như một ngôi vua như một ngôi vua như một cái chị vì như một cái người đứng cao nhất có quyền hành nhất và đứng đâu thì tốt đó mình nhắc lại nhá Sao Tử Vi đứng đâu tốt đó đứng đâu cứu giải đó đứng đâu là đẹp chỗ đó Bởi vì sao th Tử Vi thể hiện cho cho cái gì đó cao nhất cho cái gì đó quý giá nhất cho cái gì đó tinh túy nhất đó là sao Tử Vi được chưa ạ thì tiếp theo thì là người á mà có sao Tử Vi như vậy bây giờ là mình sẽ đến chi tiết để luận 12 cung số đầu thiên là bắt bắt đầu từ mệnh đi thì người có sao Tử Vi á thì đầu thiên là người tròn này mệnh này người có sao Tử Vi thì đầu thiên là người là lùn đấy tròn trịa lùn tròn trịa không quá cao đâu đàn ông có sao Tử Vi tầm 1,6 thôi tầm 1,6 thôi là đã đã đã là ok rồi có khi còn thấp nữa nhá người có sao Tử Vi thì người ta Lùn người ta tròn chịa người ta đầy đạn đầy đặ này đầy đạn người mà có sao Tử Vi á mặt là phải vuông mặt là phải vuông mặt vuông đấy Chán là Dậu chán Dậu và cái sự tròn chịu của người ta mang đến cái sự phúc hậu đấy tiếp theo nữa là khi mà người có sao Tử Vi á thì luôn luôn có mang đế một cái gì đó cái trạng thái của cái thế bề trên mệnh mà có sao Tử Vi thì luôn luôn mang cái trạng thái của người bề trên bởi vì sao Bởi vì Khoa trong sao Tử Vi đó là cái thể hiện cho cái sự tôn quý tôn quyền là sao Tử Vi sao Tử Vi thể hiện cho cái cấp bậc cho cái sự thống trị là sao Tử Vi như vậy là người có sao Tử Vi luôn luôn thể hiện rằng mình luôn luôn là thế bề trên như vậy người có sao Tử Vi luôn luôn tạo khoảng cách với người lạ luôn

### STV-SRC-003 — Tử Vi / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `tu_vi_sao`, `menh`, `quan`

**Semantic queries:**
- Tử Vi / Quan trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / Quan theo bài Sao Tử Vi trong Tử Vi
- Tử Vi / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

luôn tạo khoảng cách với người lạ không bao giờ gần ai không bao giờ chủ động gần ai không bao giờ Thảo Mai cái sao Tử Vi đó là cái sự đặc biệt thân thân cần thì có thể là giúp đỡ rất là nhiều nhưng mà khi mà người lạ thì người ta không bao giờ bắt chuyện rất ít khi bắt chuyện rất ít khi mà làm quen trước đó là luôn luôn tạo ra người đối phương với mình một cái khoảng cách nhất định đấy không bao giờ sấn sổ với ai đó chính là sao Tử Vi sao Tử Vi đặc biệt á người có sao Tử Vi thì có thiên hướng làm chủ có thiên hướng quản lý có thiên hướng về làm doanh nghiệp đó là người có sao Tử Vi người có sao tư vi Á có thể làm quan chức được Có thể làm lãnh đạo được đấy và đặc biệt có thể làm nên vua cái vị tr các cái vị trí Công Khanh ở trong nhà nước đấy có thể là lãnh đạo C tới chính phủ hay là chủ tịch nước hay là tổng bí thư thì đó là cái ngôi sao tử vi hay là chủ tịch ủy Chủ tịch thành phố hay là tổng bí thư các thứ thì nó nó là con sao Tử Vi này Thế các bạn phải hiểu rằng á là người có sao Tử Vi thì thường thường á cái số mệnh người ta đã an nhàn với người khác rồi đã may mắn hơn người khác rồi đó là người có sao Tử Vi nhưng tất nhiên á là không phải ai cũng thành công không phải ai cũng cũng tốt khi mà sao Tử Vií đóng vào đâu bởi vì á Khi mà mức độ thành công á phải có chính phụ tinh đi kèm nữa thì đặc biệt người có sao Tử Vi á khi mà cái vị trí mà người ta thành công công khai nhất á thì đầu thiên chúng ta cần cần những cái bộ sao sau đây đầu thiên là cần tả tả phù này tả phù này hữu bật này đấy Sao Tử Vi tựng như là vua là đế tinh

### STV-SRC-004 — Tử Vi / Văn Xương / Văn Khúc / Thiên Khôi

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `tu_vi_sao`, `van_xuong`, `van_khuc`, `xuong_khuc`, `thien_khoi`, `thien_viet`, `khoi_viet`, `khong_kiep`, `kinh_duong`, `da_la`, `kinh_da`, `ta_huu`, `quang_quy`, `an_quang`

**Semantic queries:**
- Tử Vi / Văn Xương / Văn Khúc / Thiên Khôi trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / Văn Xương / Văn Khúc / Thiên Khôi theo bài Sao Tử Vi trong Tử Vi
- Tử Vi / Văn Xương / Văn Khúc / Thiên Khôi nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

đế tòa Tả Hữu á Nó giống như thể là quan văn con võ Vậy trước khi mà sao Tử Vi mà có cái bộ tả phù Hữu Bật đi vào á thì nó [ __ ] trợ cho sao Tử Vi được lên một cái chức vụ cao đấy mình có quân có quyền để mình sai chiến có người khác giúp đỡ cho mình đó là chính là sao Tử Vi mà ngộ được cái tổ hợp của Tả Hữu tiếp theo á thì đầu thiên cần tiếp theo là cần Quang Quý Ân Quang và thiên quý tiếp theo á là cần ấn này cần Quốc ấn cần cốp Ấn này cần Phong cáo này và cần sao tướng quân này bởi vì sao ạ vu mà phải có dấu ấn này phải có bằng sắc đấy thì tiếp theo nữa là sao tướng quân để có người già lệnh đúng không ạ để thể hiện cái uy quyền của mình đó là sao tướng quân tiếp theo nữa là chúng ta cần những cái bộ sao như khôi Việt này Xương Khúc này Thiên Khôi Thiên Việt này Văn Xương Văn khúc này này và cái cách đó tạo thành cái cách người ta gọi là quân thần Khánh Hội cách quân thần Khánh Hội cách đúng không ạ Người mà có quân thần Khánh Hội cách á thì là người học rộng tài cao hiểu biết nhiều là người có cách này người có quan thành khánh hội cách á thì sẽ làm quan gần như là nhất phẩm triều đình hay là nếu mà chủ doanh nghiệp cũng là cai Quảng cả nghìn con người cả trăm con người đấy là cái tổ hợp này sao tử vi á thì đặc biệt đặc biệt sợ nhất là cái tổ hợp của Không kiếp này Không kiếp này sợ cái tổ hợp của Kình Đà này kình Dương và Đà La đấy tiếp theo nữa là sợ đặc biệt sợ là sao triệt lộ không vong sợ triệt bởi vì vua mà mà gặp triệt á như thể là vua mất đầu thế như vậy lúc này mình sẽ không không nắm quyền hành cao nữa chứ người

### STV-SRC-005 — Tử Vi / Không Kiếp / Vòng Thái Tuế / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `tu_vi_sao`, `khong_kiep`, `thai_tue`, `bach_ho`, `quan_phu`, `quan`

**Semantic queries:**
- Tử Vi / Không Kiếp / Vòng Thái Tuế / Quan trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / Không Kiếp / Vòng Thái Tuế / Quan theo bài Sao Tử Vi trong Tử Vi
- Tử Vi / Không Kiếp / Vòng Thái Tuế / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

mà có Tử Vi mà triệt lộ á thì thường giống như quan chức á là là một thời gian nó ngã ngựa ngã ngựa lên cao quá kiểu ngã ngựa hay là đi tù á thì đấy là cái tổ hợp của tử vi gặp triệt Tử Vi mà Không Kiếp á thì Không Kiếp nó giống như cái đàn cái tướng bọn cướp á mà mình lại là sao tử vi mình thể hiện cho cho chính nghĩa mà mà mình mà đi cùng với bọn Không Kiếp thì rõ ràng là là kém rồi là kém rồi Như vậy là mình sẽ là đế ngộ Hung đồ đây là cái cách này thứ người tổ hợp của sao tử vi ẩm bệnh á người ta ưa nhất là cái vòng gì ạ ưa nhất là cái vòng Thái Tuế vòng Thái Tuế cực kỳ ưa vòng Thái Tuế vòng Thái Tuế là gồm ba sao này thai Tuế này Bạch Hổ này và Quan Phù đấy vòng Thái Tuế ưa vô cùng là vòng Thái Tuế vòng thứ hai mình đánh giá theo bản thân mình thôi Thì mình đánh giá thích nhất là vòng ông Long trực vòng thứ ba là vòng đào không sát và vòng thứ tư là vòng Tam vi Hiếu dành cho những người mà có sao Tử Vi người mà có sao Tử Vi á thì người ta thích những cái gì đó mà nhẹ nhàng thôi cho nên là cái độ ăn chơi của cái sao Tử Vi gần như là không có người có sao Tử Vi ít cái sự ăn chơi ít cái sự mà mà mà lòe đẹt lắm người qu sao Tử Vi luôn luôn có một cái gì đó độ độ rén không dám chơi chứ ông nào mà rủ sao Tử Vi đi chơi mà chơi kiểu chơi gái gú hay là chơi kiểu hát hò các thứ này ông Tử Vi không thích đâu Chứ là người có sao Tử Vi nhưng mà đặc biệt người ta lại rất là bị tình người có sao Tử Vi thì ngu vì tình cảm chứ là người mà có sao Tử Vi thường thường á thì người ta không có trong tình cảm người ta không có rõ ràng đôi khi không có rõ ràng này đôi khi là bị gái lừa đôi khi là bị người tình lừa đôi khi là bị cắm sừng nữa đó là cái cái tổ bách người cái sao Tử Vi đó C nhậ là cái điểm yếu của sao Tử Vi đó chính cái mặt tình cảm cho nên là các bạn phải hiểu rằng là rất nhiều nhà vua rất nhiều vị vua vị Chúa đã chết dưới lưng đàn bà đã chết dưới bụng đàn bà đấy

### STV-SRC-006 — Thiên Lương / Tử Vi / Không Kiếp / Kình Đà

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `thien_luong`, `tu_vi_sao`, `khong_kiep`, `kinh_da`

**Semantic queries:**
- Thiên Lương / Tử Vi / Không Kiếp / Kình Đà trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Thiên Lương / Tử Vi / Không Kiếp / Kình Đà theo bài Sao Tử Vi trong Tử Vi
- Thiên Lương / Tử Vi / Không Kiếp / Kình Đà nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

đã chết vì người đàn bà bởi vì sao Bởi vì người ta quá yêu quá yêu chiều về tình cảm quá chiều chuộng về người tình của mình cho nên là người ta sẽ bị đánh mất các cái quân quyền đi đó chính là người có sao Tử Vi đó là chính là cái điểm yếu như vậy chứ còn để nói là người ta ăn chơi phá sản hay là rượu chè cờ bạc thì gần như là Tử Vi nó nó ít nó ít nó ít đó có độ ché nhất định nhá trừ trường hợp là khi mà Không Kiếp này hay là Kình Đà đi vào thì nó biến đổi cái sao Tử Vi đi thì rất là nhiều đấy thì bây giờ tiếp theo nữa là mình sẽ học về thế đứng của sao Tử Vi thế đứng của sao Tử Vi kèm theo cái các cái chính tinh các cái các cái chính tinh nhá thì đứng l đầu thiên nhá thì là phải là Tử Vi đơn thủ đơn thủ đơm thủ Thì tạ hai cung là Tí Ngọ sau tủ vi á mà cư tại cung Ngọ á thì người ta được cái cách là cực hướng Ly Minh cách tại Tại sao lại như vậy bởi vì cái cung Ngọ là cung ly ly á là quả như vậy á Khi mà cung Ngọ là cái cung cao nhất giờ Ngọ cũng là cái giờ mà mặt trời lên cao nhất thế thì như vậy là khi mà sao Tử Vi đóng tại cung Ngọ á đó là cái vị trí cái thế đứng của nó đứng trên đỉnh mà nhìn xuống thiên hạ đó là cái cách mà sao Tử Vi cư Ngọ sao t t sao tử vi cư Ngọ là cái cách là cực hướng Ly Minh cách ở đây á thì sao Tử Vi miếu Vượng là cách đẹp nhất trong khoa Tử Vi đến đây khi mà Tử Vi mà cư về Ngọ á thì như vậy được cái bộ âm dương nó níu mượng tháy âm nó cư tại Cung Mã cung cung Hợi được cái cách là nguyệt lãng Thiên Môn Thái Dương Thiên Lương cư tại cái cung Mão âm dương nó Vượng sáng tựa như là thời thế sao Tử Vi đúng tại cung ngọn được nằm trong cái tổ hợp của tử hù Vũ Tướng là cách đẹp trọn vẹn nhất trong khoa Tử Vi đây là cái cách sao Tử Vi cư về Ngọ Còn khi mà sao Tử Vi cư về cung Tý tí thuộc hành thủy thế như vậy

### STV-SRC-007 — Thiên Phủ / Lộc Tồn / Tử Vi / Văn Khúc

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `thien_phu`, `tu_vi_sao`, `van_khuc`, `khoi_viet`, `loc_ton`, `quang_quy`, `menh`, `quan`, `phuc`

**Semantic queries:**
- Thiên Phủ / Lộc Tồn / Tử Vi / Văn Khúc trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Thiên Phủ / Lộc Tồn / Tử Vi / Văn Khúc theo bài Sao Tử Vi trong Tử Vi
- Thiên Phủ / Lộc Tồn / Tử Vi / Văn Khúc nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

là tí thuộc hành thủy như vậy sao Tử Vi đến đây là Bình địa Bình địa bởi vì sao vị trí của sao Tử Vi trong ph Tử Vi không có vị trí hãm chỉ có đắc này miếu vượng và bình thì đến về sao Tử Vi cư về cung Trí thì là Bình địa thế thì đến đây thì bộ âm dương nó sẽ tối lại thì như vậy là con người vất vả hơn ít thờ tế hơn tất nhiên là vẫn đẹp khi các cái bộ phụ tinh nó đi kèm nó theo để nó theo sát để nó phù Trì nhưng mà về không thể so sánh với cung Ngọ được bởi vì sao tổ vi cung Ngọ rất đẹp Nếu mà khi mà những người tử vi cứ Ngọ thì thường thường người ta sẽ làm nê thủ quống ra người ta làm lãnh đạo rất là to Nếu mà những cái bộ sao tả phù Hữu bật đấy Văn xông Văn Khúc khôi Việt Quang Quý ấn cáo nhất là đồng cung với khi mà những cái người đẻ mà về cái tổ căn kỷ này ví dụ là giá Ất này Bính Đinh này căn Đinh này căn kỷ này khi mà sao Tử Vi Mệnh mà có sao Tử Vi cư Ngọ t Đinh tan kỷ mà có sao Lộc tồn đi vào cái cung Ngọ nữa đồng cung V sao Lộc tồn nữa thì tuyệt vời là đỉnh đỉnh cao tuyệt vời là đỉnh cao người ta sẽ làmm những cái chức vị rất là là lớn đấy cài quản hàng nghìn con người được Hoặc là nếu mà Phúc bóng mà đủ thì có thể lên làm Thủ tương chính phủ hay là bộ trưởng các cái bộ Vụ trưởng các thứ cả cài quản cả tỉnh được đó là cái cái cách này được chưa tiếp theo nữa thì mình đánh giá tiếp theo nữa là đẹp thứ hai của sa Tử Vi đó là Tử Vi đồng cung với Thiên Phủ đồng cung với Thiên Phủ đồng cung với sau Thiên Phủ này tạ hai cung là dần thân đấy cung dần Thân Tử Vi mà đồng cung với sao Thiên Phủ á thì đây là cái cách mà cũng là

### STV-SRC-008 — Thái Âm / Thiên Phủ / Tử Vi / Phúc

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `thai_am`, `thien_phu`, `tu_vi_sao`, `phuc`

**Semantic queries:**
- Thái Âm / Thiên Phủ / Tử Vi / Phúc trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Thái Âm / Thiên Phủ / Tử Vi / Phúc theo bài Sao Tử Vi trong Tử Vi
- Thái Âm / Thiên Phủ / Tử Vi / Phúc nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

đẹp có thể là sánh gần như là ngang với sao Tử Vi đơn thủ bởi vì sao Bởi vì Tử Vi là sao đế tinh đế tòa Thiên Phủ tựa là thiên kho quốc khố cầm tròm Nam đổ tinh chính là sao thiên phổ còn cầm tròm nam bắc đổ tinh đó chính là sao Tử Vi khi hai cái hai cái ngôi sao này đóng với nhau Tử Vi tựa là quyền còn Thiên Phủ tựa là thiên kho quốc khố như vậy là Tiền và quyền đi cùng cùng một lúc song hành với nhau người mà có sao Tử Vi Thiên Phủ đồng Cung á thì trung thân Phúc Hậu đó cả đời là sung sướng cả đời là viên mãn đấy cả đời là viên mãn đấy với công công thành danh Toại đ là cái thế của sao Tử Vi nhưng mình để phân tích tại đây dần thân thì cái nào đẹp hơn khi mà tử phủ đóng tại Dần á hai đây đều là đếu miếu Vượng cả Thế nhưng mà khi mà Thiên Phủ đóng tử vi Thiên Phủ đóng tại cung Dần á thì âm dương nó là thảm khi này thái dương nó sẽ ở cung Hợi và Thái âm nó sẽ ở cung bão nó làc hãm được chưa Thì như vậy không được cái thế miếu ngượng của âm dương Còn khi mà đóng tại cung Thân á thì 14 chính phụ tinh 14 chính tinh ở trong cái vòng sao đều tắc tắc Bắc miếu Vượng hết Không có bộ saang nào hãm thì khi mà ở cung thân thì Thái Dương lúc này nó miếu Vượng tại cung Tỵ thái âm thì miếu Vượng tại cung dầu thế như vậy là bộ âm dương nó sẽ miếu Vượng nó tựa là thời thế đấy cho nên là nó sẽ đẹp trọn vẹn hơn so với ở cung dần Nhưng mà nếu mà như là ở hai cung này mà đủ cái bộ cách á thì đều đẹp là trọn vẹn như nhau tiếp theo nữa là khi tiếp theo nữa là đồng cung với đồng cung này với tham Lang tham Lang thì đóng tại hai cung là Mão rậu hai cung Mão rậu thì cái thể hiện cái cách mà tử tham này Tử Vi ấ là là sao hành Thổ mà tham Lang nó là hành thủy cái thế đứng này là nó nó kém cách sao Tử Vi bởi vì tham Tử Vi nó tựa là là quân quyền còn tham năng l là ăn chơi rượu trẻ cho nên là người tử tham Phả tính như xng pha nhớt đấy

### STV-SRC-009 — Thái Âm / Thiên Tướng / Tử Vi

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `thai_am`, `thien_tuong`, `tu_vi_sao`

**Semantic queries:**
- Thái Âm / Thiên Tướng / Tử Vi trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Thái Âm / Thiên Tướng / Tử Vi theo bài Sao Tử Vi trong Tử Vi
- Thái Âm / Thiên Tướng / Tử Vi nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

tính hơi đồng bóng tính này thích thì được thích lại không Đó là cái sao tử tham người mà có sao tử tham người mà có sao Tử Vi tham Lang thì thường thường ắ thì người ta không có quyết đoán đâu trong cái việc tình cảm thì rất là là là là là điên dồ điên cuồng là người có sao Tử Vi tham Lang đấy người có chí là sao Tử Vi lă thang thì ăn được Chơi được hưởng thụ được là sao Tử Vi thăm Lang đấy rủ đi đâu cũng ăn rủ đi đâu cũng chơi đấy thưng thưởng thức cái gì Hay là thử bất kỳ cái gì được là người có sao Tử Vi tham Lang người có sao Tử Vi tham Lang thì đam mê cúng bái là rất là mê tín người người đồng bóng lắm là sao Tử Vi tham lang này trong việc tình cảm rất rất là mệt mỏi về sao Tử Vi tham Lang tiếp theo là đến cái tổ hợp của sao đồng cung với sao Thiên Tướng sao Thiên Tướng thì hai tại hai cái tổ hợp của cung thì và cung Tuất có lẽ là chúng ta luôn nghe một cái câu mà các thầy hay nói là những người mà bất Hiển công danh Vì rằng nhật nguyệt mà đồng tranh xỉu mùi thế như vậy là cái cách Tử Vi thiên tướng đó chính là cái cách mà âm dương nó đầu cung thì khi như này thì người có sao tử cái Thiên Tướng thì thường thường công danh nó cũng khó lớn bởi vì do cái lá c cách lá số này thì âm dương đồng cung tại hai cung xỉu mù Đấy đấy là thái âm lái Dương đồng cung đấy thế thì sao người mà có sao Tử Vi Thiên Tướng á thường thường đ nó bị một cái này như này này nó không thể lên cao được bởi vì sao Bởi vì là nó luôn luôn có cái độ mà người ta nhấp nhả người ta không có khuyết đoán Ví dụ như thể là ông Tử Vi thì ông thuê một thằng sếp Nếu mà Tử Vi đên thủ thuê bằng m thuê và thằng nhân viên mà thằng nhân viên nó không làm là việc thì lập tức đuổi ngay đuổi ngay để thê người mới ngay nhưng mà riêng người thao tuổi vi Thiên Tướng thì cả để đấy

### STV-SRC-010 — Vũ Khúc / Thiên Phủ / Thiên Tướng / Tử Vi

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `vu_khuc`, `thien_phu`, `thien_tuong`, `tu_vi_sao`, `tuong_quan`, `han`

**Semantic queries:**
- Vũ Khúc / Thiên Phủ / Thiên Tướng / Tử Vi trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thiên Phủ / Thiên Tướng / Tử Vi theo bài Sao Tử Vi trong Tử Vi
- Vũ Khúc / Thiên Phủ / Thiên Tướng / Tử Vi nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

luôn luôn ngại ngùng luôn luôn có một cái gì đó không có quyết đoán được đấy cứ nó không làm được việc thì thôi từ từ sẽ dạy dật dạy dật Nhưng mà kể cả có dạy mãi ra nữa nó cũng không làm được việc và nó lại còn phá đi ngu dốt cộng với cần cù thành phá hoạ thế như vậy là việc lại hỏng việc lại hỏng như vậy bản thân mình lại bị hao tổn cho nên là chính là cái Thế là sao Tử Vi th tướng nó nó bị như vậy nó bị như vậy và nó khó lên cao được và mình phải xét vị trí đứng nữa là sao Tử Vi thu hành Thổ và sao thiên tướng lại Thù hành thủy nên là hai cái con này nó phá nhau Hai con này nó phá nhau lúc này Liêm Trinh nó sẽ đơn thủ hai cung dần thân đấy cái tổ hợp của tổ hợp của Vũ Khúc Thiên Phủ ở hai cung tí ng Đây là cái cách chừ phủ Vũ Tướng nhưng mà cách này là cách không đẹp đấy tiếp theo một cái thế cách nữa là sao tổ vi đi cùng với sao thất sát cách này với là khủng khiếp đây này sao tất sát thế thì sao Sát Hai Tử Vi đồng cung sa sát ở hai cung mà tị và cung Ngọ các bạn hiểu rằng á Khi mà Tử Vi nó chính là vị quân vị quyền đấy chứ chính là nhà vua mà thất sát nó chính là vị tướng vị tướng quân đấy Tướng Quân Thế thì khi mà vua mà có tướng mà đ đi cầm quyền để sai khiến nó đi làm những cái việc nó đánh trận chẳng hạn thì rất là tuyệt vời Cái sao tử thất sát nó tựa thanh kiếm như Gươm báo mà người có sao tử đi thất sát thì cực kỳ quyết đoán cực kỳ giỏi đấy có thể làm vu một vùng được có thể làm vua một tỉnh được và có thể làm cai quản một cái khu vực rất là lượng lớn được đó chính là cái tổ hợp của Tử Vi thất sát hai cung Tí Ngọ à hai cung Tị cung tị và cung Hợi Sorry biết nhầm ở đây hai cung tị và cung Hợi nhầm đó là cái chỗ hợp của Tử Vi thất sát người có Tử Vi thá sát thì người ta quyết đoán lắm người ta làm cái gì cũng muốn nhanh Thế nhưng mà cái điểm yếu của thằng t vi sát là quá quyết đoán cho nên là làm người á Ở cái lý thì nhiều hơn cái lý thì nhiều Còn cái tình thì ít tình thì thì ít đấy

### STV-SRC-011 — Tử Vi / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `tu_vi_sao`, `quan`

**Semantic queries:**
- Tử Vi / Quan trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / Quan theo bài Sao Tử Vi trong Tử Vi
- Tử Vi / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

cho nên là đôi khi nó hơi cứng nhắc Cho nên là cái thể hiện này cũng là cái cách mà cũng không hay trong cái vấn đề về giao tế giao tiếp được chưa Đây là Tử Vi giá sát nhưng mà về công danh sự nghiệp thì rất là hay Rất là quyết đoán về công việc người ta rất là rõ ràng dành mạnh tiếp theo nữa là cái thế đứng của sao Tử Vi và ngộ cái sao phá quân phá quân ở hai cung sỉu mồi Đây là cái thế của người quân tử tại tại dã quân tử tại dã nghĩa là gì ạ Tức nghĩa là ở môi trường tốt thì người này sẽ là quân tử Còn khi gặp một cái gì đó bất lợi người ta thì người ta sẵn sàng làm tiểu nhân ngay đấy là cá cái cách này người G sao tử l phá quân thì luôn luôn có một cái gì đó mà người ta muốn đập bỏ đi cái cũ để thay bằng cái mới luôn luôn muốn cái tìm cách để để điên đảo để thay để thay thế đi tứ là người Tử Vi phá quân trong nh mối quan hệ bạn bè Như vậy người ta luôn luôn tìm cách để người ta vươn lên người ta chơi với nhiều người tốt hơn thế nhưng mà để giống kiểu là đôi khi á nếu mà chơi bình thường thì không sao nhưng mà đến một cái lợi ích nào đó thì người ta sẵn sàng sẵn sàng để đạt bỏ người dưới để người ta ngoi lên người ta đạt đế cái lợi ích của mình đó là cái tổ hợp của sao Tử Vi và phá quân hai cung xỉu ngồi đây là cái cách mà không Hay mình đánh giá đây là cách không Hay tất nhiên là độ về độ thành công thì người ta dùng cái mưu mẹo dùng cái khả năng người ta ứng biến thì người ta vẫn leo cao được thôi nhưng mà để nói về cái cái tính cách thì mình không đánh giá cao đấy đây là tất cả những cái thế đứng của sao tổ vi các bạn phải

### STV-SRC-012 — Tử Vi / Điền / Tài / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `tu_vi_sao`, `tai`, `quan`, `dien`, `huynh_de`

**Semantic queries:**
- Tử Vi / Điền / Tài / Quan trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / Điền / Tài / Quan theo bài Sao Tử Vi trong Tử Vi
- Tử Vi / Điền / Tài / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

nắm được khi luận giải một cái lá số gặp bất kỳ một cái cục nào thì mình đều có thể nắm được sao từ khi tại cái tổ hợp nào tại cái cung nào tại cái vị chí nào đi cùng những cái bộ sao nào thì thành công đi cùng bộ sao nào thất bại mình nắm vững thế đứng của sao Tử Vi như này 12 cung trong 12 bạn đồ ô trong lá số thì chúng ta sẽ nắm được rất là rõ nắm được rất là rõ về thế đứng và sao tử vi thì tiếp theo nữa thì chúng ta sẽ nói về chúng ta sẽ nói về sao Tử Vi khi mà ở tại 12 bản cung chi tiết như thế nào thì đây chủ chỉ là tiếp theo nữa thì 12 cung khi sao tử VII đóng nhá Thì lần mình chỉ là khái khái quát chung thôi còn để là sâu được á thì các bạn phải học rất là nhiều nữa thì chúng ta có thể sâu được Còn đây là khái quát chung khi mà Tử Vi đóng tặng 12 cung tiếp theo là sao Tử Vi đóng tại 12 cung đầu thiên là cung bệnh chúng ta nói rồi tiếp theo Đến Cung Quan Lộ cung Quan Lộ thì nó thể hiện ra là người ta có th cung quan thì thể hiện là cái tư tưởng làm sếp lãnh đạo tại cung Tài á thì kiếm của tiền là tốt thế mà Tại Cung tài thì người ta giữ được đồng tiền giữ tiền là là là là là của đỉnh đấy bởi vì sao tử vi th hành Thổ Thổ tính tích của sao Thổ chính là sự bao dung là Dung dưỡng là thu nạp như vậy là người có sao Tử Vi cứ tại Cung tài ta giữ tiề rất là tốt cũng như vậy Tại cung Điền tại cung Điền thì người ta cũng giữ đất đai rất là tốt cung Điền Điền sản nhá Thế nhưng mà tại cung Điền thì người ta sẽ là thờ bật tại g đấy Bàn thờ ta rất là to đó là cái đặc điểm của Tử Vi cư điền tiếp theo là tử vi mà cư V hai cung mà Huynh

### STV-SRC-013 — Tử Vi / Phu Thê / Tử Tức / Tật

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_tu_vi`, `de_tinh`, `de_toa`, `tho`, `lanh_dao`, `cuu_giai`, `tu_vi_sao`, `menh`, `phu_the`, `tu_tuc`, `phu_mau`, `thien_di`, `tat`, `no_boc`, `huynh_de`, `van_han`

**Semantic queries:**
- Tử Vi / Phu Thê / Tử Tức / Tật trong Sao Tử Vi trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / Phu Thê / Tử Tức / Tật theo bài Sao Tử Vi trong Tử Vi
- Tử Vi / Phu Thê / Tử Tức / Tật nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao tu vi de tinh de toa tho lanh dao

**Transcript knowledge:**

Đệ này h và cung tử này thì đây là cái vị trí Công Khanh cho cái tổ hợp này Công Khanh đấy có công danh công hành danh Toại ở đây Thế nhưng mà khi mà sao Tử Vi đi hệ hai cung mà cung huynh đệ và cung Tểu tức á Xem cái vị thế đứng của cái tổ hợp về cái cung Phụ Mẫu xem là người ta cung Phụ Mẫu bố mẹ người ta có đào hai hay không thì nếu mà Tử Vi mà đóng tại hay cung Tử Tức hay là Huynh Đệ thì rất dễ có anh em hác giàu đây là cái điều lưu ý Đây là cái kinh nghiệm thế mà tiếp theo nữa là khi mà đóng tại cung tật cung tật thì cứu giải cứu giải rất mạnh bởi vì sao hạ suy vận Nhược chẳng lành mà có sao tử đóng bên mình giải hung thế như vậy là người có sao Tử Vi nhập vào mệnh nhập vào tật thì đương nhiên là cái tuổi thọ người ta khá là tốt khá là tốt khó mà chết hiểu được bởi vì sao Tử Vi tựa cho là đế tinh đế tòa tựa cho cái gì đó mà người ta có sự cứu giải rất là lớn đấy là nhập về cung tận là cái sự cứu giải thế mà nhập về cung Thiên Di đi ra ngoài gặp nhiều cái người quý nhân phụ trợ quý nhân phụ trợ người ta giúp đỡ cho mình giúp đỡ cho mình nhập về cung nô Bộc thì bạn bè lắm với kẻ Công Khanh lắm với kẻ Công Khanh đấy thế nh nhập cung Phu Thê thì người vợ người ta đảm đang tháo vát đấy người ta lo nghĩ cho gia đình được đấy là cái tổ hợp này Tử Vi nhập về cung tổ hợp về cu Phu Thê Thế mà Tử Vi thuộc cành chổ khi mà nhập về T hợp về cu Phu Thê thì thường thường đó là lấy vợ nó hơi muộn một tí hơi muộn một tí nó không quá sớm được đâu đấy rất là là là cái bản chất của khi mà Tử Vi nhập về 12 cung buổi hôm nay chúng ta kết thúc tại đây thôi
