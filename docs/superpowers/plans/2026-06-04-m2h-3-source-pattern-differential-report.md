# M2h-3 Source Pattern Differential Report

**Date:** 2026-06-04

## Harness Shape

The repo currently has two Go modules with the same module path:

- root module: old source packages such as `internal/tool/chart`
- `api/` module: rewrite packages such as `api/internal/core/pattern`

Because of that boundary, the differential harness is two-sided instead of a single in-process test:

- `internal/tool/chart/source_diff_test.go` reads shared cases and proves old `FindCombinations` emits the expected source display names.
- `api/internal/core/pattern/source_diff_test.go` reads the same cases and proves new `pattern.Detect` emits the expected stable pattern IDs.
- Shared cases live in `api/test/fixtures/pattern/source_cases.json`.

## Covered Diff Classes

- Star-only source rows: `Sát Phá Tham`.
- Transform-as-star rows: `Song Lộc Triều Viên`.
- Marker-as-star rows: `Tử Vi Gặp Triệt`.
- VCD/status rows: `VCD Địa không Đắc Địa hợp hành với mệnh`.
- Life-stage rows: `Mã Ngộ Lâm Quan`.
- Cloned display-name rows: `Tướng Triệt` via `thien_tuong_triet`.
- Accepted source correction: `Phá Không Kiếp` is detected as `Phá Quân + Địa Không + Địa Kiếp`; the old row duplicates `DiaKhong`, so the old-source side intentionally has no expected source name for that case.

## Tuning Notes

- The current differential cases are compact source-shape checks, not a full chart corpus sweep.
- The next expansion should generate cases from real oracle fixture charts and compare all 12 palace focus branches.
- Rows with old `EvalStars` semantics remain the main tuning surface: verify whether each focus condition belongs only to the main palace or can be satisfied anywhere in the relation pool.
- Explanation payloads should be added after the all-palace sweep so the UI exposes why a pattern matched.
