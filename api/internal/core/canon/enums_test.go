package canon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnumRanges(t *testing.T) {
	require.Equal(t, PalaceRole(11), RoleParents) // 12 roles, 0..11
	require.Equal(t, Transform(3), TransformKy)   // 4 transforms
	require.Equal(t, LifeStage(11), LifeNurture)  // 12 life stages
	require.Equal(t, SourceLayer(0), LayerNatal)
}
