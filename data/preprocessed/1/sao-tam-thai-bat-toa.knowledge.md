---
title: "Tam Thai và Bát Tọa"
source_file: "sao-tam-thai-bat-toa.txt"
source_type: transcript_normalized_to_knowledge
domain: tu_vi
batch_id: tu_vi_batch_3
converted_at: 2026-06-08
curated_chunks: 6
raw_transcript_chunks_in_jsonl: 3
---

# Tam Thai và Bát Tọa

## Mục tiêu sử dụng

- Dùng làm knowledge base cho agent luận Tử Vi.
- Mỗi mục là một semantic chunk độc lập, có thể embed trực tiếp.
- Nội dung là bản chuẩn hóa theo transcript; các câu tuyệt đối nên được agent diễn đạt mềm và phối hợp toàn lá số.

## Entity aliases

- Tam Thai
- Bát Tọa
- Thai Tọa
- Giáp Thai Giáp Tọa
- vị trí
- công danh

## Curated semantic chunks

### SAO-TAM-THAI-BAT-TOA-001 — Bản chất Tam Thai Bát Tọa

**Tags:** phu_tinh, vi_tri, cong_danh

**Entities:** Tam Thai, Bát Tọa

**Semantic queries:**
- Tam Thai Bát Tọa là gì?
- Thai Tọa chủ về vị trí công danh

**Knowledge:**

Tam Thai Bát Tọa chủ số lượng, vị trí, công danh và thời thế. Tọa là chỗ ngồi, ghế, ngai; Thai Tọa tượng vị trí mà người làm việc lớn cần có. Bộ này không chỉ nói tiền mà nói chỗ đứng, chức vị, thế xã hội và khả năng bao quát.

### SAO-TAM-THAI-BAT-TOA-002 — Hình tướng và hậu vận

**Tags:** hinh_tuong, hau_van

**Entities:** Tam Thai, Bát Tọa, Mệnh

**Semantic queries:**
- Hình tướng Tam Thai Bát Tọa
- Tam Thai Bát Tọa hậu vận

**Knowledge:**

Người có Tam Thai Bát Tọa thường được mô tả là mông to, mặt lớn, vuông chữ điền. Bộ này chủ hậu vận tốt vì có vị trí, có chỗ ngồi, có thế đứng trong xã hội. Khi đi đúng cách, người này sớm có chức vị hoặc được đặt vào vị trí có trách nhiệm.

### SAO-TAM-THAI-BAT-TOA-003 — Thai Tọa và cách công danh lớn

**Tags:** cong_danh, mệnh_thổ, an_cao

**Entities:** Tam Thai, Bát Tọa, Vũ Khúc, Tử Vi, Thiên Phủ, Quốc Ấn, Phong Cáo

**Semantic queries:**
- Tam Thai Bát Tọa làm quan lớn
- Vũ Khúc Thai Tọa

**Knowledge:**

Thai Tọa rất hợp với Mệnh Thổ hoặc các cách Tử Phủ Vũ Tướng có Ấn Cáo, Khoa Quyền Lộc. Bài giảng dẫn ý Vũ Khúc gặp Thai Tọa Tam Phương có thể tạo binh quyền, vị trí công khanh, tướng lĩnh hoặc người cai quản vùng. Đây là bộ sao nâng vị thế, không phải chỉ tăng tiền.

### SAO-TAM-THAI-BAT-TOA-004 — Thai Tọa nhập cung nào thì số lượng nhiều ở cung đó

**Tags:** 12_cung, so_luong, mo_rong

**Entities:** Tam Thai, Bát Tọa, Huynh Đệ, Điền Trạch, Nô Bộc, Tử Tức

**Semantic queries:**
- Tam Thai Bát Tọa ở cung Điền
- Tam Thai Bát Tọa nhập cung nào nhiều cung đó

**Knowledge:**

Thai Tọa nhập đâu thường làm tăng số lượng và quy mô ở cung đó. Huynh Đệ có thể đông anh em; Điền Trạch có nhiều đất, nhiều nhà, vườn rộng; Nô Bộc kết giao nhiều người; Tử Tức con cái có vị trí/công việc ổn. Điền Trạch là vị trí rất ưa vì Thai Tọa giúp bất động sản lớn.

### SAO-TAM-THAI-BAT-TOA-005 — Giáp Thai Giáp Tọa

**Tags:** giap_cung, cach_cuc, vi_tri_som

**Entities:** Tam Thai, Bát Tọa, Mệnh

**Semantic queries:**
- Giáp Thai Giáp Tọa là gì?
- Mệnh giáp Tam Thai Bát Tọa

**Knowledge:**

Khi cung Mệnh được một bên Tam Thai, một bên Bát Tọa giáp, bài giảng xem là cách sớm có vị trí, thiếu niên đã có thế công danh. Hình tượng là ghế/ngai có hai tay vịn hai bên, tạo chỗ ngồi vững. Cần xét chính tinh và cung Quan để biết vị trí đó lớn đến đâu.

### SAO-TAM-THAI-BAT-TOA-006 — Mặt thu vào của Thai Tọa

**Tags:** tinh_cach, tham_quyen, loi_ich

**Entities:** Tam Thai, Bát Tọa

**Semantic queries:**
- Tam Thai Bát Tọa có xấu không?
- Mặt xấu của Thai Tọa

**Knowledge:**

Thai Tọa có xu hướng thu vào, gom vị trí, gom lợi ích, nên đôi khi khiến người hơi tham quyền, tham tiền hoặc quan tâm lợi ích. Bộ này tốt khi đi đúng cách và đúng môi trường; nếu đi sai cách, nó chỉ tạo ham muốn vị trí mà chưa đủ năng lực hoặc phúc để giữ vị trí.

## Ghi chú ingest JSONL

File `sao-tam-thai-bat-toa.chunks.jsonl` chứa cả curated chunks và 3 normalized transcript chunks để tăng recall khi semantic search cần chi tiết nguyên văn.
