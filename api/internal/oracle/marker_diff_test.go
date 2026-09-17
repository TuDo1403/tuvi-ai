package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
)

// cohocMarkerAnchor returns the single palace branch cohoc flags for a marker
// (cohoc serializes only the anchor seat of the two-seat span) and how many
// palaces were flagged.
func cohocMarkerAnchor(rc RawChart, flagged func(RawPalace) int) (canon.Branch, int) {
	var b canon.Branch
	n := 0
	for _, p := range rc.Palaces {
		if flagged(p) != 0 {
			b = canon.Branch((p.ChiCung + 8) % canon.BranchCount)
			n++
		}
	}
	return b, n
}

// TestMarkerDifferential validates Tuần/Triệt anchors against cohoc. Markers
// depend only on the birth-year can-chi, so no calendar inputs are needed. cohoc
// flags exactly one anchor palace per marker; our engine models the full
// {anchor, anchor+1} pair, so we check the anchor and the pair's structure.
func TestMarkerDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		ourFirst := map[canon.MarkerKind]canon.Branch{}
		for _, m := range nc.Markers {
			require.Equalf(t, m.Seats[0].Add(1), m.Seats[1], "%s: marker %d not an adjacent pair", f.Name, m.Kind)
			ourFirst[m.Kind] = m.Seats[0]
		}

		tuanB, tn := cohocMarkerAnchor(f.Cohoc, func(p RawPalace) int { return p.Tuan })
		trietB, trn := cohocMarkerAnchor(f.Cohoc, func(p RawPalace) int { return p.Triet })
		require.Equalf(t, 1, tn, "%s: expected one Tuần anchor", f.Name)
		require.Equalf(t, 1, trn, "%s: expected one Triệt anchor", f.Name)
		require.Equalf(t, tuanB, ourFirst[canon.MarkerTuan], "%s: Tuần anchor", f.Name)
		require.Equalf(t, trietB, ourFirst[canon.MarkerTriet], "%s: Triệt anchor", f.Name)
	}
}
