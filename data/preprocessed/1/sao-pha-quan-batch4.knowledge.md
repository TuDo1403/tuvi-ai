---
title: "Sao Phá Quân trong Tử Vi"
source_file: "sao-pha-quan(1).txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
batch_id: "tu_vi_batch_4"
chunk_prefix: "PQN"
tags:
  - "tu_vi"
  - "chinh_tinh"
  - "pha_quan"
  - "sat_pha_tham"
  - "hao_bai"
  - "doi_moi"
---

# Sao Phá Quân trong Tử Vi

## Agent retrieval intent

- Luận Phá Quân như sao hao bại, đổi mới, đập cũ xây mới, hợp thời loạn/thời công nghệ.
- Tra Phá Quân đi với Không Kiếp, Ấn Cáo, Quốc Ấn, Phong Cáo.
- Luận Phá Quân nhập Mệnh, Phúc, Tật, Phu Thê, Quan.
- Nhận diện cách Phá Quân thành công và cách hao bại.

## Summary

Phá Quân là sao chủ hao bại, tổn hao, phá cũ xây mới và tư duy đổi mới. Người Phá Quân thường không chú ý tiểu tiết, thích cái lớn, hợp thời loạn và môi trường thay đổi mạnh. Khi đắc cách, nhất là trị được Không Kiếp, có thể tạo đột phá lớn; khi hãm hoặc sai vận, thành công dễ chỉ được một thời rồi hao tán.

## Normalized aliases

```json
{
  "Phá Quân": [
    "sao Phá Quân",
    "Phá",
    "hao bại",
    "đập cũ xây mới"
  ],
  "Phá Quân ngộ Không Kiếp": [
    "Phá Quân + Không Kiếp",
    "Phá Không Kiếp"
  ],
  "Sát Phá Tham": [
    "Thất Sát Phá Quân Tham Lang",
    "bộ Sát Phá Tham"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### PQN-001 — Bản chất Phá Quân: hao bại và đổi mới

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `dap_cu_xay_moi`

**Semantic queries:**

- Sao Phá Quân chủ về gì?
- Phá Quân vì sao chủ hao bại?
- Phá Quân có tư duy đổi mới không?

Phá Quân nghe chữ “phá” đã gợi hao bại, tổn hao và đập bỏ. Nhưng mặt hay của Phá Quân là tư duy đổi mới: thích đập cái cũ xây cái mới, thích thay đổi, thích cải cách và rất hợp những giai đoạn xã hội biến động. Đây là sao không hợp lối sống quá bình ổn, an phận hoặc bị bó trong khuôn cũ.

### PQN-002 — Hình dáng và phong cách Phá Quân

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `hinh_dang`, `vuong_ve`, `khong_tieu_tiet`

**Semantic queries:**

- Người có Phá Quân dáng hình ra sao?
- Phá Quân có vụng về không?
- Phá Quân có chú ý tiểu tiết không?

Bài giảng mô tả người Phá Quân thường có dáng to lớn, mập mạp, đầy đặn hoặc ít nhất không phải kiểu quá gọn gàng, chỉnh chu. Họ hay vụng về, đi đứng lệt quệt, tay chân không quá tinh tế, ít chăm chút tiểu tiết. Bù lại, họ thường nhìn vào việc lớn, hướng đến cái mới và không bị vướng quá nhiều vào vụn vặt.

### PQN-003 — Tính cách Phá Quân: khó chiều nhưng dễ nuôi

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `tinh_cach`, `ca_them_chong_chan`, `de_nuoi`

**Semantic queries:**

- Người Phá Quân có khó chiều không?
- Phá Quân cả thèm chóng chán nghĩa là gì?
- Phá Quân dễ nuôi nhưng khó ưa là sao?

Người Phá Quân có thể cả thèm chóng chán, khó ưa, khó chiều và khi đã bùng lên thì rất điên cuồng. Nhưng họ cũng dễ nuôi theo nghĩa không quá kén ăn, kén ngủ, kén điều kiện sống; ở đâu cũng xong, ăn gì cũng được. Cái khó của Phá Quân nằm ở nhịp thay đổi và cơn phá bỏ, không phải ở sự cầu kỳ vật chất nhỏ nhặt.

### PQN-004 — Phá Quân hợp thời loạn và thời đại mới

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `thoi_loan`, `cong_nghe`, `thoi_dai_4_0`, `vo_chinh_dieu`

**Semantic queries:**

- Phá Quân hợp thời loạn như thế nào?
- Phá Quân có hợp thời đại 4.0 không?
- Sát Phá Tham có hợp thời mới không?

Phá Quân hợp thời loạn, khủng hoảng, dịch bệnh, thị trường thay đổi và công nghệ mới vì họ dám nghĩ trước, dám xoay hướng và dám làm cái chưa ai làm. Bài giảng xem thời đại 4.0 là môi trường dễ cho Sát Phá Tham, Phá Quân và Mệnh Vô Chính Diệu phát triển nhanh hơn những mẫu người quá cố định.

### PQN-005 — Phá Quân ngộ Không Kiếp

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `khong_kiep`, `dac_dia`, `ham_dia`, `giau_co`

**Semantic queries:**

- Phá Quân gặp Không Kiếp có tốt không?
- Phá Quân trị Không Kiếp nghĩa là gì?
- Phá Quân Không Kiếp đắc địa và hãm địa khác nhau thế nào?

Phá Quân có khả năng trị và dùng Không Kiếp vì Phá như ông tướng cai quản được đám quân cướp. Nếu Phá Quân đắc địa gặp Không Kiếp, bài giảng đánh giá có thể kiếm tiền rất mạnh, thậm chí giàu bền và vừa giàu vừa thọ khi cách cục vững. Nếu hãm địa, thành công có thể chỉ được thời gian đầu rồi hao bại, mất hết hoặc phải trả giá nặng.

### PQN-006 — Phá Quân và ly hương tổ nghiệp

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `ly_huong`, `phuc_duc`, `dong_ho`, `xa_que`

**Semantic queries:**

- Phá Quân nhập Mệnh có ly hương không?
- Phá Quân ở Phúc Đức luận dòng họ thế nào?
- Phá Quân có làm anh em mỗi người một nơi không?

Phá Quân nhập Mệnh thường là số ly hương tổ nghiệp, không ở mãi nơi phát tích ban đầu. Nếu Phá Quân nhập cung Phúc, bài giảng cho rằng anh em trong họ dễ mỗi người một nơi, dòng họ phân tán, không tụ lại một hướng. Đây là biểu hiện của tính phá, tán và dịch chuyển của Phá Quân.

### PQN-007 — Phá Quân nhập Tật và Phu Thê

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `tat_ach`, `phu_the`, `da_lieu`, `benh_ngoai_da`, `phuong_xa`

**Semantic queries:**

- Phá Quân nhập Tật Ách có bệnh gì?
- Phá Quân nhập Phu Thê lấy người xa quê không?
- Phá Quân có liên quan da liễu không?

Phá Quân nhập Tật Ách được bài giảng liên hệ đến bệnh ngoài da, mụn nhọt, rôm sảy, đậu mùa/da liễu. Nhập Phu Thê thường báo phối ngẫu phương xa, xa quê cách quán hoặc đời sống vợ chồng có giai đoạn xa cách, công tác, cách sông cách đò. Khi luận cần phối thêm sao hôn nhân và vận hạn.

### PQN-008 — Phá Quân, Ấn Cáo và nghề nghiệp

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `quoc_an`, `phong_cao`, `luc_luong_vu_trang`, `cong_an`, `canh_sat`, `design`

**Semantic queries:**

- Phá Quân đi với Ấn Cáo làm nghề gì?
- Phá Quân có hợp lực lượng vũ trang không?
- Phá Quân có hợp design đồ họa không?

Khi Phá Quân đi cùng các bộ Ấn, Cáo, Quốc Ấn, Phong Cáo, bài giảng liên hệ đến lực lượng vũ trang, công an, cảnh sát hoặc môi trường có kỷ luật và quyền lệnh. Thời hiện đại, Phá Quân cũng hợp thiết kế, đồ họa, design, các nghề cần phá bỏ cái cũ để tạo cái mới.

### PQN-009 — Nguyên tắc luận Phá Quân: giảm hao bại

**Source type:** `curated_summary`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `nguyen_tac_luan`, `quan_tri_rui_ro`, `van_han`

**Semantic queries:**

- Luận Phá Quân cần tránh điều gì?
- Học Tử Vi để giảm hao bại Phá Quân thế nào?
- Phá Quân có tránh được hao bại không?

Phá Quân khó tránh hoàn toàn tính hao bại, nhưng học Tử Vi là để giảm thiểu hao bại. Nếu biết vận, biết đắc/hãm, biết lúc nào nên mở rộng và lúc nào nên giữ, người Phá Quân có thể dùng tính đổi mới để thành công thay vì để nó phá sản nghiệp. Luận Phá Quân phải luôn kèm câu hỏi: phá để xây hay phá để mất?

## Normalized transcript chunks

### PQN-SRC-001 — Phá Quân / Mệnh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `menh`, `tat_ach`

**Semantic queries:**

- Phá Quân / Mệnh trong Sao Phá Quân trong Tử Vi nghĩa là gì?
- Cách luận Phá Quân / Mệnh theo bài Sao Phá Quân trong Tử Vi
- Phá Quân / Mệnh nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh pha quan sat pha tham hao bai doi moi

**Transcript knowledge:**

à tiếp theo mình sẽ đến Sao Là Sao tiếp theo sao phá quân sao phá quân thì các bạn hiểu rằng phá quân nghe cái từ phá quân phá là Hào B phá phá quân chính là Hào b cho nên đầu tiên này Vũ ho này chủ về này chủ về hao bại tổn ao đầu tiên nhá mệnh có sao phá quô bệnh về dáng hình này là người to lớn mập mạ đậy Đà Tại sao á mẫu người mà đàn bà phụ nữ á mà có sao phá quân thì chưa chắc đã mập mạc đãy Đà đâu nhưng mà người ta cũng nhỏ nhắn cũng xinh sán thế nhưng mà người có sao phá quân thì các bạn để ý người ta không bao giờ cọn gà mà thay vì đó là cái sự ng phứa ít ít sự vọn gàng ít sự chỉnh chu nhẹ nhàng thế người sao phá quân thì đi là hay giống kiểu lệt quẹt dép hay lệt quẹt tay chân đánh lung tung như thế này này Đấy là người có sao phá sao phá quân người ta không có để ý nhiều với cái sự vào cho nên là người có sao phá quân thì người ta thường thường là người ta chú ý đến cái lớn chức người ta lại rất ít khi sửa cho mình bản thân bản thân của họ nh cứ vụng vng đó chính là cái người sao phá Quân cho nên là người ta sao phá quân người ta thiếu đ cái sự quọ cả thiếu đ cái sự tiểu Chu là cái người mà cái sao phá quân này phá quân chủ về hao bại thế cho nên là người cái sao phá quân thì người ta có cái sự tư duy đổi mới sự tư duy đổi mới rất thích rất thích là đập đi xây lại đập cái cũ xây lại cái mới là người có sao phá quân luôn luôn thay đổi luôn luôn Tư duy và người có sao phá Quân á thì rất thích hợp Thời Loạn Ví dụ như ông phá quân này mà bảo ông ở nhà ông ở nhà là chết hà tiết dở hay là người đàn bào có sao Bá con ở nhà là hỏng rồi đấy bởi vì là nó không đúng với cái cái mệnh Cái mệnh cách của người ta thế cho là người có SA Bá Quân là cái sự thay đổi s t Duy cái sự đổi mới của người ta thích hợp với cái thời loạn ở trong cái thời loạn lạc ví dụ trong thời kỳ dịch covid này này người có sao phá quân Thậm chí có thể là đi trước thời tại suy nghĩ trước và nhập rất là nhiều nước rửa tay này thậm chí là giàu có thì nhập các cái nước rửa tay hay là khẩu trang hay là Thậm chí người ta làm cả một cái xưởng sản xuất khẩu trang ngay trong khi mùa dịch chốm đở và người ta phát triển lên từ đó phát triển đ từ đó Chứ người ta không phải là một cái kẻ Mà làm nhẹ nhàng thừ từ từ đi lên ở trong thầy Bình không phá quân luôn luôn thích cái gì đó loạn làm luôn luôn thích

### PQN-SRC-002 — Phá Quân / Không Kiếp / Mệnh

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `menh`, `phuc`, `tat_ach`, `huynh_de`, `van_han`, `khong_kiep`

**Semantic queries:**

- Phá Quân / Không Kiếp / Mệnh trong Sao Phá Quân trong Tử Vi nghĩa là gì?
- Cách luận Phá Quân / Không Kiếp / Mệnh theo bài Sao Phá Quân trong Tử Vi
- Phá Quân / Không Kiếp / Mệnh nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh pha quan sat pha tham hao bai doi moi

**Transcript knowledge:**

gì đó thay đổi và thch thích cái gì đó bội mới và đến cả cái hình dáng mọ người của sao phá quân cái tính cách người sao phá quân thì người ta cũng như vậy người có sao phá phá quân thì luô kểu có thể là cả thèm trongng trạ bả thèm chóng trạ là người có SA bác Quân khó ưa khó chiều lắm là người sao Bá Quân nhưng mà lại rất là dễ nuôi rất là dễ nuôi người sao Bá Quân thì lại dễ dễ nuôi bởi vì sao Bởi vì người ta không để ý đến các cái vục vặt ăn cái gì cũng được ngủ chỗ nào cũng xong đấy Ở thế nào cũng được là cái tổ hợp sao hó quân này Cho nên là người Sa quân khá là dễ luôn người ta không bao giờ để ý cái vùng vặt đâu nhưng mà người có trang phá quân thì người ta khi mà người ta điên cuồng lên người ta điên cuồng khủng khiếp điên cuồng khủng khiếp và người ta có những cái tư duy đổi mới đặc biệt khi khi phá qu mà ngộ không kếp cộng với không kếp nhá phá là Ngộ Không kếp thì giàu có vô địch ch Hạ bởi vì sao Bởi vì không tiếp nó chính là cái bản lĩnh cái sự điên cuồng tức là thằng Pháng quân này này nó cai quản được và nó dùng được cái thằng khung kiếp này nó giống có thể là một cái ông tướng ấ ông tướng cướp á mà ông cai quản được cái đám lâu la đấy thì là bạn các bạn C hiểu đơn giản là như vậy thế nên là vận hại kể cả vận nhá bản mệnh mình đấy mà mình nh cái vận mà đến cái phá vân Ngộ Không kiếp nhá Thì mình cũng đến cái vật mình cũng kiếm được tiền nhưng mà nếu mà phá đắc địa phá mà đắc địa á thì sẽ làm cho người ta giàu bền cưỡng hơn nếu như mà hãm địa thì được thời một thời gian đầu thôi còn sau này sẽ là mất hết sẽ nm mất hết hao bạn nếu mà hãng địa này là dễ là sẽ hao bạn thế nên là học tử Duy để sao để biết được để biết được để giảm Chiểu cái hao bại đô Mình chưa bao giờ nói là không thể hao bại nhưng mà giảm thiểu cái hao bại này đi đấy các bạn hiểu rõ như vậy nhá chứ còn nếu như tác điện rất là tốt đặc biệt mệnh mà có phá Quân không kiếp và đáp Địa thì vừa giàu vừa vừa Thọ vừa giàu vừa thỏ đấy cho nên là phá Quân nó trị không kiếp là như vậy bởi vì nó hành thủy nó chị độ thành mấy thằng hành hỏa này ông tướng nó chị bọn cước phá quân mà người mà có pho phá quân khi nhập và bản bệnh số là phải ly hương tổ nghiệp số là phải Ly Hương phúc mà có sao phá quân cung phúc mà có sao phá quân thì anh em trong gia đình mỗi người một nơi m cũng là một hướng dòng

### PQN-SRC-003 — Phá Quân / Mệnh / Phu Thê / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `menh`, `phu_the`, `dien`, `tat_ach`, `van_han`, `tham_lang`

**Semantic queries:**

- Phá Quân / Mệnh / Phu Thê / Quan trong Sao Phá Quân trong Tử Vi nghĩa là gì?
- Cách luận Phá Quân / Mệnh / Phu Thê / Quan theo bài Sao Phá Quân trong Tử Vi
- Phá Quân / Mệnh / Phu Thê / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh pha quan sat pha tham hao bai doi moi

**Transcript knowledge:**

Ngọ nó đi tá nó không ở mình không ở cùng cái nơi mà mình phát tích ra đâu à tiếp theo nữ là khi mà sao Bá Quân á mà nhập vô cái tổ h cụ tẩn người này dễ mắc bệnh đậu mùa dễ mắc bệnh người ngoài da da liễu về mụn nhọt rung sảy nở về đan đấy các bệnh động mùa là lưu ý sao phá quân tiếp theo nữa là sa phá quân khi nhập vào đất Phu Thê thì lấy vợ hay lấy chồng là toàn người phương xa xa quê cách quán cách sông cách cách sông cách nữ cách đò cách trăm qu bõ cách qua là phả phải thế mà tổ hợp và cung phu thê nhập một khung phu thê đấy thì các bạn phải hiểu rõ ràng là mình với người chồng là hoặc là người vợ sẽ thường phải sai nhau ví dụ một người làm Quân Độ một người làm làm công việc ở nhà thì chồng C phải đi công tác sang ngày đó là cái cẩu hợp V cung phu thê này C dễ l như vậy nhá Nếu như mà phá quân mà đi cùng các cái tổ hợp về sao về ấn cáo phòng cáo các thứ Quốc ấn thì người này lại rất dễ làm trong lực lượng vũ trang công quan cảnh sát tất nhiên người có SA Quân bây giờ có thể làm des design này thiết kế này về đồ hỏa Bởi vì người ta có Hưng Duy đập đập cái cũ đi và xây cái mới lên cho nên là người có SA phá quân rất thích hợp ở các cái thời đại mới cho nên là mình vẫn muốn muốn nói với các bạn rằng ở cái thời đại 4.0 là cái thời đại của mẫu người phạt làng tá quân và mệnh vô bệnh vữ Diệu là không có tiếnh tinh thì ba con sao này là ba con sao mà của mẫu người thành công trong thời đại mới thời đại 40 th đặt của công nghệ Đấy tức là đó là cái sự tư duy thôi còn ngày xưa ngày xưa cách đây Trăm Năm chẳng hạn đó là cái mẫu người cái thời đại c viến thì đó là cái mẫu người lúc lên ngôi của những người tử phủ Vũ Tướng còn thời bây giờ phải là thời của sát phá và mệnh vô Chính rệu à tham Lang phá Quân và mệnh vô chính triệu thì các bạn phải lưu ý cái điều đó mỗi thời nó sẽ mỗi khác mỗi thời nó sẽ mỗi cái thời đại tiếp cận với nhau tức ở người tử V tữ trong thời đại này vẫn giàu gó như thường thế nhưng mà để mà thành công để mà nhanh phát triển để mà ổn định ngay những Thời đại bây giờ ta cảm giác là sinh ra phát là người ta rất là là ok người ta rất là happy và người ta có cái sự con connect với cái mù trưởng rất là tốt rất là hòa phiện thì đo được ba cái mẫu người này còn tất nhiên là các cái mệnh cách khác thì chúng ta vẫn vẫn vẫn thành công nhưng mà không không

### PQN-SRC-004 — Hỏa Tinh / Phá Quân / Tài

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`, `tai`, `thien_di`, `linh_hoa`, `xương_khúc`

**Semantic queries:**

- Hỏa Tinh / Phá Quân / Tài trong Sao Phá Quân trong Tử Vi nghĩa là gì?
- Cách luận Hỏa Tinh / Phá Quân / Tài theo bài Sao Phá Quân trong Tử Vi
- Hỏa Tinh / Phá Quân / Tài nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh pha quan sat pha tham hao bai doi moi

**Transcript knowledge:**

vằng với ba cái l này đâu tiếp theo nữa là sao phá quân nhá mà đi cùng đi Vào các cái tổ hợp của khung kim chi này thì cái này thì đi ra ngoài thì người ta dễ xốc loại dễ phải đi xa làm ăn và người ta Khá vất vả đấy tiếp theo nữa là đi cùng với sao vào cái tổ hộ tài thì cái người này là không giữ được đồng tiền nhiều đâu không giữ đồng tiền nhiều và cung tài thì thì gần như là rất là kém Bởi vì cái Tộ hợp mà phá mà đi cùng với tài là cái sự hao bại rồi và đặc biệt các bạn lưu ý cho mình nhá phá quân thì rất thích khung khiếp rất thích hỏa tinh cũng ấn cũng quo cũng rất là đẹp thế nhưng mà một bộ sao không hề đẹp một chút nào đó chính là văn xương Văn Khúc khi phá quân đi cùng V Văn Xương Văn khúc nhá Cực kỳ xấu kém lắm phá mà đi cùng Văn Xương Văn khúc này là cái số này vất vả này mệt mỏi trong đầu óc này và cứ long đong lần đận mãi không trôi không bao giờ ổn định được s h chính là cái sự tư tưởng sự tư duy chứ người có phá quân thì nó là thuộc hành võ Nó thuộc về võ cách văn sư Văn Khúc nó chính là cái sự về văn chươ về nghịch thuật thế cho nên là người có Văn Xương Văn khúc mà hộ phá Quân vẫ nó sự đấu tranh võ không xong Mà Văn cũng không xong sau Văn Võ đều đều đều sai lầm thế cho nên là người có phá con ngộ Văn Xương Văn khúc á thì cái số này là cái số vất vả và cái số vất bả làm cái gì cũng hỏng làm cái gì cũng cũng không thành Cứ mỗi thứ được một tí vàng số này cứ Long Đông đ đật mãi không thôi tìm mãi nghề nghiệp của mình tìm mãi cái cái bản ngã của mình không được đấy chính là cái tổ hộ của Văn sương Văn Khúc Cho nên là người mà có văn sươ văn khúc kể cả đát địa ngộ cái sao phá Quân học giỏi An chẽ Đạ dùng được đấy học giỏi An t các Đạ dùng được đâu đấy đấy là về cái tổ hợ của của của sao phá quân Nhưng nếu như mà phá đi cùng với vũ khúc phá quân thì Các cụ bảo rồi vũ phá thì đông thành cây bạn cho nên là người có vũ khá thì người ta cứ chơi vơi chơi vơi giữ dòng đời ấ chơi vơi giữ dòng đời á Làm một chút thì lại lại thất bại mà cuộc sống nó cứ lên lên xuống xuống nó hình xin nó không có cái sự ổn định và nó luôn luôn có một cái gì nó chán Đản hơi bất mãn với người vụ phán à người mà có sao đẹp chất phải là phá quân cư về hai cung Tí ngọ Đây là cách mà phá á quân nhập miếu anh Tinh nhập miếu đấy kh đàn ông rất là đặc cấp rất là quân tử đàn bà cũng như

### PQN-SRC-005 — Phá Quân

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `pha_quan`, `sat_pha_tham`, `hao_bai`, `doi_moi`

**Semantic queries:**

- Phá Quân trong Sao Phá Quân trong Tử Vi nghĩa là gì?
- Cách luận Phá Quân theo bài Sao Phá Quân trong Tử Vi
- Phá Quân nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh pha quan sat pha tham hao bai doi moi

**Transcript knowledge:**

vậy trệ nghĩa vô cùng phá quân mà đi vào hai nơi thì Tuất thì cái mẫu này mẫu người này là cái mẫu người lươn lẹo đấy thích cái lợi ích tham V bản thân luôn luôn là là đề cao lợi ích nhìn đâu lợi ích thì mới chơi không thì thôi cho nên là phá thìm Tuất thì không hay phá mà phá dần thân là phá hãng địa ở hai con người b thân thì người này là cái người Hiếu Lễ nhàc đấy là cái sự tử tế nhẹ nhàng thôi chứ không có người đơn giản không có vấn đề gì nhá các bạn lưu ý cho mình những cái vấn đề đó
