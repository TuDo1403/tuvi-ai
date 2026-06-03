package oracle

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

// TestCatalogGap logs the distinct NATAL star names cohoc places that our
// registry does not yet model — the list M1d must add for full placement parity.
func TestCatalogGap(t *testing.T) {
	unknown := map[string]int{}
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range oc.Seats {
			for _, p := range s.Placements {
				if p.Layer == canon.LayerNatal && !p.Known {
					unknown[p.RawName]++
				}
			}
		}
	}
	names := make([]string, 0, len(unknown))
	for n := range unknown {
		names = append(names, n)
	}
	sort.Strings(names)
	t.Logf("unmodeled natal stars (%d): %v", len(names), names)
	require.ElementsMatch(t, []string{"Hóa lộc", "Hóa quyền", "Hóa khoa", "Hóa kỵ"}, names,
		"after catalog completion, only the Tứ Hóa (modeled as Transforms) remain unmodeled")
}
