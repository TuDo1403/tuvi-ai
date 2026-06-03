package oracle

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadFixtures(t *testing.T) {
	fx := LoadFixtures(t)
	require.GreaterOrEqual(t, len(fx), 16, "expect the committed fixture sweep")
	for _, f := range fx {
		require.Len(t, f.Cohoc.Palaces, 12, "fixture %s should have 12 palaces", f.Name)
		require.NotEmpty(t, f.Cohoc.Info.Nam)
	}
}
