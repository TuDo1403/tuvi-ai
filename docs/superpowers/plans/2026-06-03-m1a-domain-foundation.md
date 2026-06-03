# M1a — Domain Foundation (canon + chart) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the pure, deterministic foundation of the Tử Vi engine — canonical identities, the Earthly-Branch ring algebra (all relationships as arithmetic), and the immutable chart data structures — fully test-driven, with zero I/O.

**Architecture:** A pure island under `api/internal/core/`. `canon` holds codes with no display text (Vietnamese lives in the lexicon, later). `chart` holds the relationship arithmetic (modular over the 12-branch ring) and the immutable `NatalChart` value model (`Seat` skeleton + normalized `Placement`s + `BySeat` ranges + `MarkerSpan`s). No calendar, no *an sao*, no DB — those are later plans that build on these types.

**Tech Stack:** Go 1.23, `github.com/stretchr/testify` for assertions. Module `tuvi` at `api/go.mod`.

> **⚠️ Confirm before executing:** branch/stem identifiers use **romanized Hán-Việt ASCII** (`BranchTy`/`BranchTi`, `StemGiap`…), disambiguating Tý→`Ty` / Tỵ→`Ti`, so code stays 1:1 with the algorithm doc. Alternative is English zodiac names (`BranchRat`…). All other identities (roles, elements, relations) are English. Flag now if you prefer the alternative — it's a pervasive rename.

---

### Task 1: Bootstrap the `api/` Go module

**Files:**
- Create: `api/go.mod`
- Create: `api/Makefile`
- Create: `api/.gitignore`

- [ ] **Step 1: Create the module**

`api/go.mod`:
```
module tuvi

go 1.23.0
```

- [ ] **Step 2: Add the test dependency**

Run:
```bash
cd api && go get github.com/stretchr/testify@v1.10.0 && go mod tidy
```
Expected: `go.mod` gains `require github.com/stretchr/testify v1.10.0` and `go.sum` is written.

- [ ] **Step 3: Add a Makefile**

`api/Makefile`:
```makefile
.PHONY: test lint tidy
test:
	go test ./...
lint:
	go vet ./...
tidy:
	go mod tidy
```

- [ ] **Step 4: Add `api/.gitignore`**

`api/.gitignore`:
```
/bin/
*.test
*.out
```

- [ ] **Step 5: Verify the module builds**

Run: `cd api && go build ./... && go test ./...`
Expected: `no test files` / success, no errors.

- [ ] **Step 6: Commit**

```bash
cd api && git add go.mod go.sum Makefile .gitignore && git commit -m "chore(api): bootstrap go module"
```

---

### Task 2: `canon` — Earthly Branches + ring arithmetic

**Files:**
- Create: `api/internal/core/canon/branch.go`
- Test: `api/internal/core/canon/branch_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/canon/branch_test.go`:
```go
package canon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBranchAdd(t *testing.T) {
	require.Equal(t, BranchNgo, BranchTy.Add(6))    // opposition: Tý + 6 = Ngọ
	require.Equal(t, BranchThin, BranchTuat.Add(6)) // 10 + 6 = 16 mod 12 = 4 (Thìn)
	require.Equal(t, BranchTy, BranchHoi.Add(1))    // wrap forward: 11 + 1 = 0
	require.Equal(t, BranchHoi, BranchTy.Add(-1))   // wrap backward: 0 - 1 = 11
	require.Equal(t, BranchTy, BranchTy.Add(12))    // full loop is identity
}

func TestBranchCount(t *testing.T) {
	require.Equal(t, Branch(0), BranchTy)
	require.Equal(t, Branch(11), BranchHoi)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd api && go test ./internal/core/canon/ -run TestBranch -v`
Expected: FAIL — `undefined: BranchTy` etc.

- [ ] **Step 3: Write minimal implementation**

`api/internal/core/canon/branch.go`:
```go
// Package canon holds the chart's canonical identities — pure codes with no
// display text. Vietnamese / Hán-Việt / chữ Hán names live in the lexicon,
// never here. No logic in the engine ever branches on a Vietnamese string.
package canon

// Branch is an Earthly Branch (Địa Chi): one of the 12 fixed seats of the chart
// ring, in canonical ring order. The visual board layout (GridCoord) is a
// separate presentation concern and is irrelevant to calculation.
type Branch uint8

const (
	BranchTy   Branch = iota // Tý
	BranchSuu                // Sửu
	BranchDan                // Dần
	BranchMao                // Mão
	BranchThin               // Thìn
	BranchTi                 // Tỵ  (romanized "Ti" to disambiguate from Tý)
	BranchNgo                // Ngọ
	BranchMui                // Mùi
	BranchThan               // Thân
	BranchDau                // Dậu
	BranchTuat               // Tuất
	BranchHoi                // Hợi
)

// BranchCount is the size of the ring.
const BranchCount = 12

// Add returns the branch n seats away around the ring; n may be negative.
func (b Branch) Add(n int) Branch {
	x := (int(b) + n) % BranchCount
	if x < 0 {
		x += BranchCount
	}
	return Branch(x)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd api && go test ./internal/core/canon/ -run TestBranch -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd api && git add internal/core/canon/branch.go internal/core/canon/branch_test.go && git commit -m "feat(canon): earthly branches + ring arithmetic"
```

---

### Task 3: `canon` — Heavenly Stems + the remaining enums

**Files:**
- Create: `api/internal/core/canon/stem.go`
- Create: `api/internal/core/canon/enums.go`
- Test: `api/internal/core/canon/enums_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/canon/enums_test.go`:
```go
package canon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStemAdd(t *testing.T) {
	require.Equal(t, StemGiap, StemQuy.Add(1)) // 9 + 1 = 10 mod 10 = 0
	require.Equal(t, StemQuy, StemGiap.Add(-1))
	require.Equal(t, StemCount, 10)
}

func TestEnumRanges(t *testing.T) {
	require.Equal(t, PalaceRole(11), RoleParents)  // 12 roles, 0..11
	require.Equal(t, Transform(3), TransformKy)    // 4 transforms
	require.Equal(t, LifeStage(11), LifeNurture)   // 12 life stages
	require.Equal(t, SourceLayer(0), LayerNatal)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd api && go test ./internal/core/canon/ -run "TestStemAdd|TestEnumRanges" -v`
Expected: FAIL — undefined identifiers.

- [ ] **Step 3: Write minimal implementation**

`api/internal/core/canon/stem.go`:
```go
package canon

// Stem is a Heavenly Stem (Thiên Can): one of 10, in canonical order.
type Stem uint8

const (
	StemGiap Stem = iota // Giáp
	StemAt               // Ất
	StemBinh             // Bính
	StemDinh             // Đinh
	StemMau              // Mậu
	StemKy               // Kỷ
	StemCanh             // Canh
	StemTan              // Tân
	StemNham             // Nhâm
	StemQuy              // Quý
)

// StemCount is the number of Heavenly Stems.
const StemCount = 10

// Add returns the stem n steps away around the 10-cycle; n may be negative.
func (s Stem) Add(n int) Stem {
	x := (int(s) + n) % StemCount
	if x < 0 {
		x += StemCount
	}
	return Stem(x)
}
```

`api/internal/core/canon/enums.go`:
```go
package canon

// Element is one of the Five Elements (Ngũ Hành).
type Element uint8

const (
	ElementMetal Element = iota // Kim
	ElementWood                 // Mộc
	ElementWater                // Thủy
	ElementFire                 // Hỏa
	ElementEarth                // Thổ
)

// Polarity is Yin/Yang (Âm/Dương).
type Polarity uint8

const (
	Yang Polarity = iota // Dương
	Yin                  // Âm
)

// PalaceRole is one of the 12 cung, in canonical order from Mệnh.
type PalaceRole uint8

const (
	RoleSelf     PalaceRole = iota // Mệnh
	RoleSiblings                   // Huynh Đệ
	RoleSpouse                     // Phu Thê
	RoleChildren                   // Tử Tức
	RoleWealth                     // Tài Bạch
	RoleHealth                     // Tật Ách
	RoleTravel                     // Thiên Di
	RoleFriends                    // Nô Bộc
	RoleCareer                     // Quan Lộc
	RoleProperty                   // Điền Trạch
	RoleFortune                    // Phúc Đức
	RoleParents                    // Phụ Mẫu
)

// RoleCount is the number of palaces.
const RoleCount = 12

// StarKind groups stars by gross category (chính/phụ/cát/sát).
type StarKind uint8

const (
	StarMajor   StarKind = iota // chính tinh
	StarAssist                  // phụ tinh
	StarBenefic                 // cát tinh
	StarMalefic                 // sát tinh
	StarMisc
)

// Brightness is đắc địa level; BrightUnknown means "not applicable / unset".
type Brightness uint8

const (
	BrightUnknown    Brightness = iota
	BrightTemple                // Miếu (M)
	BrightProsperous            // Vượng (V)
	BrightGain                  // Đắc (Đ)
	BrightEven                  // Bình (B)
	BrightFallen                // Hãm (H)
)

// Transform is one of the Tứ Hóa.
type Transform uint8

const (
	TransformLoc   Transform = iota // Hóa Lộc
	TransformQuyen                  // Hóa Quyền
	TransformKhoa                   // Hóa Khoa
	TransformKy                     // Hóa Kỵ
)

// TransformCount is the number of transformations.
const TransformCount = 4

// LifeStage is one of the 12 vòng Tràng Sinh stages, in cycle order.
type LifeStage uint8

const (
	LifeBirth   LifeStage = iota // Trường Sinh
	LifeBath                     // Mộc Dục
	LifeCap                      // Quan Đới
	LifeOffice                   // Lâm Quan
	LifePeak                     // Đế Vượng
	LifeDecline                  // Suy
	LifeSick                     // Bệnh
	LifeDeath                    // Tử
	LifeTomb                     // Mộ
	LifeExtinct                  // Tuyệt
	LifeConceive                 // Thai
	LifeNurture                  // Dưỡng
)

// SourceLayer says which temporal layer placed a star.
type SourceLayer uint8

const (
	LayerNatal      SourceLayer = iota // bản mệnh
	LayerMajorCycle                    // đại vận (Đ.)
	LayerAnnual                        // lưu niên (L.)
	LayerMonthly
	LayerDaily
	LayerHourly
)

// MarkerKind is the kind of boundary marker (Tuần/Triệt).
type MarkerKind uint8

const (
	MarkerTuan  MarkerKind = iota // Tuần
	MarkerTriet                   // Triệt
)

// RelationKind labels a graph edge.
type RelationKind uint8

const (
	EdgeContains RelationKind = iota
	EdgeHasRole
	EdgeBodySeat
	EdgeOpposes
	EdgeTriad
	EdgeFlanks
	EdgeHarmonizes
	EdgeTransforms
	EdgeActivatedByCycle
	EdgeAffectedByMarker
	EdgeFormsPattern
)

// StarID is the registry key for a star (StarDef lives in package registry).
type StarID uint16
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd api && go test ./internal/core/canon/ -v`
Expected: PASS (all canon tests).

- [ ] **Step 5: Commit**

```bash
cd api && git add internal/core/canon/stem.go internal/core/canon/enums.go internal/core/canon/enums_test.go && git commit -m "feat(canon): stems, elements, roles, brightness, transforms, layers"
```

---

### Task 4: `canon` — source-layered TransformBits

**Files:**
- Create: `api/internal/core/canon/transformbits.go`
- Test: `api/internal/core/canon/transformbits_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/canon/transformbits_test.go`:
```go
package canon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTransformBitsLayered(t *testing.T) {
	var b TransformBits
	b = b.Set(LayerNatal, TransformLoc)
	b = b.Set(LayerAnnual, TransformQuyen)

	require.True(t, b.Has(LayerNatal, TransformLoc))
	require.True(t, b.Has(LayerAnnual, TransformQuyen))
	// natal Lộc must NOT read as annual Lộc, nor as natal Quyền
	require.False(t, b.Has(LayerAnnual, TransformLoc))
	require.False(t, b.Has(LayerNatal, TransformQuyen))
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd api && go test ./internal/core/canon/ -run TestTransformBitsLayered -v`
Expected: FAIL — undefined `TransformBits`.

- [ ] **Step 3: Write minimal implementation**

`api/internal/core/canon/transformbits.go`:
```go
package canon

// TransformBits packs every (layer, transform) pair into one value, so a single
// star can carry, e.g., a natal Hóa Lộc AND an annual Hóa Quyền at once, each
// distinguishable. Bit index = layer*TransformCount + transform.
type TransformBits uint32

// TransformBit returns the single bit for one (layer, transform) pair.
func TransformBit(layer SourceLayer, t Transform) TransformBits {
	return 1 << (uint(layer)*uint(TransformCount) + uint(t))
}

// Set returns a copy with the (layer, transform) bit set.
func (b TransformBits) Set(layer SourceLayer, t Transform) TransformBits {
	return b | TransformBit(layer, t)
}

// Has reports whether the (layer, transform) bit is set.
func (b TransformBits) Has(layer SourceLayer, t Transform) bool {
	return b&TransformBit(layer, t) != 0
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd api && go test ./internal/core/canon/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd api && git add internal/core/canon/transformbits.go internal/core/canon/transformbits_test.go && git commit -m "feat(canon): source-layered transform bits"
```

---

### Task 5: `chart` — relationship arithmetic (the triangle)

**Files:**
- Create: `api/internal/core/chart/relations.go`
- Test: `api/internal/core/chart/relations_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/chart/relations_test.go`:
```go
package chart

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestOpposition(t *testing.T) {
	require.Equal(t, canon.BranchNgo, Opposition(canon.BranchTy))    // Tý ↔ Ngọ
	require.Equal(t, canon.BranchThin, Opposition(canon.BranchTuat)) // Tuất ↔ Thìn
}

func TestViewingSetMenhAtTuat(t *testing.T) {
	// Mệnh at Tuất → tam phương tứ chính = {Tuất, Dần, Ngọ, Thìn}
	// (Mệnh + Tài Bạch + Quan Lộc + Thiên Di)
	got := ViewingSet(canon.BranchTuat)
	require.ElementsMatch(t,
		[]canon.Branch{canon.BranchTuat, canon.BranchDan, canon.BranchNgo, canon.BranchThin},
		got[:])
}

func TestTriadIsWaterTrine(t *testing.T) {
	// Thủy trine: Thân, Tý, Thìn
	got := Triad(canon.BranchTy)
	require.ElementsMatch(t,
		[]canon.Branch{canon.BranchTy, canon.BranchThin, canon.BranchThan},
		got[:])
}

func TestHarmonyAllSixPairs(t *testing.T) {
	pairs := [][2]canon.Branch{
		{canon.BranchTy, canon.BranchSuu},
		{canon.BranchDan, canon.BranchHoi},
		{canon.BranchMao, canon.BranchTuat},
		{canon.BranchThin, canon.BranchDau},
		{canon.BranchTi, canon.BranchThan},
		{canon.BranchNgo, canon.BranchMui},
	}
	for _, p := range pairs {
		require.Equal(t, p[1], Harmony(p[0]), "harmony of %d", p[0])
		require.Equal(t, p[0], Harmony(p[1]), "harmony of %d", p[1])
	}
}

func TestFlanking(t *testing.T) {
	l, r := Flanking(canon.BranchTy)
	require.Equal(t, canon.BranchHoi, l)
	require.Equal(t, canon.BranchSuu, r)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd api && go test ./internal/core/chart/ -v`
Expected: FAIL — undefined `Opposition` etc.

- [ ] **Step 3: Write minimal implementation**

`api/internal/core/chart/relations.go`:
```go
// Package chart holds the immutable natal chart model and the relationship
// algebra over the fixed Earthly-Branch ring. Relationships are pure modular
// arithmetic on canonical branch positions — never stored, never able to drift.
// They use canonical ring order, NOT the visual board layout.
package chart

import "tuvi/internal/core/canon"

// Opposition returns the directly-opposing seat (xung chiếu), 6 seats away.
func Opposition(b canon.Branch) canon.Branch { return b.Add(6) }

// Triad returns the three seats of a trine (tam hợp): b and b±4.
func Triad(b canon.Branch) [3]canon.Branch {
	return [3]canon.Branch{b, b.Add(4), b.Add(-4)}
}

// ViewingSet returns the four seats a palace is judged with
// (tam phương tứ chính): the trine {b, b±4} plus the opposition {b+6}.
func ViewingSet(b canon.Branch) [4]canon.Branch {
	return [4]canon.Branch{b, b.Add(4), b.Add(-4), b.Add(6)}
}

// Harmony returns the secondary-harmony partner (nhị hợp): (1 - b) mod 12.
func Harmony(b canon.Branch) canon.Branch {
	return canon.Branch((1 - int(b) + canon.BranchCount) % canon.BranchCount)
}

// Flanking returns the two adjacent seats (giáp): b-1 and b+1.
func Flanking(b canon.Branch) (left, right canon.Branch) {
	return b.Add(-1), b.Add(1)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd api && go test ./internal/core/chart/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd api && git add internal/core/chart/relations.go internal/core/chart/relations_test.go && git commit -m "feat(chart): branch relationship algebra (triad, opposition, harmony, flanking)"
```

---

### Task 6: `chart` — immutable structures + `BySeat` index

**Files:**
- Create: `api/internal/core/chart/types.go`
- Create: `api/internal/core/chart/index.go`
- Test: `api/internal/core/chart/index_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/chart/index_test.go`:
```go
package chart

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestIndexBySeatGroupsContiguously(t *testing.T) {
	// Deliberately unsorted input across three seats.
	in := []Placement{
		{ID: 10, At: canon.BranchNgo},
		{ID: 20, At: canon.BranchTy},
		{ID: 11, At: canon.BranchNgo},
		{ID: 21, At: canon.BranchTy},
		{ID: 30, At: canon.BranchTuat},
	}
	sorted, bySeat := IndexBySeat(in)

	// Every seat's range must point to a contiguous run all sharing that branch.
	for b := canon.Branch(0); b < canon.BranchCount; b++ {
		r := bySeat[b]
		for _, p := range sorted[r.Off : r.Off+r.Len] {
			require.Equal(t, b, p.At)
		}
	}
	require.Equal(t, uint16(2), bySeat[canon.BranchTy].Len)
	require.Equal(t, uint16(2), bySeat[canon.BranchNgo].Len)
	require.Equal(t, uint16(1), bySeat[canon.BranchTuat].Len)
	require.Equal(t, uint16(0), bySeat[canon.BranchDan].Len)
}

func TestNatalAtAndRoleAt(t *testing.T) {
	sorted, bySeat := IndexBySeat([]Placement{
		{ID: 1, At: canon.BranchTuat},
		{ID: 2, At: canon.BranchTuat},
	})
	c := &NatalChart{Placements: sorted, BySeat: bySeat}
	c.RoleAt[canon.RoleSelf] = canon.BranchTuat
	c.BodyAt = canon.BranchTy

	require.Len(t, c.NatalAt(canon.BranchTuat), 2)
	require.Empty(t, c.NatalAt(canon.BranchDan))
	require.Equal(t, canon.BranchTuat, c.SeatOf(canon.RoleSelf))
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd api && go test ./internal/core/chart/ -run "TestIndexBySeat|TestNatalAt" -v`
Expected: FAIL — undefined `Placement`, `IndexBySeat`, `NatalChart`.

- [ ] **Step 3: Write the type definitions**

`api/internal/core/chart/types.go`:
```go
package chart

import "tuvi/internal/core/canon"

// RuleID is a stable identifier for the an-sao rule that produced a fact;
// it is 1:1 with a section of docs/algorithm/an-sao.md (audit / explain).
type RuleID string

// ConventionID names the convention a chart was built under.
type ConventionID string

// PlacementFlags carries per-placement booleans (reserved; e.g. lưu duplicates).
type PlacementFlags uint16

// Range is a contiguous window [Off, Off+Len) into a Placements slice.
type Range struct {
	Off uint16
	Len uint16
}

// SourceRef records which temporal layer (and which source can/chi) placed a star.
type SourceRef struct {
	Layer  canon.SourceLayer
	Year   int16 // 0 for natal
	Stem   canon.Stem
	Branch canon.Branch
}

// Placement is a normalized star placement — the SINGLE model for natal,
// đại vận, lưu niên, and flowing tứ hóa stars. Brightness/transforms are NOT
// stored here; they are resolved later (package resolve) from registry+convention.
type Placement struct {
	ID     canon.StarID
	At     canon.Branch
	Source SourceRef
	Flags  PlacementFlags
	Rule   RuleID
}

// Seat is the permanent skeleton of a palace at a fixed branch position.
type Seat struct {
	Branch        canon.Branch
	Stem          canon.Stem
	Role          canon.PalaceRole
	Element       canon.Element // nạp âm; convention-derived (may be unset)
	MajorStartAge uint8         // đại vận start age (6,16,26…)
	LifeStage     canon.LifeStage
	IsBodySeat    bool // Thân cư here
}

// MarkerSpan models Tuần/Triệt as a boundary effect over two adjacent seats.
type MarkerSpan struct {
	Kind   canon.MarkerKind
	Seats  [2]canon.Branch
	Source SourceRef
	Rule   RuleID
}

// Affects reports whether the span touches branch b.
func (m MarkerSpan) Affects(b canon.Branch) bool {
	return m.Seats[0] == b || m.Seats[1] == b
}

// Bureau is the element class (Cục) that drives Tử Vi placement and đại vận.
type Bureau uint8

const (
	BureauWater2 Bureau = iota // Thủy nhị cục
	BureauWood3                // Mộc tam cục
	BureauMetal4               // Kim tứ cục
	BureauEarth5               // Thổ ngũ cục
	BureauFire6                // Hỏa lục cục
)

// Subject is the birth input in lunar coordinates (solar→lunar is done in
// package calendar, a later plan). It is the immutable seed of a chart.
type Subject struct {
	LunarDay   uint8
	LunarMonth uint8
	LeapMonth  bool
	YearStem   canon.Stem
	YearBranch canon.Branch
	HourBranch canon.Branch
	Male       bool
}

// NatalMeta holds chart-level derived facts (filled by the an-sao engine later).
type NatalMeta struct {
	Polarity canon.Polarity
	Bureau   Bureau
	Forward  bool // đại hạn direction (thuận) from âm-dương × gender
}

// NatalChart is the immutable, timeless natal chart. Time-specific facts
// (đại vận/lưu niên overlays) are NEVER written here — they belong to a
// projected ChartView (later plan).
type NatalChart struct {
	Subject    Subject
	Convention ConventionID
	Meta       NatalMeta
	Seats      [canon.BranchCount]Seat // index = branch position
	Placements []Placement           // natal only, grouped by branch via BySeat
	BySeat     [canon.BranchCount]Range
	Markers    []MarkerSpan
	RoleAt     [canon.RoleCount]canon.Branch // role → branch (O(1) lookup)
	BodyAt     canon.Branch
	BuildHash  [32]byte
}

// NatalAt returns the natal placements on seat b (zero-allocation slice view).
func (c *NatalChart) NatalAt(b canon.Branch) []Placement {
	r := c.BySeat[b]
	return c.Placements[r.Off : r.Off+r.Len]
}

// SeatOf returns the branch a palace role occupies.
func (c *NatalChart) SeatOf(role canon.PalaceRole) canon.Branch {
	return c.RoleAt[role]
}
```

- [ ] **Step 4: Write the indexer**

`api/internal/core/chart/index.go`:
```go
package chart

import (
	"sort"

	"tuvi/internal/core/canon"
)

// IndexBySeat returns the placements grouped contiguously by branch (stable
// within a branch) and the per-branch Range index. This is how a freshly built
// chart finalizes its immutable, allocation-free per-seat lookup.
func IndexBySeat(placements []Placement) (sorted []Placement, bySeat [canon.BranchCount]Range) {
	sorted = make([]Placement, len(placements))
	copy(sorted, placements)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].At < sorted[j].At
	})
	for i := range sorted {
		b := sorted[i].At
		if bySeat[b].Len == 0 {
			bySeat[b].Off = uint16(i)
		}
		bySeat[b].Len++
	}
	return sorted, bySeat
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `cd api && go test ./internal/core/chart/ -v`
Expected: PASS (relations + index tests).

- [ ] **Step 6: Commit**

```bash
cd api && git add internal/core/chart/types.go internal/core/chart/index.go internal/core/chart/index_test.go && git commit -m "feat(chart): immutable natal structures + BySeat index"
```

---

### Task 7: Full-package smoke check

**Files:**
- (no new files — a gate)

- [ ] **Step 1: Run the whole module's tests**

Run: `cd api && go test ./... && go vet ./...`
Expected: PASS, no vet warnings.

- [ ] **Step 2: Confirm the foundation is import-clean**

Run: `cd api && go build ./...`
Expected: success. `internal/core/canon` and `internal/core/chart` compile with no I/O imports (no `net/http`, `database/sql`, `os` beyond tests).

- [ ] **Step 3: Commit any tidy**

```bash
cd api && go mod tidy && git add -A && git commit -m "chore(core): tidy domain foundation" || echo "nothing to commit"
```

---

## Self-Review

**Spec coverage (M1a slice of §6):**
- §6.1 canonical identity → Tasks 2–4 (Branch, Stem, enums, StarID, TransformBits). ✓
- §6.2 Seat/Placement/SourceRef/MarkerSpan → Task 6. ✓
- §6.3 immutable `NatalChart` + `BySeat`/`NatalAt`/`RoleAt`/`BodyAt`/`BuildHash` → Task 6. ✓
- §6.4 relationship arithmetic → Task 5. ✓
- §6.6 `TransformBits` (source-layered) → Task 4. ✓
- Deferred (later plans, by design): `Convention` (M1c), brightness/`ResolvedPlacement` (`resolve`, M2), `ChartView`/`Project` (M2), `calendar` (M1b), `registry` (M1c), `ansao` builder + `BuildHash` computation (M1d).

**Placeholder scan:** No TBD/TODO; every code step shows complete code; every test step shows the assertion and the exact run command + expected result.

**Type consistency:** `canon.BranchCount`/`canon.RoleCount` used consistently for array sizes; `Branch.Add`/`Stem.Add` share the same signature; `Placement.At`, `NatalChart.BySeat`, `NatalAt`, `SeatOf`, `RoleAt` names match across Tasks 5–6; `RuleID`/`ConventionID` defined in Task 6 before use.

**Note:** `BuildHash` is declared here but only *populated* in M1d (the engine freeze step). That is intentional — the field exists in the foundation so downstream types compile; nothing in M1a reads it.
