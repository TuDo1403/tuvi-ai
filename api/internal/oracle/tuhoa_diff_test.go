package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/convention"
)

// cohocTuHoaBranch returns the natal palace branch of cohoc's Hóa entry `name`
// (e.g. "Hóa lộc"). Flowing duplicates are prefixed "L." and are skipped by the
// exact-name match. Branch = (ChiCung+8)%12 per the §14 adapter convention.
func cohocTuHoaBranch(rc RawChart, name string) (canon.Branch, bool) {
	for _, p := range rc.Palaces {
		for _, lst := range [][]RawStar{p.ChinhTinh, p.Saotot, p.Saoxau} {
			for _, s := range lst {
				if s.Name == name {
					return canon.Branch((p.ChiCung + 8) % canon.BranchCount), true
				}
			}
		}
	}
	return 0, false
}

// TestNatalTuHoaDifferential validates the natal Tứ Hóa table: the star our table
// assigns each transform must sit in the same palace where cohoc placed the
// matching "Hóa …" entry. It feeds cohoc's lunar day/month so the host star's
// position is calendar-independent (placement itself is proven by the star
// differentials), isolating the table — i.e. which star — under test.
func TestNatalTuHoaDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	hoa := []struct {
		t    canon.Transform
		name string
	}{
		{canon.TransformLoc, "Hóa lộc"},
		{canon.TransformQuyen, "Hóa quyền"},
		{canon.TransformKhoa, "Hóa khoa"},
		{canon.TransformKy, "Hóa kỵ"},
	}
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

		pos := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			pos[p.ID] = p.At
		}
		require.Lenf(t, nc.Transforms, canon.TransformCount, "%s: natal Tứ Hóa count", f.Name)

		// nc.Transforms is in Lộc/Quyền/Khoa/Kỵ order (see ansao.NatalTuHoa).
		for i, h := range hoa {
			st := nc.Transforms[i]
			require.Truef(t, st.Bits.Has(canon.LayerNatal, h.t), "%s: %s natal bit", f.Name, h.name)
			ourBranch, ok := pos[st.Star]
			require.Truef(t, ok, "%s: %s host star %d not placed", f.Name, h.name, st.Star)
			wantBranch, ok := cohocTuHoaBranch(f.Cohoc, h.name)
			require.Truef(t, ok, "%s: cohoc missing natal %s", f.Name, h.name)
			require.Equalf(t, wantBranch, ourBranch, "%s: %s host palace", f.Name, h.name)
		}
	}
}
