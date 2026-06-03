package convention

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestCohocVNReferenceBrightness(t *testing.T) {
	c := CohocVNReference()
	require.Equal(t, ConventionID("cohoc_vn_reference"), c.ID)

	// spot-checks against the supplied classic tables
	require.Equal(t, canon.BrightnessMieu, c.Brightness(canon.StarThaiDuong, canon.BranchNgo).Value) // Thái Dương @ Ngọ = Miếu
	require.Equal(t, canon.BrightnessHam, c.Brightness(canon.StarThaiDuong, canon.BranchTy).Value)   // @ Tý = Hãm
	require.Equal(t, canon.BrightnessMieu, c.Brightness(canon.StarThaiAm, canon.BranchDau).Value)    // Thái Âm @ Dậu = Miếu
	require.Equal(t, canon.RuleID("brightness.classic.vn.thai_duong"),
		c.Brightness(canon.StarThaiDuong, canon.BranchNgo).Rule)

	// all 14 chính tinh have a full table; resolving any seat never yields Invalid
	for id := range BrightnessClassicVN {
		for b := canon.Branch(0); b < canon.BranchCount; b++ {
			require.NotEqual(t, canon.BrightnessInvalid, c.Brightness(id, b).Value)
		}
	}
}

func TestBrightnessNoneForUnlistedStar(t *testing.T) {
	// StarNone has no brightness table → BrightnessNone, no panic.
	got := CohocVNReference().Brightness(canon.StarNone, canon.BranchTy)
	require.Equal(t, canon.BrightnessNone, got.Value)
}
