# M2h Placeholder And Source Pattern Audit

**Date:** 2026-06-04

**Scope:** `api/internal`, `api/cmd`, `api/db`, `api/scripts`, and `docs`.

## Pattern Catalog Result

Imported into `api/internal/core/pattern`:

- Every source row from `internal/tool/chart/combinations.go` is represented as an active default definition.
- Multi-method source rows use `Definition.Relations` while preserving the existing `Definition.Relation` field as the first/default relation for compatibility.
- Rows that share a display name but require different detector shapes use separate stable IDs and the same `Name`.
- `Phá Không Kiếp` is imported as `Phá Quân + Địa Không + Địa Kiếp`; the duplicate `DiaKhong` in the source row is treated as a source typo.

## Active Predicate Families

The catalog is active because the detector now evaluates typed predicates against `project.ChartView` facts:

- Star placement predicates use `resolve.ResolvedPlacement`.
- Transform predicates use `canon.TransformBits` on placements for `Hóa Lộc/Quyền/Khoa/Kỵ`.
- Marker predicates use `chart.MarkerSpan` for `Tuần/Triệt`.
- VCD predicates use an empty-major-star palace check.
- Tràng Sinh predicates use `chart.Seat.LifeStage`.
- Đắc địa/hợp-hành predicates use resolved brightness plus source star element against the Mệnh seat element.

## Placeholder Scan Result

Command:

```bash
rtk grep -n "TODO|TBD|placeholder|Placeholder|FIXME|XXX|panic\\(|return nil|not implemented|deferred|Deferred|out of scope|reserved" docs api/internal api/cmd api/db api/scripts
```

Findings:

- No actionable `TODO`, `TBD`, `FIXME`, `XXX`, or `not implemented` markers remain in the M2 pattern/API path.
- The stale M1d wording in `api/internal/core/convention/convention.go` was replaced with current table-seam wording.
- `return nil` hits are ordinary error-control-flow returns.
- `panic(...)` hits are deterministic invariant guards in convention/registry table construction.
- `reserved` hits in `PlacementFlags`, `GridCoord`, and `Build` are intentional API/validation seams, not unfilled behavior in the shipped M2 path.
- Older plan/spec files still contain historical words such as `Deferred` and `reserved`; those are archived planning records unless superseded by newer checkpoint files.

## Next Owners

- Pattern explanation text and severity scoring.
- Oracle-backed tuning for rows whose source names imply stricter focus/seat semantics than the source detector encoded.
- Projected-pattern policy: keep current source catalog `ScopeNatal`, then add explicit projected variants once annual/monthly/day/hour interpretation rules are specified.
