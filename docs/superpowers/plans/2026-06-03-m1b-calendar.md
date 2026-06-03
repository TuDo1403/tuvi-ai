# M1b — Calendar (VN-lunar) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Own the solar↔Vietnamese-lunar conversion plus year can-chi and hour-branch derivation, as a pure package `api/internal/core/calendar`, validated by authoritative anchors and a round-trip property.

**Architecture:** Port the proven Meeus/Hồ-Ngọc-Đức astronomical core **verbatim** from the reference file `internal/tool/lunar_solar/lunar_solar.go` (unexported, no behavior change), then wrap it in a thin `canon`-typed public API. The package imports only `canon` (and `math`); it stays in the pure island (no I/O). The reference file remains in the old tree untouched — we are porting, not editing it.

**Tech Stack:** Go 1.23, testify. Module `tuvi` at `api/`. Timezone fixed to UTC+7 (Vietnam).

> **Correctness stance:** the astronomical core is copied from a proven implementation, so the gate is (a) **authoritative anchors** — Tết = lunar 1/1 on known solar dates, and well-known can-chi years; (b) a **round-trip property** `ToSolar(SolarToLunar(d)) == d` swept across decades (catches any copy error or asymmetry, including across leap months); (c) hour-branch boundary cases. The full cohoc differential in M1e re-validates the calendar end-to-end.

> **Path note (carry-forward from M1a):** the pure domain lives under `api/internal/core/`. Use that path.

---

### Task 1: Port the astronomical core (`astro.go`)

**Files:**
- Create: `api/internal/core/calendar/astro.go`
- Test: `api/internal/core/calendar/astro_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/calendar/astro_test.go`:
```go
package calendar

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJulianDayRoundTrip(t *testing.T) {
	// date → Julian day number → date is identity across the Gregorian range we care about.
	for _, ymd := range [][3]int{{1, 1, 1900}, {29, 2, 2000}, {10, 2, 2024}, {31, 12, 2100}} {
		jd := julianDayFromDate(ymd[0], ymd[1], ymd[2])
		d, m, y := julianDayToDate(jd)
		require.Equal(t, ymd[0], d)
		require.Equal(t, ymd[1], m)
		require.Equal(t, ymd[2], y)
	}
}

func TestSolarToLunarCore(t *testing.T) {
	// 2024 Tết: solar 2024-02-10 is lunar 1/1/2024 (not a leap month).
	d, mo, y, leap := solarToLunar(10, 2, 2024, timeZone)
	require.Equal(t, 1, d)
	require.Equal(t, 1, mo)
	require.Equal(t, 2024, y)
	require.Equal(t, 0, leap)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/calendar/ -run "TestJulianDayRoundTrip|TestSolarToLunarCore" -v`
Expected: FAIL — `undefined: julianDayFromDate` etc.

- [ ] **Step 3: Write the implementation (ported verbatim, unexported)**

`api/internal/core/calendar/astro.go` — copy the math core from `internal/tool/lunar_solar/lunar_solar.go` with these exact changes: package `calendar`; unexport the functions (`JulianDayFromDate`→`julianDayFromDate`, `JulianDayToDate`→`julianDayToDate`, `SolarToLunar`→`solarToLunar`, `LunarToSolar`→`lunarToSolar`); add `const timeZone = 7.0`; drop everything else (the `HEAVENLY_STEMS`/`EARTHLY_BRANCHES` string tables, `ZodiacYear/Month/Day`, `DayInWeek`, `GetLunarAge`, `ParseZodiacYear`, `SolarToLunarString`).

```go
// Package calendar converts between the Gregorian (solar) calendar and the
// Vietnamese lunar calendar (UTC+7), and derives can-chi and the hour branch.
// The astronomical core is the Meeus/Hồ-Ngọc-Đức algorithm, ported verbatim from
// the project's prior implementation. Pure: no I/O.
package calendar

import "math"

// timeZone is Vietnam (UTC+7); the VN lunar calendar is computed at this offset.
const timeZone = 7.0

func julianDayFromDate(day, month, year int) int {
	tempA := (14 - month) / 12
	tempYear := year + 4800 - tempA
	tempMonth := month + 12*tempA - 3
	julian := day + (153*tempMonth+2)/5 + 365*tempYear + tempYear/4 - tempYear/100 + tempYear/400 - 32045
	if julian < 2299161 {
		julian = day + (153*tempMonth+2)/5 + 365*tempYear + tempYear/4 - 32083
	}
	return julian
}

func julianDayToDate(jd int) (day, month, year int) {
	var a, b, c int
	if jd > 2299160 {
		a = jd + 32044
		b = (4*a + 3) / 146097
		c = a - (b*146097)/4
	} else {
		b = 0
		c = jd + 32082
	}
	d0 := (4*c + 3) / 1461
	e := c - (1461*d0)/4
	m0 := (5*e + 2) / 153
	day = e - (153*m0+2)/5 + 1
	month = m0 + 3 - 12*(m0/10)
	year = b*100 + d0 - 4800 + (m0 / 10)
	return
}

func newMoon(k int) float64 {
	t := float64(k) / 1236.85
	t2 := t * t
	t3 := t2 * t
	d2r := math.Pi / 180.0
	jd := 2415020.75933 + 29.53058868*float64(k) + 0.0001178*t2 - 0.000000155*t3
	jd += 0.00033 * math.Sin((166.56+132.87*t-0.009173*t2)*d2r)
	m := 359.2242 + 29.10535608*float64(k) - 0.0000333*t2 - 0.00000347*t3
	mprime := 306.0253 + 385.81691806*float64(k) + 0.0107306*t2 + 0.00001236*t3
	mp := 21.2964 + 390.67050646*float64(k) - 0.0016528*t2 - 0.00000239*t3
	corr := (0.1734-0.000393*t)*math.Sin(m*d2r) + 0.0021*math.Sin(2*m*d2r)
	corr += -0.4068*math.Sin(mprime*d2r) + 0.0161*math.Sin(2*mprime*d2r)
	corr += -0.0004 * math.Sin(3*mprime*d2r)
	corr += 0.0104*math.Sin(2*mp*d2r) - 0.0051*math.Sin((m+mp)*d2r)
	corr += -0.0074*math.Sin((m-mp)*d2r) + 0.0004*math.Sin((2*mp+m)*d2r)
	corr += -0.0004*math.Sin((2*mp-m)*d2r) - 0.0006*math.Sin((2*mp+mprime)*d2r)
	corr += 0.0010*math.Sin((2*mp-mprime)*d2r) + 0.0005*math.Sin((2*mprime+m)*d2r)
	var delta float64
	if t < -11 {
		delta = 0.001 + 0.000839*t + 0.0002261*t2 - 0.00000845*t3 - 0.000000081*t*t3
	} else {
		delta = -0.000278 + 0.000265*t + 0.000262*t2
	}
	return jd + corr - delta
}

func sunLongitude(jdn float64) float64 {
	t := (jdn - 2451545.0) / 36525.0
	t2 := t * t
	d2r := math.Pi / 180.0
	M := 357.52910 + 35999.05030*t - 0.0001559*t2 - 0.00000048*t*t2
	L0 := 280.46645 + 36000.76983*t + 0.0003032*t2
	DL := (1.914600 - 0.004817*t - 0.000014*t2) * math.Sin(M*d2r)
	DL += (0.019993 - 0.000101*t) * math.Sin(2*M*d2r)
	DL += 0.000290 * math.Sin(3*M*d2r)
	L := L0 + DL
	return L*d2r - 2*math.Pi*math.Floor(L*d2r/(2*math.Pi))
}

func getSunLongitude(dayNumber int, tz float64) int {
	return int(sunLongitude(float64(dayNumber)-0.5-tz/24.0) / math.Pi * 6)
}

func getNewMoonDay(k int, tz float64) int {
	return int(newMoon(k) + 0.5 + tz/24.0)
}

func getLunarMonth11(year int, tz float64) int {
	off := float64(julianDayFromDate(31, 12, year)) - 2415021.0
	k := int(off / 29.530588853)
	nm := getNewMoonDay(k, tz)
	sl := getSunLongitude(nm, tz)
	if sl >= 9 {
		nm = getNewMoonDay(k-1, tz)
	}
	return nm
}

func getLeapMonthOffset(a11 int, tz float64) int {
	k := int((float64(a11)-2415021.076998695)/29.530588853 + 0.5)
	var last, arc int
	for i := 1; ; i++ {
		arc = getSunLongitude(getNewMoonDay(k+i, tz), tz)
		if arc == last || i >= 14 {
			return i - 1
		}
		last = arc
	}
}

func solarToLunar(solarDay, solarMonth, solarYear int, tz float64) (int, int, int, int) {
	dayNumber := julianDayFromDate(solarDay, solarMonth, solarYear)
	k := int((float64(dayNumber) - 2415021.076998695) / 29.530588853)
	monthStart := getNewMoonDay(k+1, tz)
	if monthStart > dayNumber {
		monthStart = getNewMoonDay(k, tz)
	}
	a11 := getLunarMonth11(solarYear, tz)
	b11 := a11
	var lunarYear int
	if a11 >= monthStart {
		lunarYear = solarYear
		a11 = getLunarMonth11(solarYear-1, tz)
	} else {
		lunarYear = solarYear + 1
		b11 = getLunarMonth11(solarYear+1, tz)
	}
	lunarDay := dayNumber - monthStart + 1
	diff := int((float64(monthStart) - float64(a11)) / 29.0)
	lunarLeap := 0
	lunarMonth := diff + 11
	if b11-a11 > 365 {
		leapDiff := getLeapMonthOffset(a11, tz)
		if diff >= leapDiff {
			lunarMonth = diff + 10
		}
		if diff == leapDiff {
			lunarLeap = 1
		}
	}
	if lunarMonth > 12 {
		lunarMonth -= 12
	}
	if lunarMonth >= 11 && diff < 4 {
		lunarYear--
	}
	return lunarDay, lunarMonth, lunarYear, lunarLeap
}

func lunarToSolar(lunarDay, lunarMonth, lunarYear, lunarLeap int, tz float64) (int, int, int) {
	var a11, b11 int
	if lunarMonth < 11 {
		a11 = getLunarMonth11(lunarYear-1, tz)
		b11 = getLunarMonth11(lunarYear, tz)
	} else {
		a11 = getLunarMonth11(lunarYear, tz)
		b11 = getLunarMonth11(lunarYear+1, tz)
	}
	k := int(0.5 + (float64(a11)-2415021.076998695)/29.530588853)
	off := lunarMonth - 11
	if off < 0 {
		off += 12
	}
	if b11-a11 > 365 {
		leapOff := getLeapMonthOffset(a11, tz)
		leapMonth := leapOff - 2
		if leapMonth < 0 {
			leapMonth += 12
		}
		if lunarLeap != 0 && lunarMonth != leapMonth {
			return 0, 0, 0
		} else if lunarLeap != 0 || off >= leapOff {
			off++
		}
	}
	monthStart := getNewMoonDay(k+off, tz)
	sd, sm, sy := julianDayToDate(monthStart + lunarDay - 1)
	return sd, sm, sy
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/calendar/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/calendar/astro.go internal/core/calendar/astro_test.go && git commit -m "feat(calendar): port Meeus/Hồ-Ngọc-Đức solar↔lunar core"
```

---

### Task 2: Public `canon`-typed conversion API (`calendar.go`)

**Files:**
- Create: `api/internal/core/calendar/calendar.go`
- Test: `api/internal/core/calendar/calendar_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/calendar/calendar_test.go`:
```go
package calendar

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSolarToLunarTetAnchors(t *testing.T) {
	// Tết (lunar 1/1) on known solar dates.
	cases := []struct {
		d, m, y int
		ly      int
	}{
		{10, 2, 2024, 2024}, // Giáp Thìn
		{25, 1, 2020, 2020}, // Canh Tý
		{5, 2, 2000, 2000},  // Canh Thìn
	}
	for _, c := range cases {
		ld := SolarToLunar(c.d, c.m, c.y)
		require.Equalf(t, 1, ld.Day, "Tết day for %d", c.y)
		require.Equalf(t, 1, ld.Month, "Tết month for %d", c.y)
		require.Equalf(t, c.ly, ld.Year, "Tết year for %d", c.y)
		require.Falsef(t, ld.Leap, "Tết not leap for %d", c.y)
	}
}

func TestSolarLunarRoundTrip(t *testing.T) {
	// ToSolar(SolarToLunar(date)) is the identity across decades (spans leap months).
	jd := julianDayFromDate(1, 1, 1950)
	end := julianDayFromDate(31, 12, 2050)
	for ; jd <= end; jd += 17 { // step 17 days: dense enough, fast
		d, m, y := julianDayToDate(jd)
		got := SolarToLunar(d, m, y)
		rd, rm, ry := got.ToSolar()
		require.Equalf(t, [3]int{d, m, y}, [3]int{rd, rm, ry}, "round-trip at %d-%d-%d", y, m, d)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/calendar/ -run "TestSolarToLunarTetAnchors|TestSolarLunarRoundTrip" -v`
Expected: FAIL — `undefined: SolarToLunar`, `LunarDate`.

- [ ] **Step 3: Write the implementation**

`api/internal/core/calendar/calendar.go`:
```go
package calendar

// LunarDate is a Vietnamese lunar date. Leap marks a leap (nhuận) month.
type LunarDate struct {
	Day   int
	Month int
	Year  int
	Leap  bool
}

// SolarToLunar converts a Gregorian date to the Vietnamese lunar date (UTC+7).
func SolarToLunar(day, month, year int) LunarDate {
	d, m, y, leap := solarToLunar(day, month, year, timeZone)
	return LunarDate{Day: d, Month: m, Year: y, Leap: leap == 1}
}

// ToSolar converts the lunar date back to its Gregorian (day, month, year).
func (l LunarDate) ToSolar() (day, month, year int) {
	leap := 0
	if l.Leap {
		leap = 1
	}
	return lunarToSolar(l.Day, l.Month, l.Year, leap, timeZone)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/calendar/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/calendar/calendar.go internal/core/calendar/calendar_test.go && git commit -m "feat(calendar): canon-free LunarDate conversion API + round-trip property"
```

---

### Task 3: Can-chi + hour-branch (`cancchi.go`)

**Files:**
- Create: `api/internal/core/calendar/cancchi.go`
- Test: `api/internal/core/calendar/cancchi_test.go`

- [ ] **Step 1: Write the failing test**

`api/internal/core/calendar/cancchi_test.go`:
```go
package calendar

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestYearStemBranch(t *testing.T) {
	// Well-known can-chi years (computed from the LUNAR year).
	cases := []struct {
		year   int
		stem   canon.Stem
		branch canon.Branch
	}{
		{1984, canon.StemGiap, canon.BranchTy},   // Giáp Tý
		{2000, canon.StemCanh, canon.BranchThin}, // Canh Thìn
		{2024, canon.StemGiap, canon.BranchThin}, // Giáp Thìn
		{1990, canon.StemCanh, canon.BranchNgo},  // Canh Ngọ
	}
	for _, c := range cases {
		s, b := YearStemBranch(c.year)
		require.Equalf(t, c.stem, s, "stem for %d", c.year)
		require.Equalf(t, c.branch, b, "branch for %d", c.year)
	}
}

func TestHourBranch(t *testing.T) {
	cases := []struct {
		hour   int
		branch canon.Branch
	}{
		{23, canon.BranchTy},  // giờ Tý starts at 23:00
		{0, canon.BranchTy},   // 00:xx still Tý
		{1, canon.BranchSuu},
		{2, canon.BranchSuu},
		{11, canon.BranchNgo}, // 11:xx is Ngọ
		{12, canon.BranchNgo}, // 12:xx is Ngọ
		{13, canon.BranchMui},
		{22, canon.BranchHoi},
	}
	for _, c := range cases {
		require.Equalf(t, c.branch, HourBranch(c.hour), "hour %d", c.hour)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/calendar/ -run "TestYearStemBranch|TestHourBranch" -v`
Expected: FAIL — `undefined: YearStemBranch`, `HourBranch`.

- [ ] **Step 3: Write the implementation**

`api/internal/core/calendar/cancchi.go`:
```go
package calendar

import "tuvi/internal/core/canon"

// YearStemBranch returns the can-chi of a LUNAR year. The caller must pass the
// lunar year (e.g. from SolarToLunar), not the solar year — they differ around Tết.
// Stem index = (year+6) mod 10, Branch index = (year+8) mod 12, matching the
// canonical canon orderings (StemGiap=0, BranchTy=0).
func YearStemBranch(lunarYear int) (canon.Stem, canon.Branch) {
	stem := canon.Stem(((lunarYear+6)%canon.StemCount + canon.StemCount) % canon.StemCount)
	branch := canon.Branch(((lunarYear+8)%canon.BranchCount + canon.BranchCount) % canon.BranchCount)
	return stem, branch
}

// HourBranch maps a 24-hour clock hour (0–23) to its Earthly Branch. Giờ Tý spans
// 23:00–00:59, Sửu 01:00–02:59, and so on (each branch = two hours).
func HourBranch(hour int) canon.Branch {
	return canon.Branch(((hour + 1) / 2) % canon.BranchCount)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./internal/core/calendar/ -v`
Expected: PASS (all calendar tests).

- [ ] **Step 5: Commit**

```bash
cd /Users/tudo/repo/psn/tuvi-ai/api && git add internal/core/calendar/cancchi.go internal/core/calendar/cancchi_test.go && git commit -m "feat(calendar): year can-chi + hour branch (canon-typed)"
```

---

### Task 4: Module smoke check

**Files:** (no new files — a gate)

- [ ] **Step 1: Run the whole module**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go test ./... && go vet ./... && go build ./...`
Expected: PASS, no vet warnings. The `calendar` package imports only `math` and `tuvi/internal/core/canon` — no I/O.

- [ ] **Step 2: Confirm import-cleanliness**

Run: `cd /Users/tudo/repo/psn/tuvi-ai/api && go list -deps ./internal/core/calendar | grep -E "net/http|database/sql|os$" || echo "clean: no I/O deps"`
Expected: `clean: no I/O deps`.

---

## Self-Review

**Spec coverage (M1b slice):** solar↔VN-lunar (Task 1–2), year can-chi → canon (Task 3), hour→branch (Task 3). `Subject` assembly from these is deferred to M1d (the engine entry), per the M1a carry-forward.

**Placeholder scan:** none — astronomical core is complete (ported verbatim), API + tests are complete.

**Type consistency:** `solarToLunar` (unexported, returns `int` leap) vs `SolarToLunar` (exported, returns `LunarDate` with `bool` Leap); `YearStemBranch` takes the **lunar** year (documented); `canon.Stem`/`canon.Branch` orderings match the `(y+6)/(y+8)` formulas. `timeZone` const shared across the package.

**Correctness notes:** YearStemBranch uses a double-mod guard so negative (BC-ish) years can't panic, though the domain is modern. Round-trip test spans 1950–2050 (includes many leap months) and is the primary regression guard; Tết anchors pin real-world correctness; the cohoc differential in M1e re-validates end-to-end.
