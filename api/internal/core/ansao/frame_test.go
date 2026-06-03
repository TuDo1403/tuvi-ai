package ansao

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestMenhThan(t *testing.T) {
	// lunar month 6, hour Ngọ (idx 6) → Mệnh Sửu, verified vs cohoc.
	require.Equal(t, canon.BranchSuu, MenhBranch(6, canon.BranchNgo))
	// hour Dậu (idx 9) → Mệnh Tuất, verified vs cohoc fixture 06.
	require.Equal(t, canon.BranchTuat, MenhBranch(6, canon.BranchDau))
	// ThanBranch(6, Ngọ) = Dần + 5 + 6 = 2 + 11 = 13 mod 12 = 1 = Sửu.
	require.Equal(t, canon.BranchSuu, ThanBranch(6, canon.BranchNgo))
}

func TestPolarityDirection(t *testing.T) {
	require.Equal(t, canon.Yang, PolarityOf(canon.StemCanh)) // Canh even = dương
	require.Equal(t, canon.Yin, PolarityOf(canon.StemAt))    // Ất odd = âm
	require.True(t, Forward(canon.Yang, true))               // Dương Nam = thuận
	require.True(t, Forward(canon.Yin, false))               // Âm Nữ = thuận
	require.False(t, Forward(canon.Yang, false))             // Dương Nữ = nghịch
}

func TestPalaceStem(t *testing.T) {
	// Canh year: Dần palace = Mậu (ngũ hổ độn); Sửu palace = Kỷ.
	require.Equal(t, canon.StemMau, PalaceStem(canon.StemCanh, canon.BranchDan))
	require.Equal(t, canon.StemKy, PalaceStem(canon.StemCanh, canon.BranchSuu))
}
