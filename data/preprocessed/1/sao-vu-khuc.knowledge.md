---
title: "Sao Vũ Khúc trong Tử Vi"
source_file: "sao-vu-khuc.txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
chunk_prefix: "SVK"
tags:
  - "tu_vi"
  - "chinh_tinh"
  - "sao_vu_khuc"
  - "kim"
  - "kinh_doanh"
  - "thuong_mai"
  - "co_doc"
  - "tien_bac"
---

# Sao Vũ Khúc trong Tử Vi

## Agent retrieval intent

- Luận bản chất sao Vũ Khúc: tiền bạc, thương mại, cô độc.
- Tra các bộ sao ưa/kỵ với Vũ Khúc.
- Luận Vũ Khúc nhập Mệnh, Tài, Quan, Phu Thê, Tử Tức, Điền, Phúc, Di.
- Phân biệt các cách Vũ Tướng, Vũ Phủ, Vũ Sát, Vũ Phá, Vũ Tham.

## Summary

Vũ Khúc thuộc Kim, chủ doanh thương, thương mại, buôn bán, tư duy tiền bạc và tính cô đơn/cô độc. Bài giảng nhấn mạnh tính tiết kiệm, thực dụng, chăm chỉ, khả năng kinh doanh, các bộ sao ưa/kỵ và cách luận Vũ Khúc khi nhập các cung.

## Normalized aliases

```json
{
  "Vũ Khúc": [
    "sao Vũ Khúc",
    "Vũ",
    "sao chủ kinh doanh thương mại"
  ],
  "Lưỡng Khúc đồng hành": [
    "Vũ Khúc + Văn Khúc",
    "hai Khúc đồng hành"
  ],
  "Vũ Tướng": [
    "Vũ Khúc Thiên Tướng",
    "cầm quyền"
  ],
  "Vũ Phủ": [
    "Vũ Khúc Thiên Phủ",
    "cầm tiền"
  ],
  "Vũ Sát": [
    "Vũ Khúc Thất Sát",
    "bất mãn"
  ],
  "Vũ Phá": [
    "Vũ Khúc Phá Quân",
    "làm được rồi phá/hao"
  ],
  "Vũ Tham": [
    "Vũ Khúc Tham Lang",
    "thực dụng",
    "tiền vận hậu phú"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### SVK-001 — Bản chất Vũ Khúc: kinh doanh, buôn bán, cô độc

**Source type:** `curated_summary`  
**Tags:** `vu_khuc`, `kinh_doanh`, `buon_ban`, `co_doc`, `kim`

**Semantic queries:**
- Sao Vũ Khúc chủ về gì?
- Vũ Khúc có phải sao kinh doanh không?
- Vũ Khúc vì sao cô độc?

Vũ Khúc thuộc hành Kim, cầm chòm Bắc Đẩu, bản chất lớn nhất là kinh doanh, buôn bán, thương mại và cô đơn/cô độc. Người có Vũ Khúc thường có tư duy rất mạnh về đồng tiền, thích thương mại hóa, thích mua bán, đầu tư, hàng hóa và lợi nhuận. Tính cô độc khiến họ hay tự làm, tự lo, ít dựa dẫm, dễ lủi thủi một mình trong công việc.

### SVK-002 — Hình dáng và khí chất của Vũ Khúc

**Source type:** `curated_summary`  
**Tags:** `vu_khuc`, `hinh_dang`, `vuong_phi`, `kim`

**Semantic queries:**
- Người có Vũ Khúc dáng hình ra sao?
- Vũ Khúc đẹp cách cần hình tướng thế nào?
- Vũ Khúc mặt to tiếng vang nghĩa là gì?

Theo bài giảng, Vũ Khúc đẹp cách thường cần dáng có chất vương phi: tròn đầy, mặt to, tiếng nói vang, dáng đi vững. Khi hợp mệnh Kim/Thổ và được sao nâng đỡ, người này có thể biểu hiện sự giàu sang rõ. Nếu bị khắc mệnh hoặc kém cách, hình dáng có thể gầy, nhỏ, dài người và năng lực kinh doanh lớn bị giảm, thiên về làm nghề hơn là thương mại quy mô.

### SVK-003 — Tính cách tiền bạc: làm nhiều, tiêu ít, tính kỹ

**Source type:** `curated_summary`  
**Tags:** `vu_khuc`, `tiet_kiem`, `thuc_dung`, `tien_bac`

**Semantic queries:**
- Vũ Khúc có keo kiệt không?
- Người Vũ Khúc tiêu tiền thế nào?
- Vũ Khúc trong tình cảm có thực dụng không?

Người Vũ Khúc thường tiếc tiền, tiêu ít, tính toán kỹ, mua gì cũng cân nhắc, tiêu một đồng nhớ một đồng. Họ chăm chỉ, cần cù, không lười, có đầu óc kinh doanh và đầu tư. Trong tình cảm, Vũ Khúc thường kém lãng mạn, đề cao tính thực dụng, yêu đương dễ tính toán rõ ràng và đặt yếu tố ổn định/vật chất khá nặng.

### SVK-004 — Các bộ sao Vũ Khúc ưa

**Source type:** `curated_summary`  
**Tags:** `vu_khuc`, `hoa_loc`, `loc_ton`, `van_khuc`, `thien_ma`, `tam_thai_bat_toa`

**Semantic queries:**
- Vũ Khúc ưa sao nào?
- Vũ Khúc đi với Lộc có tốt không?
- Vũ Khúc Thiên Mã có buôn bán được không?

Vũ Khúc rất ưa các sao Lộc như Hóa Lộc, Lộc Tồn; ưa Văn Khúc tạo cách Lưỡng Khúc đồng hành, giỏi kiếm tiền và tư duy tài chính; ưa Thiên Mã vì thêm vận chuyển, hàng hóa, giao thương, nhập hàng, đầu tư và sự năng động. Tam Thai Bát Tọa cũng tốt vì hành Thổ nâng Kim, tạo vị trí công khanh. Nếu phối Binh Hình Tướng Ấn hoặc bộ quan võ, Vũ Khúc có thể nghiêng về quân đội, biên giới, chấn ải/biên cương.

### SVK-005 — Các bộ sao Vũ Khúc kỵ

**Source type:** `curated_summary`  
**Tags:** `vu_khuc`, `kinh_da`, `khong_kiep`, `sat_tinh`, `sai_lam`

**Semantic queries:**
- Vũ Khúc kỵ sao nào?
- Vũ Khúc gặp Không Kiếp có xấu không?
- Vũ Khúc gặp Kình Đà luận thế nào?

Vũ Khúc kém cách khi gặp Kình Đà, Không Kiếp hoặc sát tinh mạnh. Những bộ này làm hao đi tính chi tiết, tỉnh táo, tính toán của Vũ Khúc, khiến người ta dễ lao vào cách kiếm tiền bất nhân, sai lầm, điên dại hoặc phải trả giá đắt. Khi luận không nên chỉ thấy Vũ Khúc là giàu, phải xem sát tinh và cách cục đi kèm.

### SVK-006 — Các cách Vũ Tướng, Vũ Phủ, Vũ Sát, Vũ Phá, Vũ Tham

**Source type:** `curated_summary`  
**Tags:** `vu_tuong`, `vu_phu`, `vu_sat`, `vu_pha`, `vu_tham`

**Semantic queries:**
- Vũ Tướng nghĩa là gì?
- Vũ Phủ Vũ Sát Vũ Phá Vũ Tham khác nhau ra sao?
- Vũ Tham tiền vận hậu phú nghĩa là gì?

Vũ Khúc Thiên Tướng là cách cầm quyền, tròn giữa quân và quyền. Vũ Khúc Thiên Phủ là cách cầm tiền, giữ kho/tài chính. Vũ Sát thường khiến tính cách bất mãn, khó yên. Vũ Phá là cách thiếu ổn định: làm lên rồi cũng hao, phá, đập đi xây lại. Vũ Tham rất thực dụng: Vũ Khúc chủ tiền và thương mại, Tham Lang chủ hưởng thụ; cách này ăn chơi được, làm ra được, nhưng thường tiền vận hậu phú, ngoài 30 tuổi mới dễ thành công.

### SVK-007 — Vũ Khúc nhập cung

**Source type:** `curated_summary`  
**Tags:** `vu_khuc_nhap_cung`, `menh_tai_quan`, `phu_the`, `tu_tuc`, `dien`, `phuc`

**Semantic queries:**
- Vũ Khúc nhập cung Phu Thê nghĩa là gì?
- Vũ Khúc nhập cung Điền có giàu không?
- Vũ Khúc nhập Tử Tức có ít con không?

Vũ Khúc nhập Mệnh/Tài/Quan đều tăng tư duy kiếm tiền. Nhập Phu Thê thường chậm muộn hôn nhân, nhất là gặp Cô Quả. Nhập Tử Tức làm số con ít hơn. Nhập Nô/Phụ Mẫu thường gặp người làm kinh doanh nhiều tiền. Nhập Thiên Di làm người ra ngoài thực dụng, tìm quan hệ để làm ăn. Nhập Phúc cho dòng họ có người giàu kinh doanh nhưng có thể neo/ít người. Nhập Điền rất tốt cho tiền sản, bất động sản, kinh doanh đất đai; đặc biệt Vũ Khúc Thiên Tướng nhập Điền được giảng là cách giàu đất rất mạnh.

## Normalized source chunks

Các chunk bên dưới giữ lại transcript đã làm sạch nhẹ để tăng recall cho semantic search. Chúng không thay thế phần curated ở trên.

### SVK-SRC-001 — Vũ Khúc / Tử Vi / Tài / kinh doanh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_vu_khuc`, `kim`, `kinh_doanh`, `thuong_mai`, `co_doc`, `tien_bac`, `vu_khuc`, `tu_vi_sao`, `menh`, `tai`, `buon_ban`

**Semantic queries:**
- Vũ Khúc / Tử Vi / Tài / kinh doanh trong Sao Vũ Khúc trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Tử Vi / Tài / kinh doanh theo bài Sao Vũ Khúc trong Tử Vi
- Vũ Khúc / Tử Vi / Tài / kinh doanh nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao vu khuc kim kinh doanh thuong mai co doc

**Transcript knowledge:**

sao Vũ Khúc chủ về doanh thương về thương mại là sao Vũ Khúc đó chính là cái chi vúc mà chúng ta không bao giờ được quên đấy cầm tròm Bắc Đẩu tinh là sao Vũ Khúc thuộc tròm Bắc Đẩu tinh là sao Vũ Khúc như vậy á Sao Vũ Khúc đầu thiên Vũ Hành này mũ Hoành là thuộc kim cái bản chất của Vũ Khúc á nó chính là bản chất này chất chính là kinh doanh V buôn bán buôn bán là sao Vũ Khúc này nó chủ về cô đơn cô đồng cô đơn cô đồng đấy Đây là ba cái đặc tính ba cái bản chất lớn nhất của sao Vũ Khúc Ba cái đặc tính lớn nhất của sao Vũ Khúc nó chính là như vậy cổ nhân thì có mấy câu Vũ Khúc là sao kim hình mà dáng hình nho nhỏ mà tính tình thân Cao Chí Cương chí nghị anh hào mà đồng hai văn võ lược thao toàn Tài mệnh Thổ Phùng thì thai tọa Tam Phương mà Bính Quyền Vạn Lý nghênh ngang giai âm dư trấn Chu băng một thời đây là câu phú của trong cuốn sách Tử Vi Ảo bí đấy cổ nhân để lại thì mình khái quát được mình có thể dựa vào đó để khái quát được thì là sao Vũ Khúc Á đầu thiên là thuộc hành Kim người có sao Vũ Khúc á nếu như mà để đánh giá là người giàu có sang trọng thì đầu thiên về dáng hình phải là cái chất Vương Phi phải là cái chất vương phi Vương Phi tròn đầy tròn đầy được chưa mặt là phải to nói là phải Vang là người có sao Vũ Khúc Người mà có sao Vũ Khúc á thì rất là tiếc tiền đấy rất tiếc tiền rất là chi tiêu rất là eo hẹp là người có sao Vũ Khúc tính toán là kỷ lưỡng kỹ lưỡng là người người có sao Vũ Khúc thế như vậy là người có sao Vũ Khúc thì làm nhiều nhưng mà tiêu ít làm nhiều nhưng tiêu ít tiêu ít và người có sao Vũ Khúc Thì người ta có tư duy về đồng tiền rất là hay và tiêu một đồng thì người ta sẽ nhớ ngay một đồng tiêu hai đồng ngườ ta nhớ ngay hai đồng Chứ người ta không bao giờ có chuyện mà mà mà lệch được trong cái vấn đề tiền bạc đó chính là người có sao Vũ Khúc mà người có sao Vũ Khúc Thì người ta có tư duy về về tiền bạc về kinh doanh về đầu tư rất là hay rất là lớn thế V chủ yếu là chủ là người có sao Vũ người ta thích thương mại này kinh doanh này buôn bạc này nhưng mà đặc biệt người có sao Vũ Khúc Thì người ta cực kỳ cần cù đ cực kỳ chăm chỉ không bao giờ

### SVK-SRC-002 — Vũ Khúc / hạn / kinh doanh / buôn bán

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_vu_khuc`, `kim`, `kinh_doanh`, `thuong_mai`, `co_doc`, `tien_bac`, `vu_khuc`, `buon_ban`, `han`

**Semantic queries:**
- Vũ Khúc / hạn / kinh doanh / buôn bán trong Sao Vũ Khúc trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / hạn / kinh doanh / buôn bán theo bài Sao Vũ Khúc trong Tử Vi
- Vũ Khúc / hạn / kinh doanh / buôn bán nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao vu khuc kim kinh doanh thuong mai co doc

**Transcript knowledge:**

lười nhác là người có sao Vũ Khúc bởi vì sao Bởi vì sao Vũ Khúc nó chính là thuộc hành Kim mà nó tính bản chứng cho cô đơn cô độc cho nên là người sao Vũ Khúc luôn luôn lủi thủi một mình đấy lủ tủi một mình làm ăn một mình thôi đấy không có cái Tư duy ít có cái sự tư duy lớn ít có sự tư duy lớn Thường thường người ta sẽ hạn chế đi người ta chỉ là Phú có Phú nhưng mà chưa chắc là đ gô quý đấy chưa chắc Đạ gô quý đó là chính là người có sao vữ khúc tất nhiên là nếu những cái bộ mà đúng cách mà bộ đẹp thì tất nhiên là vẫn được cái cách mà vừa sang vừa giàu vừa Phú vừa quý thế nhưng đa số người sau Vũ Khúc cái tư duy đầu thiên Phả đặt đồng tiền người ta quá Nặng quá Nặng đấy và kinh doanh buôn bán thương mại Thì đó chính là sao Vũ Khúc Cho nên là đôi khi chạy đuổi theo đồng tiền thì quên mất đi những cái thứ lớn hơn những cái thứ lớn hơn những cái thứ mà khiến cho người ta vươn tầm hơn đấy nhiều người đến hơn đó chính là người có sao Vũ Khúc Như vậy người có sao Vũ Khúc là một con buôn Tính là tính là của con buô đấy tính là tính của con buôn tính là buôn đấy rất thích kinh doanh rất thích buôn bán Nhìn cái gì cũng thích mua mà nhìn cái gì cũng thích bán đó chính là sao Vũ Khúc Thế thì người mặ cái sao Vũ Khúc thì luôn luôn người ta có tư duy về đồng tiền đấy luôn luôn thích kinh doanh thích đầu tư đặc biệt ng sao ú là như vậy nhưng mà cái tính cô đơn cô độc của Vũ Khúc không bao giờ hết cho nên là người mà có sao Vũ Khúc á thì người ta yêu đương trong cái việc tình cảm thì người ta không có lãng mạng cho lắm người ta luôn luôn có tính thực dụng cho nên là những anh có Vũ Khúc Thì người ta luôn luôn cái thực đề cao tính thực dụng rất là cao yêu đương là đôi khi là phải tính lên tính xuống rõ ràng giành mạch đấy

### SVK-SRC-003 — Vũ Khúc / Tam Thai / Bát Tọa / Binh Hình Tướng Ấn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_vu_khuc`, `kim`, `kinh_doanh`, `thuong_mai`, `co_doc`, `tien_bac`, `vu_khuc`, `tam_thai`, `bat_toa`, `menh`, `quan`

**Semantic queries:**
- Vũ Khúc / Tam Thai / Bát Tọa / Binh Hình Tướng Ấn trong Sao Vũ Khúc trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Tam Thai / Bát Tọa / Binh Hình Tướng Ấn theo bài Sao Vũ Khúc trong Tử Vi
- Vũ Khúc / Tam Thai / Bát Tọa / Binh Hình Tướng Ấn nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao vu khuc kim kinh doanh thuong mai co doc

**Transcript knowledge:**

người của sao Vũ Khúc Người ta cực kỳ là tích tiền đấy có thể nói là chi tiêu một cách gọi là là chắt móp đấy chắt ngót cho bản thân mình rất là lớn cho nên là người có sau phng khúc thì mua cái gì cũng phải nghĩ mua cái gì cũng phải phải đ phải phải đắn đo đó chứ không bao giờ quyết định một cái quyết định Vội vàng một quyết định sai lầm được đấy làm cái gì cũng rất là kỹ lưỡng là người mà có sao Vũ Khúc sao Vũ Khúc á thì nếu mà đi cùng với cái tổ hợp của binh hình tướng ấn hay là những cái bộ về Quan võ thì người có sao Vũ Khúc thì thường thường sẽ là quân đội mà quân đội biên giới quân đội biên giới Chấn ải biên thùy biên cương ấy đấy là cái tổ hậu của sao Vũ Khúc đấy người có sao Vũ Khúc mà đi cùng với tổ hậu của Tam Thai Bát Tọa á thì là cái người có vị trí Công Khanh người có vị trí Công Khanh bởi vì Tam Thai Bát Tọa nó là hành Thổ là nó nó phù trì cho cái sao Vũ Khúc Thành Kim Thế cho nên là người mà có có thai tọa nó tựa cho cái vị trí rất là hay nế là người có sao Vũ húc thì ưa cực kỳ ưa những cái người mà Mệnh kim Mệnh kim này mệnh Thổ này đấy Ghét nhức là mình Vũ Khúc Thì không có hợp với lại mệnh mộc không hợp với mệnh Mộc với mệnh hỏa bao giờ á Đấy nó là kém như vậy là những người mà mà khắc lại bản bệnh á người Vũ Khúc thì thường là dài nhoảng ra đấy người gầy đấy người nhỏ cho nên là người những cái Sao Vũ Khúc Thì về như vậy là người ta không có thiên hướng kinh doanh lớn được thì người ta chỉ làm làm nghề được thôi nhưng mà người một có sao Vũ người ta phải tròn chịa đầy đạn mặt là phải to đấy dáng nói dáng đi

### SVK-SRC-004 — Vũ Khúc / Thiên Mã / Lộc Tồn / Hóa Lộc

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_vu_khuc`, `kim`, `kinh_doanh`, `thuong_mai`, `co_doc`, `tien_bac`, `vu_khuc`, `van_khuc`, `loc_ton`, `hoa_loc`, `thien_ma`, `khong_kiep`, `kinh_da`, `buon_ban`, `van_han`

**Semantic queries:**
- Vũ Khúc / Thiên Mã / Lộc Tồn / Hóa Lộc trong Sao Vũ Khúc trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thiên Mã / Lộc Tồn / Hóa Lộc theo bài Sao Vũ Khúc trong Tử Vi
- Vũ Khúc / Thiên Mã / Lộc Tồn / Hóa Lộc nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao vu khuc kim kinh doanh thuong mai co doc

**Transcript knowledge:**

là phải cẩn thận là phải vững vàng thì người sao Vũ Như vậy cực kỳ dàu sao vú quý vũ Cúc á thì ưa ưa nhất là những cái bộ sao Lộc ví dụ sao hóa Lộc này Lộc ưa cực kỳ nhá đến sao là Lộc tồn đến sao Văn Khúc Nếu như mà Vũ Khúc mà đi cùng với Văn khúc á thì người ta sẽ có cái cách là lưỡng khúc và đồng hành người kiếm tiền và kin doanh rất giỏi đấy có tư duy về về về về tiền bạc rất tốt đấy tư duy về Đàm bạc rất tốt người có Vũ Khúc sao Vũ Khúc á thì ưa những cái bộ như sao thiên mã sao thiên mã bởi vì sao thiên mã nó chủ vì ngi xe nó chủ về ngợi xe chứ người mà có sao Vũ Khúc á mà đi cùng với sao thiên mãng người ta phải con buô được con buôn được vận chuyển hàng hóa được đấy là rất là tuyệt vời là người có sao phũ khúc tư duy về các cái nhập hàng đầu tư được là người C sao Vũ Khúc mà đi cùng với bộ sao thiên mã người rất là năng động người rất là năng động thế mà Vũ Khúc á thì kém cách khi mà đi với tổ hợp của của Kình Đà thì mình đánh giá là không cao đi tổ hợp của Kình Đà đi tiếp cái tổ hợp của Không kiếp nữa nó làm hao hụp đi cái tính cái tính hay của sao Vũ Khúc cái tính buôn bán một cách chi tiết của sao Vũ Khúc nó làm cho người khúc điên dồ hơn điên dại hơn người Vũ Khúc mà tổ hợp của Ngộ Không kiếp kình Tà thì người ta lao đầu vào những cái bất nhân ấy buôn những cái bất nhân những cái con đường sai lầm để kiếm tiền cho nên là cái giá người ta nhập lại phải là khá là đắt khá là đắt đó là người mà có sao vũ khúc đó là như vậy Vũ Khúc á thì đi cùng với những cái tổ hợp như Vũ Tướng đấy Vũ sát thì Vũ Tướng thì tròn vẹn giữa

### SVK-SRC-005 — Vũ Khúc / Thiên Phủ / Thiên Tướng / kinh doanh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_vu_khuc`, `kim`, `kinh_doanh`, `thuong_mai`, `co_doc`, `tien_bac`, `vu_khuc`, `thien_phu`, `thien_tuong`, `buon_ban`

**Semantic queries:**
- Vũ Khúc / Thiên Phủ / Thiên Tướng / kinh doanh trong Sao Vũ Khúc trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thiên Phủ / Thiên Tướng / kinh doanh theo bài Sao Vũ Khúc trong Tử Vi
- Vũ Khúc / Thiên Phủ / Thiên Tướng / kinh doanh nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao vu khuc kim kinh doanh thuong mai co doc

**Transcript knowledge:**

quân và quyền là người có sao Vũ Khúc thiên tướng Vũ Khúc mà Thiên Phủ á là người cầm cầm tiền Vũ Khúc thiên Thiên Tướng thì người là cầm quyền thế mà sao Vũ sát á người mà có sao Vũ sát thì cuộc đời người ta thường là bất mãn người người ta thường là bất mãn không có hay tính cách người ta không có hay được chứ người mà có sao Vũ Khúc đơn thủ Á tại hai cung thìn tuất á thì rất tuyệt vời bởi vì là Vũ Khúc miếu Vượng thì vẫn là đẹp nhất đấy bởi vì là cái tư duy của người ta là cái tư duy tròn chịu tư duy người ta là cái tư duy chuyên về kinh doanh buôn bán là cái thế miếu vợ ái cung th Tuất đấy rất là tư duy rất là hay thế mà người có sao Vũ Khúc phá quân thì làm được thì cũng phá mất mà làm lên thì cũng hao hụt đi một cách vũ phá là cái cách mà mà không hay cái cách mà thiếu cái sự ổn định Thiếu cái sự ổn định người có sao Vũ than để đầy đề cao cái tính thực dụng đề cao cái tính thực dụng là sao Vũ Khúc tham Lang Bởi vì người mà có sao Vũ Khúc tham Lang á thì Vũ Khúc nó chủ về về doanh thương về muôn mạ thương mại nó không có ăn chơi được Nó không có chi tiêu mạnh được nhưng mà tham lam nó chủ về hưởng thụ cho nên là người Vũ tham nó thực dụng lắm Nó chơi được ăn được và nó cũng làm ra được Nhưng mà Vũ tham thì tiền vần hậu phú cho nên là phải ngoài 30 tuổi thì mới thành công ngoài 30 tuổi thì mới thành công được nhá đó là cái tổ hợp về sau Vũ Khúc đây tiếp theo nữa là mình sẽ đến Vũ Khúc của 12 cung cụ thể đấy thì để các bạn để để để để tham khảo thêm để tham khảo thêm cái này thì tham khảo thêm thôi còn nếu mà sau này chúng

### SVK-SRC-006 — Vũ Khúc / Phu Thê / Tử Tức / Tài

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_vu_khuc`, `kim`, `kinh_doanh`, `thuong_mai`, `co_doc`, `tien_bac`, `vu_khuc`, `menh`, `tai`, `quan`, `phu_the`, `tu_tuc`, `phu_mau`, `thien_di`, `no_boc`, `huynh_de`

**Semantic queries:**
- Vũ Khúc / Phu Thê / Tử Tức / Tài trong Sao Vũ Khúc trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Phu Thê / Tử Tức / Tài theo bài Sao Vũ Khúc trong Tử Vi
- Vũ Khúc / Phu Thê / Tử Tức / Tài nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao vu khuc kim kinh doanh thuong mai co doc

**Transcript knowledge:**

ta học sâu hơn nữa thì chúng ta sẽ có góc nhìn hay hơn rất là nhiều chứ không thể là luận giải một một cung mà chỉ có một con sao là được nhưng mà đây là cái tính chất cơ bản của nó cái tính chất mà thể hiện nó nó lớn rõ nhất đấy nó lớn rõ nhất TH Thế thì khi mà nhập về tổ hợp Mạnh Tài quan á thì cũng đều người đều bũ khúc thì đều có tư duy về kiếm tiền cả thế tiếp theo là mạnh về sao khu thê nhá Cung Vũ Khúc mà sao khu thê khu thê này khu thê này thì là thường thường Lấy lấy chồng lấy vợ rất là muộn nhất là đi cùng với tổ hợp của sao cô quả nữa thì gần như là phải ngoài 30 35 40 với lấy vợ bởi vì Vũ Khúc á Nó chủ về cô đơn cô độp mà cho nên là lấy vợ rất là muộn và nó không ưa nhập về cung Phu Thê đâu cũng như l là cung Tử Tức đấy Hay huynh đệ đâu bởi vì nó làm cho cái vấn đề này nó ít cái số lượng ít đi tứ là người C sao Vũ Khúc Vũ Khúc mà nhập về cung tử chỉ có được hai ba đứa thôi là nhiều lắm rồi đấy nhiều lắm rồi thế tiếp theo nữa là nhập về cái tổ về cung nô Bộc này Ngô Bộc này Phụ Mẫu này thì cái thế này là cái thế của người làm kinh doanh làm kinh doanh rất là nhiều tiền đấy rất là giàu có đấy nhập về cung Thiên Di thì mình mình đi ra ngoài đó Khi mà nhập Vũ Khúc nhập về cung Thiên Di thì cung mệnh là sao phá tham ào sao tham Lang thế như vậy là khi mà nhập về cung Thiên Di là người có sao tham l người ta thực dụng người người ta đi ra người ta tìm mối quan hệ người ta có thể làm luôn được người ta có thể bắt tay vào để người ta làm kinh doanh được đó là cái tổ hợp Vũ Khúc nhập C Thiên Di đấy Vũ Khúc mà nhập về cung

### SVK-SRC-007 — Vũ Khúc / Thái Âm / Thiên Tướng / Điền

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_vu_khuc`, `kim`, `kinh_doanh`, `thuong_mai`, `co_doc`, `tien_bac`, `vu_khuc`, `thai_am`, `thien_tuong`, `menh`, `phuc`, `dien`, `bat_dong_san`

**Semantic queries:**
- Vũ Khúc / Thái Âm / Thiên Tướng / Điền trong Sao Vũ Khúc trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thái Âm / Thiên Tướng / Điền theo bài Sao Vũ Khúc trong Tử Vi
- Vũ Khúc / Thái Âm / Thiên Tướng / Điền nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao vu khuc kim kinh doanh thuong mai co doc

**Transcript knowledge:**

phúc á đấy thì rõ ràng là họ hàng lắm nh kẻ giàu có về kinh doanh thế nhưng mà khi mà nhập về cung Phúc này này anh em trong nhà là ít ít đấy Cái số lượng ít dòng họ này nó Neo người tiếp theo nữ khi mà nhập về cung Điền thì giàu có vô Vô Địch Thiên Hạ đó là cái tổ hợp mà nhập về điền Vũ Khúc á mà nhập về điền thì người ta có tư duy về về kinh doanh về đất đai đấy người có lộc về về về bất động sản là người có sao Vũ Khúc nhập về cung Điền đẹp nhất á Khi mà Vũ Khúc Thiên Tướng nhập về điền ở cái tổ hợp về cung Dần và mệnh có Thái Âm ở Hợi thì là đấy chính là cái cách này giàu có thịnh vượng muôn phần làm về kinh doanh bất động sản V nh đất thì gọi là thẳng gánh cò bay chó chạy mỏi chân mà không hết là cái tổ tổ hợp mà Vũ Khúc nhập về điền
