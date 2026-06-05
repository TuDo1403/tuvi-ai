package lexicon_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
	"tuvi/internal/core/lexicon"
	"tuvi/internal/core/registry"
)

var lex = lexicon.Vietnamese

// TestBranches verifies all 12 Earthly Branches have non-empty labels.
func TestBranches(t *testing.T) {
	for b := canon.BranchTy; int(b) < canon.BranchCount; b++ {
		require.NotEmptyf(t, lex.Branch(b), "Branch(%d)", b)
	}
}

// TestStems verifies all 10 Heavenly Stems have non-empty labels.
func TestStems(t *testing.T) {
	for s := canon.StemGiap; int(s) < canon.StemCount; s++ {
		require.NotEmptyf(t, lex.Stem(s), "Stem(%d)", s)
	}
}

// TestRoles verifies all 12 palace roles have non-empty labels.
func TestRoles(t *testing.T) {
	for r := canon.RoleSelf; int(r) < canon.RoleCount; r++ {
		require.NotEmptyf(t, lex.Role(r), "Role(%d)", r)
	}
}

// TestElements verifies the 5 real elements have non-empty labels;
// ElementUnknown (index 0) is allowed to be "".
func TestElements(t *testing.T) {
	reals := []canon.Element{
		canon.ElementMetal,
		canon.ElementWood,
		canon.ElementWater,
		canon.ElementFire,
		canon.ElementEarth,
	}
	for _, e := range reals {
		require.NotEmptyf(t, lex.Element(e), "Element(%d)", e)
	}
	// sentinel is empty
	require.Empty(t, lex.Element(canon.ElementUnknown), "ElementUnknown should be empty")
}

// TestLifeStages verifies all 12 vòng Trường Sinh stages have non-empty labels.
func TestLifeStages(t *testing.T) {
	stages := []canon.LifeStage{
		canon.LifeBirth, canon.LifeBath, canon.LifeCap, canon.LifeOffice,
		canon.LifePeak, canon.LifeDecline, canon.LifeSick, canon.LifeDeath,
		canon.LifeTomb, canon.LifeExtinct, canon.LifeConceive, canon.LifeNurture,
	}
	require.Equal(t, 12, len(stages))
	for _, s := range stages {
		require.NotEmptyf(t, lex.LifeStage(s), "LifeStage(%d)", s)
	}
}

// TestBrightness verifies the 5 real brightness levels have non-empty tokens;
// BrightnessNone and BrightnessInvalid are allowed to be "".
func TestBrightness(t *testing.T) {
	reals := []canon.Brightness{
		canon.BrightnessMieu,
		canon.BrightnessVuong,
		canon.BrightnessDac,
		canon.BrightnessBinh,
		canon.BrightnessHam,
	}
	for _, b := range reals {
		require.NotEmptyf(t, lex.Brightness(b), "Brightness(%d)", b)
	}
	require.Empty(t, lex.Brightness(canon.BrightnessNone))
	require.Empty(t, lex.Brightness(canon.BrightnessInvalid))
}

// TestTransforms verifies all 4 Tứ Hóa transformations have non-empty labels.
func TestTransforms(t *testing.T) {
	transforms := []canon.Transform{
		canon.TransformLoc,
		canon.TransformQuyen,
		canon.TransformKhoa,
		canon.TransformKy,
	}
	require.Equal(t, canon.TransformCount, len(transforms))
	for _, tr := range transforms {
		require.NotEmptyf(t, lex.Transform(tr), "Transform(%d)", tr)
	}
}

// TestMarkers verifies both marker kinds have non-empty labels.
func TestMarkers(t *testing.T) {
	require.NotEmpty(t, lex.Marker(canon.MarkerTuan))
	require.NotEmpty(t, lex.Marker(canon.MarkerTriet))
}

// TestModifiers verifies all real ModifierKind values have non-empty labels;
// ModifierNone is allowed to be "".
func TestModifiers(t *testing.T) {
	require.NotEmpty(t, lex.Modifier(canon.ModifierTuan), "ModifierTuan")
	require.NotEmpty(t, lex.Modifier(canon.ModifierTriet), "ModifierTriet")
	require.NotEmpty(t, lex.Modifier(canon.ModifierHoaKy), "ModifierHoaKy")
	require.Empty(t, lex.Modifier(canon.ModifierNone), "ModifierNone should be empty")
}

// TestBureaus verifies all 5 real bureaux have non-empty labels;
// BureauUnknown is allowed to be "".
func TestBureaus(t *testing.T) {
	reals := []chart.Bureau{
		chart.BureauWater2,
		chart.BureauWood3,
		chart.BureauMetal4,
		chart.BureauEarth5,
		chart.BureauFire6,
	}
	for _, b := range reals {
		require.NotEmptyf(t, lex.Bureau(b), "Bureau(%d)", b)
	}
	require.Empty(t, lex.Bureau(chart.BureauUnknown))
}

// TestAllStars sweeps every star in ClassicVN() (93 total) and verifies
// that Star() returns a non-empty name for each.
func TestAllStars(t *testing.T) {
	reg := registry.ClassicVN()
	require.Equal(t, 93, reg.Len(), "catalog size sanity check")

	for _, def := range reg.All() {
		got := lex.Star(reg, def.ID)
		require.NotEmptyf(t, got, "Star(%d / %q) should have a non-empty HanViet", def.ID, def.HanViet)
	}
}

// TestSpotValues checks a handful of exact string values.
func TestSpotValues(t *testing.T) {
	require.Equal(t, "Tý", lex.Branch(canon.BranchTy))
	require.Equal(t, "Hợi", lex.Branch(canon.BranchHoi))
	require.Equal(t, "Giáp", lex.Stem(canon.StemGiap))
	require.Equal(t, "Quý", lex.Stem(canon.StemQuy))
	require.Equal(t, "Hóa Kỵ", lex.Transform(canon.TransformKy))
	require.Equal(t, "Hóa Lộc", lex.Transform(canon.TransformLoc))
	require.Equal(t, "Hóa Quyền", lex.Transform(canon.TransformQuyen))
	require.Equal(t, "Hóa Khoa", lex.Transform(canon.TransformKhoa))
	require.Equal(t, "Mệnh", lex.Role(canon.RoleSelf))
	require.Equal(t, "Phụ Mẫu", lex.Role(canon.RoleParents))
	require.Equal(t, "Thủy nhị cục", lex.Bureau(chart.BureauWater2))
	require.Equal(t, "Hỏa lục cục", lex.Bureau(chart.BureauFire6))
	require.Equal(t, "Đ.", lex.SourcePrefix(canon.LayerMajorCycle))
	require.Equal(t, "TH", lex.SourcePrefix(canon.LayerMinorCycle))
	require.Equal(t, "", lex.SourcePrefix(canon.LayerNatal))
	require.Equal(t, "Triệt", lex.Marker(canon.MarkerTriet))
	require.Equal(t, "Tuần", lex.Marker(canon.MarkerTuan))
	require.Equal(t, "Tuần", lex.Modifier(canon.ModifierTuan))
	require.Equal(t, "Triệt", lex.Modifier(canon.ModifierTriet))
	require.Equal(t, "Hóa Kỵ", lex.Modifier(canon.ModifierHoaKy))
	require.Equal(t, "Âm", lex.Polarity(canon.Yin))
	require.Equal(t, "Dương", lex.Polarity(canon.Yang))
	require.Equal(t, "Thuận", lex.Direction(true))
	require.Equal(t, "Nghịch", lex.Direction(false))
	require.Equal(t, "Nam", lex.Gender(true))
	require.Equal(t, "Nữ", lex.Gender(false))
}

// TestStarMissing verifies that an absent StarID returns "".
func TestStarMissing(t *testing.T) {
	reg := registry.ClassicVN()
	require.Empty(t, lex.Star(reg, canon.StarNone))
}
