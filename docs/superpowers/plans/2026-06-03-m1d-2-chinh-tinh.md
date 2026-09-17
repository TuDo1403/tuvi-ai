# M1d-2 — Chính-tinh placement (Tử Vi + the 14 main stars), oracle-validated

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Place the 14 chính tinh — locate Tử Vi by (Cục, lunar day), lay the Tử Vi group + the Thiên Phủ group at their fixed offsets — emit them as natal `Placement`s into `NatalChart`, and validate against the 36 cohoc charts with a chính-tinh differential.

**Architecture:** Extend the `ansao` engine. Pure formulas, all verified against chart-1 §14 (every star + all four conjunctions). `Build` gains a placement step that fills `nc.Placements` + `nc.BySeat` via `chart.IndexBySeat`.

**Tech Stack:** Go 1.23, testify.

> **Verified formulas** (chart 1: Hỏa-lục-cục, lunar day 25 → Tử Vi at Sửu):
> - Tử Vi: `b=(C - day%C)%C; q=(day+b)/C; base=Dần.Add(q-1); tuvi = b even ? base.Add(b) : base.Add(-b)`.
> - Tử Vi group (offsets from tuvi): TuVi 0, ThienCo −1, ThaiDuong −3, VuKhuc −4, ThienDong −5, LiemTrinh −8.
> - Thiên Phủ = `(4 - tuvi) mod 12` (Tử–Phủ conjoin at Dần/Thân).
> - Thiên Phủ group (offsets from thienPhu): ThienPhu 0, ThaiAm +1, ThamLang +2, CuMon +3, ThienTuong +4, ThienLuong +5, ThatSat +6, PhaQuan +10.
> Cross-checked: Tử-Phá@Sửu, Liêm-Tham@Tỵ, Đồng-Lương@Thân, Vũ-Sát@Dậu — all match cohoc.

---

### Task 1: chính-tinh placement formulas (pure)

**Files:**
- Create: `api/internal/core/ansao/chinhtinh.go`
- Test: `api/internal/core/ansao/chinhtinh_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/ansao/chinhtinh_test.go`:
```go
package ansao

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestTuViPosition(t *testing.T) {
	require.Equal(t, canon.BranchSuu, TuViPosition(6, 25)) // Hỏa lục, day 25 → Sửu (chart 1)
	require.Equal(t, canon.BranchNgo, TuViPosition(5, 25)) // Thổ ngũ, day 25 → Ngọ
}

func TestPlaceChinhTinh(t *testing.T) {
	// Tử Vi at Sửu (chart 1) — full 14-star layout incl. all four conjunctions.
	want := map[canon.StarID]canon.Branch{
		canon.StarTuVi:      canon.BranchSuu,
		canon.StarThienCo:   canon.BranchTy,
		canon.StarThaiDuong: canon.BranchTuat,
		canon.StarVuKhuc:    canon.BranchDau,
		canon.StarThienDong: canon.BranchThan,
		canon.StarLiemTrinh: canon.BranchTi, // Tỵ — with Tham Lang
		canon.StarThienPhu:  canon.BranchMao,
		canon.StarThaiAm:    canon.BranchThin,
		canon.StarThamLang:  canon.BranchTi, // Tỵ — Liêm-Tham conjoin
		canon.StarCuMon:     canon.BranchNgo,
		canon.StarThienTuong: canon.BranchMui,
		canon.StarThienLuong: canon.BranchThan, // Đồng-Lương conjoin
		canon.StarThatSat:   canon.BranchDau,  // Vũ-Sát conjoin
		canon.StarPhaQuan:   canon.BranchSuu,  // Tử-Phá conjoin
	}
	got := map[canon.StarID]canon.Branch{}
	for _, p := range PlaceChinhTinh(canon.BranchSuu) {
		got[p.ID] = p.At
	}
	require.Len(t, got, 14)
	for id, br := range want {
		require.Equalf(t, br, got[id], "star %d", id)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/ansao/ -run "TestTuViPosition|TestPlaceChinhTinh" -v`
Expected: FAIL — undefined `TuViPosition`, `PlaceChinhTinh`.

- [ ] **Step 3: Write the implementation**

`api/internal/core/ansao/chinhtinh.go`:
```go
package ansao

import (
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

// TuViPosition locates Tử Vi from the Cục number (2..6) and the lunar day (1..30).
// Borrow b to the next multiple of the Cục; the quotient counts forward from Dần;
// then move by b — forward if b is even, backward if b is odd.
func TuViPosition(bureau, lunarDay int) canon.Branch {
	b := (bureau - lunarDay%bureau) % bureau
	q := (lunarDay + b) / bureau
	base := canon.BranchDan.Add(q - 1)
	if b%2 == 0 {
		return base.Add(b)
	}
	return base.Add(-b)
}

type starOffset struct {
	id  canon.StarID
	off int
}

// Tử Vi group runs counter-clockwise (negative offsets) from Tử Vi.
var tuViGroup = []starOffset{
	{canon.StarTuVi, 0}, {canon.StarThienCo, -1}, {canon.StarThaiDuong, -3},
	{canon.StarVuKhuc, -4}, {canon.StarThienDong, -5}, {canon.StarLiemTrinh, -8},
}

// Thiên Phủ group runs clockwise (positive offsets) from Thiên Phủ.
var thienPhuGroup = []starOffset{
	{canon.StarThienPhu, 0}, {canon.StarThaiAm, 1}, {canon.StarThamLang, 2},
	{canon.StarCuMon, 3}, {canon.StarThienTuong, 4}, {canon.StarThienLuong, 5},
	{canon.StarThatSat, 6}, {canon.StarPhaQuan, 10},
}

// PlaceChinhTinh returns the 14 chính-tinh natal placements given Tử Vi's seat.
// Thiên Phủ mirrors Tử Vi about the Dần–Thân axis: (4 - tuvi) mod 12.
func PlaceChinhTinh(tuvi canon.Branch) []chart.Placement {
	thienPhu := canon.Branch((4 - int(tuvi) + 12) % 12)
	out := make([]chart.Placement, 0, 14)
	add := func(g []starOffset, origin canon.Branch, rule chart.RuleID) {
		for _, s := range g {
			out = append(out, chart.Placement{
				ID:     s.id,
				At:     origin.Add(s.off),
				Source: chart.SourceRef{Layer: canon.LayerNatal},
				Rule:   rule,
			})
		}
	}
	add(tuViGroup, tuvi, "ansao.chinh-tinh.tu-vi-group")
	add(thienPhuGroup, thienPhu, "ansao.chinh-tinh.thien-phu-group")
	return out
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/ansao/ -run "TestTuViPosition|TestPlaceChinhTinh" -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/ansao/chinhtinh.go internal/core/ansao/chinhtinh_test.go && git commit -m "feat(ansao): chính-tinh placement formulas (Tử Vi by Cục+day, 14 main stars)"
```

---

### Task 2: emit chính tinh into `Build`

**Files:**
- Modify: `api/internal/core/ansao/build.go`
- Test: `api/internal/core/ansao/build_test.go` (add a case)

- [ ] **Step 1: Add the failing test**

Append to `api/internal/core/ansao/build_test.go`:
```go
func TestBuildPlacesChinhTinh(t *testing.T) {
	// 1990-08-15 solar, male, hour 12 (Ngọ) → Tử Vi & Phá Quân at Mệnh (Sửu).
	s := SubjectFromSolar(15, 8, 1990, 12, 0, true)
	nc, err := Build(s, convention.CohocVNReference())
	require.NoError(t, err)

	menh := nc.SeatOf(canon.RoleSelf) // Sửu
	atMenh := map[canon.StarID]bool{}
	for _, p := range nc.NatalAt(menh) {
		atMenh[p.ID] = true
	}
	require.True(t, atMenh[canon.StarTuVi], "Tử Vi at Mệnh")
	require.True(t, atMenh[canon.StarPhaQuan], "Phá Quân at Mệnh (Tử-Phá conjoin)")

	// all 14 chính tinh placed exactly once, all natal layer
	count := 0
	for _, p := range nc.Placements {
		count++
		require.Equal(t, canon.LayerNatal, p.Source.Layer)
	}
	require.Equal(t, 14, count)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/ansao/ -run TestBuildPlacesChinhTinh -v`
Expected: FAIL — `nc.Placements` empty (Build doesn't place stars yet).

- [ ] **Step 3: Wire placement into `Build`**

In `build.go`, after the đại-hạn loop and before computing `BuildHash`, add:
```go
	// chính tinh
	cucNum := chart.BureauNumber(nc.Meta.Bureau)
	tuvi := TuViPosition(cucNum, int(s.LunarDay))
	nc.Placements, nc.BySeat = chart.IndexBySeat(PlaceChinhTinh(tuvi))
```
(`cucNum` may already be computed as `cuc` for the đại-hạn loop — reuse that variable rather than recomputing; keep one `BureauNumber` call.)

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/ansao/ -v`
Expected: PASS (frame tests + the new placement test).

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/ansao/build.go internal/core/ansao/build_test.go && git commit -m "feat(ansao): place 14 chính tinh in Build"
```

---

### Task 3: Chính-tinh differential vs 36 cohoc charts (the proof)

**Files:**
- Create: `api/internal/oracle/chinhtinh_diff_test.go`

- [ ] **Step 1: Write the differential**

`api/internal/oracle/chinhtinh_diff_test.go`:
```go
package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
)

var chinhTinh = []canon.StarID{
	canon.StarTuVi, canon.StarThienCo, canon.StarThaiDuong, canon.StarVuKhuc,
	canon.StarThienDong, canon.StarLiemTrinh, canon.StarThienPhu, canon.StarThaiAm,
	canon.StarThamLang, canon.StarCuMon, canon.StarThienTuong, canon.StarThienLuong,
	canon.StarThatSat, canon.StarPhaQuan,
}

func subjectOf(f Fixture) chart.Subject {
	if f.Input.Solar {
		return ansao.SubjectFromSolar(f.Input.Day, f.Input.Month, f.Input.Year, f.Input.Hour, f.Input.Minute, f.Input.Male)
	}
	return ansao.SubjectFromLunar(f.Input.Day, f.Input.Month, f.Input.Year, false, f.Input.Hour, f.Input.Male)
}

// cohoc's natal branch for each chính tinh in an adapted chart.
func cohocChinhTinh(oc OracleChart) map[canon.StarID]canon.Branch {
	m := map[canon.StarID]canon.Branch{}
	for _, s := range oc.Seats {
		for _, p := range s.Placements {
			if p.Layer == canon.LayerNatal && p.Known {
				m[p.Star] = s.Branch
			}
		}
	}
	return m
}

func TestChinhTinhDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)
		nc, err := ansao.Build(subjectOf(f), conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range chinhTinh {
			require.Equalf(t, theirs[id], ours[id], "%s: chính tinh %d", f.Name, id)
		}
	}
}
```

- [ ] **Step 2: Run the differential**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/oracle/ -run TestChinhTinhDifferential -v`
Expected: **PASS over all 36 fixtures.** On failure, the message names the chart + star. Triage: a Tử Vi mismatch on *some* charts → the Cục+day formula's borrow/parity edge (report the failing day/Cục); a single-star offset mismatch → that star's offset; a whole-chart shift → Tử Vi base. Report failures as DONE_WITH_CONCERNS with specifics; never loosen the differential.

- [ ] **Step 3: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/oracle/chinhtinh_diff_test.go && git commit -m "test(oracle): chính-tinh placement differential vs 36 charts"
```

---

### Task 4: Module smoke

- [ ] **Step 1:** `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./... && go vet ./... && go build ./...` — all green.

---

## Self-Review

**Spec coverage:** Tử Vi by Cục+day + the 14 chính tinh (Task 1) ✓; emitted as natal Placements in `Build` with `IndexBySeat` (Task 2) ✓; 36-chart chính-tinh differential (Task 3) ✓. Phụ tinh (+24 gap stars) → M1d-3; vòng Tràng Sinh + Tuần/Triệt → M1d-4.

**Placeholder scan:** none — formulas verified against chart-1 §14 (all 14 stars + 4 conjunctions); the differential is the broad proof.

**Type consistency:** `TuViPosition(int, int) canon.Branch`; `PlaceChinhTinh(canon.Branch) []chart.Placement` with `Source.Layer=LayerNatal` + `RuleID`s; `Build` sets `nc.Placements`/`nc.BySeat` via `chart.IndexBySeat`. The frame differential is unaffected (placements are additive; frame facts unchanged).
