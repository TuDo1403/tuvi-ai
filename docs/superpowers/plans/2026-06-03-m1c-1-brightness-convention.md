# M1c-1 — Brightness machinery + Convention + chính-tinh registry

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Stand up the table-backed brightness resolver and the versioned `Convention`, seeded with the 14 chính tinh and their authoritative `BrightnessClassicVN` tables — a complete, testable slice of M1c that exercises the whole brightness pipeline end to end.

**Architecture:** Brightness is `(convention, starID, branch)`-pure, table-backed (no formula, no runtime mining). `canon` owns the revised `Brightness` enum + `BrightnessRuleKind` + the `StarID` constants + a relocated `RuleID`. `registry` owns star-intrinsic `StarDef`. `convention` owns the brightness `Tables` + the `cohoc_vn_reference` convention. Effective-strength modifiers (Tuần/Triệt etc.) are explicitly **out of scope** here — they ship in M2 `resolve`.

**Tech Stack:** Go 1.23, testify. Module `tuvi`, pure island under `api/internal/core/`.

> **Carry-forward applied:** `ElementUnknown`/`BureauUnknown` sentinels added; `RuleID` relocated to `canon` so `registry`/`convention` use it without importing `chart`.

---

### Task 1: `canon` revisions — Brightness, sentinels, RuleID, StarIDs

**Files:**
- Modify: `api/internal/core/canon/enums.go`
- Create: `api/internal/core/canon/ruleid.go`
- Create: `api/internal/core/canon/star.go`
- Modify: `api/internal/core/chart/types.go` (use `canon.RuleID`, add `BureauUnknown`)
- Test: `api/internal/core/canon/star_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/canon/star_test.go`:
```go
package canon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrightnessSentinels(t *testing.T) {
	require.Equal(t, Brightness(0), BrightnessInvalid)
	require.Equal(t, Brightness(1), BrightnessNone)
	require.NotEqual(t, BrightnessMieu, BrightnessHam)
}

func TestElementUnknownIsZero(t *testing.T) {
	require.Equal(t, Element(0), ElementUnknown)
	require.NotEqual(t, ElementUnknown, ElementWater)
}

func TestStarIDs(t *testing.T) {
	require.Equal(t, StarID(0), StarNone)
	// the 14 chính tinh are distinct and non-zero
	majors := []StarID{StarTuVi, StarThienCo, StarThaiDuong, StarVuKhuc, StarThienDong,
		StarLiemTrinh, StarThienPhu, StarThaiAm, StarThamLang, StarCuMon,
		StarThienTuong, StarThienLuong, StarThatSat, StarPhaQuan}
	seen := map[StarID]bool{}
	for _, s := range majors {
		require.NotEqual(t, StarNone, s)
		require.False(t, seen[s], "duplicate star id %d", s)
		seen[s] = true
	}
	require.Len(t, seen, 14)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/canon/ -run "TestBrightnessSentinels|TestElementUnknownIsZero|TestStarIDs" -v`
Expected: FAIL — undefined `BrightnessInvalid`, `ElementUnknown`, `StarNone`, etc.

- [ ] **Step 3a: Revise the `Element` and `Brightness` blocks in `enums.go`**

Replace the existing `Element` const block so `ElementUnknown` is the zero value:
```go
const (
	ElementUnknown Element = iota // not yet derived
	ElementMetal                  // Kim
	ElementWood                   // Mộc
	ElementWater                  // Thủy
	ElementFire                   // Hỏa
	ElementEarth                  // Thổ
)
```

Replace the existing `Brightness` type + const block entirely with:
```go
// Brightness is a star's positional độ sáng (đắc địa) level. It is a fixed
// property of (convention, star, branch) — never altered by role/time/markers.
type Brightness uint8

const (
	BrightnessInvalid Brightness = iota // table hole — must never resolve (bug guard)
	BrightnessNone                      // star has no brightness concept
	BrightnessMieu                      // Miếu (M)
	BrightnessVuong                     // Vượng (V)
	BrightnessDac                       // Đắc (Đ)
	BrightnessBinh                      // Bình (B)
	BrightnessHam                       // Hãm (H)
)

// BrightnessRuleKind records how a brightness table was derived (provenance only;
// the resolved table is always materialized — the kind never drives runtime logic).
type BrightnessRuleKind uint8

const (
	BrightnessRuleNone BrightnessRuleKind = iota
	BrightnessRuleFixedBranchTable
	BrightnessRuleSolarArc // explainable day arc — Thái Dương
	BrightnessRuleLunarArc // explainable night arc — Thái Âm
)
```
(Delete the old `BrightUnknown/BrightTemple/...` constants — nothing references them yet.)

- [ ] **Step 3b: Relocate `RuleID` to `canon`**

`api/internal/core/canon/ruleid.go`:
```go
package canon

// RuleID is a stable identifier for the rule (an-sao, brightness, …) that
// produced a fact; it is 1:1 with a documented section and powers explain/audit.
type RuleID string
```

In `api/internal/core/chart/types.go`: delete the local `type RuleID string` declaration and replace its uses (`Placement.Rule`, `MarkerSpan.Rule`) with `canon.RuleID`. Keep `type ConventionID string` in `chart` for now (unused by this plan; harmless).

- [ ] **Step 3c: Add `BureauUnknown` sentinel in `chart/types.go`**

Replace the `Bureau` const block:
```go
const (
	BureauUnknown Bureau = iota // not yet derived
	BureauWater2                // Thủy nhị cục
	BureauWood3                 // Mộc tam cục
	BureauMetal4                // Kim tứ cục
	BureauEarth5                // Thổ ngũ cục
	BureauFire6                 // Hỏa lục cục
)
```
Update the `NatalMeta.Bureau` comment to: `// BureauUnknown until the an-sao engine sets it`.

- [ ] **Step 3d: Add the chính-tinh `StarID` constants**

`api/internal/core/canon/star.go`:
```go
package canon

// StarID constants. StarNone is the zero sentinel. The 14 chính tinh are listed
// in their two placement families (Tử Vi group, then Thiên Phủ group); the rest
// of the catalog is appended in M1c-2.
const (
	StarNone StarID = iota

	// Tử Vi group (chính tinh)
	StarTuVi
	StarThienCo
	StarThaiDuong
	StarVuKhuc
	StarThienDong
	StarLiemTrinh

	// Thiên Phủ group (chính tinh)
	StarThienPhu
	StarThaiAm
	StarThamLang
	StarCuMon
	StarThienTuong
	StarThienLuong
	StarThatSat
	StarPhaQuan
)
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/... -v`
Expected: PASS (canon + chart still green after the `RuleID`/`Bureau`/`Element` changes).

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/canon internal/core/chart && git commit -m "feat(canon): revise brightness enum + sentinels + chính-tinh StarIDs; relocate RuleID"
```

---

### Task 2: `registry` — StarDef + chính-tinh seed

**Files:**
- Create: `api/internal/core/registry/registry.go`
- Test: `api/internal/core/registry/registry_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/registry/registry_test.go`:
```go
package registry

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestClassicChinhTinh(t *testing.T) {
	r := ClassicVN()
	require.Equal(t, 14, r.Len())

	tuvi, ok := r.Star(canon.StarTuVi)
	require.True(t, ok)
	require.Equal(t, canon.StarMajor, tuvi.Kind)
	require.Equal(t, canon.ElementEarth, tuvi.Element)
	require.Equal(t, FamilyTuViGroup, tuvi.Family)
	require.Equal(t, "Tử vi", tuvi.HanViet)

	// reverse lookup by Hán-Việt anchor
	id, ok := r.ByHanViet("Phá quân")
	require.True(t, ok)
	require.Equal(t, canon.StarPhaQuan, id)
}

func TestUnknownStar(t *testing.T) {
	_, ok := ClassicVN().Star(canon.StarNone)
	require.False(t, ok)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/registry/ -v`
Expected: FAIL — `undefined: ClassicVN`, `FamilyTuViGroup`, etc.

- [ ] **Step 3: Write the implementation**

`api/internal/core/registry/registry.go`:
```go
// Package registry holds star-intrinsic metadata (StarDef): kind, element,
// placement family, display order, and the Hán-Việt anchor name. It is pure
// data — convention-specific facts like brightness live in package convention.
package registry

import "tuvi/internal/core/canon"

// StarFamily groups stars that are placed together by the an-sao engine.
type StarFamily uint8

const (
	FamilyNone StarFamily = iota
	FamilyTuViGroup
	FamilyThienPhuGroup
)

// StarDef is the intrinsic definition of a star (independent of any chart or
// convention). Brightness is NOT here — it is convention-scoped.
type StarDef struct {
	ID           canon.StarID
	Kind         canon.StarKind
	Element      canon.Element
	Family       StarFamily
	DefaultOrder uint16 // display order seed within a seat (chính tinh sort first)
	HanViet      string // anchor name; the lexicon localizes from this
}

// StarRegistry is an immutable lookup over a set of StarDefs.
type StarRegistry struct {
	byID      map[canon.StarID]StarDef
	byHanViet map[string]canon.StarID
}

// Star returns the definition for id.
func (r StarRegistry) Star(id canon.StarID) (StarDef, bool) {
	d, ok := r.byID[id]
	return d, ok
}

// ByHanViet returns the StarID for a Hán-Việt name (the cohoc/knowledge bridge).
func (r StarRegistry) ByHanViet(name string) (canon.StarID, bool) {
	id, ok := r.byHanViet[name]
	return id, ok
}

// Len is the number of stars in the registry.
func (r StarRegistry) Len() int { return len(r.byID) }

func newRegistry(defs []StarDef) StarRegistry {
	r := StarRegistry{
		byID:      make(map[canon.StarID]StarDef, len(defs)),
		byHanViet: make(map[string]canon.StarID, len(defs)),
	}
	for _, d := range defs {
		if _, dup := r.byID[d.ID]; dup {
			panic("registry: duplicate StarID")
		}
		r.byID[d.ID] = d
		r.byHanViet[d.HanViet] = d.ID
	}
	return r
}

// ClassicVN returns the registry seeded with the 14 chính tinh (M1c-2 extends it).
func ClassicVN() StarRegistry {
	return newRegistry(chinhTinh)
}

// chinhTinh — the 14 main stars, in placement-family order. Element/HanViet are
// transcribed from the prior internal/tool/chart/data.go catalog.
var chinhTinh = []StarDef{
	{canon.StarTuVi, canon.StarMajor, canon.ElementEarth, FamilyTuViGroup, 1, "Tử vi"},
	{canon.StarThienCo, canon.StarMajor, canon.ElementWood, FamilyTuViGroup, 2, "Thiên cơ"},
	{canon.StarThaiDuong, canon.StarMajor, canon.ElementFire, FamilyTuViGroup, 3, "Thái dương"},
	{canon.StarVuKhuc, canon.StarMajor, canon.ElementMetal, FamilyTuViGroup, 4, "Vũ khúc"},
	{canon.StarThienDong, canon.StarMajor, canon.ElementWater, FamilyTuViGroup, 5, "Thiên đồng"},
	{canon.StarLiemTrinh, canon.StarMajor, canon.ElementFire, FamilyTuViGroup, 6, "Liêm trinh"},
	{canon.StarThienPhu, canon.StarMajor, canon.ElementEarth, FamilyThienPhuGroup, 7, "Thiên phủ"},
	{canon.StarThaiAm, canon.StarMajor, canon.ElementWater, FamilyThienPhuGroup, 8, "Thái âm"},
	{canon.StarThamLang, canon.StarMajor, canon.ElementWater, FamilyThienPhuGroup, 9, "Tham lang"},
	{canon.StarCuMon, canon.StarMajor, canon.ElementWater, FamilyThienPhuGroup, 10, "Cự môn"},
	{canon.StarThienTuong, canon.StarMajor, canon.ElementWater, FamilyThienPhuGroup, 11, "Thiên tướng"},
	{canon.StarThienLuong, canon.StarMajor, canon.ElementWood, FamilyThienPhuGroup, 12, "Thiên lương"},
	{canon.StarThatSat, canon.StarMajor, canon.ElementMetal, FamilyThienPhuGroup, 13, "Thất sát"},
	{canon.StarPhaQuan, canon.StarMajor, canon.ElementWater, FamilyThienPhuGroup, 14, "Phá quân"},
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/registry/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/registry && git commit -m "feat(registry): StarDef + ClassicVN chính-tinh seed (14 main stars)"
```

---

### Task 3: `convention` — brightness machinery (spec, resolver, builders)

**Files:**
- Create: `api/internal/core/convention/brightness.go`
- Test: `api/internal/core/convention/brightness_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/convention/brightness_test.go`:
```go
package convention

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestFixedBrightnessBuildsFullTable(t *testing.T) {
	spec := FixedBrightness("brightness.test",
		B(canon.BranchTi, canon.BranchNgo),                                   // miếu
		B(canon.BranchDan, canon.BranchMao, canon.BranchThin),                // vượng
		B(canon.BranchSuu, canon.BranchMui),                                  // đắc
		nil,                                                                  // bình
		B(canon.BranchThan, canon.BranchDau, canon.BranchTuat, canon.BranchHoi, canon.BranchTy), // hãm
	)
	require.Equal(t, canon.BrightnessRuleFixedBranchTable, spec.Kind)
	require.Equal(t, canon.BrightnessMieu, spec.Table[canon.BranchTi])
	require.Equal(t, canon.BrightnessHam, spec.Table[canon.BranchTy])
	// every seat assigned (no holes)
	for b := canon.Branch(0); b < canon.BranchCount; b++ {
		require.NotEqual(t, canon.BrightnessInvalid, spec.Table[b])
	}
}

func TestFixedBrightnessPanicsOnHole(t *testing.T) {
	require.Panics(t, func() {
		FixedBrightness("brightness.bad", B(canon.BranchTi), nil, nil, nil, nil) // 11 seats unassigned
	})
}

func TestFixedBrightnessPanicsOnDuplicate(t *testing.T) {
	require.Panics(t, func() {
		FixedBrightness("brightness.dup", B(canon.BranchTi), B(canon.BranchTi), nil, nil, nil)
	})
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/convention/ -run TestFixedBrightness -v`
Expected: FAIL — `undefined: FixedBrightness`, `B`.

- [ ] **Step 3: Write the implementation**

`api/internal/core/convention/brightness.go`:
```go
// Package convention holds versioned, school-specific tables (brightness now;
// placement + transform later) and the StarRegistry, behind a Convention value.
// Brightness is a (convention, star, branch)-pure, table-backed resolver.
package convention

import "tuvi/internal/core/canon"

// BrightnessSpec is a star's full brightness table under one convention.
type BrightnessSpec struct {
	Kind  canon.BrightnessRuleKind
	Table [12]canon.Brightness // index = Branch
	Rule  canon.RuleID         // provenance / audit
}

// BrightnessResult is a resolved brightness with its provenance.
type BrightnessResult struct {
	Value canon.Brightness
	Rule  canon.RuleID
}

// B is a terse branch-list literal helper.
func B(bs ...canon.Branch) []canon.Branch { return bs }

// FixedBrightness builds a fully-specified branch table. It panics if any seat
// is assigned twice or left unassigned — a load-time guard against table holes.
func FixedBrightness(rule canon.RuleID, mieu, vuong, dac, binh, ham []canon.Branch) BrightnessSpec {
	var table [12]canon.Brightness // zero = BrightnessInvalid
	put := func(bs []canon.Branch, v canon.Brightness) {
		for _, b := range bs {
			if table[b] != canon.BrightnessInvalid {
				panic("convention: duplicate brightness branch")
			}
			table[b] = v
		}
	}
	put(mieu, canon.BrightnessMieu)
	put(vuong, canon.BrightnessVuong)
	put(dac, canon.BrightnessDac)
	put(binh, canon.BrightnessBinh)
	put(ham, canon.BrightnessHam)
	for _, v := range table {
		if v == canon.BrightnessInvalid {
			panic("convention: missing brightness branch")
		}
	}
	return BrightnessSpec{Kind: canon.BrightnessRuleFixedBranchTable, Table: table, Rule: rule}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/convention/ -run TestFixedBrightness -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/convention/brightness.go internal/core/convention/brightness_test.go && git commit -m "feat(convention): brightness spec + FixedBrightness builder with hole guard"
```

---

### Task 4: `convention` — Convention value + `cohoc_vn_reference` + BrightnessClassicVN

**Files:**
- Create: `api/internal/core/convention/convention.go`
- Create: `api/internal/core/convention/classic_vn.go`
- Test: `api/internal/core/convention/convention_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/convention/convention_test.go`:
```go
package convention

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestCohocVNReferenceBrightness(t *testing.T) {
	c := CohocVNReference()
	require.Equal(t, ConventionID("cohoc_vn_reference"), c.ID)

	// spot-checks against the supplied classic tables
	require.Equal(t, canon.BrightnessMieu, c.Brightness(canon.StarThaiDuong, canon.BranchNgo).Value) // Thái Dương @ Ngọ = Miếu
	require.Equal(t, canon.BrightnessHam, c.Brightness(canon.StarThaiDuong, canon.BranchTy).Value)    // @ Tý = Hãm
	require.Equal(t, canon.BrightnessMieu, c.Brightness(canon.StarThaiAm, canon.BranchDau).Value)     // Thái Âm @ Dậu = Miếu
	require.Equal(t, canon.RuleID("brightness.classic.vn.thai_duong"),
		c.Brightness(canon.StarThaiDuong, canon.BranchNgo).Rule)

	// all 14 chính tinh have a full table; resolving any seat never yields Invalid
	for id := range BrightnessClassicVN {
		for b := canon.Branch(0); b < canon.BranchCount; b++ {
			require.NotEqual(t, canon.BrightnessInvalid, c.Brightness(id, b).Value)
		}
	}
}

func TestBrightnessNoneForUnlistedStar(t *testing.T) {
	// StarNone has no brightness table → BrightnessNone, no panic.
	got := CohocVNReference().Brightness(canon.StarNone, canon.BranchTy)
	require.Equal(t, canon.BrightnessNone, got.Value)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/convention/ -run "TestCohocVNReferenceBrightness|TestBrightnessNoneForUnlistedStar" -v`
Expected: FAIL — `undefined: CohocVNReference`, `ConventionID`, `BrightnessClassicVN`.

- [ ] **Step 3a: Write the Convention value**

`api/internal/core/convention/convention.go`:
```go
package convention

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/registry"
)

// ConventionID names a versioned school/convention.
type ConventionID string

// TableSet holds the convention-specific tables. Placement and Transform are
// stubs here (filled in M1d); Brightness is populated now.
type TableSet struct {
	Brightness map[canon.StarID]BrightnessSpec
	Placement  PlacementTables
	Transform  TransformTables
}

// PlacementTables and TransformTables are placeholders for M1d (an-sao rules,
// tứ hóa-by-stem). Declared now so Convention's shape is stable.
type PlacementTables struct{}
type TransformTables struct{}

// Convention bundles a star registry with its tables under a stable ID.
type Convention struct {
	ID       ConventionID
	Registry registry.StarRegistry
	Tables   TableSet
}

// Brightness resolves base brightness for (star, branch). A star with no table
// returns BrightnessNone; a table hole panics (FixedBrightness prevents holes).
func (c Convention) Brightness(star canon.StarID, b canon.Branch) BrightnessResult {
	spec, ok := c.Tables.Brightness[star]
	if !ok {
		return BrightnessResult{Value: canon.BrightnessNone, Rule: "brightness.none"}
	}
	v := spec.Table[b]
	if v == canon.BrightnessInvalid {
		panic("convention: invalid brightness table")
	}
	return BrightnessResult{Value: v, Rule: spec.Rule}
}
```

- [ ] **Step 3b: Write the classic tables + constructor**

`api/internal/core/convention/classic_vn.go` — transcribe the supplied `BrightnessClassicVN` (14 chính tinh) exactly, qualified to `canon`:
```go
package convention

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/registry"
)

// CohocVNReference is the v1 default convention: the classic VN chính-tinh
// brightness tables, validated against cohoc output in M1e.
func CohocVNReference() Convention {
	return Convention{
		ID:       "cohoc_vn_reference",
		Registry: registry.ClassicVN(),
		Tables:   TableSet{Brightness: BrightnessClassicVN},
	}
}

// BrightnessClassicVN — classic Vietnamese chính-tinh brightness, per the
// project design. Values are a named convention, not universal truth; validated
// vs cohoc in M1e. The FixedBrightness guard requires all 12 seats per star.
var BrightnessClassicVN = map[canon.StarID]BrightnessSpec{
	canon.StarTuVi: FixedBrightness("brightness.classic.vn.tu_vi",
		B(canon.BranchTi, canon.BranchNgo, canon.BranchDan, canon.BranchThan),
		B(canon.BranchThin, canon.BranchTuat),
		B(canon.BranchSuu, canon.BranchMui),
		B(canon.BranchHoi, canon.BranchTy, canon.BranchMao, canon.BranchDau),
		nil,
	),
	canon.StarThienCo: FixedBrightness("brightness.classic.vn.thien_co",
		B(canon.BranchThin, canon.BranchTuat, canon.BranchMao, canon.BranchDau),
		B(canon.BranchTi, canon.BranchThan),
		B(canon.BranchTy, canon.BranchNgo, canon.BranchSuu, canon.BranchMui),
		nil,
		B(canon.BranchDan, canon.BranchHoi),
	),
	canon.StarThaiDuong: FixedBrightness("brightness.classic.vn.thai_duong",
		B(canon.BranchTi, canon.BranchNgo),
		B(canon.BranchDan, canon.BranchMao, canon.BranchThin),
		B(canon.BranchSuu, canon.BranchMui),
		nil,
		B(canon.BranchThan, canon.BranchDau, canon.BranchTuat, canon.BranchHoi, canon.BranchTy),
	),
	canon.StarVuKhuc: FixedBrightness("brightness.classic.vn.vu_khuc",
		B(canon.BranchThin, canon.BranchTuat, canon.BranchSuu, canon.BranchMui),
		B(canon.BranchDan, canon.BranchThan, canon.BranchTy, canon.BranchNgo),
		B(canon.BranchMao, canon.BranchDau),
		nil,
		B(canon.BranchTi, canon.BranchHoi),
	),
	canon.StarThienDong: FixedBrightness("brightness.classic.vn.thien_dong",
		B(canon.BranchDan, canon.BranchThan),
		B(canon.BranchTy),
		B(canon.BranchMao, canon.BranchTi, canon.BranchHoi),
		nil,
		B(canon.BranchThin, canon.BranchTuat, canon.BranchSuu, canon.BranchMui, canon.BranchNgo, canon.BranchDau),
	),
	canon.StarLiemTrinh: FixedBrightness("brightness.classic.vn.liem_trinh",
		B(canon.BranchThin, canon.BranchTuat),
		B(canon.BranchTy, canon.BranchNgo, canon.BranchDan, canon.BranchThan),
		B(canon.BranchSuu, canon.BranchMui),
		nil,
		B(canon.BranchTi, canon.BranchHoi, canon.BranchMao, canon.BranchDau),
	),
	canon.StarThienPhu: FixedBrightness("brightness.classic.vn.thien_phu",
		B(canon.BranchDan, canon.BranchThan, canon.BranchTy, canon.BranchNgo),
		B(canon.BranchThin, canon.BranchTuat),
		B(canon.BranchTi, canon.BranchHoi, canon.BranchMui),
		B(canon.BranchMao, canon.BranchDau, canon.BranchSuu),
		nil,
	),
	canon.StarThaiAm: FixedBrightness("brightness.classic.vn.thai_am",
		B(canon.BranchDau, canon.BranchTuat, canon.BranchHoi),
		B(canon.BranchThan, canon.BranchTy),
		B(canon.BranchSuu, canon.BranchMui),
		nil,
		B(canon.BranchDan, canon.BranchMao, canon.BranchThin, canon.BranchTi, canon.BranchNgo),
	),
	canon.StarThamLang: FixedBrightness("brightness.classic.vn.tham_lang",
		B(canon.BranchSuu, canon.BranchMui),
		B(canon.BranchThin, canon.BranchTuat),
		B(canon.BranchDan, canon.BranchThan),
		nil,
		B(canon.BranchTi, canon.BranchHoi, canon.BranchTy, canon.BranchNgo, canon.BranchMao, canon.BranchDau),
	),
	canon.StarCuMon: FixedBrightness("brightness.classic.vn.cu_mon",
		B(canon.BranchMao, canon.BranchDau),
		B(canon.BranchTy, canon.BranchNgo, canon.BranchDan),
		B(canon.BranchThan, canon.BranchHoi),
		nil,
		B(canon.BranchThin, canon.BranchTuat, canon.BranchSuu, canon.BranchMui, canon.BranchTi),
	),
	canon.StarThienTuong: FixedBrightness("brightness.classic.vn.thien_tuong",
		B(canon.BranchDan, canon.BranchThan),
		B(canon.BranchThin, canon.BranchTuat, canon.BranchTy, canon.BranchNgo),
		B(canon.BranchSuu, canon.BranchMui, canon.BranchTi, canon.BranchHoi),
		nil,
		B(canon.BranchMao, canon.BranchDau),
	),
	canon.StarThienLuong: FixedBrightness("brightness.classic.vn.thien_luong",
		B(canon.BranchNgo, canon.BranchThin, canon.BranchTuat),
		B(canon.BranchTy, canon.BranchMao, canon.BranchDan, canon.BranchThan),
		B(canon.BranchSuu, canon.BranchMui),
		nil,
		B(canon.BranchDau, canon.BranchTi, canon.BranchHoi),
	),
	canon.StarThatSat: FixedBrightness("brightness.classic.vn.that_sat",
		B(canon.BranchDan, canon.BranchThan, canon.BranchTy, canon.BranchNgo),
		B(canon.BranchTi, canon.BranchHoi),
		B(canon.BranchSuu, canon.BranchMui),
		nil,
		B(canon.BranchMao, canon.BranchDau, canon.BranchThin, canon.BranchTuat),
	),
	canon.StarPhaQuan: FixedBrightness("brightness.classic.vn.pha_quan",
		B(canon.BranchTy, canon.BranchNgo),
		B(canon.BranchSuu, canon.BranchMui),
		B(canon.BranchThin, canon.BranchTuat),
		nil,
		B(canon.BranchMao, canon.BranchDau, canon.BranchDan, canon.BranchThan, canon.BranchTi, canon.BranchHoi),
	),
}
```

> **Transcription note for the implementer:** copy the branch-lists exactly as written above. If `FixedBrightness` panics at test time with "missing"/"duplicate brightness branch", a table doesn't cover all 12 seats — re-check that star's lists against this plan; do NOT silently adjust values.

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/convention/ -v`
Expected: PASS — including the loop asserting all 14 tables resolve with no `Invalid`.

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/convention/convention.go internal/core/convention/classic_vn.go internal/core/convention/convention_test.go && git commit -m "feat(convention): Convention value + cohoc_vn_reference + BrightnessClassicVN (14 chính tinh)"
```

---

### Task 5: Module smoke check

**Files:** (no new files — a gate)

- [ ] **Step 1: Run the whole module**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./... && go vet ./... && go build ./...`
Expected: PASS, no vet warnings.

- [ ] **Step 2: Confirm import-cleanliness**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go list -deps ./internal/core/convention | grep -E "net/http|database/sql|^os$" || echo "clean: no I/O deps"`
Expected: `clean: no I/O deps`. (canon → none; registry → canon; convention → canon + registry.)

---

## Self-Review

**Spec coverage (M1c-1 slice of §13):** revised `canon.Brightness` + `BrightnessRuleKind` (Task 1) ✓; `ElementUnknown`/`BureauUnknown` sentinels (Task 1) ✓; `RuleID` relocated to canon (Task 1) ✓; `StarDef` registry, chính-tinh seed (Task 2) ✓; `BrightnessSpec`/`FixedBrightness`/`B` with hole guard (Task 3) ✓; `Convention`/`TableSet`/`ConventionID`/`Convention.Brightness` + `cohoc_vn_reference` + `BrightnessClassicVN` (Task 4) ✓. **Deferred by design:** the strength layer (`EffectiveStrength`/`StrengthModifier`/`ResolvedPlacement`) → M2 `resolve`; `SolarArc`/`LunarArc` kinds exist but Thái Dương/Âm still use `FixedBranchTable` here (arc kinds are wired in only if/when we add the explainable provenance — not required for correct values); the remaining ~70 stars + Placement/Transform tables → M1c-2 / M1d; the brightness-vs-cohoc differential → M1e.

**Placeholder scan:** none — all code complete; the 14 tables are supplied verbatim; `PlacementTables`/`TransformTables` are intentional empty stubs (documented) so `Convention`'s shape is stable for M1d.

**Type consistency:** `canon.RuleID` now the single home (chart updated); `canon.Brightness` levels romanized (`BrightnessMieu`…); `BrightnessSpec.Rule`/`BrightnessResult.Rule` are `canon.RuleID`; `Convention.Brightness` returns `BrightnessResult`; registry `StarDef` carries no brightness (convention-scoped, per the reconciliation). `BranchTi`=Tỵ / `BranchTy`=Tý used consistently in the tables (matches M1a).
