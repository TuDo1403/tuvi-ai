# M1c-2 — Star catalog (phụ/cát/sát/tạp tinh)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Extend the `StarID` set and the `ClassicVN` registry with the remaining ~55 phụ/cát/sát/tạp tinh transcribed from the reference catalog `internal/tool/chart/data.go`, so the registry holds the full star universe the an-sao engine (M1d) will place.

**Architecture:** Append-only to `canon/star.go` (new `StarID` constants) and `registry/registry.go` (new `StarDef`s in a `phuTinh` slice merged into `ClassicVN`). Objective fields (`StarID`, `HanViet`, `Element`) are transcribed faithfully; `Kind` is coarse here (Lục sát → Malefic, else → Assist) with fine cát/sát classification deferred to a curation pass. Brightness stays absent for these (phụ tinh largely have none).

**Tech Stack:** Go 1.23, testify. Module `tuvi`, pure island under `api/internal/core/`.

> **Modeling exclusions (do NOT add as stars):** several entries in `data.go` are first-class concepts elsewhere in our model — skip them entirely:
> - **Tứ Hóa** (`Hóa lộc`, `Hóa quyền`, `Hóa khoa`, `Hóa kỵ`) → `canon.Transform` / `TransformBits`.
> - **Vòng Tràng Sinh** (`Trường sinh`, `Mộc dục`, `Quan đới`, `Lâm quan`, `Đế vượng`, `Suy`, `Bệnh`, `Tử`, `Mộ`, `Tuyệt`, `Thai`, `Dưỡng`) → `canon.LifeStage` on `Seat`.
> - **Markers** (`Tuần`, `Triệt`, `Vô chính diệu`) → `canon.MarkerKind` / derived state.
> - The 14 chính tinh are already in `canon` (M1c-1).
> `data.go`'s `Type` (FixedStar/FlyingStar) and `Highlight` fields are **irrelevant** to us — flowing-ness is a `SourceRef.Layer` on a Placement, not a star property. Ignore them.

---

### Task 1: Append phụ-tinh `StarID` constants

**Files:**
- Modify: `api/internal/core/canon/star.go`

- [ ] **Step 1: Add the constants**

Append a new `const` block to `star.go` (after the chính-tinh block) with a `StarID` for **every star in `internal/tool/chart/data.go` that is NOT in the exclusion list above** — i.e. the 6 Lục sát + the 17 "Support stars" + the 32 "Additional stars" groups (≈55 stars).

**Romanization rule** (deterministic): take each star's `Name` from `data.go`, drop diacritics, drop spaces, PascalCase, prefix `Star`. Examples:
- "Kình dương" → `StarKinhDuong`
- "Đà la" → `StarDaLa`
- "Địa không" → `StarDiaKhong`
- "Văn xương" → `StarVanXuong`
- "Lộc tồn" → `StarLocTon`
- "Thiên mã" → `StarThienMa`
- "Thái tuế" → `StarThaiTue`
- "Đào hoa" → `StarDaoHoa`
- "Quan phù" → `StarQuanPhu`
- "Đại hao" → `StarDaiHao`

Group with comments mirroring `data.go` ("Lục sát", "Phụ/cát tinh", "Tạp/niên tinh"). Keep `iota` continuing after `StarPhaQuan`.

- [ ] **Step 2: Build to confirm the constants compile**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go build ./internal/core/canon/`
Expected: success (no consumers yet; the registry uses them in Task 2).

- [ ] **Step 3: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/canon/star.go && git commit -m "feat(canon): phụ-tinh StarID constants (~55 stars)"
```

---

### Task 2: Register the phụ tinh

**Files:**
- Modify: `api/internal/core/registry/registry.go`
- Test: `api/internal/core/registry/catalog_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/registry/catalog_test.go`:
```go
package registry

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestFullCatalog(t *testing.T) {
	r := ClassicVN()
	require.Equal(t, 69, r.Len(), "14 chính tinh + 55 phụ tinh")
}

func TestPhuTinhPresentWithFacts(t *testing.T) {
	r := ClassicVN()
	cases := []struct {
		id      canon.StarID
		kind    canon.StarKind
		element canon.Element
		hanViet string
	}{
		{canon.StarVanXuong, canon.StarBenefic, canon.ElementMetal, "Văn xương"},
		{canon.StarKinhDuong, canon.StarMalefic, canon.ElementMetal, "Kình dương"},
		{canon.StarLinhTinh, canon.StarMalefic, canon.ElementFire, "Linh tinh"},
		{canon.StarLocTon, canon.StarBenefic, canon.ElementEarth, "Lộc tồn"},
		{canon.StarThaiTue, canon.StarAssist, canon.ElementEarth, "Thái tuế"},
	}
	for _, c := range cases {
		d, ok := r.Star(c.id)
		require.Truef(t, ok, "missing %s", c.hanViet)
		require.Equalf(t, c.kind, d.Kind, "kind of %s", c.hanViet)
		require.Equalf(t, c.element, d.Element, "element of %s", c.hanViet)
		require.Equalf(t, c.hanViet, d.HanViet, "hanviet of %s", c.hanViet)
	}
}

func TestLucSatAreMalefic(t *testing.T) {
	r := ClassicVN()
	for _, name := range []string{"Kình dương", "Đà la", "Địa không", "Địa kiếp", "Hỏa tinh", "Linh tinh"} {
		id, ok := r.ByHanViet(name)
		require.Truef(t, ok, "missing %s", name)
		d, _ := r.Star(id)
		require.Equalf(t, canon.StarMalefic, d.Kind, "%s should be malefic", name)
	}
}

func TestExcludedConceptsAbsent(t *testing.T) {
	r := ClassicVN()
	// these are modeled elsewhere (Transform / LifeStage / Marker) — never stars
	for _, name := range []string{"Hóa lộc", "Hóa kỵ", "Trường sinh", "Đế vượng", "Tuần", "Triệt", "Vô chính diệu"} {
		_, ok := r.ByHanViet(name)
		require.Falsef(t, ok, "%s must not be a star", name)
	}
}
```

> **Kind classification (this plan):** Lục sát (Kình dương, Đà la, Địa không, Địa kiếp, Hỏa tinh, Linh tinh) = `StarMalefic`. The clearly-auspicious cát tinh = `StarBenefic`: Văn xương, Văn khúc, Thiên khôi, Thiên việt, Tả phù, Hữu bật, Lộc tồn, Ân quang, Thiên quý, Tam thai, Bát tọa, Long trì, Phượng các, Thiên quan, Thiên phúc, Quốc ấn, Thiên đức, Nguyệt đức, Phúc đức, Hồng loan, Thiên hỉ, Thanh long, Long đức. The clearly-harmful = `StarMalefic`: Thiên hình, Thiên riêu, Kiếp sát, Tang môn, Thiên khốc, Điếu khách, Tuế phá, Bạch hổ, Thiên hư, Thiên không, Cô thần, Quả tú, Đại hao, Tiểu hao. Everything else included = `StarAssist` (e.g. Thiên mã, Đào hoa, Thiên y, Phong cáo, Thai phụ, Hoa cái, Tướng quân, Phục binh, Thái tuế, Quan phù, Thiếu âm, Trực phù). This is best-effort and refinable — it does NOT affect the M1d placement gate.

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/registry/ -run "TestFullCatalog|TestPhuTinh|TestLucSat|TestExcluded" -v`
Expected: FAIL — `Len()` is 14, phụ-tinh StarIDs undefined.

- [ ] **Step 3: Add the `phuTinh` slice and merge it**

In `registry.go`, add a `phuTinh []StarDef` slice with one entry per phụ-tinh `StarID` from Task 1. For each: `Element` from `data.go` (Water→`canon.ElementWater`, Wood→Wood, Metal→Metal, Earth→Earth, Fire→Fire; any Unknown→`canon.ElementUnknown`), `Family: FamilyNone`, `Kind` per the classification box above, `HanViet` = the exact `data.go` `Name`, `DefaultOrder` = `100 + i` (i = position in the slice; phụ tinh sort after chính tinh). Then change `ClassicVN` to seed from both slices:
```go
func ClassicVN() StarRegistry {
	defs := make([]StarDef, 0, len(chinhTinh)+len(phuTinh))
	defs = append(defs, chinhTinh...)
	defs = append(defs, phuTinh...)
	return newRegistry(defs)
}
```

> **Transcription discipline:** include EVERY `data.go` star except the exclusion list; if your registry `Len()` ≠ 69, recount `data.go` against the exclusions (6 Lục sát + 17 Support + 32 Additional = 55 phụ tinh). The `newRegistry` duplicate-`HanViet` guard will panic if you accidentally repeat a name. `HanViet` must match `data.go` byte-for-byte (it's the cohoc/knowledge bridge).

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/registry/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/registry && git commit -m "feat(registry): full phụ-tinh catalog (~55 stars) from data.go"
```

---

### Task 3: Module smoke check

**Files:** (no new files — a gate)

- [ ] **Step 1: Run the whole module**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./... && go vet ./... && go build ./...`
Expected: PASS, no warnings. `registry` still imports only `canon`; brightness/convention unaffected (phụ tinh have no brightness tables, so `Convention.Brightness` returns `BrightnessNone` for them — correct).

---

## Self-Review

**Spec coverage (M1c-2):** full star catalog as `StarID` + `StarDef` (Kind/Element/Family/HanViet) ✓. Excludes Tứ Hóa / Tràng Sinh / markers (modeled elsewhere) ✓. Brightness deferred (none for phụ tinh) ✓. Placement rules for these stars → M1d. Fine cát/sát kind refinement → deferred curation pass (flagged).

**Placeholder scan:** none — the rules, exclusion list, kind classification, and `Element` mapping are all explicit; the implementer transcribes from `data.go` against them.

**Type consistency:** new `StarID`s extend `canon/star.go`'s existing block; `StarDef` fields match M1c-1; `ClassicVN()` now merges `chinhTinh` + `phuTinh`; `Len()==69` is the count guard; `ByHanViet` exclusions assert the modeling boundary. `Convention.Brightness` returns `BrightnessNone` for phụ tinh (no table) — unchanged behavior, already tested.
