package canon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTransformBitsLayered(t *testing.T) {
	var b TransformBits
	b = b.Set(LayerNatal, TransformLoc)
	b = b.Set(LayerAnnual, TransformQuyen)

	require.True(t, b.Has(LayerNatal, TransformLoc))
	require.True(t, b.Has(LayerAnnual, TransformQuyen))
	// natal Lộc must NOT read as annual Lộc, nor as natal Quyền
	require.False(t, b.Has(LayerAnnual, TransformLoc))
	require.False(t, b.Has(LayerNatal, TransformQuyen))
}
