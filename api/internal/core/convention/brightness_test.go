package convention

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestFixedBrightnessBuildsFullTable(t *testing.T) {
	spec := FixedBrightness("brightness.test",
		B(canon.BranchTi, canon.BranchNgo),                    // miếu
		B(canon.BranchDan, canon.BranchMao, canon.BranchThin), // vượng
		B(canon.BranchSuu, canon.BranchMui),                   // đắc
		nil,                                                   // bình
		B(canon.BranchThan, canon.BranchDau, canon.BranchTuat, canon.BranchHoi, canon.BranchTy), // hãm
	)
	require.Equal(t, canon.BrightnessRuleFixedBranchTable, spec.Kind)
	require.Equal(t, canon.BrightnessMieu, spec.Table[canon.BranchTi])
	require.Equal(t, canon.BrightnessHam, spec.Table[canon.BranchTy])
	// every seat assigned (no holes)
	for b := canon.Branch(0); b < canon.BranchCount; b++ {
		require.NotEqual(t, canon.BrightnessInvalid, spec.Table[b])
	}
}

func TestFixedBrightnessPanicsOnHole(t *testing.T) {
	require.Panics(t, func() {
		FixedBrightness("brightness.bad", B(canon.BranchTi), nil, nil, nil, nil) // 11 seats unassigned
	})
}

func TestFixedBrightnessPanicsOnDuplicate(t *testing.T) {
	require.Panics(t, func() {
		FixedBrightness("brightness.dup", B(canon.BranchTi), B(canon.BranchTi), nil, nil, nil)
	})
}

func TestKnownBrightnessDefaultsUnlistedSeatsToNone(t *testing.T) {
	spec := KnownBrightness("brightness.known",
		nil,
		nil,
		B(canon.BranchMui),
		nil,
		B(canon.BranchDan),
	)

	require.Equal(t, canon.BrightnessRuleFixedBranchTable, spec.Kind)
	require.Equal(t, canon.BrightnessDac, spec.Table[canon.BranchMui])
	require.Equal(t, canon.BrightnessHam, spec.Table[canon.BranchDan])
	require.Equal(t, canon.BrightnessNone, spec.Table[canon.BranchTy])
	for b := canon.Branch(0); b < canon.BranchCount; b++ {
		require.NotEqual(t, canon.BrightnessInvalid, spec.Table[b])
	}
}

func TestKnownBrightnessPanicsOnDuplicate(t *testing.T) {
	require.Panics(t, func() {
		KnownBrightness("brightness.dup", nil, nil, B(canon.BranchMui), nil, B(canon.BranchMui))
	})
}
