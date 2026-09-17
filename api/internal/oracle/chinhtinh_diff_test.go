package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
)

var chinhTinh = []canon.StarID{
	canon.StarTuVi, canon.StarThienCo, canon.StarThaiDuong, canon.StarVuKhuc,
	canon.StarThienDong, canon.StarLiemTrinh, canon.StarThienPhu, canon.StarThaiAm,
	canon.StarThamLang, canon.StarCuMon, canon.StarThienTuong, canon.StarThienLuong,
	canon.StarThatSat, canon.StarPhaQuan,
}

func subjectOf(f Fixture) chart.Subject {
	if f.Input.Solar {
		return ansao.SubjectFromSolar(f.Input.Day, f.Input.Month, f.Input.Year, f.Input.Hour, f.Input.Minute, f.Input.Male)
	}
	return ansao.SubjectFromLunar(f.Input.Day, f.Input.Month, f.Input.Year, false, f.Input.Hour, f.Input.Male)
}

// cohocChinhTinh extracts cohoc's natal branch for each chính tinh in an adapted chart.
func cohocChinhTinh(oc OracleChart) map[canon.StarID]canon.Branch {
	m := map[canon.StarID]canon.Branch{}
	for _, s := range oc.Seats {
		for _, p := range s.Placements {
			if p.Layer == canon.LayerNatal && p.Known {
				m[p.Star] = s.Branch
			}
		}
	}
	return m
}

func TestChinhTinhDifferential(t *testing.T) {
	conv := convention.CohocVNReference()
	for _, f := range LoadFixtures(t) {
		oc, err := Adapt(f.Cohoc)
		require.NoErrorf(t, err, "adapt %s", f.Name)

		// Use cohoc's authoritative lunar day so this validates star PLACEMENT
		// independent of the calendar. Calendar accuracy is checked separately in
		// TestCalendarVsCohoc (fixture 10 has a known 1-day divergence at a 1995
		// leap-month boundary that would otherwise shift Tử Vi by one seat).
		s := subjectOf(f)
		s.LunarDay = uint8(f.Cohoc.Info.Ngay)
		nc, err := ansao.Build(s, conv)
		require.NoErrorf(t, err, "build %s", f.Name)

		theirs := cohocChinhTinh(oc)
		ours := map[canon.StarID]canon.Branch{}
		for _, p := range nc.Placements {
			ours[p.ID] = p.At
		}
		for _, id := range chinhTinh {
			require.Equalf(t, theirs[id], ours[id], "%s: chính tinh %d", f.Name, id)
		}
	}
}
