---
title: "Sao Đào Hoa và Hồng Loan trong Tử Vi"
source_file: "sao-dao-hoa-va-hong-loan(1).txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
batch_id: "tu_vi_batch_4"
chunk_prefix: "DHH"
tags:
  - "tu_vi"
  - "phu_tinh"
  - "dao_hoa"
  - "hong_loan"
  - "duyen_tinh"
  - "tham_my"
  - "nghe_thuat"
---

# Sao Đào Hoa và Hồng Loan trong Tử Vi

## Agent retrieval intent

- Phân biệt Đào Hoa và Hồng Loan trong luận duyên tình, thẩm mỹ, đào hoa.
- Tra cách an nhanh Hồng Loan, Đào Hoa theo năm sinh/tam hợp.
- Luận Đào Hồng nhập Mệnh, cung tình duyên, nghề thẩm mỹ/nghệ thuật/truyền thông.
- Nhận diện khi Đào Hồng bị sát tinh, không vong, hình/kỵ làm hỏng duyên.

## Summary

Đào Hoa và Hồng Loan là bộ sao chủ duyên, sắc, tình, thẩm mỹ và năng khiếu nghệ thuật. Đào Hoa thiên về duyên ngầm, tự nhiên, nhẹ; Hồng Loan thiên về vẻ lộ, quần áo, trang điểm, sự điệu đà và sức hút nổi bật. Bài giảng nhấn mạnh phải xét vị trí Đào Hồng trên toàn lá số, nhất là có bị Không Kiếp, Kình Đà, Linh Hỏa, Tuần/Triệt, Hóa Kỵ hay Thiên Hình xâm phạm không.

## Normalized aliases

```json
{
  "Đào Hoa": [
    "sao Đào Hoa",
    "Đào",
    "duyên ngầm",
    "duyên tình",
    "tình duyên"
  ],
  "Hồng Loan": [
    "sao Hồng Loan",
    "Hồng",
    "Hồng Loan tinh",
    "trang điểm",
    "quần áo",
    "người đẹp vì lụa"
  ],
  "Đào Hồng": [
    "Đào Hoa Hồng Loan",
    "bộ Đào Hồng",
    "Đào Hồng Thiên Hỷ"
  ],
  "Đào Hồng xấu cách": [
    "Đào Hồng gặp Không Kiếp",
    "Đào Hồng gặp Kình Đà",
    "Đào Hồng gặp Linh Hỏa",
    "Đào Hồng gặp Tuần Triệt"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### DHH-001 — Cách an nhanh Hồng Loan và Đào Hoa

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `an_sao`, `tam_hop`, `tu_chinh`, `tu_mo`

**Semantic queries:**

- Cách an sao Hồng Loan như thế nào?
- Cách an Đào Hoa nhanh theo tam hợp là gì?
- Đào Hoa an ở tứ chính hay tứ mộ?

Hồng Loan được giảng theo cách khởi tại cung Mão rồi đếm ngược theo năm sinh. Đào Hoa được an dựa trên tam hợp tuổi; bài giảng nhắc cách nhìn Hoa Cái ở tứ mộ và từ đó xác định Đào Hoa qua thế nhị hợp/lục hại. Cần nhớ Đào Hoa thường nằm ở bốn cung Tý, Ngọ, Mão, Dậu, tức nhóm tứ chính/tứ bại/tứ tuyệt; còn Hoa Cái nằm ở bốn cung tứ mộ.

### DHH-002 — Phân biệt Đào Hoa và Hồng Loan

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `duyen_ngam`, `lo_dien`, `phan_biet`

**Semantic queries:**

- Đào Hoa khác Hồng Loan ở điểm nào?
- Đào Hoa là duyên ngầm còn Hồng Loan là gì?
- Hồng Loan có phải vẻ đẹp trang điểm quần áo không?

Đào Hoa trong bài được mô tả như cái duyên ngầm: nhẹ, tự nhiên, không cần quá phô trương nhưng vẫn khiến người khác bị hút. Hồng Loan lại là vẻ nổi, lộ ra ngoài: điệu đà, quần áo, trang điểm, phụ kiện, sự chăm sóc bản thân. Vì vậy Đào Hoa là sức hút tự thân, còn Hồng Loan giống “người đẹp vì lụa”; nếu xấu cách thì Hồng Loan dễ thành lả lướt, nhả nhớt hoặc kém sang.

### DHH-003 — Đào Hồng là duyên tình và cửa sắc dục

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `sac_duc`, `ai_tinh`, `dao_hong`, `nhan_sinh`

**Semantic queries:**

- Đào Hồng chủ về tình duyên như thế nào?
- Đào Hoa Hồng Loan có phải chỉ xấu vì sắc dục không?
- Đào Hồng liên quan duy trì nòi giống ra sao?

Bài giảng đặt Đào Hồng trong nghĩa rộng của chữ duyên: duyên tình, duyên người với người, sức hút nam nữ và sự duy trì nòi giống. Tình yêu và sắc dục không bị xem là tuyệt đối xấu; nó là một phần tự nhiên của đời sống. Vấn đề là cân bằng, không để tham tình, tham sắc, tham dục kéo lá số về hướng phá cách hoặc làm hỏng đạo sống.

### DHH-004 — Đào Hồng nhập Mệnh: năng khiếu thẩm mỹ và nghệ thuật

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `menh`, `nang_khieu`, `thiet_ke`

**Semantic queries:**

- Đào Hồng nhập Mệnh có năng khiếu gì?
- Đào Hoa Hồng Loan hợp nghề thiết kế không?
- Đào Hồng có liên quan nghệ thuật thẩm mỹ không?

Khi Đào Hồng nhập Mệnh, bài giảng nhấn mạnh năng khiếu trời cho về thẩm mỹ, hội họa, thiết kế, khéo tay, vẽ đẹp, hát múa, tâm hồn nghệ sĩ và cảm quan nghệ thuật. Đây là bộ sao rất đáng dùng trong hướng nghiệp, nhất là với trẻ nhỏ, vì nó cho biết đứa trẻ có thể hợp các lĩnh vực cần mắt thẩm mỹ và cảm xúc nghệ thuật.

### DHH-005 — Nghề nghiệp hợp Đào Hồng

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `huong_nghiep`, `marketing`, `truyen_thong`, `photoshop`, `kien_truc`, `cong_nghe_thong_tin`

**Semantic queries:**

- Người có Đào Hồng hợp nghề gì?
- Đào Hồng có hợp marketing truyền thông không?
- Đào Hồng có hợp Photoshop thiết kế kiến trúc không?

Các hướng nghề được gợi từ Đào Hồng gồm công nghệ thông tin thiên về giao diện/hình ảnh, Photoshop, thiết kế, đa phương tiện, quay phim, chụp ảnh, truyền thông, marketing, kỹ sư thiết kế, kiến trúc sư và các ngành có yếu tố mỹ thuật. Cốt lõi là dùng năng khiếu nhìn đẹp, cảm đẹp, tạo đẹp và thu hút người khác.

### DHH-006 — Đào Hồng và các chính tinh đa tình

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `tham_lang`, `liem_trinh`, `thien_dong`, `ai_tinh`

**Semantic queries:**

- Hồng Loan đi với Tham Lang Liêm Trinh Thiên Đồng thì sao?
- Đào Hoa đi với chính tinh đa tình luận thế nào?
- Đào Hồng làm tăng ái tình như thế nào?

Bài giảng nêu các chính tinh như Tham Lang, Liêm Trinh, Thiên Đồng khi đi cùng Hồng Loan hoặc Đào Hoa sẽ làm khí ái tình nổi rõ hơn. Với Hồng Loan, vẻ đẹp, trang phục, thẩm mỹ và ham muốn được yêu dễ lộ mạnh. Với Đào Hoa, người này thường có duyên ngầm, nhiều người theo, nhiều kẻ thích, đôi khi chính họ cũng không hiểu vì sao mình có sức hút.

### DHH-007 — Vị trí Đào Hồng quyết định chất lượng duyên tình

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `vi_tri`, `sat_tinh`, `khong_vong`, `tuan_triet`

**Semantic queries:**

- Xem vị trí Đào Hoa Hồng Loan để luận tình duyên thế nào?
- Đào Hồng đẹp cách là gì?
- Đào Hồng bị Không Kiếp Kình Đà Linh Hỏa thì sao?

Khi xét tình duyên, bài giảng khuyên nhìn tổng quát vị trí Đào Hoa và Hồng Loan trên toàn lá số trước. Đào Hồng đẹp khi không bị Tuần/Triệt, Thiên Hình, Hóa Kỵ, Không Kiếp, Kình Đà, Linh Hỏa hoặc các sát tinh nặng xâm phạm. Nếu Đào Hồng bị triệt hạ, tình duyên thường dễ trục trặc, duyên đến rồi tan, hoặc sắc tình trở thành nguồn gây phiền phức.

### DHH-008 — Nguyên tắc dùng Đào Hồng trong hướng nghiệp và giáo dục

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `huong_nghiep`, `giao_duc`, `tre_em`, `nang_khieu`, `ung_dung`

**Semantic queries:**

- Học tử vi để hướng nghiệp bằng Đào Hồng thế nào?
- Đào Hồng có nên dùng để định hướng con trẻ không?
- Đào Hồng là năng khiếu trời ban nghĩa là gì?

Bài giảng nhấn mạnh học Tử Vi không chỉ để phán số mà còn để hướng nghiệp và tạo giá trị xã hội. Với Đào Hồng, nên nhìn như năng khiếu trời ban về thẩm mỹ, duyên dáng và nghệ thuật. Khi thấy trẻ có Đào Hồng tốt cách, nên khuyến khích tiếp xúc với thiết kế, mỹ thuật, biểu diễn, truyền thông hoặc các môi trường sáng tạo thay vì chỉ nhìn nó như sao tình ái.

### DHH-009 — Cảnh báo luận Đào Hồng không được tuyệt đối hóa

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `nguyen_tac_luan`, `khong_tuyet_doi`, `can_bang`, `dao_hong`

**Semantic queries:**

- Có nên phán tuyệt đối người Đào Hồng lẳng lơ không?
- Luận Đào Hồng cần tránh sai lầm gì?
- Đào Hồng tốt hay xấu phụ thuộc gì?

Đào Hồng không tự động đồng nghĩa lẳng lơ hay hỏng duyên. Phải xét chính tinh, phụ tinh, sát tinh, cát tinh, cung an, tam hợp, xung chiếu và vận hạn. Đào Hồng đẹp cách cho duyên, năng khiếu, thẩm mỹ và quan hệ tốt; Đào Hồng bị sát tinh/không vong/hình kỵ đánh mới dễ biến thành long đong, sắc dục quá đà hoặc duyên tình sớm nở tối tàn.

## Normalized transcript chunks

### DHH-SRC-001 — Đào Hoa / Hồng Loan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `dao_hong`

**Semantic queries:**

- Đào Hoa / Hồng Loan trong Sao Đào Hoa và Hồng Loan trong Tử Vi nghĩa là gì?
- Cách luận Đào Hoa / Hồng Loan theo bài Sao Đào Hoa và Hồng Loan trong Tử Vi
- Đào Hoa / Hồng Loan nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh dao hoa hong loan duyen tinh tham my

**Transcript knowledge:**

Hello xin chào mọi người thì hôm nay chúng ta sẽ tiếp tục một bài học nữa đến với cái bộ sao tiếp theo là bộ sao đào hồng đảo hoa và hồng hồng loa s về cách an sao giữa hai sao đào hoa và Hồng Loan thì Hồng Loan khởi lại cung Mão khởi lại cung Mão đếm đếm là phải đếm ngược theo năm sinh đếm ngược theo năm sinh à Ví dụ như bàn tay đây cái l số như thế này thì cách này là cách mà An Nhanh cái lá số này Cung Mã là cung nằm ở đây ạ đúng không nào thì ví dụ những người để mà đẻ xỉu thì ví dụ đây là không này tý này khởi đây là cung Tý này tuổi Tý thì hầ ngại A ở đây luôn Tí xỉu này dần mão Kim tỉ Ngọ môi thân rộng tất Hợi đ thế như vậy là những người mà người ta sinh vào năm năm Sửu đi đúng không Sửu thì nằm nay đây chứ cứ đến Thuận bắt đầu khởi Ra cung Mão Đây đây là cái bạn này mình thì đến tại Khởi Mão đây là tí ví dụ những người tuổi Dần à Tí xỉu dần mão à củi Mão là Hồng Loan ă tại đây An Hồng Loan Khởi tại C Mão Khởi tại C Mão đây à Ví dụ như thể là tiếp theo nữa là An Đào Hoa an đào hoa thì các bạn ví dụ là những người mà Hợi Mão Mùi đúng không Hợi Mão Mùi an đào hoa thì ai tă hợp Hợi m Mùi đấy thì các bạn nhìn thấy cung Mùi này nhìn thấy C mùi không ạ Đây cung mùi đây à Mình nhìn thấy cung mùi đây đúng không thế như vậy là C mùi đây thì mình ăn ngay là sau hoa cá như vậy là Nhị Hợp sang đây này lục hại hoặc Nhị hợp thì sẽ là ă đào hoa hồng đào hoa luôn ă đào hoa Ví dụ như thể là Hợi Mão Mùi này thân tí Thìn thân tí Thìn thì cung Thìn là An hoa cá Nhị Hợp sang đây này thì An Đào học ở đây Nhị hợp vào Lục hại Nếu mà ở hai cái cung này nếu ở cung mùi và khung Sửu đấy Hợi mẫu mùi và thân tị rộng Sửu thì l lục hại Còn nếu mà thân tí thì đấy thân tí thì của gần quả phất thì để là Nhị hầu saang hoặc sao hoa cái thì luôn ă ở tứ mộu tứ mộu là bốn cung thổ còn đào hồng thì luôn ă ở Ý Ngọ Mão rậu là tứ tứ bả à các Tứ mại hoặc là Tứ chính hoặc còn nói cái khác nữa là tứ tuyệt đấy thì đào học là an tại bốn cù nó thì mình sơ qua một chút về ă đào hoa h Loan để sau này các bạn có cái cách gì khác hơn đó là cách ăn nhanh chứ còn mình không không có dạy cách ăn trong sách ăn trong sách thì rất là lâu và người ta cũng nói rất là khó hiểu đấy còn một vài trường hợp một vài bụng sao ví dụ ăn chính tinh hay Ann các thứ thì bắt buộc phải theo công thứ D sách nhưng mà nó nó rất là

### DHH-SRC-002 — Đào Hoa / Hồng Loan / Mệnh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `menh`, `dao_hong`, `tham_lang`

**Semantic queries:**

- Đào Hoa / Hồng Loan / Mệnh trong Sao Đào Hoa và Hồng Loan trong Tử Vi nghĩa là gì?
- Cách luận Đào Hoa / Hồng Loan / Mệnh theo bài Sao Đào Hoa và Hồng Loan trong Tử Vi
- Đào Hoa / Hồng Loan / Mệnh nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh dao hoa hong loan duyen tinh tham my

**Transcript knowledge:**

lâu thì đây là cái cách mà ăn nhanh người học tử vi thì người ta đút giúp ra được cái cách này à Nói cụ thể hơn về cái tổ hợp về sao đào hầu như này đào hoa hầu Loan thì các bạn biết ấy đào hoa này đào hoa c b là là hộ loa đào hoa thì ngũ này ngũ Ngà thuộc mỏ thế còn nào hồng loa thì hay cục thủy cục Thủy đấy Hai cái MC Cái Thủy ở nó lên chự khác nhau cái này này cái này thì nó có lồng Lộc lên lồng lộ nhả nhớt đôi khi là còn kém còn kém sang kém sang đấy đ là cái tổ hợp của Hồng Loan người Hồng Loan thì người ta điệu đà lắm điệu đà K Kư khủng khiếp điệu đà mà nó nó nó nổi nó nổi trội đ nó nổi chội lên chứ còn đào hoa thì sao Thục Mộc Cho nên là nó nó nhẹ nhàng nó nhẹ nhàng đấy Nó là cái duyên cái duyên ngầm nó là cái duyên ngầm đấy là cái duyên ngẩm tượng là cái lương duyên lượng là cái lương duyên là cái nét đẹp là cái nét đẹp nét đẹp hay là nét đẹp về về chảy sát thể sát cho đế cả tâm hồn con người con gái xin á một người con gái sinh cần cái đào cái đào hai người ta nhìn vào rất là dễ duyên đấy nhưng còn Hồng Loan thì sao Hồng Loan nó chính là quần áo quần áo là là trang điểm đây chính là người đẹp vì lụa mà lúa tốt vì phân đả hồng loan này Hồng Loan chính là cái sự cái sự người ta người ta chăm sóc bản thân và nếu như mà gặp những cái bộ Ví dụ như tham Lang mệnh có sao tham Lang mệnh có sao Liêm Chinh mạnh cái sao thiên đầu mà đi cùng với cậu cái Hồng Loan này người đàn bà này là người đàn bà lắm Ái Tình lắm ái tình thích yêu đương tính dục cho người là là lớn thế mà những cái bộ những cái bộ sao này mà đi cùng với Hồng Loan thì người đàn bà này là là đẹp nhét đẹp này nhét đẹp của thẩm mỹ nhét đẹp của thẩm mỹ đấy nh Đẹ thẩm mỹ Thế còn nếu như mà các cái bộ sao này điêm Trinh đo thiên đồng này mình đang lấy ví dụ thôi đấy còn tức là sao đều bị ảnh hưởng nhá Nếu đi cùng với với Đào Hoa sau Đây là cái duyên cái duyên gò lắm người theo kẻ thích lắm người theo kẻ thích bắn người theo kẻ thích đấy và Á tiếp theo nữa tiếp theo nữa nhá cái tổ hợp Mà sao sau đào hoa này thì người ta có một cái thứ mà khiến cho người khác theo đuổi theo đuổi mà người ta không thể biết được kể cả người ta ăn mặc rất bình thường nhưng mà cái duyên cái duyên này nó luôn luôn khiến cho người ta phải chạy theo chạy theo cái đối tượng này Đấy chính là cái tổ hổng mà khác nhau giữa giữa Đào

### DHH-SRC-003 — Đào Hoa / Hồng Loan / vận hạn

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `tu_tuc`, `no_boc`, `phu_mau`, `van_han`, `dao_hong`

**Semantic queries:**

- Đào Hoa / Hồng Loan / vận hạn trong Sao Đào Hoa và Hồng Loan trong Tử Vi nghĩa là gì?
- Cách luận Đào Hoa / Hồng Loan / vận hạn theo bài Sao Đào Hoa và Hồng Loan trong Tử Vi
- Đào Hoa / Hồng Loan / vận hạn nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh dao hoa hong loan duyen tinh tham my

**Transcript knowledge:**

Hoa Hồng Loan Hồng Loan thì thì nổi trội lên Hồng Loan thì phải là lượt phải thả trướt Hồng Loan thì phải váy phải phải vãy phải vóc phải phải phụ kiện này phụ kiện kia quần áo túi đồ còn Đào Hồng Đào Hồng Đào Hoa thì không đào hoa thì không đào hoa thì luôn luôn có một cái gì đó mà người ta nhẹ nhàng hơn rất là nhiều nhẹ nhàng hơn rất là nhiều nhưng mà người ta rất đơn giản nào nhưng mà người ta rất là rất là duyên có cái chữ duyên trong đạo Phật trong đạo Phật ta C thích cái chữ duyên này thích chữ duyên này lắm thế mà duyên thì luôn luôn có nhiều loại duyên tình duyên bạn bè duyên với cha mẹ duyên với con cái duyên với công việc duyên với tiền bà ấ thì đ cái duyên của đạo học này đó là duyên duyên tình duyên tình vượt qua cái duyên tình này thì đến cái là làm tập Giác Ngộ giắc ngộ đấy và lớn cao hơ nữa là tu hành và cácc đạo thế cho nên là cái cửa ải mà lớn nhất của của đảo Hạnh đó chính là tình yêu tình dục hay còn gọi là là sắc dục đấy là cái tham sân ch cái tham sân ch tham tình tham tiền tham bản đấy tham về sắc dục nó chính là cái tham của đảo hầu đấy đấy là cái duyên cái con người s không bao giờ thiếu được loài người nếu không có đạo hồng thì không bao giờ tồn tại được đấy Thế các bạn phải hiểu rằng ấy là con người sinh ra có cái sứ mạng cái sứ mạng lớn nhất của con người ấy không phải là không phải là là là rút là làm giàu không phải là à vị nhân cái sứ mạng nó không phải dành cho loài người chung nói chung cái sứ mạng lớn nhất phải cho loài người chĩ là Duy duy trì loài giống Duy trì loài giống thì đào hồng Nó là cái sự cán kết giữa người với người giữa nam với nữ đấy giữa nam với nữ T tinh cha huyết mẹ để sinh ra một đứa trẻ để duy trì nòi sống để người loài người không bao giờ mất đi Phả luôn luôn tồn tại loài người có tồn tại á thì cái Đạo Hạnh này thì cái tầm giác ngộ này thì cái tầm Phật pháp này cái tầm cao này thì nó mới phát triển được phát triển được mình nhìn cái gì cũng phải nhìn hai mặt mình nhìn cái gì nhìn thực tế nếu như mà ai cũng loài người 7 tỷ người 8 tỷ người mà ai cũng Giác Ngộ Ai cũng xác hội ai cũng theo Phật Pháp ai cũng tu hành thì lấy ai mà mà làm việc ai cũng tu hành lấy ai làm việc ai phát triển xã hội à Nhưng mà nếu như không có các cái nhà sư nếu không có các nhà sư thì xã hội này nó mang một chữ là loạ và con người cần

### DHH-SRC-004 — Đào Hoa / Hồng Loan / Mệnh / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `menh`, `dao_hong`

**Semantic queries:**

- Đào Hoa / Hồng Loan / Mệnh / Quan trong Sao Đào Hoa và Hồng Loan trong Tử Vi nghĩa là gì?
- Cách luận Đào Hoa / Hồng Loan / Mệnh / Quan theo bài Sao Đào Hoa và Hồng Loan trong Tử Vi
- Đào Hoa / Hồng Loan / Mệnh / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh dao hoa hong loan duyen tinh tham my

**Transcript knowledge:**

nhất là cái cái cái đạo này con người cần nhất là cái đạo các bạn biết cái đạo này cái đạo này là cái gì không ạ Cái đạo này chính là đường con đường đạo chính là con đường và đức phật ấ và những nhà tu hành người ta có sứng mệnh ấ chỉ ch cái con đường để cái cái chung này cái làm việc này cái phát triển này đi theo một cái cái điều là là tốt Chỉ vậy thôi Chỉ vậy thôi Thế cho nên là trong cái con người chúng ta thận nói rằng là bố thí Cúng dường là là là tốt nhất thế cho nên là con người chúng ta phải có cái cái việc làm đ Thiện chứ không pht không dạy là chúng ta không thể bỏ được cái đào hồng này đi cho nên là là dâm là tốt nhá dâm là tốt nh dâm là t tốt và Đào Hoa Hồng Loan cái duyên cái tinh ái là tốt cái duyên tình ái là tốt và con người chúng ta á cả Nam cả nữ thì đều quan tâm đến cái chữ cái chữ duyên này và cụ thể hơn là cái chữ chữ tình này cái chữ tình này đấy thì là là cái mẫu người mà mà đảo ra Hồng loạn Ta đi sâu hơn ta đi sâu hơn về các cái các cụ thể của cái tổ hợp của sa nào ho hng lo đây là chỉ là phân biệt thôi phân biệt Thôi cái nào đó là s khác nhau thế còn thế còn đào hồng á Khi mà nó Nhậm V bản mệnh thì nó như thế nào Đầu tiên là người ta có năng Khứu năng Khứu năng Khứu đây có thể là hộ hại h hại thẩm mỹ người ta con mắt thẩm mỉ con mắt cộ Ngạn tiếp theo Đăng cứ về thiết kế thiết kế Thế thì Nhìn ba cái này á thì mình nhìn ngay ra được là à mẫu người mà có đào hồng á thì người ta làm những cái nghề như thể là công hệ thông tin này tốt này à Photoshop này Photoshop tốt này đấy hay là là là à Đang phương tiện này đang phương tiện truyền thông đang phương tiện truyền thông này về đang phương tiện này này nghĩa là cái này là quay phim chụp ảnh đấy ấy quay phim chụp ảnh là là là cái mẫu người này thế tiếp theo nữa là các cái kỹ sư các cái kỹ sư thiết kế kỹ sư kỹ sư về thiết kế này cầu đường này hay là là là là kiến kiến trúc sư này kiến trúc sư kiến trúc sư đấy thế cho nên là cái tổ h đào hồng này nó tự là cái duyên là cái duyên Nó là cái sự khéo tay cái sự là người ta có cái góc nhìn về nghệ thuật thế cho nên là cái độ cái đội đảo Hồng này nó là tâm Hùng nghệ sĩ Tâm hồn Rất nghệ sĩ đấy cho nên là nghệ sĩ nên là nă khiếu này nghệ thuật này nă thếu V nghệ thuật này h ha này búa dẻo này rẻ này vẽ đẹp này nó là cái năng khiếu trời B cái năng khiếu

### DHH-SRC-005 — Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `dao_hong`

**Semantic queries:**

- Quan trong Sao Đào Hoa và Hồng Loan trong Tử Vi nghĩa là gì?
- Cách luận Quan theo bài Sao Đào Hoa và Hồng Loan trong Tử Vi
- Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh dao hoa hong loan duyen tinh tham my

**Transcript knowledge:**

này là cái năng khiếu trời B ông trời ông ban chứ cò chả có ông nào đậ hết Ông trời ông ban cho thế nên là cho các bạn phải hiểu rng một điều á là cái đào hồng này nó chính là là cái hoa tai chẳng là cái gì hết Nó là cái nằng khiếu cái nằng khiếu mà cái đứa trẻ sinh ra thế cho nên là học tử vi học tử vi để để hướng nghiệp học tử vi á Các bạn học tử vi để làm gì ạ làm thầy kiếm tiền thì cũng được à cũng là một nghề thế nhưng mà Học để để hướng nghiệp hướng nghiệp hướng nghiệp Cái này hay này cái này hay này học tử vi để hướng nghiệp cho con cho cháu đấy cho mọi người xung quanh hướng nghiệp cho mọi người xung quanh cái này là mang lại giá trị xã hội xã hội còn bảo người ta làm thầy bản thân mình cũng vậy và bảo mọi cá những cái thầy tể vi mà đi làm để làm dịch vụ á Để xem ch người ta á thì các bạn phải biết á là khi mà mình làm được cái nghề này á thì mình cũng phải rất là là tròn triện về kiến thức rồi tròn triện về kiến thức rồi và mình cũng phải bỏ thời gian bỏ công sức bỏ tiền bằng ra để đi học thì tất nhiên là mình cũng phải không thể là là giúp con người mà cũng phải ăn phải mặc phải ngủ thì không thể là giúp bao quát mọi người được thế cho nên là các bạn phải hiểu rằng là giúp nhưng mà giúp ở khế cách nào cho nên là tử vi á Các bạn biết á thì các bạn học á học để hướng nghiệp hướng nghiệp đấy hướng nghiệp và tạo ra cái giá trị xã hội Đó chính là là từ từ cái cái d nui Dạ con trẻ này Cho nên là người người Người trẻ người trẻ thì xem tử vi rất tốt Xem tử vi Rất tốt rất tốt cái từ trẻ ở đây nó có hai hai nghĩa một á là là cái thế hệ trẻ nhên của chư chúng chúng ta bây giờ xem thử video tốt bởi vì sao nó hơn các cái ông già Ngày xưa các cái cụ già ngày xưa Bởi vì các cụ già ngày xưa không bao giờ biết cái này đâu không biết cái này đâu không bao giờ biết hết các cụ Ngày xưa chỉ có công nông Bin công nông Bin và người ta không có không có uplate ở cái này Và người ta rất là là cổ hũ đấy người ta không bao giờ chịu bỏ cái cũ Thay đổi cái mới cả mà bản thân chúng ta bây giờ á thì là người trẻ thì chúng ta tìm hiểu biết tất cả mọi thứ và cái nhân sinh quan của chúng ta khác rồi đấy và nhân sinh quan chúng ta khác rồi thì chúng ta có cá góc gìn đa chiều hơn đa dạng hơn nhiều hơn hướng nhiều nghề hơn đấy để chúng ta thành công trong cái lĩnh vực này thì cần những

### DHH-SRC-006 — Đào Hoa / Hồng Loan / Linh Hỏa / Không Kiếp

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `menh`, `hoa_ky`, `khong_kiep`, `kinh_da`, `linh_hoa`, `tuan_triet`, `dao_hong`

**Semantic queries:**

- Đào Hoa / Hồng Loan / Linh Hỏa / Không Kiếp trong Sao Đào Hoa và Hồng Loan trong Tử Vi nghĩa là gì?
- Cách luận Đào Hoa / Hồng Loan / Linh Hỏa / Không Kiếp theo bài Sao Đào Hoa và Hồng Loan trong Tử Vi
- Đào Hoa / Hồng Loan / Linh Hỏa / Không Kiếp nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh dao hoa hong loan duyen tinh tham my

**Transcript knowledge:**

người trẻ như các bạn cần những người trẻ như các bạn và bản thân là bản thân mình cũng như vậy tiếp theo nữa là khi mà mà một số mà cái tổ hợp mà à về tình duyên nhá về tình duyên chúng ta để ý này chúng ta nhìn tổng quát trong cả một lá số nhìn tổng quát trong cả một lá số tổng quát toàn bộ lá số 12 cung luôn vị trí của Đào Hồ vị trí của Đào ho vị trí của Đào hầu thì các bạn biết này vị trí của Đào hàu nó quyết định duyên tình th quyết định cái Thế thì đào hồng tại sao Bì nó là vị trí đào hồng quyết định duyên tình bởi vì là sao Đào Hoa Hồng Loan khi đóng tại bất kỳ một cung nào mà vị trí của nó đẹp đẹp ở đây có nghĩa là không bị tuần triệt không bị hình thiên hình không bị hóa kỵ không bị không kiếp không bị kình đà không bị Linh hỏa tức là lục sác ấ nó đánh vào thì cái tào hầu vị trí nó đẹp nó không bị xâm phạm thì cái người này duyên tình là tốt nhưng nếu như mà đào hồng này vị trí nó đóng tại tất toàn bộ các cung cung nào cũng được nhưng mà nó chỉ cần bị xung phát xung phạm bởi vì lục sát bởi vì tuần triệt thì các bạn phả hiểu rằng là cái đào hoa này nó biến chất ngay và nó làm cho chyên tình nó kém đi nó kém đi và nó sẽ nặng nề hơn nó sẽ cực kỳ nặng nề nhá cực kỳ khỏi và nặng nề khi cái đào hầu này đáu trong mệnh tài quan và kh ph phê à à rất dở hơi đóng này quan một C thê thì nếu như nó đóng ở tại đây mà như mình nói mà cặp không kiếp Hỏa Linh kình đà gặp hóa kỵ Thiên hình gặp tuần triệt thì nó sẽ làm cho cái bình dân mình nó còn khổ hơn nữa nhưng mà cứ nhìn chung cái vị trí của Đào Hồng trong cái lá số đấy thì là nó đã nó đã biểu hiện như vậy rồi Đây là là đây là cái cách mà xem tình viế rất là hay mà các bạn chỉ nhìn vào thôi đã biết là người này khổ hay là người này vất vả đường tình duyên hay là người này không vất vả được Nếu như mà mệnh mà vô chứnh rệu mệnh mà vô chứnh rệu mà mệnh này mà vô chính Diệu vô chính Diệu thì không chính tinh thủ mệnh thêm nữa là mệnh và chính tinh lạc hãm á mệnh và chính tinh lạc hảm mà có cái C hợp mệnh mà có đào hoa hoặc nhá hoặc hoặc hoặc là hồng loa h Loan Thế thì khi mà cộng với cái tổ hợp của địa không địa không cộng hoặc là cộng V địa kiếp hoặc là cộng với Đình Dương mệnh nhá mệnh mà có hào hầu mà đi cùng với không kiếp đi cùng với Đình Dương thì cái số này là cái số yểu yểu không thọ được L không thọ được một trong

### DHH-SRC-007 — Đào Hoa / Hồng Loan / Mệnh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `menh`, `huynh_de`, `phu_mau`, `dao_hong`

**Semantic queries:**

- Đào Hoa / Hồng Loan / Mệnh trong Sao Đào Hoa và Hồng Loan trong Tử Vi nghĩa là gì?
- Cách luận Đào Hoa / Hồng Loan / Mệnh theo bài Sao Đào Hoa và Hồng Loan trong Tử Vi
- Đào Hoa / Hồng Loan / Mệnh nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh dao hoa hong loan duyen tinh tham my

**Transcript knowledge:**

những cái người mà nổi tiếng nhất khi mà nổi tiếng mà các bạn nhiều người biết đến là là sĩ Trần Lập cái anh mà h giát ấ mà mất ấy mà cái ban nhạc tường đấy anh này này Mệnh vô chính Diệu vô chính rệu cứ tại cú động cứ tại cú động có Hồng Loan có Hồng Loan mình nớ không nhần và đị không Đấy cái này m qu Diệu dộng Mình không nhớ rõ lắm nhưng mà mình mình có th người xem qua lâu lắm rồi đấy thì là cái cách như này là người ta sẽ bất rất sớm nhưng mà người ta rất là giỏi cực kỳ giỏi và đam mê đấy về năng khiếu về về mệ thuật thế cho nên là đào ho Hồng Loan Câu nó cũng chỉ là một cái duyên thôi chứ còn để nói về về cái kiếp nhân sinh này á thì nó là cái bộ nhạy cảm là cái bộ nhạy cảm trong khoa tử vi đào hồng là những trong một trong những cái bộ nhạy cảm nhất nhạy cảm nhất và nó không có khống chế được cá ting cũng không khống chế được lục sát đâu và nó là một cái bộ rất là nhạy cảm thì nhắc đến đào hoa thì chúng ta nhắc đến đào không sát vòng đào không sát thì cho nên là đào hoa lâ biểu tượng là còn cái sự thông minh nữa thông minh nảy số rất là nhanh nảy số rất nhanh Đấy Đào Hoa nó chỉ là sự thông minh nả chố rất nhanh nữ còn Hồng Loan thì nó nó lả lướt hơn nó thiên về nghệ sĩ hơn đấy phim nghệ sĩ hơn còn cái anh đào hồng anh đào hoa anh thực dụng hơn tí Bởi vì anh có ch tuệ thông minh còn cái đ thằng Hồng Loan thì nó nó là hành thủy cho nên là các bạn biết rồi nước á nước thì nó cứ chạy vào khe nào thì nó sẽ biến thành cái hình dạng như vậy thế cho nên là cái thằng Hồng Loan thì nó là nghệ sĩ hơn nó mang cái tâm hồn phiu Lãng hơn cho nên nó dễ làm những cái cái ngành nghề nghệ thuật hơn còn đào hoa thì nó làm những cái nghề về kỹ thuật hơn kỹ thuật hơn thì đó là hai cái phân biệt về Đào Hồng nhá Cái này thì đóng ở đâu thì duyên tình nó ở đó này ví dụ đóng cung phụ mẫu thì bố mẹ là người đào hoa đóng cung Huynh Đệ thì Tặc biệt cung Huynh Đệ thì đào đào hoa này đào hoa nó chính là con trai còn nếu như Hồng Loan Hồng Loan một cư tử á Hồng Loan một cư tử là con gái à Nó lại giỏ như vậy kia thế cho nên là ai mà có Hồng Loan cư tử Đấy là toàn toàn gái thô còn đào hoa thì lại lại là nhiều trai nên cái đây là nhiều Thôi nhá Đấy ví dụ là đẻo đẻo ba đứa thì chỉ có một đứa con trai thôi còn hai đứa con gá ví dụ h lo cự được đấy nếu như mà Hồng Loan mà cư cư về cung Vinh

### DHH-SRC-008 — Đào Hoa / Hồng Loan / Phu Thê / Tài

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `tai`, `quan`, `phu_the`, `tu_tuc`, `phuc`, `tat_ach`, `thien_di`, `dao_hong`

**Semantic queries:**

- Đào Hoa / Hồng Loan / Phu Thê / Tài trong Sao Đào Hoa và Hồng Loan trong Tử Vi nghĩa là gì?
- Cách luận Đào Hoa / Hồng Loan / Phu Thê / Tài theo bài Sao Đào Hoa và Hồng Loan trong Tử Vi
- Đào Hoa / Hồng Loan / Phu Thê / Tài nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh dao hoa hong loan duyen tinh tham my

**Transcript knowledge:**

Đệ thì cũng vậy thì cũng tính trai gái như vậy Hồng Loan cư tử tức thì cũng như vậy Hồng Loan cư Phu Thê á là lấy vợ là phải lấy vợ người phương xa hồng loa mà đóng tại cái thế mà di Phúc phối ấ ba cái cung là cung di này cung phúc này Phúc phối này cung phối đóng tại ba cung là di Phúc phối đóng tại ba cung là di Phúc khối thì các bạn phải hiểu rằng nhá là cái tổ hợp này thì là đào hồng á đào hồng á thì nó lại là lấy vợ ở người phương xa vợ chồng thì viễn vối Tha Phương Đào Hồng đối chiếu lại nhập làn Thiên Di đấy Nhập làn Thiên Di thế cho nên là cái tổ hợp mà Đào Hoa Hồng Loan mà nhập vào tổ Hồng di Phúc bối thì lấy vợ người phương xa lấy vợ người phương xa dễ thôi ví dụ cái này chỉ là rơi tầm khoảng 70 đến 80 ph thôi tử vi mà ai mà học Đoàn 100 thì chịu rồi à 100 ph thì chịu rồi Không có đâu thế cho nên là các bạn phải hiểu rằng là các bạn phải hiểu rằng là cái điều này thế cho nên là cái tổ hộp mà đà Hồng l thì nhập vào tổ Hồng r cung cố thì lấy vọn người không xa thứ Nếu như mà nhập vào khung phu thê thì vợ phải là cái người xinh đẹp lắm rất xinh đẹp đấy rất xinh đẹp nhập vào khung Thiên Di này này thì đi ra ngoài gặp may mắn gặp may mắn nhập vào tổ hộ cung phúc á thì cái gia đình dòng họ này r phúc quá lớn Phúc đẹp và cái khu mộ đó nó nhiều cây xanh nó nhiều hoa nhiều nhiều quả nó nhiều lá nó đẹp đấy cái khu viên ngiên mộ của các cụ ngày xưa đẹp và đặc biệt nữa là đào hoa mà Hồng Loan C cung cung cung cung phúc á thì các cụ ngày xưa là lắm vợ đấy dễ hai vợ nha Thì lưu ý cái vấn đề đó cho mình tiếp theo nữa là Đào Hoa Hồng Loan mà cư cung tật ách cư về cung tật đây này thì là dễ mắc tại về máu tim mạch máu này là C huyết áp này mỡ máu này Đấy và độ thụ này tim bệnh về tim mạch mỡ máu Đây là cái lo tổ hợp của Đào Hồng Đào Hồng nhập về cung Quan Lộ th tốt rồi tốt rồi sớm công danh đà hoa hồng nhập v cung quan ấ thì người này rất là sớm đường công danh tức kể là người ta đi làm rất là sớm người ta đi làm rất là sớm đấy là cái duyên cái duyên còn cái nhập về cung tài thì mình mình phải hiểu rằng là cái duyên của C Cung tài bạch Cung tài bạch kiếm tiền nó sẽ nhẹ nhàng người ta kiếm tiền nhẹ nhàng nhập v mạnh thì có cái năng khiếu như mình vừa nói Ban đầu nếu như nhập về cung đô cái này tai hại này nhập v cung nô này nếu mà cả cả đào hoa hồng nhập v cung nô hoặc

### DHH-SRC-009 — Đào Hoa / Hồng Loan / Mệnh / Phu Thê

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `menh`, `phu_the`, `tu_tuc`, `tat_ach`, `thien_di`, `no_boc`, `dao_hong`

**Semantic queries:**

- Đào Hoa / Hồng Loan / Mệnh / Phu Thê trong Sao Đào Hoa và Hồng Loan trong Tử Vi nghĩa là gì?
- Cách luận Đào Hoa / Hồng Loan / Mệnh / Phu Thê theo bài Sao Đào Hoa và Hồng Loan trong Tử Vi
- Đào Hoa / Hồng Loan / Mệnh / Phu Thê nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh dao hoa hong loan duyen tinh tham my

**Transcript knowledge:**

là mình đào hồng mình Đào Hoa học mình đ Hồng Loan thôi cũng thể hiện là cái giới bạn bè này lắm lắm người theo đuổi lắm người theo đuổi à thì sinh ra mối này đây hình như mình biết rồi cung ai mà C mệnh mệnh mà có sao hoa cái các bạn biết này sao hoa cái thì luôn luôn đóng tại bốn cung Tứ mộ thìm Tuất xỉu bồn thì mệnh mà đóng tại cũ ngộ th sử thì cung nô nó sẽ nghị hợp Ví dụ đóng tại Tuất và thìn thìn tuất thì nó sẽ nghị hợp xong cung nô đóng tại sỉu ngùi thì nó sẽ lục hại sang cung Ngọ đấy thì khung Thiên Di nó lại bị hợp song cung Nô thế cho nên là a ai mà mệnh có sa hoa cái thì cái cung nô đây này nó luôn luôn có cái tổ H của Đào Hoa à Thì như vậy là đàn bà á mà có sao cái ở Bệnh ạ thì chính là cái cách mà rất là nhiều người theo thích người theo kẻ thích nó học tử bi phải logic cái chỗ đó học tử vi phải logic chỗ đó cho nên là tại sao mình lại lại lại dạy các bạn cá cách an sao về Đào ho Hồng Loan về hoa C Hay là nằm ở vị gì đó chứ còn những cái khác thì các bạn phải tự nghên cứu tự nên cứu thêm à Đây là cái chính là cái cách mà mệ một đàn bà sao cái thì cung nô nó là đào hồng ai mà cung nô mà đào hồng Lãng người theo thích lắm đàn ông là theo theo theo theo cả bầy thế cho nên là duyên tình hay là con trai thì con gái nó cũng không lu vào thôi Thế cho nên là cái duyên tình này nó nở từ cái cung đô đi thì tình yêu hay là k thúc từ vợ chồng vợ chồng vợ chồng thì nó phải từ từ bạn bè từ bạn bè thì nó mới sang cái tổ hợp của Thành con cái sinh con đẻ cái thế cho Đây là cái gì Khởi ngồ th bạn bẹ cả thôi đó chính là cái cung nô cung Tại sao có nhiều người bảo là Ờ anh ơi Chị ơi em này ế ế vợ hay là tìm mãi không không có vợ tìm tìm vợ m không được Bởi vì mình phải nhìn ngay cung lô người ta đừng nhìn cung phu thê nhìn cung lô cung nô nó chính là là là cái kết sao bằng hiu kết Sao bạn bè người này có gặp bạn bè đâu gặp người thích hợ đâu mà để đến cái k Duyên này nó chính là cái cung đô là cái khởi nguồn qu tr vô cùng đấy cho nên là ai xem tử vi thì nếu mà non non mới ban đầu á thì người ta cứ bỏ qua cái cung nô này Cho nên là mình vẫn phải nhắc lại để các bạn học cái khóa của mình là cái học cái khóa thực chiến học cái khóa trực chiến học để xem học để học để xem được chứ không phải học để biết học để biết thì học làm gì học phải để xem được kìa học Phả để xem

### DHH-SRC-010 — Đào Hoa / Hóa Kỵ / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `phu_tinh`, `dao_hoa`, `hong_loan`, `duyen_tinh`, `tham_my`, `nghe_thuat`, `tu_tuc`, `no_boc`, `huynh_de`, `hoa_ky`, `dao_hong`

**Semantic queries:**

- Đào Hoa / Hóa Kỵ / Quan trong Sao Đào Hoa và Hồng Loan trong Tử Vi nghĩa là gì?
- Cách luận Đào Hoa / Hóa Kỵ / Quan theo bài Sao Đào Hoa và Hồng Loan trong Tử Vi
- Đào Hoa / Hóa Kỵ / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi phu tinh dao hoa hong loan duyen tinh tham my

**Transcript knowledge:**

được đấy đầu tiên xem được bản thân mình Thứ hai Xem anh em gia đình con cái cho đến bạn bè còn vươn tầm hơn nữa thì đó là duyên của mỗi người nhưng mà mình chỉ muốn là các bạn phải xem được đa số th cho nên là đó là cái cụ thể về Đào vậ hộp nó là như vậy thì cái bài hôm nay thì sơ qua sơ bộ qua đấy về cái tổ hợp của Đào học thì ai mà học lên cao nữa ai mà học lên nhiều nữa thì học thêm sách vở thì nó có nhiều cái cách cục khác nhau nhiều cách cục khác nhau thế nhưng mà chung quy lại em mà chung quy lại mình học tử Duy là mình luôn luôn học được cái logic đâ này học cái logic nhớ cái bản chất của nó và bắt đầu mình tư duy chứ mình C đừng không đi học thuộc cách cục học thuộc cách cục nó rất rở hơi mình C cái đầu mình không bao giờ nhớ được đâu không bao giờ nhớ được cách cục là cách Cục Chính đấy chứ còn bảo là bây giờ ta À Đào Hồng Đào Hồng đi cùng với lại cái hóa kỵ này là cái cách quái gì đấy không quan trọng cái điều đó không quan trọng à đào hồng là gì là duyên hóa kỵ là là là nghiệp chướng là sự sân hậ là sự sân si tham lam thế như vậy người có có đào hồng hóa kỵ đơn giản người ta tham tình tham tham tham tình ham ham ham tình thế cho nên là người ta đi đâu Người ta cũng muốn sổ sàng đi đâu người ta cũng cũng phô ra đi đâu người ta cũng cũng ham muốn thế cho nên là cái cái cái yêu yêu đ điên cuồng yêu yêu khốn nặ khốn khổ khốn đại gen là genen khủng khiếp Đấy chỉ là đơn giản đào hoa ho kỹ không cần phải học cách cục nhiều thế cho nên đó là cái sự logic trong hoa tử vi mà học thì những cái người mà học tử vi á thì đôi khi cũng cần một cái trí tuệ người ta hơi logic một tí thì học ấ sẽ rất là nhanh học rất là hay và xem không có giờ biết sai xem không bao giờ biết sai đâu
