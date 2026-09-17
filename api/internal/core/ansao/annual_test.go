package ansao

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/calendar"
	"tuvi/internal/core/canon"
)

func TestPlaceAnnualStarsUsesAnnualLayerAndSource(t *testing.T) {
	placements := PlaceAnnualStars(2026, 2, canon.BranchTy, true)
	require.NotEmpty(t, placements)

	byID := map[canon.StarID]canon.Branch{}
	for _, p := range placements {
		require.Equal(t, canon.LayerAnnual, p.Source.Layer)
		require.Equal(t, int16(2026), p.Source.Year)
		require.Equal(t, canon.StemBinh, p.Source.Stem)
		require.Equal(t, canon.BranchNgo, p.Source.Branch)
		byID[p.ID] = p.At
	}

	require.Equal(t, canon.BranchTi, byID[canon.StarLocTon])
	require.Equal(t, canon.BranchNgo, byID[canon.StarKinhDuong])
	require.Equal(t, canon.BranchThin, byID[canon.StarDaLa])
	require.Equal(t, canon.BranchNgo, byID[canon.StarThaiTue])
	require.Equal(t, canon.BranchThan, byID[canon.StarVanXuong])
	require.Equal(t, canon.BranchNgo, byID[canon.StarVanKhuc])
	require.Equal(t, canon.BranchTi, byID[canon.StarDauQuan])
}

func TestAnnualVanXuongKhucUsesStemAnchorTable(t *testing.T) {
	for _, c := range []struct {
		year  int
		xuong canon.Branch
		khuc  canon.Branch
	}{
		{2020, canon.BranchHoi, canon.BranchMao},
		{2023, canon.BranchMao, canon.BranchHoi},
		{2030, canon.BranchHoi, canon.BranchMao},
	} {
		placements := PlaceAnnualStars(c.year, 2, canon.BranchTy, true)
		byID := map[canon.StarID]canon.Branch{}
		for _, p := range placements {
			byID[p.ID] = p.At
		}

		require.Equalf(t, c.xuong, byID[canon.StarVanXuong], "%d L.Van Xương", c.year)
		require.Equalf(t, c.khuc, byID[canon.StarVanKhuc], "%d L.Van Khúc", c.year)
	}
}

func TestAnnualTuHoaUsesAnnualLayer(t *testing.T) {
	transforms := AnnualTuHoa(2026)
	require.Len(t, transforms, int(canon.TransformCount))

	require.Equal(t, canon.StarThienDong, transforms[0].Star)
	require.True(t, transforms[0].Bits.Has(canon.LayerAnnual, canon.TransformLoc))
	require.False(t, transforms[0].Bits.Has(canon.LayerNatal, canon.TransformLoc))
}

func TestPlaceAnnualMarkersUsesAnnualLayer(t *testing.T) {
	markers := PlaceAnnualMarkers(2026)
	require.Len(t, markers, 2)
	stem, branch := calendar.YearStemBranch(2026)

	for _, marker := range markers {
		require.Equal(t, canon.LayerAnnual, marker.Source.Layer)
		require.Equal(t, int16(2026), marker.Source.Year)
		require.Equal(t, stem, marker.Source.Stem)
		require.Equal(t, branch, marker.Source.Branch)
	}
}
