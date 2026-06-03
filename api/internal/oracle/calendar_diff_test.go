package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/calendar"
)

// knownCalendarDivergence lists fixtures where our standard (Hồ-Ngọc-Đức / Meeus)
// solar→lunar conversion differs from cohoc's by ~1 day at a leap-month boundary.
// We deliberately do NOT bend our calendar to cohoc's rounding (that risks breaking
// dates that currently match); these are tracked for a focused investigation of
// which value matches the official Vietnamese calendar.
var knownCalendarDivergence = map[string]string{
	"10-1995-10-01-M-S.json": "lunar day 7 (ours) vs 8 (cohoc) near the 1995 leap-month-8 boundary",
}

// TestCalendarVsCohoc compares our solar→lunar (day, month) against cohoc's for every
// solar-input fixture, allowing the documented known divergences. This is the
// calendar's own accuracy gate (the placement differentials feed cohoc's lunar day in
// so they stay independent of it).
func TestCalendarVsCohoc(t *testing.T) {
	diverged := 0
	for _, f := range LoadFixtures(t) {
		if !f.Input.Solar {
			continue // lunar-input fixtures carry no solar→lunar conversion to check
		}
		ld := calendar.SolarToLunar(f.Input.Day, f.Input.Month, f.Input.Year)
		wantDay, wantMonth := f.Cohoc.Info.Ngay, f.Cohoc.Info.Thang

		if reason, known := knownCalendarDivergence[f.Name]; known {
			if ld.Day == wantDay && ld.Month == wantMonth {
				t.Errorf("%s no longer diverges (ours=%d/%d) — remove it from knownCalendarDivergence",
					f.Name, ld.Month, ld.Day)
			} else {
				diverged++
				t.Logf("known calendar divergence %s: ours=%d/%d cohoc=%d/%d (%s)",
					f.Name, ld.Month, ld.Day, wantMonth, wantDay, reason)
			}
			continue
		}
		require.Equalf(t, wantMonth, ld.Month, "%s lunar month", f.Name)
		require.Equalf(t, wantDay, ld.Day, "%s lunar day", f.Name)
	}
	t.Logf("calendar vs cohoc: %d known divergence(s); all other solar fixtures match", diverged)
}
