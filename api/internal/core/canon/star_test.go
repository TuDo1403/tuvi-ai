package canon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrightnessSentinels(t *testing.T) {
	require.Equal(t, Brightness(0), BrightnessInvalid)
	require.Equal(t, Brightness(1), BrightnessNone)
	require.NotEqual(t, BrightnessMieu, BrightnessHam)
}

func TestElementUnknownIsZero(t *testing.T) {
	require.Equal(t, Element(0), ElementUnknown)
	require.NotEqual(t, ElementUnknown, ElementWater)
}

func TestStarIDs(t *testing.T) {
	require.Equal(t, StarID(0), StarNone)
	// the 14 chính tinh are distinct and non-zero
	majors := []StarID{StarTuVi, StarThienCo, StarThaiDuong, StarVuKhuc, StarThienDong,
		StarLiemTrinh, StarThienPhu, StarThaiAm, StarThamLang, StarCuMon,
		StarThienTuong, StarThienLuong, StarThatSat, StarPhaQuan}
	seen := map[StarID]bool{}
	for _, s := range majors {
		require.NotEqual(t, StarNone, s)
		require.False(t, seen[s], "duplicate star id %d", s)
		seen[s] = true
	}
	require.Len(t, seen, 14)
}
