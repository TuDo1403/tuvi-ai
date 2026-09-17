package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
)

// For every NATAL chính-tinh placement in every fixture, our convention's base
// brightness must match cohoc's Status. This validates BrightnessClassicVN on
// real, diverse charts with no engine involved.
func TestBrightnessMatchesCohoc(t *testing.T) {
	conv := convention.CohocVNReference()
	checked := 0
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoError(t, err)
		for _, s := range oc.Seats {
			for _, p := range s.Placements {
				// only natal stars that we model AND that have a brightness table
				if p.Layer != canon.LayerNatal || !p.Known {
					continue
				}
				got := conv.Brightness(p.Star, s.Branch)
				if got.Value == canon.BrightnessNone {
					continue // we don't model brightness for this star (phụ tinh)
				}
				require.Equalf(t, p.Brightness, got.Value,
					"%s: %s @ branch %d — cohoc=%v ours=%v",
					f.Name, p.RawName, s.Branch, p.Brightness, got.Value)
				checked++
			}
		}
	}
	require.Greater(t, checked, 50, "should have checked many chính-tinh brightnesses")
	t.Logf("brightness differential: %d chính-tinh placements matched cohoc", checked)
}
