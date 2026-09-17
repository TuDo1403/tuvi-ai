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
