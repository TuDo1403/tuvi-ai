package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
	"tuvi/internal/core/resolve"
)

// TestResolveDifferential re-validates brightness of every natal chính-tinh
// placement via the resolve path. For each fixture we:
//  1. Adapt cohoc's output to canonical form.
//  2. Build an engine chart (using cohoc's authoritative lunar day/month).
//  3. Run resolve.ResolveChart.
//  4. For every natal chính-tinh that has a cohoc brightness and that our
//     convention also models, assert resolved.Brightness == cohoc brightness.
//
// This proves that the resolve layer does not mutate or misroute brightness —
// it must reproduce the ≈224-placement count from TestBrightnessMatchesCohoc.
func TestResolveDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	checked := 0
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		// Use cohoc's authoritative lunar day/month so placement is
		// calendar-independent (same pattern as chinhtinh_diff_test.go).
		s := subjectOf(f)
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch

		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		resolved, err := resolve.ResolveChart(nc, conv)
		require.NoErrorf(t, err, "resolve %s", f.Name)

		// Index resolved placements by StarID for O(1) lookup.
		byID := map[canon.StarID]resolve.ResolvedPlacement{}
		for _, rp := range resolved {
			byID[rp.ID] = rp
		}

		// Walk cohoc's oracle seats and check every natal chính-tinh that
		// both sides know about and that has a non-empty brightness.
		for _, seat := range oc.Seats {
			for _, p := range seat.Placements {
				if p.Layer != canon.LayerNatal || !p.Known {
					continue
				}
				// Only check stars where our convention provides brightness.
				got := conv.Brightness(p.Star, seat.Branch)
				if got.Value == canon.BrightnessNone {
					continue
				}
				// cohoc brightness for this star.
				cohocBrightness := p.Brightness
				if cohocBrightness == canon.BrightnessNone {
					continue
				}

				rp, ok := byID[p.Star]
				require.Truef(t, ok,
					"%s: star %d not in resolve output", f.Name, p.Star)

				// Enforce the invariant this comparison relies on: our engine
				// placed the star on the same branch cohoc did, so rp.Brightness
				// (computed at rp.At) is comparable to cohoc's (at seat.Branch).
				require.Equalf(t, seat.Branch, rp.At,
					"%s: star %d branch drift engine=%v cohoc=%v", f.Name, p.Star, rp.At, seat.Branch)

				require.Equalf(t, cohocBrightness, rp.Brightness,
					"%s: %s @ branch %d — cohoc=%v resolved=%v",
					f.Name, p.RawName, seat.Branch, cohocBrightness, rp.Brightness)
				checked++
			}
		}
	}
	require.Greater(t, checked, 50,
		"TestResolveDifferential: should have checked many chính-tinh brightnesses")
	t.Logf("resolve differential: %d chính-tinh placements matched cohoc via resolve path", checked)
}
