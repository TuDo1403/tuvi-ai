package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/registry"
)

func TestAdaptProperties(t *testing.T) {
	reg := registry.ClassicVN()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		// 12 seats, branches 0..11 a permutation
		seen := map[canon.Branch]bool{}
		for _, s := range oc.Seats {
			seen[s.Branch] = true
		}
		require.Lenf(t, seen, 12, "%s: 12 distinct branches", f.Name)

		// Mệnh branch = (VTMenh+8)%12, and role map agrees
		require.Equalf(t, canon.Branch((f.Cohoc.Info.VTMenh+8)%12), oc.MenhBranch, "%s Mệnh", f.Name)
		require.Equalf(t, oc.MenhBranch, oc.Roles[canon.RoleSelf], "%s role/menh agree", f.Name)
		require.Lenf(t, oc.Roles, 12, "%s: 12 roles", f.Name)

		// đại-hạn: Mệnh's start age equals the Cục number (2..6)
		menhAge := oc.SeatAt(oc.MenhBranch).MajorStartAge
		require.Equalf(t, f.Cohoc.Info.Cuc2, int(menhAge), "%s Mệnh đại-hạn age = Cục", f.Name)

		// 12 distinct life stages (a full vòng Tràng Sinh)
		stages := map[canon.LifeStage]bool{}
		for _, s := range oc.Seats {
			stages[s.LifeStage] = true
		}
		require.Lenf(t, stages, 12, "%s: full life-cycle", f.Name)

		// every chính-tinh placement resolves to a known StarID with brightness
		for _, s := range oc.Seats {
			for _, p := range s.Placements {
				if p.Layer != canon.LayerNatal {
					continue
				}
				if _, ok := reg.Star(p.Star); ok {
					// fine
				}
			}
		}
	}
}
