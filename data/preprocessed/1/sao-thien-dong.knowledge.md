---
title: "Sao Thiên Đồng trong Tử Vi"
source_file: "sao-thien-dong.txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
chunk_prefix: "STD"
tags:
  - "tu_vi"
  - "chinh_tinh"
  - "sao_thien_dong"
  - "thuy"
  - "phuc_tinh"
  - "dich_chuyen"
  - "huong_thu"
  - "tam_linh"
---

# Sao Thiên Đồng trong Tử Vi

## Agent retrieval intent

- Luận bản chất Thiên Đồng: Phúc tinh, dịch chuyển, hưởng thụ.
- Tra nghề hợp Thiên Đồng: CNTT, truyền thông, marketing, môi giới, tâm linh.
- Luận vận Thiên Đồng và các cách Đồng Lương, Đồng Âm.
- Luận Thiên Đồng nhập 12 cung.

## Summary

Thiên Đồng thuộc Thủy, là Phúc tinh, tượng đứa trẻ nhà trời: mềm mại, trẻ con, dễ thích nghi, thích hưởng thụ, di chuyển, tâm linh và kết nối. Bài giảng nêu tính cách, nghề nghiệp, vận hạn, các cách Đồng Lương/Đồng Âm và cách luận Thiên Đồng nhập 12 cung.

## Normalized aliases

```json
{
  "Thiên Đồng": [
    "sao Thiên Đồng",
    "Đồng",
    "Phúc tinh",
    "đứa trẻ nhà trời"
  ],
  "Đồng Lương": [
    "Thiên Đồng Thiên Lương",
    "Đồng Lương Dần Thân"
  ],
  "Đồng Âm": [
    "Thiên Đồng Thái Âm",
    "Thủy Trừng Quế Ngạc"
  ],
  "Nhàn cách": [
    "Thiên Đồng đơn thủ Mão Dậu Thìn Tuất",
    "số nhàn"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### STD-001 — Bản chất Thiên Đồng: Phúc tinh và đứa trẻ nhà trời

**Source type:** `curated_summary`  
**Tags:** `thien_dong`, `phuc_tinh`, `thuy`, `dua_tre_nha_troi`

**Semantic queries:**
- Sao Thiên Đồng chủ về gì?
- Thiên Đồng là Phúc tinh nghĩa là gì?
- Thiên Đồng tượng đứa trẻ nhà trời ra sao?

Thiên Đồng thuộc hành Thủy, là Phúc tinh, tượng đứa trẻ của nhà trời. Người Thiên Đồng thường tròn trịa/đẫy đà, mềm mại, nhẹ nhàng, có nét trẻ con, ưa hưởng thụ và dễ thích nghi. Vì thuộc Thủy, Thiên Đồng linh hoạt, kết nối và tiếp cận môi trường mới nhanh.

### STD-002 — Tính cách: ươn định, cả thèm chóng chán, mềm mại

**Source type:** `curated_summary`  
**Tags:** `thien_dong`, `uon_dinh`, `ca_them_chong_chan`, `mem_mai`

**Semantic queries:**
- Thiên Đồng tính cách ra sao?
- Thiên Đồng có cả thèm chóng chán không?
- Thiên Đồng có mềm mại không?

Người Thiên Đồng có thể ươn định, nhả nhớt, cả thèm chóng chán như trẻ con, dễ mê những thứ phù phiếm. Nhưng điểm mạnh là mềm mại, dễ giao tiếp, dễ kết nối, nhanh tiếp cận cái mới. Họ không quá cứng, hợp môi trường cần linh hoạt và nhiều tương tác.

### STD-003 — Nghề nghiệp hợp Thiên Đồng

**Source type:** `curated_summary`  
**Tags:** `thien_dong`, `cong_nghe_thong_tin`, `truyen_thong`, `bao_chi`, `marketing`, `moi_gioi`

**Semantic queries:**
- Thiên Đồng hợp nghề gì?
- Thiên Đồng có hợp marketing truyền thông không?
- Thiên Đồng làm môi giới được không?

Thiên Đồng hợp công nghệ thông tin, truyền thông, báo chí, marketing, giao dịch, môi giới và các việc cần giao tiếp/kết nối. Người Thiên Đồng cũng rất ưa tâm linh, bói toán, tử vi, tướng số và học các môn này nhanh; vì vậy cũng có thể có duyên làm thầy/tư vấn nếu phối sao phù hợp.

### STD-004 — Vận Thiên Đồng: di chuyển và hưởng phúc

**Source type:** `curated_summary`  
**Tags:** `thien_dong`, `van_han`, `di_chuyen`, `phuc_tinh`, `gap_hung_hoa_cat`

**Semantic queries:**
- Hạn đến Thiên Đồng có di chuyển không?
- Đại vận Thiên Đồng có sướng không?
- Thiên Đồng có cứu hạn không?

Hạn đến Thiên Đồng thường có di chuyển, đi lại, thay đổi môi trường. Vì là Phúc tinh, vận Thiên Đồng thường có sự dễ chịu, gặp hung hóa cát phần nào; bài giảng nói rất ít người mất mạng trong đại vận Thiên Đồng nếu không có phá cách quá nặng. Khi đi cùng tài tinh/Lộc/Mã/Hoa Cái, người ta vừa thành công vừa hưởng thụ cao.

### STD-005 — Thiên Đồng và hưởng thụ

**Source type:** `curated_summary`  
**Tags:** `thien_dong`, `huong_thu`, `dam_me`, `an_choi`

**Semantic queries:**
- Thiên Đồng có thích hưởng thụ không?
- Thiên Đồng có ham chơi không?
- Thiên Đồng hơn Tham Lang về hưởng thụ nghĩa là gì?

Thiên Đồng có nhu cầu hưởng thụ rất cao, được bài giảng xem là mạnh hơn cả Tham Lang về độ đam mê hưởng thụ. Đam mê có thể là cây cảnh, chim/gà, thú chơi, rượu chè, gái gú hoặc thậm chí chất kích thích nếu bị sao xấu kéo. Vì vậy khi Thiên Đồng gặp Lộc/tài tinh thì vừa có tiền vừa thích hưởng thụ.

### STD-006 — Các cách Đồng Lương và Đồng Âm

**Source type:** `curated_summary`  
**Tags:** `dong_luong`, `dong_am`, `dan_than`, `ty_ngo`, `thuy_trung_que_ngac`

**Semantic queries:**
- Đồng Lương Dần Thân có tốt không?
- Đồng Âm cư Tý là cách gì?
- Thiên Đồng Thái Âm ở Ngọ có kém không?

Đồng Lương tại Dần/Thân là cách đẹp: có Thọ, công danh, lợi và hưởng thụ. Đồng Âm tại Tý là cách Thủy Trừng Quế Ngạc, đặc biệt tốt cho nữ: nhẹ nhàng, giỏi ngoại giao, tháo vát. Đồng Âm tại Ngọ kém hơn vì đất Hỏa làm thảm bộ Thủy, đời vất vả/chân chuyên hơn.

### STD-007 — Thiên Đồng đơn thủ và nhàn cách

**Source type:** `curated_summary`  
**Tags:** `thien_dong_don_thu`, `nhan_cach`, `ky_thuat`, `tam_linh`

**Semantic queries:**
- Thiên Đồng đơn thủ Mão Dậu Thìn Tuất nghĩa là gì?
- Thiên Đồng đơn thủ có nhàn không?
- Thiên Đồng làm thầy bói tử vi được không?

Thiên Đồng đơn thủ ở Mão/Dậu hoặc Thìn/Tuất được giảng là nhàn cách, dễ làm nghề kỹ thuật. Vì Thiên Đồng có duyên tâm linh mạnh, nếu phối thêm sao tâm linh thì có thể thành người làm thầy, tử vi, tướng số, bói toán khá giỏi/nổi tiếng.

### STD-008 — Thiên Đồng nhập 12 cung

**Source type:** `curated_summary`  
**Tags:** `thien_dong_nhap_cung`, `phu_mau`, `tu_tuc`, `phuc`, `quan`, `tai`, `di`, `tat`, `dien`

**Semantic queries:**
- Thiên Đồng nhập cung Quan nghĩa là gì?
- Thiên Đồng nhập Tật Điền Di ra sao?
- Thiên Đồng nhập Tài Phúc Tử có tốt không?

Thiên Đồng nhập Phụ Mẫu cho cha mẹ nhàn/thọ; nhập Huynh là anh em nhàn; nhập Tử con cái đẹp/học giỏi; nhập Phúc hưởng phúc; nhập Quan công việc di chuyển, giao tiếp nhiều; nhập Tài dùng tiền quay vòng vốn và làm phúc; nhập Nô nhiều bạn/bè đa dạng; nhập Thiên Di có thể xuất ngoại/đi xa; nhập Tật cứu giải nhưng chú ý dạ dày, đường ruột, tiêu hóa; nhập Điền dễ chuyển nhà cửa vài lần mới yên, nếu thêm Không Kiếp có thể ứng môi giới/ăn lướt bất động sản.

## Normalized source chunks

Các chunk bên dưới giữ lại transcript đã làm sạch nhẹ để tăng recall cho semantic search. Chúng không thay thế phần curated ở trên.

### STD-SRC-001 — Vũ Khúc / Thiên Phủ / Thiên Lương / Tử Vi

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_dong`, `thuy`, `phuc_tinh`, `dich_chuyen`, `huong_thu`, `tam_linh`, `vu_khuc`, `thien_phu`, `thien_luong`, `tu_vi_sao`, `thien_dong`, `menh`, `tai`, `phuc`, `kinh_doanh`

**Semantic queries:**
- Vũ Khúc / Thiên Phủ / Thiên Lương / Tử Vi trong Sao Thiên Đồng trong Tử Vi nghĩa là gì?
- Cách luận Vũ Khúc / Thiên Phủ / Thiên Lương / Tử Vi theo bài Sao Thiên Đồng trong Tử Vi
- Vũ Khúc / Thiên Phủ / Thiên Lương / Tử Vi nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien dong thuy phuc tinh dich chuyen huong thu

**Transcript knowledge:**

bài tiếp theo chúng ta sẽ học về Sao là sao thiên đồng sao Thiên Đồng đấy sao Thiên Đồng thì cổ nhân có vài câu thơ như sau thiên đồng thì mặt lớn mình dày dáng người mà đôn hậu diện đầy PH Hương viên tâm cao chí đại nhưng hiền không cao ngạo dẫu mà Bút Nghiên thực tài đãm hiền đ kỵ lâm lai mắt thời ti hí thì lại hay hầu đồng sao thê đồng vốn tính là hành Thủy Vũ hành là thuộc thủy này là người là cái con tổ hợp của x Thiên Đồng này sa đồng là chủ về về phúc [âm nhạc] tinh trong khoa Tử Vi khi mà 14 chnh tinh hay là thậm chí là một tr về bốn chính phục tinh thì đều có một cái hóa khí hay là một cái cái tính chất bản năng chủ số của nó thì sao Thiên Đồng chính là Phúc Tinh cũng giống như Tử Vi là đế tinh đế tòa giống như Thiên Phủ là chủ về thiên khoa khốc khố à Giống như Vũ Khúc đó chính là chủ về kinh doanh thương mại thì Thiên Đồng chủ về phúc trong cái dân gian thì có ông là Phúc Lộc Thọ đấy thì Thiên Đồng chính là chủ phúc đấy còn Lộc là Thiên Phủ còn Thọ đó chính là Thiên Lương đấy Thế thì trong cái Thiên Đồng thộc hành thủy này chủ là Phúc Thiện tinh phúc tinh thế thì người có sao Thiên Đồng Á đầu thiên là người là đẫy đà người có sao Thiên Đồng mệnh nhá mệnh có sao Thiên Đồng có thiên đồng đầu thiên á là cái hình dáng người ta người với sao Thiên Đồng người ta đẫy đà đẫy đà tròn trịa là cái tổ hợp của sao Thiên Đồng bởi bởi vì do cái tính của Thiên Đồng Thục hành thủy cho nên là người mà có sao Thiên Đồng á thì luôn luôn có một cái gì đó nhẹ nhàng uyển chuyển cái c v sa Thiên Đồng à Thiên Đồng thì các bạn phải hình dung ra ngay được là Thiên là ông Thiên là trời đồng là đứa trẻ như vậy

### STD-SRC-002 — Tử Vi / Thiên Đồng / Quan / tâm linh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_dong`, `thuy`, `phuc_tinh`, `dich_chuyen`, `huong_thu`, `tam_linh`, `tu_vi_sao`, `thien_dong`, `menh`, `quan`

**Semantic queries:**
- Tử Vi / Thiên Đồng / Quan / tâm linh trong Sao Thiên Đồng trong Tử Vi nghĩa là gì?
- Cách luận Tử Vi / Thiên Đồng / Quan / tâm linh theo bài Sao Thiên Đồng trong Tử Vi
- Tử Vi / Thiên Đồng / Quan / tâm linh nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien dong thuy phuc tinh dich chuyen huong thu

**Transcript knowledge:**

là thiên đồng chính là đơn hiểu đơn giản là đứa trẻ của nhà Trời đúng không nào thì người có sao Thiên Đồng tính cách nó sẽ như hơi hơi một chút gì đó Có nít hơn một chút gì đó trẻ con à Thiên Đồng thì người Thiên Đồng thì rất là là là ươn Định người Thiên Đồng rất là ươn định ươn Định à người có Thiên Đồng thì cái tính thời sẽ nhả nhớt cả thèm chóng chán giống như một đứa trẻ Vậy là cái tổ hợp của người có sao Thiên Đồng này người có sao Thiên Đồng thì người ta rất là rất là đam mê đam mê những cái thứ phù Khiếm à không bao giờ không bao giờ có một cái gọi là nhân quan điểm nhất quán cả là chính là cái tổ hợp mà mệnh có sao Thiên Đồng này thế cho nên là người mà có sao Thiên Đồng thì mềm mại à Cho nên là người ta ta tiếp cận hay Rất là nhanh nhẹn cho nên ngườ ta tiếp cận đến các cái giống như thể là lĩnh vực như thể là công nghệ thông tin công nghệ thông tin ngành truyền thông này truyền thông báo [âm nhạc] chí rất là nhanh rất là nhanh đấy Đấy là chính là cái mẫu người mà sao Thiên Đồng à người có sao Thiên Đồng thì làm về về marketing được marketing được làm về giao dịch Giao dịch môi giới được đấy là cái mẫu người x bởi vì xong người ta mềm mại nhẹ nhàng cho nên là cái bản chất cái sự gắn kết à tiếp thu hay là giao tiếp của người ta đối với người khác kết nối sự kết nối rất lớn Ừ Mỗi người có x thiên đồng thì rất là ưa về tâm linh rất là ưa bối toán rất là ưa về tử VII tướng số học rất là nhanh cho nên là mỗi người có SA Thiên Đồng thì người ta có một cái gì đó hơi mê tín là chắc chắn rồi à cái tổ hợp mà mạnh có sao Thiên

### STD-SRC-003 — Thiên Mã / Lộc Tồn / Hóa Lộc / Thiên Đồng

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_dong`, `thuy`, `phuc_tinh`, `dich_chuyen`, `huong_thu`, `tam_linh`, `thien_dong`, `loc_ton`, `hoa_loc`, `thien_ma`, `khong_kiep`, `menh`, `tai`, `phuc`, `han`, `van_han`

**Semantic queries:**
- Thiên Mã / Lộc Tồn / Hóa Lộc / Thiên Đồng trong Sao Thiên Đồng trong Tử Vi nghĩa là gì?
- Cách luận Thiên Mã / Lộc Tồn / Hóa Lộc / Thiên Đồng theo bài Sao Thiên Đồng trong Tử Vi
- Thiên Mã / Lộc Tồn / Hóa Lộc / Thiên Đồng nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien dong thuy phuc tinh dich chuyen huong thu

**Transcript knowledge:**

Đồng như thế này Thiên Đồng chủ về dịch cho nên người có theo Thiên Đồng thì rất là năng n động tức là năng động hạn mà đến sao Thiên Đồng nhá hạn mà đến sao Thiên Đồng từ tiểu hạn này lưu hạn này đến Nguyệt hạn này đến Nhật hạn này mà có sao Thiên Đồng thì luôn luôn là cái sự di chuyển người ta phải Duy chuyển người ta phải phải đi lại đấy nhưng mà vận mà đến sao Thiên Đồng thì gần như rất sướng Bởi vì sao Thiên Đồng chính là là sao phúc tinh cho nên là gặp giữ hóa lành gặp hung hóa cá đấy là tổ sao trên đầu à sao Thiên Đồng thì không phải là không thể không thể cái quả được Không Kiếp thế nhưng mà người mà vận mà đến sao Thiên Đồng mà khi gặp các cái điều lục sát mại tinh Âu cũng là một cái điềm mà có cái sự cứu dỗi cho nên là rất ít người rất ít người mà vận đến sao Thiên Đồng mà mà chết mất mạng ở trong Vận Thiên đầ nhớ nhá vận 10 năm mà có sao thiên đầ 10 năm này có thiên đầu thì rất rất ít khi là là mất nạn thế cho nên là cái bản chất á của của khi mà vận trình đi đến đây hay là tiểu hạn hay là lưu hạn khi mà đi đến vận 10 năm mà có sau bên đồng thì người ta cũng không bao giờ gặp vận hạn lớn đâu người ta chỉ là nếu quá xấu thì cũng chỉ là là là tai nạn bên ngoài thôi chứ còn để nói chết thì chưa chết ở cái đng vận này khi mà trong một cái thế mà mệnh mà trong một cái thế vận mà đến cái sao thiên đầu đi cùng các cái cái cái Lộc Lộc tinh tài tinh Lộc tinh tài tinh Ví dụ như thể là hóa Lộc này ví dụ như lộc tồn Ví dụ như thiên mã Ví dụ như hoa cái đúng không nào Các tổ hợp mà đi cùng với cái các cái tổ hộng mà tài tin thì

### STD-SRC-004 — Thiên Lương / Thiên Đồng

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_dong`, `thuy`, `phuc_tinh`, `dich_chuyen`, `huong_thu`, `tam_linh`, `thien_luong`, `thien_dong`, `menh`, `van_han`

**Semantic queries:**
- Thiên Lương / Thiên Đồng trong Sao Thiên Đồng trong Tử Vi nghĩa là gì?
- Cách luận Thiên Lương / Thiên Đồng theo bài Sao Thiên Đồng trong Tử Vi
- Thiên Lương / Thiên Đồng nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien dong thuy phuc tinh dich chuyen huong thu

**Transcript knowledge:**

vậy đế sao Thiên Đồng vừa sướng Bởi vì sao Thiên Đồng nó chủ về cái sự hưởng thụ chủ về cái sự hưởng thụ cho nên là bản chất khi mà vận đ sa Thiên Đồng hay người có SA Thiên Đồng đi cùng các cái bộ Lộc Thế thì người ta vừa có cách là vừa thành công thành công và cái nhu cầu hưởng thụ của người ta cực kỳ cao nhu cầu hưởng thụ cao đấy chính là cái bản chất của người qu sao Thiên Đồng về cái hưởng thụ của người ta về cái sự ăn chơi của người ta thì gần như người qu sao Thiên Đồng trên tất cả mọi thứ trên tham Lang trên tham Lang trên được cái tổ hợp của saá Phát tham trên cái tổ hợp của điếu khách và đỉnh C nhất là người có SA Thiên Đồng người có SA Thiên Đồng thì luôn luôn có cái gì đó đam mê đam mê chỉ là đam mê khủng khiếp Ví dụ như người thươ đồng mà chơi cây cảnh thì đam mê cây cảnh khủng khiếp gà cây chơi chim chơi tất cả mọi thứ và Thậm chí có thể là chất kích thích chất cấm người s thồng đều có thể dùng được mấy cái loại đó cho nên là bản dứ người trong rồng thì rất là thích đam mê về hưởng thụ thế cho nên là gái gú cũng có rượu chèo cũng có mà công thành danh Toại thì người th đều có đặc biệt cái thế mà khi mà Thiên Đồng TH lương đứng tại hai cái tổ hợp là Dận [âm nhạc] thân đồng lương đồng lương miếu ngượng và hai tổ hợp cung dần cung thân đồng lương đắc đắc cách dần thân và khi xưa Bạch thủ mà nanh sang Dầu đó chính là cái tổ hợp của Thiên Đồng Thiên Lương Thế mà người mà đồng lương mà khi cư vào cái tổ hợp mà đồng lương Khi mà nhập vào độ bản mệnh thì người ta vừa được cái Thọ này vừa được công danh vừa được lợi Thọ trường công danh và thậm chí là cái cuộc đường người ta hưởng thụ rất là tốt cho nên đó chính là cái bản chất của người có sao Thiên Đồng Thiên Lương là mọi người phải nhớ như vậy

### STD-SRC-005 — Thái Âm / Tử Vi / Thiên Đồng / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_dong`, `thuy`, `phuc_tinh`, `dich_chuyen`, `huong_thu`, `tam_linh`, `thai_am`, `tu_vi_sao`, `thien_dong`, `thien_khong`, `menh`, `quan`

**Semantic queries:**
- Thái Âm / Tử Vi / Thiên Đồng / Quan trong Sao Thiên Đồng trong Tử Vi nghĩa là gì?
- Cách luận Thái Âm / Tử Vi / Thiên Đồng / Quan theo bài Sao Thiên Đồng trong Tử Vi
- Thái Âm / Tử Vi / Thiên Đồng / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien dong thuy phuc tinh dich chuyen huong thu

**Transcript knowledge:**

đồng lương mà Thiên Đồng mà đi cùng với thái âm đó chính là cứ tại cái cung Tý Tí Ngọ thì chú ý là cho mình cái cung Tý này thì đây là cái cách mà Thủy chừng Quế ngạ cách đàn bà mà khi mà mệnh mà có đồng âm cư tại công tý thì nhẹ nhàng mà rất giỏi rất giỏi ngoại giao rất giỏi giao tiếp và cực kỳ là tháo bát trong tất cả mọi công việc đó chính là cái cổ hợ mà h s Thiên Đồng Thiên Đồng thái âm Đưa tại cung tí đây là cách thủy trừng Quế cả nó sẽ không đẹp bằng nó sẽ đẹp hơn và ở khung Ngọ sẽ là kém hơn bởi vì Ngọ vị nó chính là hành hỏa đồng âm nó thộc hành thủy đi vào thì nó làm cho là thảm cho nên là sẽ kém hơn cuộc đời sẽ vất vả chân chuyên hơn Ừ tiếp theo nữa là khi mà Thiên Đồng đơn thủ tại cái tổ hợp mà mà C rậu này rậu này Mão này Mão rậu đấy hoặc là th Tuất thì cái cách này á nó chính là nhàn cách Nhàn và cái số này dễ làm những cái nghề liên quan đến kỹ thuật làm nghề hoặc thậm chí khi mà cái tổ hợp mà sao Thiên Không Bởi vì Thiên Đồng Nó thuộc về cái bộ sao tâm linh rất mạnh Cho nên là khi đ đi cùng các tổ hợp về cái tổ hợp bộ sao về tâm linh thì Thiên Đồng quay bản chất trở thành những người mà làm thầy làm thầy làm Tử Vi tướng số hay là thầy bói thầy toán rất giỏi rất là nổi tiếng đó chính là cái đồ hợp sao Thiên Đồng này người có sao Thiên Đồng thì như các bạn đã biết rồi có một cái gì đó nhẹ nhàng có cái gì đó dễ tiếp cận và có gì đó có cái độ phi của người ta cho nên bản thất người cá x đồng thì rất rất nhiều nghệ sĩ nghệ sĩ này nhạc sĩ này là là mệnh là có mệnh có s học của sao thiên đầu nhá Cho nên là các bạn chú

### STD-SRC-006 — Thái Âm / Thiên Đồng / Tài / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_dong`, `thuy`, `phuc_tinh`, `dich_chuyen`, `huong_thu`, `tam_linh`, `thai_am`, `thien_dong`, `menh`, `tai`, `quan`, `phuc`, `phu_mau`, `thien_di`, `tat`, `huynh_de`, `hoc_hanh`, `cuu_giai`, `van_han`

**Semantic queries:**
- Thái Âm / Thiên Đồng / Tài / Quan trong Sao Thiên Đồng trong Tử Vi nghĩa là gì?
- Cách luận Thái Âm / Thiên Đồng / Tài / Quan theo bài Sao Thiên Đồng trong Tử Vi
- Thái Âm / Thiên Đồng / Tài / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien dong thuy phuc tinh dich chuyen huong thu

**Transcript knowledge:**

ý cho mình là sẽ là cái cách như vậy tiếp theo nữa là đến khi mà thiên đồng Thiên Đồng mà vào cái tỏ hợp mà vận 12 12 cung Thế thì khi mà Thiên Đồng mà thuộc V cung Phụ Mẫu nhập vô cung phụ mẫu thì cha mẹ sẽ rất là rất là Thọ cách rất là nhàn th tiếp theo nữa là khi mà cái tổ hợp của sao Thiên Đồng nhập về C huynh đệ anh em là cái số Nhàn cách Bởi vì nó chủ về Phúc Thiện cho nên là nhập đâu là phúc đó nhập đâu hưởng phúc ở đó nhập Đông nhàn hạ đó Đấy Đó chính là cái tổ hợp là sao Thiên Đồng này à Sao thiên đồng mà nhập về cung tử con cái đẹp học hành Giỏi Giang đấy nhập về tổ hợp cung phúc được hưa cái Phúc báu được chưa nhập về tổ hợp cung cung Quan Lộ cái công việc phải di chuyển nhiều cái công việc phải đi lại nhiều giao tiếp nhiều à Cung tài và có sao Thiên Đồng người này dùng tiền đầu tư quay vòng vốn rất tốt và bản chất của người mà có sao thiên đồng khi mà người ta nhập một cung tài người ta hay dùng cái đồng tiền để làm Phước làm thiện làm phúc cái tiếp theo nữa là Thiên Đồng nhập về cung đô thì bạn bè lắm bạn nhiều bè và bạn cũng có mà bè cũng có bởi vì Thiên Đồng chủ V ăn chơi hưởng thụ cho nên là cái cách bạn bè của mình là cái cách rất là đa giảng tiếp theo nữa là Thiên Di mà có sao Thiên Đồng đó chính là cái số có thể xuất ngoại được cho nên là mệnh mà giáp Thái Âm giáp Thái Dương giáp Thiên Đồng hay thậm chí là tại Thiên Đồng chủ đó thì cái số người ta có thể đi xa xuất ngoại là cái chuyện hết sức bình thường tật mà có sao Thiên Đồng đó chính là cái sự cứu giải chính là cái sự cứu giải bởi vì Thiên Đồng là Phúc Tinh thế mà Thiên Đồng hạch Thủy thì nếu mà tật mà có sao thiên đồng thì chú ý cho điều là dễ bị bệnh dạ dày đùng ruột đấy

### STD-SRC-007 — Thiên Đồng / Không Kiếp / Điền / kinh doanh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_dong`, `thuy`, `phuc_tinh`, `dich_chuyen`, `huong_thu`, `tam_linh`, `thien_dong`, `khong_kiep`, `dien`, `kinh_doanh`, `bat_dong_san`

**Semantic queries:**
- Thiên Đồng / Không Kiếp / Điền / kinh doanh trong Sao Thiên Đồng trong Tử Vi nghĩa là gì?
- Cách luận Thiên Đồng / Không Kiếp / Điền / kinh doanh theo bài Sao Thiên Đồng trong Tử Vi
- Thiên Đồng / Không Kiếp / Điền / kinh doanh nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien dong thuy phuc tinh dich chuyen huong thu

**Transcript knowledge:**

vầ tiêu hóa thế tiếp theo nữa là cung Điền một cái sao thiên đồng thì người ta dễ phải chuyển nhà chuyển cửa dễ phải chuyển nhà chuyển cửa dễ phải mà không được ổn định về nhà cửa cho lắm đó chính là cái tổ hợp của sang Thiên Đồng bởi vì sang Thiên Đồng Nó thuộc chủ vị dịch cho nên là người mà Thiên Đồng thuộc vô cái tổ hợp về cung Điền thì dễ phải chuyển nhà chuyển cửa dặng ba lần mới yên hai cái cách này khi mà có cái Không Kiếp thủ vô cái tổ hợp mà cung Điền ấy thì khiến cho người ta sẽ là kinh doanh bất động sản giống kiểu ăn lốn non được môi giới được đấy thì Thiên Đồng thì bài Thiên Đồng đến đây là kết thúc thì bài tiếp theo thì chúng ta sẽ nhìn cứu về bộ sao khác
