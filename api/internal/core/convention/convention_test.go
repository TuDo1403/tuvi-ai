package convention

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestCohocVNReferenceBrightness(t *testing.T) {
	c := CohocVNReference()
	require.Equal(t, canon.ConventionID("cohoc_vn_reference"), c.ID)

	// spot-checks against the supplied classic tables
	require.Equal(t, canon.BrightnessMieu, c.Brightness(canon.StarThaiDuong, canon.BranchNgo).Value) // Thái Dương @ Ngọ = Miếu
	require.Equal(t, canon.BrightnessHam, c.Brightness(canon.StarThaiDuong, canon.BranchTy).Value)   // @ Tý = Hãm
	require.Equal(t, canon.BrightnessMieu, c.Brightness(canon.StarThaiAm, canon.BranchDau).Value)    // Thái Âm @ Dậu = Miếu
	require.Equal(t, canon.RuleID("brightness.classic.vn.thai_duong"),
		c.Brightness(canon.StarThaiDuong, canon.BranchNgo).Rule)
	require.Equal(t, canon.BrightnessDac, c.Brightness(canon.StarDaLa, canon.BranchMui).Value) // Đà La @ Mùi = Đắc
	require.Equal(t, canon.BrightnessNone, c.Brightness(canon.StarDaLa, canon.BranchTy).Value) // unobserved seat, not guessed

	// all 14 chính tinh must have a full table; resolving any seat must never
	// yield Invalid, and every star must be present in the map.
	majors := []canon.StarID{
		canon.StarTuVi, canon.StarThienCo, canon.StarThaiDuong, canon.StarVuKhuc,
		canon.StarThienDong, canon.StarLiemTrinh, canon.StarThienPhu, canon.StarThaiAm,
		canon.StarThamLang, canon.StarCuMon, canon.StarThienTuong, canon.StarThienLuong,
		canon.StarThatSat, canon.StarPhaQuan,
	}
	for _, id := range majors {
		_, ok := BrightnessClassicVN[id]
		require.Truef(t, ok, "missing brightness table for star %d", id)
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
