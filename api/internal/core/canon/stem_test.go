package canon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStemAdd(t *testing.T) {
	require.Equal(t, StemGiap, StemQuy.Add(1)) // 9 + 1 = 10 mod 10 = 0
	require.Equal(t, StemQuy, StemGiap.Add(-1))
	require.Equal(t, StemCount, 10)
}
