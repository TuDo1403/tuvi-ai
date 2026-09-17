# M2b — `project`: time projection (đại vận / lưu niên moving stars)

**Goal:** the headline time-travel. Project the immutable `NatalChart` to a `ChartView` at a given year —
overlaying đại vận (10-year) + lưu niên (annual) flowing stars and flowing Tứ Hóa — so the FE year-scrubber
can animate stars between seats. The single door is `Project(nc, TimeCoord, conv) → ChartView`; nothing
time-specific is ever written back to `NatalChart` ("time is overlay").

**Gate (spec §11):** `view?year=` projection matches cohoc `namHan`. We have strong oracle data already.

---

## Research findings (verified against the fixtures — do not re-derive blindly)

1. **`ChartView`/`Project` are unbuilt.** Only a comment in `chart/types.go` mentions "ChartView". All new.
2. **The oracle is already in our fixtures.** Each `namHan=2026` fixture carries, per palace, `L.`-prefixed
   flowing stars (~26/chart) — the **lưu niên (annual) overlay for 2026 = Bính Ngọ** — plus per-palace
   `LuuDaiHan`/`LuuDaiHanTen` (active đại-vận palace), `LuuTuan`/`LuuTriet` (flowing void), `LocNhap`/
   `QuyenNhap`/`KhoaNhap`/`KyNhap` (which Tứ Hóa enters a palace), and `Info.Tuoi`/`Tuoi2` (age at 2026),
   `Info.NamHan='Bính Ngọ'`.
3. **The annual overlay reuses the M1d engine.** VERIFIED on fixture 0: the `L.` stars are exactly the
   `ansao` placement functions applied to the **lưu-niên year's** can-chi instead of birth:
   `L.Lộc tồn@Tỵ = locTonByStem[Bính]`; `L.Thái tuế@Ngọ`; `L.Kình@Ngọ`,`L.Đà@Thìn` (Lộc Tồn ±1);
   `L.Đào hoa@Mão` (Ngọ-triad); `L.Hồng loan`,`L.Thiên mã`,`L.Khốc/Hư`,`L.Kiếp sát`,`L.Đẩu quân`, the
   lưu vòng Thái Tuế + Lộc Tồn rings, `L.Xương/Khúc` (by lưu-niên stem anchor table:
   Giáp/Tân→Tuất, Ất→Thìn, Bính/Mậu→Dần, Đinh/Kỷ→Sửu, Canh→Hợi, Nhâm→Thân, Quý→Mùi),
   `L.Khôi/Việt` (by year stem).
   `L.Hóa lộc/quyền/khoa/kỵ` = `NatalTuHoa(yearStem)` applied as `LayerAnnual` transforms.
   **⇒ Lưu niên = call the existing `ansao.Place*` funcs with the year's `(stem, branch)` (+ năm-hạn month
   for Đẩu quân and the explicit stem-anchor table for Xương/Khúc) and re-tag
   `Source.Layer = LayerAnnual`.**
4. **Đại vận** is represented by `LuuDaiHan` (the active palace), not a separate `Đ.`-star set in these
   captures. The đại-vận **Tứ Hóa** keys on the active đại-vận palace's stem (`CanCung`).
5. **`resolve` is already projection-ready** (operates on any `[]Placement`); `lexicon` already maps
   `SourceLayer → "L."/"Đ."` prefixes. `TransformBits` already supports per-layer Tứ Hóa
   (natal Lộc + annual Quyền on one star, distinguishable).

**Open question (resolve in M2b-1):** the capture used `luuthaitue=0`. Confirm whether đại-vận-specific
Tứ Hóa / stars need `luuthaitue=1` (or another param) to appear; re-capture if so.

**Tiểu hạn is IN scope (→ M2b-4).** cohoc marks the active tiểu-hạn palace via `LuuTieuHanTen = "TV. Mệnh"`
(equivalently per-palace `TieuHan` label == năm-hạn branch). The ring khởi by birth-year tam-hợp and steps
**by gender** (Nam thuận / Nữ nghịch — distinct from đại vận's âm-dương×gender; verified across fixtures 0/1/2);
derive from the oracle in M2b-4. Năm-hạn month/day pillars stay out of v1 (reserved).

**Monthly cycle overlay:** cohoc exposes the complete nguyệt-hạn palace ring via per-palace `ThangHan=1..12`
and `Info.NguyetHan`, not separate monthly-prefixed stars in the current response. The rule validated across
the 45-fixture oracle set is: start at active tiểu-hạn palace, count backward to natal lunar birth month, then
forward by birth-hour branch to get month 1; month `m` is month-1 palace plus `m-1`.

**Design gap (fix in M2b-1):** `chart.Subject` carries only year can-chi, not the numeric year, so `Project`
cannot derive age. Add `Subject.Year int` (lunar year), set by `SubjectFromSolar/Lunar`.

---

## Architecture

- **Types in `chart`** (pure, no logic): `TimeCoord{Year int; Month,Day,Hour uint8}` (v1 Year only),
  `CycleOverlay{Layer canon.SourceLayer; Palace canon.Branch; Stem canon.Stem; Branch canon.Branch}`,
  `ActiveCycles{Major, Annual CycleOverlay /* Minor reserved */}`, `ChartView{Natal *NatalChart; Time
  TimeCoord; Cycles ActiveCycles; Effective []resolve.ResolvedPlacement; BySeat [12]Range; Markers
  []MarkerSpan}`.
  - **Deviation from §6.6 (justified):** `Project` is a function in a NEW `internal/core/project` package,
    **not** a method on `NatalChart` — `chart` must not import `ansao`/`resolve` (cycle). `ChartView`
    therefore holds `[]resolve.ResolvedPlacement`; if that creates a `chart → resolve` import for the type,
    keep `ChartView` in the `project` package instead (decide in M2b-1; prefer whichever avoids a cycle —
    likely **all view types live in `project`**, with only `TimeCoord` in `chart`).
- **`project.Project(nc *chart.NatalChart, t TimeCoord, conv) (ChartView, error)`** = the one door:
  select đại vận → build annual + đại-vận overlay placements (reusing `ansao`) → merge with natal →
  `resolve` the merged set → assemble `Effective`/`BySeat`/`Markers`. Pure; cacheable by `(build_hash, year, conv)`.
- **Engine reuse:** add thin `ansao` entrypoints that take an explicit `(stem, branch, layer)` so the
  annual ring reuses `PlaceLocTonRing`/`PlaceThaiTueRing`/`PlaceYearBranchStars`/`PlaceStemStars`/
  `NatalTuHoa` etc. without duplicating formulas (refactor the natal callers to share the core).

---

## Oracle strategy

- **Extend the adapter** (`internal/oracle`): currently it drops `L.`-prefixed stars as "not natal".
  Add a flowing-layer parse: `L.<name> → (StarID, LayerAnnual)`, `LuuDaiHan/LuuDaiHanTen → active đại-vận
  palace`, `LuuTuan/LuuTriet → flowing MarkerSpan`, `L.Hóa* → annual transform`. Keep the natal path intact.
- **Differentials (feed cohoc's age/day/month to stay calendar-independent):**
  - **Đại-vận selection:** `LuuDaiHan` is always `1` (not a flag); the active đại-vận palace is the one
    cohoc labels **`LuuDaiHanTen = "ĐV. Mệnh"`**. Assert our age-selected palace — age ∈ [`Seat.MajorStartAge`,
    +10), already-validated start ages — equals that branch, feeding `Info.Tuoi` (mụ age) to isolate selection
    from the age formula. 36 charts → varied ages → good coverage.
  - **Tiểu-hạn selection (M2b-4):** active palace = the one cohoc labels **`LuuTieuHanTen = "TV. Mệnh"`**;
    validate the derived ring across 36 charts (+ extra năm captures).
  - **Lưu niên stars:** every `L.` star's branch == our `LayerAnnual` placement. Strong at 2026 (Bính Ngọ).
  - **Annual Tứ Hóa:** `L.Hóa lộc/quyền/khoa/kỵ` palace == our annual-transform host (reuse the M1d-3b
    Tứ Hóa differential shape with `yearStem = lưu-niên stem`).
  - **Flowing Tuần/Triệt:** `LuuTuan`/`LuuTriet` anchors == our flowing markers.
- **Cross-year coverage:** add `scripts/oracle/capture.py` runs at a few `namHan` values (e.g. 2020, 2023,
  2030) for 2–3 charts so the annual formulas are validated across year-stems/branches, not just Bính Ngọ.

---

## Sub-decomposition

### M2b-1 — view types + đại-vận selection + adapter flowing-parse + Project skeleton
- Add `Subject.Year int` (lunar year), set by `SubjectFromSolar/Lunar` (fixes the age gap).
- View types in a NEW `internal/core/project` package (avoid `chart → resolve/ansao` cycles): `TimeCoord`,
  `CycleOverlay`, `ActiveCycles`, `ChartView`. `Project(nc, t, conv) (ChartView, error)` skeleton:
  `Effective = resolve.ResolveChart(natal)` (natal only) + active đại-vận palace in `Cycles.Major`
  (`ActiveMajorCycle(nc, age)` = branch where age ∈ [`Seat.MajorStartAge`, +10)); age = `t.Year − Subject.Year + 1`.
- Adapter: add `RawPalace.LuuDaiHanTen` + `RawInfo.Tuoi`; helper for the `"ĐV. Mệnh"` branch.
- **Gate:** đại-vận-selection differential — `ActiveMajorCycle(nc, Info.Tuoi)` == the `"ĐV. Mệnh"` branch — across 36 charts.
- Also resolve the `luuthaitue` param question (needed by M2b-3); re-capture if đại-vận Tứ Hóa needs it.

**Implementation checkpoint:** landed the M2b-1 foundation:
- `Subject.Year` is set from the lunar year in `SubjectFromSolar`/`SubjectFromLunar`.
- `internal/core/project` now exposes `TimeCoord`, `CycleOverlay`, `ActiveCycles`, `ChartView`,
  `ActiveMajorCycle`, and natal-only `Project`.
- `internal/oracle` now parses `Info.Tuoi`, `Info.NamHan`, `RawPalace.LuuDaiHanTen`, and
  `RawPalace.LuuTieuHanTen`; `OracleChart.ActiveMajorPalace()` returns the branch carrying `"ĐV. Mệnh"`.
- Gate is covered by `TestMajorCycleDifferential`.
- `luuthaitue` remains a M2b-3 capture question; M2b-1 does not need it.

### M2b-2 — lưu niên (annual) overlay
- Refactor `ansao` natal placement callers to share a core that accepts `(stem, branch, layer)`; build the
  annual ring at the lưu-niên year's can-chi tagged `LayerAnnual`; annual Tứ Hóa via `NatalTuHoa(yearStem)`
  at `LayerAnnual`; flowing Tuần/Triệt.
- **Gate:** lưu-niên star differential + annual-Tứ-Hóa differential + flowing-marker differential green at
  2026, and green at the newly-captured extra years.

**Implementation checkpoint:** landed the cross-year fixture-backed annual overlay:
- `ansao.PlaceAnnualStars(year, lunarMonth, hour, forward)` builds the 22 non-Hóa `L.` placements exposed
  by cohoc, with annual source metadata.
- `ansao.AnnualTuHoa(year)` and `ansao.PlaceAnnualMarkers(year)` expose annual-layer transforms/markers.
- The oracle adapter now carries `LuuTuan`/`LuuTriet`; current fixtures have no nonzero flowing marker flags.
- `scripts/oracle/capture.py` now accepts repeated/comma-separated `--nam-han`, `--limit`, and
  `--subject-index`; non-default annual captures use `-NH<year>` filenames so they do not collide with the
  default 2026 sweep.
- Added 9 cross-year fixtures: 3 charts each for `namHan=2020`, `namHan=2023`, and `namHan=2030`.
- Cross-year captures exposed that annual Xương/Khúc uses the cohoc stem-anchor table above, not
  `canon.Branch(yearStem)`; `TestAnnualVanXuongKhucUsesStemAnchorTable` locks the 2020/2023/2030 cases.
- Gate is covered by `TestCrossYearFixtureCoverage`, `TestAnnualStarsDifferential`, and
  `TestAnnualTuHoaDifferential` across the 45-fixture oracle set.

### M2b-3 — đại-vận overlay + ChartView assembly + projected resolve
- Đại-vận Tứ Hóa (by active đại-vận palace stem, `LayerMajorCycle`); merge natal + đại vận + annual into one
  `[]Placement`; `resolve` the merged set into `Effective` (one star may now carry natal + L. + Đ. transforms,
  distinguishable via `TransformBits` layers); `BySeat`; merged + flowing `Markers`.
- **Gate:** a full `ChartView@2026` differential — every cohoc entry (natal + `L.` flowing + `LuuDaiHan` +
  flowing markers + layered Tứ Hóa) matches; `Project` is pure (NatalChart unchanged) and deterministic.

**Implementation checkpoint:** landed projected `ChartView` assembly:
- `Project` now merges natal + annual placements into a temporary chart, resolves that projected chart, and
  returns projected `BySeat`, `Markers`, `Cycles.Major`, and `Cycles.Annual`.
- `ansao.MajorCycleTuHoa(stem)` adds đại-vận Tứ Hóa from the active đại-vận palace stem.
- Transform bits are merged by star so natal, annual, and đại-vận layers remain distinguishable.
- Gate is covered by `TestProjectedChartViewDifferential`; `Project` still leaves `NatalChart` unchanged.

### M2b-4 — tiểu-hạn active palace
- Derive the active tiểu-hạn palace from the traditional lưu-niên-tiểu-hạn table:
  `Dần/Ngọ/Tuất -> Thìn`, `Thân/Tý/Thìn -> Tuất`, `Tỵ/Dậu/Sửu -> Mùi`,
  `Hợi/Mão/Mùi -> Sửu`; place the birth-year branch at that start palace, then step
  Nam thuận / Nữ nghịch to the projected year's branch.
- Adapter: add helper for the `"TV. Mệnh"` branch from `LuuTieuHanTen`.
- **Gate:** tiểu-hạn-selection differential — `ActiveMinorCycle(nc, namHan)` == the `"TV. Mệnh"` branch —
  across 36 charts.

**Implementation checkpoint:** landed active tiểu-hạn selection:
- `project.ActiveCycles` now includes `Minor`.
- `project.ActiveMinorCycle(nc, year)` implements the tam-hợp start table and gender direction.
- `Project` now fills `Cycles.Minor`.
- `OracleChart.ActiveMinorPalace()` returns the branch carrying `"TV. Mệnh"`.
- Gate is covered by `TestMinorCycleDifferential` and checked again by `TestProjectedChartViewDifferential`
  across the 45-fixture oracle set.

### M2b-5 — nguyệt-hạn active palace
- Add `RawPalace.ThangHan` and `OracleChart.ActiveMonthlyPalace(month)` for the oracle's 1-12 monthly-period
  ring.
- Add `project.ActiveMonthlyCycle(nc, year, month)` using the validated rule above.
- Fill `ChartView.Cycles.Monthly` when `TimeCoord.Month` is set; `Month=0` keeps existing year-only callers
  unchanged.
- **Gate:** `TestMonthlyCycleDifferential` validates every month across all 45 fixtures and also checks
  `Project(nc, TimeCoord{Year, Month})`.

**Implementation checkpoint:** landed monthly cycle overlay:
- `project.ActiveCycles` now includes `Monthly`.
- `Project` fills `Cycles.Monthly` for month-aware projections.
- No new fixture capture was required; current cohoc responses already carry `ThangHan`.

> After M2b: **M2c** graph/pattern, **M2e** board(full) `view?year`, **M2f** store(Postgres), **M2g**
> apihttp reads + ETag + metrics. `view?year` (M2e/M2g) consumes `Project`.

## Method
Subagent-driven, oracle-first, one sub-step at a time, gate green before commit. cohoc remains the oracle;
feed cohoc's age/day/month into differentials so projection logic is tested independent of the calendar.
