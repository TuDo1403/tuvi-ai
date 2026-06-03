package registry

import (
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/canon"
)

func TestClassicChinhTinh(t *testing.T) {
	r := ClassicVN()
	require.Equal(t, 14, r.Len())

	tuvi, ok := r.Star(canon.StarTuVi)
	require.True(t, ok)
	require.Equal(t, canon.StarMajor, tuvi.Kind)
	require.Equal(t, canon.ElementEarth, tuvi.Element)
	require.Equal(t, FamilyTuViGroup, tuvi.Family)
	require.Equal(t, "Tử vi", tuvi.HanViet)

	// reverse lookup by Hán-Việt anchor
	id, ok := r.ByHanViet("Phá quân")
	require.True(t, ok)
	require.Equal(t, canon.StarPhaQuan, id)
}

func TestUnknownStar(t *testing.T) {
	_, ok := ClassicVN().Star(canon.StarNone)
	require.False(t, ok)
}
