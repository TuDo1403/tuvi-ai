# Tử Vi Knowledge Markdown — Batch 2

This package converts the uploaded `.txt` transcripts into vector-ready Markdown knowledge notes.

## Contents

- `10` Markdown knowledge files
- `manifest.json` — document-level metadata
- `chunks.jsonl` — `138` chunk records ready for vector ingestion

## Recommended ingestion

Embed either:

1. each `### Vector chunk` section from the Markdown files, or
2. each JSON object in `chunks.jsonl`.

Recommended metadata fields for vector DB filtering:

- `doc_id`
- `title`
- `category`
- `tags`
- `aliases`
- `source_file`
- `semantic_focus`
- `keywords`

## Important interpretation rule

These files are knowledge notes from Tử Vi transcript material. They should be used as retrieval context for an analysis agent, not as deterministic truth. For sensitive timing topics such as death, illness, divorce, bankruptcy, or prison, the agent should avoid absolute claims and should use the material only to identify risk patterns, context, and practical caution.

## Documents

- `sao-khong-kiep.md` — Không Kiếp: Địa Không, Địa Kiếp, lục sát, đam mê và lực phá cách (19 chunks)
- `nghiem-ly-lam-quan-lon.md` — Nghiệm lý làm quan lớn: Thiên Đồng, Tả Hữu, Quang Quý và vận ngã ngựa (7 chunks)
- `han-chet-tai-nan-2023.md` — Hạn chết/tai nạn: mệnh yếu, Tử Phủ gặp Không Kiếp và lưu niên phát động Tật (13 chunks)
- `han-hi-tin.md` — Hạn hỉ tín: niềm vui, cưới hỏi, sinh con, thăng chức và cách đọc tiểu hạn/lưu hạn (12 chunks)
- `han-ly-hon.md` — Hạn ly hôn: đọc Mệnh-Thân, Phúc, Phu Thê và vận kích phát đổ vỡ (27 chunks)
- `han-pha-san.md` — Hạn phá sản: Thiên Không, Không Kiếp, sao Lộc và quy trình tìm đại vận/tiểu vận (13 chunks)
- `han-tu-toi.md` — Hạn tù tội: lòng tham, Hóa Kỵ, Thiên Hình, Thái Tuế, Liêm Trinh và cung Tật (14 chunks)
- `sao-thien-hinh-thien-dieu-thien-y.md` — Thiên Hình, Thiên Diêu, Thiên Y: quy tắc, hình phạt, dao kéo, dục tính và y dược (7 chunks)
- `cung-vo-chinh-dieu.md` — Cung Vô Chính Diệu: hình tượng con nước, thích nghi, hòa nhập và cách luận sát tinh/tam không (16 chunks)
- `han-chet-va-benh-tat.md` — Hạn chết và bệnh tật: mệnh-thân vững/yếu, Tam hạn trúc la và cách khuyên kiểm tra sức khỏe (10 chunks)
