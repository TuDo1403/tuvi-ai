package ansao

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/convention"
)

func TestBuildPlacesChinhTinh(t *testing.T) {
	// 1990-08-15 solar, male, hour 12 (Ngọ) → Tử Vi & Phá Quân at Mệnh (Sửu).
	s := SubjectFromSolar(15, 8, 1990, 12, 0, true)
	nc, err := Build(s, convention.CohocVNReference())
	require.NoError(t, err)

	menh := nc.SeatOf(canon.RoleSelf) // Sửu
	atMenh := map[canon.StarID]bool{}
	for _, p := range nc.NatalAt(menh) {
		atMenh[p.ID] = true
	}
	require.True(t, atMenh[canon.StarTuVi], "Tử Vi at Mệnh")
	require.True(t, atMenh[canon.StarPhaQuan], "Phá Quân at Mệnh (Tử-Phá conjoin)")

	// all 14 chính tinh placed exactly once, all natal layer
	count := 0
	for _, p := range nc.Placements {
		count++
		require.Equal(t, canon.LayerNatal, p.Source.Layer)
	}
	require.Equal(t, 14, count)
}

func TestBuildFrame(t *testing.T) {
	// 1990-08-15 solar, male, hour 12 (Ngọ) → lunar month 6 → Mệnh Sửu, Hỏa lục cục.
	s := SubjectFromSolar(15, 8, 1990, 12, 0, true)
	require.Equal(t, canon.StemCanh, s.YearStem) // Canh Ngọ year
	nc, err := Build(s, convention.CohocVNReference())
	require.NoError(t, err)

	require.Equal(t, canon.BranchSuu, nc.SeatOf(canon.RoleSelf), "Mệnh at Sửu")
	require.Equal(t, canon.Yang, nc.Meta.Polarity)
	require.True(t, nc.Meta.Forward) // Dương Nam
	require.Equal(t, chart.BureauFire6, nc.Meta.Bureau)
	// each seat has a role, a stem, a non-Unknown element, and a đại-hạn age
	roles := map[canon.PalaceRole]bool{}
	for _, seat := range nc.Seats {
		roles[seat.Role] = true
		require.NotEqual(t, canon.ElementUnknown, seat.Element)
		require.Greater(t, int(seat.MajorStartAge), 0)
	}
	require.Len(t, roles, 12)
	// Mệnh's đại-hạn start age == Cục number (6 for Hỏa lục)
	require.Equal(t, uint8(6), nc.Seats[nc.SeatOf(canon.RoleSelf)].MajorStartAge)
	// BuildHash populated
	require.NotEqual(t, [32]byte{}, nc.BuildHash)
}
