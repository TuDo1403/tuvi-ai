package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
)

// TestTrangSinhDifferential validates the 12 vòng Tràng Sinh stages: every palace
// our engine fills must carry the same stage cohoc reports there. Feeds cohoc's
// lunar month so Mệnh→Cục (hence the Trường Sinh start) is calendar-independent.
func TestTrangSinhDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		s := subjectOf(f)
		s.YearStem = oc.YearStem
		s.YearBranch = oc.YearBranch
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		s.LunarMonth = uint8(f.Cohoc.Info.Thang)
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		checked := 0
		for _, p := range f.Cohoc.Palaces {
			if p.TrangSinh == "" {
				continue
			}
			want, ok := lifeStageByName[p.TrangSinh]
			require.Truef(t, ok, "%s: unknown TrangSinh %q", f.Name, p.TrangSinh)
			br := canon.Branch((p.ChiCung + 8) % canon.BranchCount)
			require.Equalf(t, want, nc.Seats[br].LifeStage, "%s: Tràng Sinh at branch %d", f.Name, br)
			checked++
		}
		require.Equalf(t, canon.BranchCount, checked, "%s: cohoc should report all 12 stages", f.Name)
	}
}
