# M1d-3a — Catalog completion (the 24 gap stars)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Add the 24 stars cohoc places natally that our registry doesn't yet model (from M1e's `TestCatalogGap`), so the registry covers every natal star cohoc emits. This unblocks the M1d-3b phụ-tinh placement differential. Mechanical data addition — no placement logic here.

**Architecture:** Append-only to `canon/star.go` (24 `StarID`s) and `registry` (a `phuTinh2` slice merged into `ClassicVN`). `HanViet` is the exact cohoc spelling (the bridge); `Kind` is coarse/best-effort (refinable, does not affect placement); `Element` is `ElementUnknown` (we don't have nạp-âm for these — honest, refinable).

**Tech Stack:** Go 1.23, testify.

> After this, `TestCatalogGap` should report exactly the 4 Tứ Hóa (`Hóa lộc/quyền/khoa/kỵ`) as "unmodeled" — correct, because those are `Transform`s, not stars.

---

### Task 1: 24 gap-star `StarID` constants

**Files:**
- Modify: `api/internal/core/canon/star.go`

- [ ] **Step 1: Append the constants** (continue the `iota` block after the M1c-2 phụ tinh)

Add these 24, grouped. **Collision note:** the existing catalog already has `StarQuanPhu` for "Quan phù" (官符, Thái Tuế series). The gap star "Quan phủ" (官府, vòng Bác Sĩ) is a *different* star — name it `StarQuanPhuOffice` to avoid the diacritic-dropped collision.

```go
const (
	// vòng Bác Sĩ (12 — those not already modeled)
	StarBacSi StarID = iota + <next>  // (continue the existing iota; do NOT reset)
	StarLucSi
	StarTauThu
	StarPhiLiem
	StarHiThan        // Hỉ thần
	StarBenhPhu       // Bệnh phù
	StarQuanPhuOffice // Quan phủ (官府) — distinct from StarQuanPhu "Quan phù" (官符)
	// solitary / boundary stars
	StarThienSu       // Thiên sứ
	StarThienThuong   // Thiên thương
	StarThienTho      // Thiên thọ
	StarThienTru      // Thiên trù
	StarThienTai      // Thiên tài
	StarThienLa       // Thiên la
	StarDiaVong       // Địa võng
	StarThienGiai     // Thiên giải
	StarDiaGiai       // Địa giải
	StarGiaiThan      // Giải thần
	StarLuuHa         // Lưu hà
	StarPhaToai       // Phá toái
	StarDauQuan       // Đẩu quân
	StarTuPhu         // Tử phù
	StarThieuDuong    // Thiếu dương
	StarDuongPhu      // Đường phù
	StarVanTinh       // Văn tinh
)
```
(Use the actual current iota continuation — append directly after `StarPhaQuan`'s block / the M1c-2 block; the exact starting value is whatever Go's `iota` is at that point. The names + order above are what matters.)

- [ ] **Step 2: Build** `cd /Users/tudo/repo/psn/tuvi-ai/api && go build ./internal/core/canon/` → success.
- [ ] **Step 3: Commit** `git add internal/core/canon/star.go && git commit -m "feat(canon): 24 gap-star StarIDs (vòng Bác Sĩ + boundary stars)"`

---

### Task 2: Register the 24 gap stars + completeness tests

**Files:**
- Modify: `api/internal/core/registry/registry.go`
- Modify: `api/internal/core/registry/catalog_test.go` (count 69→93)
- Modify: `api/internal/oracle/gap_test.go` (assert the gap is exactly the 4 Tứ Hóa)

- [ ] **Step 1: Update the failing tests**

In `catalog_test.go`, change `TestFullCatalog`'s expected `Len()` from `69` to `93`.

In `oracle/gap_test.go`, replace the log-only body's end with an assertion that the unmodeled natal stars are exactly the four Tứ Hóa:
```go
	require.ElementsMatch(t, []string{"Hóa lộc", "Hóa quyền", "Hóa khoa", "Hóa kỵ"}, names,
		"after catalog completion, only the Tứ Hóa (modeled as Transforms) remain unmodeled")
```
(keep the existing `t.Logf` for visibility; add `"github.com/stretchr/testify/require"` import).

- [ ] **Step 2: Run to verify failure**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/registry/ ./internal/oracle/ -run "TestFullCatalog|TestCatalogGap" -v`
Expected: FAIL — `Len()` is 69; gap has 28 names.

- [ ] **Step 3: Add the `phuTinh2` slice + merge**

In `registry.go`, add `phuTinh2 []StarDef` with one entry per gap-star `StarID` from Task 1. For each: `Kind: StarAssist` (coarse default; the clear malefics — `StarThienSu`, `StarThienThuong`, `StarThienLa`, `StarDiaVong`, `StarBenhPhu`, `StarQuanPhuOffice`, `StarPhaToai` — may be `StarMalefic`), `Element: canon.ElementUnknown`, `Family: FamilyNone`, `DefaultOrder: 200 + i`, and `HanViet` = the exact cohoc spelling:

| StarID | HanViet |
|---|---|
| StarBacSi | "Bác sĩ" |
| StarLucSi | "Lực sĩ" |
| StarTauThu | "Tấu thư" |
| StarPhiLiem | "Phi liêm" |
| StarHiThan | "Hỉ thần" |
| StarBenhPhu | "Bệnh phù" |
| StarQuanPhuOffice | "Quan phủ" |
| StarThienSu | "Thiên sứ" |
| StarThienThuong | "Thiên thương" |
| StarThienTho | "Thiên thọ" |
| StarThienTru | "Thiên trù" |
| StarThienTai | "Thiên tài" |
| StarThienLa | "Thiên la" |
| StarDiaVong | "Địa võng" |
| StarThienGiai | "Thiên giải" |
| StarDiaGiai | "Địa giải" |
| StarGiaiThan | "Giải thần" |
| StarLuuHa | "Lưu hà" |
| StarPhaToai | "Phá toái" |
| StarDauQuan | "Đẩu quân" |
| StarTuPhu | "Tử phù" |
| StarThieuDuong | "Thiếu dương" |
| StarDuongPhu | "Đường phù" |
| StarVanTinh | "Văn tinh" |

Then merge into `ClassicVN()`:
```go
func ClassicVN() StarRegistry {
	defs := make([]StarDef, 0, len(chinhTinh)+len(phuTinh)+len(phuTinh2))
	defs = append(defs, chinhTinh...)
	defs = append(defs, phuTinh...)
	defs = append(defs, phuTinh2...)
	return newRegistry(defs)
}
```

> The `newRegistry` duplicate-`HanViet` guard will panic if any name collides with the existing 69 — none should (these were `TestCatalogGap`'s *unmodeled* names). `HanViet` must match cohoc byte-for-byte.

- [ ] **Step 4: Run to verify pass**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/registry/ ./internal/oracle/ -v`
Expected: PASS — `Len()==93`; `TestCatalogGap` shows only the 4 Tứ Hóa.

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/registry internal/oracle/gap_test.go && git commit -m "feat(registry): complete catalog with 24 gap stars (registry now covers all cohoc natal stars)"
```

---

### Task 3: Module smoke

- [ ] **Step 1:** `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./... && go vet ./... && go build ./...` — all green.

---

## Self-Review

**Spec coverage:** the §15 catalog-gap (24 stars) is added; the registry now models every natal star cohoc emits (gap = only the 4 Tứ Hóa, which are `Transform`s). Placement of these stars → M1d-3b. Kind/Element are best-effort/refinable (do not affect the placement differential, which keys on `StarID`).

**Placeholder scan:** none — the 24 names are exact cohoc spellings; the `iota` continuation + the `StarQuanPhuOffice` collision fix are called out explicitly.

**Type consistency:** new `StarID`s extend `canon/star.go`; `phuTinh2` entries match `StarDef`; `ClassicVN()` merges three slices; `Len()==93`; `TestCatalogGap` asserts the exact remaining set. `HanViet` byte-exact (the cohoc/knowledge bridge); dup-guard protects against collisions.
