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

func TestLeapMonthDetectedAndRoundTrips(t *testing.T) {
	// 2020 (Canh Tý) contains a leap month; ensure SolarToLunar flags it and
	// every leap-flagged date round-trips through ToSolar (the one behaviour the
	// Leap bool adds beyond ordinary months).
	foundLeap := false
	jd := julianDayFromDate(1, 1, 2020)
	end := julianDayFromDate(31, 12, 2020)
	for ; jd <= end; jd++ {
		d, m, y := julianDayToDate(jd)
		ld := SolarToLunar(d, m, y)
		if ld.Leap {
			foundLeap = true
			rd, rm, ry := ld.ToSolar()
			require.Equalf(t, [3]int{d, m, y}, [3]int{rd, rm, ry}, "leap round-trip at %d-%d-%d", y, m, d)
		}
	}
	require.True(t, foundLeap, "2020 should contain a leap month")
}
