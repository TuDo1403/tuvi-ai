package canon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBranchAdd(t *testing.T) {
	require.Equal(t, BranchNgo, BranchTy.Add(6))    // opposition: Tý + 6 = Ngọ
	require.Equal(t, BranchThin, BranchTuat.Add(6)) // 10 + 6 = 16 mod 12 = 4 (Thìn)
	require.Equal(t, BranchTy, BranchHoi.Add(1))    // wrap forward: 11 + 1 = 0
	require.Equal(t, BranchHoi, BranchTy.Add(-1))   // wrap backward: 0 - 1 = 11
	require.Equal(t, BranchTy, BranchTy.Add(12))    // full loop is identity
}

func TestBranchCount(t *testing.T) {
	require.Equal(t, Branch(0), BranchTy)
	require.Equal(t, Branch(11), BranchHoi)
}
