# M2a + M2d — `resolve` + `lexicon` (M2 first increment)

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:subagent-driven-development (recommended) or
> superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax. Oracle-first; gate green before commit.

**Goal:** ship the two pure foundations the rest of M2 builds on, and pay down a baseline gap:
1. `resolve` — turn `[]chart.Placement` into `[]ResolvedPlacement` (base brightness + effective-strength
   modifiers + natal Tứ Hóa transforms + presentation class + order), per spec §13.
2. `lexicon` — own all canon→Vietnamese display text (extracted from `board`'s inlined slices, extended
   with transform/marker labels), locale-ready.
3. Refactor `board` to consume both — removing inlined brightness + hardcoded names, and **surfacing Tứ
   Hóa on the board for the first time** (the baseline drops it entirely).

**Architecture:** both are pure projections under `api/internal/core/` — they read the immutable
`NatalChart` + `Convention`, never mutate. `resolve` keys brightness on the already-validated
`Convention.Brightness(star, branch)`; the base M/V/Đ/B/H **never changes** — Tuần/Triệt/Hóa Kỵ are
separate `StrengthModifier`s (§13). `resolve` operates on any `[]Placement`, so it is projection-ready
for M2b (flowing stars). `lexicon` is data, not logic; default locale `vi`.

**Tech stack:** Go 1.23, testify. No new deps.

---

### Task 1: `canon`/`resolve` types (§13)

**Files:** `api/internal/core/canon/enums.go` (add `ModifierKind`), new `api/internal/core/resolve/types.go`

- [ ] **Step 1** — In `canon`, add `ModifierKind` (enum): `ModifierNone`, `ModifierTuan`, `ModifierTriet`,
  `ModifierHoaKy` (extensible). Add `StarClass` (presentation grouping: `ClassChinhTinh`, `ClassCatTinh`,
  `ClassSatTinh`, `ClassPhuTinh`, `ClassMisc`) — distinct from the star-intrinsic `StarKind`.
- [ ] **Step 2** — `resolve/types.go` (mirrors §13 exactly):
  ```go
  type StrengthScore int8
  type StrengthModifier struct { Kind canon.ModifierKind; Source chart.SourceRef; Rule canon.RuleID; Delta StrengthScore; Note string }
  type EffectiveStrength struct { BaseBrightness canon.Brightness; Modifiers []StrengthModifier }
  type ResolvedPlacement struct {
      chart.Placement
      Brightness canon.Brightness
      Strength   EffectiveStrength
      Transforms canon.TransformBits
      Class      canon.StarClass
      Order      uint16
  }
  ```
- [ ] **Step 3** — build `./internal/core/...`; commit `feat(canon,resolve): §13 resolve types (ModifierKind, StarClass, ResolvedPlacement)`.

### Task 2: `ResolveChart` + strength modifiers

**Files:** new `api/internal/core/resolve/resolve.go`, `resolve_test.go`

- [ ] **Step 1** — `func ResolveChart(nc *chart.NatalChart, conv convention.Convention) ([]ResolvedPlacement, error)`:
  for each `p` in `nc.Placements` (sorted output preserved):
  - `Brightness = conv.Brightness(p.ID, p.At).Value` (panics on `BrightnessInvalid` per §13 — that's a table-hole bug).
  - `Transforms`: look up `p.ID` in `nc.Transforms` (the natal Tứ Hóa) → its `TransformBits` (else 0).
  - `Class`: derive from `conv.Registry.Star(p.ID)` `Kind`/`Family`.
  - `Order`: `def.DefaultOrder`.
  - `Strength = EffectiveStrength{BaseBrightness: Brightness, Modifiers: modifiersFor(p, nc)}`.
- [ ] **Step 2** — `modifiersFor`: (a) for each `MarkerSpan` in `nc.Markers` where `m.Affects(p.At)` → a
  `StrengthModifier{Kind: Tuan|Triet, Source: m.Source, Rule: m.Rule, Delta: <neg>, Note}`; (b) if the
  placement carries a natal **Hóa Kỵ** bit → `ModifierHoaKy`. Base brightness is **never** mutated.
- [ ] **Step 3 (gate, oracle):** add `resolve` use to the M1e brightness path — a test that for every
  fixture, `ResolveChart`'s `Brightness` per chính-tinh placement equals what the existing
  `brightness_diff_test` asserts (reuse the 224/224 comparison via resolve, not ad-hoc). Unit-test
  modifiers: a chart with Tuần/Triệt over a known seat yields the expected `StrengthModifier`s while the
  base brightness is unchanged; a Hóa-Kỵ host yields `ModifierHoaKy`.
- [ ] **Step 4** — `go test ./internal/core/resolve/ ./internal/oracle/`; commit
  `feat(resolve): ResolveChart — brightness + strength modifiers + natal Tứ Hóa`.

### Task 3: `lexicon` package (extract + extend VN text)

**Files:** new `api/internal/core/lexicon/lexicon.go`, `lexicon_test.go`

- [ ] **Step 1** — Define a `Lexicon` (default `vi`) with methods for every canon display string, moved
  out of `board.go`: `Branch`, `Stem`, `Role`, `Element`, `LifeStage`, `Bureau`, `Brightness`,
  `Polarity`, `Direction`, `Gender`, `Marker`, `SourcePrefix`, plus **new**: `Transform`
  (Hóa Lộc/Quyền/Khoa/Kỵ) and `Star(conv, id)` (delegates to registry `HanViet`). Keep the exact strings
  the baseline already uses (byte-for-byte) so the board output is unchanged where it overlaps.
- [ ] **Step 2 (gate, completeness):** test that **every** canon enum value resolves to a non-empty
  label — iterate all `BranchCount` branches, `StemCount` stems, `RoleCount` roles, all `Element`s,
  all 12 `LifeStage`s, all `Brightness` (except `Invalid`), all 4 `Transform`s, both `MarkerKind`s, and
  **all 93 stars** in `ClassicVN()`. No `""` (except where semantically empty, e.g. `ElementUnknown`).
- [ ] **Step 3** — `go test ./internal/core/lexicon/`; commit `feat(lexicon): canon→Vietnamese display text (locale-ready)`.

### Task 4: refactor `board` onto `resolve` + `lexicon` (+ surface Tứ Hóa)

**Files:** `api/internal/board/board.go`, `board_test.go`

- [ ] **Step 1** — `board.Build` calls `resolve.ResolveChart(nc, conv)` and groups resolved placements by
  seat; `buildCell`/`starDTO` read from `ResolvedPlacement` (brightness, class, order, transforms) and use
  a `lexicon.Lexicon` for all text. Delete the inlined `conv.Brightness(...)` and the `*Name` string-slice
  funcs (now in `lexicon`); keep `GridForBranch` (board layout, not text).
- [ ] **Step 2** — Extend `StarDTO` with `Transforms []string` (e.g. `["Hóa Lộc"]`) and a compact strength
  field (`Strength int` or `Modifiers []string`); populate from `ResolvedPlacement`. The center/cell DTO
  JSON shape is otherwise unchanged.
- [ ] **Step 3** — Update `board_test.go`: assert a known chart now shows its Tứ Hóa on the host star
  (e.g. Giáp-year chart → "Hóa Lộc" on Liêm Trinh's `StarDTO`); existing field assertions still pass.
- [ ] **Step 4** — `go test ./...`; commit `refactor(board): consume resolve+lexicon; surface Tứ Hóa on the board`.

### Task 5: module smoke

- [ ] `cd api && gofmt -l . && go build ./... && go vet ./... && go test ./...` — all green; differentials
  (now including resolve-brightness) still pass.

---

## Self-Review
- **Spec coverage:** §13 `ResolvedPlacement` + strength layer (M2 `resolve`) shipped; `lexicon` realizes
  "text is edge"; board now shows Tứ Hóa (baseline gap closed). `project`/`graph`/`store`/`apihttp` are
  later sub-plans.
- **Law:** resolve/lexicon are pure projections; base brightness table is never mutated (modifiers are
  separate); `NatalChart` untouched. resolve takes `[]Placement` so M2b flowing stars reuse it.
- **Oracle:** resolve brightness is gated by the existing 224/224 differential (no new fixtures needed);
  lexicon by a completeness sweep; board by extended unit tests.
- **Minimalism:** no new deps; net deletion in `board` (inlined text/brightness → dedicated packages).
