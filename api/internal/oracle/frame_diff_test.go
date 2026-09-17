package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
)

// TestFrameDifferential builds OUR frame for every fixture's birth input and
// compares polarity/gender, year can-chi, Mệnh, all 12 roles, Cục, and all 12
// đại-hạn start ages against cohoc.
func TestFrameDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		var s chart.Subject
		if f.Input.Solar {
			s = ansao.SubjectFromSolar(f.Input.Day, f.Input.Month, f.Input.Year, f.Input.Hour, f.Input.Minute, f.Input.Male)
		} else {
			s = ansao.SubjectFromLunar(f.Input.Day, f.Input.Month, f.Input.Year, false, f.Input.Hour, f.Input.Male)
		}
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		require.Equalf(t, oc.Polarity, nc.Meta.Polarity, "%s polarity", f.Name)
		require.Equalf(t, oc.Male, s.Male, "%s gender", f.Name)
		require.Equalf(t, oc.YearStem, s.YearStem, "%s year stem", f.Name)
		require.Equalf(t, oc.YearBranch, s.YearBranch, "%s year branch", f.Name)
		require.Equalf(t, oc.MenhBranch, nc.SeatOf(canon.RoleSelf), "%s Mệnh", f.Name)
		for role, br := range oc.Roles {
			require.Equalf(t, br, nc.SeatOf(role), "%s role %d", f.Name, role)
		}
		require.Equalf(t, oc.Bureau, nc.Meta.Bureau, "%s Cục", f.Name)
		for _, seat := range oc.Seats {
			require.Equalf(t, seat.MajorStartAge, nc.Seats[seat.Branch].MajorStartAge,
				"%s đại-hạn @ branch %d", f.Name, seat.Branch)
		}
	}
}
