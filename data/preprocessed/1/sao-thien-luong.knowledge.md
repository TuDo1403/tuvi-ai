---
title: "Sao Thiên Lương trong Tử Vi"
source_file: "sao-thien-luong.txt"
domain: "tu_vi"
document_type: "agent_readable_knowledge_base"
semantic_search_ready: true
converted_at: "2026-06-08"
chunk_prefix: "STL"
tags:
  - "tu_vi"
  - "chinh_tinh"
  - "sao_thien_luong"
  - "moc"
  - "am_tinh"
  - "tho_tinh"
  - "phuoc_thien"
  - "on_dinh"
---

# Sao Thiên Lương trong Tử Vi

## Agent retrieval intent

- Luận bản chất Thiên Lương: phúc thiện, thọ, che chở, ổn định.
- Tra nghề nghiệp hợp Thiên Lương.
- Luận vận hạn Thiên Lương và Thiên Lương nhập 12 cung.
- Nhận diện khi Thiên Lương bị phá cách/hãm địa.

## Summary

Thiên Lương thuộc Mộc, là Ấm tinh, Thọ tinh, chủ phước thiện, bao bọc, cứu giúp, ổn định, chậm, cổ điển và ít thay đổi. Bài giảng nêu hình dáng, tính cách, nghề nghiệp, vận hạn, nhập cung và trường hợp Thiên Lương bị phá cách bởi Đào Hoa/Thiên Không/Hóa Kỵ/Không Kiếp.

## Normalized aliases

```json
{
  "Thiên Lương": [
    "sao Thiên Lương",
    "Lương",
    "Ấm tinh",
    "Thọ tinh"
  ],
  "Ấm tinh": [
    "che chở",
    "bao bọc",
    "phước thiện"
  ],
  "Thọ tinh": [
    "tuổi thọ",
    "nhàn thọ",
    "thọ ấm"
  ],
  "Thiên Lương Nguyệt Đức": [
    "một là đạo sĩ hai là tăng nhân",
    "dễ tiếp cận đạo Phật"
  ]
}
```

## RAG usage rules

- Prefer `source_type = curated_summary` chunks for concise answers.
- Use `source_type = normalized_transcript_chunk` chunks for recall, examples, wording, and details not captured in curated summaries.
- Do not treat one sao/cung as deterministic. Combine chính tinh, phụ tinh, sát tinh, cát tinh, cung, tam hợp, đại vận/tiểu hạn and real-world context.
- For sensitive predictions, phrase as tendency/risk and give practical interpretation instead of absolute fate.

## Curated semantic chunks

### STL-001 — Bản chất Thiên Lương: Ấm tinh và Thọ tinh

**Source type:** `curated_summary`  
**Tags:** `thien_luong`, `am_tinh`, `tho_tinh`, `phuoc_thien`, `moc`

**Semantic queries:**
- Sao Thiên Lương chủ về gì?
- Thiên Lương là Ấm tinh nghĩa là gì?
- Thiên Lương có chủ thọ không?

Thiên Lương thuộc hành Mộc, chủ Ấm tinh và Thọ tinh. Ấm tinh nghĩa là sự bao bọc, che chở, phước thiện; Thọ tinh nghĩa là tăng tuổi thọ, nhàn thọ, ít yểu nếu không bị sát tinh phá mạnh. Người có Thiên Lương thường có tâm tốt, thích giúp người, thiên về cứu giúp, giáo dục, chữa lành hoặc làm việc phước thiện.

### STL-002 — Hình dáng và khí chất Thiên Lương

**Source type:** `curated_summary`  
**Tags:** `thien_luong`, `hinh_dang`, `co_hu`, `tram`, `hoai_co`

**Semantic queries:**
- Người Thiên Lương dáng hình ra sao?
- Thiên Lương có già trước tuổi không?
- Thiên Lương có cổ hủ không?

Người Thiên Lương thường có khí già dặn, hơi già trước tuổi, mặt vuông, có nếp nhăn, dáng dày/đậm người nếu Thiên Lương miếu vượng. Tính cách trầm, cổ hủ, ăn mặc kém thời thượng, không quá để ý hình thức. Họ thích yên tĩnh, ổn định, ít thích sô bồ, ít thích thay đổi nhà cửa, phong cách, môi trường hoặc quy trình đã quen.

### STL-003 — Tính cách: trung thành, chăm chỉ, ít thay đổi

**Source type:** `curated_summary`  
**Tags:** `thien_luong`, `trung_thanh`, `cham_chi`, `on_dinh`

**Semantic queries:**
- Thiên Lương có trung thành không?
- Người Thiên Lương làm việc ra sao?
- Vì sao Thiên Lương hợp việc ổn định?

Thiên Lương là mẫu người cần cù, chịu khó, nhẹ nhàng, trung thành, làm tốt trong môi trường đã có khuôn mẫu. Họ không thích các việc quá sáng tạo, biến động mạnh hoặc thay đổi liên tục. Chính sự ổn định, tử tế và chăm chỉ khiến người Thiên Lương dễ được trọng dụng trong tổ chức.

### STL-004 — Nghề nghiệp hợp Thiên Lương

**Source type:** `curated_summary`  
**Tags:** `thien_luong`, `nghe_nghiep`, `bac_si`, `su_pham`, `duoc_si`, `cong_nghe`

**Semantic queries:**
- Thiên Lương hợp nghề gì?
- Thiên Lương có làm bác sĩ giáo viên được không?
- Thiên Lương hợp công nghệ kỹ thuật không?

Thiên Lương hợp các nghề cứu giúp và chăm sóc người đời như bác sĩ, dược sĩ, y tế, sư phạm, giáo dục, đào tạo. Ngoài ra có thể hợp công nghệ thông tin, kỹ thuật, cơ khí, tự động hóa khi công việc cần tỉ mỉ, chăm chút, quy trình rõ. Với nữ mệnh, Thiên Lương cũng hợp ngân hàng, sổ sách, giấy tờ, thư ký/trợ lý cho lãnh đạo lớn.

### STL-005 — Vận Thiên Lương: ổn định và giác ngộ

**Source type:** `curated_summary`  
**Tags:** `thien_luong`, `van_han`, `on_dinh`, `giac_ngo`, `tam_linh`

**Semantic queries:**
- Vận đến Thiên Lương có biến động không?
- Vận Thiên Lương có tâm linh không?
- Đại vận Thiên Lương luận thế nào?

Vận đến Thiên Lương thường là vận ổn định, ít biến động lớn, không thiên về luân chuyển mạnh. Đây cũng là vận giác ngộ: dễ quan tâm đạo Phật, tôn giáo, tâm linh, thờ cúng, báo hiếu cha mẹ. Nếu không bị sát tinh phá mạnh, vận Thiên Lương ít gây hạn lớn.

### STL-006 — Thiên Lương nhập cung

**Source type:** `curated_summary`  
**Tags:** `thien_luong_nhap_cung`, `phu_mau`, `phuc`, `dien`, `tat`, `phu_the`, `tu_tuc`

**Semantic queries:**
- Thiên Lương nhập cung Phụ Mẫu nghĩa là gì?
- Thiên Lương nhập Phúc Điền Tật ra sao?
- Thiên Lương nhập Phu Thê Tử Tức thế nào?

Thiên Lương nhập Tử thì con cái hiền lành, tử tế. Nhập Phu Thê thì phối ngẫu nhẹ nhàng, điềm đạm. Nhập Tài là muốn dùng tiền làm thiện/cúng dường; nhập Quan là nghề nghiệp dùng tâm; nhập Nô là bạn bè có người giúp đỡ. Nhập Phụ Mẫu là cách Thọ Ấm triều cương, cha mẹ thọ. Nhập Tật là cứu giải. Nhập Điền cho phong cách nhà hoài cổ, thích nhà gỗ/nhà ba gian/mái ngói hơn kiểu quá hiện đại. Nhập Phúc giúp dòng họ nhiều người thọ, nhiều người làm thầy/đào tạo.

### STL-007 — Thiên Lương bị phá cách

**Source type:** `curated_summary`  
**Tags:** `thien_luong`, `ham_dia`, `dao_hoa`, `thien_khong`, `hoa_ky`, `khong_kiep`

**Semantic queries:**
- Thiên Lương xấu khi nào?
- Thiên Lương hãm địa gặp Đào Hoa Thiên Không ra sao?
- Thiên Lương ở Tị có thực dụng không?

Thiên Lương xấu khi hãm địa và đi cùng Đào Hoa, Thiên Không, Hóa Kỵ, Không Kiếp hoặc các bộ biến chất. Khi đó từ phước thiện có thể chuyển thành thực dụng, thậm chí dùng sắc đẹp/thân thể đổi tiền bạc theo bài giảng. Thiên Lương ở Tị được nhấn mạnh là dễ thực dụng vì Mộc vào đất Hỏa; nếu thêm Đào Hồng Thiên Không càng cần thận trọng.

### STL-008 — Thiên Lương ưa vòng nào

**Source type:** `curated_summary`  
**Tags:** `thien_luong`, `am_long_truc`, `vong_thai_tue`, `dao_khong_sat`

**Semantic queries:**
- Thiên Lương ưa Âm Long Trực không?
- Thiên Lương có hợp vòng Thái Tuế không?
- Thiên Lương có ưa Đào Không Sát không?

Bài giảng cho rằng Thiên Lương ưa Âm Long Trực và vòng Thái Tuế hơn, vì hợp tính thiện, ổn định, tử tế, chính danh. Tác giả không đánh giá cao Thiên Lương đi với Đào Không Sát, nhất là khi có Đào Hồng/Thiên Không làm đổi bản chất của sao.

## Normalized source chunks

Các chunk bên dưới giữ lại transcript đã làm sạch nhẹ để tăng recall cho semantic search. Chúng không thay thế phần curated ở trên.

### STL-SRC-001 — Thiên Lương

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_luong`, `moc`, `am_tinh`, `tho_tinh`, `phuoc_thien`, `on_dinh`, `thien_luong`

**Semantic queries:**
- Thiên Lương trong Sao Thiên Lương trong Tử Vi nghĩa là gì?
- Cách luận Thiên Lương theo bài Sao Thiên Lương trong Tử Vi
- Thiên Lương nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien luong moc am tinh tho tinh phuoc thien

**Transcript knowledge:**

à tiếp theo thì chúng ta lẽ học ấy sao thiên lương sao thiên lương sao Thiên Lương đấy thì nhìn thấy sao Thiên Lương thì các bạn hiểu ra ngày đương đương Thiện thế như vậy Đầu thiên là hình ngũ hành có thuộc mộu cũ Nó thuộc MC thế tiếp theo nữa là sao Thiên Lương cũng annh thộc MC thứ hai nữa là chủ về ấn tinh Thọ này Thọ tinh ấm tinh tinh nghĩa là bao bọc á sự Phước Thiện bao bọc che chở đó chính là là về sao Thiên Lương đầu thiên là về hình giá người V sau Thiên Lương thì người ta hơi già trước tui một tị cái Phương thướng là hơi già đấy người này cũng là mặc sẽ vuông mặc vuông đấy nhiều mặt sẽ nhiều nếp nhan nhiều nếp nhăn đấy nh nhất răn người thì đầu thiên là cũng cũng dày cũng sẽ dày dày người nếu mà Thiên Lương nó nh dày dày người Nó sẽ thay đổi khi mà mà mà nó đi cùng các cái bộ sao khác nhá ví dụ là đi cùng cái sao thiên thái dương nó sẽ thân mỏng người gầy à Nó mà đi cùng với cái tổ hợp mà thái dương thì bảo bảo người thôi nhưng mà Thiên Lương mà miếu Vượng thì thường thường như vậy nó sẽ đậm đậm người một chút à tiếp theo nữa là người có SA thiên đương về về tính cách thì nó sẽ là hơi hơ cổ hủ hơi cổ hủ đấy là cái tổ hợp mọ người sao sao Thiên Lương Người ta mang cái phong cách là hơi già già già Dạ già dạng ăn mặc thì ăn mặt thì sẽ sẽ kém cái sự thời thượng ăn mặt thì sẽ kém cái sự thời thượng không để ý nhiều Đế Ăn mặt không Tức là cái tổ hợp mà người cái sao Thiên Lương này người có sao Thiên Lương thì người ta trầm người ta trầm không thích này về tâm tính người sao thiên đương thì khá là tốt khá là tốt đẹp thích làm thiện cho nên là bản chất là người ta bảo rồi

### STL-SRC-002 — Thiên Lương / Thiên Quan / Thiên Phúc / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_luong`, `moc`, `am_tinh`, `tho_tinh`, `phuoc_thien`, `on_dinh`, `thien_luong`, `thien_quan`, `thien_phuc`, `menh`, `quan`, `phuc`

**Semantic queries:**
- Thiên Lương / Thiên Quan / Thiên Phúc / Quan trong Sao Thiên Lương trong Tử Vi nghĩa là gì?
- Cách luận Thiên Lương / Thiên Quan / Thiên Phúc / Quan theo bài Sao Thiên Lương trong Tử Vi
- Thiên Lương / Thiên Quan / Thiên Phúc / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien luong moc am tinh tho tinh phuoc thien

**Transcript knowledge:**

Thiên Lương Nguyệt Đức chiếu kề một là đạo sĩ hai là tăng nhân tổ hợp của sao Thiên Đương mà có Nguyệt Đức Thiên Đức Thiên Quan Thiên Phúc nhập vô thì người ta rất là dễ tiếp cận với Đạo Phật đạo phật bản mệnh mà có sao Thiên Lương thì người ta dễ làm những cái nghề như bác sĩ bác sĩ này sư phạm đấy sư phạm dược sị dược chị những người mà cứu giúp người đời ấ trong các chuyên môn cho cácc đào tạo thì người công nghệ người thiên vương có thể học những cái ngành về công ngông tin đấy về các cái lĩnh vực về kỹ thuật như Cơ khí Cơ khí về tựng hóa bởi vì những ngành nghề này á nó cần sự tỉ mỉ nó cần sự tỉ mỉ này chăm chút thế cho nên là người thêm lương rất hợp rất hợp à người Thiêm lương thì không thích thích cái sự sô bồ không thích sô bồ không thích s bồ lắng đâu thế cho nên là bả Dất của người có sao Thiên Lương á thì người ta thích cái sự yên tĩnh như mấy ông già thanh niên mà có sao thiên lương Nhìn giống già lắm giống già vô cùng đấy rất là cho nên là người có sao thiên Lương nhưng mà bản chất của người sa th lương thì người ta không có không có update được cái mới không update được cái mới các bạn phả hiểu không update được ít cái ít cái gọi là cái thay đổi thế cho nên là bả giấp người sao thiên đương thì người ta thích làm những cái công việc nó đã đã dập khôn đã dập khôn rồi Chứ người ta không thích những cái công việc nó mang tầng sáng khả thay đổi thay đổi nhiều ta không thích người ta thích này quá nhá người th Lư thì không thích thay đổi nhà cửa không thích thay đổi phó cách không thích thí thay đổi bất kỳ một cái gì ít cái sự thay đổi thế cho nên là cứ một cái gì đó mà người ta đã quen rồi

### STL-SRC-003 — Thiên Lương / Phu Thê / Tài / Quan

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_luong`, `moc`, `am_tinh`, `tho_tinh`, `phuoc_thien`, `on_dinh`, `thien_luong`, `menh`, `tai`, `quan`, `phu_the`, `van_han`

**Semantic queries:**
- Thiên Lương / Phu Thê / Tài / Quan trong Sao Thiên Lương trong Tử Vi nghĩa là gì?
- Cách luận Thiên Lương / Phu Thê / Tài / Quan theo bài Sao Thiên Lương trong Tử Vi
- Thiên Lương / Phu Thê / Tài / Quan nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien luong moc am tinh tho tinh phuoc thien

**Transcript knowledge:**

thì người ta rất là ít khi thay đổi cho nên là người sao Thiên Lương gì nếu mà những ai mà đang làm chủ á thì thuê những cái người sao thê lương Người ta làm rất tốt Bởi vì người ta Trung Thành rất cao thế cho nên là chính vì cái sự nhiệt thành chính vì cái sự trung thành chính sự chăm chỉ chịu khó cần cù nhẹ nhàng của người cái sao thê lương thì người qu sao Thiên Lương lại rất được người khác thích phải trọng rộ đấy thích người khác thích trậm dụng thì chính cái này cũng là cái cách mà người sao thiên lương đi lên đấy Sao Thiên Đương đi lên tất nhiên á là người sao Thiên Lương thì luôn luôn muốn giúp đỡ người khác cái tính Thiện người ta ra lớn rất nhẹ nhàng tù tốn thế cho nên là bản chất của những người đàn bà có sao Thiên Lương á thường thường là người ta được cái cách nhàc ít cái sự Lam Bộ ít cái sự vất vả đấy người có sao thiên bên trong trăm trong con gái nă phụ nữ thì có thể làm những cái nghề liên quan đến ngân hàng sổ sách liên quan đến giấy tờ thư ký trợ lý ch đạo lớn là người có sao th lương này rất là tốt chứ còn để nói về những cái ngành nghề như marketing như sản xuất nội dung sáng tạo nội dung người sao Thiên Lương Nó là một cái thứ mà người ta không không phải thấy mạnh người ta tất nhiên là sẽ làm được nhưng mà không phải thấy mạnh tiếp theo là khi mà Thiên Lương mà đi vào vận đi vào hạ thì cái vận vận này nó là cái sự ổn định nó không phải là cái sự thay đổi quá nhiều nó cũng không phải là một cái gì đó mà khiến cho người ta phải phải luân Lâm chuyển người ta không vào vận Thiên Lương luôn luôn là sự ổn định và vận Thiên Lương nó chính là cái vận giác ngộ nó thích tìm hiểu về đạo phật Thích tìm hiểu về tôn giáo đó là cái vận C sao Thiên Lương này nó ít cái sự thay đổi trong cái vận có sao Thiên Lương ít cái biến động lớn ở trong cái sận sao thiên lương Thiên Lương mà nhập về cung tử thì con cái cũng rất là là hiền lành tử tế nhập vô tổ hầu cung Phu Thê cung Phu Thê thì cái bản chất người khối ngẫu của mình rất nhẹ nhàng rất điềm Đạ mệnh tài quan V sao Thiên Lương thì bản chất là người ta luôn luôn muốn dùng làm việc phước thiện nhập một cung tài

### STL-SRC-004 — Thiên Lương / Điền / Quan / Phụ Mẫu

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_luong`, `moc`, `am_tinh`, `tho_tinh`, `phuoc_thien`, `on_dinh`, `thien_luong`, `menh`, `quan`, `phu_mau`, `dien`, `huynh_de`

**Semantic queries:**
- Thiên Lương / Điền / Quan / Phụ Mẫu trong Sao Thiên Lương trong Tử Vi nghĩa là gì?
- Cách luận Thiên Lương / Điền / Quan / Phụ Mẫu theo bài Sao Thiên Lương trong Tử Vi
- Thiên Lương / Điền / Quan / Phụ Mẫu nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien luong moc am tinh tho tinh phuoc thien

**Transcript knowledge:**

muốn dùng tiền để giường hoa C Phật làm những điều tốt nhập một cung quan thì những cái ngành nghề người ta đam mê Người ta dùng cái tâm của người ta và tất nhiên là bản mệnh thì mình vừa nói rồi nhập con tổ cung mô thì bạn bè cũng lắm cái kẻ mà người ta thể giúp đỡ mình được rất nhẹ nhàng nhập cô cung huynh đệ cung Phụ Mẫu thì cha mẹ đặc biệt là Thiên Lương nhập cung Phụ Mẫu đó chính là Tho ấm Triều cưu Thọ ấm chều cương nhập đâu Thọ đó cho nên là bản chân mọ người sao Thiên Lương mà thiên lương mà nhầm cung phụ b thì cha mẹ rất là Thọ mệnh mà có sao Thiên Lương cũng không bao giờ chế sớm Thọ là Thọ vô cùng Thọ là Thọ vô cùng thế cho nên là người sá Thiên Lương thì người ta nhàn như vậy nhẹ nhàng như vậy cho nên người ta được cái cách là nhàn Thọ Nhàn thì hay thọ mà những người cứ lao tâm khổ tứ những cái người mà cứ đam mê những cái phù phiếm thì người ta sẽ là cái cách là người ta không Thọ đơn giản như vậy thôi đâ chính là người sao Thiên Lương này à sao thiên lương mà đi vào các các cái tổ nh Cung tập thì đó là cái sự cứu giả là cái sự cứu giả đi vào cung Điền thì cái phong cách phong cách nhập vào cung Điền nhá thì người này có những cái phong cách nhà kiểu hoài cổ nó không mang thính hiện đại thích cái gì đó là là nó mang nhẹ nhàng giống như các cái bản bas bá buồn Tức là cái nhà V cung Điền Nhà V cung Điền thì người ta thích ở nhà gỗ hơn là thích ở nhà sofa giống nh Nếu mà ai mà ở miền Bắc nhiều thích cái kiểu mẫu nhà ba gian đấy nhà mái ngói mang th hướng cách lên một chút ấy cho hắn theo cái phong cách thời đại thì

### STL-SRC-005 — Thiên Lương / Không Kiếp / Vòng Thái Tuế / Đào Hồng

**Source type:** `normalized_transcript_chunk`  
**Tags:** `tu_vi`, `chinh_tinh`, `sao_thien_luong`, `moc`, `am_tinh`, `tho_tinh`, `phuoc_thien`, `on_dinh`, `thien_luong`, `dao_hoa`, `dao_hong`, `thien_khong`, `khong_kiep`, `thai_tue`, `menh`, `quan`, `phuc`, `tam_linh`, `han`, `van_han`

**Semantic queries:**
- Thiên Lương / Không Kiếp / Vòng Thái Tuế / Đào Hồng trong Sao Thiên Lương trong Tử Vi nghĩa là gì?
- Cách luận Thiên Lương / Không Kiếp / Vòng Thái Tuế / Đào Hồng theo bài Sao Thiên Lương trong Tử Vi
- Thiên Lương / Không Kiếp / Vòng Thái Tuế / Đào Hồng nhập mệnh cung hạn thì luận thế nào?
- tu vi chinh tinh sao thien luong moc am tinh tho tinh phuoc thien

**Transcript knowledge:**

là cái cái cái phong cách về cái Thiên Lương này Thiên Lương mà nhập về cung phúc thì dòng họ là được Nhờ rất là nhiều người Thọ và Thọ trường của các cái người trong dòng họ được nâng cao lên nhiều người trong dòng họ này nhiều người làm thầy làm nhiều người làm đào tạo giảng dạy đấy đó chính là là tổ hợp của mệnh có sao à phúc có sao Thiên Lương à vận hạn sao Thiên Lương thì như mình nói rồi Rất là điềm Đạ ít cái sự thay đổi thôi và người ta sẽ quan tâm đến vấn đề tâm linh hơn thờ cúng hơn cha mẹ hơn bao hiếu cha mẹ hơn rất là nhiều sao thiên lương mà đi vào vận thì cũng không lo Vào các cái vận hạn lớn đâu không lo xảy ra cái nhiều biễn động thì các bạn lưu ý như vậy Thiên Lương này chỉ xấu chỉ xấu khi mà đi vào người đàng bà xấu này khi mà đi vào mệnh cách của người đàn ông hoặc người đàn bà mà nó Hãn địn hã đện cộng với đào hoa Thiên không thì cái cách này là cực kỳ thực dụng thực dụng thậm chí Á có thể lấy cái sắc đẹp của mình ra lấy cái thân thể của mình ra để đổi lấy tiền bạc đánh đổi đ như vậy vô cùng phực dụng cho nên là cách này cần phải lưu ý đặc biệt là Thiên Đương ở tị bởi vì Thiên Đương có thuộc hành mở ở tị là lấy đất hỏa khi mà hai cái này cộng với nhau Nó sẽ trở nên vô cùng thực dụng nó rất dễ biến thành cái ngành rất dễ biến thành cái ngành Nếu nó thêm một đảo hồng trên không Nó ở cái cung rậu nó cũng vậy nó cũng vậy thế cho nên là rất dở hơi cái bộ sau Thiên Lương này nó sẽ bị biến đổi đi khi nó Lạt hạng nó đi cùng với cái Bộ nó mang cái tính như thế này Đào Hồng Thiên Không quá kỵ thậm chí là Không Kiếp thì nó sẽ làm thay đổi ngay bản chất của sao Thiên Lương chứ còn nếu mà sao Thiên Lương thì ưa nhất là cái tổ hợp của ông n trực ưa nhất là là vòng Thái Tuế chứ mình thì cũng chưa thấy đánh giá cao về cái tổ hợp của Đào không sát đâu Đào không sát đâu thì mình chưa đánh giá cao đâu đó thì các bạn lưu ý cái vấn đề này thôi
